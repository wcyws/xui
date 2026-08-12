package certificates_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	certmigrations "github.com/wcyws/xui/migrations/controller/certificates"
	_ "modernc.org/sqlite"
)

func TestDefinitionsAreFreshAndFreezeCertificateMigration(t *testing.T) {
	first := certmigrations.Definitions()
	if len(first) != 3 {
		t.Fatalf("Definitions() length = %d, want 3", len(first))
	}
	if first[0].Version != 3008 || first[0].Name != "create_dns_providers" || first[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 3008/create_dns_providers/up", first[0])
	}
	if first[1].Version != 3009 || first[1].Name != "create_hostnames" || first[1].Up == nil {
		t.Fatalf("Definitions()[1] = %#v, want version 3009/create_hostnames/up", first[1])
	}
	if first[2].Version != 3010 || first[2].Name != "create_certificate_profiles" || first[2].Up == nil {
		t.Fatalf("Definitions()[2] = %#v, want version 3010/create_certificate_profiles/up", first[2])
	}
	first[0].Version = 99
	first[0].Name = "mutated"
	first[1].Version = 98
	first[1].Name = "mutated-too"
	first[2].Version = 97
	first[2].Name = "mutated-three"
	second := certmigrations.Definitions()
	if second[0].Version != 3008 || second[0].Name != "create_dns_providers" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[0])
	}
	if second[1].Version != 3009 || second[1].Name != "create_hostnames" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[1])
	}
	if second[2].Version != 3010 || second[2].Name != "create_certificate_profiles" {
		t.Fatalf("Definitions() shares mutable definition: %#v", second[2])
	}
	if &first[0] == &second[0] || &first[1] == &second[1] || &first[2] == &second[2] {
		t.Fatal("Definitions() returned the same backing element")
	}
}

func TestCertificateMigrationIsAtomicAndIdempotent(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()

	report, err := storecore.NewMigrator(db, certmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("first Migrate() error = %v", err)
	}
	if len(report.Applied) != 3 {
		t.Fatalf("first migration applied = %d, want 3", len(report.Applied))
	}
	if report.Applied[0].Version != 3008 || report.Applied[0].Name != "create_dns_providers" {
		t.Fatalf("first applied[0] = %#v, want 3008/create_dns_providers", report.Applied[0])
	}
	if report.Applied[1].Version != 3009 || report.Applied[1].Name != "create_hostnames" {
		t.Fatalf("first applied[1] = %#v, want 3009/create_hostnames", report.Applied[1])
	}
	if report.Applied[2].Version != 3010 || report.Applied[2].Name != "create_certificate_profiles" {
		t.Fatalf("first applied[2] = %#v, want 3010/create_certificate_profiles", report.Applied[2])
	}
	var tableCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('schema_migrations', 'dns_providers', 'hostnames', 'certificate_profiles')`).Scan(&tableCount); err != nil {
		t.Fatalf("observe migration tables: %v", err)
	}
	if tableCount != 4 {
		t.Fatalf("migration table count = %d, want 4", tableCount)
	}
	var name3008 string
	if err := db.QueryRow(`SELECT name FROM schema_migrations WHERE version = 3008`).Scan(&name3008); err != nil {
		t.Fatalf("observe metadata 3008: %v", err)
	}
	if name3008 != "create_dns_providers" {
		t.Fatalf("metadata 3008 name = %q, want create_dns_providers", name3008)
	}
	var name3009 string
	if err := db.QueryRow(`SELECT name FROM schema_migrations WHERE version = 3009`).Scan(&name3009); err != nil {
		t.Fatalf("observe metadata 3009: %v", err)
	}
	if name3009 != "create_hostnames" {
		t.Fatalf("metadata 3009 name = %q, want create_hostnames", name3009)
	}
	var name3010 string
	if err := db.QueryRow(`SELECT name FROM schema_migrations WHERE version = 3010`).Scan(&name3010); err != nil {
		t.Fatalf("observe metadata 3010: %v", err)
	}
	if name3010 != "create_certificate_profiles" {
		t.Fatalf("metadata 3010 name = %q, want create_certificate_profiles", name3010)
	}

	report, err = storecore.NewMigrator(db, certmigrations.Definitions()).Migrate(context.Background())
	if err != nil {
		t.Fatalf("idempotent Migrate() error = %v", err)
	}
	if len(report.Applied) != 0 || report.CurrentVersion != 3010 {
		t.Fatalf("idempotent migration report = %#v", report)
	}
}

func TestCertificateMigrationConflictLeavesMetadataUnchanged(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	if _, err := storecore.NewMigrator(db, certmigrations.Definitions()).Migrate(context.Background()); err != nil {
		t.Fatalf("initial Migrate() error = %v", err)
	}
	conflicting := []storecore.Migration{{Version: 3008, Name: "conflicting_name", Up: func(*sql.Tx) error {
		t.Fatal("conflicting migration Up called")
		return nil
	}}}
	_, err := storecore.NewMigrator(db, conflicting).Migrate(context.Background())
	if err == nil {
		t.Fatalf("conflicting Migrate() error = %v, want conflict", err)
	}
	if code, ok := derrors.CodeOf(err); !ok || code != storecore.CodeMigrationConflict {
		t.Fatalf("conflicting migration code = %q (ok=%v), want %q", code, ok, storecore.CodeMigrationConflict)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 3008 AND name = 'create_dns_providers'`).Scan(&count); err != nil {
		t.Fatalf("observe metadata after conflict: %v", err)
	}
	if count != 1 {
		t.Fatalf("metadata count after conflict = %d, want 1", count)
	}
}

func TestCertificateMigrationSchemaFailureLeavesNoMetadataRecord(t *testing.T) {
	db := openMigrationDB(t)
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE dns_providers (id TEXT PRIMARY KEY, marker TEXT NOT NULL)`); err != nil {
		t.Fatalf("pre-create provider schema: %v", err)
	}
	_, err := storecore.NewMigrator(db, certmigrations.Definitions()).Migrate(context.Background())
	if err == nil {
		t.Fatalf("schema failure error = %v, want migration failure", err)
	}
	if code, ok := derrors.CodeOf(err); !ok || code != storecore.CodeMigrationFailed {
		t.Fatalf("schema failure code = %q (ok=%v), want %q", code, ok, storecore.CodeMigrationFailed)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE version = 3008`).Scan(&count); err != nil {
		t.Fatalf("observe failed metadata: %v", err)
	}
	if count != 0 {
		t.Fatalf("failed migration metadata count = %d, want 0", count)
	}
	var schema string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'dns_providers'`).Scan(&schema); err != nil {
		t.Fatalf("observe pre-existing schema: %v", err)
	}
	if !strings.Contains(schema, "marker") {
		t.Fatalf("pre-existing schema changed: %q", schema)
	}
}

func openMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "controller.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Fatalf("db.Ping() error = %v", err)
	}
	return db
}
