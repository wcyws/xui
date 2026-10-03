package credentials_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialReaderRealPersistenceAndCommonSerializer(t *testing.T) {
	ctx := context.Background()
	db, path := openReaderDB(t, ctx)
	codec := requireReaderCodec(t)
	repo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	plain := []byte("reader-persistence-secret")
	encoded := codec.Encode(plain)
	if encoded.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encoded.Err())
	}
	updatedAt := time.Date(2026, time.August, 9, 9, 10, 11, 123456789, time.UTC)
	input := credentials.SSHCredential{
		ID:              "reader-real-credential",
		Name:            "reader display name",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "reader-user",
		EncryptedSecret: append([]byte(nil), encoded.Value()...),
		CreatedAt:       updatedAt.Add(-time.Hour),
		UpdatedAt:       updatedAt,
	}
	if _, err := repo.Create(ctx, input); err != nil {
		t.Fatalf("Repository.Create() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	before := snapshotReaderDB(t, reopened)
	reader := credentials.NewCredentialReader(storecredentials.NewRepository(reopened, nil))
	view, err := reader.GetCredential(ctx, input.ID)
	if err != nil {
		t.Fatalf("GetCredential() error = %v", err)
	}
	want := credentials.CredentialView{
		ID:        input.ID,
		Name:      input.Name,
		Type:      input.Kind,
		UpdatedAt: updatedAt,
	}
	// Repository.Create owns timestamps, so compare the projection to the
	// persisted entity returned by the same read path rather than caller input.
	persisted, err := storecredentials.NewRepository(reopened, nil).Get(ctx, input.ID)
	if err != nil {
		t.Fatalf("Repository.Get() evidence error = %v", err)
	}
	want.UpdatedAt = persisted.UpdatedAt
	if !reflect.DeepEqual(view, want) {
		t.Fatalf("GetCredential() = %#v, want %#v", view, want)
	}

	rec := httptest.NewRecorder()
	common.WriteAPIResult(rec, result.Ok(view))
	if rec.Code != http.StatusOK {
		t.Fatalf("serializer status = %d, want %d", rec.Code, http.StatusOK)
	}
	assertReaderSerializedView(t, rec, input, persisted)

	after := snapshotReaderDB(t, reopened)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("GetCredential/serializer changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
	if !reflect.DeepEqual(input.EncryptedSecret, encoded.Value()) {
		t.Fatalf("caller ciphertext changed: got %q, want %q", input.EncryptedSecret, encoded.Value())
	}
}

func TestCredentialReaderValidatesInOrderAndDependencies(t *testing.T) {
	ctx := context.Background()
	getter := &readerRecordingGetter{entity: credentials.SSHCredential{
		ID:              "reader-validation",
		Name:            "display",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque"),
		UpdatedAt:       time.Date(2026, time.August, 9, 10, 0, 0, 0, time.UTC),
	}}
	reader := credentials.NewCredentialReader(getter)

	got, err := reader.GetCredential(nil, "valid-id")
	assertReaderError(t, err, derrors.CodeInvalid, "context", "valid-id")
	assertZeroCredentialView(t, got)
	if getter.calls != 0 {
		t.Fatalf("nil context getter calls = %d, want 0", getter.calls)
	}

	for _, tc := range []struct {
		name string
		id   string
	}{
		{name: "empty", id: ""},
		{name: "blank", id: " \t"},
		{name: "leading_space", id: " credential-id"},
		{name: "trailing_space", id: "credential-id "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := getter.calls
			got, err := reader.GetCredential(ctx, tc.id)
			assertReaderError(t, err, derrors.CodeInvalid, "credential_id", tc.id)
			assertZeroCredentialView(t, got)
			if getter.calls != before {
				t.Fatalf("invalid ID getter calls = %d, want %d", getter.calls, before)
			}
		})
	}

	var typedNil *readerRecordingGetter
	for _, tc := range []struct {
		name   string
		reader *credentials.CredentialReader
	}{
		{name: "nil_receiver", reader: nil},
		{name: "nil_getter", reader: credentials.NewCredentialReader(nil)},
		{name: "typed_nil_getter", reader: credentials.NewCredentialReader(typedNil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.reader.GetCredential(ctx, "dependency-id")
			assertReaderError(t, err, derrors.CodeUnavailable, "dependencies", "dependency-id")
			assertZeroCredentialView(t, got)
		})
	}
}

func TestCredentialReaderPassesContextAndIDThroughExactlyOnce(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	getterCause := errors.New("reader getter sentinel")
	getter := &readerRecordingGetter{err: getterCause}
	reader := credentials.NewCredentialReader(getter)

	got, err := reader.GetCredential(ctx, "exact-reader-id")
	assertZeroCredentialView(t, got)
	if err != getterCause {
		t.Fatalf("getter error = %p, want exact cause %p", err, getterCause)
	}
	if getter.calls != 1 {
		t.Fatalf("getter calls = %d, want 1", getter.calls)
	}
	if getter.ctx != ctx {
		t.Fatalf("getter context = %p, want exact context %p", getter.ctx, ctx)
	}
	if getter.id != "exact-reader-id" {
		t.Fatalf("getter ID = %q, want exact ID", getter.id)
	}

	deadlineCtx, deadlineCancel := context.WithTimeout(context.Background(), -time.Second)
	defer deadlineCancel()
	deadlineGetter := &readerRecordingGetter{err: context.DeadlineExceeded}
	deadlineReader := credentials.NewCredentialReader(deadlineGetter)
	got, err = deadlineReader.GetCredential(deadlineCtx, "deadline-reader-id")
	assertZeroCredentialView(t, got)
	if err != context.DeadlineExceeded {
		t.Fatalf("deadline getter error = %v, want exact context.DeadlineExceeded", err)
	}
	if deadlineGetter.ctx != deadlineCtx || deadlineGetter.id != "deadline-reader-id" {
		t.Fatalf("deadline getter received context=%p ID=%q, want context=%p ID=%q", deadlineGetter.ctx, deadlineGetter.id, deadlineCtx, "deadline-reader-id")
	}
}

func TestCredentialReaderPropagatesRealRepositoryErrorIdentity(t *testing.T) {
	ctx := context.Background()
	db, path := openReaderDB(t, ctx)
	codec := requireReaderCodec(t)
	encoded := codec.Encode([]byte("reader-error-secret"))
	if encoded.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encoded.Err())
	}
	repo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	credentialID := "reader-real-error"
	if _, err := repo.Create(ctx, credentials.SSHCredential{
		ID:              credentialID,
		Name:            "real error",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: encoded.Value(),
	}); err != nil {
		t.Fatalf("Repository.Create() error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	delegator := &readerRepositoryDelegator{
		repo: storecredentials.NewRepository(reopened, nil),
	}
	reader := credentials.NewCredentialReader(delegator)
	if err := reopened.Close(); err != nil {
		t.Fatalf("close reopened database: %v", err)
	}

	got, gotErr := reader.GetCredential(ctx, credentialID)
	assertZeroCredentialView(t, got)
	if delegator.err == nil {
		t.Fatal("recording repository error = nil, want real closed-DB error")
	}
	if gotErr != delegator.err {
		t.Fatalf("reader error = %p, want exact repository error %p", gotErr, delegator.err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(gotErr, &domainErr) {
		t.Fatalf("reader error = %T, want repository *DomainError", gotErr)
	}
}

func TestCredentialReaderReturnsLegitimateZeroViewSuccess(t *testing.T) {
	getter := &readerRecordingGetter{entity: credentials.SSHCredential{}}
	reader := credentials.NewCredentialReader(getter)
	got, err := reader.GetCredential(context.Background(), "zero-reader-id")
	if err != nil {
		t.Fatalf("zero entity success error = %v, want nil", err)
	}
	assertZeroCredentialView(t, got)
	if getter.calls != 1 || getter.id != "zero-reader-id" {
		t.Fatalf("getter calls/id = %d/%q, want 1/zero-reader-id", getter.calls, getter.id)
	}
}

type readerRecordingGetter struct {
	entity credentials.SSHCredential
	err    error
	calls  int
	ctx    context.Context
	id     string
}

type readerRepositoryDelegator struct {
	repo *storecredentials.Repository
	err  error
}

func (d *readerRepositoryDelegator) Get(ctx context.Context, id string) (credentials.SSHCredential, error) {
	entity, err := d.repo.Get(ctx, id)
	d.err = err
	return entity, err
}

func (g *readerRecordingGetter) Get(ctx context.Context, id string) (credentials.SSHCredential, error) {
	if g == nil {
		panic("typed-nil getter must not be called")
	}
	g.calls++
	g.ctx = ctx
	g.id = id
	if g.err != nil {
		return credentials.SSHCredential{}, g.err
	}
	return g.entity, nil
}

type readerDBSnapshot struct {
	Schema      []string
	Migrations  []string
	RowCount    int
	Credentials []string
}

func openReaderDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	return db, path
}

func requireReaderCodec(t *testing.T) credentials.SecretCodec {
	t.Helper()
	codec := credentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef"))
	if codec.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codec.Err())
	}
	return codec.Value()
}

