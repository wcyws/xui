package export_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	de "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	ex "github.com/wcyws/xui/internal/controller/export"
	httpx "github.com/wcyws/xui/internal/controller/httpapi/export"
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
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type failingExporter struct {
	err     error
	calls   int
	request ex.ExportRequest
}

func (s *failingExporter) ExportStaticSubscription(_ context.Context, request ex.ExportRequest) (ex.ExportResult, error) {
	s.calls++
	s.request = request
	return ex.ExportResult{}, s.err
}
func TestStaticHandlerKeepsMandatoryCauseAndUsesSharedMapper(t *testing.T) {
	cause := errors.New("private SQL failure")
	provider := &failingExporter{err: de.Unavailable("export storage unavailable", "proof").WithWrap(cause)}
	handler := httpx.NewHandler(provider)
	r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"raw","selection":[]}`))
	w := httptest.NewRecorder()
	err := handler.HandleExportSubscription(w, r)
	if !errors.Is(err, cause) || w.Code != 503 || provider.calls != 1 || strings.Contains(w.Body.String(), cause.Error()) {
		t.Fatal(w.Code, w.Body.String(), err)
	}
	r = httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"base64","selection":[]}`))
	w = httptest.NewRecorder()
	err = handler.HandleExportSubscription(w, r)
	if !errors.Is(err, cause) || w.Code != 503 || provider.calls != 2 || provider.request.Format != "base64" || strings.Contains(w.Body.String(), "xui-subscription-base64.txt") {
		t.Fatal(w.Code, w.Body.String(), err)
	}

	r = httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{`))
	w = httptest.NewRecorder()
	if err = handler.HandleExportSubscription(w, r); err == nil || w.Code != 400 || provider.calls != 2 || !strings.Contains(w.Body.String(), "API_BAD_JSON") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
}

func TestNativeWireTypedDecode(t *testing.T) {
	provider := &failingExporter{}
	for _, port := range []string{"23484", "null", "1.5", "\"23484\""} {
		before := provider.calls
		r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"xray_json","local_socks_port":`+port+`,"selection":[]}`))
		w := httptest.NewRecorder()
		err := httpx.NewHandler(provider).HandleExportSubscription(w, r)
		if port == "1.5" || port == `"23484"` {
			if err == nil || w.Code != 400 || provider.calls != before || !strings.Contains(w.Body.String(), "API_BAD_JSON") {
				t.Fatal(w.Code, w.Body.String(), err)
			}
		} else if err != nil || w.Code != 200 || provider.calls != before+1 || provider.request.Format != "xray_json" || port == "23484" && (provider.request.LocalSOCKSPort == nil || *provider.request.LocalSOCKSPort != 23484) || port == "null" && provider.request.LocalSOCKSPort != nil {
			t.Fatal(w.Code, w.Body.String(), err)
		}
	}
}

