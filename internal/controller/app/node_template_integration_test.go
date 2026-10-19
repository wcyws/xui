package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestNodeTemplateRealRootWholeDocumentProfileAndSQLFailure(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	router := httpapi.BuildRouter(c.Services)
	source := ordinaryNodeReuseDocument()
	source.Inbounds[0].ProfileRefs = []ir.ProfileRef{{ProfileID: "missing-profile"}}
	source.Outbounds[0].VLESS.ServiceUUID = "inactive-secret"
	source.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"max":18446744073709551615}`)}
	original := patchDraftThroughRouter(t, router, ids[0], source)
	before := patchDraftThroughRouter(t, router, ids[1], drafts.EmptyDocument())
	view, err := c.Services.TemplateService.CreateTemplate(ctx, templates.TemplateInput{Type: "node", Name: "whole", SourceNodeID: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	input := templates.InstantiateInput{Type: "node", TargetNodeID: ids[1], APIAddress: "127.0.0.1:16102"}
	if _, err = db.Exec(`CREATE TRIGGER node_template_fail BEFORE UPDATE ON node_drafts BEGIN SELECT RAISE(ABORT,'node_template_sql_cause'); END`); err != nil {
		t.Fatal(err)
	}
	result, err := c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	if err == nil || !strings.Contains(err.Error(), "node_template_sql_cause") || !reflect.DeepEqual(result, templates.InstantiateResult{}) {
		t.Fatal("cause/zero result", err)
	}
	t.Logf("real SQLite Save failure retained with zero result: %v", err)
	req := httptest.NewRequest("POST", "/api/v1/templates/"+view.ID+"/instantiate", strings.NewReader(`{"type":"node","target_node_id":"`+ids[1]+`","api_address":"127.0.0.1:16102"}`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 500 || strings.Contains(rec.Body.String(), `"data"`) || !strings.Contains(rec.Body.String(), "request_id") {
		t.Fatal(rec.Code, rec.Body)
	}
	dr := storedrafts.NewRepository(db, core.NewTransactor(db))
	after, _ := dr.GetOrCreate(ctx, ids[1])
	if !reflect.DeepEqual(after, before) {
		t.Fatal("SQL partial target write")
	}
	db.Exec(`DROP TRIGGER node_template_fail`)
	result, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	want := original.Document
	want.Core.APIAddress = input.APIAddress
	if result.Type != "node" || result.InboundID != "" || result.OutboundID != "" || result.Draft.Version != before.Version+1 || result.Draft.CreatedAt != before.CreatedAt || !reflect.DeepEqual(result.Draft.Document, want) {
		t.Fatal("whole document/envelope differs")
	}
	_, profileErr := drafts.NewPreviewService(core.NewTransactor(db), dr, storeclients.NewRepository(db, core.NewTransactor(db))).CompileFrozen(ctx, ids[1])
	if profileErr == nil || !strings.Contains(strings.ToLower(profileErr.Error()), "profile") {
		t.Fatal("missing Profile provider silently repaired", profileErr)
	}

	// Existing configuration, binding (including disabled empty IDs), and missing row are real failures.
	_, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	code, _ := derrors.CodeOf(err)
	if code != derrors.CodeConflict {
		t.Fatal(err)
	}
	patchDraftThroughRouter(t, router, ids[1], drafts.EmptyDocument())
	if _, err = c.Services.ClientCreator.CreateClient(ctx, clients.GlobalClient{ID: "node-guard", Name: "guard", Email: "node-guard@example.test", VLESSUUID: "aa9d88f1-6d09-4d06-87e0-238f83677f0a", HY2Auth: "guard", XrayUserStatIdentity: "guard"}); err != nil {
		t.Fatal(err)
	}
	cr := storeclients.NewRepository(db, core.NewTransactor(db))
	_, err = cr.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: ids[1], ClientID: "node-guard", InboundIDs: []string{}, Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	code, _ = derrors.CodeOf(err)
	if code != derrors.CodeConflict {
		t.Fatal("disabled empty binding accepted", err)
	}
	input.TargetNodeID = "node-missing"
	_, err = c.Services.TemplateService.InstantiateTemplate(ctx, view.ID, input)
	code, _ = derrors.CodeOf(err)
	if code != derrors.CodeNotFound {
		t.Fatal(err)
	}
	var count int
	db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='node-missing'`).Scan(&count)
	if count != 0 {
		t.Fatal("missing row initialized")
	}
}

