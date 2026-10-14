package drafts_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// The setup establishes a central confirmed-applied fixture through real
// providers. It performs no SSH/Node Apply and makes no live-node claim.
func TestDiffHTTPRealFrozenSQLitePureReadAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "diff-controller.db")
	db := openDiffDB(t, path)
	t.Cleanup(func() { _ = db.Close() })
	tx := storecore.NewTransactor(db)
	if _, err := storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: "diff-credential", Name: "diff", Kind: credentials.CredentialKindPassword, Username: "fixture", EncryptedSecret: []byte("opaque-fixture")}); err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: "diff-node", Alias: "diff", Host: "127.0.0.1", SSHPort: 22, CredentialID: "diff-credential"}); err != nil {
		t.Fatal(err)
	}
	clientRepo := storeclients.NewRepository(db, tx)
	if _, err := clientRepo.Create(ctx, clients.GlobalClient{ID: "diff-client", Name: "original", Email: "fixture@example.test", VLESSUUID: "11111111-1111-4111-8111-111111111111", HY2Auth: "fixture-auth", XrayUserStatIdentity: "stable@example.test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := clientRepo.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: "diff-node", ClientID: "diff-client", InboundIDs: []string{"diff-in"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	repo := storedrafts.NewRepository(db, tx)
	if _, err := repo.GetOrCreate(ctx, "diff-node"); err != nil {
		t.Fatal(err)
	}
	document := drafts.Document{SchemaVersion: drafts.DocumentSchemaVersion,
		Inbounds:  []drafts.InboundConfig{{ID: "diff-in", Tag: "diff-in", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 12011, DefaultOutboundID: "diff-out", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}},
		Outbounds: []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "diff-out", Tag: "diff-out", Protocol: ir.ProtocolFreedom}}},
		Core:      drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: "127.0.0.1:19095"},
		RawPatch:  drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"},"diff_value":9007199254740993123,"diff_array":[1,2]}`)},
	}
	saved, err := repo.Save(ctx, drafts.Draft{NodeID: "diff-node", Version: 5, Document: document})
	if err != nil {
		t.Fatal(err)
	}
	preview := drafts.NewPreviewService(tx, repo, clientRepo)
	original, err := preview.CompileFrozen(ctx, "diff-node")
	if err != nil {
		t.Fatal(err)
	}
	revision, err := drafts.NewRevisionService(repo).CreateRevision(ctx, original)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SetAppliedRevision(ctx, "diff-node", revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`INSERT INTO node_quota_policies (node_id,quota_bytes,mode) VALUES ('diff-node',12345,'sum_in_out')`,
		`INSERT INTO client_quota_policies (client_id,quota_bytes,enabled,expires_at) VALUES ('diff-client',23456,1,NULL)`,
		`INSERT INTO client_traffic_usage VALUES ('diff-client',500,600,50,60,'2026-10-04T00:00:00Z')`,
		`INSERT INTO tasks VALUES ('fixture-task','opaque','diff-node','{}','succeeded','done',100,'2026-10-04T00:00:00Z','2026-10-04T00:00:00Z')`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	request := func(nodeID string, expectedStatus int) drafts.DraftDiff {
		t.Helper()
		before := diffDBSnapshot(t, db)
		tx := storecore.NewTransactor(db)
		repo := storedrafts.NewRepository(db, tx)
		handler := httpdrafts.NewDiffHandler(drafts.NewDiffService(drafts.NewPreviewService(tx, repo, storeclients.NewRepository(db, tx)), repo))
		mux := http.NewServeMux()
		mux.Handle("GET /api/v1/nodes/{id}/draft/diff", handler)
		r := httptest.NewRequest(http.MethodGet, "/api/v1/nodes/"+nodeID+"/draft/diff", strings.NewReader("invalid ignored body"))
		r = r.WithContext(common.WithRequestID(ctx, "diff-fixture-request"))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != expectedStatus {
			t.Fatalf("HTTP status=%d, want=%d", w.Code, expectedStatus)
		}
		if !reflect.DeepEqual(before, diffDBSnapshot(t, db)) {
			t.Fatal("Diff changed persisted contents or counts")
		}
		var envelope struct {
			OK        bool             `json:"ok"`
			RequestID string           `json:"request_id"`
			Data      drafts.DraftDiff `json:"data"`
			Error     *common.APIError `json:"error"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope.RequestID != "diff-fixture-request" {
			t.Fatal("request ID lost")
		}
		if expectedStatus != 200 {
			want := map[int]common.APICode{404: common.APINotFound, 409: common.APIConflict, 500: common.APIInternalError}[expectedStatus]
			if envelope.OK || envelope.Error == nil || envelope.Error.Code != want {
				t.Fatal("wrong error envelope")
			}
		} else if !envelope.OK || envelope.Error != nil {
			t.Fatal("wrong success envelope")
		}
		return envelope.Data
	}
	identical := request("diff-node", 200)
	if identical.Changed == nil || *identical.Changed || identical.BusinessChanges == nil || identical.JSONChanges == nil {
		t.Fatal("same source is not an exact compared false result")
	}
	if identical.Current.DraftVersion != saved.Version || identical.Applied.DraftVersion != saved.Version || identical.Applied.CreatedAt != revision.CreatedAt || identical.Current.UpdatedAt != saved.UpdatedAt {
		t.Fatal("provenance mismatch")
	}
	newUUID := "22222222-2222-4222-8222-222222222222"
	if _, err := clients.NewClientUpdater(tx, clientRepo).UpdateClient(ctx, "diff-client", clients.ClientPatch{VLESSUUID: &newUUID}); err != nil {
		t.Fatal(err)
	}
	identity := request("diff-node", 200)
	if identity.Current.DraftVersion != identity.Applied.DraftVersion || !*identity.Changed {
		t.Fatal("same Draft version hid actual identity change")
	}
	if len(identity.BusinessChanges) != 1 || identity.BusinessChanges[0].Section != "clients" || identity.BusinessChanges[0].ObjectID != "diff-client" || identity.BusinessChanges[0].Path != "/VLESSUUID" {
		t.Fatal("identity business diff is incorrect")
	}
	foundUUID := false
	for _, change := range identity.JSONChanges {
		if string(change.Before) == `"11111111-1111-4111-8111-111111111111"` && string(change.After) == `"`+newUUID+`"` {
			foundUUID = true
		}
	}
	if !foundUUID {
		t.Fatal("real compiled identity diff missing")
	}
	inbounds := append([]drafts.InboundConfig(nil), document.Inbounds...)
	inbounds[0].Port = 12012
	raw := drafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"debug"},"diff_value":9007199254740993124,"diff_array":[2,1]}`)}
	if _, err := drafts.NewPatchService(repo).PatchDraft(ctx, "diff-node", drafts.Patch{Inbounds: &inbounds, RawPatch: &raw}); err != nil {
		t.Fatal(err)
	}
	changed := request("diff-node", 200)
	if !*changed.Changed || changed.Current.DraftVersion != 6 {
		t.Fatal("saved configuration diff missing")
	}
	foundNumber := false
	for _, change := range changed.JSONChanges {
		if change.Path == "/diff_value" && string(change.Before) == "9007199254740993123" && string(change.After) == "9007199254740993124" {
			foundNumber = true
		}
	}
	if !foundNumber {
		t.Fatal("real compiler large number diff lost")
	}
	history, err := storedrafts.NewRepository(db, nil).GetRevision(ctx, revision.RevisionID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(history, revision) {
		t.Fatal("current updates changed original history")
	}
	beforeReopen := diffDBSnapshot(t, db)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = openDiffDB(t, path)
	if !reflect.DeepEqual(beforeReopen, diffDBSnapshot(t, db)) || !reflect.DeepEqual(changed, request("diff-node", 200)) {
		t.Fatal("reopened state or diff changed")
	}
	request("missing-draft", 404)
	// The following updates prepare missing/corrupt histories; Diff remains read-only.
	if _, err := db.Exec(`UPDATE node_drafts SET last_applied_revision='' WHERE node_id='diff-node'`); err != nil {
		t.Fatal(err)
	}
	noApplied := request("diff-node", 200)
	if noApplied.Status != "no_applied_revision" || noApplied.Applied != nil || noApplied.Changed != nil {
		t.Fatal("no applied state became no changes")
	}
	if _, err := db.Exec(`UPDATE node_drafts SET last_applied_revision='missing-revision' WHERE node_id='diff-node'`); err != nil {
		t.Fatal(err)
	}
	request("diff-node", 404)
	if _, err := db.Exec(`UPDATE node_drafts SET last_applied_revision=? WHERE node_id='diff-node'`, revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	wrong := revision.Frozen
	wrong.Draft.NodeID = "other-node"
	wrong.Compiled.NodeID = "other-node"
	wrongRaw, err := json.Marshal(wrong)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE node_revisions SET node_id='other-node',frozen=? WHERE revision_id=?`, string(wrongRaw), revision.RevisionID); err != nil {
		t.Fatal(err)
	}
	request("diff-node", 409)
	core := document.Core
	core.CoreType = ""
	if _, err := drafts.NewPatchService(storedrafts.NewRepository(db, storecore.NewTransactor(db))).PatchDraft(ctx, "diff-node", drafts.Patch{Core: &core}); err != nil {
		t.Fatal(err)
	}
	request("diff-node", 500)
	t.Log("real migrated SQLite -> Draft/Client/Binding -> CompileFrozen -> original revision -> DiffService -> GET verified; identity-only/saved changes, reopen, explicit no-applied, missing/wrong history and real compiler failure; all request snapshots unchanged")
}

func openDiffDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	return db
}

// Fingerprint every migrated table, including empty tables, without exposing
// fixture credentials/configuration in test output.
func diffDBSnapshot(t *testing.T, db *sql.DB) map[string][32]byte {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	out := map[string][32]byte{}
	for _, table := range tables {
		rows, err := db.Query(`SELECT * FROM "` + strings.ReplaceAll(table, `"`, `""`) + `"`)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		values := make([]string, 0)
		for rows.Next() {
			raw := make([]any, len(columns))
			dest := make([]any, len(columns))
			for i := range raw {
				dest[i] = &raw[i]
			}
			if err := rows.Scan(dest...); err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(raw)
			if err != nil {
				t.Fatal(err)
			}
			values = append(values, string(encoded))
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		_ = rows.Close()
		sort.Strings(values)
		encoded, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		out[table] = sha256.Sum256(encoded)
	}
	return out
}
