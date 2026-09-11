package snapshots_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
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

func TestNodeSnapshotJSONUsesFrozenKeysAndValues(t *testing.T) {
	input := telemetry.NodeSnapshot{
		NodeID:     "node-snapshot-json",
		State:      "ready",
		ObservedAt: time.Date(2026, 9, 11, 2, 3, 4, 123456789, time.UTC),
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const want = `{"node_id":"node-snapshot-json","state":"ready","observed_at":"2026-09-11T02:03:04.123456789Z"}`
	if string(encoded) != want {
		t.Fatalf("json.Marshal() = %s, want %s", encoded, want)
	}
}

func TestRepositoryRejectsInvalidInputsAndUnavailableDependencies(t *testing.T) {
	db, _ := openSnapshotDB(t)
	defer db.Close()
	valid := validSnapshot("node-snapshot-errors")
	repository := storesnapshots.NewRepository(db, storecore.NewTransactor(db))
	canceled, cancel := context.WithCancel(context.Background())
	cancel()

	for _, tc := range []struct {
		name  string
		ctx   context.Context
		input telemetry.NodeSnapshot
	}{
		{name: "nil_context", input: valid},
		{name: "canceled_context", ctx: canceled, input: valid},
		{name: "empty_node_id", ctx: context.Background(), input: telemetry.NodeSnapshot{State: valid.State, ObservedAt: valid.ObservedAt}},
		{name: "surrounding_node_id_whitespace", ctx: context.Background(), input: telemetry.NodeSnapshot{NodeID: " node-snapshot-errors", State: valid.State, ObservedAt: valid.ObservedAt}},
		{name: "unknown_state", ctx: context.Background(), input: telemetry.NodeSnapshot{NodeID: valid.NodeID, State: "unknown", ObservedAt: valid.ObservedAt}},
		{name: "zero_observed_at", ctx: context.Background(), input: telemetry.NodeSnapshot{NodeID: valid.NodeID, State: valid.State}},
	} {
		t.Run("upsert_"+tc.name, func(t *testing.T) {
			err := repository.UpsertLatest(tc.ctx, tc.input)
			wantCode := derrors.CodeInvalid
			wantPhase := "entity"
			if tc.name == "canceled_context" {
				wantCode = storesnapshots.CodeSnapshotRepoUpsertFailed
				wantPhase = "context"
			}
			if tc.name == "nil_context" {
				wantPhase = "context"
			}
			assertSnapshotError(t, err, wantCode, storesnapshots.EventSnapshotRepoUpsert, "storesnapshots.Repository.UpsertLatest", map[string]string{"phase": wantPhase})
			if tc.name == "canceled_context" && !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled UpsertLatest() error = %v, want context.Canceled cause", err)
			}
		})
	}

	var nilRepository *storesnapshots.Repository
	for _, tc := range []struct {
		name string
		repo *storesnapshots.Repository
	}{
		{name: "nil_repository", repo: nilRepository},
		{name: "nil_database", repo: storesnapshots.NewRepository(nil, storecore.NewTransactor(db))},
		{name: "nil_transaction_runner", repo: storesnapshots.NewRepository(db, nil)},
	} {
		t.Run("upsert_"+tc.name, func(t *testing.T) {
			err := tc.repo.UpsertLatest(context.Background(), valid)
			assertSnapshotError(t, err, derrors.CodeUnavailable, storesnapshots.EventSnapshotRepoUpsert, "storesnapshots.Repository.UpsertLatest", map[string]string{"phase": "dependencies"})
		})
	}

	for _, tc := range []struct {
		name   string
		ctx    context.Context
		nodeID string
		code   derrors.Code
		phase  string
		cause  error
	}{
		{name: "nil_context", nodeID: valid.NodeID, code: derrors.CodeInvalid, phase: "context"},
		{name: "canceled_context", ctx: canceled, nodeID: valid.NodeID, code: storesnapshots.CodeSnapshotRepoGetFailed, phase: "context", cause: context.Canceled},
		{name: "empty_node_id", ctx: context.Background(), code: derrors.CodeInvalid, phase: "entity"},
		{name: "surrounding_node_id_whitespace", ctx: context.Background(), nodeID: " node-snapshot-errors", code: derrors.CodeInvalid, phase: "entity"},
	} {
		t.Run("get_"+tc.name, func(t *testing.T) {
			got, err := repository.GetLatest(tc.ctx, tc.nodeID)
			if !reflect.DeepEqual(got, telemetry.NodeSnapshot{}) {
				t.Fatalf("GetLatest() result = %#v, want zero snapshot", got)
			}
			assertSnapshotError(t, err, tc.code, storesnapshots.EventSnapshotRepoGet, "storesnapshots.Repository.GetLatest", map[string]string{"phase": tc.phase})
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("GetLatest() error = %v, want cause %v", err, tc.cause)
			}
		})
	}

	for _, tc := range []struct {
		name string
		repo *storesnapshots.Repository
	}{
		{name: "nil_repository", repo: nilRepository},
		{name: "nil_database", repo: storesnapshots.NewRepository(nil, nil)},
	} {
		t.Run("get_"+tc.name, func(t *testing.T) {
			got, err := tc.repo.GetLatest(context.Background(), valid.NodeID)
			if !reflect.DeepEqual(got, telemetry.NodeSnapshot{}) {
				t.Fatalf("GetLatest() result = %#v, want zero snapshot", got)
			}
			assertSnapshotError(t, err, derrors.CodeUnavailable, storesnapshots.EventSnapshotRepoGet, "storesnapshots.Repository.GetLatest", map[string]string{"phase": "dependencies"})
		})
	}
}

