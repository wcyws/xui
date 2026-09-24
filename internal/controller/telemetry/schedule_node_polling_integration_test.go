//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"database/sql"
	"log"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/clients"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	store "github.com/wcyws/xui/internal/controller/store/core"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertelemetry "github.com/wcyws/xui/internal/controller/telemetry"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

const (
	failedScheduleNodeID = "node-poll-bad"
	newScheduleNodeID    = "node-poll-new"
)

type scheduleSyncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *scheduleSyncBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(data)
}

func (b *scheduleSyncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

func TestScheduleNodePollingRealTwoNodesAndDefaultInterval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	goodRoot, _, _, _ := preparePollIntegrationNode(t)
	badRoot, badConfig, _, _ := preparePollIntegrationNode(t)
	goodServer := startPollIntegrationSSH(t, goodRoot)
	defer goodServer.close()
	badServer := startPollIntegrationSSH(t, badRoot)
	defer badServer.close()
	if err := os.Rename(badConfig, badConfig+".disabled"); err != nil {
		t.Fatal(err)
	}

	controllerDB := openSnapshotControllerDB(t)
	seedSnapshotClient(t, controllerDB, "client-disabled")
	seedSnapshotClient(t, controllerDB, "client-unbound")
	manager := newPollIntegrationManager(t, controllerDB, goodServer)
	defer manager.Close()
	persistScheduleNode(t, controllerDB, badServer, failedScheduleNodeID)
	source := storenodes.NewRepository(controllerDB, nil)
	listed, err := source.List(ctx, controllernodes.NodeFilter{})
	if err != nil || len(listed) != 2 || listed[0].ID != failedScheduleNodeID || listed[1].ID != pollIntegrationNodeID {
		t.Fatalf("actual persisted Node list=%+v, err=%v", listed, err)
	}
	bindings := storeclients.NewRepository(controllerDB, store.NewTransactor(controllerDB))
	if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: pollIntegrationNodeID, ClientID: "client-disabled", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	ledger := storetraffic.NewContributionRepository(controllerDB)
	poller := controllertelemetry.NewNodeSnapshotPoller(manager, controllertelemetry.NewNodeSnapshotStore(ledger))
	scheduler := controllertelemetry.NewNodePollingScheduler(source, poller)
	var logs scheduleSyncBuffer
	oldLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer func() {
		slog.SetDefault(oldLogger)
		log.SetOutput(os.Stderr)
	}()

	started := time.Now()
	if err := scheduler.ScheduleNodePolling(ctx); err != nil {
		t.Fatalf("start real polling: %v", err)
	}
	waitScheduleSSHExecs(t, goodServer, badServer, 1, 1, 10*time.Second)
	waitScheduleLedger(t, ledger, "client-disabled", pollIntegrationLarge, 23, 5*time.Second)
	firstLedger := readSnapshotLedger(t, ledger, "client-disabled")
	if len(firstLedger.Watermarks) != 1 || firstLedger.Watermarks[0].NodeID != pollIntegrationNodeID || firstLedger.Watermarks[0].UplinkHighWatermark != pollIntegrationLarge {
		t.Fatalf("F05 committed watermark=%+v", firstLedger.Watermarks)
	}
	views, err := controllertraffic.NewClientNodeReader(bindings, ledger).ListClientNodes(ctx, "client-disabled")
	if err != nil || len(views) != 1 || views[0].Binding.Enabled || views[0].BookedLifetime == nil || views[0].BookedLifetime.UplinkHighWatermark != pollIntegrationLarge {
		t.Fatalf("F07 committed bound view=%+v, err=%v", views, err)
	}
	waitScheduleLog(t, &logs, failedScheduleNodeID, 1, 5*time.Second)
	if time.Since(started) >= 30*time.Second {
		t.Fatalf("first round did not begin immediately: elapsed=%v", time.Since(started))
	}
	persistScheduleNode(t, controllerDB, badServer, newScheduleNodeID)
	listed, err = source.List(ctx, controllernodes.NodeFilter{})
	if err != nil || len(listed) != 3 || listed[1].ID != newScheduleNodeID {
		t.Fatalf("dynamically persisted Node list=%+v, err=%v", listed, err)
	}

	waitScheduleSSHExecs(t, goodServer, badServer, 2, 3, 35*time.Second)
	if elapsed := time.Since(started); elapsed < 29*time.Second {
		t.Fatalf("second round preceded fixed 30-second interval: %v", elapsed)
	}
	waitScheduleLog(t, &logs, failedScheduleNodeID, 2, 5*time.Second)
	waitScheduleLog(t, &logs, newScheduleNodeID, 1, 5*time.Second)
	time.Sleep(time.Second) // Let the successful second SSH command finish before reading unchanged B.
	secondLedger := readSnapshotLedger(t, ledger, "client-disabled")
	assertSnapshotUsage(t, secondLedger, pollIntegrationLarge, 23)
	if len(secondLedger.Watermarks) != 1 || !secondLedger.Watermarks[0].ReceivedAt.Equal(firstLedger.Watermarks[0].ReceivedAt) || !secondLedger.Usage.ReceivedAt.Equal(firstLedger.Usage.ReceivedAt) {
		t.Fatalf("repeat cumulative snapshot changed F05 watermark/usage time: first=%+v second=%+v", firstLedger, secondLedger)
	}
	if got := logs.String(); strings.Count(got, "NODE_POLL_SCHEDULE") < 3 || strings.Count(got, "phase=poll") < 3 || strings.Count(got, "node_id="+failedScheduleNodeID) < 2 || !strings.Contains(got, "node_id="+newScheduleNodeID) || !strings.Contains(got, "cause=\"poll node \\\""+failedScheduleNodeID+"\\\" snapshot: sshtransport.Run: SSH_RUN: SSH command execution failed") || !strings.Contains(got, "Process exited with status 1") {
		t.Fatalf("real CLI failure diagnostics did not preserve node/cause: %s", got)
	}

	cancel()
	goodBefore, badBefore := goodServer.execCount(), badServer.execCount()
	time.Sleep(31 * time.Second)
	if goodServer.execCount() != goodBefore || badServer.execCount() != badBefore {
		t.Fatalf("polling continued after original context cancellation: good=%d->%d bad=%d->%d", goodBefore, goodServer.execCount(), badBefore, badServer.execCount())
	}
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-disabled"), pollIntegrationLarge, 23)
	t.Logf("PASS initial two persisted Nodes plus dynamic third, two isolated Agent/CLI roots, authenticated SSH execs good=%d bad=%d, default interval >=30s, F05/F07 committed B, repeat unchanged, cancellation stopped", goodBefore, badBefore)
}

