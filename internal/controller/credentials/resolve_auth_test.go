package credentials_test

import (
	"bytes"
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
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestAuthResolverRealPersistenceReturnsExactExclusiveFreshMaterial(t *testing.T) {
	ctx := context.Background()
	db, path := openResolverDB(t, ctx)
	codec := requireResultOK(t, credentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef")))
	repo := storecredentials.NewRepository(db, storecore.NewTransactor(db))

	cases := []struct {
		id       string
		name     string
		kind     credentials.CredentialKind
		username string
		plain    []byte
	}{
		{
			id:       "resolver-password",
			name:     "root-password",
			kind:     credentials.CredentialKindPassword,
			username: "root",
			plain:    []byte("password-secret-for-resolver"),
		},
		{
			id:       "resolver-private-key",
			name:     "deploy-key",
			kind:     credentials.CredentialKindPrivateKey,
			username: "deploy",
			plain:    []byte("private-key-secret-for-resolver"),
		},
	}
	for _, tc := range cases {
		encoded := requireResultOK(t, codec.Encode(tc.plain))
		if _, err := repo.Create(ctx, credentials.SSHCredential{
			ID:              tc.id,
			Name:            tc.name,
			Kind:            tc.kind,
			Username:        tc.username,
			EncryptedSecret: encoded,
		}); err != nil {
			t.Fatalf("Create(%q) error = %v", tc.id, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial database: %v", err)
	}

	reopened, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen database: %v", err)
	}
	defer reopened.Close()

	before := snapshotResolverDB(t, reopened)
	resolver := credentials.NewAuthResolver(storecredentials.NewRepository(reopened, nil), codec)
	for _, tc := range cases {
		t.Run(string(tc.kind), func(t *testing.T) {
			ref := credentials.CredentialRef{ID: tc.id}
			first, err := resolver.ResolveAuth(ctx, ref)
			if err != nil {
				t.Fatalf("ResolveAuth(%q) error = %v", tc.id, err)
			}
			assertAuthMaterial(t, first, tc.username, tc.kind, tc.plain)

			if tc.kind == credentials.CredentialKindPassword {
				first.Password[0] ^= 1
			} else {
				first.PrivateKey[0] ^= 1
			}
			second, err := resolver.ResolveAuth(ctx, ref)
			if err != nil {
				t.Fatalf("repeated ResolveAuth(%q) error = %v", tc.id, err)
			}
			assertAuthMaterial(t, second, tc.username, tc.kind, tc.plain)
			if tc.kind == credentials.CredentialKindPassword && &second.Password[0] == &first.Password[0] {
				t.Fatal("repeated password material shares backing array")
			}
			if tc.kind == credentials.CredentialKindPrivateKey && &second.PrivateKey[0] == &first.PrivateKey[0] {
				t.Fatal("repeated private-key material shares backing array")
			}
		})
	}

	after := snapshotResolverDB(t, reopened)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("ResolveAuth changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}

	stored := make([]byte, 0)
	if err := reopened.QueryRow(`SELECT encrypted_secret FROM ssh_credentials WHERE id = ?`, cases[0].id).Scan(&stored); err != nil {
		t.Fatalf("read persisted ciphertext: %v", err)
	}
	decoded := requireResultOK(t, codec.Decode(stored))
	if !bytes.Equal(decoded, cases[0].plain) {
		t.Fatalf("persisted ciphertext changed after material mutation: got %q, want %q", decoded, cases[0].plain)
	}
}

func TestAuthResolverValidatesInputDependenciesAndPersistedMaterial(t *testing.T) {
	ctx := context.Background()
	codec := requireResultOK(t, credentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef")))
	encoded := requireResultOK(t, codec.Encode([]byte("resolver-secret")))
	getter := &recordingGetter{entity: credentials.SSHCredential{
		ID:              "credential-id",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: encoded,
	}}
	resolver := credentials.NewAuthResolver(getter, codec)

	for _, tc := range []struct {
		name  string
		ctx   context.Context
		ref   credentials.CredentialRef
		code  derrors.Code
		phase string
	}{
		{name: "nil_context", ctx: nil, ref: credentials.CredentialRef{ID: "credential-id"}, code: derrors.CodeInvalid, phase: "context"},
		{name: "empty_ref", ctx: ctx, ref: credentials.CredentialRef{}, code: derrors.CodeInvalid, phase: "credential_ref"},
		{name: "blank_ref", ctx: ctx, ref: credentials.CredentialRef{ID: " \t"}, code: derrors.CodeInvalid, phase: "credential_ref"},
		{name: "leading_space_ref", ctx: ctx, ref: credentials.CredentialRef{ID: " credential-id"}, code: derrors.CodeInvalid, phase: "credential_ref"},
		{name: "trailing_space_ref", ctx: ctx, ref: credentials.CredentialRef{ID: "credential-id "}, code: derrors.CodeInvalid, phase: "credential_ref"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := resolver.ResolveAuth(tc.ctx, tc.ref)
			assertZeroAuthMaterial(t, got)
			assertResolverError(t, err, tc.code, tc.phase, tc.ref.ID)
			if getter.calls != 0 {
				t.Fatalf("getter calls = %d, want 0 for precondition failure", getter.calls)
			}
		})
	}

	var typedNil *recordingGetter
	for _, tc := range []struct {
		name     string
		resolver *credentials.AuthResolver
	}{
		{name: "nil_resolver", resolver: nil},
		{name: "typed_nil_getter", resolver: credentials.NewAuthResolver(typedNil, codec)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.resolver.ResolveAuth(ctx, credentials.CredentialRef{ID: "credential-id"})
			assertZeroAuthMaterial(t, got)
			assertResolverError(t, err, derrors.CodeUnavailable, "dependencies", "credential-id")
		})
	}

	for _, tc := range []struct {
		name     string
		username string
		kind     credentials.CredentialKind
		phase    string
	}{
		{name: "empty_username", username: "", kind: credentials.CredentialKindPassword, phase: "username"},
		{name: "trimmed_username", username: " root ", kind: credentials.CredentialKindPassword, phase: "username"},
		{name: "invalid_kind", username: "root", kind: "token", phase: "credential_kind"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalidGetter := &recordingGetter{entity: credentials.SSHCredential{
				ID:              "credential-id",
				Kind:            tc.kind,
				Username:        tc.username,
				EncryptedSecret: []byte("not-a-valid-codec-input"),
			}}
			invalidResolver := credentials.NewAuthResolver(invalidGetter, credentials.SecretCodec{})
			got, err := invalidResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: "credential-id"})
			assertZeroAuthMaterial(t, got)
			assertResolverError(t, err, credentials.CodeAuthMaterialInvalid, tc.phase, "credential-id")
			if invalidGetter.calls != 1 {
				t.Fatalf("getter calls = %d, want 1", invalidGetter.calls)
			}
		})
	}
}

