//go:build linux

package app

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"io"
	"net"
	"net/http"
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

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"golang.org/x/crypto/ssh"
)

func TestClientResetRealSSHCore(t *testing.T) {
	binaryPath := os.Getenv("XRAY_BINARY")
	if binaryPath == "" {
		t.Skip("set XRAY_BINARY to official Xray 26.7.28 / 5ca6f4b")
	}
	version, err := exec.Command(binaryPath, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatal("official pinned Core unavailable")
	}
	if os.Geteuid() != 0 {
		t.Fatal("private CLI chroot requires root")
	}
	// Share the upstream CLI smoke's host-file lock. An existing host unit is
	// preserved; this test never asks the host daemon to load a test unit.
	lock, err := os.OpenFile("/tmp/xui-1779-production.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		_ = lock.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
		_ = lock.Close()
	})
	const unitPath = "/etc/systemd/system/xray.service"
	if _, err := os.Lstat(unitPath); !os.IsNotExist(err) {
		t.Fatal("production smoke requires initially absent xray.service; existing host unit preserved")
	}
	t.Cleanup(func() {
		if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// Keep the real Unix socket below Linux's sockaddr_un path limit.
	root, err := os.MkdirTemp(os.TempDir(), "br-")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("preserved reset proof root=%s", root)
	nodeRoot := filepath.Join(root, "n")
	for _, dir := range []string{"etc/xui/agent", "run/xui", "var/lib/xui", "usr/local/bin"} {
		pushWriteDir(t, filepath.Join(nodeRoot, dir))
	}
	apiAddress := fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	active := filepath.Join(nodeRoot, "var/lib/xui/active.json")
	pushWriteFile(t, active, []byte(`{"outbounds":[{"tag":"prepared-direct","protocol":"freedom"}]}`))
	pushServiceTools(t, root, binaryPath, active, apiAddress)
	if got, err := xray.NewRuntimeStatusProvider().GetLoadedCore(ctx); err != nil || got != (xray.ConfiguredCore{Binary: binaryPath, ConfigPath: active}) {
		t.Fatalf("prepared service binding: %v", err)
	}
	cli := filepath.Join(nodeRoot, "usr/local/bin/xnode")
	build := exec.Command("go", "build", "-o", cli, "./cmd/xnode")
	build.Dir = "../../.."
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build real CLI: %v %s", err, output)
	}
	pushWriteFile(t, filepath.Join(nodeRoot, "etc/xui/agent/config.json"), []byte(fmt.Sprintf(`{"state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/s","core":{"type":"xray","api_address":%q}}`, apiAddress)))
	const nodeID = "center-push-node"
	nodeDBPath := filepath.Join(nodeRoot, "var/lib/xui/state.db")
	initialized := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: nodeID, Root: nodeRoot, StateDBPath: nodeDBPath, AgentBinary: cli, DryRun: true})
	if initialized.IsErr() {
		t.Fatal(initialized.Err())
	}
	nodeDB, err := statecore.OpenStateDB(nodeDBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nodeDB.Close() })
	counter := counters.NewCounterRepo(nodeDB)
	scope := counters.TrafficScope{Type: "node", ID: nodeID}
	if initial, err := counter.Get(scope); err != nil || initial.CycleUsage != 0 || initial.XrayBootID != "" {
		t.Fatal("public init counter", err)
	}
	if _, err := counter.AddDelta(scope, counters.TrafficDelta{Uplink: 500, Downlink: 500}, 8, 400, 400, "prior-boot"); err != nil {
		t.Fatal(err)
	}
	_, err = counter.Get(scope)
	if err != nil {
		t.Fatal(err)
	}
	agentCtx, stopAgent := context.WithCancel(ctx)
	agentDone := make(chan error, 1)
	socket := filepath.Join(nodeRoot, "s")
	go func() {
		agentDone <- agent.RunAgent(agentCtx, agent.AgentConfig{StateDBPath: nodeDBPath, IPCSocketPath: socket, Core: agent.AgentCoreConfig{Type: "xray", APIAddress: apiAddress}, TrafficInterval: time.Hour})
	}()
	t.Cleanup(func() {
		_ = os.Remove(filepath.Join(root, "hold-stop"))
		stopAgent()
		select {
		case err := <-agentDone:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("Agent did not collect handlers")
		}
	})
	pushWait(t, func() bool { _, err := os.Stat(socket); return err == nil })
	remote := pushStartSSH(t, nodeRoot)
	t.Cleanup(func() {
		_ = os.Remove(filepath.Join(root, "hold-stop"))
		remote.close()
	})
	controllerDB, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controllerDB.Close() })
	if _, err := RunControllerMigrations(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(controllerDB)
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x63}, 32))
	if codecResult.IsErr() {
		t.Fatal(codecResult.Err())
	}
	codec := codecResult.Value()
	encrypted := codec.Encode([]byte(pushSSHPassword))
	if encrypted.IsErr() {
		t.Fatal(encrypted.Err())
	}
	if _, err := storecredentials.NewRepository(controllerDB, tx).Create(ctx, controllercredentials.SSHCredential{ID: "push-credential", Name: "push-credential", Kind: controllercredentials.CredentialKindPassword, Username: "root", EncryptedSecret: encrypted.Value()}); err != nil {
		t.Fatal(err)
	}
	host, portText, _ := net.SplitHostPort(remote.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	nodes := storenodes.NewRepository(controllerDB, tx)
	if _, err := nodes.Create(ctx, domainnodes.Node{ID: nodeID, Alias: nodeID, Host: host, SSHPort: port, CredentialID: "push-credential"}); err != nil {
		t.Fatal(err)
	}
	if _, err := nodes.SaveHostKey(ctx, domainnodes.HostKeyRecord{NodeID: nodeID, Endpoint: remote.listener.Addr().String(), Algorithm: remote.hostKey.Type(), MarshaledPublicKey: remote.hostKey.Marshal(), Fingerprint: ssh.FingerprintSHA256(remote.hostKey)}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(controllerDB, tx)
	policy := storetraffic.NewRepository(controllerDB)
	for i, id := range []string{"keep"} {
		uuid := []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"}[i]
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: id, Name: id, Email: id + "@display.test", VLESSUUID: uuid, HY2Auth: "excluded-" + id, XrayUserStatIdentity: id + "@stats.test"}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: id, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		quota := int64(1000)

		if _, err := policy.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: id, QuotaBytes: quota, Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := policy.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 1000, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	address := fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	controller, err := BuildController(Dependencies{DB: controllerDB, SecretCodec: codec, HTTPServer: NewNetHTTPServer(address), SPA: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })})
	if err != nil {
		t.Fatal(err)
	}
	processCtx, stopController := context.WithCancel(ctx)
	controllerDone := make(chan error, 1)
	go func() { controllerDone <- StartController(processCtx, controller) }()
	stopped := false
	t.Cleanup(func() {
		if !stopped {
			stopController()
			select {
			case <-controllerDone:
			case <-time.After(6 * time.Second):
				t.Error("Controller failed to collect Task runtime")
			}
		}
	})
	base := "http://" + address
	pushWait(t, func() bool {
		conn, err := net.DialTimeout("tcp", address, 30*time.Millisecond)
		if err == nil {
			_ = conn.Close()
		}
		return err == nil
	})
	client := &http.Client{Timeout: 8 * time.Second}
	ledger := storetraffic.NewContributionRepository(controllerDB)
	if _, err := ledger.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: nodeID, Source: "persisted_node_counters", Clients: []trafficcontract.DirectionalTrafficObservation{{ScopeID: "keep", UplinkTotal: 1000, DownlinkTotal: 100, UpdatedAt: time.Now()}}}); err != nil {
		t.Fatal(err)
	}
	document := draftCompileDocument()
	document.Inbounds[0].Port = pushPort(t)
	document.Core.APIAddress = apiAddress
	document.Outbounds[0].Freedom.FinalRules = []outbound.FreedomFinalRule{{Action: "allow", Network: []string{"tcp"}, IP: []string{"127.0.0.0/8"}}}
	edit := pushSaveHTTP(t, client, base, nodeID, document)
	if edit.LastAppliedRevision != "" {
		t.Fatal("center save advanced applied")
	}

	first := pushHTTPTask(t, client, base, nodeID)
	done := pushWaitTask(t, client, base, first.ID)
	if done.Status != "succeeded" {
		t.Fatalf("precondition Push failed: %s", done.Payload)
	}
	bundlePath := nodeDBPath + ".bundles/" + hex.EncodeToString([]byte(pushDecodeResult(t, done.Payload).RevisionID)) + ".json"
	bundleBefore, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	originalPolicy, err := statepolicy.NewRepository(nodeDB).CurrentTrafficPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	echo := resetEcho(t)
	endpoint := fmt.Sprintf("127.0.0.1:%d", document.Inbounds[0].Port)
	uuid := "11111111-1111-4111-8111-111111111111"
	payload := []byte("reset-real-connection")
	if got, err := resetVLESS(endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("B exhausted connection unexpectedly accepted")
	}
	before, _ := ledger.GetClientLedger(ctx, "keep")
	beforeA, err := counter.Get(scope)
	if err != nil {
		t.Fatal(err)
	}
	reset := func() (pushTaskView, controllertraffic.ClientResetResult) {
		status, raw := pushHTTP(t, client, http.MethodPost, base+"/api/v1/clients/keep/traffic/reset", nil)
		if status != 202 {
			t.Fatalf("reset HTTP %d", status)
		}
		var env struct{ Data pushTaskView }
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatal(err)
		}
		if env.Data.Status != "queued" || env.Data.ID == "" {
			t.Fatal("missing actual acceptance")
		}
		completed := pushWaitTask(t, client, base, env.Data.ID)
		var result controllertraffic.ClientResetResult
		if err := json.Unmarshal(completed.Payload, &result); err != nil {
			t.Fatal(err)
		}
		return completed, result
	}
	completed, result := reset()
	if completed.Status != "succeeded" || result.ResetCommitted == nil || !*result.ResetCommitted || result.Sync == nil || len(result.Sync.Nodes) != 1 || result.Sync.Nodes[0].Received == nil || result.Sync.Nodes[0].Received.Execution != "complete" {
		t.Fatalf("reset not actually executed: %s", completed.Payload)
	}
	after, _ := ledger.GetClientLedger(ctx, "keep")
	before.Usage.CycleUplink, before.Usage.CycleDownlink = 0, 0
	if !reflect.DeepEqual(before, after) {
		t.Fatal("history/watermark/received_at changed")
	}
	afterA, err := counter.Get(scope)
	if err != nil || !reflect.DeepEqual(beforeA, afterA) {
		t.Fatal("A/lifetime/raw/boot changed on B reset", err)
	}
	bundleAfter, err := os.ReadFile(bundlePath)
	if err != nil || !bytes.Equal(bundleBefore, bundleAfter) {
		t.Fatal("immutable raw source changed", err)
	}
	afterPolicy, err := statepolicy.NewRepository(nodeDB).CurrentTrafficPolicy(ctx)
	if err != nil || afterPolicy.NodeQuotaBytes == nil || *afterPolicy.NodeQuotaBytes != *originalPolicy.NodeQuotaBytes {
		t.Fatal("A policy changed", err)
	}
	if got, err := resetVLESS(endpoint, uuid, echo, payload); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("new connection still denied after B reset", err)
	}
	t.Log("PASS true HTTP202/Task→cycle-only transaction→current F12→authenticated SSH/CLI/UDS/RunAgent→official Core; B exhausted first denied then new connection accepted; A/raw/lifetime/watermarks/time unchanged")
	// Disabled remains a current restriction even after a fresh B reset.
	if _, err := policy.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: "keep", QuotaBytes: 1000, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	completed, result = reset()
	if completed.Status != "succeeded" || result.Sync.Nodes[0].Received.Execution != "complete" {
		t.Fatal("disabled reset did not reconcile actual Core")
	}
	if got, err := resetVLESS(endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("reset bypassed disabled")
	}
	t.Log("PASS real disabled counterexample: B reset completes but new connection remains denied")
	// One unreachable current Binding preserves both the committed reset and the
	// other Node's true received/executed result, without filtering disabled bindings.
	if _, err := nodes.Create(ctx, domainnodes.Node{ID: "offline", Alias: "offline", Host: "127.0.0.1", SSHPort: 1, CredentialID: "push-credential"}); err != nil {
		t.Fatal(err)
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: "offline", ClientID: "keep", InboundIDs: []string{}, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	completed, result = reset()
	if completed.Status != "failed" || result.Outcome != "sync_failed" || result.ResetCommitted == nil || !*result.ResetCommitted || len(result.Sync.Nodes) != 2 {
		t.Fatal("post-commit failure lost facts")
	}
	var received, unknown bool
	for _, n := range result.Sync.Nodes {
		if n.NodeID == nodeID {
			received = n.Received != nil && n.Received.Execution == "complete"
		}
		if n.NodeID == "offline" {
			unknown = n.Received == nil && n.TransportError != ""
		}
	}
	if !received || !unknown {
		t.Fatal("partial Node facts lost")
	}
	t.Log("PASS post-commit real transport failure retains committed center reset, actual other Node receipt and unknown target")
	stopController()
	select {
	case err := <-controllerDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("Controller did not drain")
	}
	stopped = true
	if _, err := controllerDB.Exec("SELECT 1"); err != nil {
		t.Fatal("caller DB closed before drain")
	}
	if _, err := counter.Get(scope); err != nil {
		t.Fatal("Node DB closed before Agent drain")
	}
}
func resetVLESS(endpoint, id, destination string, payload []byte) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", endpoint, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	uuidBytes, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil {
		return nil, err
	}
	host, portText, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, err
	}
	request := []byte{0}
	request = append(request, uuidBytes...)
	request = append(request, 0, 1, byte(port>>8), byte(port), 1)
	request = append(request, net.ParseIP(host).To4()...)
	request = append(request, payload...)
	if _, err := conn.Write(request); err != nil {
		return nil, err
	}
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err
	}
	if header[0] != 0 || header[1] != 0 {
		return nil, fmt.Errorf("unexpected VLESS response header %v", header)
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, response); err != nil {
		return nil, err
	}
	return response, nil
}

func resetEcho(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	t.Cleanup(func() { l.Close(); wg.Wait() })
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			wg.Add(1)
			go func() { defer wg.Done(); defer c.Close(); io.Copy(c, c) }()
		}
	}()
	return l.Addr().String()
}
