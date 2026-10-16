package telemetry_test

import (
	"context"
	"fmt"
	"github.com/wcyws/xui/internal/controller/dashboard"
	core "github.com/wcyws/xui/internal/controller/store/core"
	snapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"net"
	"os"
	"testing"
	"time"
)

func TestProxyProbePersistedScheduleAndSelectionVersion(t *testing.T) {
	ctx := context.Background()
	db := openSnapshotControllerDB(t)
	seedSnapshotNode(t, db, "probe-node")
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	now := time.Now().UTC()
	selection := telemetry.ProbeSelection{NodeID: "probe-node", InboundID: "one", ClientID: "existing", Advertised: telemetry.ProbeAdvertised{Host: "example.com", Port: 443}}
	other := selection
	other.InboundID = "two"
	rows, err := repo.ReplaceProbeSelections(ctx, "probe-node", []telemetry.ProbeSelection{selection, other}, now)
	if err != nil {
		t.Fatal(err)
	}
	if rows[1].NextDue.Sub(rows[0].NextDue) != 5*time.Second {
		t.Fatal(rows)
	}
	claimed, err := repo.ClaimProbe(ctx, rows[0], now, false)
	if err != nil || !claimed {
		t.Fatal(claimed, err)
	}
	rows, err = repo.ListProbeSelections(ctx, "probe-node")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.ClaimProbe(ctx, rows[0], now.Add(9*time.Minute), false); err != nil || ok {
		t.Fatal("early replay", ok, err)
	}
	result := telemetry.ProbeResult{SelectionVersion: rows[0].Version, NodeID: selection.NodeID, InboundID: selection.InboundID, ClientID: selection.ClientID, AttemptAt: now, ObservedAt: now, State: "success"}
	if err := repo.SaveProbeResult(ctx, result); err != nil {
		t.Fatal(err)
	}
	// Reconstruct the repository over the same actual database, preserving due/time.
	repo = snapshots.NewRepository(db, core.NewTransactor(db))
	got, err := repo.ListProbeSelections(ctx, "probe-node")
	if err != nil || got[0].Result == nil || !got[0].NextDue.Equal(now.Add(10*time.Minute)) {
		t.Fatal(got, err)
	}
	selection.Advertised.Port = 8443
	rows, err = repo.ReplaceProbeSelections(ctx, "probe-node", []telemetry.ProbeSelection{selection, other}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.SaveProbeResult(ctx, result); err != nil {
		t.Fatal(err)
	}
	got, _ = repo.ListProbeSelections(ctx, "probe-node")
	if got[0].Result != nil || got[0].Version == result.SelectionVersion {
		t.Fatal("late old choice overwrote new choice", got)
	}
	if ok, err := repo.ClaimProbe(ctx, rows[0], now, true); err != nil || !ok {
		t.Fatal(ok, err)
	}
	rows, _ = repo.ListProbeSelections(ctx, "probe-node")
	result.SelectionVersion = rows[0].Version
	result.AttemptAt = now
	result.ObservedAt = now.Add(-13 * time.Minute)
	repo.SaveProbeResult(ctx, result)
	cards := &dashboard.NodeCards{Probes: repo, Candidates: func(context.Context, string) ([]telemetry.ProbeCandidate, error) { return nil, nil }}
	view, err := cards.GetSelections(ctx, "probe-node")
	if err != nil || view[0].Result.State != "stale" {
		t.Fatal(view, err)
	}
	stored, _ := repo.ListProbeSelections(ctx, "probe-node")
	if stored[0].Result.State != "success" {
		t.Fatal("GET mutated persisted observation")
	}
	empty, err := repo.ReplaceProbeSelections(ctx, "probe-node", []telemetry.ProbeSelection{}, now)
	if err != nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
}

func TestProxyProbeRestartSpacingCancellation(t *testing.T) {
	db := openSnapshotControllerDB(t)
	seedSnapshotNode(t, db, "probe-node")
	repo := snapshots.NewRepository(db, core.NewTransactor(db))
	now := time.Now().UTC()
	a := telemetry.ProbeSelection{NodeID: "probe-node", InboundID: "one", ClientID: "existing", Advertised: telemetry.ProbeAdvertised{Host: "example.com", Port: 443}}
	b := a
	b.InboundID = "two"
	rows, err := repo.ReplaceProbeSelections(context.Background(), "probe-node", []telemetry.ProbeSelection{a, b}, now.Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := repo.ClaimProbe(context.Background(), rows[0], now, true); err != nil || !ok {
		t.Fatal(ok, err)
	}
	// A fresh process must respect the first ingress's persisted attempt before
	// claiming the second, including when shutdown happens in that spacing wait.
	prober := &telemetry.ProxyProber{Repository: repo}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := prober.Check(ctx, "probe-node", false); err == nil {
		t.Fatal("cancelled spacing returned success")
	}
	got, err := repo.ListProbeSelections(context.Background(), "probe-node")
	if err != nil || got[1].AttemptAt != nil {
		t.Fatal("restart claimed second ingress before five seconds", got, err)
	}
}

func TestProxyProbeOfficialClientCancellation(t *testing.T) {
	if _, err := os.Stat(telemetry.ProxyProbeBinary); err != nil {
		t.Skip("requires packaged official Xray v26.7.28")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		conn, err := listener.Accept()
		if err == nil {
			defer conn.Close()
			<-stop
		}
	}()
	targetPort := listener.Addr().(*net.TCPAddr).Port
	temp := t.TempDir()
	t.Setenv("TMPDIR", temp)
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	result := telemetry.ExecuteProxyProbe(ctx, func(_ context.Context, _ telemetry.ProbeSelection, port int) (telemetry.ProbeInput, error) {
		// The real child reaches a local SOCKS peer that deliberately holds the
		// handshake until cancellation; no external target is contacted.
		config := fmt.Sprintf(`{"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"socks","settings":{"auth":"noauth"}}],"outbounds":[{"protocol":"socks","settings":{"servers":[{"address":"127.0.0.1","port":%d}]}}]}`, port, targetPort)
		return telemetry.ProbeInput{Config: []byte(config)}, nil
	}, telemetry.ProbeSelection{})
	if result.State == "success" || ctx.Err() == nil || time.Since(start) > 2*time.Second {
		t.Fatal(result, time.Since(start))
	}
	files, err := os.ReadDir(temp)
	if err != nil || len(files) != 0 {
		t.Fatal("sensitive client config not removed", files, err)
	}
}
