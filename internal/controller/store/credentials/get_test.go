package credentials_test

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
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialRepositoryGetReadsExistingCredential(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()

	repo := storecredentials.NewRepository(db, nil)
	want := credentials.SSHCredential{
		ID:              "credential-get-red",
		Name:            "red",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), want); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.Get(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("Get() ID = %q, want %q", got.ID, want.ID)
	}
}

func TestCredentialRepositoryGetUsesRealCreateReopenAndDoesNotWrite(t *testing.T) {
	db, path := openComposedCredentialDB(t)
	codec := newTestCodec(t)
	encoded := codec.Encode([]byte("get-private-key"))
	if encoded.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encoded.Err())
	}
	input := credentials.SSHCredential{
		ID:              "credential-get-real",
		Name:            "primary",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "root",
		EncryptedSecret: append([]byte(nil), encoded.Value()...),
	}
	created, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input)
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

	repo := storecredentials.NewRepository(reopened, nil)
	before := snapshotCredentialDB(t, reopened)
	got, err := repo.Get(context.Background(), input.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != created.ID || got.Name != created.Name || got.Kind != created.Kind || got.Username != created.Username {
		t.Fatalf("Get() fields = %#v, want %#v", got, created)
	}
	if !bytesEqual(got.EncryptedSecret, created.EncryptedSecret) {
		t.Fatalf("Get() ciphertext = %x, want %x", got.EncryptedSecret, created.EncryptedSecret)
	}
	if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
		t.Fatalf("Get() timestamp locations = (%v, %v), want UTC", got.CreatedAt.Location(), got.UpdatedAt.Location())
	}
	if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.Equal(created.UpdatedAt) {
		t.Fatalf("Get() timestamps = (%s, %s), want (%s, %s)", got.CreatedAt, got.UpdatedAt, created.CreatedAt, created.UpdatedAt)
	}
	after := snapshotCredentialDB(t, reopened)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("Get() changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
}

func TestCredentialRepositoryGetReturnsIndependentCiphertextBytes(t *testing.T) {
	db, path := openCredentialDB(t)
	input := credentials.SSHCredential{
		ID:              "credential-get-bytes",
		Name:            "bytes",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-get-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	repo := storecredentials.NewRepository(db, nil)
	first, err := repo.Get(context.Background(), input.ID)
	if err != nil {
		t.Fatalf("first Get() error = %v", err)
	}
	first.EncryptedSecret[0] ^= 0xff
	second, err := repo.Get(context.Background(), input.ID)
	if err != nil {
		t.Fatalf("second Get() error = %v", err)
	}
	if !bytesEqual(second.EncryptedSecret, input.EncryptedSecret) {
		t.Fatalf("second Get() ciphertext = %x, want %x", second.EncryptedSecret, input.EncryptedSecret)
	}
	if &first.EncryptedSecret[0] == &second.EncryptedSecret[0] {
		t.Fatal("successive Get() ciphertext slices share backing array")
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB before ciphertext reopen: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB for ciphertext isolation: %v", err)
	}
	defer reopened.Close()
	third, err := storecredentials.NewRepository(reopened, nil).Get(context.Background(), input.ID)
	if err != nil {
		t.Fatalf("reopened Get() error = %v", err)
	}
	if !bytesEqual(third.EncryptedSecret, input.EncryptedSecret) {
		t.Fatalf("reopened Get() ciphertext = %x, want %x", third.EncryptedSecret, input.EncryptedSecret)
	}
}

func TestCredentialRepositoryGetRejectsInvalidInputsBeforeQuery(t *testing.T) {
	db, _ := openCredentialDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	repo := storecredentials.NewRepository(db, nil)
	cases := []struct {
		name string
		id   string
	}{
		{name: "empty", id: ""},
		{name: "blank", id: " \t"},
		{name: "leading", id: " credential-get-invalid"},
		{name: "trailing", id: "credential-get-invalid "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.Get(context.Background(), tc.id)
			assertGetError(t, err, derrors.CodeInvalid, "credential_id", tc.id, nil)
			if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
				t.Fatalf("invalid Get() entity = %#v, want zero", got)
			}
		})
	}

	got, err := repo.Get(nil, "credential-get-invalid")
	assertGetError(t, err, derrors.CodeInvalid, "context", "credential-get-invalid", nil)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("nil-context Get() entity = %#v, want zero", got)
	}
}

