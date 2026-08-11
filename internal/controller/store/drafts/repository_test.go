package drafts_test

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
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
)

func TestDraftRepositoryGetOrCreateCreatesDefaultAndPersistsAfterReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	before := time.Now().UTC()
	created, err := repo.GetOrCreate(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	if created.NodeID != "node-1" {
		t.Fatalf("NodeID = %q, want node-1", created.NodeID)
	}
	if !bytesEqual(created.Payload, []byte("{}")) {
		t.Fatalf("Payload = %q, want {}", created.Payload)
	}
	if created.CreatedAt.Location() != time.UTC || created.UpdatedAt.Location() != time.UTC {
		t.Fatalf("timestamps not UTC: %s, %s", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("CreatedAt = %s, UpdatedAt = %s, want equal", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(before.Add(-time.Second)) {
		t.Fatalf("CreatedAt = %s, want generated near now", created.CreatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	var (
		gotNodeID    string
		gotPayload   []byte
		createdAtStr string
		updatedAtStr string
	)
	if err := reopened.QueryRow(`SELECT node_id, payload, created_at, updated_at FROM node_drafts WHERE node_id = ?`, "node-1").Scan(
		&gotNodeID, &gotPayload, &createdAtStr, &updatedAtStr,
	); err != nil {
		t.Fatalf("observe persisted draft: %v", err)
	}
	if gotNodeID != "node-1" || !bytesEqual(gotPayload, []byte("{}")) {
		t.Fatalf("persisted draft = (%q, %q), want (node-1, {})", gotNodeID, gotPayload)
	}
	if createdAtStr != updatedAtStr {
		t.Fatalf("persisted timestamps differ: %q vs %q", createdAtStr, updatedAtStr)
	}
	parsed, err := time.Parse(time.RFC3339Nano, createdAtStr)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAtStr, err)
	}
	if !parsed.Equal(created.CreatedAt) {
		t.Fatalf("persisted CreatedAt = %s, want %s", parsed, created.CreatedAt)
	}
}

func TestDraftRepositoryGetOrCreateReturnsExistingOnSecondCall(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	firstRunner := &recordingRunner{db: db}
	firstRepo := storedrafts.NewRepository(db, firstRunner)
	first, err := firstRepo.GetOrCreate(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("first GetOrCreate() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("first WithTx calls = %d, want 1", firstRunner.calls)
	}

	secondRunner := &recordingRunner{db: db}
	secondRepo := storedrafts.NewRepository(db, secondRunner)
	second, err := secondRepo.GetOrCreate(context.Background(), "node-1")
	if err != nil {
		t.Fatalf("second GetOrCreate() error = %v", err)
	}
	if secondRunner.calls != 1 {
		t.Fatalf("second WithTx calls = %d, want 1", secondRunner.calls)
	}
	if second.NodeID != first.NodeID {
		t.Fatalf("second NodeID = %q, want %q", second.NodeID, first.NodeID)
	}
	if !bytesEqual(second.Payload, first.Payload) {
		t.Fatalf("second Payload = %q, want %q", second.Payload, first.Payload)
	}
	if !second.CreatedAt.Equal(first.CreatedAt) || !second.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("second timestamps = (%s, %s), want first (%s, %s)", second.CreatedAt, second.UpdatedAt, first.CreatedAt, first.UpdatedAt)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, "node-1").Scan(&count); err != nil {
		t.Fatalf("observe rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1", count)
	}
}

func TestDraftRepositoryRejectsInvalidNodeIDBeforeTransaction(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	cases := []struct {
		name   string
		nodeID string
	}{
		{"empty", ""},
		{"blank", " \t"},
		{"leading_space", " node-1"},
		{"trailing_space", "node-1 "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner.calls = 0
			_, err := repo.GetOrCreate(context.Background(), tc.nodeID)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid node_id", runner.calls)
			}
		})
	}
}

func TestDraftRepositoryRejectsNilContext(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	_, err := repo.GetOrCreate(nil, "node-1")
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for nil ctx", runner.calls)
	}
}

func TestDraftRepositoryRejectsNilAndTypedNilDependencies(t *testing.T) {
	var db *sql.DB
	if _, err := storedrafts.NewRepository(db, nil).GetOrCreate(context.Background(), "node-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openDraftDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storedrafts.TxRunner = typedNil
	if _, err := storedrafts.NewRepository(opened, runner).GetOrCreate(context.Background(), "node-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storedrafts.NewRepository(opened, nil).GetOrCreate(context.Background(), "node-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestDraftRepositoryMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantPhase: "query"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			nodeID := "failure-" + tc.mode
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storedrafts.NewRepository(db, runner)
			_, err := repo.GetOrCreate(context.Background(), nodeID)
			assertCode(t, err, storedrafts.CodeDraftRepoGetOrCreateFailed)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback GetOrCreate() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s GetOrCreate() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, nodeID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestDraftRepositoryCancellationBeforeTransaction(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := repo.GetOrCreate(ctx, "node-1")
	assertCode(t, err, storedrafts.CodeDraftRepoGetOrCreateFailed)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled GetOrCreate() error = %v, want context.Canceled cause", err)
	}
	if runner.calls != 0 {
		t.Fatalf("canceled WithTx calls = %d, want 0", runner.calls)
	}
}

type recordingRunner struct {
	db    *sql.DB
	calls int
	mode  string
	cause error
}

func (r *recordingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if r.mode == "callback" {
		if err := tx.Rollback(); err != nil {
			return err
		}
		return fn(tx)
	}
	callbackErr := fn(tx)
	if callbackErr != nil {
		_ = tx.Rollback()
		return callbackErr
	}
	if r.mode == "commit" {
		_ = tx.Rollback()
		return r.cause
	}
	return tx.Commit()
}

func openDraftDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := storecore.NewMigrator(db, draftmigrations.Definitions()).Migrate(context.Background()); err != nil {
		db.Close()
		t.Fatalf("Migrate() error = %v", err)
	}
	return db, path
}

func assertCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", want)
	}
	got, ok := derrors.CodeOf(err)
	if !ok || got != want {
		t.Fatalf("error code = %q (ok=%v), want %q; err=%v", got, ok, want, err)
	}
}

func assertPhase(t *testing.T, err error, want string) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want domain error with phase %q", err, want)
	}
	for _, pair := range domainErr.Context {
		if pair.Key == "phase" {
			if pair.Value != want {
				t.Fatalf("error phase = %q, want %q", pair.Value, want)
			}
			return
		}
	}
	t.Fatalf("error context has no phase, want %q", want)
}

func bytesEqual(left, right []byte) bool {
	return reflect.DeepEqual(left, right)
}

var _ storedrafts.TxRunner = (*recordingRunner)(nil)
