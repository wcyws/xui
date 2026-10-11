//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/sshtransport"
	core "github.com/wcyws/xui/internal/controller/store/core"
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	ledger "github.com/wcyws/xui/internal/controller/store/traffic"
	telemetry "github.com/wcyws/xui/internal/controller/telemetry"
	traffic "github.com/wcyws/xui/internal/controller/traffic"
	"modernc.org/sqlite"
)

type completeSync struct {
	calls int
	err   error
}

func (s *completeSync) SyncClientEligibility(_ context.Context, id string) (traffic.ClientEligibilitySyncResult, error) {
	s.calls++
	return traffic.ClientEligibilitySyncResult{ClientID: id}, s.err
}
func completeRaw(id string, up int64, trafficError any, confirmation any) []byte {
	section := func(v any) map[string]any {
		return map[string]any{"value": v, "duration_ns": int64(9007199254740995), "error": nil}
	}
	t := section(map[string]any{"node_id": id, "source": "persisted_node_counters", "node": nil, "clients": []any{map[string]any{"scope_id": "complete-client", "uplink_total": up, "downlink_total": 117, "cycle_usage": 29, "updated_at": "2021-04-05T06:07:08Z"}}, "inbounds": []any{}, "outbounds": nil})
	t["error"] = trafficError
	data := map[string]any{"schema_version": "snapshot.xui/v1", "system": section(map[string]any{"network": []any{}, "memory": map[string]any{"total_bytes": uint64(18446744073709551615), "available_bytes": uint64(9007199254740997), "used_bytes": 7}, "unavailable": map[string]string{"swap": "secret stderr /private"}}), "xray": section(map[string]any{}), "running_config": section(nil), "traffic": t, "certificates": section([]any{})}
	if confirmation != nil {
		data["runtime_confirmation"] = section(confirmation)
	}
	b, _ := json.Marshal(map[string]any{"type": "response", "request_id": "original-request", "ok": true, "data": data})
	return append(b, '\n')
}
func TestCompleteObservationStagesRealSQLite(t *testing.T) {
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	seedSnapshotClient(t, db, "complete-client")
	seedSnapshotNode(t, db, "complete-node")
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	l := ledger.NewContributionRepository(db)
	sync := &completeSync{}
	runner := &pollSnapshotRunner{}
	store := telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(l, sync))
	poll := telemetry.NewCompleteNodeSnapshotPoller(runner, store, repo)
	run := func(raw []byte) error {
		t.Helper()
		runner.result = sshtransport.CommandResult{Stdout: raw}
		_, err := poll.PollNode(ctx, "complete-node")
		return err
	}
	raw := completeRaw("complete-node", 9007199254741217, nil, nil)
	if err := run(raw); err != nil {
		t.Fatal(err)
	}
	saved, err := repo.GetObservation(ctx, "complete-node")
	if err != nil || !bytes.Equal(saved.Raw, raw) || sync.calls != 1 {
		t.Fatal(saved, err, sync.calls)
	}
	parsed, _ := telemetry.ParseNodeSnapshot(raw)
	again, _ := telemetry.ParseNodeSnapshot(saved.Raw)
	if !reflect.DeepEqual(parsed, again) {
		t.Fatal("raw parser mismatch")
	}
	view, err := telemetry.NewSavedObservationViewReader(repo)(ctx, "complete-node")
	if err != nil {
		t.Fatal(err)
	}
	if view.Traffic.Value.Clients[0].UplinkTotal != "9007199254741217" || view.System.Value.Memory.TotalBytes != "18446744073709551615" || view.System.DurationNS != "9007199254740995" || view.System.Value.Network == nil || len(*view.System.Value.Network) != 0 || view.RuntimeConfirmation != nil {
		t.Fatal(view)
	}
	if view.System.Value.Unavailable["swap"] != "unavailable" {
		t.Fatal("unsafe unavailable")
	}
	if _, err := db.Exec(`CREATE TRIGGER complete_save_abort BEFORE UPDATE ON node_observations BEGIN SELECT RAISE(ABORT,'complete save abort'); END`); err != nil {
		t.Fatal(err)
	}
	err = run(completeRaw("complete-node", 9007199254741227, nil, nil))
	var sqlCause *sqlite.Error
	if err == nil || !errors.As(err, &sqlCause) || !strings.Contains(err.Error(), "save stage") {
		t.Fatal(err)
	}
	unchanged, _ := repo.GetObservation(ctx, "complete-node")
	if !reflect.DeepEqual(saved, unchanged) {
		t.Fatal("lost old raw/time")
	}
	booked, _ := l.GetClientLedger(ctx, "complete-client")
	if booked.Usage.LifetimeUplink != 9007199254741227 || sync.calls != 2 {
		t.Fatal(booked, sync.calls)
	}
	// Both independent failures retain their stages and SQL causes, and the
	// original PollNode error result remains a zero observation.
	db.Exec(`CREATE TRIGGER complete_both_ingest_abort BEFORE UPDATE ON client_traffic_usage BEGIN SELECT RAISE(ABORT,'both ingest abort'); END`)
	runner.result = sshtransport.CommandResult{Stdout: completeRaw("complete-node", 9007199254741230, nil, nil)}
	zero, bothErr := poll.PollNode(ctx, "complete-node")
	if !reflect.DeepEqual(zero, telemetry.NodeObservation{}) || bothErr == nil || !strings.Contains(bothErr.Error(), "both ingest abort") || !strings.Contains(bothErr.Error(), "complete save abort") || !errors.As(bothErr, &sqlCause) {
		t.Fatal(zero, bothErr)
	}
	db.Exec(`DROP TRIGGER complete_both_ingest_abort`)
	db.Exec(`DROP TRIGGER complete_save_abort`)
	if _, err := db.Exec(`CREATE TRIGGER complete_ingest_abort BEFORE UPDATE ON client_traffic_usage BEGIN SELECT RAISE(ABORT,'complete ingest abort'); END`); err != nil {
		t.Fatal(err)
	}
	raw = completeRaw("complete-node", 9007199254741237, nil, nil)
	if err := run(raw); err == nil || !errors.As(err, &sqlCause) {
		t.Fatal(err)
	}
	saved, _ = repo.GetObservation(ctx, "complete-node")
	if !bytes.Equal(saved.Raw, raw) || sync.calls != 2 {
		t.Fatal("F11 failure suppressed save/F12", sync.calls)
	}
	db.Exec(`DROP TRIGGER complete_ingest_abort`)
	sync.err = errors.New("F12 original cause")
	raw = completeRaw("complete-node", 9007199254741237, nil, nil)
	if err := run(raw); !errors.Is(err, sync.err) || !strings.Contains(err.Error(), "after contribution commit") {
		t.Fatal(err)
	}
	saved, _ = repo.GetObservation(ctx, "complete-node")
	booked, _ = l.GetClientLedger(ctx, "complete-client")
	if !bytes.Equal(saved.Raw, raw) || booked.Usage.LifetimeUplink != 9007199254741237 {
		t.Fatal("lost committed/save facts")
	}
	sync.err = nil
	raw = completeRaw("complete-node", 0, "private traffic error", nil)
	if err := run(raw); err == nil {
		t.Fatal("traffic failure concealed")
	}
	saved, _ = repo.GetObservation(ctx, "complete-node")
	if !bytes.Equal(saved.Raw, raw) {
		t.Fatal("traffic failure erased other segments")
	}
	wrongConfirmation := map[string]any{"node_id": "other-target", "revision_id": "", "core_type": "", "core_version": "", "core_boot_id": "", "observed_at": "2026-01-02T03:04:05Z", "confirmed": false, "reason": "no_live_window", "limits": nil}
	if err := run(completeRaw("complete-node", 9007199254741247, nil, wrongConfirmation)); err == nil || !strings.Contains(err.Error(), "runtime confirmation target mismatch") {
		t.Fatal(err)
	}
	unchanged, _ = repo.GetObservation(ctx, "complete-node")
	booked, _ = l.GetClientLedger(ctx, "complete-client")
	if !reflect.DeepEqual(saved, unchanged) || booked.Usage.LifetimeUplink != 9007199254741247 {
		t.Fatal("runtime mismatch undid valid traffic")
	}
	if err := run(completeRaw("other-target", 0, nil, nil)); err == nil {
		t.Fatal("wrong traffic target accepted")
	}
	unchanged, _ = repo.GetObservation(ctx, "complete-node")
	if !reflect.DeepEqual(saved, unchanged) {
		t.Fatal("wrong traffic target saved")
	}
	// Older receive time must not replace a newer row; comparison uses parsed
	// timestamps, not RFC3339Nano lexical ordering.
	older := *saved
	older.ReceivedAt = saved.ReceivedAt.Add(-time.Second)
	older.Raw = []byte("old")
	if err := repo.UpsertObservation(ctx, older); err != nil {
		t.Fatal(err)
	}
	unchanged, _ = repo.GetObservation(ctx, "complete-node")
	if !reflect.DeepEqual(saved, unchanged) {
		t.Fatal("older receive overwrote latest")
	}
}
