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

func TestRepositoryCreateReturnsCredentialNotFoundWithoutNode(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	input := nodes.Node{
		ID:           "node-missing-credential",
		Alias:        "node",
		Host:         "example.internal",
		SSHPort:      22,
		CredentialID: "credential-missing",
	}
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	created, err := storenodes.NewRepository(db, runner).Create(context.Background(), input)
	if !reflect.DeepEqual(created, nodes.Node{}) {
		t.Fatalf("Create() result = %#v, want zero node", created)
	}
	if !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("Create() error = %v, want not-found with sql.ErrNoRows cause", err)
	}
	assertPhase(t, err, "credential_lookup")
	if runner.calls != 1 {
		t.Fatalf("WithTx calls = %d, want 1", runner.calls)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM nodes WHERE id = ?`, input.ID).Scan(&count); err != nil {
		t.Fatalf("observe missing-credential node: %v", err)
	}
	if count != 0 {
		t.Fatalf("missing-credential node count = %d, want 0", count)
	}
}

func TestRepositoryCreateDuplicateDoesNotOverwriteAndReturnsConflict(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	credential := credentials.SSHCredential{
		ID:              "credential-duplicate",
		Name:            "primary",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credential); err != nil {
		t.Fatalf("seed credential: %v", err)
	}
	first := nodes.Node{
		ID:           "node-duplicate",
		Alias:        "old-alias",
		Host:         "old.internal",
		SSHPort:      22,
		CredentialID: credential.ID,
	}
	if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), first); err != nil {
		t.Fatalf("first Create() error = %v", err)
	}

	second := first
	second.Alias = "new-alias"
	second.Host = "new.internal"
	second.SSHPort = 2222
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	created, err := storenodes.NewRepository(db, runner).Create(context.Background(), second)
	if !reflect.DeepEqual(created, nodes.Node{}) {
		t.Fatalf("duplicate Create() result = %#v, want zero node", created)
	}
	if !errors.Is(err, derrors.ErrConflict) {
		t.Fatalf("duplicate Create() error = %v, want conflict", err)
	}
	assertPhase(t, err, "insert")
	if runner.calls != 1 {
		t.Fatalf("duplicate WithTx calls = %d, want 1", runner.calls)
	}
	var alias, host string
	var port int
	if err := db.QueryRow(`SELECT alias, host, ssh_port FROM nodes WHERE id = ?`, first.ID).Scan(&alias, &host, &port); err != nil {
		t.Fatalf("observe duplicate node: %v", err)
	}
	if alias != first.Alias || host != first.Host || port != first.SSHPort {
		t.Fatalf("duplicate node = (%q, %q, %d), want original (%q, %q, %d)", alias, host, port, first.Alias, first.Host, first.SSHPort)
	}
}

func TestRepositoryCreatePreservesTransactionFailurePhasesAndCauses(t *testing.T) {
	cases := []struct {
		name      string
		mode      string
		cause     error
		wantPhase string
		wantCause bool
	}{
		{name: "begin", mode: "begin", cause: errors.New("forced begin failure"), wantPhase: "begin", wantCause: true},
		{name: "insert", mode: "insert", wantPhase: "insert"},
		{name: "commit", mode: "commit", cause: errors.New("forced commit failure"), wantPhase: "commit", wantCause: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openNodeDB(t)
			defer db.Close()
			credential := credentials.SSHCredential{
				ID:              "credential-failure-" + tc.name,
				Name:            "primary",
				Kind:            credentials.CredentialKindPassword,
				Username:        "root",
				EncryptedSecret: []byte("opaque-ciphertext"),
			}
			if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credential); err != nil {
				t.Fatalf("seed credential: %v", err)
			}
			input := nodes.Node{
				ID:           "node-failure-" + tc.name,
				Alias:        "node",
				Host:         "example.internal",
				SSHPort:      22,
				CredentialID: credential.ID,
			}
			runner := &failureRunner{db: db, mode: tc.mode, cause: tc.cause}
			created, err := storenodes.NewRepository(db, runner).Create(context.Background(), input)
			if !reflect.DeepEqual(created, nodes.Node{}) {
				t.Fatalf("Create() result = %#v, want zero node", created)
			}
			if code, ok := derrors.CodeOf(err); !ok || code != storenodes.CodeNodeRepoCreateFailed {
				t.Fatalf("Create() error code = %q (ok=%v), want %q; err=%v", code, ok, storenodes.CodeNodeRepoCreateFailed, err)
			}
			assertPhase(t, err, tc.wantPhase)
			if tc.wantCause && !errors.Is(err, tc.cause) {
				t.Fatalf("Create() error = %v, want cause %v", err, tc.cause)
			}
			if runner.calls != 1 {
				t.Fatalf("WithTx calls = %d, want 1", runner.calls)
			}
			var count int
			if err := db.QueryRow(`SELECT COUNT(*) FROM nodes WHERE id = ?`, input.ID).Scan(&count); err != nil {
				t.Fatalf("observe failed node: %v", err)
			}
			if count != 0 {
				t.Fatalf("failed node count = %d, want 0", count)
			}
		})
	}
}

func TestRepositoryCreateRejectsInvalidInputAndDependenciesBeforeTransaction(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	valid := nodes.Node{
		ID:           "node-valid",
		Alias:        "node",
		Host:         "example.internal",
		SSHPort:      22,
		CredentialID: "credential-1",
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	typedNilRunner := (*countingRunner)(nil)
	var typedNil storenodes.TxRunner = typedNilRunner
	cases := []struct {
		name      string
		ctx       context.Context
		repo      *storenodes.Repository
		wantCode  derrors.Code
		wantPhase string
		wantCause error
	}{
		{name: "nil_context", ctx: nil, repo: storenodes.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "context"},
		{name: "canceled_context", ctx: ctx, repo: storenodes.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: storenodes.CodeNodeRepoCreateFailed, wantPhase: "context", wantCause: context.Canceled},
		{name: "invalid_id", ctx: context.Background(), repo: storenodes.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "entity"},
		{name: "invalid_port", ctx: context.Background(), repo: storenodes.NewRepository(db, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeInvalid, wantPhase: "entity"},
		{name: "nil_repository", ctx: context.Background(), repo: nil, wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_db", ctx: context.Background(), repo: storenodes.NewRepository(nil, &countingRunner{runner: storecore.NewTransactor(db)}), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "nil_runner", ctx: context.Background(), repo: storenodes.NewRepository(db, nil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
		{name: "typed_nil_runner", ctx: context.Background(), repo: storenodes.NewRepository(db, typedNil), wantCode: derrors.CodeUnavailable, wantPhase: "dependencies"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := valid
			if tc.name == "invalid_id" {
				input.ID = " node"
			}
			if tc.name == "invalid_port" {
				input.SSHPort = 65536
			}
			created, err := tc.repo.Create(tc.ctx, input)
			if !reflect.DeepEqual(created, nodes.Node{}) {
				t.Fatalf("Create() result = %#v, want zero node", created)
			}
			if code, ok := derrors.CodeOf(err); !ok || code != tc.wantCode {
				t.Fatalf("Create() error code = %q (ok=%v), want %q; err=%v", code, ok, tc.wantCode, err)
			}
			assertPhase(t, err, tc.wantPhase)
			if tc.wantCause != nil && !errors.Is(err, tc.wantCause) {
				t.Fatalf("Create() error = %v, want cause %v", err, tc.wantCause)
			}
		})
	}
}

func TestRepositoryCreateTreatsDisabledForeignKeysAsUnavailableBeforeLookup(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("DB.Conn() error = %v", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), `PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatalf("disable foreign keys: %v", err)
	}
	if _, err := conn.ExecContext(context.Background(), `DROP TABLE ssh_credentials`); err != nil {
		t.Fatalf("drop credential table: %v", err)
	}

	input := nodes.Node{
		ID:           "node-disabled-fk",
		Alias:        "node",
		Host:         "example.internal",
		SSHPort:      22,
		CredentialID: "credential-missing",
	}
	runner := &connectionRunner{conn: conn}
	created, err := storenodes.NewRepository(db, runner).Create(context.Background(), input)
	if !reflect.DeepEqual(created, nodes.Node{}) {
		t.Fatalf("Create() result = %#v, want zero node", created)
	}
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatalf("Create() error = %v, want unavailable", err)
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

type failureRunner struct {
	db    *sql.DB
	mode  string
	cause error
	calls int
}

func (r *failureRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	if r.mode == "begin" {
		return r.cause
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if r.mode == "insert" {
		if _, err := tx.ExecContext(ctx, `DROP TABLE nodes`); err != nil {
			_ = tx.Rollback()
			return err
		}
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

type connectionRunner struct {
	conn  *sql.Conn
	calls int
}

func (r *connectionRunner) WithTx(ctx context.Context, fn func(*sql.Tx) error) error {
	r.calls++
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	callbackErr := fn(tx)
	if callbackErr != nil {
		_ = tx.Rollback()
		return callbackErr
	}
	return tx.Commit()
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
