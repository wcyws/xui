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

func TestClientRepositoryUpdate(t *testing.T) {
	t.Run("updates vless and name and preserves created_at after reopen", func(t *testing.T) {
		db, path := openClientDB(t)
		repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
		original := clients.Client{
			ID:        "client-update-target",
			VLESSID:   "11111111-1111-1111-1111-111111111111",
			Name:      "alpha",
			CreatedAt: time.Unix(11, 12),
			UpdatedAt: time.Unix(13, 14),
		}
		created, err := repo.Create(context.Background(), original)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		candidate := clients.Client{
			ID:        original.ID,
			VLESSID:   "22222222-2222-2222-2222-222222222222",
			Name:      "beta",
			CreatedAt: time.Date(2001, 2, 3, 4, 5, 6, 7, time.FixedZone("caller", 3600)),
			UpdatedAt: time.Date(2002, 3, 4, 5, 6, 7, 8, time.FixedZone("caller", -3600)),
		}
		candidateBefore := candidate
		updateRunner := &recordingRunner{db: db}
		updated, err := storeclients.NewRepository(db, updateRunner).Update(context.Background(), candidate)
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		if updateRunner.calls != 1 {
			t.Fatalf("successful Update() WithTx calls = %d, want 1", updateRunner.calls)
		}
		if !reflect.DeepEqual(candidate, candidateBefore) {
			t.Fatalf("Update() mutated input: got %#v want %#v", candidate, candidateBefore)
		}
		if updated.ID != candidate.ID || updated.VLESSID != candidate.VLESSID || updated.Name != candidate.Name {
			t.Fatalf("Update() entity fields = %#v, want updated fields with immutable ID", updated)
		}
		if !updated.CreatedAt.Equal(created.CreatedAt) || updated.CreatedAt.Location() != time.UTC {
			t.Fatalf("Update() CreatedAt = %s, want original %s in UTC", updated.CreatedAt, created.CreatedAt)
		}
		if !updated.UpdatedAt.After(created.CreatedAt) || updated.UpdatedAt.Location() != time.UTC {
			t.Fatalf("Update() UpdatedAt = %s, want newer UTC time than %s", updated.UpdatedAt, created.CreatedAt)
		}
		if updated.UpdatedAt.Equal(candidate.UpdatedAt) || updated.CreatedAt.Equal(candidate.CreatedAt) {
			t.Fatalf("Update() trusted caller timestamps: got (%s, %s)", updated.CreatedAt, updated.UpdatedAt)
		}

		got, err := storeclients.NewRepository(db, nil).Get(context.Background(), original.ID)
		if err != nil {
			t.Fatalf("Get() error = %v", err)
		}
		if got.VLESSID != candidate.VLESSID || got.Name != candidate.Name {
			t.Fatalf("Get() after update = %#v, want updated fields", got)
		}
		if !got.CreatedAt.Equal(created.CreatedAt) {
			t.Fatalf("Get() CreatedAt = %s, want original %s", got.CreatedAt, created.CreatedAt)
		}
		if !got.UpdatedAt.Equal(updated.UpdatedAt) {
			t.Fatalf("Get() UpdatedAt = %s, want returned %s", got.UpdatedAt, updated.UpdatedAt)
		}

		if err := db.Close(); err != nil {
			t.Fatalf("close initial DB: %v", err)
		}
		reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
		if err != nil {
			t.Fatalf("reopen DB error = %v", err)
		}
		defer reopened.Close()
		persisted, err := storeclients.NewRepository(reopened, nil).Get(context.Background(), original.ID)
		if err != nil {
			t.Fatalf("Get() after reopen error = %v", err)
		}
		if persisted.ID != updated.ID || persisted.VLESSID != updated.VLESSID || persisted.Name != updated.Name {
			t.Fatalf("persisted fields = %#v, want %#v", persisted, updated)
		}
		if !persisted.CreatedAt.Equal(updated.CreatedAt) || !persisted.UpdatedAt.Equal(updated.UpdatedAt) {
			t.Fatalf("persisted timestamps = (%s, %s), want (%s, %s)", persisted.CreatedAt, persisted.UpdatedAt, updated.CreatedAt, updated.UpdatedAt)
		}
	})

	t.Run("missing id returns not found and does not create", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		runner := &recordingRunner{db: db}
		input := clients.Client{
			ID:      "client-update-missing",
			VLESSID: "11111111-1111-1111-1111-111111111111",
			Name:    "missing",
		}
		got, err := storeclients.NewRepository(db, runner).Update(context.Background(), input)
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("Update(missing) error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("not-found entity = %#v, want zero", got)
		}
		if runner.calls != 1 {
			t.Fatalf("not-found WithTx calls = %d, want 1", runner.calls)
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients WHERE id = ?`, input.ID).Scan(&count); err != nil {
			t.Fatalf("observe not-found row: %v", err)
		}
		if count != 0 {
			t.Fatalf("not-found row count = %d, want 0", count)
		}
	})

	t.Run("duplicate vless returns failed without changing rows", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		first := clients.Client{ID: "client-conflict-a", VLESSID: "shared-vless", Name: "alpha"}
		if _, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), first); err != nil {
			t.Fatalf("first Create() error = %v", err)
		}
		second := clients.Client{ID: "client-conflict-b", VLESSID: "unique-vless", Name: "beta"}
		createdSecond, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), second)
		if err != nil {
			t.Fatalf("second Create() error = %v", err)
		}

		conflictInput := clients.Client{
			ID:      second.ID,
			VLESSID: first.VLESSID,
			Name:    "beta-renamed",
		}
		runner := &recordingRunner{db: db}
		got, err := storeclients.NewRepository(db, runner).Update(context.Background(), conflictInput)
		assertCode(t, err, storeclients.CodeClientRepoUpdateFailed)
		assertPhase(t, err, "update")
		if runner.calls != 1 {
			t.Fatalf("duplicate vless WithTx calls = %d, want 1", runner.calls)
		}
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("duplicate vless entity = %#v, want zero", got)
		}

		preserved, err := storeclients.NewRepository(db, nil).Get(context.Background(), second.ID)
		if err != nil {
			t.Fatalf("Get() after conflict error = %v", err)
		}
		if preserved.VLESSID != createdSecond.VLESSID || preserved.Name != createdSecond.Name {
			t.Fatalf("conflict changed original row = %#v, want %#v", preserved, createdSecond)
		}
		if !preserved.CreatedAt.Equal(createdSecond.CreatedAt) || !preserved.UpdatedAt.Equal(createdSecond.UpdatedAt) {
			t.Fatalf("conflict changed timestamps = (%s, %s), want (%s, %s)", preserved.CreatedAt, preserved.UpdatedAt, createdSecond.CreatedAt, createdSecond.UpdatedAt)
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients`).Scan(&count); err != nil {
			t.Fatalf("observe row count: %v", err)
		}
		if count != 2 {
			t.Fatalf("row count after conflict = %d, want 2", count)
		}
	})

	t.Run("rejects invalid input before transaction", func(t *testing.T) {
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
				_, err := repo.Update(context.Background(), candidate)
				assertCode(t, err, derrors.CodeInvalid)
				assertPhase(t, err, "entity")
			})
		}
		if runner.calls != 0 {
			t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
		}
	})

	t.Run("rejects nil context", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		valid := clients.Client{ID: "id", VLESSID: "vless-1", Name: "name"}
		repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
		_, err := repo.Update(nil, valid)
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "context")
	})

	t.Run("rejects nil and typed-nil dependencies", func(t *testing.T) {
		valid := clients.Client{ID: "id", VLESSID: "vless-1", Name: "name"}
		var db *sql.DB
		if _, err := storeclients.NewRepository(db, nil).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil DB error = %v, want unavailable", err)
		}
		opened, _ := openClientDB(t)
		defer opened.Close()
		var typedNil *recordingRunner
		var runner storeclients.TxRunner = typedNil
		if _, err := storeclients.NewRepository(opened, runner).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("typed-nil runner error = %v, want unavailable", err)
		}
		if _, err := storeclients.NewRepository(opened, nil).Update(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil runner error = %v, want unavailable", err)
		}
	})

	t.Run("transaction failures preserve original row", func(t *testing.T) {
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
				db, _ := openClientDB(t)
				defer db.Close()
				original := clients.Client{
					ID:      "client-update-failure-" + tc.mode,
					VLESSID: "vless-original-" + tc.mode,
					Name:    "original",
				}
				creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
				created, err := creator.Create(context.Background(), original)
				if err != nil {
					t.Fatalf("Create() error = %v", err)
				}
				input := clients.Client{
					ID:      original.ID,
					VLESSID: "vless-replacement-" + tc.mode,
					Name:    "replacement",
				}
				runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
				got, err := storeclients.NewRepository(db, runner).Update(context.Background(), input)
				assertCode(t, err, storeclients.CodeClientRepoUpdateFailed)
				assertPhase(t, err, tc.wantPhase)
				wantCause := tc.wantCause
				if wantCause == nil {
					wantCause = tc.cause
				}
				if !errors.Is(err, wantCause) {
					t.Fatalf("%s Update() error = %v, want cause %v", tc.mode, err, wantCause)
				}
				if !reflect.DeepEqual(got, clients.Client{}) {
					t.Fatalf("%s failure entity = %#v, want zero", tc.mode, got)
				}
				if runner.calls != 1 {
					t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
				}
				preserved, err := storeclients.NewRepository(db, nil).Get(context.Background(), original.ID)
				if err != nil {
					t.Fatalf("Get() after %s failure error = %v", tc.mode, err)
				}
				if preserved.VLESSID != created.VLESSID || preserved.Name != created.Name {
					t.Fatalf("%s failure changed original row = %#v, want %#v", tc.mode, preserved, created)
				}
				if !preserved.CreatedAt.Equal(created.CreatedAt) || !preserved.UpdatedAt.Equal(created.UpdatedAt) {
					t.Fatalf("%s failure changed timestamps = (%s, %s), want (%s, %s)", tc.mode, preserved.CreatedAt, preserved.UpdatedAt, created.CreatedAt, created.UpdatedAt)
				}
			})
		}
	})
}

