package nodes_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
)

func unusedNodeFixture(t *testing.T) (*sql.DB, *storenodes.Repository, *countingRunner) {
	t.Helper()
	db, _ := openNodeDB(t)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	credential := seedNodeListCredential(t, db, "unused-credential")
	runner := &countingRunner{runner: storecore.NewTransactor(db)}
	repo := storenodes.NewRepository(db, runner)
	for _, id := range []string{"exact/Node %2F", "surviving-node"} {
		if _, err := repo.Create(context.Background(), domainnodes.Node{ID: id, Alias: "same-alias", Host: "127.0.0.1", SSHPort: 9, CredentialID: credential.ID}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO clients VALUES ('client', 'client', '', 'uuid', 'auth', 'stat', 'time', 'time')`); err != nil {
		t.Fatal(err)
	}
	runner.calls = 0
	return db, repo, runner
}

func TestRepositoryDeleteUnusedGuardsEachActualTable(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"empty draft", `INSERT INTO node_drafts VALUES (?, 1, '{}', 'time', 'time', '')`},
		{"historical revision", `INSERT INTO node_revisions VALUES ('revision', ?, '{}', 'time')`},
		{"empty disabled binding", `INSERT INTO node_client_bindings VALUES (?, 'client', '[]', 0, 'time', 'time')`},
		{"unconfirmed trust", `INSERT INTO node_ssh_host_keys VALUES (?, 'ssh-ed25519', X'00FF02', 'fingerprint', 'time', 'time', '127.0.0.1:9', 0, 1)`},
		{"offline snapshot", `INSERT INTO node_snapshots VALUES (?, 'offline', 'time')`},
		{"zero A policy", `INSERT INTO node_quota_policies (node_id,quota_bytes,mode) VALUES (?, 0, 'sum_in_out')`},
		{"zero watermark", `INSERT INTO client_contribution_watermarks VALUES (?, 'client', 0, 0, 'source', 'time', 'time')`},
		{"completed historical task", `INSERT INTO tasks VALUES ('task', 'node.bootstrap', ?, '{}', 'succeeded', 'complete', 100, 'time', 'time')`},
		{"failed historical task", `INSERT INTO tasks VALUES ('task', 'node.bootstrap', ?, '{}', 'failed', 'failed', 100, 'time', 'time')`},
		{"unknown historical task", `INSERT INTO tasks VALUES ('task', 'node.bootstrap', ?, '{}', 'unknown', 'unknown', 100, 'time', 'time')`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, repo, runner := unusedNodeFixture(t)
			const id = "exact/Node %2F"
			if _, err := db.Exec(tc.query, id); err != nil {
				t.Fatal(err)
			}
			before, err := repo.Get(context.Background(), id)
			if err != nil {
				t.Fatal(err)
			}
			if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrConflict) {
				t.Fatalf("guard error = %v", err)
			}
			if runner.calls != 1 {
				t.Fatalf("transactions = %d", runner.calls)
			}
			after, err := repo.Get(context.Background(), id)
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("occupied Node changed: %v", err)
			}
			// Rows on a different exact ID never block an unused Node.
			if err := repo.DeleteUnused(context.Background(), "surviving-node"); err != nil {
				t.Fatal(err)
			}
			var credentials int
			if err := db.QueryRow(`SELECT count(*) FROM ssh_credentials`).Scan(&credentials); err != nil || credentials != 1 {
				t.Fatal("credential changed")
			}
		})
	}
}

func TestRepositoryDeleteUnusedAbortRollsBackAndExplicitRecovery(t *testing.T) {
	db, repo, runner := unusedNodeFixture(t)
	const id = "exact/Node %2F"
	before, err := repo.List(context.Background(), domainnodes.NodeFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER unused_abort AFTER DELETE ON nodes BEGIN
UPDATE nodes SET alias = 'partial-write'; SELECT RAISE(ABORT, 'real non-FK AFTER DELETE abort'); END`); err != nil {
		t.Fatal(err)
	}
	err = repo.DeleteUnused(context.Background(), id)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Err == nil || !strings.Contains(domainErr.Err.Error(), "real non-FK AFTER DELETE abort") {
		t.Fatalf("lost original SQL cause: %v", err)
	}
	after, err := repo.List(context.Background(), domainnodes.NodeFilter{})
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("partial DELETE/update: %v", err)
	}
	if _, err := db.Exec(`DROP TRIGGER unused_abort`); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUnused(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if runner.calls != 2 {
		t.Fatalf("transactions = %d", runner.calls)
	}
	if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrNotFound) || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing is not 404 cause: %v", err)
	}
}

