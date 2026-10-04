package app

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// Actual BuildController/router, production migrations and SQLite. The
// optional evidence directory retains this test's dedicated DB and outputs.
// Node Apply and embedded SPA interaction belong to PM's production check.
func TestDraftXHTTPFieldsProductionSaveReopenCompile(t *testing.T) {
	ctx := context.Background()
	dir := os.Getenv("XUI_XHTTP_EVIDENCE_DIR")
	if dir == "" {
		dir = t.TempDir()
	} else {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	databasePath := filepath.Join(dir, "controller.db")
	db, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: databasePath, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec := controllercredentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef"))
	if codec.IsErr() {
		t.Fatal(codec.Err())
	}
	deps := Dependencies{DB: db, SecretCodec: codec.Value(), SPA: http.NotFoundHandler(), HTTPServer: NewNetHTTPServer("127.0.0.1:0")}
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = controller.connectionManager.Close() }()
	credential, err := controller.Services.CredentialCreator.CreateCredential(ctx, controllercredentials.CreateCredentialInput{Name: "xhttp1859", Type: controllercredentials.CredentialKindPassword, Username: "fixture", Secret: []byte("synthetic-test-fixture")})
	if err != nil {
		t.Fatal(err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, controllernodes.CreateNodeInput{Alias: "xhttp1859", Host: "127.0.0.1", Port: 9, Credential: credential.ID})
	if err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	revisions := storedrafts.NewRepository(db, tx)
	const clientID = "xhttp1859-client"
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: clientID, Name: "XHTTP fixture", Email: "display@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "synthetic-hy2-fixture", XrayUserStatIdentity: "xhttp1859-stat"}); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: node.ID, ClientID: clientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(controller.Services)
	document := draftCompileDocument()
	document.Inbounds[0].Transport = transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "auto"}}
	patchDraftThroughRouter(t, router, node.ID, document)
	// Pre-arranged history/applied state proves preservation, not Node Apply.
	frozen, err := controllerdrafts.NewPreviewService(tx, revisions, clients).CompileFrozen(ctx, node.ID)
	if err != nil {
		t.Fatal(err)
	}
	revision, err := controllerdrafts.NewRevisionService(revisions).CreateRevision(ctx, frozen)
	if err != nil {
		t.Fatal(err)
	}
	if err := revisions.SetAppliedRevision(ctx, node.ID, revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	seedRestoreTraffic(t, db, node.ID, clientID)
	beforeSave := clientDeleteDatabaseSnapshot(t, db, true)
	var settings transport.XHTTPSettings
	const authored = `{"Host":"xhttp.example.test","Path":"authored/path?keep=yes","Mode":"packet-up","Headers":{"X-Authored":"kept"},"XPaddingBytes":"128-64","XPaddingObfsMode":true,"XPaddingKey":"padding1859","XPaddingHeader":"X-Padding1859","XPaddingPlacement":"header","XPaddingMethod":"tokenish","SessionIDPlacement":"cookie","SessionIDKey":"session1859","SessionIDTable":"Base62","SessionIDLength":"8-7","SeqPlacement":"query","SeqKey":"seq1859","UplinkDataPlacement":"header","UplinkDataKey":"X-Data1859","UplinkHTTPMethod":"gEt","UplinkChunkSize":2048,"NoGRPCHeader":false,"NoSSEHeader":true,"ScMaxEachPostBytes":1000000,"ScMinPostsIntervalMs":"+007","ScMaxBufferedPosts":30,"ScStreamUpServerSecs":"20-10","ServerMaxHeaderBytes":8192}`
	if err := json.Unmarshal([]byte(authored), &settings); err != nil {
		t.Fatal(err)
	}
	document.Inbounds[0].Transport.XHTTP = &settings
	document.Inbounds[0].XMUX = advanced.XMUXConfig{MaxConnections: "3-5", CMaxReuseTimes: "6-7", HMaxRequestTimes: "600-900", HMaxReusableSecs: "1800-3000", HKeepAlivePeriod: 10}
	saved := patchDraftThroughRouter(t, router, node.ID, document)
	afterSave := clientDeleteDatabaseSnapshot(t, db, true)
	delete(beforeSave, "node_drafts")
	delete(afterSave, "node_drafts")
	if !reflect.DeepEqual(beforeSave, afterSave) {
		t.Fatal("PATCH changed other state")
	}
	if saved.LastAppliedRevision != revision.RevisionID || !reflect.DeepEqual(saved.Document.Inbounds[0].Transport.XHTTP, &settings) {
		t.Fatal("saved values/applied differ")
	}
	status, view, apiErr := getDraftThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(view.Draft, saved) || len(view.NodeClients) != 1 {
		t.Fatal("GET lost saved data or real binding")
	}
	if err := controller.connectionManager.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = OpenControllerDB(ctx, ControllerConfig{DatabasePath: databasePath, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	deps.DB = db
	controller, err = BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(controller.Services)
	status, view, apiErr = getDraftThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(view.Draft, saved) {
		t.Fatal("reopen lost values")
	}
	beforeCompile := clientDeleteDatabaseSnapshot(t, db, true)
	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil {
		t.Fatalf("compile %d %v", status, apiErr)
	}
	var final map[string]any
	if err := json.Unmarshal(compiled.JSON, &final); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(final, compiled.Config) {
		t.Fatal("Config and JSON differ")
	}
	inbound := final["inbounds"].([]any)[1].(map[string]any)
	actual := inbound["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)
	const expected = `{"host":"xhttp.example.test","path":"authored/path?keep=yes","mode":"packet-up","headers":{"X-Authored":"kept"},"xPaddingBytes":"128-64","xPaddingObfsMode":true,"xPaddingKey":"padding1859","xPaddingHeader":"X-Padding1859","xPaddingPlacement":"header","xPaddingMethod":"tokenish","sessionIDPlacement":"cookie","sessionIDKey":"session1859","sessionIDTable":"Base62","sessionIDLength":"8-7","seqPlacement":"query","seqKey":"seq1859","uplinkDataPlacement":"header","uplinkDataKey":"X-Data1859","uplinkHTTPMethod":"gEt","uplinkChunkSize":2048,"noGRPCHeader":false,"noSSEHeader":true,"scMaxEachPostBytes":1000000,"scMinPostsIntervalMs":"+007","scMaxBufferedPosts":30,"scStreamUpServerSecs":"20-10","serverMaxHeaderBytes":8192}`
	var want map[string]any
	json.Unmarshal([]byte(expected), &want)
	xmuxRaw, _ := json.Marshal(document.Inbounds[0].XMUX)
	var xmux map[string]any
	json.Unmarshal(xmuxRaw, &xmux)
	want["xmux"] = xmux
	if !reflect.DeepEqual(actual, want) {
		t.Fatalf("final XHTTP fields differ: %v", actual)
	}
	if len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != clientID || compiled.ClientIdentities[0].CoreEmail != "xhttp1859-stat" || len(compiled.InboundBindings) != 1 || compiled.InboundBindings[0].ClientIDs[0] != clientID || len(compiled.OutboundIdentities) != 1 {
		t.Fatal("maps lost actual identity/binding")
	}
	if !reflect.DeepEqual(compiled.Trace["inbound"]["draft-compile-inbound"], []string{"/inbounds/1"}) || !reflect.DeepEqual(compiled.Trace["client"][clientID], []string{"/inbounds/1/settings/clients/0"}) {
		t.Fatal("trace did not point into final JSON")
	}
	if !reflect.DeepEqual(beforeCompile, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("Compile wrote state")
	}
	writeEvidence := func(name string, value any) {
		t.Helper()
		if os.Getenv("XUI_XHTTP_EVIDENCE_DIR") == "" {
			return
		}
		raw, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeEvidence("saved.json", saved)
	writeEvidence("compiled.json", compiled)
	writeEvidence("final.json", json.RawMessage(compiled.JSON))
	writeEvidence("state-before-compile.json", beforeCompile)
	// New field failure must keep the authored saved state and no artifact.
	document.Inbounds[0].Transport.XHTTP.Mode = "stream-up"
	patchDraftThroughRouter(t, router, node.ID, document)
	beforeFailure := clientDeleteDatabaseSnapshot(t, db, true)
	status, zero, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	if status != 500 || apiErr == nil || !reflect.DeepEqual(zero, httpdrafts.CompileDraftResponse{}) {
		t.Fatal("invalid placement returned artifact", status, apiErr)
	}
	if !reflect.DeepEqual(beforeFailure, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("failed Compile wrote state")
	}
	writeEvidence("failed-compile.json", apiErr)
	// Old Mode-only persisted carrier remains consumable without new defaults.
	document.Inbounds[0].Transport.XHTTP = &transport.XHTTPSettings{}
	patchDraftThroughRouter(t, router, node.ID, document)
	status, old, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil {
		t.Fatal("old carrier no longer compiles")
	}
	var oldJSON map[string]any
	json.Unmarshal(old.JSON, &oldJSON)
	oldFields := oldJSON["inbounds"].([]any)[1].(map[string]any)["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)
	if len(oldFields) != 2 || oldFields["mode"] != "auto" {
		t.Fatal("old carrier acquired defaults", oldFields)
	}
}
