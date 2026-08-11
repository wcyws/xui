package nodes_test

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
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
)

func TestRepositoryCreatePersistsNodeWithOneUTCTimestamp(t *testing.T) {
	db, path := openNodeDB(t)
	credential := credentials.SSHCredential{
		ID:              "credential-1",
		Name:            "primary",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credential); err != nil {
		t.Fatalf("seed credential: %v", err)
	}

	input := nodes.Node{
		ID:           "node-1",
		Alias:        "primary-node",
		Host:         "example.internal",
		SSHPort:      22,
		CredentialID: credential.ID,
		CreatedAt:    time.Unix(7, 8),
		UpdatedAt:    time.Unix(9, 10),
	}
	inputBefore := input
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	created, err := storenodes.NewRepository(db, runner).Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	if !reflect.DeepEqual(input, inputBefore) {
		t.Fatalf("Create() mutated input: got %#v want %#v", input, inputBefore)
	}
	if created.ID != input.ID || created.Alias != input.Alias || created.Host != input.Host || created.SSHPort != input.SSHPort || created.CredentialID != input.CredentialID {
		t.Fatalf("created node = %#v, want input fields", created)
	}
	if !created.CreatedAt.Equal(created.UpdatedAt) || created.CreatedAt.Location() != time.UTC {
		t.Fatalf("created timestamps = (%s, %s), want same UTC instant", created.CreatedAt, created.UpdatedAt)
	}
	if !created.CreatedAt.After(input.UpdatedAt) {
		t.Fatalf("created timestamp = %s, want repository-owned timestamp", created.CreatedAt)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("reopen DB: %v", err)
	}
	defer reopened.Close()

	var got nodes.Node
	var createdAt, updatedAt string
	if err := reopened.QueryRow(`
SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at
FROM nodes WHERE id = ?`, input.ID).Scan(
		&got.ID, &got.Alias, &got.Host, &got.SSHPort, &got.CredentialID, &createdAt, &updatedAt,
	); err != nil {
		t.Fatalf("observe persisted node: %v", err)
	}
	if got.ID != input.ID || got.Alias != input.Alias || got.Host != input.Host || got.SSHPort != input.SSHPort || got.CredentialID != input.CredentialID {
		t.Fatalf("persisted node = %#v, want input fields", got)
	}
	if createdAt != updatedAt {
		t.Fatalf("persisted timestamps = (%q, %q), want exact equality", createdAt, updatedAt)
	}
	parsed, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		t.Fatalf("parse persisted timestamp %q: %v", createdAt, err)
	}
	if parsed.Location() != time.UTC || !parsed.Equal(created.CreatedAt) {
		t.Fatalf("persisted timestamp = %s, want returned UTC timestamp %s", parsed, created.CreatedAt)
	}
}

func TestRepositoryCreateTreatsUnreadableForeignKeysAsUnavailable(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	input := nodes.Node{
		ID:           "node-unreadable-fk",
		Alias:        "node",
		Host:         "example.internal",
		SSHPort:      22,
		CredentialID: "credential-1",
	}
	runner := &closedTransactionRunner{db: db}
	created, err := storenodes.NewRepository(db, runner).Create(context.Background(), input)
	if !reflect.DeepEqual(created, nodes.Node{}) {
		t.Fatalf("Create() result = %#v, want zero node", created)
	}
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("Create() error = %v, want unavailable", err)
	}
	if !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("Create() error = %v, want sql.ErrTxDone cause", err)
	}
	assertPhase(t, err, "foreign_keys")
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
}

type countingRunner struct {
	runner *storecore.Transactor
	calls  int
}

func (r *countingRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	return r.runner.WithTx(ctx, fn)
}

type closedTransactionRunner struct {
	db    *sql.DB
	calls int
}

func (r *closedTransactionRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := tx.Rollback(); err != nil {
		return err
	}
	return fn(tx)
}

func openNodeDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "controller.db")
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	migrations := append(credentialmigrations.Definitions(), nodemigrations.Definitions()...)
	if _, err := storecore.NewMigrator(db, migrations).Migrate(context.Background()); err != nil {
		_ = db.Close()
		t.Fatalf("Migrate() error = %v", err)
	}
	return db, path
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