func TestRepositoryDeleteUnusedInvalidDependenciesAndTransactionCauses(t *testing.T) {
	db, repo, runner := unusedNodeFixture(t)
	for _, id := range []string{"", " exact/Node %2F", "exact/Node %2F "} {
		if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrInvalid) {
			t.Fatal(err)
		}
	}
	if err := repo.DeleteUnused(nil, "id"); !errors.Is(err, derrors.ErrInvalid) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := repo.DeleteUnused(ctx, "id"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if runner.calls != 0 {
		t.Fatal("invalid input entered transaction")
	}
	var nilRepo *storenodes.Repository
	var nilRunner *countingRunner
	for _, r := range []*storenodes.Repository{nilRepo, storenodes.NewRepository(nil, runner), storenodes.NewRepository(db, nilRunner)} {
		if err := r.DeleteUnused(context.Background(), "id"); !errors.Is(err, derrors.ErrUnavailable) {
			t.Fatal(err)
		}
	}
	for _, mode := range []string{"begin", "commit", "exec"} {
		cause := errors.New("original " + mode + " cause")
		failing := &deleteFailureRunner{db: db, mode: mode, cause: cause}
		err := storenodes.NewRepository(db, failing).DeleteUnused(context.Background(), "exact/Node %2F")
		if err == nil || failing.calls != 1 {
			t.Fatalf("%s: %v", mode, err)
		}
		if mode != "exec" && !errors.Is(err, cause) {
			t.Fatalf("lost %s cause: %v", mode, err)
		}
		if _, err := repo.Get(context.Background(), "exact/Node %2F"); err != nil {
			t.Fatal("failed tx removed Node")
		}
	}
}

func TestRepositoryDeleteUnusedCompleteObservationSource(t *testing.T) {
	db, repo, runner := unusedNodeFixture(t)
	id := "exact/Node %2F"
	if _, err := db.Exec(`INSERT INTO node_observations(node_id,received_at,raw) VALUES(?,'2026-01-02T03:04:05Z',X'00FF')`, id); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrConflict) || runner.calls != 1 {
		t.Fatal(err, runner.calls)
	}
	if _, err := repo.Get(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	// The new table is a real RESTRICT reference, independent of its raw
	// content and independent of DeleteUnused's existing ownership checks.
	if _, err := db.Exec(`DELETE FROM nodes WHERE id=?`, id); err == nil {
		t.Fatal("observation FK allowed generic delete")
	}
	if _, err := db.Exec(`INSERT INTO node_observations(node_id,received_at,raw) VALUES('absent','2026-01-02T03:04:05Z',X'00')`); err == nil {
		t.Fatal("observation FK allowed absent Node")
	}
	if err := repo.DeleteUnused(context.Background(), "surviving-node"); err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryDeleteUnusedCertificateReferences(t *testing.T) {
	db, repo, _ := unusedNodeFixture(t)
	id := "exact/Node %2F"
	if _, err := db.Exec(`INSERT INTO dns_providers VALUES('provider','Cedar','zone',X'01','2026-10-19T00:00:00Z','2026-10-19T00:00:00Z'); INSERT INTO hostnames VALUES('hostname',?,'provider','cedar.invalid','2026-10-19T00:00:00Z','2026-10-19T00:00:00Z')`, id); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrConflict) {
		t.Fatal("hostname did not occupy Node", err)
	}
	if _, err := db.Exec(`INSERT INTO certificate_profiles VALUES('profile','Cedar','hostname',?,'https://ca.invalid/directory',NULL,'/cert.pem','/key.pem','2026-10-19T00:00:00Z','2026-10-19T00:00:00Z')`, id); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrConflict) {
		t.Fatal("certificate profile did not occupy Node", err)
	}
	if _, err := db.Exec(`DELETE FROM nodes WHERE id=?`, id); err == nil {
		t.Fatal("typed certificate FK did not restrict delete")
	}
}

func TestRepositoryDeleteUnusedHistoryOnly(t *testing.T) {
	db, repo, _ := unusedNodeFixture(t)
	const id = "exact/Node %2F"
	if _, err := db.Exec(`INSERT INTO node_traffic_history(node_id,received_at,raw) VALUES(?, '2026-10-16T00:00:00.000000000Z', X'00FF')`, id); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteUnused(context.Background(), id); !errors.Is(err, derrors.ErrConflict) {
		t.Fatal(err)
	}
	if err := repo.DeleteUnused(context.Background(), "surviving-node"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM node_traffic_history WHERE node_id=?`, id).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
