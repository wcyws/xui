package app_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	certificatemigrations "github.com/wcyws/xui/migrations/controller/certificates"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	coremigrations "github.com/wcyws/xui/migrations/controller/core"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	relaymigrations "github.com/wcyws/xui/migrations/controller/relay"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	templatemigrations "github.com/wcyws/xui/migrations/controller/templates"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
	"modernc.org/sqlite"
)

const (
	wantCredentialsVersion        = 2001
	wantCredentialsName           = "create_ssh_credentials"
	wantNodesVersion              = 2002
	wantNodesName                 = "create_nodes"
	wantClientsVersion            = 2003
	wantClientsName               = "create_clients"
	wantBindingsVersion           = 2004
	wantBindingsName              = "create_node_client_bindings"
	wantHostKeysVersion           = 2005
	wantHostKeysName              = "create_node_ssh_host_keys"
	wantTasksVersion              = 2006
	wantTasksName                 = "create_tasks"
	wantSnapshotsVersion          = 2007
	wantSnapshotsName             = "create_node_snapshots"
	wantDraftsVersion             = 2008
	wantDraftsName                = "create_node_drafts"
	wantRevisionsVersion          = 2009
	wantRevisionsName             = "create_node_revisions"
	wantNodeQuotaVersion          = 2010
	wantNodeQuotaName             = "create_node_quota_policies"
	wantClientQuotaVersion        = 2011
	wantClientQuotaName           = "create_client_quota_policies"
	wantContributionLedgerVersion = 2012
	wantContributionLedgerName    = "create_client_contribution_ledger"
	wantAppliedVersion            = 3016
	wantAppliedName               = "remove_failed_node_registration"
)

