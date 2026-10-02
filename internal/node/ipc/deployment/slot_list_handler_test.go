package deployment_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/deployment"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

func TestNewRuntimeStatusHandlerReturnsExactStateAndCallsProviderOnce(t *testing.T) {
	want := &stateslots.RunningConfigState{
		RequestedRevisionID: "revision-1",
		RunningRevisionID:   "revision-1",
		CoreType:            "xray",
		CoreVersion:         "1.8.0",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	var calls int
	handler := deployment.NewRuntimeStatusHandler(runtimeStatusProviderFunc(func() (*stateslots.RunningConfigState, error) {
		calls++
		return want, nil
	}))

	got, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1","request_id":"req-1","command":"runtime.status","payload":{}}`))
	if err != nil {
		t.Fatalf("handler error = %v", err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("json.Marshal(want) error = %v", err)
	}
	if !bytes.Equal(got, wantJSON) {
		t.Fatalf("handler response = %s, want exact RunningConfigState JSON %s", got, wantJSON)
	}
	if calls != 1 {
		t.Fatalf("provider calls = %d, want 1", calls)
	}
}

func TestNewRuntimeStatusHandlerMissingStateReturnsWireNull(t *testing.T) {
	handler := deployment.NewRuntimeStatusHandler(runtimeStatusProviderFunc(func() (*stateslots.RunningConfigState, error) {
		return nil, nil
	}))

	response, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1","request_id":"req-null","command":"runtime.status","payload":{}}`))
	if err != nil {
		t.Fatalf("handler error = %v", err)
	}
	if string(response) != "null" {
		t.Fatalf("handler response = %q, want wire null", response)
	}
}

func TestNewRuntimeStatusHandlerRejectsMalformedRequestWithoutCallingProvider(t *testing.T) {
	const payload = `{"schema_version":"command.xui/v1"`
	var calls int
	handler := deployment.NewRuntimeStatusHandler(runtimeStatusProviderFunc(func() (*stateslots.RunningConfigState, error) {
		calls++
		return nil, nil
	}))

	response, err := handler(context.Background(), []byte(payload))
	if response != nil {
		t.Fatalf("malformed request response = %q, want nil", response)
	}
	if err == nil {
		t.Fatal("malformed request error = nil, want structured error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("malformed request error type = %T, want *errors.DomainError", err)
	}
	if domainErr.Code != deployment.CodeRuntimeStatusRequestInvalid {
		t.Fatalf("malformed request code = %q, want %q", domainErr.Code, deployment.CodeRuntimeStatusRequestInvalid)
	}
	if domainErr.Op != "ipc.HandleRuntimeStatus" {
		t.Fatalf("malformed request op = %q, want ipc.HandleRuntimeStatus", domainErr.Op)
	}
	if contextValue(domainErr.Context, "event") != deployment.EventCommandRuntimeStatus {
		t.Fatalf("malformed request event = %q, want %q", contextValue(domainErr.Context, "event"), deployment.EventCommandRuntimeStatus)
	}
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("malformed request cause = %T, want *json.SyntaxError", domainErr.Err)
	}
	if calls != 0 {
		t.Fatalf("provider calls = %d, want 0", calls)
	}
}

func TestNewRuntimeStatusHandlerPreservesProviderErrorAndSerializedObservation(t *testing.T) {
	wantState := &stateslots.RunningConfigState{RuntimeState: bundle.RuntimeStateUnknown}
	wantErr := errors.New("runtime status provider failed")
	handler := deployment.NewRuntimeStatusHandler(runtimeStatusProviderFunc(func() (*stateslots.RunningConfigState, error) {
		return wantState, wantErr
	}))

	response, err := handler(context.Background(), []byte(`{"schema_version":"command.xui/v1","request_id":"req-error","command":"runtime.status","payload":{}}`))
	if err != wantErr {
		t.Fatalf("handler error = %v, want identical provider error %v", err, wantErr)
	}
	wantJSON, err := json.Marshal(wantState)
	if err != nil {
		t.Fatalf("json.Marshal(wantState) error = %v", err)
	}
	if !bytes.Equal(response, wantJSON) {
		t.Fatalf("handler response = %s, want exact observation JSON %s", response, wantJSON)
	}
}

func TestCommandRegistryDispatchesRuntimeStatusThroughRealServiceRepositoryAndCollector(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	repo := stateslots.NewRunningConfigRepo(db)
	service := nodeslots.NewRunningConfigService(repo)
	collector := metrics.NewRunningConfigSnapshotCollector(service)
	assertServiceAndCollectorState(t, service, collector, nil)
	assertRuntimeStatusWireState(t, service, nil, "req-wire-empty")

	state := stateslots.RunningConfigState{
		RequestedRevisionID: "revision-1",
		RunningRevisionID:   "revision-1",
		CoreType:            "xray",
		CoreVersion:         "1.8.0",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
	if err := repo.Upsert(state); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	assertServiceAndCollectorState(t, service, collector, &state)
	assertRuntimeStatusWireState(t, service, &state, "req-wire-ok")
	if err := db.Close(); err != nil {
		t.Fatalf("close database before reopen: %v", err)
	}

	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB(reopen) error = %v", err)
	}
	reopenedRepo := stateslots.NewRunningConfigRepo(reopened)
	reopenedService := nodeslots.NewRunningConfigService(reopenedRepo)
	reopenedCollector := metrics.NewRunningConfigSnapshotCollector(reopenedService)
	assertServiceAndCollectorState(t, reopenedService, reopenedCollector, &state)
	assertRuntimeStatusWireState(t, reopenedService, &state, "req-wire-reopen")
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened database: %v", err)
	}

	assertRuntimeStatusWireError(t, reopenedService, "req-wire-closed")
}

func TestCommandRegistryDispatchesMigratedUnverifiedStateAndReopensWithCollector(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db := openHistoricalRunningConfigDB(t, dbPath)
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	wantUnverified := &stateslots.RunningConfigState{
		SourceRevisionID: "legacy-revision",
		CoreType:         "xray",
		CoreVersion:      "legacy-v4",
		BinaryPath:       "/var/lib/xui/xray",
		ConfigPath:       "/etc/xui/xray.json",
		RuntimeState:     bundle.RuntimeStateUnknown,
	}
	repo := stateslots.NewRunningConfigRepo(db)
	service := nodeslots.NewRunningConfigService(repo)
	collector := metrics.NewRunningConfigSnapshotCollector(service)
	assertServiceAndCollectorState(t, service, collector, wantUnverified)
	assertRuntimeStatusWireState(t, service, wantUnverified, "req-wire-migrated")

	confirmed := *wantUnverified
	confirmed.SourceRevisionID = ""
	confirmed.RequestedRevisionID = "revision-confirmed"
	confirmed.RunningRevisionID = "revision-confirmed"
	confirmed.RuntimeState = bundle.RuntimeStateApplied
	confirmed.Status = bundle.StatusSucceeded
	if err := repo.Upsert(confirmed); err != nil {
		t.Fatalf("Upsert() migrated state error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close migrated database before reopen: %v", err)
	}

	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB(reopen migrated) error = %v", err)
	}
	reopenedRepo := stateslots.NewRunningConfigRepo(reopened)
	reopenedService := nodeslots.NewRunningConfigService(reopenedRepo)
	reopenedCollector := metrics.NewRunningConfigSnapshotCollector(reopenedService)
	assertServiceAndCollectorState(t, reopenedService, reopenedCollector, &confirmed)
	assertRuntimeStatusWireState(t, reopenedService, &confirmed, "req-wire-migrated-reopen")
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened migrated database: %v", err)
	}
}

