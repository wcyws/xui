package relay_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	relay "github.com/wcyws/xui/internal/controller/relay"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storerelay "github.com/wcyws/xui/internal/controller/store/relay"
	relaymigrations "github.com/wcyws/xui/migrations/controller/relay"
)

func TestRelayRepositoryCreatesOpaquePayloadAndPersistsAfterReopen(t *testing.T) {
	db, path := openRelayDB(t)
	payload := []byte(`{"kind":"vless","settings":{}}`)
	input := relay.RelayLink{
		ID:            "relay-1",
		SourceNodeID:  "source-node",
		LandingNodeID: "landing-node",
		Payload:       append([]byte(nil), payload...),
		CreatedAt:     time.Unix(7, 8),
		UpdatedAt:     time.Unix(9, 10),
	}
	inputBefore := cloneRelayLink(input)
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
	}
	if !bytesEqual(created.Payload, payload) {
		t.Fatalf("returned payload = %x, want %x", created.Payload, payload)
	}
	if &created.Payload[0] == &input.Payload[0] {
		t.Fatal("returned payload shares input backing array")
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("returned timestamps = (%s, %s), want same UTC instant", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(time.Unix(9, 10)) {
		t.Fatalf("returned CreatedAt = %s, want generated timestamp", created.CreatedAt)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	var got relay.RelayLink
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, source_node_id, landing_node_id, payload, created_at, updated_at FROM relay_links WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.SourceNodeID, &got.LandingNodeID, &got.Payload, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted relay link: %v", err)
	}
	if got.ID != input.ID || got.SourceNodeID != input.SourceNodeID || got.LandingNodeID != input.LandingNodeID || !bytesEqual(got.Payload, payload) {
		t.Fatalf("persisted relay link = %#v, want input fields/payload", got)
	}
	parsedCreated, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAt, err)
	}
	parsedUpdated, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		t.Fatalf("parse updated_at %q: %v", updatedAt, err)
	}
	if parsedCreated.Location() != time.UTC || !parsedCreated.Equal(parsedUpdated) || createdAt != updatedAt {
		t.Fatalf("persisted timestamps = (%q, %q), want exact UTC equality", createdAt, updatedAt)
	}
}

func TestRelayRepositoryRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storerelay.NewRepository(db, runner)
	base := relay.RelayLink{ID: "id", SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload")}
	cases := []struct {
		name   string
		mutate func(*relay.RelayLink)
	}{
		{"empty_id", func(r *relay.RelayLink) { r.ID = "" }},
		{"blank_id", func(r *relay.RelayLink) { r.ID = " \t" }},
		{"trimmed_id", func(r *relay.RelayLink) { r.ID = " id" }},
		{"empty_source_node_id", func(r *relay.RelayLink) { r.SourceNodeID = "" }},
		{"blank_source_node_id", func(r *relay.RelayLink) { r.SourceNodeID = "\n" }},
		{"trimmed_source_node_id", func(r *relay.RelayLink) { r.SourceNodeID = " source" }},
		{"empty_landing_node_id", func(r *relay.RelayLink) { r.LandingNodeID = "" }},
		{"blank_landing_node_id", func(r *relay.RelayLink) { r.LandingNodeID = "\t" }},
		{"trimmed_landing_node_id", func(r *relay.RelayLink) { r.LandingNodeID = " landing" }},
		{"empty_payload", func(r *relay.RelayLink) { r.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneRelayLink(base)
			tc.mutate(&candidate)
			_, err := repo.Create(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestRelayRepositoryDuplicateDoesNotOverwriteAndUsesOneTransaction(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	first := relay.RelayLink{ID: "duplicate-id", SourceNodeID: "old-source", LandingNodeID: "old-landing", Payload: []byte("old-payload")}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storerelay.NewRepository(db, firstRunner)
	if _, err := firstRepo.Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.SourceNodeID = "new-source"
	second.LandingNodeID = "new-landing"
	second.Payload = []byte("new-payload")
	secondRunner := &recordingRunner{db: db}
	secondRepo := storerelay.NewRepository(db, secondRunner)
	created, err := secondRepo.Create(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate Create() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, relay.RelayLink{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var sourceNodeID, landingNodeID string
	var stored []byte
	if err := db.QueryRow(`SELECT source_node_id, landing_node_id, payload FROM relay_links WHERE id = ?`, first.ID).Scan(&sourceNodeID, &landingNodeID, &stored); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if sourceNodeID != first.SourceNodeID || landingNodeID != first.LandingNodeID || !bytesEqual(stored, first.Payload) {
		t.Fatalf("duplicate row = (%q, %q, %q), want original", sourceNodeID, landingNodeID, stored)
	}
}

func TestRelayRepositoryDomainErrorsHaveExactDiagnostics(t *testing.T) {
	type errorCase struct {
		name      string
		id        string
		phase     string
		code      derrors.Code
		cause     error
		invoke    func(*sql.DB, relay.RelayLink) (error, int)
		wantRows  int
		wantCause bool
	}
	beginCause := errors.New("forced begin failure")
	commitCause := errors.New("forced commit failure")
	cases := []errorCase{
		{
			name:  "invalid",
			id:    "invalid-id",
			phase: "entity",
			code:  derrors.CodeInvalid,
			invoke: func(db *sql.DB, input relay.RelayLink) (error, int) {
				input.SourceNodeID = ""
				runner := &recordingRunner{db: db}
				_, err := storerelay.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
		},
		{
			name:  "unavailable",
			id:    "unavailable-id",
			phase: "dependencies",
			code:  derrors.CodeUnavailable,
			invoke: func(db *sql.DB, input relay.RelayLink) (error, int) {
				_, err := storerelay.NewRepository(db, nil).Create(context.Background(), input)
				return err, 0
			},
		},
		{
			name:  "conflict",
			id:    "conflict-id",
			phase: "insert",
			code:  derrors.CodeConflict,
			invoke: func(db *sql.DB, input relay.RelayLink) (error, int) {
				firstRunner := &recordingRunner{db: db}
				if _, err := storerelay.NewRepository(db, firstRunner).Create(context.Background(), input); err != nil {
					return err, firstRunner.calls
				}
				secondRunner := &recordingRunner{db: db}
				_, err := storerelay.NewRepository(db, secondRunner).Create(context.Background(), input)
				return err, secondRunner.calls
			},
			wantRows: 1,
		},
		{
			name:  "begin",
			id:    "begin-id",
			phase: "begin",
			code:  storerelay.CodeRelayRepoCreateFailed,
			cause: beginCause,
			invoke: func(db *sql.DB, input relay.RelayLink) (error, int) {
				runner := &recordingRunner{db: db, mode: "begin", cause: beginCause}
				_, err := storerelay.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
			wantCause: true,
		},
		{
			name:  "insert",
			id:    "insert-id",
			phase: "insert",
			code:  storerelay.CodeRelayRepoCreateFailed,
			cause: sql.ErrTxDone,
			invoke: func(db *sql.DB, input relay.RelayLink) (error, int) {
				runner := &recordingRunner{db: db, mode: "callback"}
				_, err := storerelay.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
			wantCause: true,
		},
		{
			name:  "commit",
			id:    "commit-id",
			phase: "commit",
			code:  storerelay.CodeRelayRepoCreateFailed,
			cause: commitCause,
			invoke: func(db *sql.DB, input relay.RelayLink) (error, int) {
				runner := &recordingRunner{db: db, mode: "commit", cause: commitCause}
				_, err := storerelay.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
			wantCause: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openRelayDB(t)
			defer db.Close()
			input := relay.RelayLink{
				ID:            tc.id,
				SourceNodeID:  "diagnostic-source",
				LandingNodeID: "diagnostic-landing",
				Payload:       []byte("diagnostic-payload"),
			}
			err, calls := tc.invoke(db, input)
			assertExactDomainError(t, err, tc.code, tc.phase, input, tc.cause, tc.wantCause)
			if tc.name == "invalid" || tc.name == "unavailable" {
				if calls != 0 {
					t.Fatalf("%s WithTx calls = %d, want 0", tc.name, calls)
				}
			} else if calls != 1 {
				t.Fatalf("%s WithTx calls = %d, want 1", tc.name, calls)
			}
			var rows int
			if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, input.ID).Scan(&rows); err != nil {
				t.Fatalf("observe %s rows: %v", tc.name, err)
			}
			if rows != tc.wantRows {
				t.Fatalf("%s rows = %d, want %d", tc.name, rows, tc.wantRows)
			}
		})
	}
}

func TestRelayRepositoryRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := relay.RelayLink{ID: "id", SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload")}
	var db *sql.DB
	if _, err := storerelay.NewRepository(db, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openRelayDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storerelay.TxRunner = typedNil
	if _, err := storerelay.NewRepository(opened, runner).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storerelay.NewRepository(opened, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestRelayRepositoryRejectsNilContext(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	valid := relay.RelayLink{ID: "id", SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload")}
	runner := &recordingRunner{db: db}
	_, err := storerelay.NewRepository(db, runner).Create(nil, valid)
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if runner.calls != 0 {
		t.Fatalf("nil-context WithTx calls = %d, want 0", runner.calls)
	}
	if strings.Contains(err.Error(), string(valid.Payload)) {
		t.Fatalf("nil-context error leaks payload: %q", err)
	}
}

func TestRelayRepositoryMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantPhase: "insert"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			valid := relay.RelayLink{ID: "failure-" + tc.mode, SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload")}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storerelay.NewRepository(db, runner)
			_, err := repo.Create(context.Background(), valid)
			assertCode(t, err, storerelay.CodeRelayRepoCreateFailed)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback Create() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s Create() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, valid.ID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestRelayRepositoryCancellationClosedDBAndDiagnostics(t *testing.T) {
	db, _ := openRelayDB(t)
	runner := &recordingRunner{db: db}
	repo := storerelay.NewRepository(db, runner)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	link := relay.RelayLink{ID: "cancel-id", SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload-secret")}
	_, err := repo.Create(ctx, link)
	assertCode(t, err, storerelay.CodeRelayRepoCreateFailed)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Create() error = %v, want context.Canceled cause", err)
	}
	if strings.Contains(err.Error(), string(link.Payload)) {
		t.Fatalf("canceled error leaks payload: %q", err)
	}
	if runner.calls != 0 {
		t.Fatalf("canceled WithTx calls = %d, want 0", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, link.ID).Scan(&count); err != nil {
		t.Fatalf("observe canceled row: %v", err)
	}
	if count != 0 {
		t.Fatalf("canceled Create() left %d rows, want 0", count)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	closedRepo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	_, err = closedRepo.Create(context.Background(), link)
	assertCode(t, err, storerelay.CodeRelayRepoCreateFailed)
	if strings.Contains(err.Error(), string(link.Payload)) {
		t.Fatalf("closed DB error leaks payload: %q", err)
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

func openRelayDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := storecore.NewMigrator(db, relaymigrations.Definitions()).Migrate(context.Background()); err != nil {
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

func assertExactDomainError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input relay.RelayLink, cause error, wantCause bool) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want domain code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "storerelay.Repository.Create" {
		t.Fatalf("domain op = %q, want storerelay.Repository.Create", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storerelay.EventRelayRepoCreate},
		{Key: "phase", Value: wantPhase},
		{Key: "relay_id", Value: input.ID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if strings.Contains(err.Error(), string(input.Payload)) {
		t.Fatalf("domain error leaks payload: %q", err)
	}
	if wantCause && !errors.Is(err, cause) {
		t.Fatalf("domain error = %v, want cause %v", err, cause)
	}
}

func cloneRelayLink(input relay.RelayLink) relay.RelayLink {
	input.Payload = append([]byte(nil), input.Payload...)
	return input
}

func bytesEqual(left, right []byte) bool {
	return reflect.DeepEqual(left, right)
}

var _ storerelay.TxRunner = (*recordingRunner)(nil)

func TestRelayRepositoryGetReadsCreatedRowAndPersistsAfterReopen(t *testing.T) {
	db, path := openRelayDB(t)
	payload := []byte(`{"kind":"vless","settings":{}}`)
	input := relay.RelayLink{
		ID:            "relay-get-target",
		SourceNodeID:  "source-node",
		LandingNodeID: "landing-node",
		Payload:       append([]byte(nil), payload...),
	}
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != created.ID || got.SourceNodeID != created.SourceNodeID || got.LandingNodeID != created.LandingNodeID {
		t.Fatalf("Get() fields = (%q, %q, %q), want created (%q, %q, %q)",
			got.ID, got.SourceNodeID, got.LandingNodeID,
			created.ID, created.SourceNodeID, created.LandingNodeID)
	}
	if !bytesEqual(got.Payload, created.Payload) {
		t.Fatalf("Get() payload = %x, want %x", got.Payload, created.Payload)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("Get() timestamps = (%s, %s), want (%s, %s)",
			got.CreatedAt, got.UpdatedAt, created.CreatedAt, created.UpdatedAt)
	}
	if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("Get() timestamp locations = (%v, %v), want UTC",
			got.CreatedAt.Location(), got.UpdatedAt.Location())
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	gotReopened, err := storerelay.NewRepository(reopened, nil).Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(gotReopened, got) {
		t.Fatalf("Get() after reopen = %#v, want %#v", gotReopened, got)
	}
}

func TestRelayRepositoryGetMissingReturnsNotFound(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	got, err := storerelay.NewRepository(db, nil).Get(context.Background(), "relay-get-missing")
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "lookup")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Get(missing) error = %v, want sql.ErrNoRows cause", err)
	}
	if !reflect.DeepEqual(got, relay.RelayLink{}) {
		t.Fatalf("Get(missing) = %#v, want zero entity", got)
	}
}

func TestRelayRepositoryGetRejectsInvalidRelayID(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	for _, relayID := range []string{"", " ", " relay", "relay ", "relay\t"} {
		got, err := storerelay.NewRepository(db, nil).Get(context.Background(), relayID)
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "entity")
		if !reflect.DeepEqual(got, relay.RelayLink{}) {
			t.Fatalf("Get(%q) = %#v, want zero entity", relayID, got)
		}
	}
}

func TestRelayRepositoryGetRejectsNilContextAndNilDB(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()

	got, err := storerelay.NewRepository(db, nil).Get(nil, "relay-get-nil-ctx")
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if !reflect.DeepEqual(got, relay.RelayLink{}) {
		t.Fatalf("nil context Get() = %#v, want zero entity", got)
	}

	var nilRepo *storerelay.Repository
	got, err = nilRepo.Get(context.Background(), "relay-get-nil-repo")
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if !reflect.DeepEqual(got, relay.RelayLink{}) {
		t.Fatalf("nil receiver Get() = %#v, want zero entity", got)
	}

	got, err = storerelay.NewRepository(nil, nil).Get(context.Background(), "relay-get-nil-db")
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if !reflect.DeepEqual(got, relay.RelayLink{}) {
		t.Fatalf("nil db Get() = %#v, want zero entity", got)
	}
}

func TestRelayRepositoryUpdateMutatesFieldsAndPersistsAfterReopen(t *testing.T) {
	db, path := openRelayDB(t)
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), relay.RelayLink{
		ID:            "relay-update-target",
		SourceNodeID:  "source-node",
		LandingNodeID: "landing-node",
		Payload:       []byte(`{"kind":"vless","settings":{}}`),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	update := relay.RelayLink{
		ID:            created.ID,
		SourceNodeID:  "new-source",
		LandingNodeID: "new-landing",
		Payload:       []byte(`{"kind":"trojan","settings":{"a":1}}`),
	}
	updateBefore := cloneRelayLink(update)
	updated, err := repo.Update(context.Background(), update)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if !reflect.DeepEqual(update, updateBefore) {
		t.Fatalf("Update() mutated input: got %#v want %#v", update, updateBefore)
	}
	if updated.ID != update.ID || updated.SourceNodeID != update.SourceNodeID || updated.LandingNodeID != update.LandingNodeID {
		t.Fatalf("updated fields = (%q, %q, %q), want input fields",
			updated.ID, updated.SourceNodeID, updated.LandingNodeID)
	}
	if !bytesEqual(updated.Payload, update.Payload) {
		t.Fatalf("updated payload = %x, want %x", updated.Payload, update.Payload)
	}
	if &updated.Payload[0] == &update.Payload[0] {
		t.Fatal("updated payload shares input backing array")
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("updated CreatedAt = %s, want created %s", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("updated UpdatedAt = %s, want after created %s", updated.UpdatedAt, created.UpdatedAt)
	}
	if updated.CreatedAt.Location() != time.UTC || updated.UpdatedAt.Location() != time.UTC {
		t.Fatalf("updated timestamp locations = (%v, %v), want UTC",
			updated.CreatedAt.Location(), updated.UpdatedAt.Location())
	}

	got, err := repo.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() after Update error = %v", err)
	}
	if got.SourceNodeID != update.SourceNodeID || got.LandingNodeID != update.LandingNodeID || !bytesEqual(got.Payload, update.Payload) {
		t.Fatalf("Get() after Update = (%q, %q, %x), want updated fields",
			got.SourceNodeID, got.LandingNodeID, got.Payload)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("Get() CreatedAt = %s, want created %s (immutable)", got.CreatedAt, created.CreatedAt)
	}
	if !got.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("Get() UpdatedAt = %s, want updated %s", got.UpdatedAt, updated.UpdatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	gotReopened, err := storerelay.NewRepository(reopened, nil).Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(gotReopened, got) {
		t.Fatalf("Get() after reopen = %#v, want %#v", gotReopened, got)
	}
}

func TestRelayRepositoryUpdateMissingReturnsNotFound(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	update := relay.RelayLink{
		ID:            "relay-update-missing",
		SourceNodeID:  "source",
		LandingNodeID: "landing",
		Payload:       []byte("payload"),
	}
	updated, err := storerelay.NewRepository(db, storecore.NewTransactor(db)).Update(context.Background(), update)
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "lookup")
	if !reflect.DeepEqual(updated, relay.RelayLink{}) {
		t.Fatalf("Update(missing) = %#v, want zero entity", updated)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, update.ID).Scan(&count); err != nil {
		t.Fatalf("observe missing row: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing Update() left %d rows, want 0", count)
	}
}

func TestRelayRepositoryUpdateRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storerelay.NewRepository(db, runner)
	base := relay.RelayLink{ID: "id", SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload")}
	cases := []struct {
		name   string
		mutate func(*relay.RelayLink)
	}{
		{"empty_id", func(r *relay.RelayLink) { r.ID = "" }},
		{"blank_id", func(r *relay.RelayLink) { r.ID = " \t" }},
		{"trimmed_id", func(r *relay.RelayLink) { r.ID = " id" }},
		{"empty_source_node_id", func(r *relay.RelayLink) { r.SourceNodeID = "" }},
		{"blank_source_node_id", func(r *relay.RelayLink) { r.SourceNodeID = "\n" }},
		{"trimmed_source_node_id", func(r *relay.RelayLink) { r.SourceNodeID = " source" }},
		{"empty_landing_node_id", func(r *relay.RelayLink) { r.LandingNodeID = "" }},
		{"blank_landing_node_id", func(r *relay.RelayLink) { r.LandingNodeID = "\t" }},
		{"trimmed_landing_node_id", func(r *relay.RelayLink) { r.LandingNodeID = " landing" }},
		{"empty_payload", func(r *relay.RelayLink) { r.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneRelayLink(base)
			tc.mutate(&candidate)
			_, err := repo.Update(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if strings.Contains(err.Error(), string(base.Payload)) {
				t.Fatalf("invalid Update() error leaks payload: %q", err)
			}
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestRelayRepositoryUpdateRejectsNilContextAndNilDependencies(t *testing.T) {
	valid := relay.RelayLink{ID: "id", SourceNodeID: "source", LandingNodeID: "landing", Payload: []byte("payload")}

	db, _ := openRelayDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	_, err := storerelay.NewRepository(db, runner).Update(nil, valid)
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if strings.Contains(err.Error(), string(valid.Payload)) {
		t.Fatalf("nil-context error leaks payload: %q", err)
	}
	if runner.calls != 0 {
		t.Fatalf("nil-context WithTx calls = %d, want 0", runner.calls)
	}

	var nilDB *sql.DB
	if _, err := storerelay.NewRepository(nilDB, nil).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openRelayDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var txRunner storerelay.TxRunner = typedNil
	if _, err := storerelay.NewRepository(opened, txRunner).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storerelay.NewRepository(opened, nil).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestRelayRepositoryUpdateTransactionFailureLeavesRowUnchanged(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	original := relay.RelayLink{
		ID:            "relay-update-failure",
		SourceNodeID:  "source",
		LandingNodeID: "landing",
		Payload:       []byte("payload"),
	}
	if _, err := repo.Create(context.Background(), original); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantPhase: "update"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			update := cloneRelayLink(original)
			update.SourceNodeID = "new-source"
			update.LandingNodeID = "new-landing"
			update.Payload = []byte("new-payload")
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			_, err := storerelay.NewRepository(db, runner).Update(context.Background(), update)
			assertCode(t, err, storerelay.CodeRelayRepoUpdateFailed)
			assertPhase(t, err, tc.wantPhase)
			if strings.Contains(err.Error(), string(update.Payload)) {
				t.Fatalf("%s Update() error leaks payload: %q", tc.mode, err)
			}
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback Update() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s Update() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			if runner.calls != 1 {
				t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
			}
		})
	}

	var sourceNodeID, landingNodeID string
	var stored []byte
	if err := db.QueryRow(`SELECT source_node_id, landing_node_id, payload FROM relay_links WHERE id = ?`, original.ID).Scan(&sourceNodeID, &landingNodeID, &stored); err != nil {
		t.Fatalf("observe row after failures: %v", err)
	}
	if sourceNodeID != original.SourceNodeID || landingNodeID != original.LandingNodeID || !bytesEqual(stored, original.Payload) {
		t.Fatalf("row after failures = (%q, %q, %q), want original unchanged",
			sourceNodeID, landingNodeID, stored)
	}
}

func TestRelayRepositoryListReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()

	got, err := storerelay.NewRepository(db, nil).List(context.Background(), relay.RelayFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got == nil {
		t.Fatal("List() returned nil slice for empty table")
	}
	if len(got) != 0 {
		t.Fatalf("List() length = %d, want 0", len(got))
	}
}

func TestRelayRepositoryListReadsRelayLinksInIDOrderAfterReopen(t *testing.T) {
	db, path := openRelayDB(t)
	creator := storerelay.NewRepository(db, storecore.NewTransactor(db))
	inputs := []relay.RelayLink{
		{ID: "relay-list-zulu", SourceNodeID: "source-zulu", LandingNodeID: "landing-zulu", Payload: []byte(`{"z":1}`)},
		{ID: "relay-list-alpha", SourceNodeID: "source-alpha", LandingNodeID: "landing-alpha", Payload: []byte(`{"a":1}`)},
		{ID: "relay-list-mike", SourceNodeID: "source-mike", LandingNodeID: "landing-mike", Payload: []byte(`{"m":1}`)},
	}
	created := make([]relay.RelayLink, 0, len(inputs))
	for _, input := range inputs {
		got, err := creator.Create(context.Background(), input)
		if err != nil {
			t.Fatalf("Create(%q) error = %v", input.ID, err)
		}
		created = append(created, got)
	}

	got, err := storerelay.NewRepository(db, nil).List(context.Background(), relay.RelayFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	want := []relay.RelayLink{created[1], created[2], created[0]} // alpha, mike, zulu by id ASC
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, want %#v", got, want)
	}
	if got == nil {
		t.Fatal("List() returned nil slice for non-empty table")
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	gotReopened, err := storerelay.NewRepository(reopened, nil).List(context.Background(), relay.RelayFilter{})
	if err != nil {
		t.Fatalf("List() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(gotReopened, got) {
		t.Fatalf("List() after reopen = %#v, want %#v", gotReopened, got)
	}
}

func TestRelayRepositoryListRejectsNilContextAndNilDB(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()

	got, err := storerelay.NewRepository(db, nil).List(nil, relay.RelayFilter{})
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context List() slice = %#v, want nil", got)
	}

	var nilRepo *storerelay.Repository
	got, err = nilRepo.List(context.Background(), relay.RelayFilter{})
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver List() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storerelay.NewRepository(nilDB, nil).List(context.Background(), relay.RelayFilter{})
	assertCode(t, err, derrors.CodeUnavailable)
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB List() slice = %#v, want nil", got)
	}
}

func TestRelayRepositoryDeleteRemovesRowAndPersistsAfterReopen(t *testing.T) {
	db, path := openRelayDB(t)
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), relay.RelayLink{
		ID:            "relay-delete-target",
		SourceNodeID:  "source-node",
		LandingNodeID: "landing-node",
		Payload:       []byte(`{"kind":"vless","settings":{}}`),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	runner := &recordingRunner{db: db}
	deleteRepo := storerelay.NewRepository(db, runner)
	if err := deleteRepo.Delete(context.Background(), created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("Delete() WithTx calls = %d, want 1", runner.calls)
	}

	if _, err := repo.Get(context.Background(), created.ID); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Get() after Delete() error = %v, want not found", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, created.ID).Scan(&count); err != nil {
		t.Fatalf("observe rows after Delete(): %v", err)
	}
	if count != 0 {
		t.Fatalf("rows after Delete() = %d, want 0", count)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	if _, err := storerelay.NewRepository(reopened, nil).Get(context.Background(), created.ID); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Get() after reopen error = %v, want not found", err)
	}
	var reopenCount int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, created.ID).Scan(&reopenCount); err != nil {
		t.Fatalf("observe rows after reopen: %v", err)
	}
	if reopenCount != 0 {
		t.Fatalf("rows after reopen = %d, want 0", reopenCount)
	}
}

func TestRelayRepositoryDeleteMissingReturnsNotFound(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	err := storerelay.NewRepository(db, runner).Delete(context.Background(), "relay-delete-missing")
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "delete")
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Delete(missing) error = %v, want ErrNotFound sentinel", err)
	}
	if runner.calls != 1 {
		t.Fatalf("Delete(missing) WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, "relay-delete-missing").Scan(&count); err != nil {
		t.Fatalf("observe missing row: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing Delete() left %d rows, want 0", count)
	}
}

func TestRelayRepositoryDeleteTwiceReturnsNotFound(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), relay.RelayLink{
		ID:            "relay-delete-twice",
		SourceNodeID:  "source",
		LandingNodeID: "landing",
		Payload:       []byte("payload"),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := repo.Delete(context.Background(), created.ID); err != nil {
		t.Fatalf("first Delete() error = %v", err)
	}
	err = repo.Delete(context.Background(), created.ID)
	assertCode(t, err, derrors.CodeNotFound)
	assertPhase(t, err, "delete")
}

func TestRelayRepositoryDeleteRejectsInvalidRelayID(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	for _, relayID := range []string{"", " ", " relay", "relay ", "relay\t"} {
		runner := &recordingRunner{db: db}
		err := storerelay.NewRepository(db, runner).Delete(context.Background(), relayID)
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "entity")
		if runner.calls != 0 {
			t.Fatalf("Delete(%q) WithTx calls = %d, want 0", relayID, runner.calls)
		}
	}
}

func TestRelayRepositoryDeleteRejectsNilContextAndNilDependencies(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	err := storerelay.NewRepository(db, runner).Delete(nil, "relay-delete-nil-ctx")
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if runner.calls != 0 {
		t.Fatalf("nil-context WithTx calls = %d, want 0", runner.calls)
	}

	var nilDB *sql.DB
	if err := storerelay.NewRepository(nilDB, nil).Delete(context.Background(), "relay-delete-nil-db"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openRelayDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var txRunner storerelay.TxRunner = typedNil
	if err := storerelay.NewRepository(opened, txRunner).Delete(context.Background(), "relay-delete-typed-nil"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if err := storerelay.NewRepository(opened, nil).Delete(context.Background(), "relay-delete-nil-runner"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestRelayRepositoryDeleteTransactionFailureLeavesRowUnchanged(t *testing.T) {
	db, _ := openRelayDB(t)
	defer db.Close()
	repo := storerelay.NewRepository(db, storecore.NewTransactor(db))
	original := relay.RelayLink{
		ID:            "relay-delete-failure",
		SourceNodeID:  "source",
		LandingNodeID: "landing",
		Payload:       []byte("payload"),
	}
	if _, err := repo.Create(context.Background(), original); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	cases := []struct {
		mode      string
		cause     error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantPhase: "delete"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			err := storerelay.NewRepository(db, runner).Delete(context.Background(), original.ID)
			assertCode(t, err, storerelay.CodeRelayRepoDeleteFailed)
			assertPhase(t, err, tc.wantPhase)
			assertExactDeleteErrorContext(t, err, tc.wantPhase, original.ID)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback Delete() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s Delete() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			if runner.calls != 1 {
				t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
			}
		})
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM relay_links WHERE id = ?`, original.ID).Scan(&count); err != nil {
		t.Fatalf("observe row after failures: %v", err)
	}
	if count != 1 {
		t.Fatalf("rows after failures = %d, want 1 (unchanged)", count)
	}
}

func assertExactDeleteErrorContext(t *testing.T, err error, wantPhase, relayID string) {
	t.Helper()
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Op != "storerelay.Repository.Delete" {
		t.Fatalf("domain op = %q, want storerelay.Repository.Delete", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storerelay.EventRelayRepoDelete},
		{Key: "phase", Value: wantPhase},
		{Key: "relay_id", Value: relayID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
}
