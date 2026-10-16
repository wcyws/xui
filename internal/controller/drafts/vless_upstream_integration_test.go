package drafts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestVLESSUpstreamSaveReopenFrozenCompile(t *testing.T) {
	ctx := context.Background()
	db, path := openReplaceDB(t)
	tx := storecore.NewTransactor(db)
	nodeID := "vless-upstream-real-chain"
	seedPreviewNode(t, ctx, db, tx, nodeID)
	clients := storeclients.NewRepository(db, tx)
	seedPreviewClientsAndBindings(t, ctx, clients, nodeID)
	repo := storedrafts.NewRepository(db, tx)
	original := previewDocument()
	original.RawPatch = controllerdrafts.RawPatch{}
	_, err := repo.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := controllerdrafts.NewPatchService(repo).PatchDraft(ctx, nodeID, controllerdrafts.Patch{Inbounds: &original.Inbounds, Outbounds: &original.Outbounds, Core: &original.Core, RawPatch: &original.RawPatch})
	if err != nil {
		t.Fatal(err)
	}
	// Preserve an old internal arm while adding one ordinary account through the same typed Save chain.
	id := "Upstream.Mixed.Case"
	level := ^uint32(0)
	outs := append(saved.Document.Outbounds, controllerdrafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "ordinary-upstream", Tag: "ordinary-upstream", Protocol: ir.ProtocolVLESS}, VLESS: outbound.VLESSConfig{Address: "ordinary.example.test", Port: 24443, ID: &id, Level: &level, Encryption: "none", Transport: transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Path: "/ordinary"}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "ordinary.example.test", ALPN: []string{"http/1.1"}}}}}, controllerdrafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "internal-preserved", Tag: "internal-preserved", Protocol: ir.ProtocolVLESS}, VLESS: outbound.VLESSConfig{Address: "internal.example.test", Port: 443, ServiceUUID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", Encryption: "none", Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{ServerName: "internal.example.test", PublicKey: "public-key"}}}})
	saved, err = controllerdrafts.NewPatchService(repo).PatchDraft(ctx, nodeID, controllerdrafts.Patch{Outbounds: &outs})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.Document.Inbounds, original.Inbounds) || !reflect.DeepEqual(saved.Document.Core, original.Core) || saved.LastAppliedRevision != "" {
		t.Fatal("Save changed other groups/applied")
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openReopenedReplaceDB(t, path)
	defer db.Close()
	tx = storecore.NewTransactor(db)
	repo = storedrafts.NewRepository(db, tx)
	clients = storeclients.NewRepository(db, tx)
	read, err := repo.GetOrCreate(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(read, saved) {
		t.Fatal("reopened Save differs", err)
	}
	service := controllerdrafts.NewPreviewService(tx, repo, clients)
	before := snapshotVLESSDB(t, db)
	frozen, err := service.CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, snapshotVLESSDB(t, db)) {
		t.Fatal("Compile wrote database")
	}
	root := decodePreviewJSON(t, frozen.Compiled.JSON).(map[string]any)
	var ordinary, internal map[string]any
	for _, v := range root["outbounds"].([]any) {
		m := v.(map[string]any)
		if m["tag"] == "ordinary-upstream" {
			ordinary = m["settings"].(map[string]any)
		}
		if m["tag"] == "internal-preserved" {
			internal = m["settings"].(map[string]any)
		}
	}
	if ordinary["id"] != id || ordinary["level"] != json.Number("4294967295") || internal["id"] != "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" {
		t.Fatal("account mapping changed")
	}
	if _, ok := internal["level"]; ok {
		t.Fatal("internal level emitted")
	}
	assertPreviewClient(t, findPreviewInbound(t, root, "preview-vless"), "main-stat@example.test", "11111111-1111-4111-8111-111111111111", "")
	if len(frozen.Compiled.Trace["outbound"]["ordinary-upstream"]) == 0 {
		t.Fatal("ordinary trace missing")
	}
	outs[2].VLESS.ServiceUUID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	_, err = controllerdrafts.NewPatchService(repo).PatchDraft(ctx, nodeID, controllerdrafts.Patch{Outbounds: &outs})
	if err != nil {
		t.Fatal(err)
	}
	before = snapshotVLESSDB(t, db)
	failed, err := service.CompileFrozen(ctx, nodeID)
	if err == nil || !reflect.DeepEqual(failed, controllerdrafts.FrozenCompilation{}) || !reflect.DeepEqual(before, snapshotVLESSDB(t, db)) {
		t.Fatal("invalid source returned artifact or wrote DB")
	}
}

func snapshotVLESSDB(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	result := map[string][]string{}
	names, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for names.Next() {
		var n string
		if err = names.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, n)
	}
	names.Close()
	for _, name := range tables {
		rows, err := db.Query(`SELECT * FROM "` + name + `"`)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			v := make([]any, len(cols))
			p := make([]any, len(cols))
			for i := range v {
				p[i] = &v[i]
			}
			if err = rows.Scan(p...); err != nil {
				t.Fatal(err)
			}
			result[name] = append(result[name], fmt.Sprintf("%#v", v))
		}
		rows.Close()
	}
	return result
}
