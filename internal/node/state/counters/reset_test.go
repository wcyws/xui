package counters

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/state/core"
)

func TestResetCycleAtomicPreservationAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.db")
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	repo := NewCounterRepo(db)
	scope := TrafficScope{Type: "node", ID: "node-a"}
	before := map[TrafficScope]TrafficCounter{}
	for _, s := range []TrafficScope{scope, {Type: "node", ID: "other"}, {Type: "client", ID: "client"}, {Type: "inbound", ID: "in"}, {Type: "outbound", ID: "out"}} {
		c, err := repo.AddDelta(s, TrafficDelta{Uplink: 101, Downlink: 203}, 304, 41, 43, "boot-original")
		if err != nil {
			t.Fatal(err)
		}
		before[s] = c
	}
	epoch := time.Date(2026, 10, 4, 1, 2, 3, 456789123, time.UTC)
	got, err := repo.ResetCycle(scope, epoch)
	if err != nil {
		t.Fatal(err)
	}
	want := before[scope]
	want.CycleUsage = 0
	want.UpdatedAt = epoch
	if got != want {
		t.Fatalf("reset=%+v want=%+v", got, want)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo = NewCounterRepo(db)
	for s, c := range before {
		if s == scope {
			c = want
		}
		got, err := repo.Get(s)
		if err != nil || got != c {
			t.Fatalf("reopen %v=%+v err=%v want=%+v", s, got, err, c)
		}
	}
	stamp, err := core.NewMetaRepository(db).GetMeta(NodeCycleEpochKey)
	if err != nil || stamp != epoch.Format(time.RFC3339Nano) {
		t.Fatalf("epoch=%s err=%v", stamp, err)
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_epoch BEFORE UPDATE ON node_meta WHEN NEW.key = 'traffic.node_cycle_epoch' BEGIN SELECT RAISE(ABORT, 'epoch-write-failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AddDelta(scope, TrafficDelta{Uplink: 5}, 5, 46, 43, "boot-original"); err != nil {
		t.Fatal(err)
	}
	beforeFailure, _ := repo.Get(scope)
	failed, err := repo.ResetCycle(scope, epoch.Add(time.Hour))
	if err == nil || !strings.Contains(err.Error(), "epoch-write-failure") || failed != (TrafficCounter{}) {
		t.Fatalf("rollback result=%+v err=%v", failed, err)
	}
	after, _ := repo.Get(scope)
	afterEpoch, _ := core.NewMetaRepository(db).GetMeta(NodeCycleEpochKey)
	if after != beforeFailure || afterEpoch != stamp {
		t.Fatalf("transaction did not preserve cycle+epoch: %+v %s", after, afterEpoch)
	}
	_, err = repo.ResetCycle(TrafficScope{Type: "node", ID: "missing"}, epoch)
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("missing counter: %v", err)
	}
	_, err = repo.Get(TrafficScope{Type: "node", ID: "missing"})
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatal("missing reset inserted a row")
	}
}
