package drafts_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	drafts "github.com/wcyws/xui/internal/controller/drafts"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestXHTTPDownloadSaveReopenFrozenCompile(t *testing.T) {
	ctx := context.Background()
	db, path := openReplaceDB(t)
	tx := storecore.NewTransactor(db)
	nodeID := "download-chain"
	seedPreviewNode(t, ctx, db, tx, nodeID)
	cl := storeclients.NewRepository(db, tx)
	seedPreviewClientsAndBindings(t, ctx, cl, nodeID)
	repo := storedrafts.NewRepository(db, tx)
	_, err := repo.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	original := previewDocument()
	original.RawPatch = drafts.RawPatch{}
	id := "ordinary-account"
	falseValue := false
	rangeValue := transport.XHTTPRangeText("1-2")
	headers := map[string]string{}
	ordinary := drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "ordinary", Tag: "ordinary", Protocol: ir.ProtocolVLESS}, VLESS: outbound.VLESSConfig{ID: &id, Address: "upload.test", Port: 80, Encryption: "none", Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "packet-up"}}, Security: security.SecurityConfig{Kind: security.KindNone}, DownloadSettings: &outbound.XHTTPDownloadSettings{Address: "download.test", Port: 24443, Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "stream-one", XPaddingBytes: &rangeValue, NoSSEHeader: &falseValue, Headers: &headers}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "download.test", ALPN: []string{"http/1.1"}}}, Sockopt: &advanced.SockoptConfig{Mark: 0}, FinalMask: &advanced.FinalMaskConfig{TCP: []advanced.TCPMask{}}, XMUX: &advanced.XMUXConfig{MaxConnections: "2"}}}}
	outs := append(original.Outbounds, ordinary)
	saved, err := drafts.NewPatchService(repo).PatchDraft(ctx, nodeID, drafts.Patch{Inbounds: &original.Inbounds, Outbounds: &outs, Core: &original.Core, RawPatch: &original.RawPatch})
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openReopenedReplaceDB(t, path)
	defer db.Close()
	tx = storecore.NewTransactor(db)
	repo = storedrafts.NewRepository(db, tx)
	cl = storeclients.NewRepository(db, tx)
	read, err := repo.GetOrCreate(ctx, nodeID)
	if err != nil || !reflect.DeepEqual(read, saved) {
		t.Fatal("Save/reopen differs", err)
	}
	before := snapshotVLESSDB(t, db)
	service := drafts.NewPreviewService(tx, repo, cl)
	frozen, err := service.CompileFrozen(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, snapshotVLESSDB(t, db)) {
		t.Fatal("Compile wrote DB")
	}
	root := decodePreviewJSON(t, frozen.Compiled.JSON).(map[string]any)
	found := false
	for _, o := range root["outbounds"].([]any) {
		m := o.(map[string]any)
		if m["tag"] != "ordinary" {
			continue
		}
		d := m["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)["downloadSettings"].(map[string]any)
		if d["address"] != "download.test" || d["xhttpSettings"].(map[string]any)["mode"] != "stream-one" {
			t.Fatal(d)
		}
		found = true
	}
	if !found {
		t.Fatal("download missing")
	}
	// Failure after an earlier valid outbound has no Frozen or partial artifact.
	outs[len(outs)-1].VLESS.DownloadSettings.Security.TLS.AllowInsecure = true
	_, err = drafts.NewPatchService(repo).PatchDraft(ctx, nodeID, drafts.Patch{Outbounds: &outs})
	if err != nil {
		t.Fatal("Save must retain typed invalid combination", err)
	}
	before = snapshotVLESSDB(t, db)
	bad, err := service.CompileFrozen(ctx, nodeID)
	if err == nil || !strings.Contains(err.Error(), "download_settings") || !reflect.DeepEqual(bad, drafts.FrozenCompilation{}) || !reflect.DeepEqual(before, snapshotVLESSDB(t, db)) {
		t.Fatal("failure artifact/write", err)
	}
	outs[len(outs)-1].VLESS.DownloadSettings.Security.TLS.AllowInsecure = false
	_, err = drafts.NewPatchService(repo).PatchDraft(ctx, nodeID, drafts.Patch{Outbounds: &outs})
	if err != nil {
		t.Fatal(err)
	}
	recovered, err := service.CompileFrozen(ctx, nodeID)
	if err != nil || string(recovered.Compiled.JSON) != string(frozen.Compiled.JSON) {
		t.Fatal("recovery differs", err)
	}
	outs[len(outs)-1].VLESS.DownloadSettings = nil
	_, err = drafts.NewPatchService(repo).PatchDraft(ctx, nodeID, drafts.Patch{Outbounds: &outs})
	if err != nil {
		t.Fatal(err)
	}
	removed, err := service.CompileFrozen(ctx, nodeID)
	if err != nil || strings.Contains(string(removed.Compiled.JSON), "downloadSettings") {
		t.Fatal("removal failed", err)
	}
}
