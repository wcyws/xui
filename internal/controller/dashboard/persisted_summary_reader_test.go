package dashboard_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllerdashboard "github.com/wcyws/xui/internal/controller/dashboard"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
)

func TestPersistedSummaryReaderGetDashboardSummaryReturnsFreshReadyAggregate(t *testing.T) {
	ctx := context.Background()
	db, nodeRepository, snapshotRepository := openPersistedSummaryDB(t, ctx)
	credential := seedPersistedSummaryCredential(t, ctx, db)
	node := seedPersistedSummaryNode(t, ctx, nodeRepository, credential.ID, "node-dashboard-ready")

	generatedAt := time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC)
	observedAt := generatedAt.Add(-30 * time.Second)
	if err := snapshotRepository.UpsertLatest(ctx, telemetry.NodeSnapshot{
		NodeID:     node.ID,
		State:      telemetry.NodeSnapshotStateReady,
		ObservedAt: observedAt,
	}); err != nil {
		t.Fatalf("SnapshotRepo.UpsertLatest() error = %v", err)
	}

	reader := controllerdashboard.NewPersistedSummaryReader(
		nodeRepository,
		snapshotRepository,
		func() time.Time { return generatedAt },
	)

	got, err := reader.GetDashboardSummary(ctx)
	if err != nil {
		t.Fatalf("GetDashboardSummary() error = %v", err)
	}
	want := controllerdashboard.Summary{
		State:       controllerdashboard.StateReady,
		GeneratedAt: generatedAt,
		Source: controllerdashboard.Source{
			Kind:       controllerdashboard.SourceKindPersistedNodeSnapshots,
			ObservedAt: observedAt,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetDashboardSummary() = %#v, want %#v", got, want)
	}
}

func openPersistedSummaryDB(t *testing.T, ctx context.Context) (*sql.DB, *storenodes.Repository, *storesnapshots.Repository) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	definitions := append(credentialmigrations.Definitions(), nodemigrations.Definitions()...)
	definitions = append(definitions, snapshotmigrations.Definitions()...)
	if _, err := storecore.NewMigrator(db, definitions).Migrate(ctx); err != nil {
		t.Fatalf("controller migrations error = %v", err)
	}

	return db, storenodes.NewRepository(db, storecore.NewTransactor(db)), storesnapshots.NewRepository(db, storecore.NewTransactor(db))
}

func seedPersistedSummaryCredential(t *testing.T, ctx context.Context, db *sql.DB) controllercredentials.SSHCredential {
	t.Helper()
	credential := controllercredentials.SSHCredential{
		ID:              "dashboard-summary-credential",
		Name:            "dashboard-summary-credential",
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-dashboard-summary-secret"),
	}
	_, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(ctx, credential)
	if err != nil {
		t.Fatalf("CredentialRepo.Create() error = %v", err)
	}
	return credential
}

func seedPersistedSummaryNode(t *testing.T, ctx context.Context, repository *storenodes.Repository, credentialID, nodeID string) controllernodes.Node {
	t.Helper()
	node, err := repository.Create(ctx, controllernodes.Node{
		ID:           nodeID,
		Alias:        nodeID,
		Host:         nodeID + ".example",
		SSHPort:      22,
		CredentialID: credentialID,
	})
	if err != nil {
		t.Fatalf("NodeRepo.Create(%q) error = %v", nodeID, err)
	}
	return node
}
