//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pkg/sftp"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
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
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"golang.org/x/crypto/ssh"
)

func TestNodeResetRealSSHCore(t *testing.T) {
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
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	// Keep the real Unix socket below Linux's sockaddr_un path limit.
	root, err := os.MkdirTemp(os.TempDir(), "ar-")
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
	agentCtx, stopAgent := context.WithCancel(ctx)
	agentDone := make(chan error, 1)
	socket := filepath.Join(nodeRoot, "s")
	go func() {
		agentDone <- agent.RunAgent(agentCtx, agent.AgentConfig{StateDBPath: nodeDBPath, IPCSocketPath: socket, Core: agent.AgentCoreConfig{Type: "xray", APIAddress: apiAddress}, TrafficInterval: 300 * time.Millisecond})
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
	remote := nodeResetStartSSH(t, nodeRoot)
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
	for i, id := range []string{"keep", "deny", "expired"} {
		uuid := []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"}[i]
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: id, Name: id, Email: id + "@display.test", VLESSUUID: uuid, HY2Auth: "excluded-" + id, XrayUserStatIdentity: id + "@stats.test"}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: id, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		quota := int64(1000000)
		var expires *time.Time
		if id == "expired" {
			past := time.Now().Add(-time.Hour)
			expires = &past
		}

		if _, err := policy.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: id, QuotaBytes: quota, Enabled: id != "deny", ExpiresAt: expires}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := policy.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 25000, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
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
	sourceBefore, err := os.ReadFile(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	echo := resetEcho(t)
	endpoint := fmt.Sprintf("127.0.0.1:%d", document.Inbounds[0].Port)
	uuid := "11111111-1111-4111-8111-111111111111"
	large := bytes.Repeat([]byte("a"), 32768)
	if got, err := resetVLESS(endpoint, uuid, echo, large); err != nil || !bytes.Equal(got, large) {
		t.Fatal("initial real traffic", err)
	}
	pushWait(t, func() bool { row, e := counter.Get(scope); return e == nil && row.CycleUsage >= 25000 })
	pushWait(t, func() bool {
		tags, e := xray.NewUserProvider(apiAddress).ListInboundTags(ctx)
		return e == nil && len(tags) == 1 && tags[0] == "xui-api"
	})
	if got, err := resetVLESS(endpoint, uuid, echo, []byte("denied")); err == nil && len(got) > 0 {
		t.Fatal("A exhausted accepted new connection")
	}
	read := func() trafficcontract.TrafficContributionSnapshot {
		status, raw := pushHTTP(t, client, http.MethodGet, base+"/api/v1/nodes/"+nodeID+"/traffic", nil)
		if status != 200 {
			t.Fatalf("traffic GET %d %s", status, raw)
		}
		var env struct {
			Data struct {
				trafficcontract.TrafficContributionSnapshot
				ReadAt string `json:"read_at"`
			}
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatal(err)
		}
		if _, err := time.Parse(time.RFC3339Nano, env.Data.ReadAt); err != nil {
			t.Fatal("read_at", err)
		}
		return env.Data.TrafficContributionSnapshot
	}
	before := read()
	if before.Node == nil || before.Node.CycleUsage < 25000 || len(before.Clients) == 0 || len(before.Inbounds) == 0 || len(before.Outbounds) == 0 {
		t.Fatalf("four scope persisted observation: %+v", before)
	}
	bBefore, err := ledger.GetClientLedger(ctx, "keep")
	if err != nil {
		t.Fatal(err)
	}
	reset := func(target string) (pushTaskView, *trafficcontract.NodeResetResponse) {
		status, raw := pushHTTP(t, client, http.MethodPost, base+"/api/v1/nodes/"+target+"/traffic/reset", nil)
		if status != 202 {
			t.Fatalf("reset HTTP %d %s", status, raw)
		}
		var env struct{ Data pushTaskView }
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatal(err)
		}
		if env.Data.ID == "" || env.Data.Status != "queued" {
			t.Fatal("acceptance not queued")
		}
		terminal := pushWaitTask(t, client, base, env.Data.ID)
		var result struct {
			Received *trafficcontract.NodeResetResponse `json:"received"`
		}
		if err := json.Unmarshal(terminal.Payload, &result); err != nil {
			t.Fatal(err)
		}
		return terminal, result.Received
	}
	completed, received := reset(nodeID)
	if completed.Status != "succeeded" || received == nil || received.ResetCommitted == nil || !*received.ResetCommitted || received.Execution != "complete" {
		t.Fatalf("actual reset execution: %s", completed.Payload)
	}
	var epoch string
	if err := nodeDB.QueryRow("SELECT value FROM node_meta WHERE key='traffic.node_cycle_epoch'").Scan(&epoch); err != nil {
		t.Fatal(err)
	}
	if _, err := time.Parse(time.RFC3339Nano, epoch); err != nil {
		t.Fatal(err)
	}
	after := read()
	if after.Node == nil || after.Node.CycleUsage != 0 || after.Node.InboundTotal < before.Node.InboundTotal || after.Node.OutboundTotal < before.Node.OutboundTotal {
		t.Fatalf("reset lost history or cycle: before=%+v after=%+v", before.Node, after.Node)
	}
	bAfter, err := ledger.GetClientLedger(ctx, "keep")
	if err != nil || !reflect.DeepEqual(bBefore, bAfter) {
		t.Fatal("A reset changed center B", err)
	}
	sourceAfter, err := os.ReadFile(bundlePath)
	if err != nil || !bytes.Equal(sourceBefore, sourceAfter) {
		t.Fatal("raw immutable Bundle changed", err)
	}
	payload := []byte("after-node-reset")
	if got, err := resetVLESS(endpoint, uuid, echo, payload); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("A reset did not restore allowed connection", err)
	}
	for _, id := range []string{"22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"} {
		if got, err := resetVLESS(endpoint, id, echo, payload); err == nil && bytes.Equal(got, payload) {
			t.Fatal("reset bypassed current B/expiry")
		}
	}
	pushWait(t, func() bool {
		row, e := counter.Get(scope)
		return e == nil && row.CycleUsage > 0 && row.UplinkTotal+row.DownlinkTotal > after.Node.InboundTotal+after.Node.OutboundTotal
	})
	t.Logf("PASS actual traffic exhausted A; HTTP202/Task/SSH/CLI/UDS same-owner reset epoch=%s; allowed connection recovered, disabled and expired remain denied; history/B/raw Bundle preserved, subsequent traffic continues", epoch)
	// Lose one actual reset receipt after CLI has completed: later zero is not proof of this Task.
	remote.mu.Lock()
	remote.dropNext = true
	remote.mu.Unlock()
	unknown, gotReceipt := reset(nodeID)
	if unknown.Status != "failed" || unknown.Phase != "unknown" || gotReceipt != nil {
		t.Fatalf("lost result must stay unknown: %s", unknown.Payload)
	}
	t.Log("PASS actual executed reset with SSH result dropped remains failed/unknown; no automatic resend")
	// With source absent the independent transaction still commits; nonzero CLI must preserve data.
	if err := os.Rename(bundlePath, bundlePath+".saved"); err != nil {
		t.Fatal(err)
	}
	failed, gotReceipt := reset(nodeID)
	if failed.Status != "failed" || gotReceipt == nil || gotReceipt.ResetCommitted == nil || !*gotReceipt.ResetCommitted || gotReceipt.Execution != "unavailable" {
		t.Fatalf("failed CLI discarded known commit: %s", failed.Payload)
	}
	if err := os.Rename(bundlePath+".saved", bundlePath); err != nil {
		t.Fatal(err)
	}
	t.Log("PASS real missing-source failure retains committed cycle/epoch through nonzero CLI and failed Task")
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
		t.Fatal("DB lifecycle", err)
	}
}
func nodeResetStartSSH(t *testing.T, root string) *pushSSHServer {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() != "root" || !bytes.Equal(password, []byte(pushSSHPassword)) {
			return nil, errors.New("authentication rejected")
		}
		return nil, nil
	}}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &pushSSHServer{listener: listener, config: config, hostKey: signer.PublicKey(), root: root}
	server.wg.Add(1)
	go func() {
		defer server.wg.Done()
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			server.mu.Lock()
			server.conns = append(server.conns, conn)
			server.mu.Unlock()
			server.wg.Add(1)
			go func() { defer server.wg.Done(); nodeResetServe(server, conn) }()
		}
	}()
	return server
}
func nodeResetServe(s *pushSSHServer, conn net.Conn) {
	defer conn.Close()
	_, channels, requests, err := ssh.NewServerConn(conn, s.config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	for next := range channels {
		if next.ChannelType() != "session" {
			_ = next.Reject(ssh.UnknownChannelType, "session required")
			continue
		}
		channel, requests, err := next.Accept()
		if err != nil {
			continue
		}
		s.wg.Add(1)
		go func() { defer s.wg.Done(); nodeResetSession(s, channel, requests) }()
	}
}
func nodeResetSession(s *pushSSHServer, channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type == "subsystem" {
			var payload struct{ Name string }
			if ssh.Unmarshal(request.Payload, &payload) != nil || payload.Name != "sftp" {
				_ = request.Reply(false, nil)
				return
			}
			_ = request.Reply(true, nil)
			server := sftp.NewRequestServer(channel, sftp.Handlers{FilePut: pushDisk{s}})
			_ = server.Serve()
			_ = server.Close()
			return
		}
		if request.Type != "exec" {
			_ = request.Reply(false, nil)
			continue
		}
		var payload struct{ Command string }
		if ssh.Unmarshal(request.Payload, &payload) != nil {
			return
		}
		_ = request.Reply(true, nil)
		var process *exec.Cmd
		drop := false
		var afterApply, releaseApply chan struct{}
		switch {
		case payload.Command == "mkdir -p -- /var/lib/xui/inbox":
			process = exec.Command("mkdir", "-p", "--", filepath.Join(s.root, "var/lib/xui/inbox"))
		case payload.Command == "xnode snapshot --json":
			s.mu.Lock()
			s.snapshots++
			s.mu.Unlock()
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "snapshot", "--json")
		case payload.Command == "xnode traffic reset --json":
			s.mu.Lock()
			drop = s.dropNext
			s.dropNext = false
			s.mu.Unlock()
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "reset", "--json")
			process.Stdin = channel
		case payload.Command == "xnode traffic eligibility apply --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "eligibility", "apply", "--json")
			process.Stdin = channel
		case payload.Command == "xnode traffic policy apply --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "policy", "apply", "--json")
			process.Stdin = channel
		case strings.HasPrefix(payload.Command, "xnode deploy apply --json --bundle '"):
			s.mu.Lock()
			s.applies++
			drop = s.dropNext
			s.dropNext = false
			afterApply, releaseApply = s.afterApply, s.releaseApply
			s.afterApply, s.releaseApply = nil, nil
			s.mu.Unlock()
			path := strings.TrimSuffix(strings.TrimPrefix(payload.Command, "xnode deploy apply --json --bundle '"), "'")
			// SFTP and the SSH command use the canonical Node path. RunAgent
			// runs outside the private CLI chroot, so forward that uploaded
			// file's physical fixture path to the actual Agent handler.
			path = filepath.Join(s.root, strings.TrimPrefix(path, "/"))
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "deploy", "apply", "--json", "--bundle", path)
		default:
			return
		}
		var stdout, stderr bytes.Buffer
		process.Stdout, process.Stderr = &stdout, &stderr
		err := process.Run()
		if drop {
			if afterApply != nil {
				close(afterApply)
				<-releaseApply
			}
			return
		} // completed actual execution; no response or exit-status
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
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], status)
		_, _ = channel.SendRequest("exit-status", false, raw[:])
		return
	}
}