func TestClientRepositoryDelete(t *testing.T) {
	t.Run("create then delete then get returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := clients.Client{
			ID:      "client-delete-target",
			VLESSID: "11111111-1111-1111-1111-111111111111",
			Name:    "target",
		}
		creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		runner := &recordingRunner{db: db}
		repo := storeclients.NewRepository(db, runner)
		if err := repo.Delete(context.Background(), input.ID); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
		if runner.calls != 1 {
			t.Fatalf("successful Delete() WithTx calls = %d, want 1", runner.calls)
		}

		got, err := storeclients.NewRepository(db, nil).Get(context.Background(), input.ID)
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("Get() after delete error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("Get() after delete = %#v, want zero client", got)
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM global_clients WHERE id = ?`, input.ID).Scan(&count); err != nil {
			t.Fatalf("observe row count after delete: %v", err)
		}
		if count != 0 {
			t.Fatalf("row count after delete = %d, want 0", count)
		}
	})

	t.Run("delete missing id returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		runner := &recordingRunner{db: db}
		err := storeclients.NewRepository(db, runner).Delete(context.Background(), "client-delete-missing")
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "delete")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("Delete(missing) error = %v, want ErrNotFound", err)
		}
		if runner.calls != 1 {
			t.Fatalf("not-found WithTx calls = %d, want 1", runner.calls)
		}
	})

	t.Run("delete already deleted id returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := clients.Client{
			ID:      "client-delete-twice",
			VLESSID: "22222222-2222-2222-2222-222222222222",
			Name:    "twice",
		}
		creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Delete(context.Background(), input.ID); err != nil {
			t.Fatalf("first Delete() error = %v", err)
		}
		runner := &recordingRunner{db: db}
		err := storeclients.NewRepository(db, runner).Delete(context.Background(), input.ID)
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "delete")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("second Delete() error = %v, want ErrNotFound", err)
		}
		if runner.calls != 1 {
			t.Fatalf("second Delete() WithTx calls = %d, want 1", runner.calls)
		}
	})

	t.Run("rejects invalid client id before transaction", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		runner := &recordingRunner{db: db}
		repo := storeclients.NewRepository(db, runner)
		for _, clientID := range []string{"", " ", " id", "id ", "id\t"} {
			err := repo.Delete(context.Background(), clientID)
			assertCode(t, err, derrors.CodeInvalid)
			assertPhase(t, err, "entity")
		}
		if runner.calls != 0 {
			t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
		}
	})

	t.Run("rejects nil context", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
		err := repo.Delete(nil, "client-delete-nil-ctx")
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "context")
	})

	t.Run("rejects nil and typed-nil dependencies", func(t *testing.T) {
		var nilRepo *storeclients.Repository
		err := nilRepo.Delete(context.Background(), "client-delete-nil-repo")
		if !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil repo error = %v, want unavailable", err)
		}
		assertPhase(t, err, "dependencies")

		var db *sql.DB
		if err := storeclients.NewRepository(db, nil).Delete(context.Background(), "client-delete-nil-db"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil DB error = %v, want unavailable", err)
		}

		opened, _ := openClientDB(t)
		defer opened.Close()
		var typedNil *recordingRunner
		var runner storeclients.TxRunner = typedNil
		if err := storeclients.NewRepository(opened, runner).Delete(context.Background(), "client-delete-typed-nil"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("typed-nil runner error = %v, want unavailable", err)
		}
		if err := storeclients.NewRepository(opened, nil).Delete(context.Background(), "client-delete-nil-runner"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil runner error = %v, want unavailable", err)
		}
	})

	t.Run("transaction failures preserve existing row", func(t *testing.T) {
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
				db, _ := openClientDB(t)
				defer db.Close()
				original := clients.Client{
					ID:      "client-delete-failure-" + tc.mode,
					VLESSID: "vless-original-" + tc.mode,
					Name:    "original",
				}
				creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
				created, err := creator.Create(context.Background(), original)
				if err != nil {
					t.Fatalf("Create() error = %v", err)
				}
				runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
				err = storeclients.NewRepository(db, runner).Delete(context.Background(), original.ID)
				assertCode(t, err, storeclients.CodeClientRepoDeleteFailed)
				assertPhase(t, err, tc.wantPhase)
				wantCause := tc.wantCause
				if wantCause == nil {
					wantCause = tc.cause
				}
				if !errors.Is(err, wantCause) {
					t.Fatalf("%s Delete() error = %v, want cause %v", tc.mode, err, wantCause)
				}
				if runner.calls != 1 {
					t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
				}
				preserved, err := storeclients.NewRepository(db, nil).Get(context.Background(), original.ID)
				if err != nil {
					t.Fatalf("Get() after %s failure error = %v", tc.mode, err)
				}
				if preserved.VLESSID != created.VLESSID || preserved.Name != created.Name {
					t.Fatalf("%s failure changed original row = %#v, want %#v", tc.mode, preserved, created)
				}
				if !preserved.CreatedAt.Equal(created.CreatedAt) || !preserved.UpdatedAt.Equal(created.UpdatedAt) {
					t.Fatalf("%s failure changed timestamps = (%s, %s), want (%s, %s)", tc.mode, preserved.CreatedAt, preserved.UpdatedAt, created.CreatedAt, created.UpdatedAt)
				}
			})
		}
	})

	t.Run("delete survives reopen", func(t *testing.T) {
		db, path := openClientDB(t)
		input := clients.Client{
			ID:      "client-delete-reopen",
			VLESSID: "33333333-3333-3333-3333-333333333333",
			Name:    "reopen",
		}
		creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if err := storeclients.NewRepository(db, storecore.NewTransactor(db)).Delete(context.Background(), input.ID); err != nil {
			t.Fatalf("Delete() error = %v", err)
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
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("Get() after reopen error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Client{}) {
			t.Fatalf("Get() after reopen = %#v, want zero client", got)
		}
	})
}

func TestClientRepositoryListReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, nil).List(context.Background(), clients.ClientFilter{})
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

func TestClientRepositoryListReadsAllInIDOrder(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	type spec struct {
		vless                  string
		name                   string
		createdRaw, updatedRaw string
	}
	// Insertion order is intentionally not id-sorted (map iteration), and
	// created_at is set in the reverse of id order, so only an id-ascending
	// sort yields the expected sequence: alpha, mike, zulu.
	specs := map[string]spec{
		"client-list-zulu":  {vless: "33333333-3333-3333-3333-333333333333", name: "zulu", createdRaw: "2026-08-11T01:00:00.000000000Z", updatedRaw: "2026-08-11T01:00:00.500000000Z"},
		"client-list-alpha": {vless: "11111111-1111-1111-1111-111111111111", name: "alpha", createdRaw: "2026-08-11T03:00:00.000000000Z", updatedRaw: "2026-08-11T03:00:00.500000000Z"},
		"client-list-mike":  {vless: "22222222-2222-2222-2222-222222222222", name: "mike", createdRaw: "2026-08-11T02:00:00.000000000Z", updatedRaw: "2026-08-11T02:00:00.500000000Z"},
	}
	creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
	for id, s := range specs {
		if _, err := creator.Create(context.Background(), clients.Client{ID: id, VLESSID: s.vless, Name: s.name}); err != nil {
			t.Fatalf("Create(%q) error = %v", id, err)
		}
		if _, err := db.Exec(`UPDATE global_clients SET created_at = ?, updated_at = ? WHERE id = ?`, s.createdRaw, s.updatedRaw, id); err != nil {
			t.Fatalf("set timestamps for %q: %v", id, err)
		}
	}

	got, err := storeclients.NewRepository(db, nil).List(context.Background(), clients.ClientFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got == nil {
		t.Fatal("List() returned nil slice for non-empty table")
	}
	wantIDs := []string{"client-list-alpha", "client-list-mike", "client-list-zulu"}
	if len(got) != len(wantIDs) {
		t.Fatalf("List() length = %d, want %d", len(got), len(wantIDs))
	}
	want := make([]clients.Client, 0, len(wantIDs))
	for _, id := range wantIDs {
		s := specs[id]
		created, err := time.Parse(time.RFC3339Nano, s.createdRaw)
		if err != nil {
			t.Fatalf("parse created %q: %v", s.createdRaw, err)
		}
		updated, err := time.Parse(time.RFC3339Nano, s.updatedRaw)
		if err != nil {
			t.Fatalf("parse updated %q: %v", s.updatedRaw, err)
		}
		want = append(want, clients.Client{
			ID:        id,
			VLESSID:   s.vless,
			Name:      s.name,
			CreatedAt: created.UTC(),
			UpdatedAt: updated.UTC(),
		})
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, want %#v", got, want)
	}
}

func TestClientRepositoryListSurvivesReopen(t *testing.T) {
	db, path := openClientDB(t)
	creator := storeclients.NewRepository(db, storecore.NewTransactor(db))
	inputs := []clients.Client{
		{ID: "client-list-reopen-b", VLESSID: "22222222-2222-2222-2222-222222222222", Name: "bravo"},
		{ID: "client-list-reopen-a", VLESSID: "11111111-1111-1111-1111-111111111111", Name: "alpha"},
	}
	for _, in := range inputs {
		if _, err := creator.Create(context.Background(), in); err != nil {
			t.Fatalf("Create(%q) error = %v", in.ID, err)
		}
	}
	before, err := storeclients.NewRepository(db, nil).List(context.Background(), clients.ClientFilter{})
	if err != nil {
		t.Fatalf("List() before reopen error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	after, err := storeclients.NewRepository(reopened, nil).List(context.Background(), clients.ClientFilter{})
	if err != nil {
		t.Fatalf("List() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("List() after reopen = %#v, want %#v", after, before)
	}
	if len(after) != 2 || after[0].ID != "client-list-reopen-a" || after[1].ID != "client-list-reopen-b" {
		t.Fatalf("List() after reopen order = %#v, want id-ascending [a, b]", after)
	}
}

func TestClientRepositoryListPreservesCancellationCause(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := storeclients.NewRepository(db, nil).List(ctx, clients.ClientFilter{})
	assertCode(t, err, storeclients.CodeClientRepoListFailed)
	assertPhase(t, err, "context")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled List() error = %v, want context.Canceled cause", err)
	}
	if got != nil {
		t.Fatalf("canceled List() slice = %#v, want nil", got)
	}
}

func TestClientRepositoryListRejectsNilContextAndDependencies(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, nil).List(nil, clients.ClientFilter{})
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context List() slice = %#v, want nil", got)
	}

	var nilRepo *storeclients.Repository
	got, err = nilRepo.List(context.Background(), clients.ClientFilter{})
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-receiver error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver List() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storeclients.NewRepository(nilDB, nil).List(context.Background(), clients.ClientFilter{})
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-DB error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB List() slice = %#v, want nil", got)
	}
}

func TestClientRepositoryUpsertBindingCreatePersists(t *testing.T) {
	db, path := openClientDB(t)
	input := clients.Binding{NodeID: "node-1", ClientID: "client-1", Enabled: true}
	inputBefore := input
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	upserted, err := repo.UpsertBinding(context.Background(), input)
	if err != nil {
		t.Fatalf("UpsertBinding() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("UpsertBinding() mutated input: got %#v want %#v", input, inputBefore)
	}
	if upserted.NodeID != input.NodeID || upserted.ClientID != input.ClientID || upserted.Enabled != input.Enabled {
		t.Fatalf("returned fields = %#v, want input fields", upserted)
	}
	if !upserted.CreatedAt.Equal(upserted.UpdatedAt) || upserted.CreatedAt.Location() != time.UTC {
		t.Fatalf("returned timestamps = (%s, %s), want same UTC instant", upserted.CreatedAt, upserted.UpdatedAt)
	}
	if !upserted.CreatedAt.After(time.Unix(9, 10)) {
		t.Fatalf("returned CreatedAt = %s, want generated timestamp", upserted.CreatedAt)
	}

	var enabled int
	var createdAtRaw, updatedAtRaw string
	if err := db.QueryRow(`SELECT enabled, created_at, updated_at FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, input.NodeID, input.ClientID).Scan(&enabled, &createdAtRaw, &updatedAtRaw); err != nil {
		t.Fatalf("observe persisted binding: %v", err)
	}
	if enabled != 1 {
		t.Fatalf("persisted enabled = %d, want 1", enabled)
	}
	parsedCreated, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAtRaw, err)
	}
	parsedUpdated, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		t.Fatalf("parse updated_at %q: %v", updatedAtRaw, err)
	}
	if !parsedCreated.Equal(parsedUpdated) || createdAtRaw != updatedAtRaw {
		t.Fatalf("persisted timestamps = (%q, %q), want exact equality", createdAtRaw, updatedAtRaw)
	}
	if !parsedCreated.Equal(upserted.CreatedAt) {
		t.Fatalf("persisted CreatedAt = %s, want returned %s", parsedCreated, upserted.CreatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	if err := reopened.QueryRow(`SELECT enabled FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, input.NodeID, input.ClientID).Scan(&enabled); err != nil {
		t.Fatalf("observe persisted binding after reopen: %v", err)
	}
	if enabled != 1 {
		t.Fatalf("persisted enabled after reopen = %d, want 1", enabled)
	}
}

func TestClientRepositoryUpsertBindingUpdateBranch(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	first := clients.Binding{NodeID: "node-upd", ClientID: "client-upd", Enabled: true}
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.UpsertBinding(context.Background(), first)
	if err != nil {
		t.Fatalf("first UpsertBinding() error = %v", err)
	}
	// Ensure the second upsert's repository-owned timestamp is strictly newer so
	// updated_at is observably advanced while created_at stays frozen.
	time.Sleep(3 * time.Millisecond)

	second := clients.Binding{NodeID: first.NodeID, ClientID: first.ClientID, Enabled: false}
	secondBefore := second
	updateRunner := &recordingRunner{db: db}
	updated, err := storeclients.NewRepository(db, updateRunner).UpsertBinding(context.Background(), second)
	if err != nil {
		t.Fatalf("second UpsertBinding() error = %v", err)
	}
	if updateRunner.calls != 1 {
		t.Fatalf("update WithTx calls = %d, want 1", updateRunner.calls)
	}
	if !reflect.DeepEqual(second, secondBefore) {
		t.Fatalf("UpsertBinding() mutated input: got %#v want %#v", second, secondBefore)
	}
	if updated.Enabled {
		t.Fatalf("updated Enabled = true, want false")
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("updated CreatedAt = %s, want original %s", updated.CreatedAt, created.CreatedAt)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("updated UpdatedAt = %s, want after %s", updated.UpdatedAt, created.UpdatedAt)
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, first.NodeID, first.ClientID).Scan(&count); err != nil {
		t.Fatalf("observe row count: %v", err)
	}
	if count != 1 {
		t.Fatalf("row count after update = %d, want 1 (no duplicate)", count)
	}
	var enabled int
	var createdAtRaw string
	if err := db.QueryRow(`SELECT enabled, created_at FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, first.NodeID, first.ClientID).Scan(&enabled, &createdAtRaw); err != nil {
		t.Fatalf("observe persisted binding: %v", err)
	}
	if enabled != 0 {
		t.Fatalf("persisted enabled = %d, want 0 after flip", enabled)
	}
	persistedCreated, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		t.Fatalf("parse created_at %q: %v", createdAtRaw, err)
	}
	if !persistedCreated.Equal(created.CreatedAt) {
		t.Fatalf("persisted created_at changed = %s, want %s", persistedCreated, created.CreatedAt)
	}
}

