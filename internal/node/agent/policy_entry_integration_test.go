//go:build linux

package agent_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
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
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"golang.org/x/crypto/ssh"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
)

func TestPolicyEntryPublicOwnerAndEffective(t *testing.T) {
	root := t.TempDir()
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "state.db")
	socket := filepath.Join(root, "a")
	r := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: "node-a", Root: root, StateDBPath: path, AgentBinary: "/bin/true", DryRun: true})
	if r.IsErr() {
		t.Fatal(r.Err())
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- agent.RunAgent(ctx, agent.AgentConfig{StateDBPath: path, IPCSocketPath: socket}) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("Agent failed to drain")
		}
	})
	pushWait(t, func() bool {
		c, err := net.Dial("unix", socket)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	request := trafficpolicy.NodeQuotaRequest{NodeID: "node-a", ReceivedNodeQuota: trafficpolicy.ReceivedNodeQuota{NodeQuotaBytes: 17, NodeUsageMode: trafficpolicy.NodeUsageModeOutboundOnly, PolicyID: trafficpolicy.NodeQuotaContentID(17, trafficpolicy.NodeUsageModeOutboundOnly)}}
	call := func(raw []byte) command.CommandResponse {
		t.Helper()
		c, err := net.Dial("unix", socket)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_ = c.SetDeadline(time.Now().Add(5 * time.Second))
		req := command.CommandRequest{SchemaVersion: command.SchemaVersionV1, RequestID: "policy-test", Command: trafficpolicy.NodeQuotaCommand, Payload: raw}
		if err := json.NewEncoder(c).Encode(req); err != nil {
			t.Fatal(err)
		}
		line, err := bufio.NewReader(c).ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		var response command.CommandResponse
		if err := json.Unmarshal(line, &response); err != nil {
			t.Fatal(err)
		}
		return response
	}
	raw, _ := json.Marshal(request)
	response := call(raw)
	var receipt trafficpolicy.NodeQuotaResponse
	if err := json.Unmarshal(response.Data, &receipt); err != nil {
		t.Fatal(err)
	}
	if response.OK || !receipt.Saved || receipt.Execution != "unavailable" || receipt.Applicability != "unknown" || receipt.FailurePhase != "source" {
		t.Fatalf("no-source receipt %+v", receipt)
	}
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := statepolicy.NewEligibilityStore(statecore.NewMetaRepository(db), statepolicy.NewRepository(db))
	quota := int64(100)
	seed := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: &quota, ClientEligibilities: []trafficpolicy.ClientEligibility{}, InboundMemberships: []trafficpolicy.InboundMembership{}}
	effective, err := store.ResolveEligibility(ctx, seed)
	if err != nil {
		t.Fatal(err)
	}
	if *effective.NodeQuotaBytes != 17 || effective.NodeUsageMode != trafficpolicy.NodeUsageModeOutboundOnly || *seed.NodeQuotaBytes != 100 {
		t.Fatal("independent A did not override valid raw seed")
	}
	seed.NodeUsageMode = "invalid"
	if _, err := store.ResolveEligibility(ctx, seed); err == nil {
		t.Fatal("independent A rescued invalid raw")
	}
	request.NodeID = "wrong-node"
	raw, _ = json.Marshal(request)
	response = call(raw)
	if response.OK {
		t.Fatal("wrong target saved")
	}
	var wrong trafficpolicy.NodeQuotaResponse
	_ = json.Unmarshal(response.Data, &wrong)
	if wrong.Saved {
		t.Fatal("wrong target mutated")
	}
	raw = []byte(`{"node_id":"node-a","policy_id":"bad","node_quota_bytes":0,"node_usage_mode":"sum_in_out"}`)
	if call(raw).OK {
		t.Fatal("invalid content accepted")
	}
}

