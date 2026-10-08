package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestHysteriaAuthSaveReopenCompile(t *testing.T) {
	ctx := context.Background()
	const nodeID = "node-auth-1920"
	path := t.TempDir() + "/controller.db"
	open := func() *sql.DB {
		db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
		if err != nil {
			t.Fatal(err)
		}
		return db
	}
	db := open()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	seedPreviewNode(t, ctx, db, tx, nodeID)
	clients := storeclients.NewRepository(db, tx)
	client := controllerclients.GlobalClient{ID: "auth-client", Name: "display", Email: "display@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111920", HY2Auth: "managed-hy2", XrayUserStatIdentity: "stable-stat@example.test"}
	if _, err := clients.Create(ctx, client); err != nil {
		t.Fatal(err)
	}
	binding := controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: client.ID, InboundIDs: []string{"managed-in"}, Enabled: true}
	if _, err := clients.UpsertBinding(ctx, binding); err != nil {
		t.Fatal(err)
	}
	var patch controllerdrafts.Patch
	if err := json.Unmarshal([]byte(`{"inbounds":[{"id":"managed-in","tag":"managed-in","protocol":"hysteria2","listen":"127.0.0.1","port":19201,"default_outbound_id":"upstream-out","protocol_config":{"version":2},"transport":{"Kind":"hysteria","Hysteria":{"Version":2,"UDPIdleTimeout":0,"Auth":"stored-inbound-only"}},"security":{"Kind":"tls","TLS":{"ServerName":"entry.example.test"}}}],"outbounds":[{"id":"upstream-out","tag":"upstream-out","protocol":"hysteria2","hysteria2":{"version":2,"address":"upstream.example.test","port":443,"transport":{"Kind":"hysteria","Hysteria":{"Version":2,"UDPIdleTimeout":0,"Auth":" raw upstream "}},"security":{"Kind":"tls","TLS":{"ServerName":"upstream.example.test"}}}}],"core":{"core_type":"xray","target_version":"26.7.28","api_address":"127.0.0.1:19202"}}`), &patch); err != nil {
		t.Fatal(err)
	}
	saved, err := controllerdrafts.NewPatchService(storedrafts.NewRepository(db, tx)).PatchDraft(ctx, nodeID, patch)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = open()
	defer db.Close()
	tx = storecore.NewTransactor(db)
	repo := storedrafts.NewRepository(db, tx)
	clients = storeclients.NewRepository(db, tx)
	view, err := controllerdrafts.NewGetService(repo, controllerclients.NewNodeClientListReader(clients)).GetOrCreateDraft(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(view.Draft, saved) {
		t.Fatal("reopen lost typed Auth", err)
	}
	before := previewTotalChanges(t, db)
	frozen, err := controllerdrafts.NewPreviewService(tx, repo, clients).CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(frozen.Draft, saved) || len(frozen.Clients) != 1 || !reflect.DeepEqual(frozen.Bindings[0].InboundIDs, binding.InboundIDs) {
		t.Fatal("frozen identity/binding changed")
	}
	root := decodePreviewJSON(t, frozen.Compiled.JSON).(map[string]any)
	in := findPreviewInbound(t, root, "managed-in")
	hs := in["streamSettings"].(map[string]any)["hysteriaSettings"].(map[string]any)
	if _, exists := hs["auth"]; exists {
		t.Fatal("shared saved inbound Auth leaked to wire")
	}
	assertPreviewClient(t, in, client.XrayUserStatIdentity, "", client.HY2Auth)
	out := root["outbounds"].([]any)[0].(map[string]any)
	settings := out["streamSettings"].(map[string]any)["hysteriaSettings"].(map[string]any)
	if settings["auth"] != " raw upstream " || settings["udpIdleTimeout"] != json.Number("60") {
		t.Fatal("outbound Auth/default timeout lost")
	}
	if frozen.Draft.Document.Outbounds[0].Hysteria2.Transport.Hysteria.UDPIdleTimeout != 0 || previewTotalChanges(t, db) != before {
		t.Fatal("Compile rewrote saved Draft")
	}
}
