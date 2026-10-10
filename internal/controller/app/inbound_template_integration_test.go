package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func inboundTemplateBody(node, id string) string {
	return fmt.Sprintf(`{"type":"inbound","name":"snapshot","source_node_id":%q,"source_inbound_id":%q}`, node, id)
}
func inboundInstanceBody(node, tag string, port int, dialer string) string {
	return fmt.Sprintf(`{"type":"inbound","target_node_id":%q,"tag":%q,"port":%d,"default_outbound_id":"draft-compile-outbound","dialer_proxy_outbound_id":%q}`, node, tag, port, dialer)
}
func TestInboundTemplateProductionCompleteValueIndependenceAndRollback(t *testing.T) {
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolVLESS, ir.ProtocolHysteria2} {
		t.Run(string(protocol), func(t *testing.T) {
			_, db, controller, ids := inboundCopyFixture(t)
			router := httpapi.BuildRouter(controller.Services)
			source := draftCompileDocument()
			c := &source.Inbounds[0]
			c.Protocol = protocol
			c.Listen = "127.0.0.1"
			c.Sockopt = advanced.SockoptConfig{Interface: "loopback", DialerProxy: "source-secret", TCPFastOpen: map[string]any{"nested": []any{false, 0.0}}, HappyEyeballs: &advanced.HappyEyeballsConfig{TryDelayMs: ^uint64(0)}}
			c.ProfileRefs = []ir.ProfileRef{{}}
			c.TrafficPolicyRef = "policy"
			c.UIOnlyFields = map[string]string{"secret": "opaque-secret"}
			c.ProtocolConfig = json.RawMessage(`{"max":18446744073709551615,"order":[2,1],"null":null}`)
			c.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}, XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: pointerForTemplateTest(int64(9223372036854775807)), NoSSEHeader: pointerForTemplateTest(false)}, Hysteria: &transport.HysteriaSettings{Auth: "auth-secret", Masquerade: &transport.HysteriaMasqueradeSettings{Type: pointerForTemplateTest("file"), Dir: pointerForTemplateTest("/fixture"), Headers: pointerForTemplateTest(map[string]string{"secret": "hidden"})}}}
			c.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{Certificates: []security.TLSCertificate{{CertificateFile: "/fixture/cert", KeyFile: "/fixture/key", OCSPStapling: ^uint64(0)}}, ALPN: []string{"h3", "h2", "h3"}}, Reality: &security.RealitySettings{PrivateKey: "private-secret", Target: "https://secret@host", ShortIDs: []string{"b", "a"}}}
			c.FinalMask = advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{Type: "header-http", Settings: pointerForTemplateTest(json.RawMessage(`{"max":18446744073709551615}`))}}}
			c.XMUX = advanced.XMUXConfig{HKeepAlivePeriod: 9223372036854775807}
			original := patchDraftThroughRouter(t, router, ids[0], source)
			target := draftCompileDocument()
			target.Inbounds[0].ID = "inbound-1"
			target.Outbounds = append(target.Outbounds, target.Outbounds[0])
			target.Outbounds[1].ID = "dialer-id"
			target.Outbounds[1].Tag = "dialer-tag"
			before := patchDraftThroughRouter(t, router, ids[1], target)
			_, err := controller.Services.ClientCreator.CreateClient(context.Background(), clients.GlobalClient{ID: "reserved-client", Name: "reserved", Email: "reserved@example.test", VLESSUUID: "0fe93d12-8f42-4e5e-9fa7-94cbd691fb59", HY2Auth: "fixture-auth", XrayUserStatIdentity: "fixture-stat"})
			if err != nil {
				t.Fatal(err)
			}
			// Actual disabled binding reserves missing IDs. No source/client identity read is needed.
			if _, err := db.Exec(`INSERT INTO node_client_bindings(node_id,client_id,inbound_ids,enabled,created_at,updated_at) VALUES(?, 'reserved-client', '["inbound-2","inbound-4","inbound-2",""]',0,'2026-10-09T00:00:00Z','2026-10-09T00:00:00Z')`, ids[1]); err != nil {
				t.Fatal(err)
			}
			body := inboundTemplateBody(ids[0], c.ID)
			v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", body)
			preview, _ := json.Marshal(v)
			for _, hidden := range []string{"outbound_id", "dependency_required", "auth-secret", "private-secret", "opaque-secret", "source-secret"} {
				if strings.Contains(string(preview), hidden) {
					t.Fatalf("unsafe view %s", hidden)
				}
			}
			var payload []byte
			db.QueryRow(`SELECT payload FROM templates WHERE id=?`, v.ID).Scan(&payload)
			var snap templates.InboundSnapshot
			if err := json.Unmarshal(payload, &snap); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(snap.Inbound, original.Document.Inbounds[0]) {
				t.Fatal("typed snapshot differs")
			}
			source.Inbounds[0].Port = 15444
			patchDraftThroughRouter(t, router, ids[0], source)
			first := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", inboundInstanceBody(ids[1], "first", 15445, "dialer-id"))
			want := original.Document.Inbounds[0]
			want.ID = "inbound-3"
			want.Tag = "first"
			want.Port = 15445
			want.DefaultOutboundID = "draft-compile-outbound"
			want.Sockopt.DialerProxy = "dialer-tag"
			expected := before.Document
			expected.Inbounds = append(expected.Inbounds, want)
			if first.InboundID != "inbound-3" || first.OutboundID != "" || first.TemplateVersion != 1 || first.Draft.Version != before.Version+1 || !reflect.DeepEqual(first.Draft.Document, expected) {
				t.Fatal("instance or target preservation differs")
			}
			update := bindingRequest[templates.TemplateView](t, router, "PATCH", "/api/v1/templates/"+v.ID, body)
			if update.Version != 2 || update.CreatedAt != v.CreatedAt {
				t.Fatal("version metadata differs")
			}
			second := bindingRequest[templates.InstantiateResult](t, router, "POST", "/api/v1/templates/"+v.ID+"/instantiate", inboundInstanceBody(ids[1], "second", 15446, "dialer-id"))
			if second.InboundID != "inbound-5" || second.TemplateVersion != 2 || !reflect.DeepEqual(second.Draft.Document.Inbounds[1], want) {
				t.Fatal("current version or old instance changed")
			}
			if _, err := db.Exec(`CREATE TRIGGER inbound_template_failure BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'inbound_template_save_cause'); END`); err != nil {
				t.Fatal(err)
			}
			zero, err := controller.Services.TemplateService.InstantiateTemplate(context.Background(), v.ID, templates.InstantiateInput{Type: "inbound", TargetNodeID: ids[1], Tag: "failed", Port: 15447, DefaultOutboundID: "draft-compile-outbound", DialerProxyOutboundID: "dialer-id"})
			if err == nil || !strings.Contains(err.Error(), "inbound_template_save_cause") || !reflect.DeepEqual(zero, templates.InstantiateResult{}) {
				t.Fatal("save failure cause/zero result differs")
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/templates/"+v.ID+"/instantiate", strings.NewReader(inboundInstanceBody(ids[1], "failed", 15447, "dialer-id"))))
			if rec.Code != 500 || strings.Contains(rec.Body.String(), `"data"`) {
				t.Fatal("save failure wire differs")
			}
			after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
			if !reflect.DeepEqual(after.Draft, second.Draft) {
				t.Fatal("save failure committed")
			}
			var refs string
			var enabled int
			db.QueryRow(`SELECT inbound_ids,enabled FROM node_client_bindings WHERE node_id=?`, ids[1]).Scan(&refs, &enabled)
			if refs != `["inbound-2","inbound-4","inbound-2",""]` || enabled != 0 {
				t.Fatal("binding changed")
			}
			bindingRequest[templates.DeleteReport](t, router, "DELETE", "/api/v1/templates/"+v.ID, "")
		})
	}
}

