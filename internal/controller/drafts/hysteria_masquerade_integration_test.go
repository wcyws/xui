package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestHysteriaMasqueradeJSONSaveReopenCompile(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-hysteria-masquerade-1865"
	directory := t.TempDir()
	// A verification run can retain the actual DB and artifacts for PM review.
	if evidence := os.Getenv("XUI_HYSTERIA_EVIDENCE_DIR"); evidence != "" {
		var err error
		directory, err = os.MkdirTemp(evidence, "same-db-")
		if err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(directory, "controller.db")
	open := func() *sql.DB {
		db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		return db
	}
	db := open()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	seedPreviewNode(t, ctx, db, tx, nodeID)
	clients := storeclients.NewRepository(db, tx)
	client := controllerclients.GlobalClient{ID: "masquerade-client", Name: "display-name", Email: "display@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111865", HY2Auth: "test-only-hy2-1865", XrayUserStatIdentity: "masquerade-stat@example.test"}
	if _, err := clients.Create(ctx, client); err != nil {
		t.Fatal(err)
	}
	binding := controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: client.ID, InboundIDs: []string{"masquerade-hy2"}, Enabled: true}
	if _, err := clients.UpsertBinding(ctx, binding); err != nil {
		t.Fatal(err)
	}
	repository := storedrafts.NewRepository(db, tx)
	const body = `{"inbounds":[{"id":"masquerade-hy2","tag":"masquerade-hy2","protocol":"hysteria2","listen":"127.0.0.1","port":18465,"default_outbound_id":"masquerade-direct","protocol_config":{"version":2},"transport":{"Kind":"hysteria","Hysteria":{"Version":2,"UDPIdleTimeout":0,"Masquerade":{"Type":"StRiNg","Dir":"relative/site","URL":"https://example.test/keep","RewriteHost":false,"Insecure":true,"Content":"1865 authored body\n","Headers":{"X-Masquerade":"authored"},"StatusCode":703}}},"security":{"Kind":"tls","TLS":{"ServerName":"masquerade.example.test"}}}],"outbounds":[{"id":"masquerade-direct","tag":"masquerade-direct","protocol":"freedom","freedom":{"DomainStrategy":"UseIPv4"}}],"core":{"core_type":"xray","target_version":"26.7.28","api_address":"127.0.0.1:19465"}}`
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/nodes/"+nodeID+"/draft", strings.NewReader(body))
	request.SetPathValue("id", nodeID)
	response := httptest.NewRecorder()
	if err := httpdrafts.NewPatchHandler(controllerdrafts.NewPatchService(repository)).HandlePatchDraft(response, request); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK {
		t.Fatalf("PATCH status = %d", response.Code)
	}
	var envelope struct {
		Data controllerdrafts.Draft `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	saved := envelope.Data
	if saved.Version != 2 || saved.Document.Inbounds[0].Transport.Hysteria.UDPIdleTimeout != 0 {
		t.Fatal("Save changed version or timeout")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = open()
	defer db.Close()
	tx = storecore.NewTransactor(db)
	repository = storedrafts.NewRepository(db, tx)
	clients = storeclients.NewRepository(db, tx)
	view, err := controllerdrafts.NewGetService(repository, controllerclients.NewNodeClientListReader(clients)).GetOrCreateDraft(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(view.Draft, saved) {
		t.Fatal("same DB reopen changed saved Document", err)
	}
	getRequest := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID+"/draft", nil)
	getRequest.SetPathValue("id", nodeID)
	getResponse := httptest.NewRecorder()
	if err := httpdrafts.NewGetHandler(controllerdrafts.NewGetService(repository, controllerclients.NewNodeClientListReader(clients))).HandleGetDraft(getResponse, getRequest); err != nil {
		t.Fatal(err)
	}
	var getEnvelope struct {
		Data controllerdrafts.DraftView `json:"data"`
	}
	if err := json.Unmarshal(getResponse.Body.Bytes(), &getEnvelope); err != nil || getResponse.Code != 200 || !reflect.DeepEqual(getEnvelope.Data.Draft, saved) {
		t.Fatal("GET lost saved typed document", err)
	}
	changes := previewTotalChanges(t, db)
	preview := controllerdrafts.NewPreviewService(tx, repository, clients)
	frozen, err := preview.CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(frozen.Draft, saved) || len(frozen.Clients) != 1 || frozen.Clients[0].HY2Auth != client.HY2Auth || len(frozen.Bindings) != 1 || !reflect.DeepEqual(frozen.Bindings[0].InboundIDs, binding.InboundIDs) {
		t.Fatal("Frozen source/auth/Binding differs")
	}
	root := decodePreviewJSON(t, frozen.Compiled.JSON).(map[string]any)
	if !reflect.DeepEqual(root, previewConfigTree(t, frozen.Compiled.Config)) {
		t.Fatal("Config and JSON differ")
	}
	hy2 := findPreviewInbound(t, root, "masquerade-hy2")
	stream := hy2["streamSettings"].(map[string]any)["hysteriaSettings"].(map[string]any)
	want := decodePreviewJSON(t, []byte(`{"version":2,"udpIdleTimeout":60,"masquerade":{"type":"StRiNg","dir":"relative/site","url":"https://example.test/keep","rewriteHost":false,"insecure":true,"content":"1865 authored body\n","headers":{"X-Masquerade":"authored"},"statusCode":703}}`))
	if !reflect.DeepEqual(stream, want) {
		t.Fatal("final JSON lost eight fields, presence or output timeout")
	}
	assertPreviewClient(t, hy2, client.XrayUserStatIdentity, "", client.HY2Auth)
	if !reflect.DeepEqual(frozen.Compiled.ClientIdentities, []compiler.ClientIdentity{{ClientID: client.ID, CoreEmail: client.XrayUserStatIdentity}}) || !reflect.DeepEqual(frozen.Compiled.InboundBindings, []compiler.InboundBinding{{InboundID: "masquerade-hy2", Tag: "masquerade-hy2", Protocol: "hysteria", ClientIDs: []string{client.ID}}}) {
		t.Fatal("maps differ from actual identity/Binding")
	}
	for _, entry := range []struct{ kind, id string }{{"node", nodeID}, {"inbound", "masquerade-hy2"}, {"outbound", "masquerade-direct"}, {"client", client.ID}} {
		pointers := frozen.Compiled.Trace[entry.kind][entry.id]
		if len(pointers) != 1 {
			t.Fatalf("missing Trace %s/%s", entry.kind, entry.id)
		}
		if _, ok := resolvePreviewJSONPointer(root, pointers[0]); !ok {
			t.Fatal("Trace does not resolve")
		}
	}
	compileRequest := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/"+nodeID+"/draft/compile", strings.NewReader(`{}`))
	compileRequest.SetPathValue("id", nodeID)
	compileResponse := httptest.NewRecorder()
	if err := httpdrafts.NewCompileHandler(preview).HandleCompileDraft(compileResponse, compileRequest); err != nil {
		t.Fatal(err)
	}
	var compiledEnvelope struct {
		Data httpdrafts.CompileDraftResponse `json:"data"`
	}
	if err := json.Unmarshal(compileResponse.Body.Bytes(), &compiledEnvelope); err != nil || compileResponse.Code != 200 || string(compiledEnvelope.Data.JSON) != string(frozen.Compiled.JSON) || !reflect.DeepEqual(compiledEnvelope.Data.Trace, frozen.Compiled.Trace) || !reflect.DeepEqual(compiledEnvelope.Data.ClientIdentities, frozen.Compiled.ClientIdentities) || !reflect.DeepEqual(compiledEnvelope.Data.InboundBindings, frozen.Compiled.InboundBindings) {
		t.Fatal("HTTP compile lost complete artifact", err)
	}
	if previewTotalChanges(t, db) != changes {
		t.Fatal("GET/Compile wrote DB")
	}
	// Mutable compiled values remain separate from the frozen source Document.
	*frozen.Draft.Document.Inbounds[0].Transport.Hysteria.Masquerade.Content = "changed source"
	(*frozen.Draft.Document.Inbounds[0].Transport.Hysteria.Masquerade.Headers)["X-Masquerade"] = "changed source"
	if !reflect.DeepEqual(previewConfigTree(t, frozen.Compiled.Config), root) {
		t.Fatal("compiled values alias frozen source")
	}
	readBack, err := repository.GetOrCreate(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(readBack, saved) {
		t.Fatal("Compile changed persisted Draft", err)
	}
	if os.Getenv("XUI_HYSTERIA_EVIDENCE_DIR") != "" {
		for name, value := range map[string][]byte{"patch-request.json": []byte(body), "patch-response.json": response.Body.Bytes(), "get-response.json": getResponse.Body.Bytes(), "compile-response.json": compileResponse.Body.Bytes(), "compiled.json": frozen.Compiled.JSON} {
			if err := os.WriteFile(filepath.Join(directory, name), value, 0600); err != nil {
				t.Fatal(err)
			}
		}
		t.Logf("retained same-DB artifacts: %s", directory)
	}
	// Saving remains separate from validation; a real renderer failure must
	// return zero overall output without rewriting the authored invalid value.
	invalid := readBack.Document.Inbounds
	typeName := "proxy"
	invalid[0].Transport.Hysteria.Masquerade = &transport.HysteriaMasqueradeSettings{Type: &typeName}
	bad, err := controllerdrafts.NewPatchService(repository).PatchDraft(ctx, nodeID, controllerdrafts.Patch{Inbounds: &invalid})
	if err != nil {
		t.Fatal(err)
	}
	changes = previewTotalChanges(t, db)
	zero, err := preview.CompileFrozen(ctx, nodeID)
	if err == nil || !reflect.DeepEqual(zero, controllerdrafts.FrozenCompilation{}) || !strings.Contains(err.Error(), "config.hysteria.masquerade.url") {
		t.Fatal("invalid proxy produced artifact or lost finding", err)
	}
	readBack, err = repository.GetOrCreate(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(readBack, bad) || previewTotalChanges(t, db) != changes {
		t.Fatal("failed compile rewrote saved input", err)
	}
}