type nodeProofDrafts struct {
	*storedrafts.Repository
	tx     *sql.Tx
	target string
	saves  int
}

func (r *nodeProofDrafts) GetTx(ctx context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
	if tx != r.tx || id != r.target {
		panic("wrong transaction or source read")
	}
	return r.Repository.GetTx(ctx, tx, id)
}
func (r *nodeProofDrafts) SaveTx(ctx context.Context, tx *sql.Tx, d drafts.Draft) (drafts.Draft, error) {
	if tx != r.tx {
		panic("wrong save transaction")
	}
	r.saves++
	return r.Repository.SaveTx(ctx, tx, d)
}
func TestNodeTemplateCallerCurrentTargetBindingAndSaveShareTransaction(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	router := httpapi.BuildRouter(c.Services)
	patchDraftThroughRouter(t, router, ids[0], draftCompileDocument())
	before := patchDraftThroughRouter(t, router, ids[1], drafts.EmptyDocument())
	view, err := c.Services.TemplateService.CreateTemplate(ctx, templates.TemplateInput{Type: "node", Name: "node", SourceNodeID: ids[0]})
	if err != nil {
		t.Fatal(err)
	}
	txr := core.NewTransactor(db)
	dr := &nodeProofDrafts{Repository: storedrafts.NewRepository(db, txr), target: ids[1]}
	tr := storetemplates.NewRepository(db, txr)
	cr := storeclients.NewRepository(db, txr)
	cause := errors.New("caller failed after real target save")
	bindingReads := 0
	runner := inboundTemplateRunner(func(ctx context.Context, work func(*sql.Tx) error) error {
		return txr.WithTx(ctx, func(tx *sql.Tx) error {
			dr.tx = tx
			current, e := tr.GetTx(ctx, tx, view.ID)
			if e != nil {
				return e
			}
			var s templates.NodeSnapshot
			json.Unmarshal(current.Payload, &s)
			s.Version = 7
			current.Payload, _ = json.Marshal(s)
			if _, e = tr.UpdateTx(ctx, tx, current); e != nil {
				return e
			}
			if _, e = tx.Exec(`UPDATE node_drafts SET draft_version=19 WHERE node_id=?`, ids[1]); e != nil {
				return e
			}
			if e = work(tx); e != nil {
				return e
			}
			saved, e := dr.Repository.GetTx(ctx, tx, ids[1])
			if e != nil {
				return e
			}
			if saved.Version != 20 || saved.Document.Core.APIAddress != "caller-explicit" {
				t.Fatal("uncommitted target not consumed")
			}
			return cause
		})
	})
	reader := inboundTemplateReadOnlyBindings{read: func(ctx context.Context, tx *sql.Tx, node string) ([]clients.NodeClientBinding, error) {
		if tx != dr.tx || node != ids[1] {
			t.Fatal("wrong binding tx/source read")
		}
		bindingReads++
		v, e := tr.GetTx(ctx, tx, view.ID)
		if e != nil {
			return nil, e
		}
		var s templates.NodeSnapshot
		json.Unmarshal(v.Payload, &s)
		if s.Version != 7 {
			t.Fatal("current template not same tx")
		}
		return cr.ListBindingsByNodeTx(ctx, tx, node)
	}}
	result, err := templates.NewService(runner, dr, tr, reader).InstantiateTemplate(ctx, view.ID, templates.InstantiateInput{Type: "node", TargetNodeID: ids[1], APIAddress: "caller-explicit"})
	if !errors.Is(err, cause) || !reflect.DeepEqual(result, templates.InstantiateResult{}) || dr.saves != 1 || bindingReads != 1 {
		t.Fatal("caller rollback/count differs", err, dr.saves, bindingReads)
	}
	after, _ := dr.Repository.GetOrCreate(ctx, ids[1])
	if !reflect.DeepEqual(after, before) {
		t.Fatal("caller prior writes or Save committed")
	}
	current, _ := c.Services.TemplateService.GetTemplate(ctx, view.ID)
	if current.Version != 1 {
		t.Fatal("current template partial commit")
	}
}

