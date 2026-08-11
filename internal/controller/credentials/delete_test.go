package credentials_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialDeleterDeletesExactlyOnceAndReturnsReport(t *testing.T) {
	ctx := context.WithValue(context.Background(), struct{}{}, "caller")
	const credentialID = "delete-service-id"
	repository := &recordingCredentialDeleter{}
	deleter := credentials.NewCredentialDeleter(repository)

	got, err := deleter.DeleteCredential(ctx, credentialID)
	if err != nil {
		t.Fatalf("DeleteCredential() error = %v", err)
	}
	if got != (credentials.DeleteReport{ID: credentialID}) {
		t.Fatalf("DeleteCredential() = %#v, want %#v", got, credentials.DeleteReport{ID: credentialID})
	}
	if repository.calls != 1 {
		t.Fatalf("repository Delete() calls = %d, want 1", repository.calls)
	}
	if repository.ctx != ctx || repository.id != credentialID {
		t.Fatalf("repository Delete() context/ID = %p/%q, want exact %p/%q", repository.ctx, repository.id, ctx, credentialID)
	}
}

func TestCredentialDeleterMapsConflictAndPreservesRepositoryCause(t *testing.T) {
	const credentialID = "delete-service-conflict"
	cause := errors.New("repository conflict cause")
	repositoryError := derrors.New(derrors.CodeConflict, "repository credential conflict").WithWrap(cause)
	repository := &recordingCredentialDeleter{err: repositoryError}

	got, err := credentials.NewCredentialDeleter(repository).DeleteCredential(context.Background(), credentialID)
	if got != (credentials.DeleteReport{}) {
		t.Fatalf("conflict report = %#v, want zero report", got)
	}
	assertCredentialDeleteError(t, err, credentials.CodeCredentialInUse, "conflict", credentialID)
	if errors.Unwrap(err) != repositoryError {
		t.Fatalf("service conflict cause = %p, want exact repository error %p", errors.Unwrap(err), repositoryError)
	}
	if !errors.Is(err, repositoryError) || !errors.Is(err, cause) || !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("service conflict error = %v, want repository and original causes", err)
	}
	if repository.calls != 1 {
		t.Fatalf("repository Delete() calls = %d, want 1", repository.calls)
	}
}

func TestCredentialDeleterPassesThroughNonConflictRepositoryErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{name: "not found", err: derrors.New(derrors.CodeNotFound, "missing credential")},
		{name: "unavailable", err: derrors.New(derrors.CodeUnavailable, "repository unavailable")},
		{name: "plain failure", err: errors.New("repository failure")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const credentialID = "delete-service-passthrough"
			repository := &recordingCredentialDeleter{err: tc.err}
			got, err := credentials.NewCredentialDeleter(repository).DeleteCredential(context.Background(), credentialID)
			if got != (credentials.DeleteReport{}) {
				t.Fatalf("failure report = %#v, want zero report", got)
			}
			if err != tc.err {
				t.Fatalf("repository error = %p (%v), want exact %p (%v)", err, err, tc.err, tc.err)
			}
			if repository.calls != 1 {
				t.Fatalf("repository Delete() calls = %d, want 1", repository.calls)
			}
		})
	}
}

func TestCredentialDeleterValidatesBeforeRepositoryAndDependencies(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name  string
		ctx   context.Context
		id    string
		phase string
	}{
		{name: "nil context", ctx: nil, id: "valid-delete-id", phase: "context"},
		{name: "empty ID", ctx: ctx, id: "", phase: "credential_id"},
		{name: "blank ID", ctx: ctx, id: " \t", phase: "credential_id"},
		{name: "leading whitespace ID", ctx: ctx, id: " delete-id", phase: "credential_id"},
		{name: "trailing whitespace ID", ctx: ctx, id: "delete-id ", phase: "credential_id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository := &recordingCredentialDeleter{}
			got, err := credentials.NewCredentialDeleter(repository).DeleteCredential(tc.ctx, tc.id)
			if got != (credentials.DeleteReport{}) || err == nil {
				t.Fatalf("invalid result = %#v, %v; want zero report and error", got, err)
			}
			assertCredentialDeleteError(t, err, derrors.CodeInvalid, tc.phase, tc.id)
			if repository.calls != 0 {
				t.Fatalf("invalid repository Delete() calls = %d, want 0", repository.calls)
			}
		})
	}

	var typedNil *recordingCredentialDeleter
	for _, tc := range []struct {
		name    string
		deleter *credentials.CredentialDeleter
	}{
		{name: "nil receiver", deleter: nil},
		{name: "nil dependency", deleter: credentials.NewCredentialDeleter(nil)},
		{name: "typed nil dependency", deleter: credentials.NewCredentialDeleter(typedNil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.deleter.DeleteCredential(ctx, "dependency-delete-id")
			if got != (credentials.DeleteReport{}) || err == nil {
				t.Fatalf("dependency result = %#v, %v; want zero report and error", got, err)
			}
			assertCredentialDeleteError(t, err, derrors.CodeUnavailable, "dependencies", "dependency-delete-id")
		})
	}
}