func TestAuthResolverPassesThroughGetterAndDecodeErrorsWithoutSecrets(t *testing.T) {
	ctx := context.Background()
	ref := credentials.CredentialRef{ID: "credential-id"}
	getterCause := errors.New("repository cause")
	getter := &recordingGetter{err: getterCause}
	resolver := credentials.NewAuthResolver(getter, credentials.SecretCodec{})
	got, err := resolver.ResolveAuth(ctx, ref)
	assertZeroAuthMaterial(t, got)
	if err != getterCause {
		t.Fatalf("getter error = %p, want exact cause %p", err, getterCause)
	}

	codec := requireResultOK(t, credentials.NewSecretCodec([]byte("0123456789abcdef0123456789abcdef")))
	encoded := requireResultOK(t, codec.Encode([]byte("secret-that-must-not-appear-in-errors")))
	decodeGetter := &recordingGetter{entity: credentials.SSHCredential{
		ID:              ref.ID,
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: encoded,
	}}
	zeroCodecResolver := credentials.NewAuthResolver(decodeGetter, credentials.SecretCodec{})
	got, err = zeroCodecResolver.ResolveAuth(ctx, ref)
	assertZeroAuthMaterial(t, got)
	assertDomainCode(t, err, credentials.CodeSecretCodecInvalidKey)
	assertDomainErrorHasOperation(t, err, "SecretCodec.Decode")
	if !strings.Contains(err.Error(), "SecretCodec.Decode") {
		t.Fatalf("decode error = %v, want codec operation", err)
	}
	for _, secret := range [][]byte{encoded, []byte("secret-that-must-not-appear-in-errors"), []byte("root")} {
		if strings.Contains(err.Error(), string(secret)) {
			t.Fatalf("decode error leaks secret %q: %v", secret, err)
		}
	}

	tampered := append([]byte(nil), encoded...)
	tampered[len(tampered)-1] ^= 1
	tamperedGetter := &recordingGetter{entity: decodeGetter.entity}
	tamperedGetter.entity.EncryptedSecret = tampered
	tamperedResolver := credentials.NewAuthResolver(tamperedGetter, codec)
	got, err = tamperedResolver.ResolveAuth(ctx, ref)
	assertZeroAuthMaterial(t, got)
	assertDomainCode(t, err, credentials.CodeSecretDecode)
	assertDomainErrorHasOperation(t, err, "SecretCodec.Decode")
	tamperedErr := err

	wrongKey := requireResultOK(t, credentials.NewSecretCodec([]byte("abcdef0123456789abcdef0123456789")))
	wrongKeyResolver := credentials.NewAuthResolver(
		&recordingGetter{entity: decodeGetter.entity},
		wrongKey,
	)
	got, err = wrongKeyResolver.ResolveAuth(ctx, ref)
	assertZeroAuthMaterial(t, got)
	assertDomainCode(t, err, credentials.CodeSecretDecode)
	assertDomainErrorHasOperation(t, err, "SecretCodec.Decode")
	if err.Error() != tamperedErr.Error() {
		t.Fatalf("wrong-key and tamper errors differ: wrong-key=%q tamper=%q", err, tamperedErr)
	}

	malformedGetter := &recordingGetter{entity: decodeGetter.entity}
	malformedGetter.entity.EncryptedSecret = encoded[:1]
	malformedResolver := credentials.NewAuthResolver(malformedGetter, codec)
	got, err = malformedResolver.ResolveAuth(ctx, ref)
	assertZeroAuthMaterial(t, got)
	assertDomainCode(t, err, credentials.CodeSecretDecode)
	assertDomainErrorHasOperation(t, err, "SecretCodec.Decode")
}

