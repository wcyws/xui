//go:build linux

package telemetry_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertelemetry "github.com/wcyws/xui/internal/controller/telemetry"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"golang.org/x/crypto/ssh"
	"modernc.org/sqlite"
)

const (
	pollIntegrationNodeID   = "node-poll-real"
	pollIntegrationUser     = "node-user"
	pollIntegrationPassword = "test-only-password"
	pollIntegrationLarge    = int64(9007199254740993)
)

func TestPollNodeRealSSHAgentCLIAndControllerLedger(t *testing.T) {
	ctx := context.Background()
	root, configPath, nodeDB, _ := preparePollIntegrationNode(t)
	server := startPollIntegrationSSH(t, root)
	defer server.close()
	controllerDB := openSnapshotControllerDB(t)
	seedSnapshotClient(t, controllerDB, "client-disabled")
	seedSnapshotClient(t, controllerDB, "client-unbound")
	manager := newPollIntegrationManager(t, controllerDB, server)
	defer manager.Close()
	bindings := storeclients.NewRepository(controllerDB, storecore.NewTransactor(controllerDB))
	if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: pollIntegrationNodeID, ClientID: "client-disabled", Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := bindings.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: pollIntegrationNodeID, ClientID: "client-unbound", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := controllerDB.Exec(`DELETE FROM node_client_bindings WHERE node_id=? AND client_id='client-unbound'`, pollIntegrationNodeID); err != nil {
		t.Fatal(err)
	}
	ledger := storetraffic.NewContributionRepository(controllerDB)
	poller := controllertelemetry.NewNodeSnapshotPoller(manager, controllertelemetry.NewNodeSnapshotStore(&recordingContributionIngester{repository: ledger}))

	first, err := poller.PollNode(ctx, pollIntegrationNodeID)
	if err != nil {
		t.Fatalf("first real SSH PollNode: %v", err)
	}
	if first.SchemaVersion != controllertelemetry.SnapshotSchemaVersion || !strings.HasPrefix(first.RequestID, "xnode-") || !bytes.Contains(first.Raw, []byte(first.RequestID)) {
		t.Fatalf("missing real CLI envelope: version=%q request=%q raw=%q", first.SchemaVersion, first.RequestID, first.Raw)
	}
	if first.Traffic.Error != nil || first.Traffic.Value.NodeID != pollIntegrationNodeID || first.Traffic.Value.Source != "persisted_node_counters" || len(first.Traffic.Value.Clients) != 2 || len(first.Traffic.Value.Inbounds) != 1 || len(first.Traffic.Value.Outbounds) != 1 || first.Traffic.Value.Node == nil {
		t.Fatalf("real five-section traffic = %+v / %v", first.Traffic.Value, first.Traffic.Error)
	}
	if first.RunningConfig.Error != nil {
		t.Fatalf("running_config failed before fixture fault: %s", *first.RunningConfig.Error)
	}
	if len(first.Xray.Value.Unavailable) == 0 || len(first.System.Value.Unavailable) == 0 {
		t.Fatalf("isolated node should retain independent source unavailable details: xray=%+v system=%+v", first.Xray, first.System)
	}
	if first.System.DurationNS < 0 || first.Xray.DurationNS < 0 || first.RunningConfig.DurationNS < 0 || first.Traffic.DurationNS < 0 || first.Certificates.DurationNS < 0 {
		t.Fatalf("negative source duration in real observation: %+v", first)
	}
	var hostKeyRows int
	if err := controllerDB.QueryRow(`SELECT COUNT(*) FROM node_ssh_host_keys WHERE node_id = ?`, pollIntegrationNodeID).Scan(&hostKeyRows); err != nil || hostKeyRows != 1 {
		t.Fatalf("persistent host key rows=%d, err=%v", hostKeyRows, err)
	}
	var policyRows int
	if err := controllerDB.QueryRow(`SELECT COUNT(*) FROM client_quota_policies`).Scan(&policyRows); err != nil || policyRows != 0 {
		t.Fatalf("unexpected policy rows=%d, err=%v", policyRows, err)
	}
	oldTime := time.Date(2020, 1, 2, 3, 4, 5, 6, time.UTC)
	for _, row := range first.Traffic.Value.Clients {
		if !row.UpdatedAt.Equal(oldTime) {
			t.Fatalf("lost per-row UpdatedAt for %s: %v", row.ScopeID, row.UpdatedAt)
		}
	}
	disabled := readSnapshotLedger(t, ledger, "client-disabled")
	assertSnapshotUsage(t, disabled, pollIntegrationLarge, 23)
	if len(disabled.Watermarks) != 1 || !disabled.Watermarks[0].SourceUpdatedAt.Equal(oldTime) || !disabled.Watermarks[0].ReceivedAt.After(oldTime.Add(90*time.Second)) {
		t.Fatalf("old disabled watermark: %+v", disabled.Watermarks)
	}
	unbound := readSnapshotLedger(t, ledger, "client-unbound")
	assertSnapshotUsage(t, unbound, 7, 9)
	var bookedRows int
	if err := controllerDB.QueryRow(`SELECT COUNT(*) FROM client_contribution_watermarks`).Scan(&bookedRows); err != nil || bookedRows != 2 {
		t.Fatalf("booked rows=%d, err=%v; Node/inbound/outbound observations must not become B contributions", bookedRows, err)
	}
	reader := controllertraffic.NewClientNodeReader(bindings, ledger)
	disabledNodes, err := reader.ListClientNodes(ctx, "client-disabled")
	if err != nil || len(disabledNodes) != 1 || disabledNodes[0].Binding.Enabled || disabledNodes[0].BookedLifetime == nil || disabledNodes[0].BookedLifetime.UplinkHighWatermark != pollIntegrationLarge {
		t.Fatalf("F07 disabled view=%+v, err=%v", disabledNodes, err)
	}
	unboundNodes, err := reader.ListClientNodes(ctx, "client-unbound")
	if err != nil || len(unboundNodes) != 0 {
		t.Fatalf("F07 unbound view=%+v, err=%v", unboundNodes, err)
	}

	if _, err := nodeDB.Exec(`DROP TABLE running_config`); err != nil {
		t.Fatal(err)
	}
	_, runningCause := stateslots.NewRunningConfigRepo(nodeDB).Get()
	if runningCause == nil || !strings.Contains(runningCause.Error(), "no such table: running_config") {
		t.Fatalf("real running_config source cause=%v", runningCause)
	}
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET uplink_total=8 WHERE scope_type='client' AND scope_id='client-unbound'`); err != nil {
		t.Fatal(err)
	}
	second, err := poller.PollNode(ctx, pollIntegrationNodeID)
	if err != nil || second.RequestID == first.RequestID || second.RunningConfig.Error == nil || *second.RunningConfig.Error != runningCause.Error() || second.Traffic.Error != nil {
		t.Fatalf("real running_config failure must preserve successful traffic: running=%+v traffic=%+v request=%q err=%v", second.RunningConfig, second.Traffic, second.RequestID, err)
	}
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-disabled"), pollIntegrationLarge, 23)
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-unbound"), 8, 9)
	repeated, err := poller.PollNode(ctx, pollIntegrationNodeID)
	if err != nil || repeated.RequestID == second.RequestID {
		t.Fatalf("repeat PollNode=%+v, %v", repeated, err)
	}
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-unbound"), 8, 9)
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET uplink_total=100, downlink_total=1, updated_at='2019-01-01T00:00:00Z' WHERE scope_type='client' AND scope_id='client-disabled'`); err != nil {
		t.Fatal(err)
	}
	older, err := poller.PollNode(ctx, pollIntegrationNodeID)
	if err != nil || older.Traffic.Value.Clients[0].UplinkTotal != 100 {
		t.Fatalf("older PollNode=%+v, %v", older.Traffic.Value.Clients, err)
	}
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-disabled"), pollIntegrationLarge, 23)
	if _, err := controllerDB.Exec(`CREATE TRIGGER reject_unbound_update BEFORE UPDATE ON client_contribution_watermarks WHEN NEW.client_id='client-unbound' BEGIN SELECT RAISE(ABORT, 'ledger write failed'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET uplink_total=?, downlink_total=24 WHERE scope_type='client' AND scope_id='client-disabled'`, pollIntegrationLarge+10); err != nil {
		t.Fatal(err)
	}
	if _, err := nodeDB.Exec(`UPDATE traffic_counters SET uplink_total=9 WHERE scope_type='client' AND scope_id='client-unbound'`); err != nil {
		t.Fatal(err)
	}
	failedLedgerObservation, err := poller.PollNode(ctx, pollIntegrationNodeID)
	if err == nil || !reflect.DeepEqual(failedLedgerObservation, controllertelemetry.NodeObservation{}) {
		t.Fatalf("F11 failure observation=%+v, err=%v", failedLedgerObservation, err)
	}
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		t.Fatalf("lost F11 SQLite cause: %v", err)
	}
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-disabled"), pollIntegrationLarge, 23)
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-unbound"), 8, 9)

	// The remote CLI now fails to load its only canonical config. It still runs
	// through the authenticated SSH session and must not book the successful old traffic.
	if err := os.Rename(configPath, configPath+".disabled"); err != nil {
		t.Fatal(err)
	}
	failed, err := poller.PollNode(ctx, pollIntegrationNodeID)
	if err == nil || !reflect.DeepEqual(failed, controllertelemetry.NodeObservation{}) {
		t.Fatalf("real remote failure=%+v, %v", failed, err)
	}
	var exitErr *ssh.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("lost remote SSH exit cause: %v", err)
	}
	assertSnapshotUsage(t, readSnapshotLedger(t, ledger, "client-disabled"), pollIntegrationLarge, 23)
	if server.execCount() != 6 {
		t.Fatalf("actual remote exec count=%d, want 6", server.execCount())
	}
	t.Logf("PASS real processes: xnode-agent chroot, xnode SSH execs=%d; canonical config mode=0600; hostkey persisted; request IDs=%s/%s", server.execCount(), first.RequestID, second.RequestID)
}

