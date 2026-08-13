package nodes_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	httpnodes "github.com/wcyws/xui/internal/controller/httpapi/nodes"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestHandleCreateNodeRealC03F01ServiceChain(t *testing.T) {
	ctx := context.Background()
	db := openNodeHandlerDB(t, ctx)
	credentialRepository := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	credential := controllercredentials.SSHCredential{
		ID:              "http-node-create-credential",
		Name:            "http-node-create-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := credentialRepository.Create(ctx, credential); err != nil {
		t.Fatalf("credential Repository.Create() error = %v", err)
	}

	creator := controllernodes.NewNodeCreator(storenodes.NewRepository(db, storecore.NewTransactor(db)))
	h := httpnodes.NewCreateHandler(creator)
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes",
		strings.NewReader(`{"alias":"http-node","host":"http-node.example","port":2222,"credential":"http-node-create-credential"}`),
	)
	rec := httptest.NewRecorder()

	if err := h.HandleCreateNode(rec, req); err != nil {
		t.Fatalf("HandleCreateNode() error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var envelope struct {
		OK   bool                 `json:"ok"`
		Data controllernodes.Node `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, rec.Body.String())
	}
	if !envelope.OK {
		t.Fatalf("success envelope = %#v, want ok", envelope)
	}
	if envelope.Data.ID == "" || envelope.Data.Alias != "http-node" || envelope.Data.Host != "http-node.example" || envelope.Data.SSHPort != 2222 || envelope.Data.CredentialID != credential.ID {
		t.Fatalf("response Node = %#v, want persisted C03-F01 fields", envelope.Data)
	}
	if envelope.Data.CreatedAt.IsZero() || !envelope.Data.CreatedAt.Equal(envelope.Data.UpdatedAt) || envelope.Data.CreatedAt.Location() != time.UTC {
		t.Fatalf("response timestamps = %#v/%#v, want one UTC timestamp", envelope.Data.CreatedAt, envelope.Data.UpdatedAt)
	}
}

func openNodeHandlerDB(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db
}
