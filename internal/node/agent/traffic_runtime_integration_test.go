//go:build linux

package agent_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/big"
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

	"github.com/pkg/sftp"
	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/quota"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"golang.org/x/crypto/ssh"
)

// This scenario uses the existing HTTP Push/Task/SSH/SFTP/CLI/UDS production
// chain and RunAgent with a positive explicit interval. Only service management
// commands are isolated; official Core, proc, Stats, policy and SQLite are real.
func TestTrafficRuntimeProduction(t *testing.T) {
	binaryPath := os.Getenv("XRAY_BINARY")
	if binaryPath == "" {
		t.Skip("set XRAY_BINARY to official Xray 26.7.28 / 5ca6f4b")
	}
	version, err := exec.Command(binaryPath, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatal("pinned official Core required")
	}
	lock, err := os.Open("/tmp/xui-1779-production.lock")
	if err != nil {
		t.Fatal("existing upstream smoke lock required", err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	defer func() { syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); lock.Close() }()
	const unitPath = "/etc/systemd/system/xray.service"
	if _, err := os.Lstat(unitPath); !os.IsNotExist(err) {
		t.Fatal("preserve existing host unit")
	}
	t.Cleanup(func() { os.Remove(unitPath) })
	evidenceRoot := os.Getenv("XUI_EVIDENCE_ROOT")
	if evidenceRoot == "" {
		t.Fatal("XUI_EVIDENCE_ROOT must be assigned .local")
	}
	root, err := os.MkdirTemp(evidenceRoot, "r-")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("retained evidence: %s", root)
	logFile, err := os.Create(filepath.Join(root, "controller.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(logFile, nil)))
	t.Cleanup(func() { slog.SetDefault(logger); logFile.Close() })
	agentLog := filepath.Join(root, "agent.log")
	ctx, cancel := context.WithTimeout(context.Background(), 160*time.Second)
	defer cancel()
	nodeRoot := filepath.Join(root, "n")
	for _, dir := range []string{"etc/xui/agent", "var/lib/xui", "usr/local/bin"} {
		pushWriteDir(t, filepath.Join(nodeRoot, dir))
	}
	apiAddress := fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	active := filepath.Join(nodeRoot, "active.json")
	pushWriteFile(t, active, []byte(`{"outbounds":[{"protocol":"freedom"}]}`))
	pushServiceTools(t, root, binaryPath, active, apiAddress)
	cli := filepath.Join(nodeRoot, "usr/local/bin/xnode")
	build := exec.Command("go", "build", "-o", cli, "./cmd/xnode")
	build.Dir = "../../.."
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("CLI build: %v %s", err, output)
	}
	pushWriteFile(t, filepath.Join(nodeRoot, "etc/xui/agent/config.json"), []byte(fmt.Sprintf(`{"ipc_socket_path":"/a","core":{"type":"xray","api_address":%q}}`, apiAddress)))
	const nodeID = "traffic-node"
	dbPath := filepath.Join(nodeRoot, "state.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := statecore.NewMetaRepository(db).SetMeta(statecore.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	repo := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: nodeID}
	if _, err := repo.AddDelta(scope, counters.TrafficDelta{}, 0, 0, 0, "prepared"); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(nodeRoot, "a")
	// The executable reads its one canonical path; all fixture bytes live in
	// assigned .local. Preserve any host configuration instead of replacing it.
	if _, err := os.Lstat(agent.AgentConfigPath); !os.IsNotExist(err) {
		t.Fatal("preserve host Agent configuration")
	}
	for _, dir := range []string{"/etc/xui", "/etc/xui/agent"} {
		if err := os.Mkdir(dir, 0700); err == nil {
			owned := dir
			t.Cleanup(func() { os.Remove(owned) })
		} else if !os.IsExist(err) {
			t.Fatal(err)
		}
	}
	canonical := filepath.Join(root, "agent-config.json")
	pushWriteFile(t, canonical, []byte(fmt.Sprintf(`{"traffic_interval":"200ms","state_db_path":%q,"ipc_socket_path":%q,"core":{"type":"xray","api_address":%q}}`, dbPath, socket, apiAddress)))
	if err := os.Symlink(canonical, agent.AgentConfigPath); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(agent.AgentConfigPath) })
	agentExecutable := filepath.Join(root, "xnode-agent")
	build = exec.Command("go", "build", "-o", agentExecutable, "./cmd/xnode-agent")
	build.Dir = "../../.."
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("Agent build: %v %s", err, output)
	}
	agentOutput, err := os.OpenFile(agentLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { agentOutput.Close() })
	var agentProcess *exec.Cmd
	var agentDone chan error
	startAgent := func() {
		agentProcess = exec.Command(agentExecutable)
		agentProcess.Stdout, agentProcess.Stderr = agentOutput, agentOutput
		if err := agentProcess.Start(); err != nil {
			t.Fatal(err)
		}
		agentDone = make(chan error, 1)
		process := agentProcess
		go func() { agentDone <- process.Wait() }()
		pushWait(t, func() bool { _, err := os.Stat(socket); return err == nil })
		t.Logf("canonical xnode-agent process pid=%d started", process.Process.Pid)
	}
	finishAgent := func() {
		pid := agentProcess.Process.Pid
		if err := agentProcess.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-agentDone:
			if err != nil {
				t.Fatal("Agent graceful exit", err)
			}
		case <-time.After(6 * time.Second):
			agentProcess.Process.Kill()
			<-agentDone
			t.Fatal("Agent did not drain")
		}
		if _, err := os.Stat(fmt.Sprintf("/proc/%d", pid)); !os.IsNotExist(err) {
			t.Fatal("Agent process survived exit")
		}
		if _, err := os.Stat(socket); !os.IsNotExist(err) {
			t.Fatal("Agent exit left IPC socket")
		}
		agentProcess = nil
	}
	t.Cleanup(func() {
		if agentProcess != nil {
			finishAgent()
		}
	})
	startAgent()
	remote := pushStartSSH(t, nodeRoot)
	t.Cleanup(remote.close)
	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(root, "center.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { controllerDB.Close() })
	if _, err := app.RunControllerMigrations(ctx, controllerDB); err != nil {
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
	if _, err := storecredentials.NewRepository(controllerDB, tx).Create(ctx, controllercredentials.SSHCredential{ID: "credential", Name: "credential", Kind: controllercredentials.CredentialKindPassword, Username: "root", EncryptedSecret: encrypted.Value()}); err != nil {
		t.Fatal(err)
	}
	host, portText, _ := net.SplitHostPort(remote.listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	nodes := storenodes.NewRepository(controllerDB, tx)
	if _, err := nodes.Create(ctx, domainnodes.Node{ID: nodeID, Alias: nodeID, Host: host, SSHPort: port, CredentialID: "credential"}); err != nil {
		t.Fatal(err)
	}
	if _, err := nodes.SaveHostKey(ctx, domainnodes.HostKeyRecord{NodeID: nodeID, Algorithm: remote.hostKey.Type(), MarshaledPublicKey: remote.hostKey.Marshal(), Fingerprint: ssh.FingerprintSHA256(remote.hostKey)}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(controllerDB, tx)
	policies := storetraffic.NewRepository(controllerDB)
	for i, id := range []string{"keep", "drop", "expires"} {
		uuid := []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "33333333-3333-4333-8333-333333333333"}[i]
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: id, Name: id, Email: id + "@display.test", VLESSUUID: uuid, HY2Auth: "private-" + id, XrayUserStatIdentity: id + "@stats.test"}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: id, InboundIDs: []string{"v", "h"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		q := int64(1 << 30)
		if id == "drop" {
			q = 0
		}
		if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: id, QuotaBytes: q, Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := policies.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 1 << 30, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	cert, key, pin := runtimeHysteriaTestCertificate(t, root)
	vPort, hPort := pushPort(t), pushPort(t)
	document := controllerdrafts.Document{SchemaVersion: controllerdrafts.DocumentSchemaVersion,
		Inbounds: []controllerdrafts.InboundConfig{
			{ID: "v", Tag: "v", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: vPort, DefaultOutboundID: "out", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}},
			{ID: "h", Tag: "h", Protocol: ir.ProtocolHysteria2, Listen: "127.0.0.1", Port: hPort, DefaultOutboundID: "out", ProtocolConfig: json.RawMessage(`{"version":2}`), Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{Certificates: []security.TLSCertificate{{CertificateFile: cert, KeyFile: key}}}}}},
		Outbounds: []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "out", Tag: "out", Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4", FinalRules: []outbound.FreedomFinalRule{{Action: "allow", Network: []string{"tcp"}, IP: []string{"127.0.0.0/8"}}}}}},
		Core:      controllerdrafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: apiAddress}, RawPatch: controllerdrafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}}
	drafts := storedrafts.NewRepository(controllerDB, tx)
	if _, err := drafts.GetOrCreate(ctx, nodeID); err != nil {
		t.Fatal(err)
	}
	if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: nodeID, Version: 2, Document: document}); err != nil {
		t.Fatal(err)
	}
	centerAddress := fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	controller, err := app.BuildController(app.Dependencies{DB: controllerDB, SecretCodec: codec, HTTPServer: app.NewNetHTTPServer(centerAddress), SPA: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })})
	if err != nil {
		t.Fatal(err)
	}
	centerCtx, stopCenter := context.WithCancel(ctx)
	centerDone := make(chan error, 1)
	go func() { centerDone <- app.StartController(centerCtx, controller) }()
	t.Cleanup(func() {
		if stopCenter != nil {
			stopCenter()
			<-centerDone
		}
	})
	pushWait(t, func() bool {
		c, err := net.DialTimeout("tcp", centerAddress, 50*time.Millisecond)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	client := &http.Client{Timeout: 10 * time.Second}
	base := "http://" + centerAddress
	push := func() deployment.PushResult {
		task := pushHTTPTask(t, client, base, nodeID)
		task = pushWaitTask(t, client, base, task.ID)
		result := pushDecodeResult(t, task.Payload)
		if task.Status != "succeeded" || result.Outcome != "applied" {
			t.Fatalf("Push result %s/%s phase=%s", task.Status, result.Outcome, result.Phase)
		}
		return result
	}
	first := push()
	t.Logf("production Push established original revision=%s", first.RevisionID)
	echo := trafficEcho(t)
	payload := bytes.Repeat([]byte("traffic"), 128)
	vless := fmt.Sprintf("127.0.0.1:%d", vPort)
	round := func() {
		got, err := enableVLESSRoundTrip(vless, "11111111-1111-4111-8111-111111111111", echo, payload)
		if err != nil || !bytes.Equal(got, payload) {
			t.Fatal("VLESS roundtrip", err)
		}
		trafficHY2(t, root, binaryPath, hPort, "private-keep", pin, echo, payload, true)
	}
	for i := 0; i < 2; i++ {
		before, _ := repo.Get(scope)
		round()
		pushWait(t, func() bool { row, err := repo.Get(scope); return err == nil && row.CycleUsage > before.CycleUsage })
		t.Logf("real traffic round %d persisted", i+1)
	}
	beforeStop, _ := repo.Get(scope)
	oldBoot, _ := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	finishAgent()
	startAgent()
	pushWait(t, func() bool {
		boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
		return err == nil && boot != oldBoot
	})
	round()
	pushWait(t, func() bool { row, err := repo.Get(scope); return err == nil && row.CycleUsage > beforeStop.CycleUsage })
	t.Log("seam 1: Agent restart performed actual source/current-policy rebuild, then real first cycle")
	// Hold the actual installation stop while ticks arrive. Core remains the old
	// generation; a later queued Push must not borrow that window's receipt.
	pushWriteFile(t, filepath.Join(root, "hold-stop"), nil)
	queued := pushHTTPTask(t, client, base, nodeID)
	pushWait(t, func() bool { _, err := os.Stat(filepath.Join(root, "stop-entered")); return err == nil })
	queued2 := pushHTTPTask(t, client, base, nodeID)
	held, _ := repo.Get(scope)
	time.Sleep(650 * time.Millisecond)
	still, _ := repo.Get(scope)
	if held != still {
		t.Fatal("cycle wrote counters during actual Push installation")
	}
	os.Remove(filepath.Join(root, "hold-stop"))
	task := pushWaitTask(t, client, base, queued.ID)
	if task.Status != "succeeded" {
		t.Fatal("queued Push failed")
	}
	round()
	pushWait(t, func() bool { row, err := repo.Get(scope); return err == nil && row.CycleUsage > held.CycleUsage })
	lastTask := pushWaitTask(t, client, base, queued2.ID)
	if lastTask.Status != "succeeded" {
		t.Fatal("concurrent Push failed")
	}
	lastPush := pushDecodeResult(t, lastTask.Payload)
	if lastPush.RevisionID == pushDecodeResult(t, task.Payload).RevisionID {
		t.Fatal("concurrent Push revisions were not independently frozen")
	}
	currentRunning, err := stateslots.NewRunningConfigRepo(db).Get()
	if err != nil || currentRunning.RunningRevisionID != lastPush.RevisionID {
		t.Fatal("concurrent Push source/revision crossed", err)
	}
	t.Log("seam 2: actual concurrent Push installations own same executor as periodic collection/enforcement")

	// One real DB partial follows real HY2 replacement. The same fault also
	// fails the one controlled restore; later ticks may not retry that window.
	expiresAt := time.Now().Add(3 * time.Second)
	if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: "keep", QuotaBytes: 1 << 30, Enabled: true, ExpiresAt: &expiresAt}); err != nil {
		t.Fatal(err)
	}
	push()
	if _, err := db.Exec(`CREATE TRIGGER reject_keep_limit BEFORE UPDATE ON enforcement_states WHEN NEW.scope_type='client' AND NEW.scope_id='keep' AND NEW.allowed=0 BEGIN SELECT RAISE(FAIL,'deliberate-limits-failure'); END`); err != nil {
		t.Fatal(err)
	}
	var partial string
	pushWait(t, func() bool {
		raw, err := os.ReadFile(agentLog)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, "NODE_TRAFFIC_CYCLE phase=enforcement") && strings.Contains(line, "deliberate-limits-failure") {
				partial = line
				return true
			}
		}
		return false
	})
	if !strings.Contains(partial, "replace_hysteria_users") || !strings.Contains(partial, "Recorded:[{") || !strings.Contains(partial, "recovery_restored=false") || !strings.Contains(partial, "recovery_phase=enforcement") || strings.Count(partial, "deliberate-limits-failure") < 2 {
		t.Fatal("actual partial/recovery report or causes incomplete", partial)
	}
	for _, id := range []string{"drop", "expires"} {
		if _, err := enforcement.NewEnforcementRepo(db).Get(counters.TrafficScope{Type: "client", ID: id}); err != nil {
			t.Fatal("partial lost already written rows", err)
		}
	}
	blockedBoot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	blockedCounter, _ := repo.Get(scope)
	if _, err := db.Exec(`DROP TRIGGER reject_keep_limit`); err != nil {
		t.Fatal(err)
	}
	if response := trafficCommand(t, socket, "deploy.apply", map[string]string{"bundle_path": filepath.Join(root, "absent-blocked.json")}); response.OK {
		t.Fatal("blocked independent precondition unexpectedly succeeded")
	}
	time.Sleep(650 * time.Millisecond)
	boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	afterBlocked, _ := repo.Get(scope)
	if err != nil || boot != blockedBoot || afterBlocked != blockedCounter {
		t.Fatal("failed restore window retried automatically")
	}
	t.Log("actual HY2/DB partial preserved actions/rows/two causes; failed single restore stopped subsequent ticks")
	if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: "keep", QuotaBytes: 1 << 30, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	push()
	round()
	// A rejected independent request cannot borrow the successful receipt.
	rejected := trafficCommand(t, socket, "deploy.apply", map[string]string{"bundle_path": filepath.Join(root, "absent.json")})
	var rejectedApply runtimeApplyEvidence
	if err := json.Unmarshal(rejected.Data, &rejectedApply); err != nil {
		t.Fatal(err)
	}
	if rejected.OK || rejected.Error == nil || rejectedApply.Apply.Status != "failed" || rejectedApply.Apply.RuntimeState != "unknown" || rejectedApply.Apply.RunningRevisionID != "" || rejectedApply.Enforcement.Complete || rejectedApply.FailurePhase != "read" {
		t.Fatalf("independent rejection borrowed previous runtime: %s", rejected.Data)
	}
	t.Log("independent rejected Apply retained failed/unknown/empty running ID and original safe wire")
	// Publish the most recent B decisions and explicit A, then stop Controller.
	beforeOffline, _ := repo.Get(scope)
	quotaBytes := beforeOffline.CycleUsage + 32768
	if _, err := policies.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: quotaBytes, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	expiresAt = time.Now().Add(4 * time.Second)
	if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: "expires", QuotaBytes: 1 << 30, Enabled: true, ExpiresAt: &expiresAt}); err != nil {
		t.Fatal(err)
	}
	latest := push()
	got, err := enableVLESSRoundTrip(vless, "33333333-3333-4333-8333-333333333333", echo, payload)
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatal("pre-expiry VLESS source auth", err)
	}
	trafficHY2(t, root, binaryPath, hPort, "private-expires", pin, echo, payload, true)
	stopCenter()
	if err := <-centerDone; err != nil {
		t.Fatal(err)
	}
	stopCenter = nil
	beforeOffline, _ = repo.Get(scope)
	round()
	pushWait(t, func() bool {
		row, err := repo.Get(scope)
		return err == nil && row.CycleUsage > beforeOffline.CycleUsage
	})
	users := xray.NewUserProvider(apiAddress)
	pushWait(t, func() bool {
		for _, tag := range []string{"v", "h"} {
			actual, err := users.GetInboundUserEmails(ctx, tag)
			if err != nil || len(actual) != 1 || actual[0] != "keep@stats.test" {
				return false
			}
		}
		return true
	})
	for _, denied := range []struct{ uuid, auth string }{
		{"22222222-2222-4222-8222-222222222222", "private-drop"},
		{"33333333-3333-4333-8333-333333333333", "private-expires"},
	} {
		if _, err := enableVLESSRoundTrip(vless, denied.uuid, echo, payload); err == nil {
			t.Fatal("B/expiry denied VLESS authenticated")
		}
		trafficHY2(t, root, binaryPath, hPort, denied.auth, pin, echo, payload, false)
	}
	round()
	t.Log("Controller stopped; real Stats persisted; most recent B and local expiry denied both protocols while keep authenticated")
	// Real traffic alone reaches A. No counter or cycle reset is used.
	for i := 0; i < 30; i++ {
		before, err := repo.Get(scope)
		if err != nil {
			t.Fatal(err)
		}
		if before.CycleUsage >= quotaBytes {
			break
		}
		got, err := enableVLESSRoundTrip(vless, "11111111-1111-4111-8111-111111111111", echo, payload)
		if err != nil || !bytes.Equal(got, payload) {
			t.Fatal("pre-A VLESS", err)
		}
		pushWait(t, func() bool { row, err := repo.Get(scope); return err == nil && row.CycleUsage > before.CycleUsage })
	}
	pushWait(t, func() bool {
		row, err := enforcement.NewEnforcementRepo(db).Get(scope)
		return err == nil && !row.Allowed && row.Reason == "node_quota"
	})
	atA, _ := repo.Get(scope)
	if atA.CycleUsage < quotaBytes {
		t.Fatal("A reached without real cumulative traffic")
	}
	for _, tag := range []string{"v", "h"} {
		if _, err := users.GetInboundUserEmails(ctx, tag); err == nil {
			t.Fatal("A left business handler active", tag)
		}
	}
	if _, err := enableVLESSRoundTrip(vless, "11111111-1111-4111-8111-111111111111", echo, payload); err == nil {
		t.Fatal("A accepted VLESS")
	}
	trafficHY2(t, root, binaryPath, hPort, "private-keep", pin, echo, payload, false)
	trafficSnapshot(t, socket)
	sshClient, err := ssh.Dial("tcp", remote.listener.Addr().String(), &ssh.ClientConfig{User: "root", Auth: []ssh.AuthMethod{ssh.Password(pushSSHPassword)}, HostKeyCallback: ssh.FixedHostKey(remote.hostKey), Timeout: 3 * time.Second})
	if err != nil {
		t.Fatal("A removed management SSH", err)
	}
	session, err := sshClient.NewSession()
	if err != nil {
		t.Fatal(err)
	}
	management, err := session.Output("xnode snapshot --json")
	session.Close()
	sshClient.Close()
	if err != nil || !bytes.Contains(management, []byte("snapshot.xui/v1")) {
		t.Fatal("management SSH snapshot", err)
	}
	retainedPath := filepath.Join(dbPath+".bundles", hex.EncodeToString([]byte(latest.RevisionID))+".json")
	applied := trafficCommand(t, socket, "deploy.apply", map[string]string{"bundle_path": retainedPath})
	var restricted runtimeApplyEvidence
	if err := json.Unmarshal(applied.Data, &restricted); err != nil {
		t.Fatal(err)
	}
	if !applied.OK || !restricted.Enforcement.Complete {
		t.Fatalf("independent Apply under A failed: %s", applied.Data)
	}
	for _, tag := range []string{"v", "h"} {
		if _, err := users.GetInboundUserEmails(ctx, tag); err == nil {
			t.Fatal("independent Apply ignored current A", tag)
		}
	}
	t.Logf("offline A reached by real traffic cycle=%d quota=%d; all business handlers removed, API/SSH retained, new Apply reapplied A", atA.CycleUsage, quotaBytes)
	// Neither persisted rows nor an old generation can create a new receipt
	// without the original full source and the seven-field current policy.
	beforeUnavailable, _ := repo.Get(scope)
	finishAgent()
	if err := os.Rename(retainedPath, retainedPath+".held"); err != nil {
		t.Fatal(err)
	}
	oldBoot, _ = xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	startAgent()
	time.Sleep(650 * time.Millisecond)
	boot, err = xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil || boot != oldBoot {
		t.Fatal("missing source inherited receipt or rebuilt")
	}
	trafficSnapshot(t, socket)
	if err := os.Rename(retainedPath+".held", retainedPath); err != nil {
		t.Fatal(err)
	}
	policyRepo := statepolicy.NewRepository(db)
	fullPolicy, err := policyRepo.CurrentTrafficPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	legacy := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: fullPolicy.NodeUsageMode, ClientIdentities: fullPolicy.ClientIdentities, InboundIdentities: fullPolicy.InboundIdentities, OutboundIdentities: fullPolicy.OutboundIdentities}
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	finishAgent()
	startAgent()
	time.Sleep(650 * time.Millisecond)
	boot, err = xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil || boot != oldBoot {
		t.Fatal("legacy policy inherited receipt or rebuilt")
	}
	trafficSnapshot(t, socket)
	afterUnavailable, _ := repo.Get(scope)
	if afterUnavailable != beforeUnavailable {
		t.Fatal("unavailable runtime changed cumulative/raw counter")
	}
	applied = trafficCommand(t, socket, "deploy.apply", map[string]string{"bundle_path": retainedPath})
	if !applied.OK {
		t.Fatalf("independent Apply unavailable: %s", applied.Data)
	}
	pushWait(t, func() bool {
		boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
		return err == nil && boot != oldBoot
	})
	t.Log("missing original source and old four fields stayed unavailable without fake receipt; snapshot and independent full Apply remained usable")
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// Cancel while the real accepted Apply owns an installation, then wait for
	// production handler/owner drainage before considering the process closed.
	os.Remove(filepath.Join(root, "stop-entered"))
	pushWriteFile(t, filepath.Join(root, "hold-stop"), nil)
	t.Cleanup(func() { os.Remove(filepath.Join(root, "hold-stop")) })
	inflight, err := net.DialTimeout("unix", socket, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer inflight.Close()
	inflight.SetDeadline(time.Now().Add(12 * time.Second))
	requestPayload, _ := json.Marshal(map[string]string{"bundle_path": retainedPath})
	if err := json.NewEncoder(inflight).Encode(command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: "exit-apply", Command: "deploy.apply", Payload: requestPayload}); err != nil {
		t.Fatal(err)
	}
	pushWait(t, func() bool { _, err := os.Stat(filepath.Join(root, "stop-entered")); return err == nil })
	finishAgent()
	os.Remove(filepath.Join(root, "hold-stop"))
	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := counters.NewCounterRepo(reopened).Get(scope); err != nil {
		t.Fatal(err)
	}
	reopened.Close()
	t.Log("production SIGTERM exit drained owner/handlers, removed process/socket and left durable Node DB reopenable")
}

