package templates_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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

func TestTemplateRepositoryGetRoundTripsCreatedRowAfterReopen(t *testing.T) {
	db, path := openTemplateDB(t)
	payload := []byte(`{"inbounds":[{"port":3006}]}`)
	repo := storetemplates.NewRepository(db, core.NewTransactor(db))
	created, err := repo.Create(context.Background(), templates.Template{
		ID:      "template-get-target",
		Name:    "primary",
		Payload: append([]byte(nil), payload...),
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	// Seed an adjacent row to prove Get selects only the requested ID.
	if _, err := repo.Create(context.Background(), templates.Template{
		ID:      "template-get-adjacent",
		Name:    "adjacent",
		Payload: []byte(`{"inbounds":[]}`),
	}); err != nil {
		t.Fatalf("Create(adjacent) error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	getRepo := storetemplates.NewRepository(reopened, nil)
	got, err := getRepo.Get(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != created.ID || got.Name != created.Name || !bytesEqual(got.Payload, payload) {
		t.Fatalf("Get() = %#v, want created fields/payload %#v", got, created)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("Get() timestamps = (%s, %s), want created (%s, %s)", got.CreatedAt, got.UpdatedAt, created.CreatedAt, created.UpdatedAt)
	}
	if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("Get() timestamp locations = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
	}

	missing, err := getRepo.Get(context.Background(), "template-get-missing")
	assertTemplateGetError(t, err, derrors.CodeNotFound, "lookup", "template-get-missing", sql.ErrNoRows)
	if !reflect.DeepEqual(missing, templates.Template{}) {
		t.Fatalf("missing Get() = %#v, want zero template", missing)
	}

	var count int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM templates`).Scan(&count); err != nil {
		t.Fatalf("observe row count: %v", err)
	}
	if count != 2 {
		t.Fatalf("row count after Get = %d, want 2 (read-only)", count)
	}
}

func TestTemplateRepositoryGetRejectsInvalidInputAndDependencies(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	validRepo := storetemplates.NewRepository(db, nil)
	for _, templateID := range []string{"", " ", " id", "id ", "id\t"} {
		t.Run(fmt.Sprintf("invalid_%q", templateID), func(t *testing.T) {
			got, err := validRepo.Get(context.Background(), templateID)
			assertTemplateGetError(t, err, derrors.CodeInvalid, "entity", templateID, nil)
			if !reflect.DeepEqual(got, templates.Template{}) {
				t.Fatalf("Get(%q) = %#v, want zero template", templateID, got)
			}
		})
	}

	var nilRepo *storetemplates.Repository
	got, err := nilRepo.Get(context.Background(), "template-get-nil-repo")
	assertTemplateGetError(t, err, derrors.CodeUnavailable, "dependencies", "template-get-nil-repo", nil)
	if !reflect.DeepEqual(got, templates.Template{}) {
		t.Fatalf("nil repository Get() = %#v, want zero template", got)
	}

	got, err = storetemplates.NewRepository(nil, nil).Get(context.Background(), "template-get-nil-db")
	assertTemplateGetError(t, err, derrors.CodeUnavailable, "dependencies", "template-get-nil-db", nil)
	if !reflect.DeepEqual(got, templates.Template{}) {
		t.Fatalf("nil DB Get() = %#v, want zero template", got)
	}

	got, err = validRepo.Get(nil, "template-get-nil-context")
	assertTemplateGetError(t, err, derrors.CodeInvalid, "context", "template-get-nil-context", nil)
	if !reflect.DeepEqual(got, templates.Template{}) {
		t.Fatalf("nil context Get() = %#v, want zero template", got)
	}
}

func assertTemplateGetError(t *testing.T, err error, wantCode derrors.Code, wantPhase, templateID string, cause error) {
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
	if domainErr.Op != "storetemplates.Repository.Get" {
		t.Fatalf("domain op = %q, want storetemplates.Repository.Get", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetemplates.EventTemplateRepoGet},
		{Key: "phase", Value: wantPhase},
		{Key: "template_id", Value: templateID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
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

func TestTemplateRepositoryUpdateReplacesMutableFieldsAndPreservesCreatedAt(t *testing.T) {
	db, path := openTemplateDB(t)
	repo := storetemplates.NewRepository(db, core.NewTransactor(db))
	original := templates.Template{
		ID:      "template-update-target",
		Name:    "primary",
		Payload: []byte(`{"inbounds":[]}`),
	}
	created, err := repo.Create(context.Background(), original)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	candidate := templates.Template{
		ID:        original.ID,
		Name:      "renamed",
		Payload:   []byte(`{"inbounds":[{"port":3006}]}`),
		CreatedAt: time.Date(2001, 2, 3, 4, 5, 6, 7, time.FixedZone("caller", 3600)),
		UpdatedAt: time.Date(2002, 3, 4, 5, 6, 7, 8, time.FixedZone("caller", -3600)),
	}
	candidateBefore := cloneTemplate(candidate)
	updateRunner := &recordingRunner{db: db}
	updated, err := storetemplates.NewRepository(db, updateRunner).Update(context.Background(), candidate)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updateRunner.calls != 1 {
		t.Fatalf("Update() WithTx calls = %d, want 1", updateRunner.calls)
	}
	if !reflect.DeepEqual(candidate, candidateBefore) {
		t.Fatalf("Update() mutated input: got %#v want %#v", candidate, candidateBefore)
	}
	if updated.ID != original.ID || updated.Name != "renamed" {
		t.Fatalf("Update() entity = %#v, want renamed fields with immutable ID", updated)
	}
	if !bytesEqual(updated.Payload, candidateBefore.Payload) {
		t.Fatalf("Update() payload = %s, want new payload %s", updated.Payload, candidateBefore.Payload)
	}
	if &updated.Payload[0] == &candidate.Payload[0] {
		t.Fatal("Update() returned payload shares caller backing array")
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) || updated.CreatedAt.Location() != time.UTC {
		t.Fatalf("Update() CreatedAt = %s, want original %s in UTC", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) || updated.UpdatedAt.Location() != time.UTC {
		t.Fatalf("Update() UpdatedAt = %s, want newer UTC time than %s", updated.UpdatedAt, created.UpdatedAt)
	}
	if updated.UpdatedAt.Equal(candidate.UpdatedAt) || updated.CreatedAt.Equal(candidate.CreatedAt) {
		t.Fatalf("Update() trusted caller timestamps: got (%s, %s)", updated.CreatedAt, updated.UpdatedAt)
	}
	// Mutating the caller payload after Update must not affect the returned copy.
	candidate.Payload[0] = 'X'
	if !bytesEqual(updated.Payload, candidateBefore.Payload) {
		t.Fatalf("Update() returned payload changed with caller mutation: %s", updated.Payload)
	}

	// Get reads back the new name/payload and the unchanged creation time.
	getRepo := storetemplates.NewRepository(db, nil)
	got, err := getRepo.Get(context.Background(), original.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Name != updated.Name || !bytesEqual(got.Payload, updated.Payload) {
		t.Fatalf("Get() = %#v, want updated fields/payload %#v", got, updated)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("Get() CreatedAt = %s, want unchanged %s", got.CreatedAt, created.CreatedAt)
	}
	if !got.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("Get() UpdatedAt = %s, want updated %s", got.UpdatedAt, updated.UpdatedAt)
	}

	// Reopen and confirm persistence.
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	persisted, err := storetemplates.NewRepository(reopened, nil).Get(context.Background(), original.ID)
	if err != nil {
		t.Fatalf("Get() after reopen error = %v", err)
	}
	if persisted.Name != updated.Name || !bytesEqual(persisted.Payload, updated.Payload) {
		t.Fatalf("persisted = %#v, want %#v", persisted, updated)
	}
	if !persisted.CreatedAt.Equal(updated.CreatedAt) || !persisted.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("persisted timestamps = (%s, %s), want (%s, %s)", persisted.CreatedAt, persisted.UpdatedAt, updated.CreatedAt, updated.UpdatedAt)
	}
}

func TestTemplateRepositoryUpdateNotFoundDoesNotCreate(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	input := templates.Template{
		ID:      "template-update-missing",
		Name:    "missing",
		Payload: []byte(`{"inbounds":[]}`),
	}
	got, err := storetemplates.NewRepository(db, runner).Update(context.Background(), input)
	assertTemplateUpdateError(t, err, derrors.CodeNotFound, "lookup", input, sql.ErrNoRows)
	if !reflect.DeepEqual(got, templates.Template{}) {
		t.Fatalf("not-found entity = %#v, want zero", got)
	}
	if runner.calls != 1 {
		t.Fatalf("not-found WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM templates WHERE id = ?`, input.ID).Scan(&count); err != nil {
		t.Fatalf("observe not-found row: %v", err)
	}
	if count != 0 {
		t.Fatalf("not-found row count = %d, want 0", count)
	}
}

func TestTemplateRepositoryUpdateRejectsInvalidInputBeforeTransaction(t *testing.T) {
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
			_, err := repo.Update(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestTemplateRepositoryUpdateRejectsNilContextAndDependencies(t *testing.T) {
	valid := templates.Template{ID: "id", Name: "name", Payload: []byte("payload")}
	var db *sql.DB
	if _, err := storetemplates.NewRepository(db, nil).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openTemplateDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storetemplates.TxRunner = typedNil
	if _, err := storetemplates.NewRepository(opened, runner).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storetemplates.NewRepository(opened, nil).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
	runnerWithDB := &recordingRunner{db: opened}
	repo := storetemplates.NewRepository(opened, runnerWithDB)
	if _, err := repo.Update(nil, valid); !errors.Is(err, derrors.ErrInvalid) {
		t.Fatalf("nil ctx error = %v, want invalid", err)
	}
	if runnerWithDB.calls != 0 {
		t.Fatalf("nil ctx WithTx calls = %d, want 0", runnerWithDB.calls)
	}
}

func TestTemplateRepositoryUpdateTransactionFailuresPreserveCauseAndOriginalRow(t *testing.T) {
	for _, tc := range []struct {
		mode      string
		cause     error
		wantCause error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantCause: sql.ErrTxDone, wantPhase: "update"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			db, _ := openTemplateDB(t)
			defer db.Close()
			original := templates.Template{
				ID:      "template-update-failure-" + tc.mode,
				Name:    "original",
				Payload: []byte(`{"inbounds":[]}`),
			}
			creator := storetemplates.NewRepository(db, core.NewTransactor(db))
			created, err := creator.Create(context.Background(), original)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			candidate := templates.Template{
				ID:      original.ID,
				Name:    "replacement",
				Payload: []byte(`{"inbounds":[{"port":3006}]}`),
			}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			got, err := storetemplates.NewRepository(db, runner).Update(context.Background(), candidate)
			wantCause := tc.wantCause
			if wantCause == nil {
				wantCause = tc.cause
			}
			assertTemplateUpdateError(t, err, storetemplates.CodeTemplateRepoUpdateFailed, tc.wantPhase, candidate, wantCause)
			if !reflect.DeepEqual(got, templates.Template{}) {
				t.Fatalf("%s failure entity = %#v, want zero", tc.mode, got)
			}
			if runner.calls != 1 {
				t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
			}
			preserved, err := storetemplates.NewRepository(db, nil).Get(context.Background(), original.ID)
			if err != nil {
				t.Fatalf("Get() after %s failure error = %v", tc.mode, err)
			}
			if preserved.Name != created.Name || !bytesEqual(preserved.Payload, created.Payload) || !preserved.CreatedAt.Equal(created.CreatedAt) || !preserved.UpdatedAt.Equal(created.UpdatedAt) {
				t.Fatalf("%s failure changed original row = %#v, want %#v", tc.mode, preserved, created)
			}
		})
	}
}

func assertTemplateUpdateError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input templates.Template, cause error) {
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
	if domainErr.Op != "storetemplates.Repository.Update" {
		t.Fatalf("domain op = %q, want storetemplates.Repository.Update", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetemplates.EventTemplateRepoUpdate},
		{Key: "phase", Value: wantPhase},
		{Key: "template_id", Value: input.ID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

func TestTemplateRepositoryListReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()

	got, err := storetemplates.NewRepository(db, nil).List(context.Background(), templates.TemplateFilter{})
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

func TestTemplateRepositoryListReadsTemplatesInIDOrderAfterReopen(t *testing.T) {
	db, path := openTemplateDB(t)
	// Seed out of ID order so ORDER BY id ASC is observable; each Create
	// stamps its own repository-owned created_at, so the rows carry distinct
	// creation instants.
	inputs := []templates.Template{
		{ID: "template-list-zulu", Name: "zulu", Payload: []byte(`{"inbounds":[]}`)},
		{ID: "template-list-alpha", Name: "alpha", Payload: []byte(`{"inbounds":[{"port":3006}]}`)},
	}
	creator := storetemplates.NewRepository(db, core.NewTransactor(db))
	created := make([]templates.Template, 0, len(inputs))
	for _, input := range inputs {
		got, err := creator.Create(context.Background(), input)
		if err != nil {
			t.Fatalf("Create(%q) error = %v", input.ID, err)
		}
		created = append(created, got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	got, err := storetemplates.NewRepository(reopened, nil).List(context.Background(), templates.TemplateFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	// IDs sort ascending: alpha before zulu, regardless of insert order.
	want := []templates.Template{created[1], created[0]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, want %#v", got, want)
	}
	if got == nil {
		t.Fatal("List() returned nil slice for non-empty table")
	}
	// Belt-and-suspenders: confirm field/payload/timestamp parity per row.
	if len(got) != 2 {
		t.Fatalf("List() length = %d, want 2", len(got))
	}
	for i, wantRow := range want {
		if got[i].ID != wantRow.ID || got[i].Name != wantRow.Name {
			t.Fatalf("row %d = (%q,%q), want (%q,%q)", i, got[i].ID, got[i].Name, wantRow.ID, wantRow.Name)
		}
		if !bytesEqual(got[i].Payload, wantRow.Payload) {
			t.Fatalf("row %d payload = %s, want %s", i, got[i].Payload, wantRow.Payload)
		}
		if !got[i].CreatedAt.Equal(wantRow.CreatedAt) || !got[i].UpdatedAt.Equal(wantRow.UpdatedAt) {
			t.Fatalf("row %d timestamps = (%s,%s), want (%s,%s)", i, got[i].CreatedAt, got[i].UpdatedAt, wantRow.CreatedAt, wantRow.UpdatedAt)
		}
		if got[i].CreatedAt.Location() != time.UTC || got[i].UpdatedAt.Location() != time.UTC {
			t.Fatalf("row %d locations = (%v,%v), want UTC", i, got[i].CreatedAt.Location(), got[i].UpdatedAt.Location())
		}
	}
}

func TestTemplateRepositoryListRejectsNilContextAndDependencies(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()

	got, err := storetemplates.NewRepository(db, nil).List(nil, templates.TemplateFilter{})
	assertTemplateListError(t, err, derrors.CodeInvalid, "context", nil)
	if got != nil {
		t.Fatalf("nil-context List() slice = %#v, want nil", got)
	}

	var nilRepo *storetemplates.Repository
	got, err = nilRepo.List(context.Background(), templates.TemplateFilter{})
	assertTemplateListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if got != nil {
		t.Fatalf("nil-receiver List() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storetemplates.NewRepository(nilDB, nil).List(context.Background(), templates.TemplateFilter{})
	assertTemplateListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if got != nil {
		t.Fatalf("nil-DB List() slice = %#v, want nil", got)
	}
}

func TestTemplateRepositoryListDoesNotUseTransactionOrMutateDatabase(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	// Seed one row via Create so List has something to read.
	if _, err := storetemplates.NewRepository(db, core.NewTransactor(db)).Create(context.Background(), templates.Template{
		ID:      "template-list-read-only",
		Name:    "read-only",
		Payload: []byte(`{"inbounds":[]}`),
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := storetemplates.NewRepository(db, &panicTemplateListTxRunner{}).List(context.Background(), templates.TemplateFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "template-list-read-only" {
		t.Fatalf("List() = %#v, want one read-only template", got)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM templates").Scan(&count); err != nil {
		t.Fatalf("query templates after List(): %v", err)
	}
	if count != 1 {
		t.Fatalf("template rows after List() = %d, want 1", count)
	}
}

type panicTemplateListTxRunner struct{}

func (*panicTemplateListTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("List must not call TxRunner")
}

func assertTemplateListError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, cause error) {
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
	if domainErr.Op != "storetemplates.Repository.List" {
		t.Fatalf("domain op = %q, want storetemplates.Repository.List", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetemplates.EventTemplateRepoList},
		{Key: "phase", Value: wantPhase},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

var _ storetemplates.TxRunner = (*panicTemplateListTxRunner)(nil)

func TestTemplateRepositoryDeleteRemovesRowAndSurvivesReopen(t *testing.T) {
	db, path := openTemplateDB(t)
	creator := storetemplates.NewRepository(db, core.NewTransactor(db))
	target := templates.Template{
		ID:      "template-delete-target",
		Name:    "target",
		Payload: []byte(`{"inbounds":[]}`),
	}
	survivor := templates.Template{
		ID:      "template-delete-survivor",
		Name:    "survivor",
		Payload: []byte(`{"inbounds":[{"port":3006}]}`),
	}
	createdTarget, err := creator.Create(context.Background(), target)
	if err != nil {
		t.Fatalf("Create(target) error = %v", err)
	}
	createdSurvivor, err := creator.Create(context.Background(), survivor)
	if err != nil {
		t.Fatalf("Create(survivor) error = %v", err)
	}

	runner := &recordingRunner{db: db}
	if err := storetemplates.NewRepository(db, runner).Delete(context.Background(), target.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("successful Delete() WithTx calls = %d, want 1", runner.calls)
	}

	// Get reads the deleted target back as NotFound; the survivor is untouched.
	assertTemplateGetError(t, mustGetErr(t, storetemplates.NewRepository(db, nil), target.ID), derrors.CodeNotFound, "lookup", target.ID, sql.ErrNoRows)
	gotSurvivor, err := storetemplates.NewRepository(db, nil).Get(context.Background(), survivor.ID)
	if err != nil {
		t.Fatalf("Get(survivor) after Delete() error = %v", err)
	}
	if gotSurvivor.Name != createdSurvivor.Name || !bytesEqual(gotSurvivor.Payload, createdSurvivor.Payload) {
		t.Fatalf("survivor after Delete() = %#v, want %#v", gotSurvivor, createdSurvivor)
	}
	if gotSurvivor.ID == createdTarget.ID {
		t.Fatal("Delete() changed the survivor ID to the deleted target")
	}

	// Reopen and confirm the deletion is persisted.
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	reopenedRepo := storetemplates.NewRepository(reopened, nil)
	assertTemplateGetError(t, mustGetErr(t, reopenedRepo, target.ID), derrors.CodeNotFound, "lookup", target.ID, sql.ErrNoRows)
	gotSurvivor, err = reopenedRepo.Get(context.Background(), survivor.ID)
	if err != nil {
		t.Fatalf("Get(survivor) after reopen error = %v", err)
	}
	if gotSurvivor.Name != createdSurvivor.Name || !bytesEqual(gotSurvivor.Payload, createdSurvivor.Payload) {
		t.Fatalf("survivor after reopen = %#v, want %#v", gotSurvivor, createdSurvivor)
	}
	var count int
	if err := reopened.QueryRow(`SELECT COUNT(*) FROM templates`).Scan(&count); err != nil {
		t.Fatalf("observe row count after reopen: %v", err)
	}
	if count != 1 {
		t.Fatalf("row count after reopen = %d, want 1 (survivor only)", count)
	}
}

func TestTemplateRepositoryDeleteMissingIDReturnsNotFound(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	missingID := "template-delete-missing"
	err := storetemplates.NewRepository(db, runner).Delete(context.Background(), missingID)
	assertTemplateDeleteError(t, err, derrors.CodeNotFound, "delete", missingID, sql.ErrNoRows)
	if runner.calls != 1 {
		t.Fatalf("not-found Delete() WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM templates WHERE id = ?`, missingID).Scan(&count); err != nil {
		t.Fatalf("observe not-found row: %v", err)
	}
	if count != 0 {
		t.Fatalf("not-found row count = %d, want 0", count)
	}
}

func TestTemplateRepositoryDeleteTwiceReturnsNotFound(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	repo := storetemplates.NewRepository(db, core.NewTransactor(db))
	target := templates.Template{
		ID:      "template-delete-twice",
		Name:    "twice",
		Payload: []byte(`{"inbounds":[]}`),
	}
	if _, err := repo.Create(context.Background(), target); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := repo.Delete(context.Background(), target.ID); err != nil {
		t.Fatalf("first Delete() error = %v", err)
	}
	runner := &recordingRunner{db: db}
	err := storetemplates.NewRepository(db, runner).Delete(context.Background(), target.ID)
	assertTemplateDeleteError(t, err, derrors.CodeNotFound, "delete", target.ID, sql.ErrNoRows)
	if runner.calls != 1 {
		t.Fatalf("second Delete() WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM templates WHERE id = ?`, target.ID).Scan(&count); err != nil {
		t.Fatalf("observe row after second Delete(): %v", err)
	}
	if count != 0 {
		t.Fatalf("row count after second Delete() = %d, want 0", count)
	}
}

func TestTemplateRepositoryDeleteRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openTemplateDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storetemplates.NewRepository(db, runner)
	for _, tc := range []struct {
		name string
		id   string
	}{
		{name: "empty", id: ""},
		{name: "blank", id: " \t"},
		{name: "leading", id: " template-delete-invalid"},
		{name: "trailing", id: "template-delete-invalid "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := repo.Delete(context.Background(), tc.id)
			assertTemplateDeleteError(t, err, derrors.CodeInvalid, "entity", tc.id, nil)
			if runner.calls != 0 {
				t.Fatalf("invalid Delete() WithTx calls = %d, want 0", runner.calls)
			}
		})
	}

	err := repo.Delete(nil, "template-delete-invalid-context")
	assertTemplateDeleteError(t, err, derrors.CodeInvalid, "context", "template-delete-invalid-context", nil)
	if runner.calls != 0 {
		t.Fatalf("nil-context Delete() WithTx calls = %d, want 0", runner.calls)
	}
}

func TestTemplateRepositoryDeleteRejectsNilAndTypedNilDependencies(t *testing.T) {
	var nilRepo *storetemplates.Repository
	assertTemplateDeleteError(t, nilRepo.Delete(context.Background(), "template-delete-nil-repo"), derrors.CodeUnavailable, "dependencies", "template-delete-nil-repo", nil)

	var nilDB *sql.DB
	assertTemplateDeleteError(t, storetemplates.NewRepository(nilDB, nil).Delete(context.Background(), "template-delete-nil-db"), derrors.CodeUnavailable, "dependencies", "template-delete-nil-db", nil)

	db, _ := openTemplateDB(t)
	defer db.Close()
	var typedNil *recordingRunner
	var tx storetemplates.TxRunner = typedNil
	assertTemplateDeleteError(t, storetemplates.NewRepository(db, tx).Delete(context.Background(), "template-delete-typed-nil"), derrors.CodeUnavailable, "dependencies", "template-delete-typed-nil", nil)
	assertTemplateDeleteError(t, storetemplates.NewRepository(db, nil).Delete(context.Background(), "template-delete-nil-runner"), derrors.CodeUnavailable, "dependencies", "template-delete-nil-runner", nil)
}

func TestTemplateRepositoryDeleteTransactionFailuresPreserveCauseAndOriginalRow(t *testing.T) {
	for _, tc := range []struct {
		mode      string
		cause     error
		wantCause error
		wantPhase string
	}{
		{mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin"},
		{mode: "callback", wantCause: sql.ErrTxDone, wantPhase: "delete"},
		{mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			db, _ := openTemplateDB(t)
			defer db.Close()
			original := templates.Template{
				ID:      "template-delete-failure-" + tc.mode,
				Name:    "original",
				Payload: []byte(`{"inbounds":[]}`),
			}
			creator := storetemplates.NewRepository(db, core.NewTransactor(db))
			created, err := creator.Create(context.Background(), original)
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}

			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			err = storetemplates.NewRepository(db, runner).Delete(context.Background(), original.ID)
			wantCause := tc.wantCause
			if wantCause == nil {
				wantCause = tc.cause
			}
			assertTemplateDeleteError(t, err, storetemplates.CodeTemplateRepoDeleteFailed, tc.wantPhase, original.ID, wantCause)
			if runner.calls != 1 {
				t.Fatalf("%s Delete() WithTx calls = %d, want 1", tc.mode, runner.calls)
			}

			// The existing row must survive every transaction failure mode.
			preserved, err := storetemplates.NewRepository(db, nil).Get(context.Background(), original.ID)
			if err != nil {
				t.Fatalf("Get() after %s failure error = %v", tc.mode, err)
			}
			if preserved.Name != created.Name || !bytesEqual(preserved.Payload, created.Payload) || !preserved.CreatedAt.Equal(created.CreatedAt) || !preserved.UpdatedAt.Equal(created.UpdatedAt) {
				t.Fatalf("%s failure changed original row = %#v, want %#v", tc.mode, preserved, created)
			}
		})
	}
}

func assertTemplateDeleteError(t *testing.T, err error, wantCode derrors.Code, wantPhase, templateID string, cause error) {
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
	if domainErr.Op != "storetemplates.Repository.Delete" {
		t.Fatalf("domain op = %q, want storetemplates.Repository.Delete", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetemplates.EventTemplateRepoDelete},
		{Key: "phase", Value: wantPhase},
		{Key: "template_id", Value: templateID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

// mustGetErr returns the error from a Get call, failing the test if Get
// unexpectedly succeeds. It keeps the NotFound assertions in Delete tests
// single-line and focused on the error contract.
func mustGetErr(t *testing.T, repo *storetemplates.Repository, id string) error {
	t.Helper()
	_, err := repo.Get(context.Background(), id)
	if err == nil {
		t.Fatalf("Get(%q) error = nil, want failure", id)
	}
	return err
}