func TestClientRepositoryUpsertBindingDistinctRows(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	bindings := []clients.Binding{
		{NodeID: "node-a", ClientID: "client-1", Enabled: true},
		{NodeID: "node-a", ClientID: "client-2", Enabled: false},
		{NodeID: "node-b", ClientID: "client-1", Enabled: false},
	}
	for _, b := range bindings {
		if _, err := repo.UpsertBinding(context.Background(), b); err != nil {
			t.Fatalf("UpsertBinding(%#v) error = %v", b, err)
		}
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings`).Scan(&count); err != nil {
		t.Fatalf("observe row count: %v", err)
	}
	if count != 3 {
		t.Fatalf("row count = %d, want 3 distinct composite-key rows", count)
	}
	for _, b := range bindings {
		var enabled int
		if err := db.QueryRow(`SELECT enabled FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, b.NodeID, b.ClientID).Scan(&enabled); err != nil {
			t.Fatalf("observe binding (%s,%s): %v", b.NodeID, b.ClientID, err)
		}
		want := 0
		if b.Enabled {
			want = 1
		}
		if enabled != want {
			t.Fatalf("binding (%s,%s) enabled = %d, want %d", b.NodeID, b.ClientID, enabled, want)
		}
	}
}

func TestClientRepositoryUpsertBindingRejectsInvalidInput(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storeclients.NewRepository(db, runner)
	base := clients.Binding{NodeID: "node-1", ClientID: "client-1", Enabled: true}
	cases := []struct {
		name   string
		mutate func(*clients.Binding)
	}{
		{"empty_node", func(b *clients.Binding) { b.NodeID = "" }},
		{"blank_node", func(b *clients.Binding) { b.NodeID = " \t" }},
		{"trimmed_node", func(b *clients.Binding) { b.NodeID = " node" }},
		{"empty_client", func(b *clients.Binding) { b.ClientID = "" }},
		{"blank_client", func(b *clients.Binding) { b.ClientID = "\n" }},
		{"trimmed_client", func(b *clients.Binding) { b.ClientID = "client " }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := base
			tc.mutate(&candidate)
			_, err := repo.UpsertBinding(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			assertPhase(t, err, "entity")
		})
	}
	if runner.calls != 0 {
		t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
	}
}