func preparePollIntegrationNode(t *testing.T) (root, configPath string, db *sql.DB, stop func()) {
	t.Helper()
	root = t.TempDir()
	for _, rel := range []string{"etc/xui/agent", "var/lib/xui", "run/xui", "usr/local/bin"} {
		if err := os.MkdirAll(filepath.Join(root, rel), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	configPath = filepath.Join(root, "etc/xui/agent/config.json")
	config := `{"traffic_interval":"1h","state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/run/xui/agent.sock","core":{"type":"xray","api_address":"127.0.0.1:10085"}}`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(configPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("canonical config permission=%v, %v", info, err)
	}
	buildPollIntegrationBinary(t, root, "xnode")
	buildPollIntegrationBinary(t, root, "xnode-agent")
	nodeDBPath := filepath.Join(root, "var/lib/xui/state.db")
	var err error
	db, err = statecore.OpenStateDB(nodeDBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := statecore.NewMetaRepository(db).SetMeta(statecore.NodeIDMetaKey, pollIntegrationNodeID); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		kind, id string
		up, down int64
	}{
		{"node", pollIntegrationNodeID, 1000, 2000},
		{"client", "client-disabled", pollIntegrationLarge, 23},
		{"client", "client-unbound", 7, 9},
		{"inbound", "inbound-a", 300, 400},
		{"outbound", "outbound-a", 500, 600},
	} {
		if _, err := counters.NewCounterRepo(db).AddDelta(counters.TrafficScope{Type: row.kind, ID: row.id}, counters.TrafficDelta{Uplink: row.up, Downlink: row.down}, 0, row.up, row.down, "boot-1"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`UPDATE traffic_counters SET updated_at='2020-01-02T03:04:05.000000006Z' WHERE scope_type='client'`); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sudo", "-n", "chroot", "--userspec="+strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid()), root, "/usr/local/bin/xnode-agent")
	var agentOutput bytes.Buffer
	cmd.Stdout, cmd.Stderr = &agentOutput, &agentOutput
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	stop = func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Errorf("isolated Agent did not stop after SIGTERM; output=%s", agentOutput.String())
		}
	}
	t.Cleanup(stop)
	socketPath := filepath.Join(root, "run/xui/agent.sock")
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(socketPath); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("Agent stopped before socket: %v; output=%s", err, agentOutput.String())
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("Agent socket did not start; output=%s", agentOutput.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
	return
}

func buildPollIntegrationBinary(t *testing.T, root, name string) {
	t.Helper()
	projectRoot, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/usr/local/go/bin/go", "build", "-o", filepath.Join(root, "usr/local/bin", name), "./cmd/"+name)
	cmd.Dir = projectRoot
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", name, err, output)
	}
}

func newPollIntegrationManager(t *testing.T, db *sql.DB, server *pollIntegrationSSHServer) *sshtransport.ConnectionManager {
	t.Helper()
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x4a}, 32))
	if codecResult.IsErr() {
		t.Fatal(codecResult.Err())
	}
	codec := codecResult.Value()
	secret := codec.Encode([]byte(pollIntegrationPassword))
	if secret.IsErr() {
		t.Fatal(secret.Err())
	}
	credentialRepo := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	if _, err := credentialRepo.Create(context.Background(), controllercredentials.SSHCredential{ID: "poll-credential", Name: "poll-credential", Kind: controllercredentials.CredentialKindPassword, Username: pollIntegrationUser, EncryptedSecret: secret.Value()}); err != nil {
		t.Fatal(err)
	}
	host, portText, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	nodeRepo := storenodes.NewRepository(db, storecore.NewTransactor(db))
	node, err := nodeRepo.Create(context.Background(), controllernodes.Node{ID: pollIntegrationNodeID, Alias: pollIntegrationNodeID, Host: host, SSHPort: port, CredentialID: "poll-credential"})
	if err != nil || node.ID == "" {
		t.Fatalf("persist Node: %+v, %v", node, err)
	}
	// The generated Node ID is the actual Controller target and must match Node state.
	if node.ID != pollIntegrationNodeID {
		t.Fatalf("created Node ID %q differs from configured Node state %q", node.ID, pollIntegrationNodeID)
	}
	return sshtransport.NewConnectionManager(storenodes.NewRepository(db, nil), controllercredentials.NewAuthResolver(storecredentials.NewRepository(db, nil), codec), controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db))), time.Second)
}

type pollIntegrationSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
	root     string
	mu       sync.Mutex
	conns    []net.Conn
	execs    int
	wg       sync.WaitGroup
}

func startPollIntegrationSSH(t *testing.T, root string) *pollIntegrationSSHServer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() != pollIntegrationUser || !bytes.Equal(password, []byte(pollIntegrationPassword)) {
			return nil, errors.New("authentication rejected")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &pollIntegrationSSHServer{listener: listener, config: config, root: root}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns = append(s.conns, conn)
			s.mu.Unlock()
			s.wg.Add(1)
			go func() { defer s.wg.Done(); s.serve(conn) }()
		}
	}()
	return s
}

func (s *pollIntegrationSSHServer) serve(conn net.Conn) {
	defer conn.Close()
	_, channels, requests, err := ssh.NewServerConn(conn, s.config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for next := range channels {
		if next.ChannelType() != "session" {
			_ = next.Reject(ssh.UnknownChannelType, "sessions only")
			continue
		}
		channel, requests, err := next.Accept()
		if err != nil {
			continue
		}
		s.wg.Add(1)
		go func() { defer s.wg.Done(); s.serveSession(channel, requests) }()
	}
}

func (s *pollIntegrationSSHServer) serveSession(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type != "exec" {
			_ = request.Reply(false, nil)
			continue
		}
		var payload struct{ Command string }
		if ssh.Unmarshal(request.Payload, &payload) != nil || payload.Command != "xnode snapshot --json" {
			_ = request.Reply(false, nil)
			return
		}
		if request.Reply(true, nil) != nil {
			return
		}
		s.mu.Lock()
		s.execs++
		s.mu.Unlock()
		cmd := exec.Command("sudo", "-n", "chroot", "--userspec="+strconv.Itoa(os.Getuid())+":"+strconv.Itoa(os.Getgid()), s.root, "/usr/local/bin/xnode", "snapshot", "--json")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		_, _ = channel.Write(stdout.Bytes())
		_, _ = channel.Stderr().Write(stderr.Bytes())
		status := uint32(0)
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				status = uint32(exit.ExitCode())
			} else {
				status = 127
			}
		}
		exitPayload := make([]byte, 4)
		binary.BigEndian.PutUint32(exitPayload, status)
		_, _ = channel.SendRequest("exit-status", false, exitPayload)
		return
	}
}

func (s *pollIntegrationSSHServer) execCount() int { s.mu.Lock(); defer s.mu.Unlock(); return s.execs }

func (s *pollIntegrationSSHServer) close() {
	_ = s.listener.Close()
	s.mu.Lock()
	for _, conn := range s.conns {
		_ = conn.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}
