package nodes_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestNodeCreatorRealPersistenceCloseReopenAndGet(t *testing.T) {
	ctx := context.Background()
	db, path := openNodeCreatorDB(t, ctx)
	credentialRepository := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	credential := controllercredentials.SSHCredential{
		ID:              "node-create-credential",
		Name:            "node-create-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := credentialRepository.Create(ctx, credential); err != nil {
		t.Fatalf("credential Repository.Create() error = %v", err)
	}

	nodeRepository := storenodes.NewRepository(db, storecore.NewTransactor(db))
	created, err := controllernodes.NewNodeCreator(nodeRepository).CreateNode(ctx, controllernodes.CreateNodeInput{
		Alias:      "node-create-alias",
		Host:       "node-create.example",
		Port:       2222,
		Credential: credential.ID,
	})
	if err != nil {
		t.Fatalf("C03-F01 CreateNode() error = %v", err)
	}
	if created.ID == "" || created.CredentialID != credential.ID || created.Alias != "node-create-alias" || created.Host != "node-create.example" || created.SSHPort != 2222 {
		t.Fatalf("created node = %#v, want persisted fields", created)
	}
	if created.CreatedAt.IsZero() || !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created timestamps = %#v/%#v, want one UTC timestamp", created.CreatedAt, created.UpdatedAt)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	got, err := storenodes.NewRepository(reopened, nil).Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("C01-F07 NodeRepo.Get() error = %v", err)
	}
	if !reflect.DeepEqual(got, created) {
		t.Fatalf("reopened NodeRepo.Get() = %#v, want %#v", got, created)
	}
}

func openNodeCreatorDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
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
	return db, path
}