// A caller transaction publishes uncommitted template/target/Binding changes,
// then fails after a real SaveTx. Both reads and rollback must use that transaction.
type inboundTemplateRunner func(context.Context, func(*sql.Tx) error) error

func (fn inboundTemplateRunner) WithTx(ctx context.Context, work func(*sql.Tx) error) error {
	return fn(ctx, work)
}

type inboundTemplateReadOnlyBindings struct {
	read func(context.Context, *sql.Tx, string) ([]clients.NodeClientBinding, error)
}

func (r inboundTemplateReadOnlyBindings) ListBindingsByNodeTx(ctx context.Context, tx *sql.Tx, id string) ([]clients.NodeClientBinding, error) {
	return r.read(ctx, tx, id)
}
func TestInboundTemplateReadsUncommittedCallerStateAndRollsBack(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	ctx := context.Background()
	source := draftCompileDocument()
	source.Inbounds[0].Sockopt.DialerProxy = ""
	patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	target.Inbounds[0].ID = "inbound-1"
	before := patchDraftThroughRouter(t, router, ids[1], target)
	view := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", inboundTemplateBody(ids[0], source.Inbounds[0].ID))
	transactor := storecore.NewTransactor(db)
	dr := storedrafts.NewRepository(db, transactor)
	tr := storetemplates.NewRepository(db, transactor)
	cr := storeclients.NewRepository(db, transactor)
	if _, err := controller.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: "uncommitted-client", Name: "uncommitted", Email: "tx@example.test", VLESSUUID: "aa9d88f1-6d09-4d06-87e0-238f83677f0a", HY2Auth: "tx-auth", XrayUserStatIdentity: "tx-stat"}); err != nil {
		t.Fatal(err)
	}
	cause := errors.New("caller commit failure")
	calls := 0
	runner := inboundTemplateRunner(func(ctx context.Context, work func(*sql.Tx) error) error {
		return transactor.WithTx(ctx, func(tx *sql.Tx) error {
			current, err := tr.GetTx(ctx, tx, view.ID)
			if err != nil {
				return err
			}
			var snap templates.InboundSnapshot
			if err = json.Unmarshal(current.Payload, &snap); err != nil {
				return err
			}
			snap.Version = 7
			current.Payload, _ = json.Marshal(snap)
			if _, err = tr.UpdateTx(ctx, tx, current); err != nil {
				return err
			}
			d, err := dr.GetTx(ctx, tx, ids[1])
			if err != nil {
				return err
			}
			d.Document.Outbounds[0].ID = "uncommitted-default"
			if _, err = dr.SaveTx(ctx, tx, d); err != nil {
				return err
			}
			if _, err = cr.UpsertBindingTx(ctx, tx, clients.NodeClientBinding{NodeID: ids[1], ClientID: "uncommitted-client", InboundIDs: []string{"inbound-2", "inbound-3", "inbound-4"}, Enabled: false}); err != nil {
				return err
			}
			if err = work(tx); err != nil {
				return err
			}
			saved, err := dr.GetTx(ctx, tx, ids[1])
			if err != nil {
				return err
			}
			if saved.Version != before.Version+1 || saved.Document.Inbounds[1].DefaultOutboundID != "uncommitted-default" || saved.Document.Inbounds[1].ID != "inbound-5" {
				t.Fatal("uncommitted target not consumed")
			}
			return cause
		})
	})
	// This reader adds no writer surface and verifies the exact transaction by
	// reading its uncommitted template version before returning occupied IDs.
	reader := inboundTemplateReadOnlyBindings{read: func(ctx context.Context, tx *sql.Tx, node string) ([]clients.NodeClientBinding, error) {
		calls++
		if node != ids[1] {
			t.Fatal("source membership read")
		}
		v, err := tr.GetTx(ctx, tx, view.ID)
		if err != nil {
			return nil, err
		}
		var s templates.InboundSnapshot
		json.Unmarshal(v.Payload, &s)
		if s.Version != 7 {
			t.Fatal("Binding reader not in caller tx")
		}
		bindings, err := cr.ListBindingsByNodeTx(ctx, tx, node)
		if err != nil {
			return nil, err
		}
		if len(bindings) != 1 || bindings[0].ClientID != "uncommitted-client" {
			t.Fatal("uncommitted Binding not consumed")
		}
		return bindings, nil
	}}
	result, err := templates.NewService(runner, dr, tr, reader).InstantiateTemplate(ctx, view.ID, templates.InstantiateInput{Type: "inbound", TargetNodeID: ids[1], Tag: "uncommitted", Port: 25443, DefaultOutboundID: "uncommitted-default"})
	if !errors.Is(err, cause) || !reflect.DeepEqual(result, templates.InstantiateResult{}) || calls != 1 {
		t.Fatal("caller failure/zero result/read count differs")
	}
	after, _ := dr.GetOrCreate(ctx, ids[1])
	if !reflect.DeepEqual(after, before) {
		t.Fatal("caller writes partially committed")
	}
	bindings, _ := cr.ListBindingsByNode(ctx, ids[1])
	if len(bindings) != 0 {
		t.Fatal("uncommitted Binding persisted")
	}
	current, _ := controller.Services.TemplateService.GetTemplate(ctx, view.ID)
	if current.Version != 1 {
		t.Fatal("uncommitted template persisted")
	}
}