func TestRepositoryReturnsTypedNotFoundForMissingNodeAndSnapshot(t *testing.T) {
	db, _ := openSnapshotDB(t)
	defer db.Close()
	repository := storesnapshots.NewRepository(db, storecore.NewTransactor(db))

	missingNode := validSnapshot("node-snapshot-missing")
	if err := repository.UpsertLatest(context.Background(), missingNode); err == nil {
		t.Fatal("UpsertLatest(missing node) error = nil, want not-found")
	} else {
		assertSnapshotError(t, err, derrors.CodeNotFound, storesnapshots.EventSnapshotRepoUpsert, "storesnapshots.Repository.UpsertLatest", map[string]string{"phase": "node_lookup"})
		if !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("UpsertLatest(missing node) error = %v, want sql.ErrNoRows cause", err)
		}
	}

	got, err := repository.GetLatest(context.Background(), "node-snapshot-no-row")
	if !reflect.DeepEqual(got, telemetry.NodeSnapshot{}) {
		t.Fatalf("GetLatest(missing snapshot) result = %#v, want zero snapshot", got)
	}
	assertSnapshotError(t, err, derrors.CodeNotFound, storesnapshots.EventSnapshotRepoGet, "storesnapshots.Repository.GetLatest", map[string]string{"phase": "lookup"})
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetLatest(missing snapshot) error = %v, want sql.ErrNoRows cause", err)
	}
}

