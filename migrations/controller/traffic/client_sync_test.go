package traffic_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/store/core"
	m "github.com/wcyws/xui/migrations/controller/traffic"
	_ "modernc.org/sqlite"
)

func TestClientSyncForwardMigrationPreservesNonzeroDatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// All current migrations except this new leaf make a real older database.
	// The root's other migrations are applied once before removing only this
	// empty new carrier/metadata to represent the exact pre-2018 boundary.
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DROP TABLE client_sync_state; DELETE FROM schema_migrations WHERE version=2018; INSERT INTO ssh_credentials(id,name,kind,username,encrypted_secret,created_at,updated_at) VALUES('old','old','password','old',X'00FF','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z'); INSERT INTO client_traffic_usage VALUES('historic',17,19,7,11,'2026-01-01T00:00:00.123456789Z')`); err != nil {
		t.Fatal(err)
	}
	definitions := m.Definitions()
	last := definitions[len(definitions)-1]
	if last.Version != 2018 || last.Name != "create_client_sync_state" {
		t.Fatal(last)
	}
	report, err := core.NewMigrator(db, []core.Migration{last}).Migrate(ctx)
	if err != nil || len(report.Applied) != 1 {
		t.Fatal(report, err)
	}
	db.Close()
	db, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	report, err = app.RunControllerMigrations(ctx, db)
	if err != nil || len(report.Applied) != 0 {
		t.Fatal(report, err)
	}
	var blob, at string
	var up, down int64
	if err = db.QueryRow(`SELECT hex(encrypted_secret),updated_at FROM ssh_credentials WHERE id='old'`).Scan(&blob, &at); err != nil || blob != "00FF" || at != "2026-01-01T00:00:00Z" {
		t.Fatal(blob, at, err)
	}
	if err = db.QueryRow(`SELECT cycle_uplink,cycle_downlink,received_at FROM client_traffic_usage WHERE client_id='historic'`).Scan(&up, &down, &at); err != nil || up != 7 || down != 11 || at != "2026-01-01T00:00:00.123456789Z" {
		t.Fatal(up, down, at, err)
	}
}