func trafficEcho(t *testing.T) string {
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
func trafficHY2(t *testing.T, root, binary string, serverPort int, auth, pin, echo string, payload []byte, allowed bool) {
	t.Helper()
	port := pushPort(t)
	config := map[string]any{"log": map[string]any{"loglevel": "error"}, "inbounds": []any{map[string]any{"listen": "127.0.0.1", "port": port, "protocol": "socks", "settings": map[string]any{"auth": "noauth"}}}, "outbounds": []any{map[string]any{"protocol": "hysteria", "settings": map[string]any{"version": 2, "address": "127.0.0.1", "port": serverPort}, "streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": auth}, "tlsSettings": map[string]any{"serverName": "localhost", "pinnedPeerCertSha256": pin}}}}}
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	fixture, err := os.CreateTemp(root, "hy-client-*.json")
	if err != nil {
		t.Fatal(err)
	}
	path := fixture.Name()
	if _, err := fixture.Write(raw); err != nil {
		t.Fatal(err)
	}
	fixture.Close()
	proc := exec.Command(binary, "run", "-config", path)
	logs, err := os.Create(path + ".log")
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	proc.Stdout, proc.Stderr = logs, logs
	if err := proc.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { proc.Process.Kill(); proc.Wait() }()
	proxy := fmt.Sprintf("127.0.0.1:%d", port)
	pushWait(t, func() bool {
		c, err := net.DialTimeout("tcp", proxy, 50*time.Millisecond)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	got, err := runtimeHysteriaSOCKSRoundTrip(proxy, echo, payload)
	if allowed && (err != nil || !bytes.Equal(got, payload)) {
		t.Fatal("official HY2 roundtrip", err)
	}
	if !allowed && err == nil {
		t.Fatal("denied HY2 authenticated")
	}
}

type pushTaskView struct {
	ID      string          `json:"id"`
	Status  string          `json:"status"`
	Phase   string          `json:"phase"`
	Payload json.RawMessage `json:"payload"`
}

func pushHTTP(t *testing.T, client *http.Client, method, url string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Close = true
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, raw
}
func pushHTTPTask(t *testing.T, client *http.Client, base, nodeID string) pushTaskView {
	t.Helper()
	status, raw := pushHTTP(t, client, http.MethodPost, base+"/api/v1/nodes/"+nodeID+"/push", []byte("{}"))
	if status != http.StatusAccepted {
		t.Fatalf("Push acceptance status=%d", status)
	}
	var envelope struct {
		OK   bool
		Data pushTaskView
	}
	if err := json.Unmarshal(raw, &envelope); err != nil || !envelope.OK || envelope.Data.ID == "" || envelope.Data.Status != "queued" {
		t.Fatal("queued Task acceptance missing")
	}
	var fields struct{ Data map[string]json.RawMessage }
	if json.Unmarshal(raw, &fields) != nil || len(fields.Data) != 9 {
		t.Fatal("accepted Task public wire changed")
	}
	return envelope.Data
}
func pushWaitTask(t *testing.T, client *http.Client, base, id string) pushTaskView {
	t.Helper()
	var task pushTaskView
	pushWait(t, func() bool {
		status, raw := pushHTTP(t, client, http.MethodGet, base+"/api/v1/tasks/"+id, nil)
		var envelope struct {
			OK   bool
			Data pushTaskView
		}
		if status != http.StatusOK || json.Unmarshal(raw, &envelope) != nil || !envelope.OK {
			t.Fatal("Task GET failed")
		}
		if envelope.Data.Status != "queued" && envelope.Data.Status != "running" {
			var fields struct{ Data map[string]json.RawMessage }
			if json.Unmarshal(raw, &fields) != nil || len(fields.Data) != 9 {
				t.Fatal("Task public wire changed")
			}
			task = envelope.Data
			return true
		}
		return false
	})
	return task
}
func pushDecodeResult(t *testing.T, raw json.RawMessage) deployment.PushResult {
	t.Helper()
	var result deployment.PushResult
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	return result
}
func pushWait(t *testing.T, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if ready() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected actual execution fact did not arrive")
}
func pushPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}
func pushWriteDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
}
func pushWriteFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

