//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	core "github.com/wcyws/xui/internal/controller/store/core"
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	ledger "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
	"sync/atomic"
	"testing"
	"time"
)

func TestManagementHealthIndependentPersistedObservation(t *testing.T) {
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	seedSnapshotNode(t, db, "health-node")
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	runner := &pollSnapshotRunner{}
	poll := telemetry.NewCompleteNodeSnapshotPoller(runner, telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger.NewContributionRepository(db), &completeSync{})), repo).WithManagementHealth(repo)
	now := time.Now().UTC().Add(-time.Second)
	run := func(coreHealthy any, stamp any, node string, sectionError any) {
		var envelope map[string]any
		decoder := json.NewDecoder(bytes.NewReader(completeRaw("health-node", 0, "traffic unavailable", nil)))
		decoder.UseNumber()
		if err := decoder.Decode(&envelope); err != nil {
			t.Fatal(err)
		}
		envelope["data"].(map[string]any)["management_health"] = map[string]any{"value": map[string]any{"node_id": node, "observed_at": stamp, "health": map[string]any{"db_healthy": true, "core_type": "xray", "core_healthy": coreHealthy}}, "duration_ns": 1, "error": sectionError}
		raw, _ := json.Marshal(envelope)
		runner.result = sshtransport.CommandResult{Stdout: raw}
		_, _ = poll.PollNode(ctx, "health-node")
	}
	run(true, now, "health-node", nil)
	got, err := repo.GetLatest(ctx, "health-node")
	if err != nil || got.State != telemetry.NodeSnapshotStateReady || !got.ObservedAt.Equal(now) {
		t.Fatal(got, err)
	}
	run(false, now.Add(time.Millisecond), "health-node", nil)
	got, err = repo.GetLatest(ctx, "health-node")
	if err != nil || got.State != telemetry.NodeSnapshotStateNotReady {
		t.Fatal(got, err)
	}
	for _, bad := range []struct {
		health  any
		stamp   any
		node    string
		failure any
	}{
		{true, now, "health-node", "probe failed"}, {true, now, "wrong-node", nil}, {true, time.Now().Add(time.Hour), "health-node", nil}, {nil, now, "health-node", nil}, {true, nil, "health-node", nil},
	} {
		run(true, now, "health-node", nil)
		run(bad.health, bad.stamp, bad.node, bad.failure)
		if got, err := repo.GetLatest(ctx, "health-node"); err == nil {
			t.Fatal("unknown retained readiness", got)
		}
	}
}

type concurrentHealthRunner struct {
	run func(context.Context) (sshtransport.CommandResult, error)
}

func (r concurrentHealthRunner) Run(ctx context.Context, _ string, _ string, _ []byte) (sshtransport.CommandResult, error) {
	return r.run(ctx)
}

func TestManagementManualAndScheduledPollCannotInvalidateNewerHealth(t *testing.T) {
	db := openSnapshotControllerDB(t)
	seedSnapshotNode(t, db, "health-node")
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	firstEntered := make(chan struct{})
	release := make(chan struct{})
	secondEntered := make(chan struct{})
	var calls atomic.Int32
	var envelope map[string]any
	decoder := json.NewDecoder(bytes.NewReader(completeRaw("health-node", 0, "traffic unavailable", nil)))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	envelope["data"].(map[string]any)["management_health"] = map[string]any{"value": map[string]any{"node_id": "health-node", "observed_at": time.Now().UTC(), "health": map[string]any{"db_healthy": true, "core_type": "xray", "core_healthy": true}}, "duration_ns": 1, "error": nil}
	raw, _ := json.Marshal(envelope)
	runner := concurrentHealthRunner{run: func(context.Context) (sshtransport.CommandResult, error) {
		if calls.Add(1) == 1 {
			close(firstEntered)
			<-release
			return sshtransport.CommandResult{}, errors.New("older transport failure")
		}
		close(secondEntered)
		return sshtransport.CommandResult{Stdout: raw}, nil
	}}
	poll := telemetry.NewCompleteNodeSnapshotPoller(runner, telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger.NewContributionRepository(db), &completeSync{})), repo).WithManagementHealth(repo)
	done := make(chan struct{}, 2)
	go func() { poll.PollNode(context.Background(), "health-node"); done <- struct{}{} }()
	<-firstEntered
	go func() { poll.PollNode(context.Background(), "health-node"); done <- struct{}{} }()
	select {
	case <-secondEntered:
		close(release)
		t.Fatal("overlapping manual/scheduled poll")
	case <-time.After(30 * time.Millisecond):
	}
	close(release)
	<-done
	<-done
	got, err := repo.GetLatest(context.Background(), "health-node")
	if err != nil || got.State != telemetry.NodeSnapshotStateReady {
		t.Fatal(got, err)
	}
}
