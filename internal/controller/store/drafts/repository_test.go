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
	draft "github.com/wcyws/xui/internal/controller/drafts"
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

func TestDraftRepositorySaveUpdatesPayloadPersistsAndPreservesCreatedAt(t *testing.T) {
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()

	created, err := repo.GetOrCreate(ctx, "node-save-1")
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	if !bytesEqual(created.Payload, []byte("{}")) {
		t.Fatalf("initial Payload = %q, want {}", created.Payload)
	}
	originalCreatedAt := created.CreatedAt

	// Force a strictly newer UpdatedAt than the seeded created_at so the
	// ordering assertions are deterministic on fast machines.
	time.Sleep(10 * time.Millisecond)
	saveBefore := time.Now().UTC()

	saved, err := repo.Save(ctx, draft.Draft{
		NodeID:    "node-save-1",
		Payload:   []byte(`{"x":1}`),
		CreatedAt: originalCreatedAt,
	})
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.NodeID != "node-save-1" {
		t.Fatalf("saved NodeID = %q, want node-save-1", saved.NodeID)
	}
	if !bytesEqual(saved.Payload, []byte(`{"x":1}`)) {
		t.Fatalf("saved Payload = %q, want {\"x\":1}", saved.Payload)
	}
	if !saved.CreatedAt.Equal(originalCreatedAt) {
		t.Fatalf("saved CreatedAt = %s, want original %s", saved.CreatedAt, originalCreatedAt)
	}
	if saved.UpdatedAt.Location() != time.UTC {
		t.Fatalf("saved UpdatedAt not UTC: %s", saved.UpdatedAt)
	}
	if !saved.UpdatedAt.After(originalCreatedAt) {
		t.Fatalf("saved UpdatedAt = %s, want after original CreatedAt %s", saved.UpdatedAt, originalCreatedAt)
	}
	if !saved.UpdatedAt.After(saveBefore.Add(-time.Second)) {
		t.Fatalf("saved UpdatedAt = %s, want generated near now", saved.UpdatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	repo2 := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	// GetOrCreate hits the existing row, so it must read back the saved state.
	read, err := repo2.GetOrCreate(ctx, "node-save-1")
	if err != nil {
		t.Fatalf("GetOrCreate after reopen error = %v", err)
	}
	if !bytesEqual(read.Payload, []byte(`{"x":1}`)) {
		t.Fatalf("read Payload = %q, want {\"x\":1}", read.Payload)
	}
	if !read.CreatedAt.Equal(originalCreatedAt) {
		t.Fatalf("read CreatedAt = %s, want original %s", read.CreatedAt, originalCreatedAt)
	}
	if !read.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("read UpdatedAt = %s, want saved %s", read.UpdatedAt, saved.UpdatedAt)
	}
}

func TestDraftRepositorySaveCallsRunnerOnce(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	seedRepo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	if _, err := seedRepo.GetOrCreate(context.Background(), "node-save-once"); err != nil {
		t.Fatalf("seed GetOrCreate() error = %v", err)
	}
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	if _, err := repo.Save(context.Background(), draft.Draft{
		NodeID:  "node-save-once",
		Payload: []byte(`{"x":1}`),
	}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
}

func TestDraftRepositorySaveReturnsNotFoundForUnknownNodeID(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	_, err := repo.Save(context.Background(), draft.Draft{
		NodeID:  "missing-node",
		Payload: []byte(`{"x":1}`),
	})
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "update")
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Save() error = %v, want errors.Is ErrNotFound", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, "missing-node").Scan(&count); err != nil {
		t.Fatalf("observe rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("rows = %d, want 0 for unknown node_id", count)
	}
}

func TestDraftRepositorySaveRejectsInvalidEntity(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	cases := []struct {
		name string
		in   draft.Draft
	}{
		{"empty_payload", draft.Draft{NodeID: "node-1", Payload: []byte{}}},
		{"nil_payload", draft.Draft{NodeID: "node-1", Payload: nil}},
		{"empty_node_id", draft.Draft{NodeID: "", Payload: []byte(`{}`)}},
		{"blank_node_id", draft.Draft{NodeID: " \t", Payload: []byte(`{}`)}},
		{"leading_space_node_id", draft.Draft{NodeID: " node-1", Payload: []byte(`{}`)}},
		{"trailing_space_node_id", draft.Draft{NodeID: "node-1 ", Payload: []byte(`{}`)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &recordingRunner{db: db}
			repo := storedrafts.NewRepository(db, runner)
			_, err := repo.Save(context.Background(), tc.in)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid entity", runner.calls)
			}
		})
	}
}

