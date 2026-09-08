package nodes_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestNodeUpdaterRealSQLitePersistsMergedNodeAfterReopen(t *testing.T) {
	ctx := context.Background()
	db, path := openNodeCreatorDB(t, ctx)
	credentialRepository := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	oldCredential := controllercredentials.SSHCredential{
		ID:              "node-update-integration-old-credential",
		Name:            "node-update-integration-old-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("old-opaque-ciphertext"),
	}
	newCredential := controllercredentials.SSHCredential{
		ID:              "node-update-integration-new-credential",
		Name:            "node-update-integration-new-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("new-opaque-ciphertext"),
	}
	for _, credential := range []controllercredentials.SSHCredential{oldCredential, newCredential} {
		if _, err := credentialRepository.Create(ctx, credential); err != nil {
			t.Fatalf("CredentialRepository.Create(%q) error = %v", credential.ID, err)
		}
	}

	nodeRepository := storenodes.NewRepository(db, storecore.NewTransactor(db))
	original, err := nodeRepository.Create(ctx, nodes.Node{
		ID:           "node-update-integration",
		Alias:        "integration-old-alias",
		Host:         "integration-old.example",
		SSHPort:      22,
		CredentialID: oldCredential.ID,
	})
	if err != nil {
		t.Fatalf("NodeRepository.Create() error = %v", err)
	}

	alias := "integration-new-alias"
	host := "integration-new.example"
	port := 2222
	committed, err := nodes.NewNodeUpdater(nodeRepository, &recordingNodeConnectionCloser{}).UpdateNode(ctx, original.ID, nodes.UpdateNodePatch{
		Alias:        &alias,
		Host:         &host,
		SSHPort:      &port,
		CredentialID: &newCredential.ID,
	})
	if err != nil {
		t.Fatalf("NodeUpdater.UpdateNode() error = %v", err)
	}
	if committed.Alias != alias || committed.Host != host || committed.SSHPort != port || committed.CredentialID != newCredential.ID {
		t.Fatalf("committed node = %#v, want merged fields", committed)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	persisted, err := storenodes.NewRepository(reopened, nil).Get(ctx, original.ID)
	if err != nil {
		t.Fatalf("reopened NodeRepository.Get() error = %v", err)
	}
	if !reflect.DeepEqual(persisted, committed) {
		t.Fatalf("reopened node = %#v, want committed %#v", persisted, committed)
	}
}