func TestCredentialRepositoryGetMapsDependenciesAndIgnoresTxRunner(t *testing.T) {
	var nilRepo *storecredentials.Repository
	nilRepoEntity, nilRepoErr := nilRepo.Get(context.Background(), "credential-get-nil-repo")
	assertGetError(t, nilRepoErr, derrors.CodeUnavailable, "dependencies", "credential-get-nil-repo", nil)
	var nilRepoDomainErr *derrors.DomainError
	if !errors.As(nilRepoErr, &nilRepoDomainErr) || nilRepoDomainErr.Err != nil {
		t.Fatalf("nil receiver error = %v, want nil cause", nilRepoErr)
	}
	if !reflect.DeepEqual(nilRepoEntity, credentials.SSHCredential{}) {
		t.Fatalf("nil receiver Get() entity = %#v, want zero", nilRepoEntity)
	}

	var nilDB *sql.DB
	got, err := storecredentials.NewRepository(nilDB, nil).Get(context.Background(), "credential-get-deps")
	assertGetError(t, err, derrors.CodeUnavailable, "dependencies", "credential-get-deps", nil)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("nil DB Get() entity = %#v, want zero", got)
	}

	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-get-typed-nil-tx",
		Name:            "typed nil",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("typed-nil-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	var typedNil *panicGetTxRunner
	var tx storecredentials.TxRunner = typedNil
	got, err = storecredentials.NewRepository(db, tx).Get(context.Background(), input.ID)
	if err != nil {
		t.Fatalf("typed-nil TxRunner Get() error = %v", err)
	}
	if got.ID != input.ID {
		t.Fatalf("typed-nil TxRunner Get() ID = %q, want %q", got.ID, input.ID)
	}
}

func TestCredentialRepositoryGetNotFoundPreservesSQLCauseAndExactID(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-get-exact",
		Name:            "exact",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("exact-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	repo := storecredentials.NewRepository(db, nil)
	got, err := repo.Get(context.Background(), "credential-get-exact-other")
	assertGetError(t, err, derrors.CodeNotFound, "lookup", "credential-get-exact-other", sql.ErrNoRows)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("missing exact-ID Get() entity = %#v, want zero", got)
	}

	got, err = repo.Get(context.Background(), "credential-get-missing")
	assertGetError(t, err, derrors.CodeNotFound, "lookup", "credential-get-missing", sql.ErrNoRows)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("missing Get() entity = %#v, want zero", got)
	}
}

func TestCredentialRepositoryGetPreCanceledAndClosedDBFailures(t *testing.T) {
	db, _ := openCredentialDB(t)
	repo := storecredentials.NewRepository(db, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := repo.Get(ctx, "credential-get-canceled")
	assertGetError(t, err, storecredentials.CodeCredentialRepoGetFailed, "context", "credential-get-canceled", context.Canceled)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("canceled Get() entity = %#v, want zero", got)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	got, err = repo.Get(context.Background(), "credential-get-closed")
	assertGetError(t, err, storecredentials.CodeCredentialRepoGetFailed, "query", "credential-get-closed", nil)
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("closed DB Get() entity = %#v, want zero", got)
	}
	var closedDomainErr *derrors.DomainError
	if !errors.As(err, &closedDomainErr) || closedDomainErr.Err == nil {
		t.Fatalf("closed DB error = %v, want concrete wrapped cause", err)
	}
	if closedDomainErr.Err.Error() != "sql: database is closed" {
		t.Fatalf("closed DB cause = %q, want %q", closedDomainErr.Err, "sql: database is closed")
	}
	for _, secret := range []string{"ciphertext-secret", "private-key", "root"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("closed DB error leaks %q: %q", secret, err)
		}
	}
}

func TestCredentialRepositoryGetScanFailureAfterRealCreatePreservesCauseAndNoWrite(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()
	input := credentials.SSHCredential{
		ID:              "credential-get-scan-failure",
		Name:            "scan failure",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("scan-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := db.Exec("ALTER TABLE ssh_credentials RENAME TO ssh_credentials_rows"); err != nil {
		t.Fatalf("scan failure fixture rename: %v", err)
	}
	if _, err := db.Exec("CREATE VIEW ssh_credentials AS SELECT id, NULL AS name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials_rows"); err != nil {
		t.Fatalf("scan failure fixture view: %v", err)
	}
	before := snapshotCredentialDB(t, db)
	got, err := storecredentials.NewRepository(db, nil).Get(context.Background(), input.ID)
	assertGetError(t, err, storecredentials.CodeCredentialRepoGetFailed, "query", input.ID, nil)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("scan error = %v, want concrete wrapped cause", err)
	}
	if !strings.Contains(domainErr.Err.Error(), "converting NULL to string is unsupported") {
		t.Fatalf("scan cause = %q, want conversion diagnostic", domainErr.Err)
	}
	if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
		t.Fatalf("scan failure entity = %#v, want zero", got)
	}
	after := snapshotCredentialDB(t, db)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("scan failure Get() changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
}

