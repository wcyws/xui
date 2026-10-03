//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/controller/clients"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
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

type scheduleIngestCompletion struct {
	result controllertraffic.ContributionIngestResult
	err    error
}

// This observer forwards every call to the real F11 repository and signals
// only after its transaction has returned.
type scheduleNotifyingIngester struct {
	repository *storetraffic.ContributionRepository
	completed  chan scheduleIngestCompletion
}

type scheduleForbiddenRunner struct{ calls chan struct{} }

func (r *scheduleForbiddenRunner) Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error) {
	r.calls <- struct{}{}
	return sshtransport.CommandResult{}, errors.New("unexpected poll")
}

func (i *scheduleNotifyingIngester) IngestClientContributions(ctx context.Context, snapshot trafficcontract.TrafficContributionSnapshot) (controllertraffic.GlobalUsageUpdate, error) {
	result, err := i.repository.IngestClientContributions(ctx, snapshot)
	i.completed <- scheduleIngestCompletion{result: result, err: err}
	return controllertraffic.GlobalUsageUpdate{Ingested: err == nil, Contribution: result}, err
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
	ingester := &scheduleNotifyingIngester{repository: ledger, completed: make(chan scheduleIngestCompletion, 3)}
	poller := controllertelemetry.NewNodeSnapshotPoller(manager, controllertelemetry.NewNodeSnapshotStore(ingester))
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
	firstIngest := receiveScheduleIngest(t, ingester.completed)
	if firstIngest.err != nil || firstIngest.result.NodeID != pollIntegrationNodeID || len(firstIngest.result.Updates) != 2 {
		t.Fatalf("first real F11 completion=%+v, err=%v", firstIngest.result, firstIngest.err)
	}
	firstLedger := readSnapshotLedger(t, ledger, "client-disabled")
	assertSnapshotUsage(t, firstLedger, pollIntegrationLarge, 23)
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
	secondIngest := receiveScheduleIngest(t, ingester.completed)
	if secondIngest.err != nil || secondIngest.result.NodeID != pollIntegrationNodeID || len(secondIngest.result.Updates) != 0 {
		t.Fatalf("repeat real F11 completion=%+v, err=%v", secondIngest.result, secondIngest.err)
	}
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

func TestScheduleNodePollingRealRepositoryFirstListFailure(t *testing.T) {
	controllerDB := openSnapshotControllerDB(t)
	seedSnapshotNode(t, controllerDB, "list-malformed")
	if _, err := controllerDB.Exec(`UPDATE nodes SET created_at = ? WHERE id = ?`, "not-rfc3339", "list-malformed"); err != nil {
		t.Fatal(err)
	}
	runner := &scheduleForbiddenRunner{calls: make(chan struct{}, 1)}
	scheduler := controllertelemetry.NewNodePollingScheduler(
		storenodes.NewRepository(controllerDB, nil),
		controllertelemetry.NewNodeSnapshotPoller(runner, nil),
	)
	err := scheduler.ScheduleNodePolling(context.Background())
	var parseCause *time.ParseError
	if err == nil || !errors.As(err, &parseCause) || !strings.Contains(err.Error(), "parse_created_at") {
		t.Fatalf("synchronous real repository List failure lost timestamp cause: %v", err)
	}
	select {
	case <-runner.calls:
		t.Fatal("poll began after synchronous repository List failure")
	case <-time.After(50 * time.Millisecond):
	}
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

func receiveScheduleIngest(t *testing.T, completed <-chan scheduleIngestCompletion) scheduleIngestCompletion {
	t.Helper()
	select {
	case completion := <-completed:
		return completion
	case <-time.After(5 * time.Second):
		t.Fatal("real F11 repository did not complete")
		return scheduleIngestCompletion{}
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