// Four matching ordinary outbounds enter the original whole-Document transactions.
func ordinaryNodeReuseDocument() drafts.Document {
	d := draftCompileDocument()
	remote := "6177afcb-e832-49b0-a6a3-489a55ba3121"
	for n, tr := range []transport.Config{
		{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "packet-up"}},
		{Kind: transport.KindWS, WS: &transport.WSSettings{Path: "/ws"}},
		{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: "grpc-service"}},
	} {
		c := drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "ordinary-" + string(tr.Kind), Tag: "ordinary-tag-" + string(tr.Kind), Protocol: ir.ProtocolVLESS, ProtocolConfig: json.RawMessage(`{"integer":18446744073709551615,"order":[2,1],"nil":null}`)}, VLESS: outbound.VLESSConfig{Address: "ordinary.invalid", Port: 30121 + n, ID: &remote, Encryption: "none", Transport: tr, Security: security.SecurityConfig{Kind: security.KindNone}}}
		if tr.Kind == transport.KindXHTTP {
			c.DependencyOutboundID = d.Outbounds[0].ID
			c.Sockopt.DialerProxy = d.Outbounds[0].Tag
			c.VLESS.DownloadSettings = &outbound.XHTTPDownloadSettings{Address: "download.invalid", Port: 30129, Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "stream-one"}}, Security: security.SecurityConfig{Kind: security.KindNone}, Sockopt: &advanced.SockoptConfig{DialerProxy: d.Outbounds[0].Tag}}
		}
		d.Outbounds = append(d.Outbounds, c)
	}
	d.Inbounds[0].DefaultOutboundID = "ordinary-xhttp"
	return d
}