func TestClientRepositoryUpsertBindingRejectsNilContextAndDependencies(t *testing.T) {
	valid := clients.Binding{NodeID: "node-1", ClientID: "client-1", Enabled: true}

	db, _ := openClientDB(t)
	defer db.Close()
	_, err := storeclients.NewRepository(db, storecore.NewTransactor(db)).UpsertBinding(nil, valid)
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")

	var nilDB *sql.DB
	_, err = storeclients.NewRepository(nilDB, nil).UpsertBinding(context.Background(), valid)
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")

	opened, _ := openClientDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storeclients.TxRunner = typedNil
	_, err = storeclients.NewRepository(opened, runner).UpsertBinding(context.Background(), valid)
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	_, err = storeclients.NewRepository(opened, nil).UpsertBinding(context.Background(), valid)
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestClientRepositoryUpsertBindingTransactionFailureLeavesNoRow(t *testing.T) {
	db, _ := openClientDB(t)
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
			valid := clients.Binding{NodeID: "node-fail-" + tc.mode, ClientID: "client-fail-" + tc.mode, Enabled: true}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storeclients.NewRepository(db, runner)
			got, err := repo.UpsertBinding(context.Background(), valid)
			assertCode(t, err, storeclients.CodeBindingRepoUpsertFailed)
			if !errors.Is(err, tc.cause) {
				t.Fatalf("%s UpsertBinding() error = %v, want cause %v", tc.mode, err, tc.cause)
			}
			assertPhase(t, err, tc.wantPhase)
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			if !reflect.DeepEqual(got, clients.Binding{}) {
				t.Fatalf("%s failure entity = %#v, want zero", tc.mode, got)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, valid.NodeID, valid.ClientID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestClientRepositoryGetBinding(t *testing.T) {
	t.Run("reads exact row and matches upserted entity", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := clients.Binding{NodeID: "node-get-target", ClientID: "client-get-target", Enabled: true}
		upserter := storeclients.NewRepository(db, storecore.NewTransactor(db))
		upserted, err := upserter.UpsertBinding(context.Background(), input)
		if err != nil {
			t.Fatalf("UpsertBinding() error = %v", err)
		}
		got, err := storeclients.NewRepository(db, nil).GetBinding(context.Background(), input.NodeID, input.ClientID)
		if err != nil {
			t.Fatalf("GetBinding() error = %v", err)
		}
		if got.NodeID != upserted.NodeID || got.ClientID != upserted.ClientID || got.Enabled != upserted.Enabled {
			t.Fatalf("GetBinding() = %#v, want upserted fields %#v", got, upserted)
		}
		if !got.CreatedAt.Equal(upserted.CreatedAt) || !got.UpdatedAt.Equal(upserted.UpdatedAt) {
			t.Fatalf("timestamps = (%s, %s), want (%s, %s)", got.CreatedAt, got.UpdatedAt, upserted.CreatedAt, upserted.UpdatedAt)
		}
		if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
			t.Fatalf("timestamps locations = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
		}
	})

	t.Run("reads exact row after reopen", func(t *testing.T) {
		db, path := openClientDB(t)
		input := clients.Binding{NodeID: "node-get-reopen", ClientID: "client-get-reopen", Enabled: false}
		upserter := storeclients.NewRepository(db, storecore.NewTransactor(db))
		upserted, err := upserter.UpsertBinding(context.Background(), input)
		if err != nil {
			t.Fatalf("UpsertBinding() error = %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("close initial DB: %v", err)
		}
		reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
		if err != nil {
			t.Fatalf("reopen DB error = %v", err)
		}
		defer reopened.Close()
		got, err := storeclients.NewRepository(reopened, nil).GetBinding(context.Background(), input.NodeID, input.ClientID)
		if err != nil {
			t.Fatalf("GetBinding() after reopen error = %v", err)
		}
		if got.NodeID != upserted.NodeID || got.ClientID != upserted.ClientID || got.Enabled != upserted.Enabled {
			t.Fatalf("GetBinding() after reopen = %#v, want upserted fields %#v", got, upserted)
		}
		if !got.CreatedAt.Equal(upserted.CreatedAt) || !got.UpdatedAt.Equal(upserted.UpdatedAt) {
			t.Fatalf("timestamps after reopen = (%s, %s), want (%s, %s)", got.CreatedAt, got.UpdatedAt, upserted.CreatedAt, upserted.UpdatedAt)
		}
	})

	t.Run("missing composite key returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		got, err := storeclients.NewRepository(db, nil).GetBinding(context.Background(), "node-get-missing", "client-get-missing")
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("GetBinding(missing) error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Binding{}) {
			t.Fatalf("GetBinding(missing) = %#v, want zero binding", got)
		}
	})

	t.Run("rejects invalid node and client ids", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		repo := storeclients.NewRepository(db, nil)
		cases := []struct {
			name     string
			nodeID   string
			clientID string
		}{
			{"empty_node", "", "client-1"},
			{"blank_node", " \t", "client-1"},
			{"trimmed_node", " node", "client-1"},
			{"empty_client", "node-1", ""},
			{"blank_client", "node-1", "\n"},
			{"trimmed_client", "node-1", "client "},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := repo.GetBinding(context.Background(), tc.nodeID, tc.clientID)
				assertCode(t, err, derrors.CodeInvalid)
				assertPhase(t, err, "entity")
				if !reflect.DeepEqual(got, clients.Binding{}) {
					t.Fatalf("GetBinding(node=%q, client=%q) = %#v, want zero binding", tc.nodeID, tc.clientID, got)
				}
			})
		}
	})

	t.Run("rejects nil context", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		repo := storeclients.NewRepository(db, nil)
		got, err := repo.GetBinding(nil, "node-get-nil-ctx", "client-get-nil-ctx")
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "context")
		if !reflect.DeepEqual(got, clients.Binding{}) {
			t.Fatalf("GetBinding(nil ctx) = %#v, want zero binding", got)
		}
	})

	t.Run("rejects nil and typed-nil dependencies", func(t *testing.T) {
		var nilRepo *storeclients.Repository
		got, err := nilRepo.GetBinding(context.Background(), "node-get-nil-repo", "client-get-nil-repo")
		if !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil repo error = %v, want unavailable", err)
		}
		assertPhase(t, err, "dependencies")
		if !reflect.DeepEqual(got, clients.Binding{}) {
			t.Fatalf("nil repo GetBinding() = %#v, want zero binding", got)
		}

		got, err = storeclients.NewRepository(nil, nil).GetBinding(context.Background(), "node-get-nil-db", "client-get-nil-db")
		if !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil DB error = %v, want unavailable", err)
		}
		assertPhase(t, err, "dependencies")
		if !reflect.DeepEqual(got, clients.Binding{}) {
			t.Fatalf("nil DB GetBinding() = %#v, want zero binding", got)
		}
	})
}

func TestClientRepositoryListBindingsByNodeReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, nil).ListBindingsByNode(context.Background(), "node-empty")
	if err != nil {
		t.Fatalf("ListBindingsByNode() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListBindingsByNode() returned nil slice for empty result")
	}
	if len(got) != 0 {
		t.Fatalf("ListBindingsByNode() length = %d, want 0", len(got))
	}
}

func TestClientRepositoryListBindingsByNodeReadsOnlyNodeInClientIDOrder(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const targetNode = "node-target"
	// Insertion order is intentionally not client_id-sorted (map iteration),
	// and a sibling node shares one client_id to prove the node filter is
	// applied: only target-node rows survive, in client_id-ascending order.
	specs := map[string]clients.Binding{
		"client-zulu":  {NodeID: targetNode, ClientID: "client-zulu", Enabled: false},
		"client-alpha": {NodeID: targetNode, ClientID: "client-alpha", Enabled: true},
		"client-mike":  {NodeID: targetNode, ClientID: "client-mike", Enabled: true},
		"client-other": {NodeID: "node-other", ClientID: "client-alpha", Enabled: true},
	}
	upserted := map[string]clients.Binding{}
	for key, b := range specs {
		got, err := repo.UpsertBinding(context.Background(), b)
		if err != nil {
			t.Fatalf("UpsertBinding(%#v) error = %v", b, err)
		}
		upserted[key] = got
	}

	got, err := storeclients.NewRepository(db, nil).ListBindingsByNode(context.Background(), targetNode)
	if err != nil {
		t.Fatalf("ListBindingsByNode() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListBindingsByNode() returned nil slice for non-empty result")
	}
	wantOrder := []string{"client-alpha", "client-mike", "client-zulu"}
	if len(got) != len(wantOrder) {
		t.Fatalf("ListBindingsByNode() length = %d, want %d", len(got), len(wantOrder))
	}
	for i, clientID := range wantOrder {
		if got[i].ClientID != clientID {
			t.Fatalf("ListBindingsByNode()[%d].ClientID = %q, want %q", i, got[i].ClientID, clientID)
		}
		if got[i].NodeID != targetNode {
			t.Fatalf("ListBindingsByNode()[%d].NodeID = %q, want %q", i, got[i].NodeID, targetNode)
		}
		want := upserted[clientID]
		if got[i].Enabled != want.Enabled {
			t.Fatalf("ListBindingsByNode()[%d].Enabled = %v, want %v", i, got[i].Enabled, want.Enabled)
		}
		if !got[i].CreatedAt.Equal(want.CreatedAt) || !got[i].UpdatedAt.Equal(want.UpdatedAt) {
			t.Fatalf("ListBindingsByNode()[%d] timestamps = (%s, %s), want (%s, %s)", i, got[i].CreatedAt, got[i].UpdatedAt, want.CreatedAt, want.UpdatedAt)
		}
		if got[i].CreatedAt.Location() != time.UTC || got[i].UpdatedAt.Location() != time.UTC {
			t.Fatalf("ListBindingsByNode()[%d] timestamps locations = (%v, %v), want UTC", i, got[i].CreatedAt.Location(), got[i].UpdatedAt.Location())
		}
	}
}

