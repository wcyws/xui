package certificates_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/certificates"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecert "github.com/wcyws/xui/internal/controller/store/certificates"
	storecf "github.com/wcyws/xui/internal/controller/store/cloudflare"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedraft "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestHostnameBindingProductionRouteAndSaveErrors(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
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
	tx := storecore.NewTransactor(db)
	repo := storedraft.NewRepository(db, tx)
	s := certificates.NewService(storecf.NewRepository(db, tx), storecert.NewRepository(db, tx), storenodes.NewRepository(db, tx), credentials.NewSecretCodec(bytes.Repeat([]byte{3}, 32)).Value(), nil, nil, nil, nil)
	s.ConfigureHostnameBinding(tx, repo, drafts.NewPatchService(repo))
	provider, err := s.CreateCloudflareProvider(ctx, certificates.CreateProviderInput{Name: "local", ZoneID: "local", Token: "opaque"})
	if err != nil {
		t.Fatal(err)
	}
	h, err := s.CreateHostname(ctx, certificates.CreateHostnameInput{NodeID: "node", ProviderID: provider.ID, FQDN: "bound.test"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.CreateCertificateProfile(ctx, certificates.CreateProfileInput{Name: "chosen", HostnameID: h.ID, CADirectory: "https://ca.test/directory", CertificatePath: "/chosen/cert.pem", PrivateKeyPath: "/chosen/key.pem"})
	if err != nil {
		t.Fatal(err)
	}
	d := drafts.EmptyDocument()
	transports := []transport.Config{{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, {Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "auto"}}, {Kind: transport.KindWS, WS: &transport.WSSettings{Path: "/ws"}}, {Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: "svc"}}, {Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}}
	for i, tr := range transports {
		protocol, payload := ir.ProtocolVLESS, json.RawMessage(`{"decryption":"none"}`)
		if i == 4 {
			protocol, payload = ir.ProtocolHysteria2, json.RawMessage(`{"version":2}`)
		}
		d.Inbounds = append(d.Inbounds, drafts.InboundConfig{ID: string(tr.Kind), Tag: string(tr.Kind), Protocol: protocol, ProtocolConfig: payload, Listen: "127.0.0.1", Port: 23000 + i, Transport: tr, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "old.test", Certificates: []security.TLSCertificate{{CertificateFile: "/old.pem", KeyFile: "/old.key", Usage: "encipherment", OCSPStapling: 71}, {CertificateFile: "/verify.pem", Usage: "verify"}}}}})
	}
	if _, err = drafts.NewPatchService(repo).PatchDraft(ctx, "node", drafts.Patch{Inbounds: &d.Inbounds}); err != nil {
		t.Fatal(err)
	}
	spa, err := app.LoadEmbeddedSPA()
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(httpapi.Services{Certificates: s, SPA: spa})
	call := func(node, inbound string, body any, status int, code string) drafts.Draft {
		t.Helper()
		b, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/"+node+"/inbounds/"+inbound+"/hostname-binding", bytes.NewReader(b)))
		var wire struct {
			OK        bool         `json:"ok"`
			RequestID string       `json:"request_id"`
			Data      drafts.Draft `json:"data"`
			Error     struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &wire); err != nil {
			t.Fatal(err)
		}
		if w.Code != status || wire.Error.Code != code || wire.RequestID == "" || w.Header().Get("Cache-Control") != "no-store" || wire.OK != (status == 200) {
			t.Fatalf("unexpected common response status=%d code=%s", w.Code, wire.Error.Code)
		}
		return wire.Data
	}
	body := map[string]any{"hostname_id": h.ID, "profile_id": p.ID, "certificate_index": 0}
	for index, tr := range transports {
		before, err := repo.GetOrCreate(ctx, "node")
		if err != nil {
			t.Fatal(err)
		}
		got := call("node", string(tr.Kind), body, 200, "")
		want := before.Document
		want.Inbounds[index].AdvertisedAddress = h.FQDN
		want.Inbounds[index].Security.TLS.ServerName = h.FQDN
		want.Inbounds[index].Security.TLS.Certificates[0].CertificateFile = p.CertificatePath
		want.Inbounds[index].Security.TLS.Certificates[0].KeyFile = p.PrivateKeyPath
		if !reflect.DeepEqual(got.Document, want) || got.Version != before.Version+1 {
			t.Fatal("route changed other values", tr.Kind)
		}
	}
	before, err := repo.GetOrCreate(ctx, "node")
	if err != nil {
		t.Fatal(err)
	}
	for _, index := range []any{nil, "0", 0.5, -1, 1, 3} {
		call("node", "raw", map[string]any{"hostname_id": h.ID, "profile_id": p.ID, "certificate_index": index}, 400, map[bool]string{true: "API_BAD_JSON", false: "INVALID_ARGUMENT"}[index == "0" || index == 0.5])
	}
	call("node", "raw", map[string]any{"hostname_id": h.ID, "profile_id": p.ID}, 400, "INVALID_ARGUMENT")
	call("missing", "raw", body, 404, "NOT_FOUND")
	call("node", "missing", body, 404, "NOT_FOUND")
	call("node", "raw", map[string]any{"hostname_id": h.ID, "profile_id": "missing", "certificate_index": 0}, 404, "NOT_FOUND")
	if _, err = db.Exec(`CREATE TRIGGER hostname_binding_save_failure BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'hostname_binding_save_failure'); END`); err != nil {
		t.Fatal(err)
	}
	call("node", "raw", body, 500, "INTERNAL_ERROR")
	after, err := repo.GetOrCreate(ctx, "node")
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("invalid request/save failure changed draft", err)
	}
}
