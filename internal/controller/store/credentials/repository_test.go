package credentials_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
)

func TestCredentialRepositoryCreatesOpaqueCiphertextAndPersistsAfterReopen(t *testing.T) {
	db, path := openCredentialDB(t)
	codec := newTestCodec(t)
	secret := []byte("private-key-material")
	encoded := codec.Encode(secret)
	if encoded.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encoded.Err())
	}
	ciphertext := encoded.Value()
	input := credentials.SSHCredential{
		ID:              "credential-1",
		Name:            "primary",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "root",
		EncryptedSecret: append([]byte(nil), ciphertext...),
		CreatedAt:       time.Unix(7, 8),
		UpdatedAt:       time.Unix(9, 10),
	}
	inputBefore := cloneCredential(input)
	repo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	created, err := repo.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
	}
	if !bytesEqual(created.EncryptedSecret, ciphertext) {
		t.Fatalf("returned ciphertext = %x, want %x", created.EncryptedSecret, ciphertext)
	}
	if &created.EncryptedSecret[0] == &input.EncryptedSecret[0] {
		t.Fatal("returned ciphertext shares input backing array")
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
	var got credentials.SSHCredential
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`SELECT id, name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.Name, &got.Kind, &got.Username, &got.EncryptedSecret, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted credential: %v", err)
	}
	if got.ID != input.ID || got.Name != input.Name || got.Kind != input.Kind || got.Username != input.Username || !bytesEqual(got.EncryptedSecret, ciphertext) {
		t.Fatalf("persisted credential = %#v, want input fields/ciphertext", got)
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

func TestCredentialRepositoryCreatesBothCredentialKinds(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	repo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	for _, kind := range []credentials.CredentialKind{credentials.CredentialKindPassword, credentials.CredentialKindPrivateKey} {
		encoded := newTestCodec(t).Encode([]byte("opaque-" + string(kind)))
		created, err := repo.Create(context.Background(), credentials.SSHCredential{
			ID:              "id-" + string(kind),
			Name:            "name-" + string(kind),
			Kind:            kind,
			Username:        "root",
			EncryptedSecret: encoded.Value(),
		})
		if err != nil {
			t.Fatalf("Create(%s) error = %v", kind, err)
		}
		if created.Kind != kind {
			t.Fatalf("Create(%s) kind = %s", kind, created.Kind)
		}
	}
}

func TestCredentialRepositoryRejectsInvalidInputBeforeTransaction(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	runner := &recordingRunner{db: db}
	repo := storecredentials.NewRepository(db, runner)
	base := credentials.SSHCredential{ID: "id", Name: "name", Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: []byte("cipher")}
	cases := []struct {
		name   string
		mutate func(*credentials.SSHCredential)
	}{
		{"empty_id", func(c *credentials.SSHCredential) { c.ID = "" }},
		{"blank_id", func(c *credentials.SSHCredential) { c.ID = " \t" }},
		{"trimmed_id", func(c *credentials.SSHCredential) { c.ID = " id" }},
		{"empty_name", func(c *credentials.SSHCredential) { c.Name = "" }},
		{"blank_name", func(c *credentials.SSHCredential) { c.Name = "\n" }},
		{"trimmed_name", func(c *credentials.SSHCredential) { c.Name = "name " }},
		{"empty_username", func(c *credentials.SSHCredential) { c.Username = "" }},
		{"blank_username", func(c *credentials.SSHCredential) { c.Username = "\t" }},
		{"trimmed_username", func(c *credentials.SSHCredential) { c.Username = " root" }},
		{"invalid_kind", func(c *credentials.SSHCredential) { c.Kind = "token" }},
		{"empty_ciphertext", func(c *credentials.SSHCredential) { c.EncryptedSecret = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := cloneCredential(base)
			tc.mutate(&candidate)
			_, err := repo.Create(context.Background(), candidate)
			assertCode(t, err, derrors.CodeInvalid)
			if runner.calls != 0 {
				t.Fatalf("WithTx calls = %d, want 0 for invalid input", runner.calls)
			}
		})
	}
}

func TestCredentialRepositoryDuplicateDoesNotOverwriteAndUsesOneTransaction(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	first := credentials.SSHCredential{ID: "duplicate-id", Name: "old", Kind: credentials.CredentialKindPassword, Username: "old-user", EncryptedSecret: []byte("old-cipher")}
	firstRunner := &recordingRunner{db: db}
	firstRepo := storecredentials.NewRepository(db, firstRunner)
	if _, err := firstRepo.Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}
	if firstRunner.calls != 1 {
		t.Fatalf("successful WithTx calls = %d, want 1", firstRunner.calls)
	}
	second := first
	second.Name = "new"
	second.Username = "new-user"
	second.EncryptedSecret = []byte("new-cipher")
	secondRunner := &recordingRunner{db: db}
	secondRepo := storecredentials.NewRepository(db, secondRunner)
	created, err := secondRepo.Create(context.Background(), second)
	if secondRunner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", secondRunner.calls)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate Create() error = %v, want conflict", err)
	}
	if !reflect.DeepEqual(created, credentials.SSHCredential{}) {
		t.Fatalf("duplicate result = %#v, want zero entity", created)
	}
	var name, username string
	var stored []byte
	if err := db.QueryRow(`SELECT name, username, encrypted_secret FROM ssh_credentials WHERE id = ?`, first.ID).Scan(&name, &username, &stored); err != nil {
		t.Fatalf("observe duplicate row: %v", err)
	}
	if name != first.Name || username != first.Username || !bytesEqual(stored, first.EncryptedSecret) {
		t.Fatalf("duplicate row = (%q, %q, %q), want original", name, username, stored)
	}
}

func TestCredentialRepositoryDomainErrorsHaveExactDiagnostics(t *testing.T) {
	type errorCase struct {
		name      string
		id        string
		phase     string
		code      derrors.Code
		cause     error
		invoke    func(*sql.DB, credentials.SSHCredential) (error, int)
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
			invoke: func(db *sql.DB, input credentials.SSHCredential) (error, int) {
				input.Name = ""
				runner := &recordingRunner{db: db}
				_, err := storecredentials.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
		},
		{
			name:  "unavailable",
			id:    "unavailable-id",
			phase: "dependencies",
			code:  derrors.CodeUnavailable,
			invoke: func(db *sql.DB, input credentials.SSHCredential) (error, int) {
				_, err := storecredentials.NewRepository(db, nil).Create(context.Background(), input)
				return err, 0
			},
		},
		{
			name:  "conflict",
			id:    "conflict-id",
			phase: "insert",
			code:  derrors.CodeConflict,
			invoke: func(db *sql.DB, input credentials.SSHCredential) (error, int) {
				firstRunner := &recordingRunner{db: db}
				if _, err := storecredentials.NewRepository(db, firstRunner).Create(context.Background(), input); err != nil {
					return err, firstRunner.calls
				}
				secondRunner := &recordingRunner{db: db}
				_, err := storecredentials.NewRepository(db, secondRunner).Create(context.Background(), input)
				return err, secondRunner.calls
			},
			wantRows: 1,
		},
		{
			name:  "begin",
			id:    "begin-id",
			phase: "begin",
			code:  storecredentials.CodeCredentialRepoCreateFailed,
			cause: beginCause,
			invoke: func(db *sql.DB, input credentials.SSHCredential) (error, int) {
				runner := &recordingRunner{db: db, mode: "begin", cause: beginCause}
				_, err := storecredentials.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
			wantCause: true,
		},
		{
			name:  "insert",
			id:    "insert-id",
			phase: "insert",
			code:  storecredentials.CodeCredentialRepoCreateFailed,
			cause: sql.ErrTxDone,
			invoke: func(db *sql.DB, input credentials.SSHCredential) (error, int) {
				runner := &recordingRunner{db: db, mode: "callback"}
				_, err := storecredentials.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
			wantCause: true,
		},
		{
			name:  "commit",
			id:    "commit-id",
			phase: "commit",
			code:  storecredentials.CodeCredentialRepoCreateFailed,
			cause: commitCause,
			invoke: func(db *sql.DB, input credentials.SSHCredential) (error, int) {
				runner := &recordingRunner{db: db, mode: "commit", cause: commitCause}
				_, err := storecredentials.NewRepository(db, runner).Create(context.Background(), input)
				return err, runner.calls
			},
			wantCause: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openCredentialDB(t)
			defer db.Close()
			input := credentials.SSHCredential{
				ID:              tc.id,
				Name:            "diagnostic-name",
				Kind:            credentials.CredentialKindPrivateKey,
				Username:        "root",
				EncryptedSecret: []byte("diagnostic-ciphertext"),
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
			if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, input.ID).Scan(&rows); err != nil {
				t.Fatalf("observe %s rows: %v", tc.name, err)
			}
			if rows != tc.wantRows {
				t.Fatalf("%s rows = %d, want %d", tc.name, rows, tc.wantRows)
			}
		})
	}
}

func TestCredentialRepositoryRejectsNilAndTypedNilDependencies(t *testing.T) {
	valid := credentials.SSHCredential{ID: "id", Name: "name", Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: []byte("cipher")}
	var db *sql.DB
	if _, err := storecredentials.NewRepository(db, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil DB error = %v, want unavailable", err)
	}
	opened, _ := openCredentialDB(t)
	defer opened.Close()
	var typedNil *recordingRunner
	var runner storecredentials.TxRunner = typedNil
	if _, err := storecredentials.NewRepository(opened, runner).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("typed-nil runner error = %v, want unavailable", err)
	}
	if _, err := storecredentials.NewRepository(opened, nil).Create(context.Background(), valid); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("nil runner error = %v, want unavailable", err)
	}
}

func TestCredentialRepositoryMapsTransactionFailuresAndPreservesCause(t *testing.T) {
	db, _ := openCredentialDB(t)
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
			valid := credentials.SSHCredential{ID: "failure-" + tc.mode, Name: "name", Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: []byte("cipher")}
			runner := &recordingRunner{db: db, mode: tc.mode, cause: tc.cause}
			repo := storecredentials.NewRepository(db, runner)
			_, err := repo.Create(context.Background(), valid)
			assertCode(t, err, storecredentials.CodeCredentialRepoCreateFailed)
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
			if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, valid.ID).Scan(&count); err != nil {
				t.Fatalf("observe %s row: %v", tc.mode, err)
			}
			if count != 0 {
				t.Fatalf("%s failure left %d rows, want 0", tc.mode, count)
			}
		})
	}
}

func TestCredentialRepositoryCancellationClosedDBAndDiagnostics(t *testing.T) {
	db, _ := openCredentialDB(t)
	runner := &recordingRunner{db: db}
	repo := storecredentials.NewRepository(db, runner)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	credential := credentials.SSHCredential{ID: "cancel-id", Name: "name", Kind: credentials.CredentialKindPrivateKey, Username: "root", EncryptedSecret: []byte("ciphertext-secret")}
	_, err := repo.Create(ctx, credential)
	assertCode(t, err, storecredentials.CodeCredentialRepoCreateFailed)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Create() error = %v, want context.Canceled cause", err)
	}
	if strings.Contains(err.Error(), string(credential.EncryptedSecret)) {
		t.Fatalf("canceled error leaks ciphertext: %q", err)
	}
	if runner.calls != 0 {
		t.Fatalf("canceled WithTx calls = %d, want 0", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, credential.ID).Scan(&count); err != nil {
		t.Fatalf("observe canceled row: %v", err)
	}
	if count != 0 {
		t.Fatalf("canceled Create() left %d rows, want 0", count)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	closedRepo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	_, err = closedRepo.Create(context.Background(), credential)
	assertCode(t, err, storecredentials.CodeCredentialRepoCreateFailed)
	if strings.Contains(err.Error(), string(credential.EncryptedSecret)) {
		t.Fatalf("closed DB error leaks ciphertext: %q", err)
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

func openCredentialDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := storecore.NewMigrator(db, credentialmigrations.Definitions()).Migrate(context.Background()); err != nil {
		db.Close()
		t.Fatalf("Migrate() error = %v", err)
	}
	return db, path
}

func newTestCodec(t *testing.T) credentials.SecretCodec {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatalf("rand.Read() error = %v", err)
	}
	codecResult := credentials.NewSecretCodec(key)
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	return codecResult.Value()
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

func assertExactDomainError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, input credentials.SSHCredential, cause error, wantCause bool) {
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
	if domainErr.Op != "storecredentials.Repository.Create" {
		t.Fatalf("domain op = %q, want storecredentials.Repository.Create", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storecredentials.EventCredentialRepoCreate},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: input.ID},
		{Key: "kind", Value: string(input.Kind)},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if strings.Contains(err.Error(), string(input.EncryptedSecret)) {
		t.Fatalf("domain error leaks ciphertext: %q", err)
	}
	if wantCause && !errors.Is(err, cause) {
		t.Fatalf("domain error = %v, want cause %v", err, cause)
	}
}

func cloneCredential(input credentials.SSHCredential) credentials.SSHCredential {
	input.EncryptedSecret = append([]byte(nil), input.EncryptedSecret...)
	return input
}

func bytesEqual(left, right []byte) bool {
	return reflect.DeepEqual(left, right)
}

var _ storecredentials.TxRunner = (*recordingRunner)(nil)