func TestDraftRepositorySaveRejectsNilContext(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	_, err := repo.Save(nil, draft.Draft{
		NodeID:  "node-1",
		Payload: []byte(`{}`),
	})
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for nil ctx", runner.calls)
	}
}

func TestDraftRepositorySaveRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := draft.Draft{NodeID: "node-1", Payload: []byte(`{}`)}
	var db *sql.DB
	if _, err := storedrafts.NewRepository(db, nil).Save(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openDraftDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storedrafts.TxRunner = typedNil
	if _, err := storedrafts.NewRepository(opened, runner).Save(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storedrafts.NewRepository(opened, nil).Save(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestDraftRepositorySaveMapsTransactionFailuresAndPreservesExistingRow(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	seedRepo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	seeded, err := seedRepo.GetOrCreate(ctx, "node-save-tx")
	if err != nil {
		t.Fatalf("seed GetOrCreate() error = %v", err)
	}
	// The callback mode (rollback then invoke) does not exercise UPDATE
	// meaningfully, so only begin/commit failures are asserted here.
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storedrafts.NewRepository(db, runner)
			_, err := repo.Save(ctx, draft.Draft{
				NodeID:    "node-save-tx",
				Payload:   []byte(`{"x":1}`),
				CreatedAt: seeded.CreatedAt,
			})
			assertCode(t, err, storedrafts.CodeDraftRepoSaveFailed)
			if !errors.Is(err, tc.cause) {
				t.Fatalf("%s Save() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			// The existing row must be unchanged: default payload and the
			// seeded updated_at (commit failure rolled the UPDATE back; begin
			// failure never started a transaction).
			var (
				gotPayload   []byte
				createdAtStr string
				updatedAtStr string
			)
			if err := db.QueryRow(`SELECT payload, created_at, updated_at FROM node_drafts WHERE node_id = ?`, "node-save-tx").Scan(&gotPayload, &createdAtStr, &updatedAtStr); err != nil {
				t.Fatalf("observe row: %v", err)
			}
			if !bytesEqual(gotPayload, []byte("{}")) {
				t.Fatalf("%s left Payload = %q, want {}", tc.mode, gotPayload)
			}
			parsedUpdated, err := time.Parse(time.RFC3339Nano, updatedAtStr)
			if err != nil {
				t.Fatalf("parse updated_at %q: %v", updatedAtStr, err)
			}
			if !parsedUpdated.Equal(seeded.UpdatedAt) {
				t.Fatalf("%s left UpdatedAt = %s, want seeded %s", tc.mode, parsedUpdated, seeded.UpdatedAt)
			}
		})
	}
}

func TestDraftRepositorySaveCancellationBeforeTransaction(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := repo.Save(ctx, draft.Draft{
		NodeID:  "node-1",
		Payload: []byte(`{}`),
	})
	assertCode(t, err, storedrafts.CodeDraftRepoSaveFailed)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Save() error = %v, want context.Canceled cause", err)
	}
	if runner.calls != 0 {
		t.Fatalf("canceled WithTx calls = %d, want 0", runner.calls)
	}
}

func TestDraftRepositoryCreateRevisionPersistsFieldsAndCreatedAtAfterReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	before := time.Now().UTC()
	input := draft.Revision{
		RevisionID:     "rev-1",
		NodeID:         "node-1",
		RevisionNumber: 1,
		Payload:        []byte(`{"v":1}`),
	}
	created, err := repo.CreateRevision(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateRevision() error = %v", err)
	}
	if created.RevisionID != "rev-1" || created.NodeID != "node-1" || created.RevisionNumber != 1 {
		t.Fatalf("created = %+v, want echoed identity fields", created)
	}
	if !bytesEqual(created.Payload, []byte(`{"v":1}`)) {
		t.Fatalf("created Payload = %q, want {\"v\":1}", created.Payload)
	}
	if created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created CreatedAt not UTC: %s", created.CreatedAt)
	}
	if !created.CreatedAt.After(before.Add(-time.Second)) {
		t.Fatalf("created CreatedAt = %s, want generated near now", created.CreatedAt)
	}
	// The returned Payload must be a defensive copy, not the caller's slice.
	input.Payload[0] = 'x'
	if bytesEqual(created.Payload, input.Payload) {
		t.Fatalf("returned Payload aliases caller slice")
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
		gotRevisionID     string
		gotNodeID         string
		gotRevisionNumber int
		gotPayload        []byte
		createdAtStr      string
	)
	if err := reopened.QueryRow(
		`SELECT revision_id, node_id, revision_number, payload, created_at FROM node_revisions WHERE revision_id = ?`,
		"rev-1",
	).Scan(&gotRevisionID, &gotNodeID, &gotRevisionNumber, &gotPayload, &createdAtStr); err != nil {
		t.Fatalf("observe persisted revision: %v", err)
	}
	if gotRevisionID != "rev-1" || gotNodeID != "node-1" || gotRevisionNumber != 1 || !bytesEqual(gotPayload, []byte(`{"v":1}`)) {
		t.Fatalf("persisted revision = (%q, %q, %d, %q), want (rev-1, node-1, 1, {\"v\":1})", gotRevisionID, gotNodeID, gotRevisionNumber, gotPayload)
	}
	parsed, err := time.Parse(time.RFC3339Nano, createdAtStr)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAtStr, err)
	}
	if !parsed.Equal(created.CreatedAt) {
		t.Fatalf("persisted created_at = %s, want %s", parsed, created.CreatedAt)
	}
}