func assertServiceAndCollectorState(t *testing.T, service *nodeslots.RunningConfigService, collector *metrics.RunningConfigSnapshotCollector, want *stateslots.RunningConfigState) {
	t.Helper()
	got, err := service.GetRunningConfig()
	if err != nil {
		t.Fatalf("RunningConfigService.GetRunningConfig() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RunningConfigService.GetRunningConfig() = %#v, want %#v", got, want)
	}
	snapshot, err := collector.CollectRunningConfigSnapshot()
	if err != nil {
		t.Fatalf("RunningConfigSnapshotCollector.CollectRunningConfigSnapshot() error = %v", err)
	}
	if !reflect.DeepEqual(snapshot, want) {
		t.Fatalf("RunningConfigSnapshotCollector.CollectRunningConfigSnapshot() = %#v, want %#v", snapshot, want)
	}
}

func assertRuntimeStatusWireState(t *testing.T, service *nodeslots.RunningConfigService, want *stateslots.RunningConfigState, requestID string) {
	t.Helper()
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(deployment.CommandRuntimeStatus, deployment.NewRuntimeStatusHandler(service)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}
	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"`+requestID+`","command":"runtime.status","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if !got.OK || got.Error != nil {
		t.Fatalf("wire response = %+v, want success", got)
	}
	if want == nil {
		if string(got.Data) != "null" {
			t.Fatalf("wire empty data = %q, want null", got.Data)
		}
		return
	}
	var gotState stateslots.RunningConfigState
	if err := json.Unmarshal(got.Data, &gotState); err != nil {
		t.Fatalf("json.Unmarshal(data) error = %v; data = %q", err, got.Data)
	}
	if !reflect.DeepEqual(gotState, *want) {
		t.Fatalf("wire data = %#v, want %#v", gotState, *want)
	}
}

