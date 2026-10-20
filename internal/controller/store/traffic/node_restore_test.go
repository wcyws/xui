package traffic_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	contract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/app"
	store "github.com/wcyws/xui/internal/controller/store/traffic"
)

func TestNodeRestoreCoordinatesUseOriginalLedgerAndOlderController(t *testing.T) {
	ctx := context.Background()
	db := openControllerDB(t, filepath.Join(t.TempDir(), "center.db"))
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := store.NewContributionRepository(db)
	snapshot := func(up, down int64) contract.TrafficContributionSnapshot {
		return contract.TrafficContributionSnapshot{NodeID: "wren-restore", Source: "persisted_node_counters", Clients: []contract.DirectionalTrafficObservation{{ScopeID: "finch", UplinkTotal: up, DownlinkTotal: down, UpdatedAt: time.Now().UTC()}}}
	}
	old := snapshot(181, 293)
	if _, err := repo.IngestClientContributions(ctx, old); err != nil {
		t.Fatal(err)
	}
	start := snapshot(109, 307)
	result, err := repo.IngestClientContributions(ctx, start)
	if err != nil || len(result.Updates) != 1 || result.Updates[0].UplinkDelta != 0 || result.Updates[0].DownlinkDelta != 14 {
		t.Fatalf("candidate real catchup: %+v %v", result, err)
	}
	basis, err := repo.PrepareNodeRestoreBasis(ctx, "restore-wren", strings.Repeat("b", 64), start)
	if err != nil {
		t.Fatal(err)
	}
	restored := snapshot(126, 336)
	restored.Recovery = &basis
	result, err = repo.IngestClientContributions(ctx, restored)
	if err != nil || len(result.Updates) != 1 || result.Updates[0].UplinkDelta != 17 || result.Updates[0].DownlinkDelta != 29 {
		t.Fatalf("new real delta: %+v %v", result, err)
	}
	for _, late := range []contract.TrafficContributionSnapshot{old, start, restored} {
		result, err = repo.IngestClientContributions(ctx, late)
		if err != nil || len(result.Updates) != 0 {
			t.Fatalf("duplicate/old late: %+v %v", result, err)
		}
	}
	// A Controller view predating the restore has only W_old. Its original pure
	// F11 consumes the Node-carried basis without a later central Task or map.
	older := openControllerDB(t, filepath.Join(t.TempDir(), "older-center.db"))
	if _, err := app.RunControllerMigrations(ctx, older); err != nil {
		t.Fatal(err)
	}
	oldRepo := store.NewContributionRepository(older)
	if _, err := oldRepo.IngestClientContributions(ctx, old); err != nil {
		t.Fatal(err)
	}
	result, err = oldRepo.IngestClientContributions(ctx, restored)
	if err != nil || len(result.Updates) != 1 || result.Updates[0].UplinkDelta != 17 || result.Updates[0].DownlinkDelta != 43 {
		t.Fatalf("older center pure F11: %+v %v", result, err)
	}
	result, err = oldRepo.IngestClientContributions(ctx, restored)
	if err != nil || len(result.Updates) != 0 {
		t.Fatalf("older duplicate: %+v %v", result, err)
	}
	var events, up, down int
	if err := db.QueryRow(`SELECT COUNT(*),SUM(uplink_delta),SUM(downlink_delta) FROM client_contribution_history`).Scan(&events, &up, &down); err != nil {
		t.Fatal(err)
	}
	if events != 3 || up != 198 || down != 336 {
		t.Fatalf("original history %d %d %d", events, up, down)
	}
}