func TestDraftRepositoryCreateRevisionReturnsConflictOnDuplicateRevisionID(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	input := draft.Revision{
		RevisionID:     "rev-dup",
		NodeID:         "node-dup",
		RevisionNumber: 1,
		Payload:        []byte(`{}`),
	}
	if _, err := repo.CreateRevision(context.Background(), input); err != nil {
		t.Fatalf("first CreateRevision() error = %v", err)
	}
	runner := &recordingRunner{db: db}
	repoWithRunner := storedrafts.NewRepository(db, runner)
	_, err := repoWithRunner.CreateRevision(context.Background(), input)
	assertCode(t, err, derrors.CodeConflict)
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate revision_id error = %v, want errors.Is ErrConflict", err)
	}
	assertPhase(t, err, "insert")
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_revisions WHERE revision_id = ?`, "rev-dup").Scan(&count); err != nil {
		t.Fatalf("observe rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1 (duplicate not persisted)", count)
	}
}

func TestDraftRepositoryCreateRevisionMapsCompositeUniqueConflictAsFailedInsert(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	first := draft.Revision{
		RevisionID:     "rev-a",
		NodeID:         "node-pair",
		RevisionNumber: 7,
		Payload:        []byte(`{"a":1}`),
	}
	if _, err := repo.CreateRevision(context.Background(), first); err != nil {
		t.Fatalf("first CreateRevision() error = %v", err)
	}
	runner := &recordingRunner{db: db}
	repoWithRunner := storedrafts.NewRepository(db, runner)
	// Different revision_id but the same (node_id, revision_number) pair violates
	// the composite UNIQUE constraint and must surface as a stable failed/insert
	// failure, not as a Conflict.
	second := draft.Revision{
		RevisionID:     "rev-b",
		NodeID:         "node-pair",
		RevisionNumber: 7,
		Payload:        []byte(`{"b":2}`),
	}
	_, err := repoWithRunner.CreateRevision(context.Background(), second)
	assertCode(t, err, storedrafts.CodeRevisionRepoCreateFailed)
	assertPhase(t, err, "insert")
	if errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("composite UNIQUE violation classified as Conflict, want failed/insert: %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_revisions WHERE node_id = ?`, "node-pair").Scan(&count); err != nil {
		t.Fatalf("observe rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows = %d, want 1 (composite-conflict row not persisted)", count)
	}
	var revisionID string
	if err := db.QueryRow(`SELECT revision_id FROM node_revisions WHERE node_id = ?`, "node-pair").Scan(&revisionID); err != nil {
		t.Fatalf("observe surviving revision: %v", err)
	}
	if revisionID != "rev-a" {
		t.Fatalf("surviving revision_id = %q, want rev-a", revisionID)
	}
}

