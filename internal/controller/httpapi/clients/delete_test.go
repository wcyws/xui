package clients_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	httpclients "github.com/wcyws/xui/internal/controller/httpapi/clients"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	"modernc.org/sqlite"
)

func TestDeleteClientHTTPRealSQLiteAtomicScopeHistoryAndReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	repo := storeclients.NewRepository(db, tx)
	for _, id := range []string{"target", "other", "empty", "rollback"} {
		if _, err := repo.Create(ctx, domainclients.GlobalClient{ID: id, Name: id, Email: id + "@example.com", VLESSUUID: id + "-vless", HY2Auth: id + "-auth", XrayUserStatIdentity: id + "-stat"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, node := range []string{"node-z", "node-a"} {
		if _, err := db.Exec(`INSERT INTO ssh_credentials VALUES (?, ?, 'password', 'user', ?, ?, ?)`, node+"-cred", node, []byte("test-only"), "2026-10-04T00:00:00Z", "2026-10-04T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO nodes VALUES (?, ?, 'localhost', 22, ?, ?, ?)`, node, node, node+"-cred", "2026-10-04T00:00:00Z", "2026-10-04T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"target", "other", "rollback"} {
			if _, err := repo.UpsertBinding(ctx, domainclients.NodeClientBinding{NodeID: node, ClientID: id, InboundIDs: []string{}, Enabled: node == "node-a"}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, statement := range []string{
		`INSERT INTO node_drafts VALUES ('node-a', 7, '{"clients":["target"]}', '2026-10-04T00:00:00Z', '2026-10-04T00:00:00Z', 'applied-old')`,
		`INSERT INTO node_quota_policies (node_id,quota_bytes,mode) VALUES ('node-a', 500, 'sum_in_out')`,
		`INSERT INTO client_quota_policies (client_id,quota_bytes,enabled,expires_at) VALUES ('target', 200, 0, '2027-01-01T00:00:00Z')`,
		`INSERT INTO client_traffic_usage VALUES ('target', 123, 456, 12, 45, '2026-10-04T00:00:00.123Z')`,
		`INSERT INTO client_contribution_watermarks VALUES ('node-a', 'target', 123, 456, 'raw-source', '2026-10-04T00:00:00.123Z', '2026-10-04T00:00:00.456Z')`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	queries := []string{"SELECT * FROM clients WHERE id <> 'target' AND id <> 'empty'", "SELECT * FROM node_client_bindings WHERE client_id <> 'target'", "SELECT * FROM node_drafts", "SELECT * FROM node_quota_policies", "SELECT * FROM client_quota_policies", "SELECT * FROM client_traffic_usage", "SELECT * FROM client_contribution_watermarks"}
	before := deleteSnapshot(t, db, queries)
	handler := httpclients.NewDeleteHandler(domainclients.NewClientDeleter(tx, repo))
	invoke := func(id string) (*httptest.ResponseRecorder, error) {
		r := httptest.NewRequest(http.MethodDelete, "/api/v1/clients/ignored?client_id=other", strings.NewReader(`not-json`)).WithContext(common.WithRequestID(ctx, "delete-request"))
		r.SetPathValue("id", id)
		w := httptest.NewRecorder()
		return w, handler.HandleDeleteClient(w, r)
	}
	w, err := invoke("target")
	var envelope struct {
		OK        bool                       `json:"ok"`
		RequestID string                     `json:"request_id"`
		Data      map[string]json.RawMessage `json:"data"`
	}
	if err != nil || w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &envelope) != nil || !envelope.OK || envelope.RequestID != "delete-request" || len(envelope.Data) != 2 || string(envelope.Data["client_id"]) != `"target"` || string(envelope.Data["affected_node_ids"]) != `["node-a","node-z"]` {
		t.Fatal("DELETE did not return exact committed scope/envelope")
	}
	if _, err := repo.Get(ctx, "target"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("deleted identity still readable")
	}
	var bindings int
	if err := db.QueryRow(`SELECT count(*) FROM node_client_bindings WHERE client_id = 'target'`).Scan(&bindings); err != nil || bindings != 0 {
		t.Fatal("target bindings survived")
	}
	if !reflect.DeepEqual(before, deleteSnapshot(t, db, queries)) {
		t.Fatal("unrelated identity/bindings, Draft, policies or history changed")
	}
	w, err = invoke("target")
	if w.Code != 404 || !errors.Is(err, sql.ErrNoRows) || !strings.Contains(w.Body.String(), "NOT_FOUND") {
		t.Fatal("repeated delete did not preserve NotFound cause")
	}
	w, err = invoke("empty")
	if err != nil || w.Code != 200 || !strings.Contains(w.Body.String(), `"affected_node_ids":[]`) {
		t.Fatal("unbound client scope is not []")
	}
	w, err = invoke(" padded")
	if w.Code != 400 || !errors.Is(err, derrors.ErrInvalid) {
		t.Fatal("invalid ID accepted")
	}
	// Real SQL abort occurs after DeleteTx has removed bindings; owner must roll back both tables.
	if _, err := db.Exec(`CREATE TRIGGER abort_client_delete BEFORE DELETE ON clients WHEN OLD.id = 'rollback' BEGIN SELECT RAISE(ABORT, 'delete-test-abort'); END`); err != nil {
		t.Fatal(err)
	}
	w, err = invoke("rollback")
	var cause *sqlite.Error
	if w.Code != 500 || !errors.As(err, &cause) || !strings.Contains(w.Body.String(), "INTERNAL_ERROR") || strings.Contains(w.Body.String(), "delete-test-abort") {
		t.Fatal("SQL failure lost cause or leaked it through HTTP")
	}
	if _, err := repo.Get(ctx, "rollback"); err != nil {
		t.Fatal("failure removed identity")
	}
	if rows, err := repo.ListBindingsByClient(ctx, "rollback"); err != nil || len(rows) != 2 {
		t.Fatal("failure partially removed bindings")
	}
	if !reflect.DeepEqual(before, deleteSnapshot(t, db, queries)) {
		t.Fatal("failure changed protected state")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	reopenedRepo := storeclients.NewRepository(reopened, nil)
	if _, err := reopenedRepo.Get(ctx, "target"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("reopen restored deleted identity")
	}
	list, err := reopenedRepo.List(ctx, domainclients.ClientFilter{})
	if err != nil || len(list) != 2 || list[0].ID != "other" || list[1].ID != "rollback" {
		t.Fatal("persistent list is incorrect")
	}
	if !reflect.DeepEqual(before, deleteSnapshot(t, reopened, queries)) {
		t.Fatal("reopen changed protected state")
	}
}

func deleteSnapshot(t *testing.T, db *sql.DB, queries []string) [][][]any {
	t.Helper()
	var snapshot [][][]any
	for _, query := range queries {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		columns, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		var table [][]any
		for rows.Next() {
			values := make([]any, len(columns))
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			table = append(table, values)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		snapshot = append(snapshot, table)
	}
	return snapshot
}

func TestDeleteClientHTTPUnavailableAndWriterCause(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/clients/client", nil)
	req.SetPathValue("id", "client")
	handler := httpclients.NewDeleteHandler(nil)
	w := httptest.NewRecorder()
	if err := handler.HandleDeleteClient(w, req); !errors.Is(err, derrors.ErrUnavailable) || w.Code != 503 {
		t.Fatal("missing provider was not unavailable")
	}
	cause := errors.New("writer failed")
	err := handler.HandleDeleteClient(updateFailWriter{cause}, req)
	if !errors.Is(err, cause) || !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatal("writer/service cause lost")
	}
}