func TestNativeHTTPValidationBeforeProviders(t *testing.T) {
	selection := `[{"node_id":"node","inbound_id":"vless","advertised":{"host":"public.test","port":443}}]`
	for _, port := range []string{"", `,"local_socks_port":null`, `,"local_socks_port":0`, `,"local_socks_port":-1`, `,"local_socks_port":65536`} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"xray_json"`+port+`,"selection":`+selection+`}`))
		// Nil dependencies make any premature source/provider read fail the test.
		err := httpx.NewHandler(ex.NewService(nil, nil, nil, nil, nil, nil, nil, nil)).HandleExportSubscription(w, r)
		if !errors.Is(err, de.ErrInvalid) || w.Code != 400 || !strings.Contains(w.Body.String(), "INVALID_ARGUMENT") {
			t.Fatal(w.Code, w.Body.String(), err)
		}
	}
	cause := errors.New("native mandatory SQL failure")
	provider := &failingExporter{err: de.Unavailable("export storage unavailable", "native").WithWrap(cause)}
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/v1/subscriptions/export", strings.NewReader(`{"client_id":"client","format":"xray_json","local_socks_port":23484,"selection":`+selection+`}`))
	err := httpx.NewHandler(provider).HandleExportSubscription(w, r)
	if !errors.Is(err, cause) || w.Code != 503 || provider.calls != 1 || strings.Contains(w.Body.String(), cause.Error()) || strings.Contains(w.Body.String(), "xui-xray-client.json") {
		t.Fatal(w.Code, w.Body.String(), err)
	}
}

func TestMkcpLegacyHTTPRealSQLiteNativeAndZIPNull(t *testing.T) {

	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := core.NewTransactor(db)
	nr := sn.NewRepository(db, tx)
	cr := sc.NewRepository(db, tx)
	dr := sd.NewRepository(db, tx)
	pr := st.NewRepository(db)
	ledger := st.NewContributionRepository(db)
	_, err = cred.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "mkcp-cred", Name: "mkcp fixture", Kind: credentials.CredentialKindPassword, Username: "worker", EncryptedSecret: []byte("opaque")})
	must(err)
	_, err = nr.Create(ctx, nodes.Node{ID: "mkcp-node", Alias: "mkcp", Host: "ssh-only.test", SSHPort: 22, CredentialID: "mkcp-cred"})
	must(err)
	for i, id := range []string{"mkcp-a", "mkcp-b"} {
		uuid := []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"}[i]
		_, err = clients.NewClientCreator(cr).CreateClient(ctx, clients.GlobalClient{ID: id, Name: id, Email: id + "@xui.test", VLESSUUID: uuid, HY2Auth: id + ":雪X", XrayUserStatIdentity: id + "-stat"})
		must(err)
		_, err = clients.NewClientAssigner(cr).AssignClientToNode(ctx, clients.NodeClientBinding{NodeID: "mkcp-node", ClientID: id, InboundIDs: []string{"mkcp-in"}, Enabled: true})
		must(err)
		_, err = pr.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: id, QuotaBytes: 100, Enabled: true})
		must(err)
	}
	_, err = pr.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: "mkcp-node", QuotaBytes: 100, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	const chain = `{"udp":[{"type":"mkcp-legacy","settings":{"header":"","value":" AES 雪 "}},{"type":"mkcp-legacy","settings":null},{"type":"mkcp-legacy","settings":{"header":"DnS","value":"leaf\\.雪..example"}},{"type":"mkcp-legacy","settings":{"header":"","value":" AES 雪 "}},{"type":"sudoku","settings":null}]}`
	ins := []drafts.InboundConfig{{ID: "mkcp-in", Tag: "mkcp-in", Protocol: ir.ProtocolHysteria2, Port: 52333, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"version":2}`), AdvertisedAddress: "source-x.test", Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "sni-x.test", ALPN: []string{"h3"}}}}}
	must(json.Unmarshal([]byte(chain), &ins[0].FinalMask))
	outs := []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
	meta := drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:52335"}
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "mkcp-node", drafts.Patch{Inbounds: &ins, Outbounds: &outs, Core: &meta})
	must(err)
	preview := drafts.NewPreviewService(tx, dr, cr)
	service := ex.NewService(cr, nr, traffic.NewClientNodeReader(cr, ledger), traffic.NewClientEligibilityService(pr, ledger), traffic.NewPolicyService(pr, nr, cr, nil, nil), drafts.NewAppliedExportSourceReader(tx, dr, dr), preview, nil)
	port := 52334
	req := ex.ExportRequest{ClientID: "mkcp-a", Source: "saved_draft", Format: "xray_json", LocalSOCKSPort: &port, Selection: []ex.Selection{{NodeID: "mkcp-node", InboundID: "mkcp-in", EndpointSource: "hostname_binding", Advertised: ex.Advertised{Port: 52333}}}}

	invoke := func(handler http.Handler, body any, target any) {
		t.Helper()
		b, err := json.Marshal(body)
		must(err)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/subscriptions/export", bytes.NewReader(b)))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var envelope struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		must(json.Unmarshal(w.Body.Bytes(), &envelope))
		if !envelope.OK {
			t.Fatal(w.Body.String())
		}
		must(json.Unmarshal(envelope.Data, target))
	}
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	var got ex.ExportResult
	invoke(httpx.NewHandler(service), req, &got)
	if got.Artifact == nil || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" || got.Rows[0].URI != nil || got.Rows[0].Source.Kind != "saved_draft" || !got.Rows[0].Source.Unapplied || got.Rows[0].Runtime.State != "unapplied" {
		t.Fatal(got)
	}
	second := req
	second.ClientID = "mkcp-b"
	var all ex.ExportAllClientsResult
	invoke(httpx.NewAllClientsHandler(service), ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{req, second}}, &all)
	if all.Artifact == nil || all.Artifact.Filename != "xui-all-clients.zip" || all.Artifact.MediaType != "application/zip" || all.Artifact.Encoding != "base64" {
		t.Fatal(all)
	}
	raw, err := base64.StdEncoding.DecodeString(all.Artifact.Content)
	must(err)
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	must(err)
	for i, f := range z.File {
		r, err := f.Open()
		must(err)
		b, err := io.ReadAll(r)
		must(err)
		must(r.Close())
		if string(b) != all.Clients[i].Result.Artifact.Content {
			t.Fatal("ZIP original bytes changed")
		}
	}
	second.Format = "base64"
	invoke(httpx.NewAllClientsHandler(service), ex.ExportAllClientsRequest{Clients: []ex.ExportRequest{req, second}}, &all)
	if all.Artifact != nil || all.Clients[0].Result.Artifact == nil || all.Clients[1].Result.Artifact != nil {
		t.Fatal(all)
	}
	_, err = db.Exec("PRAGMA query_only=OFF")
	must(err)
	const bad = `{"udp":[{"type":"mkcp-legacy","settings":{"value":true}}]}`
	must(json.Unmarshal([]byte(bad), &ins[0].FinalMask))
	_, err = drafts.NewPatchService(dr).PatchDraft(ctx, "mkcp-node", drafts.Patch{Inbounds: &ins})
	must(err)
	_, err = db.Exec("PRAGMA query_only=ON")
	must(err)
	invoke(httpx.NewHandler(service), req, &got)
	if got.Artifact != nil || got.Rows[0].URI != nil || got.Rows[0].Status != "unsupported" || !slices.ContainsFunc(got.Rows[0].Reasons, func(r ex.Reason) bool {
		return r.Code == "unsupported_parameter" && r.Path == "compiled.inbounds[1].streamSettings.finalmask.udp[0].settings.value"
	}) {
		t.Fatal(got)
	}
}
