package slots

import (
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
)

func TestRunningConfigRepoGetMissingReturnsNilWithoutSuccess(t *testing.T) {
	db := openRunningConfigDB(t)

	got, err := NewRunningConfigRepo(db).Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != nil {
		t.Fatalf("Get() = %#v, want nil for missing singleton", got)
	}
}

func TestRunningConfigRepoUpsertAppliedPersistsAcrossReopenAndClearsSource(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	first := openRunningConfigDBAt(t, path)
	want := appliedState("revision-1")
	want.SourceRevisionID = "old-source"
	if err := NewRunningConfigRepo(first).Upsert(want); err != nil {
		t.Fatalf("Upsert() error = %v", err)
	}
	want.SourceRevisionID = ""
	assertRunningConfigState(t, NewRunningConfigRepo(first), want)
	if err := first.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened := openRunningConfigDBAt(t, path)
	assertRunningConfigState(t, NewRunningConfigRepo(reopened), want)
	if got := countRunningConfigRows(t, reopened); got != 1 {
		t.Fatalf("running_config rows = %d, want singleton row", got)
	}
}

func TestRunningConfigRepoFailedResultRetainsConfirmedMetadataAndDoesNotAdvanceRevision(t *testing.T) {
	db := openRunningConfigDB(t)
	repo := NewRunningConfigRepo(db)
	old := appliedState("revision-old")
	if err := repo.Upsert(old); err != nil {
		t.Fatalf("seed applied state: %v", err)
	}

	failed := RunningConfigState{
		RequestedRevisionID: "revision-new",
		RunningRevisionID:   "revision-old",
		CoreType:            "candidate-core",
		CoreVersion:         "candidate-version",
		BinaryPath:          "/candidate/bin",
		ConfigPath:          "/candidate/config",
		RuntimeState:        bundle.RuntimeStateRestored,
		Status:              bundle.StatusFailed,
	}
	if err := repo.Upsert(failed); err == nil {
		t.Fatal("metadata replacement Upsert() error = nil, want rejection")
	}
	assertRunningConfigState(t, repo, old)

	failed.CoreType = old.CoreType
	failed.CoreVersion = old.CoreVersion
	failed.BinaryPath = old.BinaryPath
	failed.ConfigPath = old.ConfigPath
	if err := repo.Upsert(failed); err != nil {
		t.Fatalf("failed Upsert() error = %v", err)
	}
	want := old
	want.RequestedRevisionID = failed.RequestedRevisionID
	want.RuntimeState = bundle.RuntimeStateRestored
	want.Status = bundle.StatusFailed
	assertRunningConfigState(t, repo, want)

	failed.RunningRevisionID = "revision-not-running"
	if err := repo.Upsert(failed); err == nil {
		t.Fatal("mismatched failed Upsert() error = nil, want rejection")
	}
	assertRunningConfigState(t, repo, want)
}

func TestRunningConfigRepoUnavailableAndUnknownNeverPersistSucceededOrRunningRevision(t *testing.T) {
	db := openRunningConfigDB(t)
	repo := NewRunningConfigRepo(db)
	for _, runtimeState := range []bundle.RuntimeState{
		bundle.RuntimeStateUnavailable,
		bundle.RuntimeStateUnknown,
	} {
		state := RunningConfigState{
			RequestedRevisionID: "revision-candidate",
			CoreType:            "xray",
			CoreVersion:         "1.8.0",
			RuntimeState:        runtimeState,
		}
		if err := repo.Upsert(state); err != nil {
			t.Fatalf("Upsert(%s) error = %v", runtimeState, err)
		}
		assertRunningConfigState(t, repo, state)
	}

	invalid := RunningConfigState{
		RequestedRevisionID: "revision-candidate",
		RunningRevisionID:   "revision-candidate",
		RuntimeState:        bundle.RuntimeStateUnknown,
		Status:              bundle.StatusSucceeded,
	}
	if err := repo.Upsert(invalid); err == nil {
		t.Fatal("unknown+succeeded Upsert() error = nil, want rejection")
	}
}

