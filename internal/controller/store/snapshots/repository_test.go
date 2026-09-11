package snapshots_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
)

func TestRepositoryUpsertLatestMakesSnapshotRetrievableAfterReopen(t *testing.T) {
	db, path := openSnapshotDB(t)
	seedSnapshotNode(t, db, "node-snapshot-basic")

	input := telemetry.NodeSnapshot{
		NodeID:     "node-snapshot-basic",
		State:      "ready",
		ObservedAt: time.Date(2026, 9, 11, 10, 11, 12, 123456789, time.FixedZone("CST", 8*60*60)),
	}
	inputBefore := input
	repository := storesnapshots.NewRepository(db, storecore.NewTransactor(db))
	if err := repository.UpsertLatest(context.Background(), input); err != nil {
		t.Fatalf("UpsertLatest() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("UpsertLatest() mutated input: got %#v want %#v", input, inputBefore)
	}

	want := input
	want.ObservedAt = input.ObservedAt.UTC()
	got, err := storesnapshots.NewRepository(db, nil).GetLatest(context.Background(), input.NodeID)
	if err != nil {
		t.Fatalf("GetLatest() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetLatest() = %#v, want %#v", got, want)
	}
	if got.ObservedAt.Location() != time.UTC {
		t.Fatalf("GetLatest() location = %v, want UTC", got.ObservedAt.Location())
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened := openReopenedSnapshotDB(t, path)
	defer reopened.Close()
	reopenedGot, err := storesnapshots.NewRepository(reopened, nil).GetLatest(context.Background(), input.NodeID)
	if err != nil {
		t.Fatalf("GetLatest() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(reopenedGot, want) {
		t.Fatalf("GetLatest() after reopen = %#v, want %#v", reopenedGot, want)
	}
}

func TestRepositoryUpsertLatestAdvancesOnlyToNewerObservation(t *testing.T) {
	db, _ := openSnapshotDB(t)
	defer db.Close()
	const nodeID = "node-snapshot-monotonic"
	seedSnapshotNode(t, db, nodeID)

	base := time.Date(2026, 9, 11, 2, 0, 0, 0, time.UTC)
	repository := storesnapshots.NewRepository(db, storecore.NewTransactor(db))
	first := telemetry.NodeSnapshot{NodeID: nodeID, State: "ready", ObservedAt: base}
	newer := telemetry.NodeSnapshot{NodeID: nodeID, State: "offline", ObservedAt: base.Add(time.Second)}
	older := telemetry.NodeSnapshot{NodeID: nodeID, State: "not_ready", ObservedAt: base.Add(-time.Second)}
	equalConflict := newer
	equalConflict.State = "not_ready"

	for _, snapshot := range []telemetry.NodeSnapshot{first, first, newer} {
		if err := repository.UpsertLatest(context.Background(), snapshot); err != nil {
			t.Fatalf("UpsertLatest(%#v) error = %v", snapshot, err)
		}
	}
	for _, snapshot := range []telemetry.NodeSnapshot{older, equalConflict} {
		if err := repository.UpsertLatest(context.Background(), snapshot); !errors.Is(err, derrors.ErrConflict) {
			t.Fatalf("UpsertLatest(%#v) error = %v, want conflict", snapshot, err)
		}
	}

	got, err := storesnapshots.NewRepository(db, nil).GetLatest(context.Background(), nodeID)
	if err != nil {
		t.Fatalf("GetLatest() error = %v", err)
	}
	if !reflect.DeepEqual(got, newer) {
		t.Fatalf("GetLatest() = %#v, want newer snapshot %#v", got, newer)
	}
}

func openSnapshotDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	migrations := append(credentialmigrations.Definitions(), nodemigrations.Definitions()...)
	migrations = append(migrations, snapshotmigrations.Definitions()...)
	if _, err := storecore.NewMigrator(db, migrations).Migrate(context.Background()); err != nil {
		_ = db.Close()
		t.Fatalf("Migrate() error = %v", err)
	}
	return db, path
}

func openReopenedSnapshotDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	return db
}

func seedSnapshotNode(t *testing.T, db *sql.DB, nodeID string) {
	t.Helper()
	credential := credentials.SSHCredential{
		ID:              "credential-" + nodeID,
		Name:            "snapshot-test",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credential); err != nil {
		t.Fatalf("seed credential: %v", err)
	}
	if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), nodes.Node{
		ID:           nodeID,
		Alias:        "snapshot-test",
		Host:         "snapshot.example",
		SSHPort:      22,
		CredentialID: credential.ID,
	}); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}