func TestClientRepositoryListBindingsByNodeSurvivesReopen(t *testing.T) {
	db, path := openClientDB(t)
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const targetNode = "node-reopen"
	bindings := []clients.Binding{
		{NodeID: targetNode, ClientID: "client-reopen-b", Enabled: true},
		{NodeID: targetNode, ClientID: "client-reopen-a", Enabled: false},
		// Sibling node reusing a client_id must remain filtered out across reopen.
		{NodeID: "node-other", ClientID: "client-reopen-a", Enabled: true},
	}
	for _, b := range bindings {
		if _, err := repo.UpsertBinding(context.Background(), b); err != nil {
			t.Fatalf("UpsertBinding(%#v) error = %v", b, err)
		}
	}
	before, err := storeclients.NewRepository(db, nil).ListBindingsByNode(context.Background(), targetNode)
	if err != nil {
		t.Fatalf("ListBindingsByNode() before reopen error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	after, err := storeclients.NewRepository(reopened, nil).ListBindingsByNode(context.Background(), targetNode)
	if err != nil {
		t.Fatalf("ListBindingsByNode() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("ListBindingsByNode() after reopen = %#v, want %#v", after, before)
	}
	if len(after) != 2 || after[0].ClientID != "client-reopen-a" || after[1].ClientID != "client-reopen-b" {
		t.Fatalf("ListBindingsByNode() after reopen order = %#v, want client_id-ascending [a, b] for target node", after)
	}
}

func TestClientRepositoryListBindingsByNodeRejectsInvalidInputAndDependencies(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	for _, nodeID := range []string{"", " ", " node", "node ", "node\t"} {
		got, err := storeclients.NewRepository(db, nil).ListBindingsByNode(context.Background(), nodeID)
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "entity")
		if got != nil {
			t.Fatalf("ListBindingsByNode(%q) slice = %#v, want nil", nodeID, got)
		}
	}

	got, err := storeclients.NewRepository(db, nil).ListBindingsByNode(nil, "node-nil-ctx")
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context ListBindingsByNode() slice = %#v, want nil", got)
	}

	var nilRepo *storeclients.Repository
	got, err = nilRepo.ListBindingsByNode(context.Background(), "node-nil-repo")
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-receiver error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver ListBindingsByNode() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storeclients.NewRepository(nilDB, nil).ListBindingsByNode(context.Background(), "node-nil-db")
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-DB error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB ListBindingsByNode() slice = %#v, want nil", got)
	}
}

func TestClientRepositoryListBindingsByClientReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	got, err := storeclients.NewRepository(db, nil).ListBindingsByClient(context.Background(), "client-empty")
	if err != nil {
		t.Fatalf("ListBindingsByClient() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListBindingsByClient() returned nil slice for empty result")
	}
	if len(got) != 0 {
		t.Fatalf("ListBindingsByClient() length = %d, want 0", len(got))
	}
}

