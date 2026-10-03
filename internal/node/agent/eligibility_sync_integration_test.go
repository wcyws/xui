//go:build linux

package agent_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"golang.org/x/crypto/ssh"
	"io"
	"log/slog"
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
)

func TestEligibilityProductionCLI(t *testing.T) {
	binaryPath := os.Getenv("XRAY_BINARY")
	if binaryPath == "" {
		t.Fatal("set XRAY_BINARY to official Xray 26.7.28 / 5ca6f4b")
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
	cert, key, _ := runtimeHysteriaTestCertificate(t, root)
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
	endpoint := fmt.Sprintf("127.0.0.1:%d", vPort)
	payload := []byte("eligibility-public-seam")
	uuid := "11111111-1111-4111-8111-111111111111"
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("initial new connection", err)
	}
	tuple := []byte(`["keep",false,"quota_exhausted",null]`)
	sum := sha256.Sum256(tuple)
	id := hex.EncodeToString(sum[:])
	request := []byte(fmt.Sprintf(`{"node_id":"traffic-node","client_id":"keep","policy_id":%q,"eligible":false,"reason":"quota_exhausted","expires_at":null}`, id))
	cliCall := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "traffic", "eligibility", "apply", "--json")
	cliCall.Stdin = bytes.NewReader(request)
	output, err := cliCall.Output()
	if err != nil {
		t.Fatalf("eligibility CLI must persist and execute: %v %s", err, output)
	}
	var response command.CommandResponse
	if err := json.Unmarshal(output, &response); err != nil {
		t.Fatal(err)
	}
	var data struct {
		Saved         bool   `json:"saved"`
		Execution     string `json:"execution"`
		Applicability string `json:"applicability"`
		Enforcement   struct {
			Complete   bool   `json:"complete"`
			RevisionID string `json:"revision_id"`
			CoreBootID string `json:"core_boot_id"`
		} `json:"enforcement"`
	}
	if err := json.Unmarshal(response.Data, &data); err != nil {
		t.Fatal(err)
	}
	if !response.OK || !data.Saved || data.Execution != "complete" || data.Applicability != "applicable" || !data.Enforcement.Complete || data.Enforcement.RevisionID != first.RevisionID || data.Enforcement.CoreBootID == "" {
		t.Fatalf("actual saved/F05 receipt: %s", output)
	}
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("new connection still allowed after successful deny")
	}
	t.Logf("CLI/UDS saved deny and immediately enforced revision=%s boot=%s", data.Enforcement.RevisionID, data.Enforcement.CoreBootID)
	// The frozen allow wire predates the deny; independent Apply must filter it
	// before the first Core start, and commit exactly those effective limits.
	frozenPath := filepath.Join(nodeRoot, "var/lib/xui/inbox", first.RevisionID+".json")
	frozen, err := os.ReadFile(frozenPath)
	if err != nil {
		t.Fatal(err)
	}
	apply := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "deploy", "apply", "--json", "--bundle", frozenPath)
	applied, err := apply.Output()
	if err != nil {
		t.Fatalf("old Bundle apply: %v %s", err, applied)
	}
	started, err := os.ReadFile(filepath.Join(root, "started-config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(started, []byte(uuid)) {
		t.Fatal("old allow Bundle started denied identity before reconciliation")
	}
	current, err := statepolicy.NewRepository(db).CurrentTrafficPolicy(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range current.ClientEligibilities {
		if e.ClientID == "keep" && (e.Eligible || e.Reason != "quota_exhausted") {
			t.Fatal("policy commit did not save same effective deny")
		}
	}
	after, err := os.ReadFile(frozenPath)
	if err != nil || !bytes.Equal(frozen, after) {
		t.Fatal("received raw wire changed", err)
	}
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("old Push reopened denied client")
	}
	t.Log("old allow wire preserved; first actual Core start and committed policy use independent deny")
	send := func(clientID string, eligible bool, reason string, expiry *time.Time) (trafficpolicy.EligibilityResponse, error) {
		value := trafficpolicy.ClientEligibility{ClientID: clientID, Eligible: eligible, Reason: reason, ExpiresAt: expiry}
		req := trafficpolicy.EligibilityRequest{NodeID: nodeID, ReceivedEligibility: trafficpolicy.ReceivedEligibility{ClientID: clientID, PolicyID: trafficpolicy.EligibilityContentID(value), Eligible: eligible, Reason: reason, ExpiresAt: expiry}}
		wire, _ := json.Marshal(req)
		commandLine := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "traffic", "eligibility", "apply", "--json")
		commandLine.Stdin = bytes.NewReader(wire)
		output, callErr := commandLine.Output()
		var envelope command.CommandResponse
		var data trafficpolicy.EligibilityResponse
		if err := json.Unmarshal(output, &envelope); err != nil {
			t.Fatalf("eligibility response: %v", err)
		}
		if err := json.Unmarshal(envelope.Data, &data); err != nil {
			t.Fatal(err)
		}
		return data, callErr
	}

	meta := statecore.NewMetaRepository(db)
	eligibilityKey := "traffic.eligibility." + hex.EncodeToString([]byte("keep"))
	savedBefore, err := meta.GetMeta(eligibilityKey)
	if err != nil {
		t.Fatal(err)
	}
	bootBefore, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_eligibility_save BEFORE UPDATE ON node_meta WHEN NEW.key='traffic.eligibility.6b656570' BEGIN SELECT RAISE(FAIL,'eligibility-save-failure'); END`); err != nil {
		t.Fatal(err)
	}
	failedSave, err := send("keep", true, "", nil)
	if err == nil || failedSave.Saved || failedSave.Execution != "error" || failedSave.FailurePhase != "save" || failedSave.Enforcement != nil {
		t.Fatalf("failed persistence falsely enforced: %#v %v", failedSave, err)
	}
	if _, err := db.Exec(`DROP TRIGGER reject_eligibility_save`); err != nil {
		t.Fatal(err)
	}
	persisted, _ := meta.GetMeta(eligibilityKey)
	if persisted != savedBefore {
		t.Fatal("failed save changed prior eligibility")
	}
	if err := meta.SetMeta(eligibilityKey, "broken"); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "deploy", "apply", "--json", "--bundle", frozenPath).Output(); err == nil {
		t.Fatalf("corrupt carrier fell back to Bundle allow: %s", output)
	}
	bootAfter, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil || bootAfter != bootBefore {
		t.Fatal("save/read failure replaced runtime", err)
	}
	if err := meta.SetMeta(eligibilityKey, savedBefore); err != nil {
		t.Fatal(err)
	}

	// Keep the actual Push stopped in the service-management boundary. A queued
	// F12 may save only after this independent Apply has finished its window.
	pushWriteFile(t, filepath.Join(root, "hold-stop"), nil)
	pushDone := make(chan error, 1)
	go func() {
		_, err := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "deploy", "apply", "--json", "--bundle", frozenPath).Output()
		pushDone <- err
	}()
	pushWait(t, func() bool { _, err := os.Stat(filepath.Join(root, "stop-entered")); return err == nil })
	type received struct {
		data trafficpolicy.EligibilityResponse
		err  error
	}
	eligibilityDone := make(chan received, 1)
	go func() { data, err := send("keep", true, "", nil); eligibilityDone <- received{data, err} }()
	select {
	case <-eligibilityDone:
		t.Fatal("qualification interleaved within Push")
	case <-time.After(150 * time.Millisecond):
	}
	if err := os.Remove(filepath.Join(root, "hold-stop")); err != nil {
		t.Fatal(err)
	}
	if err := <-pushDone; err != nil {
		t.Fatal("held independent Push", err)
	}
	allowed := <-eligibilityDone
	if allowed.err != nil || allowed.data.Execution != "complete" {
		t.Fatalf("queued last-saved allow: %#v %v", allowed.data, allowed.err)
	}
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("queued allow not effective", err)
	}
	absent, err := send("absent-member", false, "disabled", nil)
	if err != nil || !absent.Saved || absent.Applicability != "not_applicable" || absent.Enforcement != nil {
		t.Fatalf("live paired nonmember: %#v %v", absent, err)
	}
	// The fault is at a real persistence boundary after Core actions. It also
	// fails the one controlled recovery; subsequent F12 must save without retry.
	if _, err := db.Exec(`CREATE TRIGGER reject_eligibility BEFORE UPDATE ON enforcement_states WHEN NEW.scope_type='client' AND NEW.scope_id='keep' AND NEW.allowed=0 BEGIN SELECT RAISE(FAIL,'eligibility-receipt-failure'); END`); err != nil {
		t.Fatal(err)
	}
	partial, err := send("keep", false, "quota_exhausted", nil)
	if err == nil || !partial.Saved || partial.Execution != "partial" || partial.Enforcement == nil || partial.Enforcement.Complete || partial.Recovery == nil || partial.Recovery.Restored {
		t.Fatalf("actual F05 partial/recovery failure: %#v %v", partial, err)
	}
	blockedBoot := partial.Recovery.Enforcement.CoreBootID
	if _, err := db.Exec(`DROP TRIGGER reject_eligibility`); err != nil {
		t.Fatal(err)
	}
	duplicate, err := send("keep", false, "quota_exhausted", nil)
	if err == nil || !duplicate.Saved || duplicate.Execution != "unavailable" || duplicate.Enforcement != nil || duplicate.Recovery != nil {
		t.Fatalf("blocked duplicate retried: %#v %v", duplicate, err)
	}
	latest, err := send("keep", true, "", nil)
	if err == nil || !latest.Saved || latest.Execution != "unavailable" || latest.Recovery != nil {
		t.Fatalf("blocked allow retried: %#v %v", latest, err)
	}
	runtimeBoot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil || runtimeBoot != blockedBoot {
		t.Fatal("blocked request rebuilt Core", err)
	}
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("blocked allow bypassed owner")
	}
	if output, err := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "deploy", "apply", "--json", "--bundle", frozenPath).Output(); err != nil {
		t.Fatalf("independent Push must recover: %v %s", err, output)
	}
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("successful independent Push did not establish latest allow", err)
	}
	expired := time.Now().UTC().Add(-time.Second)
	expiry, err := send("keep", true, "", &expired)
	if err != nil || expiry.Execution != "complete" || !hasDeniedClient(expiry.Enforcement, "keep") {
		t.Fatalf("received allow ignored local expiry: %#v %v", expiry, err)
	}
	if got, err := enableVLESSRoundTrip(endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("expired allow opened new connection")
	}
	t.Log("queued F12 followed Push; actual partial preserved, one recovery failed, duplicate/allow saved while blocked, independent Push restored window, local expiry still constrained allow")
	// A new lifecycle without the confirmed source cannot certify even absence.
	finishAgent()
	retained := filepath.Join(dbPath+".bundles", hex.EncodeToString([]byte(first.RevisionID))+".json")
	if err := os.Rename(retained, retained+".held"); err != nil {
		t.Fatal(err)
	}
	canonicalBytes, err := os.ReadFile(canonical)
	if err != nil {
		t.Fatal(err)
	}
	pushWriteFile(t, canonical, bytes.Replace(canonicalBytes, []byte(`"200ms"`), []byte(`"1h"`), 1))
	startAgent()
	unknown, err := send("absent-member", false, "disabled", nil)
	if err == nil || !unknown.Saved || unknown.Applicability != "unknown" || unknown.Execution != "unavailable" || unknown.Enforcement != nil {
		t.Fatalf("source-less absence fabricated applicability: %#v %v", unknown, err)
	}
	if err := os.Rename(retained+".held", retained); err != nil {
		t.Fatal(err)
	}
	// This accepted F12 saves first, then stops in its actual controlled rebuild.
	// Cancellation drains that owner call before the Agent process closes its DB.
	_ = os.Remove(filepath.Join(root, "stop-entered"))
	pushWriteFile(t, filepath.Join(root, "hold-stop"), nil)
	canceled := make(chan error, 1)
	value := trafficpolicy.ClientEligibility{ClientID: "keep", Reason: "disabled"}
	requestWire, _ := json.Marshal(trafficpolicy.EligibilityRequest{NodeID: nodeID, ReceivedEligibility: trafficpolicy.ReceivedEligibility{ClientID: "keep", PolicyID: trafficpolicy.EligibilityContentID(value), Reason: "disabled"}})
	go func() {
		cmd := exec.Command("chroot", nodeRoot, "/usr/local/bin/xnode", "traffic", "eligibility", "apply", "--json")
		cmd.Stdin = bytes.NewReader(requestWire)
		_, err := cmd.Output()
		canceled <- err
	}()
	pushWait(t, func() bool { _, err := os.Stat(filepath.Join(root, "stop-entered")); return err == nil })
	finishAgent()
	select {
	case <-canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("accepted eligibility handler did not drain")
	}
	_ = os.Remove(filepath.Join(root, "hold-stop"))
	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	persisted, err = statecore.NewMetaRepository(reopened).GetMeta("traffic.eligibility." + hex.EncodeToString([]byte("keep")))
	reopened.Close()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := trafficpolicy.DecodeReceivedEligibility([]byte(persisted))
	if err != nil || saved.Reason != "disabled" {
		t.Fatal("canceled accepted save lost", err)
	}
	t.Log("fresh missing source reported saved/unknown; cancellation drained accepted F12 and handler, preserved saved qualification, then Agent exited and DB reopened")

}

// The sole service-manager substitution is the same real-Core fixture as 1805.
// proot maps only the two fixed configuration directories; /proc, executable,
// sockets and Core API remain real host resources with distinct identities.
type eligibilityNode struct {
	id, root, dbPath, socket, api, endpoint, active, agentExecutable string
	db                                                               *sql.DB
	remote                                                           *pushSSHServer
	env                                                              []string
	agentPID                                                         int
	traces                                                           []*exec.Cmd
	launcher                                                         io.WriteCloser
}

func newEligibilityNode(t *testing.T, root, id, binary, cli, agentExecutable string) *eligibilityNode {
	t.Helper()
	n := &eligibilityNode{id: id, root: filepath.Join(root, id), agentExecutable: agentExecutable}
	for _, dir := range []string{"units", "agent-config", "etc/xui/agent", "var/lib/xui", "usr/local/bin"} {
		pushWriteDir(t, filepath.Join(n.root, dir))
	}
	n.dbPath = filepath.Join(n.root, "state.db")
	n.socket = filepath.Join(n.root, "a")
	n.api = fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	n.endpoint = fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	n.active = filepath.Join(n.root, "active.json")
	raw, err := os.ReadFile(cli)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(n.root, "usr/local/bin/xnode"), raw, 0700); err != nil {
		t.Fatal(err)
	}
	pushWriteFile(t, filepath.Join(n.root, "etc/xui/agent/config.json"), []byte(fmt.Sprintf(`{"ipc_socket_path":"/a","core":{"type":"xray","api_address":%q}}`, n.api)))
	pushWriteFile(t, filepath.Join(n.root, "agent-config/config.json"), []byte(fmt.Sprintf(`{"traffic_interval":"200ms","state_db_path":%q,"ipc_socket_path":%q,"core":{"type":"xray","api_address":%q}}`, n.dbPath, n.socket, n.api)))
	pushWriteFile(t, n.active, []byte(`{"outbounds":[{"protocol":"freedom"}]}`))
	preparePushServiceTools(t, n.root, binary, n.active, n.api)
	n.env = append(os.Environ(), "PATH="+n.root+":"+os.Getenv("PATH"), "XUI_PUSH_SERVICE_ROOT="+n.root, "XUI_PUSH_API="+n.api)
	n.db, err = statecore.OpenStateDB(n.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(n.db); err != nil {
		t.Fatal(err)
	}
	if err := statecore.NewMetaRepository(n.db).SetMeta(statecore.NodeIDMetaKey, id); err != nil {
		t.Fatal(err)
	}
	if _, err := counters.NewCounterRepo(n.db).AddDelta(counters.TrafficScope{Type: "node", ID: id}, counters.TrafficDelta{}, 0, 0, 0, "prepared"); err != nil {
		t.Fatal(err)
	}
	n.remote = pushStartSSH(t, n.root)
	t.Cleanup(func() {
		n.remote.close()
		if n.agentPID > 0 {
			_ = syscall.Kill(n.agentPID, syscall.SIGTERM)
		}
		raw, _ := os.ReadFile(filepath.Join(n.root, "pid"))
		pid, _ := strconv.Atoi(string(raw))
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
		for _, trace := range n.traces {
			_ = syscall.Kill(-trace.Process.Pid, syscall.SIGTERM)
		}
		n.db.Close()
	})
	n.start(t)
	return n
}
func (n *eligibilityNode) start(t *testing.T) {
	t.Helper()
	if n.launcher == nil {
		log, err := os.OpenFile(filepath.Join(n.root, "agent.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { log.Close() })
		// Keep the mapping tracer alive across Agent lifetimes so its real Core
		// descendants retain the same /proc executable translation on restart.
		process := exec.Command("proot", "-b", filepath.Join(n.root, "units")+":/etc/systemd/system", "-b", filepath.Join(n.root, "agent-config")+":/etc/xui/agent", "/bin/sh", "-c", `while read -r start; do "$1" & agent=$!; echo "$agent" > "$2"; wait "$agent"; done`, "agent-fixture", n.agentExecutable, filepath.Join(n.root, "agent-pid"))
		process.Env = n.env
		process.Stdout, process.Stderr = log, log
		process.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		n.launcher, err = process.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := process.Start(); err != nil {
			t.Fatal(err)
		}
		n.traces = append(n.traces, process)
		t.Cleanup(func() { n.launcher.Close() })
		go func() { _ = process.Wait() }()
	}
	if _, err := fmt.Fprintln(n.launcher, "start"); err != nil {
		t.Fatal(err)
	}
	pushWait(t, func() bool { _, err := os.Stat(n.socket); return err == nil })
	rawPID, err := os.ReadFile(filepath.Join(n.root, "agent-pid"))
	if err != nil {
		t.Fatal(err)
	}
	n.agentPID, err = strconv.Atoi(strings.TrimSpace(string(rawPID)))
	if err != nil || n.agentPID <= 0 {
		t.Fatal("real Agent child PID missing", err)
	}
	argv, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", n.agentPID))
	if err != nil || !bytes.Equal(bytes.Split(argv, []byte{0})[0], []byte(n.agentExecutable)) {
		t.Fatal("real Agent executable argv mismatch", err)
	}
	t.Logf("Node=%s AgentPID=%d db=%s API=%s socket=%s independent unit=%s", n.id, n.agentPID, n.dbPath, n.api, n.socket, filepath.Join(n.root, "units/xray.service"))
}
func (n *eligibilityNode) stop(t *testing.T) {
	t.Helper()
	if err := syscall.Kill(n.agentPID, syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	pushWait(t, func() bool { _, err := os.Stat(n.socket); return os.IsNotExist(err) })
	n.agentPID = 0
}
func (n *eligibilityNode) cli(args []string, stdin []byte) ([]byte, error) {
	cmd := exec.Command("chroot", append([]string{n.root, "/usr/local/bin/xnode"}, args...)...)
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd.Output()
}

func TestEligibilityDualNodeProductionPolling(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	controllerBinary := os.Getenv("XUI_CONTROLLER_BINARY")
	evidence := os.Getenv("XUI_EVIDENCE_ROOT")
	if binary == "" || controllerBinary == "" || evidence == "" {
		t.Fatal("official XRAY_BINARY, production XUI_CONTROLLER_BINARY, assigned XUI_EVIDENCE_ROOT required")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatal("pinned official Core required", err)
	}
	root, err := os.MkdirTemp(evidence, "dual-")
	if err != nil {
		t.Fatal(err)
	}
	t.Log("retained production evidence", root)
	hostUnit, hostErr := os.ReadFile("/etc/systemd/system/xray.service")
	t.Cleanup(func() {
		after, err := os.ReadFile("/etc/systemd/system/xray.service")
		if !bytes.Equal(hostUnit, after) || os.IsNotExist(err) != os.IsNotExist(hostErr) {
			t.Error("host unit changed")
		}
	})
	cli := filepath.Join(root, "xnode")
	agentExecutable := filepath.Join(root, "xnode-agent")
	for target, pkg := range map[string]string{cli: "./cmd/xnode", agentExecutable: "./cmd/xnode-agent"} {
		build := exec.Command("go", "build", "-o", target, pkg)
		build.Dir = "../../.."
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if output, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v %s", pkg, err, output)
		}
	}
	a := newEligibilityNode(t, root, "node-a", binary, cli, agentExecutable)
	b := newEligibilityNode(t, root, "node-b", binary, cli, agentExecutable)
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	centerDB := filepath.Join(root, "center.db")
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: centerDB, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	secret := bytes.Repeat([]byte{0x63}, 32)
	codec := controllercredentials.NewSecretCodec(secret).Value()
	encrypted := codec.Encode([]byte(pushSSHPassword)).Value()
	if _, err := storecredentials.NewRepository(db, tx).Create(ctx, controllercredentials.SSHCredential{ID: "credential", Name: "fixture", Kind: controllercredentials.CredentialKindPassword, Username: "root", EncryptedSecret: encrypted}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(db, tx)
	policies := storetraffic.NewRepository(db)
	nodes := storenodes.NewRepository(db, tx)
	drafts := storedrafts.NewRepository(db, tx)
	const clientID = "shared-client"
	const uuid = "11111111-1111-4111-8111-111111111111"
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: clientID, Name: clientID, Email: "display@example.test", VLESSUUID: uuid, HY2Auth: "unused-fixture", XrayUserStatIdentity: "shared@stats.test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: clientID, Enabled: true, QuotaBytes: 3000}); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*eligibilityNode{a, b} {
		host, portText, _ := net.SplitHostPort(n.remote.listener.Addr().String())
		port, _ := strconv.Atoi(portText)
		if _, err := nodes.Create(ctx, domainnodes.Node{ID: n.id, Alias: n.id, Host: host, SSHPort: port, CredentialID: "credential"}); err != nil {
			t.Fatal(err)
		}
		if _, err := nodes.SaveHostKey(ctx, domainnodes.HostKeyRecord{NodeID: n.id, Algorithm: n.remote.hostKey.Type(), MarshaledPublicKey: n.remote.hostKey.Marshal(), Fingerprint: ssh.FingerprintSHA256(n.remote.hostKey)}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: n.id, ClientID: clientID, Enabled: true, InboundIDs: []string{"v"}}); err != nil {
			t.Fatal(err)
		}
		if _, err := policies.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: n.id, QuotaBytes: 1 << 30, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
			t.Fatal(err)
		}
		_, vp, _ := net.SplitHostPort(n.endpoint)
		vPort, _ := strconv.Atoi(vp)
		document := controllerdrafts.Document{SchemaVersion: controllerdrafts.DocumentSchemaVersion, Inbounds: []controllerdrafts.InboundConfig{{ID: "v", Tag: "v", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: vPort, DefaultOutboundID: "out", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}}, Outbounds: []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "out", Tag: "out", Protocol: ir.ProtocolFreedom}, Freedom: outbound.FreedomConfig{DomainStrategy: "UseIPv4", FinalRules: []outbound.FreedomFinalRule{{Action: "allow", Network: []string{"tcp"}, IP: []string{"127.0.0.0/8"}}}}}}, Core: controllerdrafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: n.api}, RawPatch: controllerdrafts.RawPatch{Present: true, Value: json.RawMessage(`{"log":{"loglevel":"warning"}}`)}}
		if _, err := drafts.GetOrCreate(ctx, n.id); err != nil {
			t.Fatal(err)
		}
		if _, err := drafts.Save(ctx, controllerdrafts.Draft{NodeID: n.id, Version: 2, Document: document}); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("explicit fixture: same Client/UUID/stat identity; distinct NodeDB/Core/API/socket; A=1GiB each, global B=3000 bytes; independent saved Draft and enabled v bindings")
	centerPort := pushPort(t)
	address := fmt.Sprintf("127.0.0.1:%d", centerPort)
	centerLog, err := os.Create(filepath.Join(root, "controller.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer centerLog.Close()
	center := exec.Command(controllerBinary)
	center.Env = append(os.Environ(), "XUI_CONTROLLER_DB_PATH="+centerDB, "XUI_CONTROLLER_HTTP_BIND_ADDRESS=127.0.0.1", "XUI_CONTROLLER_HTTP_PORT="+strconv.Itoa(centerPort), "XUI_CONTROLLER_SECRET_KEY="+base64.StdEncoding.EncodeToString(secret))
	center.Stdout = centerLog
	center.Stderr = centerLog
	if err := center.Start(); err != nil {
		t.Fatal(err)
	}
	centerDone := make(chan error, 1)
	go func() { centerDone <- center.Wait() }()
	t.Cleanup(func() {
		_ = center.Process.Signal(syscall.SIGTERM)
		select {
		case <-centerDone:
		case <-time.After(5 * time.Second):
			_ = center.Process.Kill()
			t.Error("Controller failed to drain")
		}
	})
	pushWait(t, func() bool {
		conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			conn.Close()
		}
		return err == nil
	})
	httpClient := &http.Client{Timeout: 10 * time.Second}
	base := "http://" + address
	push := func(n *eligibilityNode) deployment.PushResult {
		task := pushHTTPTask(t, httpClient, base, n.id)
		task = pushWaitTask(t, httpClient, base, task.ID)
		r := pushDecodeResult(t, task.Payload)
		if task.Status != "succeeded" || r.Outcome != "applied" {
			t.Fatalf("Push %s status=%s phase=%s outcome=%s", n.id, task.Status, r.Phase, r.Outcome)
		}
		return r
	}
	pa, pb := push(a), push(b)
	frozenPath := filepath.Join(b.root, "var/lib/xui/inbox", pb.RevisionID+".json")
	frozen, err := os.ReadFile(frozenPath)
	if err != nil {
		t.Fatal(err)
	}
	newer := push(b)
	if newer.RevisionID == pb.RevisionID {
		t.Fatal("independent revision not assigned")
	}
	if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: b.id, ClientID: clientID, Enabled: false, InboundIDs: []string{}}); err != nil {
		t.Fatal(err)
	}
	t.Logf("Push revisions A=%s B=%s; frozen older allow B=%s; B Binding now disabled/empty without Push", pa.RevisionID, newer.RevisionID, pb.RevisionID)
	b.remote.dropEligibility(true)
	echo := trafficEcho(t)
	payload := bytes.Repeat([]byte("x"), 1024)
	for _, n := range []*eligibilityNode{a, b} {
		got, err := enableVLESSRoundTrip(n.endpoint, uuid, echo, payload)
		if err != nil || !bytes.Equal(got, payload) {
			t.Fatal("initial real traffic", n.id, err)
		}
	}
	waitEligibility(t, ctx, func() bool {
		events := b.remote.eligibilityReceipts()
		for _, e := range events {
			if e.Lost && e.Data.Execution == "complete" && e.Data.Enforcement != nil && hasDeniedClient(e.Data.Enforcement, clientID) {
				return true
			}
		}
		return false
	})
	ledger := storetraffic.NewContributionRepository(db)
	before, err := ledger.GetClientLedger(ctx, clientID)
	if err != nil || before.Usage == nil || len(before.Watermarks) != 2 {
		t.Fatalf("cross Node ledger: %#v %v", before, err)
	}
	if before.Usage.CycleUplink+before.Usage.CycleDownlink < 3000 {
		t.Fatal("global B did not cross threshold")
	}
	for _, w := range before.Watermarks {
		if w.UplinkHighWatermark+w.DownlinkHighWatermark >= 3000 {
			t.Fatal("scenario did not require cross-node total")
		}
	}
	b.remote.dropEligibility(false)
	cutoff := time.Now()
	waitEligibility(t, ctx, func() bool {
		for _, e := range b.remote.eligibilityReceipts() {
			if e.At.After(cutoff) && !e.Lost && e.Data.Execution == "complete" && e.Data.Enforcement != nil && e.Data.PolicyID == trafficpolicy.EligibilityContentID(trafficpolicy.ClientEligibility{ClientID: clientID, Reason: "quota_exhausted"}) {
				return true
			}
		}
		return false
	})
	after, err := ledger.GetClientLedger(ctx, clientID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatalf("default duplicate polling changed ledger: before=%#v after=%#v err=%v", before, after, err)
	}
	var policyID string
	for _, n := range []*eligibilityNode{a, b} {
		var last eligibilitySSHEvent
		for _, e := range n.remote.eligibilityReceipts() {
			if !e.Lost && e.Data.Execution == "complete" {
				last = e
			}
		}
		if !last.Data.Saved || last.Data.Enforcement == nil || !last.Data.Enforcement.Complete || last.Data.Enforcement.NodeID != n.id || last.Data.PolicyID != trafficpolicy.EligibilityContentID(trafficpolicy.ClientEligibility{ClientID: clientID, Reason: "quota_exhausted"}) {
			t.Fatalf("Node %s lacks saved actual deny receipt", n.id)
		}
		if policyID == "" {
			policyID = last.Data.PolicyID
		} else if policyID != last.Data.PolicyID {
			t.Fatal("Nodes received different deny content")
		}
		if got, err := enableVLESSRoundTrip(n.endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
			t.Fatal("new connection allowed", n.id)
		}
		users, err := xray.NewUserProvider(n.api).GetInboundUserEmails(ctx, "v")
		if err != nil || len(users) != 0 {
			t.Fatal("Core API no longer manageable or user present", n.id, err)
		}
		if _, err := n.cli([]string{"snapshot", "--json"}, nil); err != nil {
			t.Fatal("CLI management unavailable", err)
		}
		encoded, _ := json.MarshalIndent(n.remote.eligibilityReceipts(), "", "  ")
		pushWriteFile(t, filepath.Join(n.root, "safe-ssh-receipts.json"), encoded)
		t.Logf("Node=%s saved deny policy=%s actual revision=%s boot=%s Complete=true", n.id, last.Data.PolicyID, last.Data.Enforcement.RevisionID, last.Data.Enforcement.CoreBootID)
	}
	t.Logf("production 30s polling repaired real lost SSH receipt; duplicate preserved global cycle=%d/%d and directional watermarks", after.Usage.CycleUplink, after.Usage.CycleDownlink)
	applied, err := b.cli([]string{"deploy", "apply", "--json", "--bundle", frozenPath}, nil)
	if err != nil {
		t.Fatalf("frozen old independent Push: %v %s", err, applied)
	}
	started, err := os.ReadFile(filepath.Join(b.root, "started-config.json"))
	if err != nil || bytes.Contains(started, []byte(uuid)) {
		t.Fatal("old allow started denied identity", err)
	}
	if raw, _ := os.ReadFile(frozenPath); !bytes.Equal(raw, frozen) {
		t.Fatal("old wire mutated")
	}
	oldPID, _ := os.ReadFile(filepath.Join(b.root, "pid"))
	restartAt := time.Now()
	b.stop(t)
	b.start(t)
	waitEligibility(t, ctx, func() bool {
		newPID, _ := os.ReadFile(filepath.Join(b.root, "pid"))
		return len(newPID) > 0 && string(newPID) != "0" && !bytes.Equal(oldPID, newPID)
	})
	if got, err := enableVLESSRoundTrip(b.endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("restart bypassed deny")
	}
	var restarted trafficpolicy.EligibilityResponse
	waitEligibility(t, ctx, func() bool {
		for _, e := range b.remote.eligibilityReceipts() {
			if e.At.After(restartAt) && !e.Lost && e.Data.Saved && e.Data.PolicyID == policyID && e.Data.Execution == "complete" && e.Data.Enforcement != nil && e.Data.Enforcement.Complete && e.Data.Enforcement.RevisionID == pb.RevisionID {
				restarted = e.Data
				return true
			}
		}
		return false
	})
	if users, err := xray.NewUserProvider(b.api).GetInboundUserEmails(ctx, "v"); err != nil || len(users) != 0 {
		t.Fatal("restarted Core not manageable or identity present", err)
	}
	for _, n := range []*eligibilityNode{a, b} {
		encoded, err := json.MarshalIndent(n.remote.eligibilityReceipts(), "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		pushWriteFile(t, filepath.Join(n.root, "safe-ssh-receipts.json"), encoded)
	}
	encoded, err := json.MarshalIndent(after, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	pushWriteFile(t, filepath.Join(root, "duplicate-ledger.json"), encoded)
	t.Logf("frozen older allow Bundle sha256=%x unchanged; restarted Node=%s revision=%s Core=%s boot=%s F05 Complete=true; deny and management retained", sha256.Sum256(frozen), b.id, restarted.Enforcement.RevisionID, restarted.Enforcement.CoreType, restarted.Enforcement.CoreBootID)
}
func hasDeniedClient(report *trafficpolicy.EligibilityEnforcement, clientID string) bool {
	for _, r := range report.Recorded {
		if r.Scope.Type == "client" && r.Scope.ID == clientID && !r.Allowed {
			return true
		}
	}
	return false
}
func waitEligibility(t *testing.T, ctx context.Context, ready func() bool) {
	t.Helper()
	for !ready() {
		select {
		case <-ctx.Done():
			t.Fatal("production eligibility condition timeout", ctx.Err())
		case <-time.After(50 * time.Millisecond):
		}
	}
}