func TestCredentialRepositoryGetTimestampFailuresAreReadOnlyAndPreserveParseCause(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column string
		phase  string
	}{
		{name: "created", column: "created_at", phase: "parse_created_at"},
		{name: "updated", column: "updated_at", phase: "parse_updated_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openCredentialDB(t)
			defer db.Close()
			input := credentials.SSHCredential{
				ID:              "credential-get-parse-" + tc.name,
				Name:            "parse fixture",
				Kind:            credentials.CredentialKindPrivateKey,
				Username:        "root",
				EncryptedSecret: []byte("parse-ciphertext"),
			}
			if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if _, err := db.Exec("UPDATE ssh_credentials SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", input.ID); err != nil {
				t.Fatalf("malformed timestamp fixture: %v", err)
			}
			before := snapshotCredentialDB(t, db)
			got, err := storecredentials.NewRepository(db, nil).Get(context.Background(), input.ID)
			assertGetError(t, err, storecredentials.CodeCredentialRepoGetFailed, tc.phase, input.ID, nil)
			var parseErr *time.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
			}
			if !reflect.DeepEqual(got, credentials.SSHCredential{}) {
				t.Fatalf("timestamp failure entity = %#v, want zero", got)
			}
			after := snapshotCredentialDB(t, db)
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("timestamp Get() changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
			}
		})
	}
}

func TestCredentialRepositoryGetDiagnosticsDoNotContainCredentialMaterial(t *testing.T) {
	db, _ := openCredentialDB(t)
	input := credentials.SSHCredential{
		ID:              "credential-get-diagnostics",
		Name:            "diagnostic-name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "diagnostic-user",
		EncryptedSecret: []byte("diagnostic-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}
	_, err := storecredentials.NewRepository(db, nil).Get(context.Background(), input.ID)
	if err == nil {
		t.Fatal("closed DB Get() error = nil, want failure")
	}
	for _, secret := range []string{string(input.EncryptedSecret), input.Name, input.Username} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("Get() error leaks credential material %q: %q", secret, err)
		}
	}
}

type panicGetTxRunner struct{}

func (*panicGetTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("Get must not call TxRunner")
}

type credentialDBSnapshot struct {
	Schema      []string
	Migrations  []string
	RowCount    int
	Credentials []string
}

func snapshotCredentialDB(t *testing.T, db *sql.DB) credentialDBSnapshot {
	t.Helper()
	snapshot := credentialDBSnapshot{}
	rows, err := db.Query(`SELECT type, name, tbl_name, COALESCE(sql, '') FROM sqlite_master ORDER BY type, name`)
	if err != nil {
		t.Fatalf("snapshot sqlite_master: %v", err)
	}
	for rows.Next() {
		var typ, name, tableName, sqlText string
		if err := rows.Scan(&typ, &name, &tableName, &sqlText); err != nil {
			rows.Close()
			t.Fatalf("scan sqlite_master snapshot: %v", err)
		}
		snapshot.Schema = append(snapshot.Schema, fmt.Sprintf("%s|%s|%s|%s", typ, name, tableName, sqlText))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate sqlite_master snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close sqlite_master snapshot: %v", err)
	}

	rows, err = db.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("snapshot migrations: %v", err)
	}
	for rows.Next() {
		var version int
		var name string
		if err := rows.Scan(&version, &name); err != nil {
			rows.Close()
			t.Fatalf("scan migration snapshot: %v", err)
		}
		snapshot.Migrations = append(snapshot.Migrations, fmt.Sprintf("%d|%s", version, name))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate migration snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close migration snapshot: %v", err)
	}

	if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials`).Scan(&snapshot.RowCount); err != nil {
		t.Fatalf("snapshot credential row count: %v", err)
	}
	rows, err = db.Query(`SELECT quote(id), quote(name), quote(kind), quote(username), typeof(encrypted_secret), quote(encrypted_secret), quote(created_at), quote(updated_at) FROM ssh_credentials ORDER BY id`)
	if err != nil {
		t.Fatalf("snapshot credentials: %v", err)
	}
	for rows.Next() {
		var id, name, kind, username, encryptedType, encryptedLiteral, createdAt, updatedAt string
		if err := rows.Scan(&id, &name, &kind, &username, &encryptedType, &encryptedLiteral, &createdAt, &updatedAt); err != nil {
			rows.Close()
			t.Fatalf("scan credential snapshot: %v", err)
		}
		snapshot.Credentials = append(snapshot.Credentials, fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s", id, name, kind, username, encryptedType, encryptedLiteral, createdAt, updatedAt))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate credential snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close credential snapshot: %v", err)
	}
	return snapshot
}

func openComposedCredentialDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		db.Close()
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

func assertGetError(t *testing.T, err error, wantCode derrors.Code, wantPhase, credentialID string, cause error) {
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
	if domainErr.Op != "storecredentials.Repository.Get" {
		t.Fatalf("domain op = %q, want storecredentials.Repository.Get", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storecredentials.EventCredentialRepoGet},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: credentialID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}