func TestClientRepositoryListBindingsByClientReadsOnlyClientInNodeIDOrder(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const targetClient = "client-target"
	// Insertion order is intentionally not node_id-sorted (map iteration), and
	// a sibling client shares one node_id to prove the client filter is applied:
	// only target-client rows survive, in node_id-ascending order.
	specs := map[string]clients.Binding{
		"node-zulu":  {NodeID: "node-zulu", ClientID: targetClient, Enabled: false},
		"node-alpha": {NodeID: "node-alpha", ClientID: targetClient, Enabled: true},
		"node-mike":  {NodeID: "node-mike", ClientID: targetClient, Enabled: true},
		"node-other": {NodeID: "node-alpha", ClientID: "client-other", Enabled: true},
	}
	upserted := map[string]clients.Binding{}
	for key, b := range specs {
		got, err := repo.UpsertBinding(context.Background(), b)
		if err != nil {
			t.Fatalf("UpsertBinding(%#v) error = %v", b, err)
		}
		upserted[key] = got
	}

	got, err := storeclients.NewRepository(db, nil).ListBindingsByClient(context.Background(), targetClient)
	if err != nil {
		t.Fatalf("ListBindingsByClient() error = %v", err)
	}
	if got == nil {
		t.Fatal("ListBindingsByClient() returned nil slice for non-empty result")
	}
	wantOrder := []string{"node-alpha", "node-mike", "node-zulu"}
	if len(got) != len(wantOrder) {
		t.Fatalf("ListBindingsByClient() length = %d, want %d", len(got), len(wantOrder))
	}
	for i, nodeID := range wantOrder {
		if got[i].NodeID != nodeID {
			t.Fatalf("ListBindingsByClient()[%d].NodeID = %q, want %q", i, got[i].NodeID, nodeID)
		}
		if got[i].ClientID != targetClient {
			t.Fatalf("ListBindingsByClient()[%d].ClientID = %q, want %q", i, got[i].ClientID, targetClient)
		}
		want := upserted[nodeID]
		if got[i].Enabled != want.Enabled {
			t.Fatalf("ListBindingsByClient()[%d].Enabled = %v, want %v", i, got[i].Enabled, want.Enabled)
		}
		if !got[i].CreatedAt.Equal(want.CreatedAt) || !got[i].UpdatedAt.Equal(want.UpdatedAt) {
			t.Fatalf("ListBindingsByClient()[%d] timestamps = (%s, %s), want (%s, %s)", i, got[i].CreatedAt, got[i].UpdatedAt, want.CreatedAt, want.UpdatedAt)
		}
		if got[i].CreatedAt.Location() != time.UTC || got[i].UpdatedAt.Location() != time.UTC {
			t.Fatalf("ListBindingsByClient()[%d] timestamps locations = (%v, %v), want UTC", i, got[i].CreatedAt.Location(), got[i].UpdatedAt.Location())
		}
	}
}

func TestClientRepositoryListBindingsByClientSurvivesReopen(t *testing.T) {
	db, path := openClientDB(t)
	repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	const targetClient = "client-reopen"
	bindings := []clients.Binding{
		{NodeID: "node-reopen-b", ClientID: targetClient, Enabled: true},
		{NodeID: "node-reopen-a", ClientID: targetClient, Enabled: false},
		// Sibling client reusing a node_id must remain filtered out across reopen.
		{NodeID: "node-reopen-a", ClientID: "client-other", Enabled: true},
	}
	for _, b := range bindings {
		if _, err := repo.UpsertBinding(context.Background(), b); err != nil {
			t.Fatalf("UpsertBinding(%#v) error = %v", b, err)
		}
	}
	before, err := storeclients.NewRepository(db, nil).ListBindingsByClient(context.Background(), targetClient)
	if err != nil {
		t.Fatalf("ListBindingsByClient() before reopen error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()
	after, err := storeclients.NewRepository(reopened, nil).ListBindingsByClient(context.Background(), targetClient)
	if err != nil {
		t.Fatalf("ListBindingsByClient() after reopen error = %v", err)
	}
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("ListBindingsByClient() after reopen = %#v, want %#v", after, before)
	}
	if len(after) != 2 || after[0].NodeID != "node-reopen-a" || after[1].NodeID != "node-reopen-b" {
		t.Fatalf("ListBindingsByClient() after reopen order = %#v, want node_id-ascending [a, b] for target client", after)
	}
}

func TestClientRepositoryListBindingsByClientRejectsInvalidInputAndDependencies(t *testing.T) {
	db, _ := openClientDB(t)
	defer db.Close()

	for _, clientID := range []string{"", " ", " client", "client ", "client\t"} {
		got, err := storeclients.NewRepository(db, nil).ListBindingsByClient(context.Background(), clientID)
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "entity")
		if got != nil {
			t.Fatalf("ListBindingsByClient(%q) slice = %#v, want nil", clientID, got)
		}
	}

	got, err := storeclients.NewRepository(db, nil).ListBindingsByClient(nil, "client-nil-ctx")
	assertCode(t, err, derrors.CodeInvalid)
	assertPhase(t, err, "context")
	if got != nil {
		t.Fatalf("nil-context ListBindingsByClient() slice = %#v, want nil", got)
	}

	var nilRepo *storeclients.Repository
	got, err = nilRepo.ListBindingsByClient(context.Background(), "client-nil-repo")
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-receiver error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-receiver ListBindingsByClient() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storeclients.NewRepository(nilDB, nil).ListBindingsByClient(context.Background(), "client-nil-db")
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil-DB error = %v, want unavailable", err)
	}
	assertPhase(t, err, "dependencies")
	if got != nil {
		t.Fatalf("nil-DB ListBindingsByClient() slice = %#v, want nil", got)
	}
}