func TestCredentialDeleterUsesRealMigrationsAndRepositoryDelete(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}

	repository := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	deleter := credentials.NewCredentialDeleter(repository)
	const deletedID = "delete-service-real"
	if _, err := repository.Create(ctx, credentials.SSHCredential{
		ID:              deletedID,
		Name:            "delete-service-real-name",
		Kind:            credentials.CredentialKindPassword,
		Username:        "delete-service-real-user",
		EncryptedSecret: []byte("delete-service-real-ciphertext"),
	}); err != nil {
		t.Fatalf("Repository.Create() error = %v", err)
	}

	got, err := deleter.DeleteCredential(ctx, deletedID)
	if err != nil {
		t.Fatalf("real DeleteCredential() error = %v", err)
	}
	if got != (credentials.DeleteReport{ID: deletedID}) {
		t.Fatalf("real DeleteCredential() = %#v, want %#v", got, credentials.DeleteReport{ID: deletedID})
	}
	var deletedCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, deletedID).Scan(&deletedCount); err != nil {
		t.Fatalf("observe deleted credential: %v", err)
	}
	if deletedCount != 0 {
		t.Fatalf("deleted credential count = %d, want 0", deletedCount)
	}

	const referencedID = "delete-service-real-referenced"
	if _, err := repository.Create(ctx, credentials.SSHCredential{
		ID:              referencedID,
		Name:            "delete-service-referenced-name",
		Kind:            credentials.CredentialKindPassword,
		Username:        "delete-service-referenced-user",
		EncryptedSecret: []byte("delete-service-referenced-ciphertext"),
	}); err != nil {
		t.Fatalf("Repository.Create(referenced) error = %v", err)
	}
	if _, err := db.ExecContext(ctx, `
INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		"delete-service-real-node",
		"delete-service-real-node-alias",
		"127.0.0.1",
		22,
		referencedID,
		"2026-08-11T00:00:00Z",
		"2026-08-11T00:00:00Z",
	); err != nil {
		t.Fatalf("insert referencing node: %v", err)
	}

	got, err = deleter.DeleteCredential(ctx, referencedID)
	if got != (credentials.DeleteReport{}) || err == nil {
		t.Fatalf("referenced DeleteCredential() = %#v, %v; want zero report and error", got, err)
	}
	assertCredentialDeleteError(t, err, credentials.CodeCredentialInUse, "conflict", referencedID)
	repositoryConflict := errors.Unwrap(err)
	if code, ok := derrors.CodeOf(repositoryConflict); !ok || code != derrors.CodeConflict {
		t.Fatalf("unwrapped repository error = %v, code=%q, ok=%t; want repository conflict", repositoryConflict, code, ok)
	}
	var remainingCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ssh_credentials WHERE id = ?`, referencedID).Scan(&remainingCount); err != nil {
		t.Fatalf("observe referenced credential after conflict: %v", err)
	}
	if remainingCount != 1 {
		t.Fatalf("referenced credential count after conflict = %d, want 1", remainingCount)
	}
}

func assertCredentialDeleteError(t *testing.T, err error, wantCode derrors.Code, wantPhase, credentialID string) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want domain error")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q", domainErr.Code, wantCode)
	}
	const operationCredentialDelete = "credentials.CredentialDeleter.DeleteCredential"
	if domainErr.Op != operationCredentialDelete {
		t.Fatalf("error op = %q, want %q", domainErr.Op, operationCredentialDelete)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: credentials.EventCredentialDelete},
		{Key: "phase", Value: wantPhase},
		{Key: "credential_id", Value: credentialID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
	}
}

type recordingCredentialDeleter struct {
	err   error
	calls int
	ctx   context.Context
	id    string
}

func (r *recordingCredentialDeleter) Delete(ctx context.Context, credentialID string) error {
	if r == nil {
		panic("typed-nil deleter must not be called")
	}
	r.calls++
	r.ctx = ctx
	r.id = credentialID
	return r.err
}

var _ credentials.CredentialDeleterRepository = (*recordingCredentialDeleter)(nil)
var _ credentials.CredentialDeleterRepository = (*storecredentials.Repository)(nil)