func snapshotReaderDB(t *testing.T, db *sql.DB) readerDBSnapshot {
	t.Helper()
	snapshot := readerDBSnapshot{}
	rows, err := db.Query(`SELECT type, name, tbl_name, COALESCE(sql, '') FROM sqlite_master ORDER BY type, name`)
	if err != nil {
		t.Fatalf("snapshot sqlite_master: %v", err)
	}
	for rows.Next() {
		var typ, name, tableName, sqlText string
		if err := rows.Scan(&typ, &name, &tableName, &sqlText); err != nil {
			_ = rows.Close()
			t.Fatalf("scan sqlite_master: %v", err)
		}
		snapshot.Schema = append(snapshot.Schema, typ+"|"+name+"|"+tableName+"|"+sqlText)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("iterate sqlite_master: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close sqlite_master: %v", err)
	}

	rows, err = db.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("snapshot migrations: %v", err)
	}
	for rows.Next() {
		var version int
		var name string
		if err := rows.Scan(&version, &name); err != nil {
			_ = rows.Close()
			t.Fatalf("scan migration: %v", err)
		}
		snapshot.Migrations = append(snapshot.Migrations, strconv.Itoa(version)+"|"+name)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("iterate migrations: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close migrations: %v", err)
	}

	if err := db.QueryRow(`SELECT COUNT(*) FROM ssh_credentials`).Scan(&snapshot.RowCount); err != nil {
		t.Fatalf("snapshot credential count: %v", err)
	}
	rows, err = db.Query(`SELECT id, name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials ORDER BY id`)
	if err != nil {
		t.Fatalf("snapshot credentials: %v", err)
	}
	for rows.Next() {
		var id, name, kind, username, createdAt, updatedAt string
		var secret []byte
		if err := rows.Scan(&id, &name, &kind, &username, &secret, &createdAt, &updatedAt); err != nil {
			_ = rows.Close()
			t.Fatalf("scan credential snapshot: %v", err)
		}
		snapshot.Credentials = append(snapshot.Credentials, id+"|"+name+"|"+kind+"|"+username+"|"+string(secret)+"|"+createdAt+"|"+updatedAt)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("iterate credential snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close credential snapshot: %v", err)
	}
	return snapshot
}

