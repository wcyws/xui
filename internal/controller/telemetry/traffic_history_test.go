//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/sshtransport"
	core "github.com/wcyws/xui/internal/controller/store/core"
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	ledger "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"modernc.org/sqlite"
)

func TestTrafficHistoryStagesKeepIndependentFacts(t *testing.T) {
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	seedSnapshotClient(t, db, "complete-client")
	seedSnapshotNode(t, db, "history-node")
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	l := ledger.NewContributionRepository(db)
	sync := &completeSync{}
	runner := &pollSnapshotRunner{}
	poll := telemetry.NewCompleteNodeSnapshotPoller(runner, telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(l, sync)), repo).WithTrafficHistory(repo)
	run := func(up int64) error {
		runner.result = sshtransport.CommandResult{Stdout: completeRaw("history-node", up, nil, nil)}
		_, err := poll.PollNode(ctx, "history-node")
		return err
	}
	count := func() int {
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM node_traffic_history`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := run(9007199254741107); err != nil {
		t.Fatal(err)
	}
	if err := run(9007199254741107); err != nil {
		t.Fatal(err)
	}
	if count() != 2 {
		t.Fatal("repeat receptions deduplicated")
	}
	db.Exec(`CREATE TRIGGER history_abort BEFORE INSERT ON node_traffic_history BEGIN SELECT RAISE(ABORT,'real history abort'); END`)
	err := run(9007199254741127)
	var sqlCause *sqlite.Error
	if err == nil || !errors.As(err, &sqlCause) || !strings.Contains(err.Error(), "traffic history save stage") {
		t.Fatal(err)
	}
	latest, _ := repo.GetObservation(ctx, "history-node")
	booked, _ := l.GetClientLedger(ctx, "complete-client")
	if !bytes.Equal(latest.Raw, runner.result.Stdout) || booked.Usage.LifetimeUplink != 9007199254741127 || count() != 2 || sync.calls != 3 {
		t.Fatal("history failure lost independent success")
	}
	db.Exec(`DROP TRIGGER history_abort`)
	db.Exec(`CREATE TRIGGER history_f11_abort BEFORE UPDATE ON client_traffic_usage BEGIN SELECT RAISE(ABORT,'real F11 abort'); END`)
	if err := run(9007199254741147); err == nil || !errors.As(err, &sqlCause) {
		t.Fatal(err)
	}
	if count() != 3 {
		t.Fatal("F11 failure suppressed history")
	}
	db.Exec(`DROP TRIGGER history_f11_abort`)
	sync.err = errors.New("real F12 seam cause")
	if err := run(9007199254741147); !errors.Is(err, sync.err) {
		t.Fatal(err)
	}
	if count() != 4 {
		t.Fatal("F12 failure suppressed history")
	}
	sync.err = nil
	runner.err = errors.New("transport disconnected")
	poll.PollNode(ctx, "history-node")
	runner.err = nil
	runner.result = sshtransport.CommandResult{Stdout: []byte("not JSON")}
	poll.PollNode(ctx, "history-node")
	if count() != 4 {
		t.Fatal("failed source invented points")
	}
	page, err := repo.QueryTraffic(ctx, "history-node", telemetry.TrafficRange{From: time.Now().Add(-time.Hour), To: time.Now().Add(time.Hour), Limit: 500})
	if err != nil || len(page.Samples) != 4 {
		t.Fatal(page, err)
	}
	for _, sample := range page.Samples {
		if _, err := telemetry.ParseNodeSnapshot(sample.Raw); err != nil {
			t.Fatal(err)
		}
	}
}
