//go:build linux

package agent_test

import (
	"bytes"
	"context"
	"crypto/sha256"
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
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"golang.org/x/crypto/ssh"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

}