func TestInboundTemplateDomainFailuresDoNotInitializeOrWrite(t *testing.T) {
	_, db, controller, ids := inboundCopyFixture(t)
	router := httpapi.BuildRouter(controller.Services)
	ctx := context.Background()
	source := draftCompileDocument()
	source.Inbounds[0].Sockopt.DialerProxy = "source-tag"
	patchDraftThroughRouter(t, router, ids[0], source)
	target := draftCompileDocument()
	target.Inbounds[0].ID = "inbound-1"
	before := patchDraftThroughRouter(t, router, ids[1], target)
	v := bindingRequest[templates.TemplateView](t, router, "POST", "/api/v1/templates", inboundTemplateBody(ids[0], source.Inbounds[0].ID))
	input := templates.InstantiateInput{Type: "inbound", TargetNodeID: ids[1], Tag: "new", Port: 25443, DefaultOutboundID: "draft-compile-outbound", DialerProxyOutboundID: "draft-compile-outbound"}
	for _, tc := range []struct {
		input templates.InstantiateInput
		code  derrors.Code
	}{
		{templates.InstantiateInput{TargetNodeID: ids[1], Tag: "new"}, derrors.CodeInvalid},
		{func() templates.InstantiateInput { x := input; x.Port = 0; return x }(), derrors.CodeInvalid},
		{func() templates.InstantiateInput { x := input; x.Port = 65536; return x }(), derrors.CodeInvalid},
		{func() templates.InstantiateInput { x := input; x.Tag = target.Inbounds[0].Tag; return x }(), derrors.CodeConflict},
		{func() templates.InstantiateInput { x := input; x.Port = target.Inbounds[0].Port; return x }(), derrors.CodeConflict},
		{func() templates.InstantiateInput { x := input; x.TargetNodeID = "missing-target"; return x }(), derrors.CodeNotFound},
		{func() templates.InstantiateInput { x := input; x.DefaultOutboundID = "missing"; return x }(), derrors.CodeInvalid},
		{func() templates.InstantiateInput { x := input; x.DialerProxyOutboundID = "missing"; return x }(), derrors.CodeNotFound},
		{func() templates.InstantiateInput { x := input; x.DialerProxyOutboundID = ""; return x }(), derrors.CodeInvalid},
	} {
		got, err := controller.Services.TemplateService.InstantiateTemplate(ctx, v.ID, tc.input)
		code, _ := derrors.CodeOf(err)
		if code != tc.code || !reflect.DeepEqual(got, templates.InstantiateResult{}) {
			t.Fatalf("failure %s result %#v error %v", tc.code, got, err)
		}
	}
	for _, in := range []templates.TemplateInput{{Type: "inbound", Name: "n", SourceNodeID: "missing-source", SourceInboundID: "i"}, {Type: "inbound", Name: "n", SourceNodeID: ids[0], SourceInboundID: "missing-inbound"}} {
		got, err := controller.Services.TemplateService.CreateTemplate(ctx, in)
		code, _ := derrors.CodeOf(err)
		if code != derrors.CodeNotFound || !reflect.DeepEqual(got, templates.TemplateView{}) {
			t.Fatal("missing saved source result differs")
		}
	}
	after := bindingRequest[drafts.DraftView](t, router, "GET", "/api/v1/nodes/"+ids[1]+"/draft", "")
	if !reflect.DeepEqual(after.Draft, before) {
		t.Fatal("failure wrote target")
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id IN ('missing-source','missing-target')`).Scan(&count); err != nil || count != 0 {
		t.Fatal("missing source/target initialized")
	}
	target.Outbounds = append(target.Outbounds, target.Outbounds[0])
	patchDraftThroughRouter(t, router, ids[1], target)
	if _, err := controller.Services.TemplateService.InstantiateTemplate(ctx, v.ID, input); err == nil {
		t.Fatal("ambiguous dialer accepted")
	}
	source.Inbounds = append(source.Inbounds, source.Inbounds[0])
	patchDraftThroughRouter(t, router, ids[0], source)
	if _, err := controller.Services.TemplateService.CreateTemplate(ctx, templates.TemplateInput{Type: "inbound", Name: "n", SourceNodeID: ids[0], SourceInboundID: source.Inbounds[0].ID}); err == nil {
		t.Fatal("ambiguous source accepted")
	}
}