func TestClientRepositoryDeleteBinding(t *testing.T) {
	t.Run("upsert then delete then get returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := clients.Binding{NodeID: "node-delete-target", ClientID: "client-delete-target", Enabled: true}
		upserter := storeclients.NewRepository(db, storecore.NewTransactor(db))
		if _, err := upserter.UpsertBinding(context.Background(), input); err != nil {
			t.Fatalf("UpsertBinding() error = %v", err)
		}

		runner := &recordingRunner{db: db}
		repo := storeclients.NewRepository(db, runner)
		if err := repo.DeleteBinding(context.Background(), input.NodeID, input.ClientID); err != nil {
			t.Fatalf("DeleteBinding() error = %v", err)
		}
		if runner.calls != 1 {
			t.Fatalf("successful DeleteBinding() WithTx calls = %d, want 1", runner.calls)
		}

		got, err := storeclients.NewRepository(db, nil).GetBinding(context.Background(), input.NodeID, input.ClientID)
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("GetBinding() after delete error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Binding{}) {
			t.Fatalf("GetBinding() after delete = %#v, want zero binding", got)
		}
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM node_client_bindings WHERE node_id = ? AND client_id = ?`, input.NodeID, input.ClientID).Scan(&count); err != nil {
			t.Fatalf("observe row count after delete: %v", err)
		}
		if count != 0 {
			t.Fatalf("row count after delete = %d, want 0", count)
		}
	})

	t.Run("delete missing composite key returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		runner := &recordingRunner{db: db}
		err := storeclients.NewRepository(db, runner).DeleteBinding(context.Background(), "node-delete-missing", "client-delete-missing")
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "delete")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("DeleteBinding(missing) error = %v, want ErrNotFound", err)
		}
		if runner.calls != 1 {
			t.Fatalf("not-found WithTx calls = %d, want 1", runner.calls)
		}
	})

	t.Run("delete already deleted composite key returns not found", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		input := clients.Binding{NodeID: "node-delete-twice", ClientID: "client-delete-twice", Enabled: true}
		upserter := storeclients.NewRepository(db, storecore.NewTransactor(db))
		if _, err := upserter.UpsertBinding(context.Background(), input); err != nil {
			t.Fatalf("UpsertBinding() error = %v", err)
		}
		if err := storeclients.NewRepository(db, storecore.NewTransactor(db)).DeleteBinding(context.Background(), input.NodeID, input.ClientID); err != nil {
			t.Fatalf("first DeleteBinding() error = %v", err)
		}
		runner := &recordingRunner{db: db}
		err := storeclients.NewRepository(db, runner).DeleteBinding(context.Background(), input.NodeID, input.ClientID)
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "delete")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("second DeleteBinding() error = %v, want ErrNotFound", err)
		}
		if runner.calls != 1 {
			t.Fatalf("second DeleteBinding() WithTx calls = %d, want 1", runner.calls)
		}
	})

	t.Run("rejects invalid node and client ids before transaction", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		runner := &recordingRunner{db: db}
		repo := storeclients.NewRepository(db, runner)
		cases := []struct {
			name     string
			nodeID   string
			clientID string
		}{
			{"empty_node", "", "client-1"},
			{"blank_node", " \t", "client-1"},
			{"trimmed_node", " node", "client-1"},
			{"empty_client", "node-1", ""},
			{"blank_client", "node-1", "\n"},
			{"trimmed_client", "node-1", "client "},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := repo.DeleteBinding(context.Background(), tc.nodeID, tc.clientID)
				assertCode(t, err, derrors.CodeInvalid)
				assertPhase(t, err, "entity")
			})
		}
		if runner.calls != 0 {
			t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
		}
	})

	t.Run("rejects nil context", func(t *testing.T) {
		db, _ := openClientDB(t)
		defer db.Close()
		repo := storeclients.NewRepository(db, storecore.NewTransactor(db))
		err := repo.DeleteBinding(nil, "node-delete-nil-ctx", "client-delete-nil-ctx")
		assertCode(t, err, derrors.CodeInvalid)
		assertPhase(t, err, "context")
	})

	t.Run("rejects nil and typed-nil dependencies", func(t *testing.T) {
		var nilRepo *storeclients.Repository
		err := nilRepo.DeleteBinding(context.Background(), "node-delete-nil-repo", "client-delete-nil-repo")
		if !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil repo error = %v, want unavailable", err)
		}
		assertPhase(t, err, "dependencies")

		var db *sql.DB
		if err := storeclients.NewRepository(db, nil).DeleteBinding(context.Background(), "node-delete-nil-db", "client-delete-nil-db"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil DB error = %v, want unavailable", err)
		}

		opened, _ := openClientDB(t)
		defer opened.Close()
		var typedNil *recordingRunner
		var runner storeclients.TxRunner = typedNil
		if err := storeclients.NewRepository(opened, runner).DeleteBinding(context.Background(), "node-delete-typed-nil", "client-delete-typed-nil"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("typed-nil runner error = %v, want unavailable", err)
		}
		if err := storeclients.NewRepository(opened, nil).DeleteBinding(context.Background(), "node-delete-nil-runner", "client-delete-nil-runner"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatalf("nil runner error = %v, want unavailable", err)
		}
	})

	t.Run("transaction failures preserve existing row", func(t *testing.T) {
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
				db, _ := openClientDB(t)
				defer db.Close()
				original := clients.Binding{
					NodeID:   "node-delete-failure-" + tc.mode,
					ClientID: "client-delete-failure-" + tc.mode,
					Enabled:  true,
				}
				upserter := storeclients.NewRepository(db, storecore.NewTransactor(db))
				created, err := upserter.UpsertBinding(context.Background(), original)
				if err != nil {
					t.Fatalf("UpsertBinding() error = %v", err)
				}
				runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
				err = storeclients.NewRepository(db, runner).DeleteBinding(context.Background(), original.NodeID, original.ClientID)
				assertCode(t, err, storeclients.CodeBindingRepoDeleteFailed)
				assertPhase(t, err, tc.wantPhase)
				wantCause := tc.wantCause
				if wantCause == nil {
					wantCause = tc.cause
				}
				if !errors.Is(err, wantCause) {
					t.Fatalf("%s DeleteBinding() error = %v, want cause %v", tc.mode, err, wantCause)
				}
				if runner.calls != 1 {
					t.Fatalf("%s WithTx calls = %d, want 1", tc.mode, runner.calls)
				}
				preserved, err := storeclients.NewRepository(db, nil).GetBinding(context.Background(), original.NodeID, original.ClientID)
				if err != nil {
					t.Fatalf("GetBinding() after %s failure error = %v", tc.mode, err)
				}
				if preserved.Enabled != created.Enabled {
					t.Fatalf("%s failure changed original row = %#v, want %#v", tc.mode, preserved, created)
				}
				if !preserved.CreatedAt.Equal(created.CreatedAt) || !preserved.UpdatedAt.Equal(created.UpdatedAt) {
					t.Fatalf("%s failure changed timestamps = (%s, %s), want (%s, %s)", tc.mode, preserved.CreatedAt, preserved.UpdatedAt, created.CreatedAt, created.UpdatedAt)
				}
			})
		}
	})

	t.Run("delete survives reopen", func(t *testing.T) {
		db, path := openClientDB(t)
		input := clients.Binding{NodeID: "node-delete-reopen", ClientID: "client-delete-reopen", Enabled: true}
		upserter := storeclients.NewRepository(db, storecore.NewTransactor(db))
		if _, err := upserter.UpsertBinding(context.Background(), input); err != nil {
			t.Fatalf("UpsertBinding() error = %v", err)
		}
		if err := storeclients.NewRepository(db, storecore.NewTransactor(db)).DeleteBinding(context.Background(), input.NodeID, input.ClientID); err != nil {
			t.Fatalf("DeleteBinding() error = %v", err)
		}
		if err := db.Close(); err != nil {
			t.Fatalf("close initial DB: %v", err)
		}
		reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
		if err != nil {
			t.Fatalf("reopen DB error = %v", err)
		}
		defer reopened.Close()
		got, err := storeclients.NewRepository(reopened, nil).GetBinding(context.Background(), input.NodeID, input.ClientID)
		assertCode(t, err, derrors.CodeNotFound)
		assertPhase(t, err, "lookup")
		if !errors.Is(err, derrors.ErrNotFound) {
			t.Fatalf("GetBinding() after reopen error = %v, want ErrNotFound", err)
		}
		if !reflect.DeepEqual(got, clients.Binding{}) {
			t.Fatalf("GetBinding() after reopen = %#v, want zero binding", got)
		}
	})
}
