package nodes_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func TestRepositoryListReadsNodesInIDOrderAfterReopen(t *testing.T) {
	db, path := openNodeDB(t)
	credential := credentials.SSHCredential{
		ID:              "credential-list",
		Name:            "list",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-list"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credential); err != nil {
		t.Fatalf("seed credential: %v", err)
	}

	inputs := []nodes.Node{
		{ID: "node-list-zulu", Alias: "zulu", Host: "zulu.internal", SSHPort: 22, CredentialID: credential.ID},
		{ID: "node-list-alpha", Alias: "alpha", Host: "alpha.internal", SSHPort: 2222, CredentialID: credential.ID},
	}
	creator := storenodes.NewRepository(db, storecore.NewTransactor(db))
	created := make([]nodes.Node, 0, len(inputs))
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
	reopened, err := openReopenedNodeDB(path)
	if err != nil {
		t.Fatalf("reopen DB error = %v", err)
	}
	defer reopened.Close()

	got, err := storenodes.NewRepository(reopened, nil).List(context.Background(), nodes.NodeFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	want := []nodes.Node{created[1], created[0]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, want %#v", got, want)
	}
	if got == nil {
		t.Fatal("List() returned nil slice for non-empty table")
	}
}

func TestRepositoryListReturnsNonNilEmptySlice(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()

	got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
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

func TestRepositoryListPreservesCancellationCause(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := storenodes.NewRepository(db, nil).List(ctx, nodes.NodeFilter{})
	assertNodeListError(t, err, storenodes.CodeNodeRepoListFailed, "context", context.Canceled)
	if got != nil {
		t.Fatalf("canceled List() slice = %#v, want nil", got)
	}
}

func TestRepositoryListRejectsNilContextAndDependencies(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()

	got, err := storenodes.NewRepository(db, nil).List(nil, nodes.NodeFilter{})
	assertNodeListError(t, err, derrors.CodeInvalid, "context", nil)
	if got != nil {
		t.Fatalf("nil-context List() slice = %#v, want nil", got)
	}

	var nilRepo *storenodes.Repository
	got, err = nilRepo.List(context.Background(), nodes.NodeFilter{})
	assertNodeListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if got != nil {
		t.Fatalf("nil-receiver List() slice = %#v, want nil", got)
	}

	var nilDB *sql.DB
	got, err = storenodes.NewRepository(nilDB, nil).List(context.Background(), nodes.NodeFilter{})
	assertNodeListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if got != nil {
		t.Fatalf("nil-DB List() slice = %#v, want nil", got)
	}
}

func TestRepositoryListPreservesClosedDatabaseCause(t *testing.T) {
	db, _ := openNodeDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close DB: %v", err)
	}

	got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
	assertNodeListError(t, err, storenodes.CodeNodeRepoListFailed, "query", nil)
	if got != nil {
		t.Fatalf("closed DB List() slice = %#v, want nil", got)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("closed DB error = %v, want concrete wrapped cause", err)
	}
	if !strings.Contains(domainErr.Err.Error(), "sql: database is closed") {
		t.Fatalf("closed DB cause = %q, want database-closed cause", domainErr.Err)
	}
}

func TestRepositoryListScanFailureReturnsNoPartialRows(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	credential := seedNodeListCredential(t, db, "credential-scan")
	createNodeListRows(t, db, credential.ID, "node-list-scan-a", "node-list-scan-z")

	if _, err := db.Exec("ALTER TABLE nodes RENAME TO nodes_rows"); err != nil {
		t.Fatalf("scan failure fixture rename: %v", err)
	}
	if _, err := db.Exec(`
CREATE VIEW nodes AS
SELECT id,
       CASE WHEN id = 'node-list-scan-z' THEN NULL ELSE alias END AS alias,
       host, ssh_port, credential_id, created_at, updated_at
FROM nodes_rows`); err != nil {
		t.Fatalf("scan failure fixture view: %v", err)
	}

	got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
	assertNodeListError(t, err, storenodes.CodeNodeRepoListFailed, "scan", nil)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil {
		t.Fatalf("scan error = %v, want concrete wrapped cause", err)
	}
	if !strings.Contains(domainErr.Err.Error(), "converting NULL to string is unsupported") {
		t.Fatalf("scan cause = %q, want conversion diagnostic", domainErr.Err)
	}
	if got != nil {
		t.Fatalf("scan failure List() slice = %#v, want nil/no partial rows", got)
	}
}

func TestRepositoryListTimestampFailuresPreserveCauseAndNoPartialRows(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column string
		phase  string
	}{
		{name: "created", column: "created_at", phase: "parse_created_at"},
		{name: "updated", column: "updated_at", phase: "parse_updated_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openNodeDB(t)
			defer db.Close()
			credential := seedNodeListCredential(t, db, "credential-parse-"+tc.name)
			createNodeListRows(t, db, credential.ID, "node-list-parse-a", "node-list-parse-z")
			if _, err := db.Exec("UPDATE nodes SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", "node-list-parse-z"); err != nil {
				t.Fatalf("timestamp fixture update: %v", err)
			}

			got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
			assertNodeListError(t, err, storenodes.CodeNodeRepoListFailed, tc.phase, nil)
			var parseErr *time.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
			}
			if got != nil {
				t.Fatalf("timestamp failure List() slice = %#v, want nil/no partial rows", got)
			}
		})
	}
}

