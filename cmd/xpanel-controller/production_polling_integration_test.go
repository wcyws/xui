//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"golang.org/x/crypto/ssh"
)

const (
	productionFirstNode = "node-a-poll"
	productionNextNode  = "node-z-poll"
	productionClient    = "client-disabled"
	productionUplink    = int64(9007199254740993)
	productionPassword  = "test-only-password"
	productionUser      = "node-user"
)

var productionSecretKey = []byte("01234567890123456789012345678901")

func TestRunControllerProductionPollingRealAgentCLI(t *testing.T) {
	if _, err := app.LoadEmbeddedSPA(); err != nil {
		t.Fatal("build production SPA before running command integration: ", err)
	}
	firstRoot := prepareProductionPollingNode(t, productionFirstNode)
	nextRoot := prepareProductionPollingNode(t, productionNextNode)
	firstSSH := startProductionPollingSSH(t, firstRoot)
	defer firstSSH.close()
	nextSSH := startProductionPollingSSH(t, nextRoot)
	defer nextSSH.close()

	databasePath := filepath.Join(t.TempDir(), "controller.db")
	seedDB := openProductionPollingDB(t, databasePath)
	report, err := app.RunControllerMigrations(context.Background(), seedDB)
	if err != nil || report.CurrentVersion != 3007 {
		t.Fatalf("real Controller migration version=%d error=%v", report.CurrentVersion, err)
	}
	seedProductionPollingClient(t, seedDB)
	seedProductionPollingCredential(t, seedDB)
	seedProductionPollingNode(t, seedDB, firstSSH, productionFirstNode)
	seedProductionPollingNode(t, seedDB, nextSSH, productionNextNode)
	listed, err := storenodes.NewRepository(seedDB, nil).List(context.Background(), nodes.NodeFilter{})
	if err != nil || len(listed) != 2 || listed[0].ID != productionFirstNode || listed[1].ID != productionNextNode {
		t.Fatalf("persisted Node poll order=%+v error=%v", listed, err)
	}
	bindings := storeclients.NewRepository(seedDB, storecore.NewTransactor(seedDB))
	if _, err := bindings.UpsertBinding(context.Background(), clients.NodeClientBinding{NodeID: productionFirstNode, ClientID: productionClient, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	if err := seedDB.Close(); err != nil {
		t.Fatal(err)
	}

	var logs productionPollingLog
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(previousLogger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	port := reserveProductionCompositionPort(t)
	result := make(chan error, 1)
	started := time.Now()
	go func() { result <- runController(ctx, nil, productionPollingEnv(databasePath, port)) }()
	baseURL := "http://127.0.0.1:" + strconv.Itoa(port)
	summary := waitForProductionDashboardSummary(t, result, baseURL+"/api/v1/dashboard/summary")
	if !strings.Contains(string(summary), `"code":"UNAVAILABLE"`) {
		t.Fatalf("poll contribution must not forge persisted readiness: %s", summary)
	}
	response, err := http.Get(baseURL + "/")
	if err != nil {
		t.Fatal(err)
	}
	spa, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK || !bytes.Contains(spa, []byte("<html")) {
		t.Fatalf("production SPA status=%d body=%q err=%v", response.StatusCode, spa, err)
	}

	readDB := openProductionPollingDB(t, databasePath)
	defer readDB.Close()
	ledgerRepo := storetraffic.NewContributionRepository(readDB)
	firstLedger := waitProductionPollingLedger(t, ledgerRepo, productionUplink*2, 2, 10*time.Second)
	if firstLedger.Usage.LifetimeDownlink != 46 || firstLedger.Usage.CycleDownlink != 46 {
		t.Fatalf("F05 positive downlink B=%+v", firstLedger.Usage)
	}
	if firstSSH.execCount() != 1 || nextSSH.execCount() != 1 || time.Since(started) >= 30*time.Second {
		t.Fatalf("first pass must execute both sorted Nodes immediately: first=%d next=%d elapsed=%s", firstSSH.execCount(), nextSSH.execCount(), time.Since(started))
	}
	if firstLedger.Watermarks[0].NodeID != productionFirstNode || firstLedger.Watermarks[1].NodeID != productionNextNode {
		t.Fatalf("persisted F05 watermarks order=%+v", firstLedger.Watermarks)
	}
	views, err := controllertraffic.NewClientNodeReader(storeclients.NewRepository(readDB, nil), ledgerRepo).ListClientNodes(context.Background(), productionClient)
	if err != nil || len(views) != 1 || views[0].Binding.Enabled || views[0].BookedLifetime == nil || views[0].BookedLifetime.UplinkHighWatermark != productionUplink {
		t.Fatalf("F07 disabled binding and positive booked B=%+v error=%v", views, err)
	}
	var hostKeys int
	if err := readDB.QueryRow(`SELECT COUNT(*) FROM node_ssh_host_keys`).Scan(&hostKeys); err != nil || hostKeys != 2 {
		t.Fatalf("authenticated SSH persisted host keys=%d error=%v", hostKeys, err)
	}

	observations := storesnapshots.NewRepository(readDB, nil)
	firstObservation, err := observations.GetObservation(context.Background(), productionFirstNode)
	if err != nil || firstObservation == nil {
		t.Fatal("production complete observation missing", err)
	}
	response, err = http.Get(baseURL + "/api/v1/nodes/" + productionFirstNode)
	if err != nil {
		t.Fatal(err)
	}
	var detail struct {
		Data nodes.SavedNodeDetail `json:"data"`
	}
	err = json.NewDecoder(response.Body).Decode(&detail)
	response.Body.Close()
	if err != nil || response.StatusCode != 200 || detail.Data.Observation == nil || detail.Data.Observation.Traffic.Value.Clients[0].UplinkTotal != strconv.FormatInt(productionUplink, 10) {
		t.Fatal("production detail precision", detail, err)
	}

	// The scheduler is serial. When the second Node starts its real SSH exec in
	// round two, the first Node's PollNode and F11 call have already returned.
	waitProductionPollingExecs(t, nextSSH, 2, 35*time.Second)
	waitProductionPollingCompleted(t, nextSSH, 2, 10*time.Second)
	if time.Since(started) < 29*time.Second || firstSSH.execCount() != 2 {
		t.Fatalf("default 30-second second pass missing: first=%d elapsed=%s", firstSSH.execCount(), time.Since(started))
	}
	// This original fixture has no global eligibility policy. F11 is
	// committed and F12 reports that existing failure; complete saving is
	// independently successful and must not turn it into a clean PollNode.
	if !strings.Contains(logs.String(), "synchronize eligibility after contribution commit") || !strings.Contains(logs.String(), "CONTROLLER_OBSERVATION_SAVE") {
		t.Fatalf("missing independent F12/save diagnostics: %s", logs.String())
	}
	secondLedger, err := ledgerRepo.GetClientLedger(context.Background(), productionClient)
	if err != nil || secondLedger.Usage == nil || *secondLedger.Usage != *firstLedger.Usage || len(secondLedger.Watermarks) != 2 || secondLedger.Watermarks[0] != firstLedger.Watermarks[0] {
		t.Fatalf("repeat F05 B/watermark changed after serial barrier: first=%+v second=%+v error=%v", firstLedger, secondLedger, err)
	}
	secondObservation, err := observations.GetObservation(context.Background(), productionFirstNode)
	if err != nil || secondObservation == nil || !secondObservation.ReceivedAt.After(firstObservation.ReceivedAt) {
		t.Fatal("second production complete receipt missing", err)
	}
	views, err = controllertraffic.NewClientNodeReader(storeclients.NewRepository(readDB, nil), ledgerRepo).ListClientNodes(context.Background(), productionClient)
	if err != nil || len(views) != 1 || views[0].BookedLifetime == nil || *views[0].BookedLifetime != firstLedger.Watermarks[0] {
		t.Fatalf("repeat F07 booked watermark changed: views=%+v error=%v", views, err)
	}

	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("runController shutdown: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("runController did not stop after context cancellation")
	}
	firstCount, nextCount := firstSSH.execCount(), nextSSH.execCount()
	time.Sleep(31 * time.Second)
	if firstSSH.execCount() != firstCount || nextSSH.execCount() != nextCount {
		t.Fatalf("SSH exec after full canceled period: first=%d/%d next=%d/%d", firstSSH.execCount(), firstCount, nextSSH.execCount(), nextCount)
	}
	t.Logf("PASS runController real 3007 DB, two sorted Node Agent/CLI SSH execs %d/%d, F05/F07 positive B, repeat unchanged, HTTP/SPA/readiness, cancel", firstCount, nextCount)
}

func TestRunControllerProductionPollingListFailureKeepsHTTP(t *testing.T) {
	if _, err := app.LoadEmbeddedSPA(); err != nil {
		t.Fatal("build production SPA before running command integration: ", err)
	}
	databasePath := filepath.Join(t.TempDir(), "controller.db")
	db := openProductionPollingDB(t, databasePath)
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	seedProductionPollingCredential(t, db)
	if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), nodes.Node{ID: productionFirstNode, Alias: productionFirstNode, Host: "127.0.0.1", SSHPort: 1, CredentialID: "poll-credential"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE nodes SET created_at='invalid-time' WHERE id=?`, productionFirstNode); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	var logs productionPollingLog
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(previousLogger)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	port := reserveProductionCompositionPort(t)
	result := make(chan error, 1)
	go func() { result <- runController(ctx, nil, productionPollingEnv(databasePath, port)) }()
	baseURL := "http://127.0.0.1:" + strconv.Itoa(port)
	summary := waitForProductionDashboardSummary(t, result, baseURL+"/api/v1/dashboard/summary")
	if !strings.Contains(string(summary), `"code":"UNAVAILABLE"`) {
		t.Fatalf("untrusted SummaryReader must stay unavailable: %s", summary)
	}
	response, err := http.Get(baseURL + "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK || !strings.Contains(logs.String(), "APP_COMPONENT_UNAVAILABLE") || !strings.Contains(logs.String(), "component=node_polling") || !strings.Contains(logs.String(), "invalid-time") {
		t.Fatalf("real first List failure must preserve cause and serve HTTP/SPA: status=%d logs=%s", response.StatusCode, logs.String())
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("runController did not stop after List failure")
	}
}

type productionPollingLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *productionPollingLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *productionPollingLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func productionPollingEnv(databasePath string, port int) []string {
	return []string{
		"XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1",
		"XUI_CONTROLLER_HTTP_PORT=" + strconv.Itoa(port),
		"XUI_CONTROLLER_DB_PATH=" + databasePath,
		"XUI_CONTROLLER_SECRET_KEY=" + base64.StdEncoding.EncodeToString(productionSecretKey),
	}
}

func openProductionPollingDB(t *testing.T, databasePath string) *sql.DB {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{DatabasePath: databasePath, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func seedProductionPollingClient(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO clients (id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, productionClient, productionClient, "client@example.com", "client-vless", "client-hy2", "client-stat", "2026-09-24T00:00:00Z", "2026-09-24T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
}

func seedProductionPollingCredential(t *testing.T, db *sql.DB) {
	t.Helper()
	codecResult := credentials.NewSecretCodec(productionSecretKey)
	if codecResult.IsErr() {
		t.Fatal(codecResult.Err())
	}
	secret := codecResult.Value().Encode([]byte(productionPassword))
	if secret.IsErr() {
		t.Fatal(secret.Err())
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), credentials.SSHCredential{ID: "poll-credential", Name: "poll-credential", Kind: credentials.CredentialKindPassword, Username: productionUser, EncryptedSecret: secret.Value()}); err != nil {
		t.Fatal(err)
	}
}

func seedProductionPollingNode(t *testing.T, db *sql.DB, server *productionPollingSSHServer, nodeID string) {
	t.Helper()
	host, portText, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storenodes.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), nodes.Node{ID: nodeID, Alias: nodeID, Host: host, SSHPort: port, CredentialID: "poll-credential"}); err != nil {
		t.Fatal(err)
	}
}

func waitProductionPollingLedger(t *testing.T, repo *storetraffic.ContributionRepository, uplink int64, watermarks int, timeout time.Duration) controllertraffic.ClientLedger {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		ledger, err := repo.GetClientLedger(context.Background(), productionClient)
		if err == nil && ledger.Usage != nil && ledger.Usage.LifetimeUplink == uplink && ledger.Usage.CycleUplink == uplink && len(ledger.Watermarks) == watermarks {
			return ledger
		}
		time.Sleep(10 * time.Millisecond)
	}
	ledger, err := repo.GetClientLedger(context.Background(), productionClient)
	t.Fatalf("F05 positive B did not commit: ledger=%+v error=%v", ledger, err)
	return controllertraffic.ClientLedger{}
}

func waitProductionPollingExecs(t *testing.T, server *productionPollingSSHServer, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for server.execCount() < want {
		if time.Now().After(deadline) {
			t.Fatalf("real SSH execs=%d want=%d", server.execCount(), want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitProductionPollingCompleted(t *testing.T, server *productionPollingSSHServer, want int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for server.completedCount() < want {
		if time.Now().After(deadline) {
			t.Fatalf("real CLI completions=%d want=%d", server.completedCount(), want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func prepareProductionPollingNode(t *testing.T, nodeID string) string {
	t.Helper()
	root := t.TempDir()
	for _, rel := range []string{"etc/xui/agent", "var/lib/xui", "run/xui", "usr/local/bin"} {
		if err := os.MkdirAll(filepath.Join(root, rel), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	configPath := filepath.Join(root, "etc/xui/agent/config.json")
	config := `{"traffic_interval":"1h","state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/run/xui/agent.sock","core":{"type":"xray","api_address":"127.0.0.1:10085"}}`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(configPath); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("canonical config permission=%v, %v", info, err)
	}
	buildProductionPollingBinary(t, root, "xnode")
	buildProductionPollingBinary(t, root, "xnode-agent")
	nodeDBPath := filepath.Join(root, "var/lib/xui/state.db")
	db, err := statecore.OpenStateDB(nodeDBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := statecore.NewMetaRepository(db).SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		kind, id string
		up, down int64
	}{
		{"node", nodeID, 1000, 2000},
		{"client", productionClient, productionUplink, 23},
		{"client", "client-other", 7, 9},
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
	stop := func() {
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
	return root
}

func buildProductionPollingBinary(t *testing.T, root, name string) {
	t.Helper()
	projectRoot, err := filepath.Abs("../..")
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

type productionPollingSSHServer struct {
	listener  net.Listener
	config    *ssh.ServerConfig
	root      string
	mu        sync.Mutex
	conns     []net.Conn
	execs     int
	completed int
	wg        sync.WaitGroup
}

func startProductionPollingSSH(t *testing.T, root string) *productionPollingSSHServer {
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
		if meta.User() != productionUser || !bytes.Equal(password, []byte(productionPassword)) {
			return nil, errors.New("authentication rejected")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &productionPollingSSHServer{listener: listener, config: config, root: root}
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

func (s *productionPollingSSHServer) serve(conn net.Conn) {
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

func (s *productionPollingSSHServer) serveSession(channel ssh.Channel, requests <-chan *ssh.Request) {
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
		s.mu.Lock()
		s.completed++
		s.mu.Unlock()
		return
	}
}

func (s *productionPollingSSHServer) execCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.execs
}

func (s *productionPollingSSHServer) completedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.completed
}

func (s *productionPollingSSHServer) close() {
	_ = s.listener.Close()
	s.mu.Lock()
	for _, conn := range s.conns {
		_ = conn.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

// TestNodeLatestDetailsExternalInputMaterial is the committed entry to the
// normal production/browser material. It creates a new DB and key, uses the
// real binaries and default scheduler, and never seeds node_observations.
func TestNodeLatestDetailsExternalInputMaterial(t *testing.T) {
	input := os.Getenv("XUI_PM09_MATERIAL_INPUT")
	if input == "" {
		t.Skip("set XUI_PM09_MATERIAL_INPUT and XUI_PM09_MATERIAL_RUN_ROOT for the full material")
	}
	root := os.Getenv("XUI_PM09_MATERIAL_RUN_ROOT")
	if root == "" {
		t.Fatal("XUI_PM09_MATERIAL_RUN_ROOT must name a new material directory")
	}
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	source := "/work/xui/.local/worker-pm09-node-latest-details-2011/source/run.py"
	args := []string{source, "--repo", repo, "--input", input, "--run-root", root}
	if key := os.Getenv("XUI_PM09_MATERIAL_KEY_FILE"); key != "" {
		args = append(args, "--key-file", key)
	}
	cmd := exec.Command("python3", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
