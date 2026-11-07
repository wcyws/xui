package app

import (
	"context"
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