func TestOrdinaryNodeReuseGateThroughProductionService(t *testing.T) {
	_, db, c, ids := inboundCopyFixture(t)
	ctx := context.Background()
	router := httpapi.BuildRouter(c.Services)
	valid := ordinaryNodeReuseDocument()
	valid.Outbounds[0].VLESS = outbound.VLESSConfig{ServiceUUID: "inactive-identity-secret", Address: "inactive-environment.invalid"}
	v := &valid.Outbounds[2]
	v.SendThrough = "source-interface"
	v.Sockopt.Interface = "parent-interface"
	v.VLESS.Security.TLS = &security.TLSSettings{ServerName: "parent-tls.invalid", Certificates: []security.TLSCertificate{{CertificateFile: "/parent.pem", KeyFile: "/parent.key"}}}
	v.VLESS.Security.Reality = &security.RealitySettings{ServerName: "parent-reality.invalid", PrivateKey: "never-in-view"}
	download := v.VLESS.DownloadSettings
	download.Sockopt.Interface = "download-interface"
	download.Security.TLS = &security.TLSSettings{ServerName: "https://auth@hidden.invalid", Certificates: []security.TLSCertificate{{CertificateFile: "/download.pem", KeyFile: "/download.key"}}}
	download.Security.Reality = &security.RealitySettings{ServerName: "download-reality.invalid", PrivateKey: "never-download-in-view"}
	patchDraftThroughRouter(t, router, ids[0], valid)
	input := templates.TemplateInput{Type: "node", Name: "ordinary whole", SourceNodeID: ids[0]}
	view, err := c.Services.TemplateService.CreateTemplate(ctx, input)
	if err != nil {
		t.Fatal(err)
	}
	if view.Counts.Outbounds != len(valid.Outbounds) {
		t.Fatal("whole count")
	}
	expected := map[string]string{
		"Outbound 3 send_through": "source-interface", "Outbound 3 Sockopt interface": "parent-interface",
		"Outbound 3 Upstream address": "ordinary.invalid", "Outbound 3 Upstream port": "30122",
		"Outbound 3 TLS serverName": "parent-tls.invalid", "Outbound 3 Certificate 1 certificateFile": "/parent.pem", "Outbound 3 Certificate 1 keyFile": "/parent.key",
		"Outbound 3 Reality serverName": "parent-reality.invalid", "Outbound 3 Download address": "download.invalid", "Outbound 3 Download port": "30129",
		"Outbound 3 Download Sockopt interface": "download-interface", "Outbound 3 Download TLS serverName": "Configured; value hidden. Inspect in the original editor.",
		"Outbound 3 Download Certificate 1 certificateFile": "/download.pem", "Outbound 3 Download Certificate 1 keyFile": "/download.key", "Outbound 3 Download Reality serverName": "download-reality.invalid",
	}
	counts := map[string]int{}
	for _, hint := range view.Environment {
		counts[hint.Name]++
		if want, ok := expected[hint.Name]; ok && hint.Value != want {
			t.Fatal("environment value", hint)
		}
	}
	for name := range expected {
		if counts[name] != 1 {
			t.Fatal("environment absent/duplicated", name, counts[name])
		}
	}
	wire, _ := json.Marshal(view)
	for _, secret := range []string{"inactive-environment.invalid", "inactive-identity-secret", "never-in-view", "never-download-in-view", "auth@hidden.invalid"} {
		if strings.Contains(string(wire), secret) {
			t.Fatal("unsafe node metadata", secret)
		}
	}

	// Typed ordinary id is unfinished input, not an authentication validator.
	for _, id := range []*string{nil, new(string)} {
		d := ordinaryNodeReuseDocument()
		d.Outbounds[1].VLESS.ID = id
		patchDraftThroughRouter(t, router, ids[0], d)
		if _, err := c.Services.TemplateService.UpdateTemplate(ctx, view.ID, input); err != nil {
			t.Fatal(err)
		}
	}
	var credential string
	if err := db.QueryRow(`SELECT credential_id FROM nodes WHERE id=?`, ids[0]).Scan(&credential); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"internal", "dual", "transport", "security"} {
		t.Run(kind, func(t *testing.T) {
			d := ordinaryNodeReuseDocument()
			v := &d.Outbounds[1].VLESS
			switch kind {
			case "internal":
				v.ServiceUUID = "internal"
				v.ID = nil
			case "dual":
				v.ServiceUUID = "internal"
			case "transport":
				v.Transport.Raw = nil
			case "security":
				v.Security = security.SecurityConfig{Kind: security.KindTLS}
			}
			patchDraftThroughRouter(t, router, ids[0], d)
			before := cloneNodeDraftPolicyRows(t, db)
			if got, err := c.Services.TemplateService.CreateTemplate(ctx, input); !errors.Is(err, derrors.ErrInvalid) || !reflect.DeepEqual(got, templates.TemplateView{}) {
				t.Fatal("node gate", err)
			}
			if got, err := c.Services.NodeCloner.CloneNode(ctx, ids[0], templates.CloneNodeInput{Alias: "rejected", Host: "127.0.0.1", Port: 22, Credential: credential, APIAddress: "127.0.0.1:21121"}); !errors.Is(err, derrors.ErrInvalid) || !reflect.DeepEqual(got, templates.CloneNodeResult{}) {
				t.Fatal("clone gate", err)
			}
			if !reflect.DeepEqual(before, cloneNodeDraftPolicyRows(t, db)) {
				t.Fatal("rejected reuse wrote records")
			}
		})
	}
}