type recordingGetter struct {
	entity credentials.SSHCredential
	err    error
	calls  int
	ids    []string
}

func (g *recordingGetter) Get(_ context.Context, id string) (credentials.SSHCredential, error) {
	g.calls++
	g.ids = append(g.ids, id)
	if g.err != nil {
		return credentials.SSHCredential{}, g.err
	}
	return cloneSSHCredential(g.entity), nil
}

func openResolverDB(t *testing.T, ctx context.Context) (*sql.DB, string) {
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

type resolverDBSnapshot struct {
	Schema []string
	Rows   []resolverRow
}

type resolverRow struct {
	ID, Name, Kind, Username string
	Secret                   []byte
	CreatedAt, UpdatedAt     string
}

func snapshotResolverDB(t *testing.T, db *sql.DB) resolverDBSnapshot {
	t.Helper()
	snapshot := resolverDBSnapshot{}
	rows, err := db.Query(`SELECT type || ':' || name || ':' || COALESCE(sql, '') FROM sqlite_master WHERE type IN ('table', 'index') ORDER BY type, name`)
	if err != nil {
		t.Fatalf("snapshot schema: %v", err)
	}
	for rows.Next() {
		var definition string
		if err := rows.Scan(&definition); err != nil {
			_ = rows.Close()
			t.Fatalf("scan schema snapshot: %v", err)
		}
		snapshot.Schema = append(snapshot.Schema, definition)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("read schema snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close schema snapshot: %v", err)
	}

	rows, err = db.Query(`SELECT id, name, kind, username, encrypted_secret, created_at, updated_at FROM ssh_credentials ORDER BY id`)
	if err != nil {
		t.Fatalf("snapshot credential rows: %v", err)
	}
	for rows.Next() {
		var row resolverRow
		if err := rows.Scan(&row.ID, &row.Name, &row.Kind, &row.Username, &row.Secret, &row.CreatedAt, &row.UpdatedAt); err != nil {
			_ = rows.Close()
			t.Fatalf("scan credential snapshot: %v", err)
		}
		row.Secret = append([]byte(nil), row.Secret...)
		snapshot.Rows = append(snapshot.Rows, row)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatalf("read credential snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close credential snapshot: %v", err)
	}
	return snapshot
}

func assertAuthMaterial(t *testing.T, got credentials.AuthMaterial, username string, kind credentials.CredentialKind, plain []byte) {
	t.Helper()
	if got.Username != username {
		t.Fatalf("AuthMaterial.Username = %q, want %q", got.Username, username)
	}
	if kind == credentials.CredentialKindPassword {
		if !bytes.Equal(got.Password, plain) || got.Password == nil || got.PrivateKey != nil {
			t.Fatalf("password AuthMaterial = %#v, want exact password only", got)
		}
		return
	}
	if !bytes.Equal(got.PrivateKey, plain) || got.PrivateKey == nil || got.Password != nil {
		t.Fatalf("private-key AuthMaterial = %#v, want exact private key only", got)
	}
}

func assertZeroAuthMaterial(t *testing.T, got credentials.AuthMaterial) {
	t.Helper()
	if !reflect.DeepEqual(got, credentials.AuthMaterial{}) {
		t.Fatalf("AuthMaterial = %#v, want zero material", got)
	}
}

func assertResolverError(t *testing.T, err error, wantCode derrors.Code, wantPhase, wantID string) {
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
	if domainErr.Op != "credentials.AuthResolver.ResolveAuth" {
		t.Fatalf("error op = %q, want credentials.AuthResolver.ResolveAuth", domainErr.Op)
	}
	if wantPhase == "" {
		return
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: credentials.EventCredentialAuthResolve},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: wantID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
	}
}

func cloneSSHCredential(input credentials.SSHCredential) credentials.SSHCredential {
	input.EncryptedSecret = append([]byte(nil), input.EncryptedSecret...)
	return input
}
