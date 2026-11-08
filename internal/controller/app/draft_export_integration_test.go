package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"gopkg.in/yaml.v3"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
)

func TestBuildControllerDraftExportUsesSameSavedDatabase(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	if controller.Services.DraftExporter == nil {
		t.Fatal("missing exporter")
	}
	ctx := context.Background()
	nodeID := "saved node /?中文"
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	initial, err := repo.GetOrCreate(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	doc := draftPatchTestDocument()
	doc.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"big":9007199254740993123,"order":["z","a","z"]}`)}
	saved, err := controller.Services.DraftPatcher.PatchDraft(ctx, nodeID, drafts.Patch{Inbounds: &doc.Inbounds, Outbounds: &doc.Outbounds, Core: &doc.Core, RawPatch: &doc.RawPatch})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Version != initial.Version+1 {
		t.Fatal("save version")
	}
	router := httpapi.BuildRouter(controller.Services)
	want, _ := json.Marshal(saved)
	var before, after int
	db.QueryRow("SELECT total_changes()").Scan(&before)
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+url.PathEscape(nodeID)+"/draft/export", nil))
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), want) {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	yamlWant, err := controller.Services.DraftExporter.ExportNodeDraftYAML(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"?format=json", "?format=yaml"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+url.PathEscape(nodeID)+"/draft/export"+suffix, nil))
		expected := want
		if suffix == "?format=yaml" {
			expected = yamlWant
		}
		if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), expected) {
			t.Fatalf("%s: %d %s", suffix, w.Code, w.Body)
		}
	}
	var node yaml.Node
	if err = yaml.Unmarshal(yamlWant, &node); err != nil {
		t.Fatal(err)
	}
	if node.Content[0].Kind != yaml.MappingNode || len(node.Content[0].Content) != 12 {
		t.Fatal("six fields")
	}
	db.QueryRow("SELECT total_changes()").Scan(&after)
	if before != after {
		t.Fatal("export wrote DB")
	}
	for _, row := range []struct {
		id     string
		status int
	}{{"missing", 404}, {"bad", 500}} {
		if row.id == "bad" {
			if _, err = db.Exec(`INSERT INTO node_drafts(node_id,draft_version,document,created_at,updated_at) VALUES('bad',1,'{}','bad','bad')`); err != nil {
				t.Fatal(err)
			}
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+row.id+"/draft/export", nil))
		if w.Code != row.status || w.Header().Get("Content-Disposition") != "" {
			t.Fatalf("%s=%d", row.id, w.Code)
		}
	}
	var missing int
	db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='missing'`).Scan(&missing)
	if missing != 0 {
		t.Fatal("initialized missing")
	}
	// The reader observes later committed writes from the same app DB.
	if _, err = db.Exec(`UPDATE node_drafts SET last_applied_revision='synthetic-new' WHERE node_id=?`, nodeID); err != nil {
		t.Fatal(err)
	}
	var got drafts.Draft
	if err = storecore.NewTransactor(db).WithTx(ctx, func(tx *sql.Tx) error { var e error; got, e = repo.GetTx(ctx, tx, nodeID); return e }); err != nil {
		t.Fatal(err)
	}
	want, _ = json.Marshal(got)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/nodes/"+url.PathEscape(nodeID)+"/draft/export", nil))
	if !bytes.Equal(w.Body.Bytes(), want) {
		t.Fatal("different DB snapshot")
	}
}
