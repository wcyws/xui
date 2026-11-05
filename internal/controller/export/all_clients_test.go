package export_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	de "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	ex "github.com/wcyws/xui/internal/controller/export"
	"github.com/wcyws/xui/internal/controller/nodes"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	cred "github.com/wcyws/xui/internal/controller/store/credentials"
	sd "github.com/wcyws/xui/internal/controller/store/drafts"
	sn "github.com/wcyws/xui/internal/controller/store/nodes"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

type batchClientReader struct {
	reader *sc.Repository
	calls  []string
	failID string
	err    error
}

func (r *batchClientReader) Get(ctx context.Context, id string) (clients.GlobalClient, error) {
	r.calls = append(r.calls, id)
	if id == r.failID {
		return clients.GlobalClient{}, r.err
	}
	return r.reader.Get(ctx, id)
}
func TestAllClientsRealSourcesZIPAndFailureBoundaries(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := core.NewTransactor(db)
	cr := sc.NewRepository(db, tx)
	nr := sn.NewRepository(db, tx)
	dr := sd.NewRepository(db, tx)
	pr := st.NewRepository(db)
	ledger := st.NewContributionRepository(db)
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "cred", Name: "proof", Kind: credentials.CredentialKindPassword, Username: "proof", EncryptedSecret: []byte("opaque")})
	must(err)
	_, err = nr.Create(ctx, nodes.Node{ID: "node", Alias: "ZIP 用户", Host: "ssh.test", SSHPort: 22, CredentialID: "cred"})
	must(err)
	identities := []clients.GlobalClient{{ID: "a", Name: "A", Email: "a@test", VLESSUUID: "88888888-8888-4888-8888-888888888888", HY2Auth: "a:%41+ 用户", XrayUserStatIdentity: "stat-a"}, {ID: "b", Name: "B", Email: "b@test", VLESSUUID: "99999999-9999-4999-8999-999999999999", HY2Auth: "b:%41+ 用户", XrayUserStatIdentity: "stat-b"}}
	for _, c := range identities {
		_, err = clients.NewClientCreator(cr).CreateClient(ctx, c)
		must(err)
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "node", ClientID: c.ID, InboundIDs: []string{"v", "h"}, Enabled: true})
		must(err)
		_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: c.ID, QuotaBytes: 100, Enabled: true})
		must(err)
	}
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	ins := []drafts.InboundConfig{{ID: "v", Tag: "v", Protocol: ir.ProtocolVLESS, Port: 1234, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}, {ID: "h", Tag: "h", Protocol: ir.ProtocolHysteria2, Port: 2345, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"version":2}`), Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: []string{"h3"}}}}}
	outs := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
	meta := drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:10085"}
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins, Outbounds: &outs, Core: &meta})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	frozen, err := preview.CompileFrozen(ctx, "node")
	must(err)
	rev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, frozen)
	must(err)
	must(dr.SetAppliedRevision(ctx, "node", rev.RevisionID))
	reads := &batchClientReader{reader: cr}
	applied := &countingApplied{reader: drafts.NewAppliedExportSourceReader(tx, dr, dr)}
	saved := &countingSaved{reader: preview}
	obs := &observing{}
	service := ex.NewService(reads, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), applied, saved, obs)
	selection := []ex.Selection{{NodeID: "node", InboundID: "v", Advertised: ex.Advertised{Host: "public.test", Port: 443}}, {NodeID: "node", InboundID: "h", Advertised: ex.Advertised{Host: "public.test", Port: 8443}, TLS: ex.TLSInput{ServerName: "public.test"}}}
	request := ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{{ClientID: "a", Format: "raw", Selection: selection}, {ClientID: "b", Format: "base64", Selection: selection}}}
	assertZIP := func(r ex.ExportAllClientsResult) {
		t.Helper()
		if r.Artifact == nil {
			t.Fatal(r)
		}
		data, e := base64.StdEncoding.DecodeString(r.Artifact.Content)
		must(e)
		zr, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		must(e)
		if len(zr.File) != 2 {
			t.Fatal(zr.File)
		}
		for i, f := range zr.File {
			if f.Name != *r.Clients[i].EntryName {
				t.Fatal(f.Name)
			}
			rc, e := f.Open()
			must(e)
			b, e := io.ReadAll(rc)
			must(e)
			must(rc.Close())
			if string(b) != r.Clients[i].Result.Artifact.Content {
				t.Fatal("ZIP bytes changed")
			}
		}
	}
	r, err := service.ExportAllClients(ctx, request)
	must(err)
	assertZIP(r)
	if !reflect.DeepEqual(reads.calls, []string{"a", "b"}) || applied.calls != 2 || saved.calls != 0 || obs.calls != 2 {
		t.Fatal(reads.calls, applied.calls, saved.calls, obs.calls)
	}
	for i, c := range r.Clients {
		content := c.Result.Artifact.Content
		if i == 1 {
			b, e := base64.StdEncoding.DecodeString(content)
			must(e)
			content = string(b)
		}
		if !strings.Contains(content, identities[i].VLESSUUID) || strings.Contains(content, identities[1-i].VLESSUUID) || !strings.HasSuffix(content, "\n") {
			t.Fatal(content)
		}
	}
	// Current credentials change independently; applied keeps each historical member.
	changed := "current-b:%41+ 新"
	_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "b", clients.ClientPatch{HY2Auth: &changed})
	must(err)
	port := 23486
	native := ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{{ClientID: "a", Format: "xray_json", LocalSOCKSPort: &port, Selection: selection[:1]}, {ClientID: "b", Format: "xray_json", LocalSOCKSPort: &port, Selection: selection[1:]}}}
	r, err = service.ExportAllClients(ctx, native)
	must(err)
	assertZIP(r)
	if !*r.Clients[1].Result.Rows[0].Identity.ChangedSinceSource || strings.Contains(r.Clients[1].Result.Artifact.Content, changed) || !strings.Contains(r.Clients[1].Result.Artifact.Content, identities[1].HY2Auth) {
		t.Fatal(r)
	}
	// Every request is validated before any F09/F01 read.
	before := len(reads.calls)
	bad := native
	bad.Clients = append([]ex.ExportRequest(nil), native.Clients...)
	bad.Clients[1].LocalSOCKSPort = nil
	for _, input := range []ex.ExportAllClientsRequest{{}, {Clients: []ex.ExportRequest{request.Clients[0], request.Clients[0]}}, bad} {
		got, e := service.ExportAllClients(ctx, input)
		if !errors.Is(e, de.ErrInvalid) || got.Clients != nil || got.Artifact != nil || len(reads.calls) != before {
			t.Fatal(got, e)
		}
	}
	// Blocked later Client retains all diagnostics and earlier entry mapping.
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "b", QuotaBytes: 100, Enabled: false})
	must(err)
	r, err = service.ExportAllClients(ctx, request)
	must(err)
	if r.Artifact != nil || len(r.Clients) != 2 || r.Clients[0].EntryName == nil || r.Clients[1].EntryName != nil || len(r.Clients[1].Result.Rows) != 2 || r.Clients[1].Result.Rows[0].Status != "blocked" {
		t.Fatal(r)
	}
	_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "b", QuotaBytes: 100, Enabled: true})
	must(err)
	ins[1].Security.TLS.ALPN = []string{"custom"}
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
	must(err)
	unsupported := request
	unsupported.Clients = append([]ex.ExportRequest(nil), request.Clients...)
	unsupported.Clients[1].Source = "saved_draft"
	r, err = service.ExportAllClients(ctx, unsupported)
	must(err)
	if r.Artifact != nil || len(r.Clients) != 2 || r.Clients[1].Result.Rows[1].Status != "unsupported" || r.Clients[0].Result.Artifact == nil || saved.calls != 1 {
		t.Fatal(r)
	}
	for _, maskType := range []string{"sudoku", "header-custom"} {
		_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "b", clients.ClientPatch{VLESSUUID: &identities[1].VLESSUUID})
		must(err)
		// Both original same-response entries consume one historical TCP mask;
		// a later URI-only request makes the whole archive unavailable.
		mask := `{"tcp":[{"type":"sudoku","settings":{"password":"ZIP 枫","ascii":"entropy","paddingMin":0,"padding_max":4294967295}}]}`
		if maskType == "header-custom" {
			mask = `{"tcp":[{"type":"header-custom","settings":{"clients":[[{"type":"str","packet":"ZIP-C","capture":"head"}]],"servers":[[{"reuse":"head"}]],"errors":null}}]}`
		}
		must(json.Unmarshal([]byte(mask), &ins[0].FinalMask))
		_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &ins})
		must(err)
		maskFrozen, err := preview.CompileFrozen(ctx, "node")
		must(err)
		maskRev, err := drafts.NewRevisionService(dr).CreateRevision(ctx, maskFrozen)
		must(err)
		must(dr.SetAppliedRevision(ctx, "node", maskRev.RevisionID))
		changedUUID := "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
		_, err = clients.NewClientUpdater(tx, cr).UpdateClient(ctx, "b", clients.ClientPatch{VLESSUUID: &changedUUID})
		must(err)
		native.Clients[1].Selection = selection[:1]
		beforeApplied, beforeObserved := applied.calls, obs.calls
		r, err = service.ExportAllClients(ctx, native)
		must(err)
		assertZIP(r)
		if applied.calls != beforeApplied+2 || obs.calls != beforeObserved+2 {
			t.Fatal(applied.calls, obs.calls)
		}
		for i, entry := range r.Clients {
			if entry.Result.Rows[0].URI != nil || !hasReason(entry.Result.Rows[0], "standard_uri_unavailable") || !strings.Contains(entry.Result.Artifact.Content, identities[i].VLESSUUID) || strings.Contains(entry.Result.Artifact.Content, identities[1-i].VLESSUUID) || strings.Contains(entry.Result.Artifact.Content, changedUUID) {
				t.Fatal(entry)
			}
		}
		mixed := native
		mixed.Clients = append([]ex.ExportRequest(nil), native.Clients...)
		mixed.Clients[1].Format = "raw"
		r, err = service.ExportAllClients(ctx, mixed)
		must(err)
		if r.Artifact != nil || len(r.Clients) != 2 || r.Clients[0].Result.Artifact == nil || r.Clients[1].Result.Artifact != nil || r.Clients[1].EntryName != nil || r.Clients[1].Result.Rows[0].Status != "unsupported" {
			t.Fatal(r)
		}
	}
	cause := errors.New("private later read")
	reads.failID = "b"
	reads.err = de.Unavailable("read unavailable", "proof").WithWrap(cause)
	reads.calls = nil
	r, err = service.ExportAllClients(ctx, request)
	if !errors.Is(err, cause) || r.Clients != nil || r.Artifact != nil || !reflect.DeepEqual(reads.calls, []string{"a", "b"}) {
		t.Fatal(r, err, reads.calls)
	}
}