func TestRunningConfigRepoInvalidWriteLeavesExistingRecordUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	db := openRunningConfigDBAt(t, path)
	repo := NewRunningConfigRepo(db)
	want := appliedState("revision-1")
	if err := repo.Upsert(want); err != nil {
		t.Fatalf("seed applied state: %v", err)
	}

	invalid := want
	invalid.RequestedRevisionID = "revision-2"
	if err := repo.Upsert(invalid); err == nil {
		t.Fatal("mismatched applied Upsert() error = nil, want rejection")
	}
	assertRunningConfigState(t, repo, want)

	for _, invalid := range []RunningConfigState{
		{
			SourceRevisionID:    "source-revision",
			RequestedRevisionID: "revision-2",
			CoreType:            want.CoreType,
			RuntimeState:        bundle.RuntimeStateUnknown,
		},
		{
			SourceRevisionID: "source-revision",
			CoreType:         want.CoreType,
			RuntimeState:     bundle.RuntimeStateUnknown,
			Status:           bundle.StatusFailed,
		},
	} {
		if err := repo.Upsert(invalid); err == nil {
			t.Fatalf("invalid source state Upsert(%#v) error = nil, want rejection", invalid)
		}
		assertRunningConfigState(t, repo, want)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close database before reopen: %v", err)
	}
	reopened := openRunningConfigDBAt(t, path)
	assertRunningConfigState(t, NewRunningConfigRepo(reopened), want)
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened database: %v", err)
	}
}

func TestRunningConfigRepoWriteFailureRollsBackAndPreservesCause(t *testing.T) {
	db := openRunningConfigDB(t)
	repo := NewRunningConfigRepo(db)
	want := appliedState("revision-1")
	if err := repo.Upsert(want); err != nil {
		t.Fatalf("seed applied state: %v", err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_running_config_update
BEFORE UPDATE ON running_config
BEGIN
    SELECT RAISE(ABORT, 'running config write failure');
END`); err != nil {
		t.Fatalf("create write failure trigger: %v", err)
	}

	updated := appliedState("revision-2")
	err := repo.Upsert(updated)
	if err == nil {
		t.Fatal("Upsert() error = nil, want trigger failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != CodeRunningConfigUpsertFailed || domainErr.Err == nil {
		t.Fatalf("Upsert() error = %#v, want write failure with cause", err)
	}
	if !strings.Contains(domainErr.Err.Error(), "running config write failure") {
		t.Fatalf("Upsert() cause = %q, want trigger detail", domainErr.Err)
	}
	assertRunningConfigState(t, repo, want)
}

func TestRunningConfigRepoReadFailurePreservesDatabaseCause(t *testing.T) {
	db := openRunningConfigDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	got, err := NewRunningConfigRepo(db).Get()
	if got != nil {
		t.Fatalf("Get() = %#v after close, want nil", got)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != CodeRunningConfigGetFailed || domainErr.Err == nil {
		t.Fatalf("Get() error = %#v, want read failure with cause", err)
	}
	if !strings.Contains(strings.ToLower(domainErr.Err.Error()), "closed") {
		t.Fatalf("Get() cause = %q, want closed-database detail", domainErr.Err)
	}
}

func TestRunningConfigRepoNilDependenciesReturnStructuredFailures(t *testing.T) {
	var repo *RunningConfigRepo
	if _, err := repo.Get(); err == nil {
		t.Fatal("nil receiver Get() error = nil")
	}
	if err := repo.Upsert(appliedState("revision-1")); err == nil {
		t.Fatal("nil receiver Upsert() error = nil")
	}
	if _, err := NewRunningConfigRepo(nil).Get(); err == nil {
		t.Fatal("nil database Get() error = nil")
	}
	if err := NewRunningConfigRepo(nil).Upsert(appliedState("revision-1")); err == nil {
		t.Fatal("nil database Upsert() error = nil")
	}
}

func appliedState(revision string) RunningConfigState {
	return RunningConfigState{
		RequestedRevisionID: revision,
		RunningRevisionID:   revision,
		CoreType:            "xray",
		CoreVersion:         "1.8.0",
		BinaryPath:          "/usr/bin/xray",
		ConfigPath:          "/etc/xui/config.json",
		RuntimeState:        bundle.RuntimeStateApplied,
		Status:              bundle.StatusSucceeded,
	}
}

func assertRunningConfigState(t *testing.T, repo *RunningConfigRepo, want RunningConfigState) {
	t.Helper()
	got, err := repo.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got == nil {
		t.Fatal("Get() = nil, want state")
	}
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("Get() = %#v, want %#v", *got, want)
	}
}

func openRunningConfigDB(t *testing.T) *sql.DB {
	return openRunningConfigDBAt(t, filepath.Join(t.TempDir(), "state.db"))
}

func openRunningConfigDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q) error = %v", path, err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		_ = db.Close()
		t.Fatalf("MigrateStateDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func countRunningConfigRows(t *testing.T, db *sql.DB) int {
	t.Helper()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ` + slotmigrations.RunningConfigTable).Scan(&count); err != nil {
		t.Fatalf("count running config rows: %v", err)
	}
	return count
}
