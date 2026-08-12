package templates_test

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
	"github.com/wcyws/xui/internal/controller/store/core"
	storetemplates "github.com/wcyws/xui/internal/controller/store/templates"
	"github.com/wcyws/xui/internal/controller/templates"
	templatemigrations "github.com/wcyws/xui/migrations/controller/templates"
)

func TestTemplateRepositoryCreatesOpaquePayloadAndPersistsAfterReopen(t *testing.T) {
	db, path := openTemplateDB(t)
	payload := []byte(`{"inbounds":[]}`)
	input := templates.Template{
		ID:        "template-1",
		Name:      "primary",
		Payload:   append([]byte(nil), payload...),
		CreatedAt: time.Unix(7, 8),
		UpdatedAt: time.Unix(9, 10),
	}
	inputBefore := cloneTemplate(input)
	repo := storetemplates.NewRepository(db, core.NewTransactor(db))
	created, err := repo.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
	}
	if !bytesEqual(created.Payload, payload) {
		t.Fatalf("returned payload = %s, want %s", created.Payload, payload)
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
	var got templates.Template
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, name, payload, created_at, updated_at FROM templates WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.Name, &got.Payload, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted template: %v", err)
	}
	if got.ID != input.ID || got.Name != input.Name || !bytesEqual(got.Payload, payload) {
		t.Fatalf("persisted template = %#v, want input fields/payload", got)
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

func TestTemplateRepositoryRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storetemplates.NewRepository(db, runner)
	base := templates.Template{ID: "id", Name: "name", Payload: []byte("payload")}
	cases := []struct {
		name   string
		mutate func(*templates.Template)
	}{
		{"empty_id", func(t *templates.Template) { t.ID = "" }},
		{"blank_id", func(t *templates.Template) { t.ID = " \t" }},
		{"trimmed_id", func(t *templates.Template) { t.ID = " id" }},
		{"empty_name", func(t *templates.Template) { t.Name = "" }},
		{"blank_name", func(t *templates.Template) { t.Name = "\n" }},
		{"trimmed_name", func(t *templates.Template) { t.Name = "name " }},
		{"empty_payload", func(t *templates.Template) { t.Payload = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneTemplate(base)
			tc.mutate(&candidate)
			_, err := repo.Create(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestTemplateRepositoryDuplicateDoesNotOverwriteAndUsesOneTransaction(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	first := templates.Template{ID: "duplicate-id", Name: "old", Payload: []byte("old-payload")}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storetemplates.NewRepository(db, firstRunner)
	if _, err := firstRepo.Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.Name = "new"
	second.Payload = []byte("new-payload")
	secondRunner := &recordingRunner{db: db}
	secondRepo := storetemplates.NewRepository(db, secondRunner)
	created, err := secondRepo.Create(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate Create() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, templates.Template{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var name string
	var stored []byte
	if err := db.QueryRow(`SELECT name, payload FROM templates WHERE id = ?`, first.ID).Scan(&name, &stored); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if name != first.Name || !bytesEqual(stored, first.Payload) {
		t.Fatalf("duplicate row = (%q, %q), want original", name, stored)
	}
}

func TestTemplateRepositoryRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := templates.Template{ID: "id", Name: "name", Payload: []byte("payload")}
	var db *sql.DB
	if _, err := storetemplates.NewRepository(db, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openTemplateDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storetemplates.TxRunner = typedNil
	if _, err := storetemplates.NewRepository(opened, runner).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storetemplates.NewRepository(opened, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestTemplateRepositoryNilContextRejectedBeforeTransaction(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storetemplates.NewRepository(db, runner)
	valid := templates.Template{ID: "id", Name: "name", Payload: []byte("payload")}
	_, err := repo.Create(nil, valid)
	assertCode(t, err, derrors.CodeInvalid)
	if runner.calls != 0 {
		t.Fatalf("nil ctx WithTx calls = %d, want 0", runner.calls)
	}
}

func TestTemplateRepositoryMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openTemplateDB(t)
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
			valid := templates.Template{ID: "failure-" + tc.mode, Name: "name", Payload: []byte("payload")}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storetemplates.NewRepository(db, runner)
			_, err := repo.Create(context.Background(), valid)
			assertCode(t, err, storetemplates.CodeTemplateRepoCreateFailed)
			if tc.mode == "callback" {
				if !errors.Is(err, sql.ErrTxDone) {
					t.Fatalf("callback Create() error = %v, want sql.ErrTxDone cause", err)
				}
			} else if !errors.Is(err, tc.cause) {
				t.Fatalf("%s Create() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if strings.Contains(err.Error(), "payload") && strings.Contains(err.Error(), string(valid.Payload)) {
				t.Fatalf("%s error leaks payload: %q", tc.mode, err)
			}
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM templates WHERE id = ?`, valid.ID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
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

func openTemplateDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := core.NewMigrator(db, templatemigrations.Definitions()).Migrate(context.Background()); err != nil {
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

func cloneTemplate(input templates.Template) templates.Template {
	input.Payload = append([]byte(nil), input.Payload...)
	return input
}

func bytesEqual(left, right []byte) bool {
	return reflect.DeepEqual(left, right)
}

var _ storetemplates.TxRunner = (*recordingRunner)(nil)