func TestDraftRepositoryCreateRevisionRejectsInvalidEntity(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	cases := []struct {
		name string
		in   draft.Revision
	}{
		{"empty_revision_id", draft.Revision{RevisionID: "", NodeID: "node-1", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"blank_revision_id", draft.Revision{RevisionID: " \t", NodeID: "node-1", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"leading_space_revision_id", draft.Revision{RevisionID: " rev-1", NodeID: "node-1", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"trailing_space_revision_id", draft.Revision{RevisionID: "rev-1 ", NodeID: "node-1", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"empty_node_id", draft.Revision{RevisionID: "rev-1", NodeID: "", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"blank_node_id", draft.Revision{RevisionID: "rev-1", NodeID: " \t", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"leading_space_node_id", draft.Revision{RevisionID: "rev-1", NodeID: " node-1", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"trailing_space_node_id", draft.Revision{RevisionID: "rev-1", NodeID: "node-1 ", RevisionNumber: 1, Payload: []byte(`{}`)}},
		{"zero_revision_number", draft.Revision{RevisionID: "rev-1", NodeID: "node-1", RevisionNumber: 0, Payload: []byte(`{}`)}},
		{"negative_revision_number", draft.Revision{RevisionID: "rev-1", NodeID: "node-1", RevisionNumber: -1, Payload: []byte(`{}`)}},
		{"empty_payload", draft.Revision{RevisionID: "rev-1", NodeID: "node-1", RevisionNumber: 1, Payload: []byte{}}},
		{"nil_payload", draft.Revision{RevisionID: "rev-1", NodeID: "node-1", RevisionNumber: 1, Payload: nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &recordingRunner{db: db}
			repo := storedrafts.NewRepository(db, runner)
			_, err := repo.CreateRevision(context.Background(), tc.in)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid entity", runner.calls)
			}
		})
	}
}

func TestDraftRepositoryCreateRevisionRejectsNilContext(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	_, err := repo.CreateRevision(nil, draft.Revision{
		RevisionID:     "rev-1",
		NodeID:         "node-1",
		RevisionNumber: 1,
		Payload:        []byte(`{}`),
	})
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for nil ctx", runner.calls)
	}
}

func TestDraftRepositoryCreateRevisionRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := draft.Revision{RevisionID: "rev-1", NodeID: "node-1", RevisionNumber: 1, Payload: []byte(`{}`)}
	var db *sql.DB
	if _, err := storedrafts.NewRepository(db, nil).CreateRevision(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openDraftDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storedrafts.TxRunner = typedNil
	if _, err := storedrafts.NewRepository(opened, runner).CreateRevision(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storedrafts.NewRepository(opened, nil).CreateRevision(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestDraftRepositoryCreateRevisionMapsTransactionFailuresAndDoesNotPersist(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			revisionID := "rev-tx-" + tc.mode
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storedrafts.NewRepository(db, runner)
			_, err := repo.CreateRevision(context.Background(), draft.Revision{
				RevisionID:     revisionID,
				NodeID:         "node-tx",
				RevisionNumber: 1,
				Payload:        []byte(`{}`),
			})
			assertCode(t, err, storedrafts.CodeRevisionRepoCreateFailed)
			if !errors.Is(err, tc.cause) {
				t.Fatalf("%s CreateRevision() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM node_revisions WHERE revision_id = ?`, revisionID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestDraftRepositoryGetRevisionReturnsPersistedFieldsAndCreatedAtAfterReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	input := draft.Revision{
		RevisionID:     "rev-get-1",
		NodeID:         "node-get-1",
		RevisionNumber: 3,
		Payload:        []byte(`{"v":3}`),
	}
	created, err := repo.CreateRevision(context.Background(), input)
	if err != nil {
		t.Fatalf("CreateRevision() error = %v", err)
	}

	got, err := repo.GetRevision(context.Background(), "rev-get-1")
	if err != nil {
		t.Fatalf("GetRevision() error = %v", err)
	}
	if got.RevisionID != "rev-get-1" || got.NodeID != "node-get-1" || got.RevisionNumber != 3 {
		t.Fatalf("got = %+v, want echoed identity fields", got)
	}
	if !bytesEqual(got.Payload, []byte(`{"v":3}`)) {
		t.Fatalf("got Payload = %q, want {\"v\":3}", got.Payload)
	}
	if got.CreatedAt.Location() != time.UTC {
		t.Fatalf("got CreatedAt not UTC: %s", got.CreatedAt)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("got CreatedAt = %s, want created %s", got.CreatedAt, created.CreatedAt)
	}
	// GetRevision is read-only and must not touch the transaction seam.
	// (No runner is involved here; the assertion is the absence of any
	// mutation observable through a recordingRunner, covered by the dedicated
	// once-and-not-found tests below.)

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	repo2 := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	reread, err := repo2.GetRevision(context.Background(), "rev-get-1")
	if err != nil {
		t.Fatalf("GetRevision after reopen error = %v", err)
	}
	if reread.RevisionID != got.RevisionID || reread.NodeID != got.NodeID || reread.RevisionNumber != got.RevisionNumber {
		t.Fatalf("reread = %+v, want %+v", reread, got)
	}
	if !bytesEqual(reread.Payload, got.Payload) {
		t.Fatalf("reread Payload = %q, want %q", reread.Payload, got.Payload)
	}
	if !reread.CreatedAt.Equal(got.CreatedAt) {
		t.Fatalf("reread CreatedAt = %s, want %s", reread.CreatedAt, got.CreatedAt)
	}
}

func TestDraftRepositoryGetRevisionDoesNotInvokeTransactionRunner(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	seedRepo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	if _, err := seedRepo.CreateRevision(context.Background(), draft.Revision{
		RevisionID:     "rev-runner",
		NodeID:         "node-runner",
		RevisionNumber: 1,
		Payload:        []byte(`{}`),
	}); err != nil {
		t.Fatalf("seed CreateRevision() error = %v", err)
	}
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	if _, err := repo.GetRevision(context.Background(), "rev-runner"); err != nil {
		t.Fatalf("GetRevision() error = %v", err)
	}
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 (read-only path)", runner.calls)
	}
}

func TestDraftRepositoryGetRevisionReturnsNotFoundForUnknownRevisionID(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	_, err := repo.GetRevision(context.Background(), "missing-rev")
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "lookup")
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("GetRevision() error = %v, want errors.Is ErrNotFound", err)
	}
}

func TestDraftRepositoryGetRevisionRejectsInvalidRevisionID(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	cases := []struct {
		name       string
		revisionID string
	}{
		{"empty", ""},
		{"blank", " \t"},
		{"leading_space", " rev-1"},
		{"trailing_space", "rev-1 "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner.calls = 0
			_, err := repo.GetRevision(context.Background(), tc.revisionID)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid revision_id", runner.calls)
			}
		})
	}
}

func TestDraftRepositoryGetRevisionRejectsNilContext(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	_, err := repo.GetRevision(nil, "rev-1")
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for nil ctx", runner.calls)
	}
}

func TestDraftRepositoryGetRevisionRejectsNilDB(t *testing.T) {
	var db *sql.DB
	if _, err := storedrafts.NewRepository(db, nil).GetRevision(context.Background(), "rev-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	// GetRevision is read-only and does not use the transaction seam, so a
	// nil/typed-nil runner must NOT surface as unavailable. Only a missing db
	// is a hard dependency. A nil runner with a real db still reads (here it
	// finds no row and reports NotFound).
	opened, _ := openDraftDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storedrafts.TxRunner = typedNil
	if _, err := storedrafts.NewRepository(opened, runner).GetRevision(context.Background(), "definitely-missing"); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("nil runner GetRevision() error = %v, want not found (read-only path ignores runner)", err)
	}
	if _, err := storedrafts.NewRepository(opened, nil).GetRevision(context.Background(), "also-missing"); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("nil runner interface GetRevision() error = %v, want not found (read-only path ignores runner)", err)
	}
}

func TestDraftRepositoryListRevisionsReturnsEmptyNonNilSliceForUnknownNodeID(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	got, err := repo.ListRevisions(context.Background(), "node-no-revisions")
	if err != nil {
		t.Fatalf("ListRevisions() error = %v", err)
	}
	if got == nil {
		t.Fatalf("got = nil, want non-nil empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("len(got) = %d, want 0", len(got))
	}
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 (read-only path)", runner.calls)
	}
}

func TestDraftRepositoryListRevisionsReturnsOnlyMatchingNodeOrderedByRevisionNumber(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	// Seed revisions for the target node out of revision_number order to verify
	// the ORDER BY clause, plus a revision belonging to a different node_id to
	// verify the WHERE filter.
	seed := []draft.Revision{
		{RevisionID: "rev-list-a", NodeID: "node-list", RevisionNumber: 3, Payload: []byte(`{"v":3}`)},
		{RevisionID: "rev-list-b", NodeID: "node-list", RevisionNumber: 1, Payload: []byte(`{"v":1}`)},
		{RevisionID: "rev-list-c", NodeID: "node-list", RevisionNumber: 2, Payload: []byte(`{"v":2}`)},
		{RevisionID: "rev-list-other", NodeID: "node-other", RevisionNumber: 1, Payload: []byte(`{"other":true}`)},
	}
	created := make(map[string]draft.Revision, len(seed))
	for _, in := range seed {
		c, err := repo.CreateRevision(ctx, in)
		if err != nil {
			t.Fatalf("seed CreateRevision(%q) error = %v", in.RevisionID, err)
		}
		created[in.RevisionID] = c
	}

	// Use a recording runner to additionally assert ListRevisions is read-only.
	runner := &recordingRunner{db: db}
	repoWithRunner := storedrafts.NewRepository(db, runner)
	got, err := repoWithRunner.ListRevisions(ctx, "node-list")
	if err != nil {
		t.Fatalf("ListRevisions() error = %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len(got) = %d, want 3 (only node-list)", len(got))
	}
	// revision_number ascending maps to rev-list-b (1), rev-list-c (2),
	// rev-list-a (3); rev-list-other must be excluded.
	wantOrder := []string{"rev-list-b", "rev-list-c", "rev-list-a"}
	for i, wantID := range wantOrder {
		if got[i].RevisionID != wantID {
			t.Fatalf("got[%d].RevisionID = %q, want %q (ascending revision_number)", i, got[i].RevisionID, wantID)
		}
		want := created[wantID]
		if got[i].NodeID != want.NodeID {
			t.Fatalf("got[%d].NodeID = %q, want %q", i, got[i].NodeID, want.NodeID)
		}
		if got[i].RevisionNumber != want.RevisionNumber {
			t.Fatalf("got[%d].RevisionNumber = %d, want %d", i, got[i].RevisionNumber, want.RevisionNumber)
		}
		if !bytesEqual(got[i].Payload, want.Payload) {
			t.Fatalf("got[%d].Payload = %q, want %q", i, got[i].Payload, want.Payload)
		}
		if got[i].CreatedAt.Location() != time.UTC {
			t.Fatalf("got[%d].CreatedAt not UTC: %s", i, got[i].CreatedAt)
		}
		if !got[i].CreatedAt.Equal(want.CreatedAt) {
			t.Fatalf("got[%d].CreatedAt = %s, want %s", i, got[i].CreatedAt, want.CreatedAt)
		}
	}
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 (read-only path)", runner.calls)
	}
}

func TestDraftRepositoryListRevisionsPersistsOrderAfterReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	// Seed out of revision_number order to exercise the ORDER BY clause on
	// reopen as well.
	seed := []draft.Revision{
		{RevisionID: "rev-reopen-2", NodeID: "node-reopen", RevisionNumber: 2, Payload: []byte(`{"v":2}`)},
		{RevisionID: "rev-reopen-1", NodeID: "node-reopen", RevisionNumber: 1, Payload: []byte(`{"v":1}`)},
	}
	for _, in := range seed {
		if _, err := repo.CreateRevision(ctx, in); err != nil {
			t.Fatalf("seed CreateRevision(%q) error = %v", in.RevisionID, err)
		}
	}
	before, err := repo.ListRevisions(ctx, "node-reopen")
	if err != nil {
		t.Fatalf("ListRevisions() before reopen error = %v", err)
	}
	if len(before) != 2 || before[0].RevisionID != "rev-reopen-1" || before[1].RevisionID != "rev-reopen-2" {
		t.Fatalf("before reopen order = %v, want [rev-reopen-1, rev-reopen-2]", before)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	repo2 := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	after, err := repo2.ListRevisions(ctx, "node-reopen")
	if err != nil {
		t.Fatalf("ListRevisions() after reopen error = %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("len(after) = %d, want %d", len(after), len(before))
	}
	for i := range before {
		if after[i].RevisionID != before[i].RevisionID {
			t.Fatalf("after[%d].RevisionID = %q, want %q", i, after[i].RevisionID, before[i].RevisionID)
		}
		if after[i].NodeID != before[i].NodeID {
			t.Fatalf("after[%d].NodeID = %q, want %q", i, after[i].NodeID, before[i].NodeID)
		}
		if after[i].RevisionNumber != before[i].RevisionNumber {
			t.Fatalf("after[%d].RevisionNumber = %d, want %d", i, after[i].RevisionNumber, before[i].RevisionNumber)
		}
		if !bytesEqual(after[i].Payload, before[i].Payload) {
			t.Fatalf("after[%d].Payload = %q, want %q", i, after[i].Payload, before[i].Payload)
		}
		if !after[i].CreatedAt.Equal(before[i].CreatedAt) {
			t.Fatalf("after[%d].CreatedAt = %s, want %s", i, after[i].CreatedAt, before[i].CreatedAt)
		}
	}
}

func TestDraftRepositoryListRevisionsRejectsNilContext(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	_, err := repo.ListRevisions(nil, "node-1")
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for nil ctx", runner.calls)
	}
}

func TestDraftRepositoryListRevisionsRejectsInvalidNodeID(t *testing.T) {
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
			_, err := repo.ListRevisions(context.Background(), tc.nodeID)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid node_id", runner.calls)
			}
		})
	}
}