func TestRunControllerMigrations_RegistersPersistedNodeDraftAndQuotaMigrations(t *testing.T) {
	db := openControllerDB(t)

	report, err := app.RunControllerMigrations(context.Background(), db)
	if err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}
	if len(report.Applied) == 0 {
		t.Fatal("RunControllerMigrations() applied no migrations, want persisted draft and node quota migrations")
	}
	if got := report.Applied[len(report.Applied)-1]; got != (storecore.AppliedMigration{Version: wantAppliedVersion, Name: wantAppliedName}) {
		t.Fatalf("last applied migration = %#v, want 3016/remove_failed_node_registration", got)
	}
	if report.CurrentVersion != wantAppliedVersion {
		t.Fatalf("current migration version = %d, want %d", report.CurrentVersion, wantAppliedVersion)
	}
	if got := migrationMetadata(t, db); got[len(got)-1] != (storecore.AppliedMigration{Version: wantAppliedVersion, Name: wantAppliedName}) {
		t.Fatalf("last migration metadata = %#v, want 3016/remove_failed_node_registration", got[len(got)-1])
	}
	if got := countRows(t, db, "node_proxy_probes"); got != 0 {
		t.Fatalf("node_proxy_probes rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "node_snapshots"); got != 0 {
		t.Fatalf("node_snapshots rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "node_drafts"); got != 0 {
		t.Fatalf("node_drafts rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "node_revisions"); got != 0 {
		t.Fatalf("node_revisions rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "node_quota_policies"); got != 0 {
		t.Fatalf("node_quota_policies rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "client_quota_policies"); got != 0 {
		t.Fatalf("client_quota_policies rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "client_contribution_watermarks"); got != 0 {
		t.Fatalf("client_contribution_watermarks rows after migration = %d, want 0", got)
	}
	if got := countRows(t, db, "client_traffic_usage"); got != 0 {
		t.Fatalf("client_traffic_usage rows after migration = %d, want 0", got)
	}
}

func TestRunControllerMigrations_RealCallerBoundaryIsIdempotentAcrossReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "controller.db")
	cfg := app.ControllerConfig{
		DatabasePath:        dbPath,
		DatabaseBusyTimeout: time.Second,
	}

	db, err := app.OpenControllerDB(context.Background(), cfg)
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	first, err := app.RunControllerMigrations(context.Background(), db)
	if err != nil {
		_ = db.Close()
		t.Fatalf("first RunControllerMigrations() error = %v", err)
	}
	if want := (storecore.MigrationReport{
		Applied: []storecore.AppliedMigration{
			{Version: wantCredentialsVersion, Name: wantCredentialsName},
			{Version: wantNodesVersion, Name: wantNodesName},
			{Version: wantClientsVersion, Name: wantClientsName},
			{Version: wantBindingsVersion, Name: wantBindingsName},
			{Version: wantHostKeysVersion, Name: wantHostKeysName},
			{Version: wantTasksVersion, Name: wantTasksName},
			{Version: wantSnapshotsVersion, Name: wantSnapshotsName},
			{Version: wantDraftsVersion, Name: wantDraftsName},
			{Version: wantRevisionsVersion, Name: wantRevisionsName},
			{Version: wantNodeQuotaVersion, Name: wantNodeQuotaName},
			{Version: wantClientQuotaVersion, Name: wantClientQuotaName},
			{Version: wantContributionLedgerVersion, Name: wantContributionLedgerName},
			{Version: 2013, Name: "add_node_applied_revision"},
			{Version: 2014, Name: "add_node_ssh_trust_endpoint"},
			{Version: 2015, Name: "add_node_a_fixed_reset"},
			{Version: 2016, Name: "add_client_b_fixed_cycle"},
			{Version: 2017, Name: "create_client_contribution_history"},
			{Version: 2018, Name: "create_client_sync_state"},
			{Version: 3006, Name: "create_templates"},
			{Version: 3007, Name: "create_node_observations"},
			{Version: 3008, Name: "create_task_logs"},
			{Version: 3009, Name: "create_node_proxy_probes"},
			{Version: 3010, Name: "create_node_traffic_history"},
			{Version: 3011, Name: "create_dns_providers"},
			{Version: 3012, Name: "create_hostnames"},
			{Version: 3013, Name: "create_certificate_profiles"},
			{Version: 3014, Name: "create_relay_links"},
			{Version: 3015, Name: "create_system_command_presets"},
			{Version: wantAppliedVersion, Name: wantAppliedName},
		},
		CurrentVersion: wantAppliedVersion,
	}); !reflect.DeepEqual(first, want) {
		t.Fatalf("first migration report = %#v, want %#v", first, want)
	}
	if tables := controllerTables(t, db); !reflect.DeepEqual(tables, []string{"certificate_profiles", "client_contribution_history", "client_contribution_watermarks", "client_cycle_state", "client_quota_policies", "client_sync_state", "client_traffic_usage", "clients", "dns_providers", "hostnames", "node_client_bindings", "node_drafts", "node_observations", "node_proxy_probes", "node_quota_policies", "node_revisions", "node_snapshots", "node_ssh_host_keys", "node_traffic_history", "nodes", "relay_links", "removed_node_registrations", coremigrations.SchemaMigrationsTable, "ssh_credentials", "system_command_presets", "task_logs", "tasks", "templates"}) {
		t.Fatalf("first tables = %#v, want controller tables including node_drafts and node_revisions", tables)
	}
	if got := countRows(t, db, "ssh_credentials"); got != 0 {
		t.Fatalf("credential rows after first migration = %d, want 0", got)
	}
	if got := countRows(t, db, "node_ssh_host_keys"); got != 0 {
		t.Fatalf("node SSH host-key rows after first migration = %d, want 0", got)
	}
	if got := migrationMetadata(t, db); !reflect.DeepEqual(got, []storecore.AppliedMigration{
		{Version: wantCredentialsVersion, Name: wantCredentialsName},
		{Version: wantNodesVersion, Name: wantNodesName},
		{Version: wantClientsVersion, Name: wantClientsName},
		{Version: wantBindingsVersion, Name: wantBindingsName},
		{Version: wantHostKeysVersion, Name: wantHostKeysName},
		{Version: wantTasksVersion, Name: wantTasksName},
		{Version: wantSnapshotsVersion, Name: wantSnapshotsName},
		{Version: wantDraftsVersion, Name: wantDraftsName},
		{Version: wantRevisionsVersion, Name: wantRevisionsName},
		{Version: wantNodeQuotaVersion, Name: wantNodeQuotaName},
		{Version: wantClientQuotaVersion, Name: wantClientQuotaName},
		{Version: wantContributionLedgerVersion, Name: wantContributionLedgerName},
		{Version: 2013, Name: "add_node_applied_revision"},
		{Version: 2014, Name: "add_node_ssh_trust_endpoint"},
		{Version: 2015, Name: "add_node_a_fixed_reset"},
		{Version: 2016, Name: "add_client_b_fixed_cycle"},
		{Version: 2017, Name: "create_client_contribution_history"},
		{Version: 2018, Name: "create_client_sync_state"},
		{Version: 3006, Name: "create_templates"},
		{Version: 3007, Name: "create_node_observations"},
		{Version: 3008, Name: "create_task_logs"},
		{Version: 3009, Name: "create_node_proxy_probes"},
		{Version: 3010, Name: "create_node_traffic_history"},
		{Version: 3011, Name: "create_dns_providers"},
		{Version: 3012, Name: "create_hostnames"},
		{Version: 3013, Name: "create_certificate_profiles"},
		{Version: 3014, Name: "create_relay_links"},
		{Version: 3015, Name: "create_system_command_presets"},
		{Version: wantAppliedVersion, Name: wantAppliedName},
	}) {
		t.Fatalf("first migration metadata = %#v, want all controller migration records", got)
	}
	firstSchema := tableDefinitions(t, db)
	if err := db.Close(); err != nil {
		t.Fatalf("close first database: %v", err)
	}

	reopened, err := app.OpenControllerDB(context.Background(), cfg)
	if err != nil {
		t.Fatalf("reopen OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	second, err := app.RunControllerMigrations(context.Background(), reopened)
	if err != nil {
		t.Fatalf("second RunControllerMigrations() error = %v", err)
	}
	if len(second.Applied) != 0 || second.CurrentVersion != wantAppliedVersion {
		t.Fatalf("second migration report = %#v, want no applied migrations/current 3016", second)
	}
	if got := migrationMetadata(t, reopened); !reflect.DeepEqual(got, first.Applied) {
		t.Fatalf("second migration metadata = %#v, want %#v", got, first.Applied)
	}
	if got := tableDefinitions(t, reopened); !reflect.DeepEqual(got, firstSchema) {
		t.Fatalf("schema changed across idempotent rerun: got %#v, want %#v", got, firstSchema)
	}
	if got := countRows(t, reopened, "ssh_credentials"); got != 0 {
		t.Fatalf("credential rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "clients"); got != 0 {
		t.Fatalf("client rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "node_client_bindings"); got != 0 {
		t.Fatalf("binding rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "node_ssh_host_keys"); got != 0 {
		t.Fatalf("node SSH host-key rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "tasks"); got != 0 {
		t.Fatalf("task rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "node_snapshots"); got != 0 {
		t.Fatalf("snapshot rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "node_drafts"); got != 0 {
		t.Fatalf("draft rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "node_revisions"); got != 0 {
		t.Fatalf("revision rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "node_quota_policies"); got != 0 {
		t.Fatalf("node quota policy rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "client_quota_policies"); got != 0 {
		t.Fatalf("client quota policy rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "client_contribution_watermarks"); got != 0 {
		t.Fatalf("client contribution watermark rows after rerun = %d, want 0", got)
	}
	if got := countRows(t, reopened, "client_traffic_usage"); got != 0 {
		t.Fatalf("client traffic usage rows after rerun = %d, want 0", got)
	}
}

func TestRunControllerMigrations_LogsSafeLifecycleForSuccess(t *testing.T) {
	db := openControllerDB(t)
	output := captureLogs(t, func() {
		report, err := app.RunControllerMigrations(context.Background(), db)
		if err != nil {
			t.Fatalf("RunControllerMigrations() error = %v", err)
		}
		if report.CurrentVersion != wantAppliedVersion || len(report.Applied) != 29 {
			t.Fatalf("migration report = %#v, want twenty-nine applied/current 3016", report)
		}
	})
	assertLifecycleLog(t, output, 1, 1)
	if !strings.Contains(output, "applied_count=29") || !strings.Contains(output, "current_version=3016") {
		t.Fatalf("success log = %q, want safe report counters", output)
	}
	assertNoSensitiveMigrationLogData(t, output)
}

func TestRunControllerMigrations_LogsStartOnlyForNilContextAndNilDB(t *testing.T) {
	t.Run("nil context preserves invalid error and does not write", func(t *testing.T) {
		db := openControllerDB(t)
		output := captureLogs(t, func() {
			report, err := app.RunControllerMigrations(nil, db)
			assertMigrationInvalid(t, report, err)
		})
		assertLifecycleLog(t, output, 1, 0)
		assertNoSensitiveMigrationLogData(t, output)
		if tables := controllerTables(t, db); len(tables) != 0 {
			t.Fatalf("nil-context call created tables %#v", tables)
		}
	})

	t.Run("nil database preserves invalid error", func(t *testing.T) {
		output := captureLogs(t, func() {
			report, err := app.RunControllerMigrations(context.Background(), nil)
			assertMigrationInvalid(t, report, err)
		})
		assertLifecycleLog(t, output, 1, 0)
		assertNoSensitiveMigrationLogData(t, output)
	})
}

func TestRunControllerMigrations_PreCanceledContextIsReturnedUnchanged(t *testing.T) {
	db := openControllerDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	output := captureLogs(t, func() {
		report, err := app.RunControllerMigrations(ctx, db)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("pre-canceled error = %v, want context.Canceled", err)
		}
		if !reflect.DeepEqual(report, storecore.MigrationReport{}) {
			t.Fatalf("pre-canceled report = %#v, want zero report", report)
		}
	})
	assertLifecycleLog(t, output, 1, 0)
	assertNoSensitiveMigrationLogData(t, output)
	if tables := controllerTables(t, db); len(tables) != 0 {
		t.Fatalf("pre-canceled call created tables %#v", tables)
	}
}

func TestRunControllerMigrations_ClosedDBPreservesMetadataFailure(t *testing.T) {
	db := openControllerDB(t)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
	output := captureLogs(t, func() {
		report, err := app.RunControllerMigrations(context.Background(), db)
		if !reflect.DeepEqual(report, storecore.MigrationReport{}) {
			t.Fatalf("closed DB report = %#v, want zero report", report)
		}
		assertMigrationCode(t, err, storecore.CodeMigrationMetadata)
		var domainErr *derrors.DomainError
		if !errors.As(err, &domainErr) || domainErr.Err == nil {
			t.Fatalf("closed DB error = %T %v, want retained driver cause", err, err)
		}
		if errors.Unwrap(domainErr) != domainErr.Err {
			t.Fatalf("closed DB unwrap = %v, want exact DomainError.Err %v", errors.Unwrap(domainErr), domainErr.Err)
		}
		if !errors.Is(err, domainErr.Err) {
			t.Fatalf("closed DB error chain does not retain DomainError.Err %v: %v", domainErr.Err, err)
		}
	})
	assertLifecycleLog(t, output, 1, 0)
	assertNoSensitiveMigrationLogData(t, output)
}

func TestRunControllerMigrations_RecordedNameConflictPreservesMetadata(t *testing.T) {
	db := openControllerDB(t)
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatalf("initial migration: %v", err)
	}
	if _, err := db.Exec(`UPDATE schema_migrations SET name = 'conflicting_name' WHERE version = 2001`); err != nil {
		t.Fatalf("create metadata conflict: %v", err)
	}
	output := captureLogs(t, func() {
		report, err := app.RunControllerMigrations(context.Background(), db)
		if err == nil {
			t.Fatal("conflicting metadata error = nil")
		}
		if report.CurrentVersion != wantAppliedVersion || len(report.Applied) != 0 {
			t.Fatalf("conflicting metadata report = %#v, want current 3016/no applied", report)
		}
		assertMigrationCode(t, err, storecore.CodeMigrationConflict)
	})
	assertLifecycleLog(t, output, 1, 0)
	assertNoSensitiveMigrationLogData(t, output)
	if got := migrationMetadata(t, db); !reflect.DeepEqual(got, []storecore.AppliedMigration{
		{Version: wantCredentialsVersion, Name: "conflicting_name"},
		{Version: wantNodesVersion, Name: wantNodesName},
		{Version: wantClientsVersion, Name: wantClientsName},
		{Version: wantBindingsVersion, Name: wantBindingsName},
		{Version: wantHostKeysVersion, Name: wantHostKeysName},
		{Version: wantTasksVersion, Name: wantTasksName},
		{Version: wantSnapshotsVersion, Name: wantSnapshotsName},
		{Version: wantDraftsVersion, Name: wantDraftsName},
		{Version: wantRevisionsVersion, Name: wantRevisionsName},
		{Version: wantNodeQuotaVersion, Name: wantNodeQuotaName},
		{Version: wantClientQuotaVersion, Name: wantClientQuotaName},
		{Version: wantContributionLedgerVersion, Name: wantContributionLedgerName},
		{Version: 2013, Name: "add_node_applied_revision"},
		{Version: 2014, Name: "add_node_ssh_trust_endpoint"},
		{Version: 2015, Name: "add_node_a_fixed_reset"},
		{Version: 2016, Name: "add_client_b_fixed_cycle"},
		{Version: 2017, Name: "create_client_contribution_history"},
		{Version: 2018, Name: "create_client_sync_state"},
		{Version: 3006, Name: "create_templates"},
		{Version: 3007, Name: "create_node_observations"},
		{Version: 3008, Name: "create_task_logs"},
		{Version: 3009, Name: "create_node_proxy_probes"},
		{Version: 3010, Name: "create_node_traffic_history"},
		{Version: 3011, Name: "create_dns_providers"},
		{Version: 3012, Name: "create_hostnames"},
		{Version: 3013, Name: "create_certificate_profiles"},
		{Version: 3014, Name: "create_relay_links"},
		{Version: 3015, Name: "create_system_command_presets"},
		{Version: wantAppliedVersion, Name: wantAppliedName},
	}) {
		t.Fatalf("conflicting metadata was changed: %#v", got)
	}
}

func TestRunControllerMigrations_SchemaFailureIsMigrationErrorAndAtomic(t *testing.T) {
	db := openControllerDB(t)
	if _, err := db.Exec(`CREATE TABLE ssh_credentials (id TEXT PRIMARY KEY, marker TEXT NOT NULL)`); err != nil {
		t.Fatalf("pre-create conflicting schema: %v", err)
	}
	output := captureLogs(t, func() {
		report, err := app.RunControllerMigrations(context.Background(), db)
		if err == nil {
			t.Fatal("schema conflict error = nil")
		}
		if !reflect.DeepEqual(report, storecore.MigrationReport{}) {
			t.Fatalf("schema conflict report = %#v, want zero report", report)
		}
		assertMigrationCode(t, err, storecore.CodeMigrationFailed)
		var migrationErr *storecore.MigrationError
		if !errors.As(err, &migrationErr) {
			t.Fatalf("schema conflict error = %T, want *MigrationError", err)
		}
		if migrationErr.Version != wantCredentialsVersion || migrationErr.Name != wantCredentialsName {
			t.Fatalf("MigrationError = %#v, want version/name 2001/create_ssh_credentials", migrationErr)
		}
		var sqliteErr *sqlite.Error
		if !errors.As(err, &sqliteErr) || sqliteErr == nil {
			t.Fatalf("schema conflict error = %T %v, want concrete *sqlite.Error in cause chain", err, err)
		}
	})
	assertLifecycleLog(t, output, 1, 0)
	assertNoSensitiveMigrationLogData(t, output)
	if got := countRows(t, db, "schema_migrations"); got != 0 {
		t.Fatalf("failed migration metadata rows = %d, want 0", got)
	}
	var schema string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'ssh_credentials'`).Scan(&schema); err != nil {
		t.Fatalf("read pre-existing schema: %v", err)
	}
	if !strings.Contains(schema, "marker") {
		t.Fatalf("pre-existing schema changed: %q", schema)
	}
}

func openControllerDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func captureLogs(t *testing.T, fn func()) string {
	t.Helper()
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	fn()
	return output.String()
}

func assertLifecycleLog(t *testing.T, output string, wantStart, wantDone int) {
	t.Helper()
	if got := strings.Count(output, "msg="+app.EventAppDBMigrationStart); got != wantStart {
		t.Fatalf("START events = %d in %q, want %d", got, output, wantStart)
	}
	if got := strings.Count(output, "msg="+app.EventAppDBMigrationDone); got != wantDone {
		t.Fatalf("DONE events = %d in %q, want %d", got, output, wantDone)
	}
}

func assertNoSensitiveMigrationLogData(t *testing.T, output string) {
	t.Helper()
	lower := strings.ToLower(output)
	for _, forbidden := range []string{
		"create table",
		"select ",
		"insert ",
		"ssh_credentials",
		"create_ssh_credentials",
		"ciphertext",
		"encrypted_secret",
		"username",
		"password",
		"private_key",
		"created_at",
		"updated_at",
		"db contents",
	} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("migration log contains forbidden %q: %q", forbidden, output)
		}
	}
}

func assertMigrationInvalid(t *testing.T, report storecore.MigrationReport, err error) {
	t.Helper()
	if !reflect.DeepEqual(report, storecore.MigrationReport{}) {
		t.Fatalf("invalid migration report = %#v, want zero report", report)
	}
	assertMigrationCode(t, err, storecore.CodeMigrationInvalid)
}

func assertMigrationCode(t *testing.T, err error, want derrors.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", want)
	}
	if code, ok := derrors.CodeOf(err); !ok || code != want {
		t.Fatalf("error code = %q (ok=%v), want %q; error=%v", code, ok, want, err)
	}
}

func controllerTables(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		t.Fatalf("list controller tables: %v", err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan controller table: %v", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read controller tables: %v", err)
	}
	return names
}

func tableDefinitions(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT name, sql FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		t.Fatalf("read table definitions: %v", err)
	}
	defer rows.Close()
	definitions := make(map[string]string)
	for rows.Next() {
		var name, definition string
		if err := rows.Scan(&name, &definition); err != nil {
			t.Fatalf("scan table definition: %v", err)
		}
		definitions[name] = definition
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read table definitions rows: %v", err)
	}
	return definitions
}

func migrationMetadata(t *testing.T, db *sql.DB) []storecore.AppliedMigration {
	t.Helper()
	rows, err := db.Query(`SELECT version, name FROM schema_migrations ORDER BY version`)
	if err != nil {
		t.Fatalf("read migration metadata: %v", err)
	}
	defer rows.Close()
	var records []storecore.AppliedMigration
	for rows.Next() {
		var record storecore.AppliedMigration
		if err := rows.Scan(&record.Version, &record.Name); err != nil {
			t.Fatalf("scan migration metadata: %v", err)
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read migration metadata rows: %v", err)
	}
	return records
}

func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
		t.Fatalf("count %s rows: %v", table, err)
	}
	return count
}

func TestTemplateMigrationForwardFromOriginal14PreservesOldRows(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "forward.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	definitions := []storecore.Migration{}
	for _, d := range [][]storecore.Migration{credentialmigrations.Definitions(), nodemigrations.Definitions(), clientmigrations.Definitions(), taskmigrations.Definitions(), snapshotmigrations.Definitions(), draftmigrations.Definitions(), trafficmigrations.Definitions()} {
		for _, m := range d {
			if m.Version <= 2014 {
				definitions = append(definitions, m)
			}
		}
	}
	old, err := storecore.NewMigrator(db, definitions).Migrate(ctx)
	if err != nil || len(old.Applied) != 14 || old.CurrentVersion != 2014 {
		t.Fatalf("original14 boundary: %#v %v", old, err)
	}
	// This is a pre-existing opaque credential row, not a template or instance.
	_, err = db.Exec(`INSERT INTO ssh_credentials(id,name,kind,username,encrypted_secret,created_at,updated_at) VALUES('old-sentinel','old-name','password','old-user',X'00FF','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	forward, err := app.RunControllerMigrations(ctx, db)
	wantForward := []storecore.AppliedMigration{
		{Version: 2015, Name: "add_node_a_fixed_reset"},
		{Version: 2016, Name: "add_client_b_fixed_cycle"},
		{Version: 2017, Name: "create_client_contribution_history"},
		{Version: 2018, Name: "create_client_sync_state"},
		{Version: 3006, Name: "create_templates"},
		{Version: 3007, Name: "create_node_observations"},
		{Version: 3008, Name: "create_task_logs"},
		{Version: 3009, Name: "create_node_proxy_probes"},
		{Version: 3010, Name: "create_node_traffic_history"},
		{Version: 3011, Name: "create_dns_providers"},
		{Version: 3012, Name: "create_hostnames"},
		{Version: 3013, Name: "create_certificate_profiles"},
		{Version: 3014, Name: "create_relay_links"},
		{Version: 3015, Name: "create_system_command_presets"},
		{Version: wantAppliedVersion, Name: wantAppliedName},
	}
	if err != nil || forward.CurrentVersion != wantAppliedVersion || !reflect.DeepEqual(forward.Applied, wantForward) {
		t.Fatalf("forward %#v %v", forward, err)
	}
	db.Close()
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	reopened, err := app.RunControllerMigrations(ctx, db)
	if err != nil || len(reopened.Applied) != 0 || reopened.CurrentVersion != wantAppliedVersion {
		t.Fatal("reopen identity differs")
	}
	var payload, name, stamp string
	if err = db.QueryRow(`SELECT hex(encrypted_secret),name,updated_at FROM ssh_credentials WHERE id='old-sentinel'`).Scan(&payload, &name, &stamp); err != nil || payload != "00FF" || name != "old-name" || stamp != "2026-01-01T00:00:00Z" {
		t.Fatal("old row changed")
	}
}

func TestCommandPresetsMigrationForwardFrom3014PreservesSchemaAndRows(t *testing.T) {
	ctx := t.Context()
	cfg := app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "controller.db"),
		DatabaseBusyTimeout: time.Second,
	}
	open := func() *sql.DB {
		t.Helper()
		db, err := app.OpenControllerDB(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		return db
	}
	schema := func(db *sql.DB) storecore.ControllerSchema {
		t.Helper()
		v, err := storecore.ReadControllerSchema(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	db := open()
	var oldDefinitions []storecore.Migration
	for _, domain := range [][]storecore.Migration{
		credentialmigrations.Definitions(), nodemigrations.Definitions(), clientmigrations.Definitions(),
		taskmigrations.Definitions(), snapshotmigrations.Definitions(), draftmigrations.Definitions(),
		trafficmigrations.Definitions(), templatemigrations.Definitions(), certificatemigrations.Definitions(),
		relaymigrations.Definitions(),
	} {
		for _, m := range domain {
			if m.Version <= 3014 {
				oldDefinitions = append(oldDefinitions, m)
			}
		}
	}
	old, err := storecore.NewMigrator(db, oldDefinitions).Migrate(ctx)
	if err != nil || len(old.Applied) != 27 || old.CurrentVersion != 3014 ||
		old.Applied[26] != (storecore.AppliedMigration{Version: 3014, Name: "create_relay_links"}) {
		t.Fatalf("3014 source: %+v, %v", old, err)
	}
	if _, err := db.Exec(`INSERT INTO relay_links VALUES(?,?,?,?,?,?)`,
		"old-relay", "old-source", "old-landing", []byte{0, 255, 10}, "old-created", "old-updated"); err != nil {
		t.Fatal(err)
	}
	before := schema(db)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db = open()
	forward, err := app.RunControllerMigrations(ctx, db)
	want := []storecore.AppliedMigration{{Version: 3015, Name: "create_system_command_presets"}, {Version: 3016, Name: wantAppliedName}}
	if err != nil || forward.CurrentVersion != 3016 || !reflect.DeepEqual(forward.Applied, want) {
		t.Fatalf("3014 → 3015: %+v, %v", forward, err)
	}
	after := schema(db)
	var existingObjects []string
	var presetObjects int
	for _, object := range after.Objects {
		if strings.HasPrefix(object, "table:system_command_presets:") {
			presetObjects++
		} else if !strings.HasPrefix(object, "table:removed_node_registrations:") {
			existingObjects = append(existingObjects, object)
		}
	}
	if presetObjects != 1 || !reflect.DeepEqual(existingObjects, before.Objects) ||
		!reflect.DeepEqual(after.Migrations, append(before.Migrations, want...)) {
		t.Fatalf("schema changed beyond 3015: %+v", after)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db = open()
	again, err := app.RunControllerMigrations(ctx, db)
	if err != nil || again.CurrentVersion != 3016 || len(again.Applied) != 0 || !reflect.DeepEqual(schema(db), after) {
		t.Fatalf("3015 reopen: %+v, %v", again, err)
	}
	var id, source, landing, payload, created, updated string
	if err := db.QueryRow(`SELECT id,source_node_id,landing_node_id,hex(payload),created_at,updated_at FROM relay_links`).
		Scan(&id, &source, &landing, &payload, &created, &updated); err != nil ||
		id != "old-relay" || source != "old-source" || landing != "old-landing" || payload != "00FF0A" ||
		created != "old-created" || updated != "old-updated" {
		t.Fatal("3014 relay row changed", err)
	}
	t.Logf("old identities=%d, appended=%+v, reapplied=%d, old relay bytes=%s", len(old.Applied), forward.Applied, len(again.Applied), payload)
}
