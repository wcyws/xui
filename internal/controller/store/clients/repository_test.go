package clients_test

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
	"github.com/wcyws/xui/internal/controller/clients"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
)

func TestClientRepositoryPersistsAfterReopen(t *testing.T) {
	db, path := openClientDB(t)
	input := clients.Client{
		ID:        "client-1",
		VLESSID:   "11111111-1111-1111-1111-111111111111",
		Name:      "primary",
		CreatedAt: time.Unix(7, 8),
		UpdatedAt: time.Unix(9, 10),
	}
	inputBefore := input
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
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
	var got clients.Client
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, vless_id, name, created_at, updated_at FROM global_clients WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.VLESSID, &got.Name, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted client: %v", err)
	}
	if got.ID != input.ID || got.VLESSID != input.VLESSID || got.Name != input.Name {
		t.Fatalf("persisted client = %#v, want input fields", got)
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
	if !parsedCreated.Equal(created.CreatedAt) {
		t.Fatalf("persisted CreatedAt = %s, want returned %s", parsedCreated, created.CreatedAt)
	}
}

func TestClientRepositoryDuplicateIDReturnsConflict(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	first := clients.Client{ID: "duplicate-id", VLESSID: "11111111-1111-1111-1111-111111111111", Name: "old"}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storeclients.NewRepository(db, firstRunner)
	if _, err := firstRepo.Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.VLESSID = "22222222-2222-2222-2222-222222222222"
	second.Name = "new"
	secondRunner := &recordingRunner{db: db}
	secondRepo := storeclients.NewRepository(db, secondRunner)
	created, err := secondRepo.Create(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate Create() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, clients.Client{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var vlessID, name string
	if err := db.QueryRow(`SELECT vless_id, name FROM global_clients WHERE id = ?`, first.ID).Scan(&vlessID, &name); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if vlessID != first.VLESSID || name != first.Name {
		t.Fatalf("duplicate row = (%q, %q), want original", vlessID, name)
	}
}

func TestClientRepositoryDuplicateVLESSIDReturnsFailed(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	first := clients.Client{ID: "client-a", VLESSID: "shared-vless", Name: "alpha"}
	if _, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	second := clients.Client{ID: "client-b", VLESSID: "shared-vless", Name: "beta"}
	runner := &recordingRunner{db: db}
	created, err := storeclients.NewRepository(db, runner).Create(context.Background(), second)
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	if err == nil {
		t.Fatalf("duplicate vless Create() error = nil, want failed")
	}
	assertCode(t, err, storeclients.CodeClientRepoCreateFailed)
	assertPhase(t, err, "insert")
	if !reflect.DeepEqual(created, clients.Client{}) {
		t.Fatalf("duplicate vless result = %#v, want zero entity", created)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients WHERE id = ?`, second.ID).Scan(&count); err != nil {
		t.Fatalf("observe duplicate vless row: %v", err)
	}
	if count != 0 {
		t.Fatalf("duplicate vless left %d rows for second id, want 0", count)
	}
}

func TestClientRepositoryRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storeclients.NewRepository(db, runner)
	base := clients.Client{ID: "id", VLESSID: "vless-1", Name: "name"}
	cases := []struct {
		name   string
		mutate func(*clients.Client)
	}{
		{"empty_id", func(c *clients.Client) { c.ID = "" }},
		{"blank_id", func(c *clients.Client) { c.ID = " \t" }},
		{"trimmed_id", func(c *clients.Client) { c.ID = " id" }},
		{"empty_vless", func(c *clients.Client) { c.VLESSID = "" }},
		{"blank_vless", func(c *clients.Client) { c.VLESSID = "\n" }},
		{"trimmed_vless", func(c *clients.Client) { c.VLESSID = "vless " }},
		{"empty_name", func(c *clients.Client) { c.Name = "" }},
		{"blank_name", func(c *clients.Client) { c.Name = "\t" }},
		{"trimmed_name", func(c *clients.Client) { c.Name = " name" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := base
			tc.mutate(&candidate)
			_, err := repo.Create(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestClientRepositoryRejectsNilContext(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	valid := clients.Client{ID: "id", VLESSID: "vless-1", Name: "name"}
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	_, err := repo.Create(nil, valid)
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
}

func TestClientRepositoryRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := clients.Client{ID: "id", VLESSID: "vless-1", Name: "name"}
	var db *sql.DB
	if _, err := storeclients.NewRepository(db, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openClientDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storeclients.TxRunner = typedNil
	if _, err := storeclients.NewRepository(opened, runner).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storeclients.NewRepository(opened, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestClientRepositoryTransactionFailureLeavesNoRow(t *testing.T) {
	db, _ := openClientDB(t)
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
			valid := clients.Client{ID: "failure-" + tc.mode, VLESSID: "vless-" + tc.mode, Name: "name"}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storeclients.NewRepository(db, runner)
			_, err := repo.Create(context.Background(), valid)
			assertCode(t, err, storeclients.CodeClientRepoCreateFailed)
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
			if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients WHERE id = ?`, valid.ID).Scan(&count); err != nil {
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

func openClientDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := storecore.NewMigrator(db, clientmigrations.Definitions()).Migrate(context.Background()); err != nil {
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

var _ storeclients.TxRunner = (*recordingRunner)(nil)

func TestClientRepositoryGet(t *testing.T) {
	t.Run("reads exact row and matches created entity", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := clients.Client{
			ID:      "client-get-target",
			VLESSID: "11111111-1111-1111-1111-111111111111",
			Name:    "target",
		}
		creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
		created, err := creator.Create(context.Background(), input)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		got, err := storeclients.NewRepository(db, nil).Get(context.Background(), input.ID)
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if got.ID != created.ID || got.VLESSID != created.VLESSID || got.Name != created.Name {
			t.Fatalf("Get() = %#v, want created fields %#v", got, created)
		}
		if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.Equal(created.UpdatedAt) {
			t.Fatalf("timestamps = (%s, %s), want (%s, %s)", got.CreatedAt, got.UpdatedAt, created.CreatedAt, created.UpdatedAt)
		}
		if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
			t.Fatalf("timestamps locations = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
		}
	})

	t.Run("reads exact row after reopen", func(t *testing.T) {
		db, path := openClientDB(t)
		input := clients.Client{
			ID:      "client-get-reopen",
			VLESSID: "22222222-2222-2222-2222-222222222222",
			Name:    "reopen",
		}
		creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
		created, err := creator.Create(context.Background(), input)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("close initial DB: %v", err)
		}
		reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
		if err != nil {
			t.Fatalf("reopen DB error = %v", err)
		}
		defer reopened.Close()
		got, err := storeclients.NewRepository(reopened, nil).Get(context.Background(), input.ID)
		if err != nil {
			t.Fatalf("Get() after reopen error = %v", err)
		}
		if got.ID != created.ID || got.VLESSID != created.VLESSID || got.Name != created.Name {
			t.Fatalf("Get() after reopen = %#v, want created fields %#v", got, created)
		}
		if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.Equal(created.UpdatedAt) {
			t.Fatalf("timestamps after reopen = (%s, %s), want (%s, %s)", got.CreatedAt, got.UpdatedAt, created.CreatedAt, created.UpdatedAt)
		}
	})

	t.Run("missing id returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		got, err := storeclients.NewRepository(db, nil).Get(context.Background(), "client-get-missing")
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("Get(missing) error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("Get(missing) = %#v, want zero client", got)
		}
	})

	t.Run("rejects invalid client id", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		repo := storeclients.NewRepository(db, nil)
		for _, clientID := range []string{"", " ", " id", "id ", "id\t"} {
			got, err := repo.Get(context.Background(), clientID)
			assertCode(t, err, derrors.CodeInvalid)
			assertPhase(t, err, "entity")
			if !reflect.DeepEqual(got, clients.Client{}) {
				t.Fatalf("Get(%q) = %#v, want zero client", clientID, got)
			}
		}
	})

	t.Run("rejects nil context", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		repo := storeclients.NewRepository(db, nil)
		got, err := repo.Get(nil, "client-get-nil-ctx")
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "context")
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("Get(nil ctx) = %#v, want zero client", got)
		}
	})

	t.Run("rejects nil and typed-nil dependencies", func(t *testing.T) {
		var nilRepo *storeclients.Repository
		got, err := nilRepo.Get(context.Background(), "client-get-nil-repo")
		if !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil repo error = %v, want unavailable", err)
		}
		assertPhase(t, err, "dependencies")
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("nil repo Get() = %#v, want zero client", got)
		}

		got, err = storeclients.NewRepository(nil, nil).Get(context.Background(), "client-get-nil-db")
		if !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil DB error = %v, want unavailable", err)
		}
		assertPhase(t, err, "dependencies")
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("nil DB Get() = %#v, want zero client", got)
		}
	})
}