func persistScheduleNode(t *testing.T, db *sql.DB, server *pollIntegrationSSHServer, nodeID string) {
	t.Helper()
	host, portText, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	repo := storenodes.NewRepository(db, store.NewTransactor(db))
	if _, err := repo.Create(context.Background(), controllernodes.Node{ID: nodeID, Alias: nodeID, Host: host, SSHPort: port, CredentialID: "poll-credential"}); err != nil {
		t.Fatalf("persist Node %q: %v", nodeID, err)
	}
}

func waitScheduleSSHExecs(t *testing.T, good, bad *pollIntegrationSSHServer, wantGood, wantBad int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for good.execCount() < wantGood || bad.execCount() < wantBad {
		if time.Now().After(deadline) {
			t.Fatalf("real SSH execs good=%d/%d bad=%d/%d", good.execCount(), wantGood, bad.execCount(), wantBad)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitScheduleLedger(t *testing.T, repo *storetraffic.ContributionRepository, clientID string, up, down int64, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		ledger, err := repo.GetClientLedger(context.Background(), clientID)
		if err == nil && ledger.Usage != nil && ledger.Usage.LifetimeUplink == up && ledger.Usage.LifetimeDownlink == down {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("F05 ledger never received expected B %d/%d: %+v, err=%v", up, down, ledger, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitScheduleLog(t *testing.T, logs *scheduleSyncBuffer, nodeID string, count int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for strings.Count(logs.String(), "node_id="+nodeID) < count {
		if time.Now().After(deadline) {
			t.Fatalf("real CLI failure logs=%s", logs.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