func TestRepositoryPreservesClosedDatabaseAndTimestampCauses(t *testing.T) {
	db, _ := openSnapshotDB(t)
	seedSnapshotNode(t, db, "node-snapshot-closed")
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}

	closedSnapshot := validSnapshot("node-snapshot-closed")
	err := storesnapshots.NewRepository(db, storecore.NewTransactor(db)).UpsertLatest(context.Background(), closedSnapshot)
	assertSnapshotError(t, err, storesnapshots.CodeSnapshotRepoUpsertFailed, storesnapshots.EventSnapshotRepoUpsert, "storesnapshots.Repository.UpsertLatest", map[string]string{"phase": "begin"})
	assertClosedDatabaseCause(t, err)

	got, err := storesnapshots.NewRepository(db, nil).GetLatest(context.Background(), closedSnapshot.NodeID)
	if !reflect.DeepEqual(got, telemetry.NodeSnapshot{}) {
		t.Fatalf("GetLatest(closed DB) result = %#v, want zero snapshot", got)
	}
	assertSnapshotError(t, err, storesnapshots.CodeSnapshotRepoGetFailed, storesnapshots.EventSnapshotRepoGet, "storesnapshots.Repository.GetLatest", map[string]string{"phase": "query"})
	assertClosedDatabaseCause(t, err)

	db, _ = openSnapshotDB(t)
	defer db.Close()
	seedSnapshotNode(t, db, "node-snapshot-corrupt")
	corrupt := validSnapshot("node-snapshot-corrupt")
	if err := storesnapshots.NewRepository(db, storecore.NewTransactor(db)).UpsertLatest(context.Background(), corrupt); err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
	if _, err := db.Exec(`UPDATE node_snapshots SET observed_at = ? WHERE node_id = ?`, "not-a-rfc3339-time", corrupt.NodeID); err != nil {
		t.Fatalf("corrupt observed_at: %v", err)
	}
	got, err = storesnapshots.NewRepository(db, nil).GetLatest(context.Background(), corrupt.NodeID)
	if !reflect.DeepEqual(got, telemetry.NodeSnapshot{}) {
		t.Fatalf("GetLatest(corrupt timestamp) result = %#v, want zero snapshot", got)
	}
	assertSnapshotError(t, err, storesnapshots.CodeSnapshotRepoGetFailed, storesnapshots.EventSnapshotRepoGet, "storesnapshots.Repository.GetLatest", map[string]string{"phase": "parse_observed_at"})
	var parseErr *time.ParseError
	if !errors.As(err, &parseErr) {
		t.Fatalf("GetLatest(corrupt timestamp) error = %v, want *time.ParseError cause", err)
	}
	if _, err := db.Exec(`UPDATE node_snapshots SET observed_at = ? WHERE node_id = ?`, "0001-01-01T00:00:00Z", corrupt.NodeID); err != nil {
		t.Fatalf("corrupt zero observed_at: %v", err)
	}
	got, err = storesnapshots.NewRepository(db, nil).GetLatest(context.Background(), corrupt.NodeID)
	if !reflect.DeepEqual(got, telemetry.NodeSnapshot{}) {
		t.Fatalf("GetLatest(zero timestamp) result = %#v, want zero snapshot", got)
	}
	assertSnapshotError(t, err, storesnapshots.CodeSnapshotRepoGetFailed, storesnapshots.EventSnapshotRepoGet, "storesnapshots.Repository.GetLatest", map[string]string{"phase": "parse_observed_at"})
}

func validSnapshot(nodeID string) telemetry.NodeSnapshot {
	return telemetry.NodeSnapshot{
		NodeID:     nodeID,
		State:      telemetry.NodeSnapshotStateReady,
		ObservedAt: time.Date(2026, 9, 11, 2, 0, 0, 0, time.UTC),
	}
}

func assertSnapshotError(t *testing.T, err error, wantCode derrors.Code, wantEvent, wantOperation string, wantContext map[string]string) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != wantOperation {
		t.Fatalf("domain op = %q, want %q", domainErr.Op, wantOperation)
	}
	context := make(map[string]string, len(domainErr.Context))
	for _, pair := range domainErr.Context {
		context[pair.Key] = pair.Value
	}
	if context["event"] != wantEvent {
		t.Fatalf("domain event = %q, want %q", context["event"], wantEvent)
	}
	for key, value := range wantContext {
		if context[key] != value {
			t.Fatalf("domain context[%q] = %q, want %q", key, context[key], value)
		}
	}
}

func assertClosedDatabaseCause(t *testing.T, err error) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("closed database error = %v, want wrapped cause", err)
	}
	if !strings.Contains(domainErr.Err.Error(), "sql: database is closed") {
		t.Fatalf("closed database cause = %q, want database-closed cause", domainErr.Err)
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
