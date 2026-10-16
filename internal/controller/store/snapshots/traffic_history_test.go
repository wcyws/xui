package snapshots_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

func TestTrafficHistoryTimeKeysetAndReopen(t *testing.T) {
	ctx := context.Background()
	db, path := openSnapshotDB(t)
	seedSnapshotNode(t, db, "history-node")
	repo := snapshots.NewRepository(db, nil)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	insert := func(at time.Time) {
		t.Helper()
		if err := repo.InsertTrafficSample(ctx, telemetry.SavedNodeObservation{NodeID: "history-node", ReceivedAt: at, Raw: []byte("original raw")}); err != nil {
			t.Fatal(err)
		}
	}
	insert(base.Add(100 * time.Millisecond))
	insert(base)
	insert(base.Add(100 * time.Millisecond))
	insert(base.Add(time.Second))
	q := telemetry.TrafficRange{From: base, To: base.Add(time.Second), Limit: 1}
	p, err := repo.QueryTraffic(ctx, "history-node", q)
	if err != nil || len(p.Samples) != 1 || p.Samples[0].SampleID != 2 || p.Next == nil {
		t.Fatal(p, err)
	}
	// A new backdated reception is absent from this snapshot, present on reread.
	insert(base.Add(50 * time.Millisecond))
	upper := p.UpperID
	q.UpperID = &upper
	q.After = p.Next
	p2, err := repo.QueryTraffic(ctx, "history-node", q)
	if err != nil || p2.Samples[0].SampleID != 1 || p2.Next == nil {
		t.Fatal(p2, err)
	}
	q.After = p2.Next
	p3, err := repo.QueryTraffic(ctx, "history-node", q)
	if err != nil || p3.Samples[0].SampleID != 3 || p3.Next != nil {
		t.Fatal(p3, err)
	}
	q.UpperID = nil
	q.After = nil
	q.Limit = 500
	before, err := repo.QueryTraffic(ctx, "history-node", q)
	if err != nil || len(before.Samples) != 4 {
		t.Fatal(before, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openReopenedSnapshotDB(t, path)
	defer reopened.Close()
	after, err := snapshots.NewRepository(reopened, nil).QueryTraffic(ctx, "history-node", q)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal(after, err)
	}
}