func TestRepositoryListDoesNotUseTransactionOrDatabaseLifecycle(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	credential := seedNodeListCredential(t, db, "credential-read-only")
	createNodeListRows(t, db, credential.ID, "node-list-read-only")
	before := snapshotNodeListDB(t, db)

	got, err := storenodes.NewRepository(db, &panicNodeListTxRunner{}).List(context.Background(), nodes.NodeFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "node-list-read-only" {
		t.Fatalf("List() = %#v, want one read-only node", got)
	}
	after := snapshotNodeListDB(t, db)
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("List() changed database snapshot:\nbefore=%#v\nafter=%#v", before, after)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM nodes").Scan(&count); err != nil {
		t.Fatalf("query DB after List(): %v", err)
	}
	if count != 1 {
		t.Fatalf("node rows after List() = %d, want 1", count)
	}
}

func TestRepositoryListNormalizesRFC3339NanoTimestampsToUTC(t *testing.T) {
	db, _ := openNodeDB(t)
	defer db.Close()
	credential := seedNodeListCredential(t, db, "credential-offset")
	createNodeListRows(t, db, credential.ID, "node-list-offset")
	const (
		createdRaw = "2026-08-11T10:11:12.123456789+08:00"
		updatedRaw = "2026-08-11T10:11:13.987654321+08:00"
	)
	if _, err := db.Exec("UPDATE nodes SET created_at = ?, updated_at = ? WHERE id = ?", createdRaw, updatedRaw, "node-list-offset"); err != nil {
		t.Fatalf("timestamp fixture update: %v", err)
	}

	got, err := storenodes.NewRepository(db, nil).List(context.Background(), nodes.NodeFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("List() length = %d, want 1", len(got))
	}
	wantCreated, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		t.Fatalf("parse expected created timestamp: %v", err)
	}
	wantUpdated, err := time.Parse(time.RFC3339Nano, updatedRaw)
	if err != nil {
		t.Fatalf("parse expected updated timestamp: %v", err)
	}
	if got[0].CreatedAt.Location() != time.UTC || got[0].UpdatedAt.Location() != time.UTC {
		t.Fatalf("timestamp locations = (%v, %v), want UTC", got[0].CreatedAt.Location(), got[0].UpdatedAt.Location())
	}
	if !got[0].CreatedAt.Equal(wantCreated) || !got[0].UpdatedAt.Equal(wantUpdated) {
		t.Fatalf("timestamps = (%s, %s), want (%s, %s)", got[0].CreatedAt, got[0].UpdatedAt, wantCreated.UTC(), wantUpdated.UTC())
	}
}

func openReopenedNodeDB(path string) (*sql.DB, error) {
	return app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
}

func seedNodeListCredential(t *testing.T, db *sql.DB, id string) credentials.SSHCredential {
	t.Helper()
	credential := credentials.SSHCredential{
		ID:              id,
		Name:            id,
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-" + id),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credential); err != nil {
		t.Fatalf("seed credential %q: %v", id, err)
	}
	return credential
}

func createNodeListRows(t *testing.T, db *sql.DB, credentialID string, ids ...string) {
	t.Helper()
	creator := storenodes.NewRepository(db, storecore.NewTransactor(db))
	for _, id := range ids {
		if _, err := creator.Create(context.Background(), nodes.Node{
			ID:           id,
			Alias:        id,
			Host:         id + ".internal",
			SSHPort:      22,
			CredentialID: credentialID,
		}); err != nil {
			t.Fatalf("Create(%q) error = %v", id, err)
		}
	}
}

type panicNodeListTxRunner struct{}

func (*panicNodeListTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("List must not call TxRunner")
}

type nodeListDBSnapshot struct {
	Schema     []string
	Migrations []string
	Nodes      []string
}

func snapshotNodeListDB(t *testing.T, db *sql.DB) nodeListDBSnapshot {
	t.Helper()
	snapshot := nodeListDBSnapshot{}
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

	rows, err = db.Query(`SELECT quote(id), quote(alias), quote(host), ssh_port, quote(credential_id), quote(created_at), quote(updated_at) FROM nodes ORDER BY id`)
	if err != nil {
		t.Fatalf("snapshot nodes: %v", err)
	}
	for rows.Next() {
		var id, alias, host, credentialID, createdAt, updatedAt string
		var sshPort int
		if err := rows.Scan(&id, &alias, &host, &sshPort, &credentialID, &createdAt, &updatedAt); err != nil {
			rows.Close()
			t.Fatalf("scan node snapshot: %v", err)
		}
		snapshot.Nodes = append(snapshot.Nodes, fmt.Sprintf("%s|%s|%s|%d|%s|%s|%s", id, alias, host, sshPort, credentialID, createdAt, updatedAt))
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterate node snapshot: %v", err)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close node snapshot: %v", err)
	}
	return snapshot
}

func assertNodeListError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, cause error) {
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
	if domainErr.Op != "storenodes.Repository.List" {
		t.Fatalf("domain op = %q, want storenodes.Repository.List", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storenodes.EventNodeRepoList},
		{Key: "phase", Value: wantPhase},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}
