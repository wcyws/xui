package traffic_test

import (
	"context"
	"os"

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
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestClientCycleForwardOld18PreservesRowsAndReopens(t *testing.T) {
	ctx := context.Background()
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "old18.db"), DatabaseBusyTimeout: time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	defs := []core.Migration{}
	for _, group := range [][]core.Migration{cr.Definitions(), nm.Definitions(), cm.Definitions(), dm.Definitions(), sm.Definitions(), tm.Definitions(), templates.Definitions(), traffic.Definitions()} {
		for _, m := range group {
			if m.Version != 2016 {
				defs = append(defs, m)
			}
		}
	}
	report, err := core.NewMigrator(db, defs).Migrate(ctx)
	if err != nil || len(report.Applied) != 18 {
		t.Fatal(report, err)
	}
	for _, q := range []string{`INSERT INTO node_quota_policies(node_id,quota_bytes,mode,reset_policy,recent_reset_policy) VALUES('old-A',101,'outbound_only',NULL,NULL)`, `INSERT INTO client_quota_policies(client_id,quota_bytes,enabled,expires_at) VALUES('old-zero',0,0,NULL),('old-history',103,1,'2032-08-09T10:11:12.987654321Z')`, `INSERT INTO client_traffic_usage VALUES('old-zero',0,0,0,0,'2026-10-01T00:00:00.123456789Z'),('old-history',123,234,17,19,'2026-10-02T00:00:00.987654321Z')`, `INSERT INTO client_contribution_watermarks VALUES('old-node','old-history',123,234,'persisted_node_counters','2020-01-02T03:04:05.123456789Z','2026-10-02T00:00:00.987654321Z')`} {
		if _, err = db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	read := func(q string) [][]any {
		rows, e := db.Query(q)
		if e != nil {
			t.Fatal(e)
		}
		defer rows.Close()
		cols, _ := rows.Columns()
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
		return out
	}
	queries := []string{`SELECT client_id,quota_bytes,enabled,expires_at FROM client_quota_policies ORDER BY client_id`, `SELECT * FROM node_quota_policies`, `SELECT * FROM client_traffic_usage ORDER BY client_id`, `SELECT * FROM client_contribution_watermarks`}
	before := [][][]any{}
	for _, q := range queries {
		before = append(before, read(q))
	}
	upgrade, err := app.RunControllerMigrations(ctx, db)
	if err != nil || !reflect.DeepEqual(upgrade.Applied, []core.AppliedMigration{{Version: 2016, Name: "add_client_b_fixed_cycle"}}) {
		t.Fatal(upgrade, err)
	}
	for i, q := range queries {
		if !reflect.DeepEqual(before[i], read(q)) {
			t.Fatal("migration changed legacy rows", q)
		}
	}
	var plans, state int
	if err = db.QueryRow(`SELECT count(*) FROM client_quota_policies WHERE reset_policy IS NOT NULL OR recent_reset_policy IS NOT NULL`).Scan(&plans); err != nil {
		t.Fatal(err)
	}
	db.QueryRow(`SELECT count(*) FROM client_cycle_state`).Scan(&state)
	if plans != 0 || state != 0 {
		t.Fatal("migration invented plan/progress")
	}
	db.Close()
	db, err = app.OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	again, err := app.RunControllerMigrations(ctx, db)
	if err != nil || len(again.Applied) != 0 || again.CurrentVersion != 3008 {
		t.Fatal(again, err)
	}
	for i, q := range queries {
		if !reflect.DeepEqual(before[i], read(q)) {
			t.Fatal("reopening changed legacy rows", q)
		}
	}
	if directory := os.Getenv("WORKER_CYCLE_PROOF_EVIDENCE_DIR"); directory != "" {
		db.Close()
		raw, err := os.ReadFile(cfg.DatabasePath)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(directory, "worker-old18-upgraded.db"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}

}