const pushSSHPassword = "private-test-ssh-input"

type pushSSHServer struct {
	listener          net.Listener
	config            *ssh.ServerConfig
	hostKey           ssh.PublicKey
	root              string
	failEligibility   bool
	eligibilityEvents []eligibilitySSHEvent
	mu                sync.Mutex
	conns             []net.Conn
	wg                sync.WaitGroup
}

func pushStartSSH(t *testing.T, root string) *pushSSHServer {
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
			go func() { defer server.wg.Done(); server.serve(conn) }()
		}
	}()
	return server
}
func (s *pushSSHServer) serve(conn net.Conn) {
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
		go func() { defer s.wg.Done(); s.session(channel, requests) }()
	}
}
func (s *pushSSHServer) session(channel ssh.Channel, requests <-chan *ssh.Request) {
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
		switch {
		case payload.Command == "mkdir -p -- /var/lib/xui/inbox":
			process = exec.Command("mkdir", "-p", "--", filepath.Join(s.root, "var/lib/xui/inbox"))
		case payload.Command == "xnode traffic policy apply --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "policy", "apply", "--json")
			process.Stdin = channel
		case payload.Command == "xnode traffic eligibility apply --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "traffic", "eligibility", "apply", "--json")
			process.Stdin = channel
		case payload.Command == "xnode snapshot --json":
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "snapshot", "--json")
		case strings.HasPrefix(payload.Command, "xnode deploy apply --json --bundle '"):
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
		if payload.Command == "xnode traffic eligibility apply --json" {
			var envelope command.CommandResponse
			_ = json.Unmarshal(stdout.Bytes(), &envelope)
			var data trafficpolicy.EligibilityResponse
			_ = json.Unmarshal(envelope.Data, &data)
			s.mu.Lock()
			lost := s.failEligibility && data.PolicyID != "" && data.Enforcement != nil
			// The fixture drops a real execution receipt, not the command.
			s.eligibilityEvents = append(s.eligibilityEvents, eligibilitySSHEvent{At: time.Now(), Data: data, Lost: lost})
			s.mu.Unlock()
			if lost {
				_, _ = channel.SendRequest("exit-status", false, []byte{0, 0, 0, 1})
				return
			}
		}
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

type pushDisk struct{ server *pushSSHServer }

func (d pushDisk) Filewrite(request *sftp.Request) (io.WriterAt, error) {
	path := filepath.Join(d.server.root, strings.TrimPrefix(request.Filepath, "/"))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	return file, err
}
func (s *pushSSHServer) close() {
	_ = s.listener.Close()
	s.mu.Lock()
	for _, conn := range s.conns {
		_ = conn.Close()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

func pushServiceTools(t *testing.T, root, binaryPath, configPath, apiAddress string) {
	preparePushServiceTools(t, root, binaryPath, configPath, apiAddress)
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_PUSH_SERVICE_ROOT", root)
	t.Setenv("XUI_PUSH_API", apiAddress)
}

func preparePushServiceTools(t *testing.T, root, binaryPath, configPath, apiAddress string) {
	t.Helper()
	argv := []string{"/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--", binaryPath, "run", "-config", configPath}
	loaded, err := json.Marshal(argv)
	if err != nil {
		t.Fatal(err)
	}
	pushWriteFile(t, filepath.Join(root, "loaded.json"), loaded)
	const script = `#!/usr/bin/python3
import json,os,shlex,signal,socket,subprocess,sys,time
from pathlib import Path
r=Path(os.environ['XUI_PUSH_SERVICE_ROOT']);a=sys.argv[1:]
def pid(): return int((r/'pid').read_text()) if (r/'pid').exists() else 0
if Path(sys.argv[0]).name=='busctl':
 if 'call' in a: print(json.dumps({'type':'o','data':['/org/freedesktop/systemd1/unit/xray_2eservice']}))
 elif 'get-property' in a and a[-1]=='ExecStart':
  argv=json.loads((r/'loaded.json').read_text());print(json.dumps({'type':'a(sasbttttuii)','data':[[argv[0],argv,False,0,0,0,0,pid(),0,0]]}))
 else: sys.exit(11)
 sys.exit(0)
cmd=a[0]
if cmd=='daemon-reload':
 unit=Path('/etc/systemd/system/xray.service').read_text()
 argv=shlex.split(next(line.removeprefix('ExecStart=') for line in unit.splitlines() if line.startswith('ExecStart=')))
 (r/'loaded.json').write_text(json.dumps(argv))
elif cmd=='show':
 if '--property=FragmentPath' in a: print('FragmentPath=/etc/systemd/system/xray.service\nDropInPaths=')
 else: print('MainPID=%d\nExecMainStartTimestamp=n/a\nExecMainStatus=0'%pid())
elif cmd=='is-active':
 print('active' if pid() else 'inactive');sys.exit(0 if pid() else 3)
elif cmd=='stop':
 with (r/'service.log').open('a') as f: f.write('stop\n')
 if (r/'hold-stop').exists():
  (r/'stop-entered').touch()
  while (r/'hold-stop').exists(): time.sleep(.01)
 old=pid()
 if old:
  os.kill(old,signal.SIGTERM)
  for n in range(200):
   p=Path('/proc/%d/stat'%old)
   if not p.exists() or p.read_text().split(') ')[1].startswith('Z'): break
   time.sleep(.01)
 (r/'pid').write_text('0')
elif cmd=='start':
 with (r/'service.log').open('a') as f: f.write('start\n')
 argv=json.loads((r/'loaded.json').read_text());log=(r/'core.log').open('ab')
 (r/'started-config.json').write_bytes(Path(argv[-1]).read_bytes())
 process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)
 host,port=os.environ['XUI_PUSH_API'].rsplit(':',1)
 for n in range(300):
  if process.poll() is not None: sys.exit(9)
  try:
   s=socket.create_connection((host,int(port)),.05);s.close();(r/'pid').write_text(str(process.pid));sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill();sys.exit(9)
elif cmd=='restart':
 subprocess.run([sys.argv[0],'stop'],check=True)
 subprocess.run([sys.argv[0],'start'],check=True)
else: sys.exit(11)
`
	for _, tool := range []string{"systemctl", "busctl"} {
		if err := os.WriteFile(filepath.Join(root, tool), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		raw, _ := os.ReadFile(filepath.Join(root, "pid"))
		pid, _ := strconv.Atoi(string(raw))
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
}
func runtimeHysteriaTestCertificate(t *testing.T, root string) (string, string, string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	cert, key := filepath.Join(root, "cert.pem"), filepath.Join(root, "key.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(der)
	return cert, key, hex.EncodeToString(hash[:])
}

func runtimeHysteriaSOCKSRoundTrip(proxy, destination string, payload []byte) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", proxy, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		return nil, err
	}
	method := make([]byte, 2)
	if _, err := io.ReadFull(conn, method); err != nil {
		return nil, err
	}
	if !bytes.Equal(method, []byte{5, 0}) {
		return nil, fmt.Errorf("SOCKS method rejected: %v", method)
	}
	host, portText, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return nil, err
	}
	request := append([]byte{5, 1, 0, 1}, net.ParseIP(host).To4()...)
	request = append(request, byte(port>>8), byte(port))
	if _, err := conn.Write(request); err != nil {
		return nil, err
	}
	reply := make([]byte, 4)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return nil, err
	}
	if reply[1] != 0 {
		return nil, fmt.Errorf("SOCKS connect rejected: %d", reply[1])
	}
	addressLength := 0
	switch reply[3] {
	case 1:
		addressLength = 4
	case 4:
		addressLength = 16
	case 3:
		length := []byte{0}
		if _, err := io.ReadFull(conn, length); err != nil {
			return nil, err
		}
		addressLength = int(length[0])
	default:
		return nil, fmt.Errorf("SOCKS reply address type %d", reply[3])
	}
	if _, err := io.ReadFull(conn, make([]byte, addressLength+2)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(payload); err != nil {
		return nil, err
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, response); err != nil {
		return nil, err
	}
	return response, nil
}

func enableVLESSRoundTrip(endpoint, id, destination string, payload []byte) ([]byte, error) {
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

type runtimeApplyEvidence struct {
	Apply        bundle.ApplyResult `json:"apply"`
	Enforcement  quota.ApplyReport  `json:"enforcement"`
	FailurePhase string             `json:"failure_phase"`
}

func trafficCommand(t *testing.T, socket, name string, payload any) command.CommandResponse {
	t.Helper()
	c, err := net.DialTimeout("unix", socket, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(12 * time.Second))
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(c).Encode(command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: "traffic-proof", Command: name, Payload: raw}); err != nil {
		t.Fatal(err)
	}
	var response command.CommandResponse
	if err := json.NewDecoder(bufio.NewReader(c)).Decode(&response); err != nil {
		t.Fatal(err)
	}
	return response
}
func trafficSnapshot(t *testing.T, socket string) {
	t.Helper()
	response := trafficCommand(t, socket, "snapshot", map[string]any{})
	var data struct {
		SchemaVersion string `json:"schema_version"`
	}
	if !response.OK || json.Unmarshal(response.Data, &data) != nil || data.SchemaVersion != "snapshot.xui/v1" {
		t.Fatal("production snapshot unavailable")
	}
}

type eligibilitySSHEvent struct {
	At   time.Time
	Data trafficpolicy.EligibilityResponse
	Lost bool
}

func (s *pushSSHServer) eligibilityReceipts() []eligibilitySSHEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]eligibilitySSHEvent(nil), s.eligibilityEvents...)
}
func (s *pushSSHServer) dropEligibility(value bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failEligibility = value
}
