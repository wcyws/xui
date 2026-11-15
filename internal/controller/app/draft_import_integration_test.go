package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestBuildControllerDraftImportUsesSameDatabase(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, e := BuildController(deps)
	if e != nil {
		t.Fatal(e)
	}
	if c.Services.DraftImporter == nil {
		t.Fatal("importer not composed")
	}
	ctx := context.Background()
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	id := "worker /? import"
	credential := credentials.SSHCredential{ID: "worker-test-credential", Name: "Worker local fixture", Kind: credentials.CredentialKindPrivateKey, Username: "fixture", EncryptedSecret: []byte("opaque-test-only")}
	if _, e := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, credential); e != nil {
		t.Fatal(e)
	}
	if _, e := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, nodes.Node{ID: id, Alias: "Worker", Host: "127.0.0.1", SSHPort: 1, CredentialID: credential.ID}); e != nil {
		t.Fatal(e)
	}
	before, e := repo.GetOrCreate(ctx, id)
	if e != nil {
		t.Fatal(e)
	}
	doc := drafts.EmptyDocument()
	doc.Inbounds = nil
	doc.Outbounds = nil
	doc.RawPatch = drafts.RawPatch{Present: true, Value: json.RawMessage(`{"n":9007199254741031}`)}
	input, _ := json.Marshal(drafts.Draft{NodeID: "foreign", Version: 401, Document: doc})
	router := httpapi.BuildRouter(c.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/"+url.PathEscape(id)+"/draft/import", strings.NewReader(string(input))))
	var env struct {
		OK   bool         `json:"ok"`
		Data drafts.Draft `json:"data"`
	}
	if e = json.Unmarshal(w.Body.Bytes(), &env); e != nil || w.Code != 200 || !env.OK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if env.Data.NodeID != id || env.Data.Version != before.Version+1 || env.Data.CreatedAt != before.CreatedAt || !reflect.DeepEqual(env.Data.Document, doc) {
		t.Fatal("actual app saved Draft differs")
	}
	read, e := c.Services.DraftReader.GetOrCreateDraft(ctx, id)
	if e != nil || !reflect.DeepEqual(read.Draft, env.Data) {
		t.Fatalf("GET saved readback failed: %v", e)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/worker-missing/draft/import", strings.NewReader(string(input))))
	var rows int
	db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='worker-missing'`).Scan(&rows)
	if w.Code != 404 || rows != 0 {
		t.Fatal("import initialized missing target")
	}
}

func TestBuildControllerDraftYAMLImportUsesSameDatabase(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tx := storecore.NewTransactor(db)
	repo := storedrafts.NewRepository(db, tx)
	credential := credentials.SSHCredential{ID: "yaml-test-credential", Name: "YAML focused fixture", Kind: credentials.CredentialKindPassword, Username: "fixture", EncryptedSecret: []byte("opaque-test-only")}
	if _, err := storecredentials.NewRepository(db, tx).Create(ctx, credential); err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: "yaml /? target", Alias: "YAML focused target", Host: "127.0.0.1", SSHPort: 1, CredentialID: credential.ID}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"yaml /? target", "yaml-source", "yaml-other"} {
		if _, err := repo.GetOrCreate(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`UPDATE node_drafts SET draft_version=9007199254741991,created_at='2020-01-02T03:04:05Z',last_applied_revision='yaml-target-applied' WHERE node_id='yaml /? target'`); err != nil {
		t.Fatal(err)
	}
	read := func(id string) drafts.Draft {
		t.Helper()
		var d drafts.Draft
		if err := tx.WithTx(ctx, func(tx *sql.Tx) error { var e error; d, e = repo.GetTx(ctx, tx, id); return e }); err != nil {
			t.Fatal(err)
		}
		return d
	}
	before, other := read("yaml /? target"), read("yaml-other")
	source := read("yaml-source")
	source.Version = 9007199254742339
	source.Document.Inbounds, source.Document.Outbounds = nil, nil
	source.Document.RawPatch = drafts.RawPatch{Present: false, Value: json.RawMessage(`{"decimal":8.900,"huge":1e4000,"long":888888888888888888888888888888888888888888}`)}
	source, err = repo.Save(ctx, source)
	if err != nil {
		t.Fatal(err)
	}
	body, err := c.Services.DraftExporter.ExportNodeDraftYAML(ctx, "yaml-source")
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(c.Services)
	r := httptest.NewRequest("POST", "/api/v1/nodes/"+url.PathEscape(before.NodeID)+"/draft/import", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/yaml; charset=utf-8")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	var env struct {
		OK   bool         `json:"ok"`
		Data drafts.Draft `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || w.Code != 200 || !env.OK {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if env.Data.NodeID != before.NodeID || env.Data.Version != before.Version+1 || env.Data.CreatedAt != before.CreatedAt || env.Data.LastAppliedRevision != before.LastAppliedRevision || !reflect.DeepEqual(env.Data.Document, source.Document) || !reflect.DeepEqual(env.Data, read(before.NodeID)) || !reflect.DeepEqual(source, read(source.NodeID)) || !reflect.DeepEqual(other, read(other.NodeID)) {
		t.Fatal("real same-DB replacement, complete readback or independent rows changed")
	}
	view, err := c.Services.DraftReader.GetOrCreateDraft(ctx, before.NodeID)
	if err != nil || !reflect.DeepEqual(view.Draft, env.Data) {
		t.Fatalf("same app saved view differs: %v", err)
	}
	r = httptest.NewRequest("POST", "/api/v1/nodes/yaml-missing/draft/import", strings.NewReader(string(body)))
	r.Header.Set("Content-Type", "application/yaml")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM node_drafts WHERE node_id='yaml-missing'`).Scan(&count); err != nil || w.Code != 404 || count != 0 {
		t.Fatal("YAML initialized missing target")
	}
}
