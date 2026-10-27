package certificates_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	storecert "github.com/wcyws/xui/internal/controller/store/certificates"
	storecf "github.com/wcyws/xui/internal/controller/store/cloudflare"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storedraft "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

type bindingRead struct {
	drafts.DraftReader
	tx    *sql.Tx
	count int
}

func (r *bindingRead) GetTx(ctx context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
	r.tx = tx
	r.count++
	return r.DraftReader.GetTx(ctx, tx, id)
}

type bindingSave struct {
	certificates.DraftPatcher
	read  *bindingRead
	t     *testing.T
	count int
}

func (p *bindingSave) PatchDraft(ctx context.Context, id string, v drafts.Patch) (drafts.Draft, error) {
	p.count++
	if _, err := p.read.tx.ExecContext(ctx, "SELECT 1"); !errors.Is(err, sql.ErrTxDone) {
		p.t.Fatal("read transaction still open", err)
	}
	if v.Inbounds == nil || v.Outbounds != nil || v.Core != nil || v.RawPatch != nil {
		p.t.Fatal("wrong Patch groups")
	}
	return p.DraftPatcher.PatchDraft(ctx, id, v)
}

func TestHostnameBindingExistingP0PreservationAndRealSaveFailure(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO ssh_credentials VALUES('credential','test','password','test',x'02','2026-10-27T00:00:00Z','2026-10-27T00:00:00Z')`,
		`INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES('node','test','ssh.test',22,'credential','2026-10-27T00:00:00Z','2026-10-27T00:00:00Z')`,
	} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	tx := core.NewTransactor(db)
	repo := storedraft.NewRepository(db, tx)
	s := certificates.NewService(storecf.NewRepository(db, tx), storecert.NewRepository(db, tx), storenodes.NewRepository(db, tx), credentials.NewSecretCodec(bytes.Repeat([]byte{2}, 32)).Value(), nil, nil, nil, nil)
	read := &bindingRead{DraftReader: repo}
	save := &bindingSave{DraftPatcher: drafts.NewPatchService(repo), read: read, t: t}
	s.ConfigureHostnameBinding(tx, read, save)
	provider, err := s.CreateCloudflareProvider(ctx, certificates.CreateProviderInput{Name: "local", ZoneID: "local", Token: "opaque"})
	if err != nil {
		t.Fatal(err)
	}
	h, err := s.CreateHostname(ctx, certificates.CreateHostnameInput{NodeID: "node", ProviderID: provider.ID, FQDN: "binding.test"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreateCertificateProfile(ctx, certificates.CreateProfileInput{Name: "explicit", HostnameID: h.ID, CADirectory: "https://ca.test/directory", CertificatePath: "/chosen/cert.pem", PrivateKeyPath: "/chosen/key.pem"})
	if err != nil {
		t.Fatal(err)
	}
	document := drafts.EmptyDocument()
	document.Core = drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:9999"}
	document.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}
	transports := []transport.Config{{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, {Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "auto"}}, {Kind: transport.KindWS, WS: &transport.WSSettings{Path: "/ws", Headers: map[string]string{"Host": "transport.test"}}}, {Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: "svc"}}, {Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}}
	for i, tr := range transports {
		protocol := ir.ProtocolVLESS
		if i == 4 {
			protocol = ir.ProtocolHysteria2
		}
		document.Inbounds = append(document.Inbounds, drafts.InboundConfig{ID: string(tr.Kind), Tag: "", Protocol: protocol, Listen: "127.0.0.11", Port: 23000 + i, DefaultOutboundID: "out", ProfileRefs: []ir.ProfileRef{{ProfileID: "kept"}}, TrafficPolicyRef: "kept", ProtocolConfig: json.RawMessage(`{"decryption":"none","opaque":9007199254740993}`), UIOnlyFields: map[string]string{"note": "kept"}, Transport: tr, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "original.test", ALPN: []string{"h2"}, MinVersion: "1.2", AllowInsecure: true, Certificates: []security.TLSCertificate{{CertificateFile: "/old", KeyFile: "/old.key", Usage: "", OCSPStapling: 813, OneTimeLoading: true, BuildChain: true}, {CertificateFile: "/verify", Usage: "verify"}}}}})
	}
	base, err := drafts.NewPatchService(repo).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &document.Inbounds, Core: &document.Core, RawPatch: &document.RawPatch})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range base.Document.Inbounds {
		before, err := repo.GetOrCreate(ctx, "node")
		if err != nil {
			t.Fatal(err)
		}
		// Literal expected copy: binding may touch exactly these four scalar leaves.
		var expected drafts.Document
		raw, _ := json.Marshal(before.Document)
		if err := json.Unmarshal(raw, &expected); err != nil {
			t.Fatal(err)
		}
		for i := range expected.Inbounds {
			v := &expected.Inbounds[i]
			if v.ID != target.ID {
				continue
			}
			v.AdvertisedAddress = h.FQDN
			v.Security.TLS.ServerName = h.FQDN
			v.Security.TLS.Certificates[0].CertificateFile = p.CertificatePath
			v.Security.TLS.Certificates[0].KeyFile = p.PrivateKeyPath
		}
		index := 0
		got, err := s.BindHostnameToInbound(ctx, "node", target.ID, certificates.HostnameBindingInput{HostnameID: h.ID, ProfileID: p.ID, CertificateIndex: &index})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.Document, expected) || got.Version != before.Version+1 || got.LastAppliedRevision != before.LastAppliedRevision || got.CreatedAt != before.CreatedAt {
			t.Fatal("binding changed preserved values", target.ID)
		}
	}
	before, _ := repo.GetOrCreate(ctx, "node")
	calls := save.count
	for _, input := range []certificates.HostnameBindingInput{{HostnameID: h.ID, ProfileID: p.ID}, {HostnameID: h.ID, ProfileID: p.ID, CertificateIndex: ptrIndex(-1)}, {HostnameID: h.ID, ProfileID: p.ID, CertificateIndex: ptrIndex(3)}, {HostnameID: h.ID, ProfileID: p.ID, CertificateIndex: ptrIndex(1)}, {HostnameID: h.ID, ProfileID: "missing", CertificateIndex: ptrIndex(0)}} {
		got, err := s.BindHostnameToInbound(ctx, "node", "raw", input)
		if err == nil || !reflect.DeepEqual(got, drafts.Draft{}) {
			t.Fatal("invalid selection accepted")
		}
	}
	after, _ := repo.GetOrCreate(ctx, "node")
	if save.count != calls || !reflect.DeepEqual(before, after) {
		t.Fatal("invalid selection saved")
	}
	got, err := s.BindHostnameToInbound(ctx, "node", "raw", certificates.HostnameBindingInput{HostnameID: h.ID, ProfileID: p.ID, CertificateIndex: ptrIndex(2)})
	if err != nil {
		t.Fatal(err)
	}
	certs := got.Document.Inbounds[0].Security.TLS.Certificates
	if len(certs) != 3 || certs[2].Usage != "encipherment" || certs[2].CertificateFile != p.CertificatePath || !reflect.DeepEqual(certs[:2], before.Document.Inbounds[0].Security.TLS.Certificates) {
		t.Fatal("append changed existing entries")
	}
	before, _ = repo.GetOrCreate(ctx, "node")
	if _, err = db.Exec(`CREATE TRIGGER binding_failure BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'binding_save_failed'); END`); err != nil {
		t.Fatal(err)
	}
	zero, err := s.BindHostnameToInbound(ctx, "node", "raw", certificates.HostnameBindingInput{HostnameID: h.ID, ProfileID: p.ID, CertificateIndex: ptrIndex(0)})
	var domain *derr.DomainError
	if !errors.As(err, &domain) || errors.Unwrap(domain) == nil || !reflect.DeepEqual(zero, drafts.Draft{}) {
		t.Fatal("real save cause/zero result lost", err)
	}
	after, _ = repo.GetOrCreate(ctx, "node")
	if !reflect.DeepEqual(before, after) {
		t.Fatal("failed Save changed state")
	}
	db.Close()
	db, err = app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	reopened := storedraft.NewRepository(db, core.NewTransactor(db))
	after, err = reopened.GetOrCreate(ctx, "node")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("reopened source differs", err)
	}
}
func ptrIndex(v int) *int { return &v }