func assertRuntimeStatusWireError(t *testing.T, service *nodeslots.RunningConfigService, requestID string) {
	t.Helper()
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(deployment.CommandRuntimeStatus, deployment.NewRuntimeStatusHandler(service)); err != nil {
		t.Fatalf("RegisterCommand() error = %v", err)
	}
	response := executeCommand(t, registry, []byte(`{"schema_version":"command.xui/v1","request_id":"`+requestID+`","command":"runtime.status","payload":{}}`))
	var got command.CommandResponse
	decodeResponse(t, response, &got)
	if got.OK || got.Error == nil {
		t.Fatalf("wire response = %+v, want real provider failure", got)
	}
	if string(got.Data) != "null" {
		t.Fatalf("wire failure data = %q, want valid handler JSON null", got.Data)
	}
}

func openHistoricalRunningConfigDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q) error = %v", path, err)
	}
	if _, err := db.Exec(nodemigrations.CreateSchemaMigrationsSQL); err != nil {
		t.Fatalf("create historical schema migrations: %v", err)
	}
	seedHistoricalMigration(t, db, nodemigrations.Definitions()[0])
	for _, migration := range trafficmigrations.Definitions() {
		seedHistoricalMigration(t, db, migration)
	}
	seedHistoricalMigration(t, db, slotmigrations.Definitions()[0])
	if _, err := db.Exec(`
		UPDATE core_slots
		SET version = 'legacy-v4', binary_path = '/var/lib/xui/xray',
			config_path = '/etc/xui/xray.json', revision_id = 'legacy-revision',
			state = 'active'
		WHERE slot = 'A'`); err != nil {
		t.Fatalf("seed historical active slot: %v", err)
	}
	return db
}

func seedHistoricalMigration(t *testing.T, db *sql.DB, migration nodemigrations.Migration) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
	if err := migration.Up(tx); err != nil {
		_ = tx.Rollback()
		t.Fatalf("apply historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
	if _, err := tx.Exec(
		"INSERT INTO "+nodemigrations.SchemaMigrationsTable+" (version, name) VALUES (?, ?)",
		migration.Version,
		migration.Name,
	); err != nil {
		_ = tx.Rollback()
		t.Fatalf("record historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit historical migration %d/%s: %v", migration.Version, migration.Name, err)
	}
}

type runtimeStatusProviderFunc func() (*stateslots.RunningConfigState, error)

func (f runtimeStatusProviderFunc) GetRunningConfig() (*stateslots.RunningConfigState, error) {
	return f()
}

func executeCommand(t *testing.T, registry *common.CommandRegistry, request []byte) []byte {
	t.Helper()
	server, client := net.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- registry.HandleCommand(server)
	}()

	if _, err := client.Write(append(request, '\n')); err != nil {
		t.Fatalf("client.Write() error = %v", err)
	}
	response, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("io.ReadAll() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close() error = %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("HandleCommand() error = %v", err)
	}
	return response
}

func decodeResponse(t *testing.T, raw []byte, response *command.CommandResponse) {
	t.Helper()
	if err := json.Unmarshal(bytes.TrimSuffix(raw, []byte{'\n'}), response); err != nil {
		t.Fatalf("json.Unmarshal(response) error = %v; raw = %q", err, raw)
	}
}

func contextValue(context []derrors.KeyValue, key string) string {
	for _, pair := range context {
		if pair.Key == key {
			return pair.Value
		}
	}
	return ""
}
