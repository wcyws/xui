package nodes_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	_ "modernc.org/sqlite"
)

func TestDefinitionsCreateNodesMigration(t *testing.T) {
	definitions := nodemigrations.Definitions()
	if len(definitions) != 1 {
		t.Fatalf("Definitions() length = %d, want 1", len(definitions))
	}
	if definitions[0].Version != 2002 || definitions[0].Name != "create_nodes" || definitions[0].Up == nil {
		t.Fatalf("Definitions()[0] = %#v, want version 2002/create_nodes/up", definitions[0])
	}

	db := openMigrationDB(t)
	defer db.Close()
	migrations := append(credentialmigrations.Definitions(), definitions...)
	report, err := storecore.NewMigrator(db, migrations).Migrate(context.Background())
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(report.Applied) != 2 || report.Applied[1].Version != 2002 || report.Applied[1].Name != "create_nodes" {
		t.Fatalf("migration report = %#v, want credentials then nodes", report)
	}

	var tableSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'table' AND name = 'nodes'`).Scan(&tableSQL); err != nil {
		t.Fatalf("observe nodes schema: %v", err)
	}
	for _, fragment := range []string{
		"id            TEXT PRIMARY KEY",
		"credential_id TEXT NOT NULL",
		"CHECK (ssh_port BETWEEN 1 AND 65535)",
		"REFERENCES ssh_credentials(id)",
		"ON UPDATE RESTRICT",
		"ON DELETE RESTRICT",
	} {
		if !containsFold(tableSQL, fragment) {
			t.Fatalf("nodes schema = %q, missing %q", tableSQL, fragment)
		}
	}

	var indexCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_nodes_credential_id'`).Scan(&indexCount); err != nil {
		t.Fatalf("observe credential index: %v", err)
	}
	if indexCount != 1 {
		t.Fatalf("credential index count = %d, want 1", indexCount)
	}
}

func openMigrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "controller.db"))
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		t.Fatalf("db.Ping() error = %v", err)
	}
	return db
}

func containsFold(value, fragment string) bool {
	return len(value) >= len(fragment) &&
		stringFold(value, fragment)
}

func stringFold(value, fragment string) bool {
	for i := 0; i+len(fragment) <= len(value); i++ {
		match := true
		for j := range fragment {
			if lower(value[i+j]) != lower(fragment[j]) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func lower(value byte) byte {
	if value >= 'A' && value <= 'Z' {
		return value + ('a' - 'A')
	}
	return value
}