func newPolicyEntryNode(t *testing.T, root, id, binary, cli, agentExecutable string) *eligibilityNode {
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
	initialized := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: id, Root: n.root, StateDBPath: n.dbPath, AgentBinary: agentExecutable, DryRun: true})
	if initialized.IsErr() {
		t.Fatal(initialized.Err())
	}
	n.db, err = statecore.OpenStateDB(n.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	initial, err := counters.NewCounterRepo(n.db).Get(counters.TrafficScope{Type: "node", ID: id})
	if err != nil || initial.CycleUsage != 0 || initial.XrayBootID != "" {
		t.Fatal("public init zero counter", err)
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

func TestPolicyEntryDualNodeProduction(t *testing.T) {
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
	a := newPolicyEntryNode(t, root, "node-a", binary, cli, agentExecutable)
	b := newPolicyEntryNode(t, root, "node-b", binary, cli, agentExecutable)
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
	nodes := storenodes.NewRepository(db, tx)
	drafts := storedrafts.NewRepository(db, tx)
	const clientID = "shared-client"
	const uuid = "11111111-1111-4111-8111-111111111111"
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: clientID, Name: clientID, Email: "display@example.test", VLESSUUID: uuid, HY2Auth: "unused-fixture", XrayUserStatIdentity: "shared@stats.test"}); err != nil {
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
	t.Log("explicit fixture: same Client/UUID/stat identity; distinct NodeDB/Core/API/socket; no initial policies; independent saved Draft and enabled v bindings")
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
	policyHTTP := func(method, path, body string, status int, dst any) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, base+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != status {
			t.Fatalf("policy HTTP %s: %d %s", path, resp.StatusCode, raw)
		}
		if dst != nil {
			var envelope struct {
				Data json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(raw, &envelope); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(envelope.Data, dst); err != nil {
				t.Fatal(err)
			}
		}
	}
	nodePatch := func(n *eligibilityNode, body string) controllertraffic.NodePolicySaveResult {
		var out controllertraffic.NodePolicySaveResult
		policyHTTP("PATCH", "/api/v1/nodes/"+n.id+"/traffic-policy", body, 200, &out)
		return out
	}
	clientPatch := func(body string) controllertraffic.ClientPolicySaveResult {
		var out controllertraffic.ClientPolicySaveResult
		policyHTTP("PATCH", "/api/v1/clients/"+clientID+"/traffic-policy", body, 200, &out)
		return out
	}
	for _, n := range []*eligibilityNode{a, b} {
		policyHTTP("GET", "/api/v1/nodes/"+n.id+"/traffic-policy", "", 404, nil)
		out := nodePatch(n, `{"quota_bytes":1073741824,"node_usage_mode":"sum_in_out"}`)
		if !out.Saved || out.Sync.Received == nil || !out.Sync.Received.Saved || out.Sync.Received.Execution != "unavailable" {
			t.Fatalf("initial A no-source: %+v", out)
		}
	}
	policyHTTP("GET", "/api/v1/clients/"+clientID+"/traffic-policy", "", 404, nil)
	pre := clientPatch(`{"quota_bytes":1073741824,"enabled":false,"expires_at":null}`)
	if !pre.Saved || len(pre.Sync.Nodes) != 2 || pre.SyncError == nil {
		t.Fatal("B pre-Push", pre)
	}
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
	for _, n := range []*eligibilityNode{a, b} {
		started, err := os.ReadFile(filepath.Join(n.root, "started-config.json"))
		if err != nil || bytes.Contains(started, []byte(uuid)) {
			t.Fatal("first Push bypassed previously received B", n.id, err)
		}
	}
	allowed := clientPatch(`{"enabled":true}`)
	if allowed.SyncError != nil {
		t.Fatalf("allow after first Push: %+v", allowed)
	}
	echo := trafficEcho(t)
	payload := bytes.Repeat([]byte("x"), 1024)
	for _, n := range []*eligibilityNode{a, b} {
		if got, err := enableVLESSRoundTrip(n.endpoint, uuid, echo, payload); err != nil || !bytes.Equal(got, payload) {
			t.Fatal("real traffic", n.id, err)
		}
	}
	waitEligibility(t, ctx, func() bool {
		c, err := counters.NewCounterRepo(a.db).Get(counters.TrafficScope{Type: "node", ID: a.id})
		return err == nil && c.CycleUsage > 0
	})
	// Stop periodic sampling through a graceful Agent restart with a long
	// interval; immediate policy reconciliation still uses the real owner.
	a.stop(t)
	cfgPath := filepath.Join(a.root, "agent-config/config.json")
	cfg, _ := os.ReadFile(cfgPath)
	cfg = bytes.Replace(cfg, []byte("200ms"), []byte("1h"), 1)
	pushWriteFile(t, cfgPath, cfg)
	a.start(t)
	before, err := counters.NewCounterRepo(a.db).Get(counters.TrafficScope{Type: "node", ID: a.id})
	if err != nil {
		t.Fatal(err)
	}
	denied := nodePatch(a, `{"quota_bytes":0,"node_usage_mode":"outbound_only"}`)
	if denied.SyncError != nil || denied.Sync.Received == nil || denied.Sync.Received.Execution != "complete" {
		t.Fatalf("A deny: %+v", denied)
	}
	after, err := counters.NewCounterRepo(a.db).Get(before.Scope)
	if err != nil || before != after {
		t.Fatal("mode/A changed historical counter", err)
	}
	if got, err := enableVLESSRoundTrip(a.endpoint, uuid, echo, payload); err == nil && bytes.Equal(got, payload) {
		t.Fatal("A did not block actual connection")
	}
	frozenPath := filepath.Join(a.root, "var/lib/xui/inbox", pa.RevisionID+".json")
	frozen, err := os.ReadFile(frozenPath)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := a.cli([]string{"deploy", "apply", "--json", "--bundle", frozenPath}, nil); err != nil {
		t.Fatalf("old Push with latest A: %v %s", err, out)
	}
	store := statepolicy.NewEligibilityStore(statecore.NewMetaRepository(a.db), statepolicy.NewRepository(a.db))
	effective, err := store.CurrentTrafficPolicy(ctx)
	if err != nil || *effective.NodeQuotaBytes != 0 || effective.NodeUsageMode != trafficpolicy.NodeUsageModeOutboundOnly {
		t.Fatal("old Push replaced independent A", err)
	}
	if unchanged, _ := os.ReadFile(frozenPath); !bytes.Equal(unchanged, frozen) {
		t.Fatal("raw source mutated")
	}
	restored := nodePatch(a, `{"quota_bytes":1073741824}`)
	if restored.SyncError != nil {
		t.Fatal("A restore", restored)
	}
	// One deliberate real receipt-persistence failure leaves partial F05 data;
	// the other Node must still complete the same global B request.
	if _, err := b.db.Exec(`CREATE TRIGGER reject_policy_receipt BEFORE UPDATE ON enforcement_states WHEN NEW.scope_type='client' AND NEW.scope_id='shared-client' AND NEW.allowed=0 BEGIN SELECT RAISE(FAIL,'policy-entry-receipt-failure'); END`); err != nil {
		t.Fatal(err)
	}
	partial := clientPatch(`{"enabled":false}`)
	if !partial.Saved || partial.SyncError == nil || len(partial.Sync.Nodes) != 2 {
		t.Fatalf("B partial HTTP200: %+v", partial)
	}
	complete, failed := false, false
	for _, n := range partial.Sync.Nodes {
		if n.Received == nil {
			t.Fatal("lost real partial data", n)
		}
		if n.NodeID == a.id {
			complete = n.Received.Execution == "complete" && n.Received.Enforcement != nil && n.Received.Enforcement.Complete
		}
		if n.NodeID == b.id {
			failed = n.Received.Execution == "partial" && n.Received.Recovery != nil && !n.Received.Recovery.Restored
		}
	}
	if !complete || !failed {
		t.Fatalf("B per-Node facts: %+v", partial.Sync.Nodes)
	}
	encoded, _ := json.MarshalIndent(partial, "", "  ")
	pushWriteFile(t, filepath.Join(root, "safe-policy-partial.json"), encoded)
	t.Logf("public init -> HTTP A/B no-source -> first Push %s/%s; latest A/mode survives raw old Push; real dual Node partial retained", pa.RevisionID, pb.RevisionID)
}
