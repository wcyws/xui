package nodes_test

import (
	"context"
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

func TestNodeListReaderRealSQLiteC01F10IntegrationAfterReopen(t *testing.T) {
	ctx := context.Background()
	db, path := openNodeCreatorDB(t, ctx)
	credential := controllercredentials.SSHCredential{
		ID:              "node-list-service-credential",
		Name:            "node-list-service-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-node-list-service"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, credential); err != nil {
		t.Fatalf("credential Repository.Create() error = %v", err)
	}

	inputs := []controllernodes.Node{
		{
			ID:           "node-service-zulu",
			Alias:        "persisted zulu",
			Host:         "zulu.service.example",
			SSHPort:      2222,
			CredentialID: credential.ID,
		},
		{
			ID:           "node-service-alpha",
			Alias:        "persisted alpha",
			Host:         "alpha.service.example",
			SSHPort:      22,
			CredentialID: credential.ID,
		},
	}
	creator := storenodes.NewRepository(db, storecore.NewTransactor(db))
	created := make([]controllernodes.Node, 0, len(inputs))
	for _, input := range inputs {
		persisted, err := creator.Create(ctx, input)
		if err != nil {
			t.Fatalf("NodeRepo.Create(%q) error = %v", input.ID, err)
		}
		created = append(created, persisted)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })

	reader := controllernodes.NewNodeListReader(storenodes.NewRepository(reopened, nil))
	got, err := reader.ListNodes(ctx, controllernodes.NodeFilter{})
	if err != nil {
		t.Fatalf("C03-F05 ListNodes() error = %v", err)
	}
	want := []controllernodes.NodeSummary{
		nodeSummaryOf(created[1]),
		nodeSummaryOf(created[0]),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("C03-F05 ListNodes() = %#v, want %#v", got, want)
	}
	if got == nil || len(got) != 2 {
		t.Fatalf("C03-F05 ListNodes() result = %#v, want two summaries", got)
	}
	if got[0].ID != "node-service-alpha" || got[1].ID != "node-service-zulu" {
		t.Fatalf("C03-F05 ListNodes() IDs = %q/%q, want ID-ascending alpha/zulu", got[0].ID, got[1].ID)
	}
}

func nodeSummaryOf(entity controllernodes.Node) controllernodes.NodeSummary {
	return controllernodes.NodeSummary{
		ID:           entity.ID,
		Alias:        entity.Alias,
		Host:         entity.Host,
		SSHPort:      entity.SSHPort,
		CredentialID: entity.CredentialID,
		CreatedAt:    entity.CreatedAt,
		UpdatedAt:    entity.UpdatedAt,
	}
}