func assertReaderSerializedView(t *testing.T, rec *httptest.ResponseRecorder, input credentials.SSHCredential, persisted credentials.SSHCredential) {
	t.Helper()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode serializer envelope: %v; body=%s", err, rec.Body.Bytes())
	}
	if got := sortedReaderJSONKeys(envelope); !reflect.DeepEqual(got, []string{"data", "ok", "request_id"}) {
		t.Fatalf("envelope keys = %v, want [data ok request_id]", got)
	}
	var ok bool
	if err := json.Unmarshal(envelope["ok"], &ok); err != nil || !ok {
		t.Fatalf("envelope ok = %v, decode error = %v", ok, err)
	}
	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope["data"], &data); err != nil {
		t.Fatalf("decode serializer data: %v", err)
	}
	if got := sortedReaderJSONKeys(data); !reflect.DeepEqual(got, []string{"id", "name", "type", "updated_at"}) {
		t.Fatalf("credential keys = %v, want [name type updated_at]", got)
	}
	var name, kind, updatedAt string
	if err := json.Unmarshal(data["name"], &name); err != nil {
		t.Fatalf("decode name: %v", err)
	}
	if err := json.Unmarshal(data["type"], &kind); err != nil {
		t.Fatalf("decode type: %v", err)
	}
	if err := json.Unmarshal(data["updated_at"], &updatedAt); err != nil {
		t.Fatalf("decode updated_at: %v", err)
	}
	if name != input.Name || kind != string(input.Kind) || updatedAt != persisted.UpdatedAt.Format(time.RFC3339Nano) {
		t.Fatalf("serialized data = %q/%q/%q, want %q/%q/%q", name, kind, updatedAt, input.Name, input.Kind, persisted.UpdatedAt.Format(time.RFC3339Nano))
	}
	body := rec.Body.String()
	for _, forbidden := range []string{
		`"username"`, `"encrypted_secret"`, `"secret"`, `"created_at"`,
		input.Username, string(input.EncryptedSecret), input.CreatedAt.Format(time.RFC3339Nano),
	} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("serialized view contains forbidden field/value %q: %s", forbidden, body)
		}
	}
}

func sortedReaderJSONKeys(values map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func assertZeroCredentialView(t *testing.T, got credentials.CredentialView) {
	t.Helper()
	if !reflect.DeepEqual(got, credentials.CredentialView{}) {
		t.Fatalf("CredentialView = %#v, want zero", got)
	}
}

func assertReaderError(t *testing.T, err error, wantCode derrors.Code, wantPhase, wantID string) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "credentials.CredentialReader.GetCredential" {
		t.Fatalf("error op = %q, want credentials.CredentialReader.GetCredential", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: credentials.EventCredentialGet},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: wantID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
	}
}