func TestDraftRepositoryListRevisionsRejectsNilDB(t *testing.T) {
	var db *sql.DB
	if _, err := storedrafts.NewRepository(db, nil).ListRevisions(context.Background(), "node-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	// ListRevisions is read-only and does not use the transaction seam, so a
	// nil/typed-nil runner must NOT surface as unavailable. Only a missing db
	// is a hard dependency. A nil runner with a real db still reads (here it
	// finds no rows and returns a non-nil empty slice).
	opened, _ := openDraftDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storedrafts.TxRunner = typedNil
	got, err := storedrafts.NewRepository(opened, runner).ListRevisions(context.Background(), "node-no-revisions")
	if err != nil {
		t.Fatalf("nil runner ListRevisions() error = %v, want nil (read-only path ignores runner)", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("nil runner got = %v, want non-nil empty slice", got)
	}
	got2, err := storedrafts.NewRepository(opened, nil).ListRevisions(context.Background(), "node-no-revisions")
	if err != nil {
		t.Fatalf("nil runner interface ListRevisions() error = %v, want nil (read-only path ignores runner)", err)
	}
	if got2 == nil || len(got2) != 0 {
		t.Fatalf("nil runner interface got = %v, want non-nil empty slice", got2)
	}
}

func TestDraftRepositoryGetOrCreateNewRowHasEmptyLastAppliedRevision(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.GetOrCreate(context.Background(), "node-applied-new")
	if err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	if created.LastAppliedRevisionID != "" {
		t.Fatalf("new row LastAppliedRevisionID = %q, want empty", created.LastAppliedRevisionID)
	}
}

func TestDraftRepositorySetAppliedRevisionPersistsAndReadsAfterReopen(t *testing.T) {
	db, path := openDraftDB(t)
	repo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	if _, err := repo.GetOrCreate(ctx, "node-applied-1"); err != nil {
		t.Fatalf("GetOrCreate() error = %v", err)
	}
	runner := &recordingRunner{db: db}
	repoWithRunner := storedrafts.NewRepository(db, runner)
	if err := repoWithRunner.SetAppliedRevision(ctx, "node-applied-1", "revA"); err != nil {
		t.Fatalf("SetAppliedRevision() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}

	// In-memory read back via GetOrCreate hit branch must surface the applied id.
	reread, err := repo.GetOrCreate(ctx, "node-applied-1")
	if err != nil {
		t.Fatalf("GetOrCreate() reread error = %v", err)
	}
	if reread.LastAppliedRevisionID != "revA" {
		t.Fatalf("reread LastAppliedRevisionID = %q, want revA", reread.LastAppliedRevisionID)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	repo2 := storedrafts.NewRepository(reopened, storecore.NewTransactor(reopened))
	after, err := repo2.GetOrCreate(ctx, "node-applied-1")
	if err != nil {
		t.Fatalf("GetOrCreate() after reopen error = %v", err)
	}
	if after.LastAppliedRevisionID != "revA" {
		t.Fatalf("after reopen LastAppliedRevisionID = %q, want revA", after.LastAppliedRevisionID)
	}
}

func TestDraftRepositorySetAppliedRevisionReturnsNotFoundForUnknownNodeID(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	err := repo.SetAppliedRevision(context.Background(), "missing-node", "revA")
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "update")
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("SetAppliedRevision() error = %v, want errors.Is ErrNotFound", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_drafts WHERE node_id = ?`, "missing-node").Scan(&count); err != nil {
		t.Fatalf("observe rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("rows = %d, want 0 for unknown node_id", count)
	}
}

func TestDraftRepositorySetAppliedRevisionRejectsInvalidInput(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	cases := []struct {
		name       string
		nodeID     string
		revisionID string
	}{
		{"empty_node_id", "", "rev-1"},
		{"blank_node_id", " \t", "rev-1"},
		{"leading_space_node_id", " node-1", "rev-1"},
		{"trailing_space_node_id", "node-1 ", "rev-1"},
		{"empty_revision_id", "node-1", ""},
		{"blank_revision_id", "node-1", " \t"},
		{"leading_space_revision_id", "node-1", " rev-1"},
		{"trailing_space_revision_id", "node-1", "rev-1 "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &recordingRunner{db: db}
			repo := storedrafts.NewRepository(db, runner)
			err := repo.SetAppliedRevision(context.Background(), tc.nodeID, tc.revisionID)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestDraftRepositorySetAppliedRevisionRejectsNilContext(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storedrafts.NewRepository(db, runner)
	err := repo.SetAppliedRevision(nil, "node-1", "rev-1")
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for nil ctx", runner.calls)
	}
}

func TestDraftRepositorySetAppliedRevisionRejectsNilAndTypedNilDependencies(t *testing.T) {
	var db *sql.DB
	if err := storedrafts.NewRepository(db, nil).SetAppliedRevision(context.Background(), "node-1", "rev-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openDraftDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storedrafts.TxRunner = typedNil
	if err := storedrafts.NewRepository(opened, runner).SetAppliedRevision(context.Background(), "node-1", "rev-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if err := storedrafts.NewRepository(opened, nil).SetAppliedRevision(context.Background(), "node-1", "rev-1"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestDraftRepositorySetAppliedRevisionMapsTransactionFailuresAndPreservesExistingApplied(t *testing.T) {
	db, _ := openDraftDB(t)
	defer db.Close()
	seedRepo := storedrafts.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	if _, err := seedRepo.GetOrCreate(ctx, "node-applied-tx"); err != nil {
		t.Fatalf("seed GetOrCreate() error = %v", err)
	}
	if err := seedRepo.SetAppliedRevision(ctx, "node-applied-tx", "revExisting"); err != nil {
		t.Fatalf("seed SetAppliedRevision() error = %v", err)
	}
	// The callback mode (rollback then invoke) does not exercise UPDATE
	// meaningfully, so only begin/commit failures are asserted here.
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storedrafts.NewRepository(db, runner)
			err := repo.SetAppliedRevision(ctx, "node-applied-tx", "revAttempt")
			assertCode(t, err, storedrafts.CodeRevisionRepoSetAppliedFailed)
			if !errors.Is(err, tc.cause) {
				t.Fatalf("%s SetAppliedRevision() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			// The existing applied pointer must be unchanged: a begin failure
			// never started a transaction; a commit failure rolled it back.
			var applied sql.NullString
			if err := db.QueryRow(`SELECT last_applied_revision_id FROM node_drafts WHERE node_id = ?`, "node-applied-tx").Scan(&applied); err != nil {
				t.Fatalf("observe row: %v", err)
			}
			if !applied.Valid || applied.String != "revExisting" {
				t.Fatalf("%s left last_applied_revision_id = %+v, want revExisting", tc.mode, applied)
			}
		})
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
