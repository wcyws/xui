package traffic_test

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	core "github.com/wcyws/xui/internal/controller/store/core"
	cm "github.com/wcyws/xui/migrations/controller/clients"
	cr "github.com/wcyws/xui/migrations/controller/credentials"
	dm "github.com/wcyws/xui/migrations/controller/drafts"
	nm "github.com/wcyws/xui/migrations/controller/nodes"
	sm "github.com/wcyws/xui/migrations/controller/snapshots"
	tm "github.com/wcyws/xui/migrations/controller/tasks"
	templates "github.com/wcyws/xui/migrations/controller/templates"
	traffic "github.com/wcyws/xui/migrations/controller/traffic"
)

func TestClientContributionHistoryForwardPreservesLegacyAndReopens(t *testing.T) {
	ctx := context.Background()
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "legacy.db"), DatabaseBusyTimeout: time.Second}
	db, e := app.OpenControllerDB(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	defs := []core.Migration{}
	for _, group := range [][]core.Migration{cr.Definitions(), nm.Definitions(), cm.Definitions(), dm.Definitions(), sm.Definitions(), tm.Definitions(), templates.Definitions(), traffic.Definitions()} {
		for _, m := range group {
			if m.Version != 2017 {
				defs = append(defs, m)
			}
		}
	}
	if _, e = core.NewMigrator(db, defs).Migrate(ctx); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{`INSERT INTO client_traffic_usage VALUES('old-client',93,17,9,2,'2021-01-02T00:00:00.123456789Z')`, `INSERT INTO client_contribution_watermarks VALUES('old-node','old-client',93,17,'persisted_node_counters','2020-01-01T00:00:00.123456789Z','2021-01-02T00:00:00.123456789Z')`, `CREATE TABLE preserved_blob(id TEXT PRIMARY KEY, value BLOB)`, `INSERT INTO preserved_blob VALUES('old',X'00FF102200')`} {
		if _, e = db.Exec(q); e != nil {
			t.Fatal(e)
		}
	}
	read := func(q string) [][]any {
		t.Helper()
		rows, e := db.Query(q)
		if e != nil {
			t.Fatal(e)
		}
		defer rows.Close()
		cols, e := rows.Columns()
		if e != nil {
			t.Fatal(e)
		}
		out := [][]any{}
		for rows.Next() {
			v := make([]any, len(cols))
			dst := make([]any, len(cols))
			for i := range v {
				dst[i] = &v[i]
			}
			if e = rows.Scan(dst...); e != nil {
				t.Fatal(e)
			}
			out = append(out, v)
		}
		if e = rows.Err(); e != nil {
			t.Fatal(e)
		}
		return out
	}
	oldSchema := read(`SELECT type,name,tbl_name,sql FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%' ORDER BY type,name`)
	tables := read(`SELECT name FROM sqlite_schema WHERE type='table' ORDER BY name`)
	oldRows := map[string][][]any{}
	for _, row := range tables {
		name := row[0].(string)
		oldRows[name] = read(`SELECT * FROM "` + name + `" ORDER BY rowid`)
	}
	report, e := app.RunControllerMigrations(ctx, db)
	if e != nil || report.CurrentVersion != 3010 || !reflect.DeepEqual(report.Applied, []core.AppliedMigration{{Version: 2017, Name: "create_client_contribution_history"}}) {
		t.Fatal(report, e)
	}
	afterSchema := read(`SELECT type,name,tbl_name,sql FROM sqlite_schema WHERE name NOT LIKE 'sqlite_%' AND tbl_name<>'client_contribution_history' ORDER BY type,name`)
	if !reflect.DeepEqual(oldSchema, afterSchema) {
		t.Fatal("old schema changed")
	}
	for name, want := range oldRows {
		query := `SELECT * FROM "` + name + `"`
		if name == "schema_migrations" {
			query += ` WHERE version<>2017`
		}
		query += ` ORDER BY rowid`
		if !reflect.DeepEqual(want, read(query)) {
			t.Fatal("old rows changed", name)
		}
	}
	if got := read(`SELECT * FROM client_contribution_history`); len(got) != 0 {
		t.Fatal("backfilled old lifetime", got)
	}
	metadata := read(`SELECT applied_at FROM schema_migrations WHERE version=2017`)
	if _, e = time.Parse("2006-01-02 15:04:05", metadata[0][0].(string)); e != nil {
		t.Fatal(e)
	}
	db.Close()
	db, e = app.OpenControllerDB(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	report, e = app.RunControllerMigrations(ctx, db)
	if e != nil || len(report.Applied) != 0 || report.CurrentVersion != 3010 {
		t.Fatal(report, e)
	}
	if !reflect.DeepEqual(metadata, read(`SELECT applied_at FROM schema_migrations WHERE version=2017`)) {
		t.Fatal("migration time changed")
	}
}
