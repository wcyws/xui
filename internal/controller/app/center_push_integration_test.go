//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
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

	"github.com/pkg/sftp"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"golang.org/x/crypto/ssh"
)

// One actual core scenario proves the accepted HTTP/Task process chain,
// same-DB freeze/revision/policy, SSH authentication and SFTP, CLI/UDS/RunAgent,
// pinned official Core/proc/API, partial/recovery and a genuinely lost receipt.
// Only systemctl/busctl are isolated from the host daemon. The production unit
// writer uses an initially absent xray.service under the upstream smoke lock;
// cleanup removes that test-owned file before releasing the lock. The Node
// canonical config/identity/service/binary/API are prepared prerequisites.
func TestCenterPushProductionChain(t *testing.T) {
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
	root, err := os.MkdirTemp(os.TempDir(), "r-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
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
	beforeCounter, err := counter.Get(scope)
	if err != nil {
		t.Fatal(err)
	}
	agentCtx, stopAgent := context.WithCancel(ctx)
	agentDone := make(chan error, 1)
	socket := filepath.Join(nodeRoot, "s")
	go func() {
		agentDone <- agent.RunAgent(agentCtx, agent.AgentConfig{StateDBPath: nodeDBPath, IPCSocketPath: socket, Core: agent.AgentCoreConfig{Type: "xray", APIAddress: apiAddress}})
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
	for i, id := range []string{"keep", "drop"} {
		uuid := []string{"11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"}[i]
		if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: id, Name: id, Email: id + "@display.test", VLESSUUID: uuid, HY2Auth: "excluded-" + id, XrayUserStatIdentity: id + "@stats.test"}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: id, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		quota := int64(1000)
		if id == "drop" {
			quota = 0
		}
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
	document := draftCompileDocument()
	document.Inbounds[0].Port = pushPort(t)
	document.Core.APIAddress = apiAddress
	edit := pushSaveHTTP(t, client, base, nodeID, document)
	if edit.LastAppliedRevision != "" {
		t.Fatal("center save advanced applied")
	}
	// Explicit input override is rejected before preparation or task creation.
	status, _ := pushHTTP(t, client, http.MethodPost, base+"/api/v1/nodes/"+nodeID+"/push", []byte(`{"core_type":"xray"}`))
	if status != http.StatusBadRequest {
		t.Fatal("Push accepted an override")
	}
	pushWriteFile(t, filepath.Join(root, "hold-stop"), nil)
	first := pushHTTPTask(t, client, base, nodeID)
	pushWait(t, func() bool {
		_, err := os.Stat(filepath.Join(root, "stop-entered"))
		if err == nil {
			return true
		}
		got, readErr := storetasks.NewRepository(controllerDB, tx).Get(ctx, first.ID)
		if readErr == nil && got.Status == contracttask.StatusFailed {
			result := pushDecodeResult(t, got.Payload)
			t.Fatalf("before actual stop: outcome=%s phase=%s code=%s", result.Outcome, result.Phase, result.ErrorCode)
		}
		return false
	})
	// Request has ended and its connection is closed while the real Node is
	// still applying. Subsequent edits/policy changes must not alter this input.
	document.Inbounds[0].Tag = "later-edited-inbound"
	newEdit := pushSaveHTTP(t, client, base, nodeID, document)
	if newEdit.LastAppliedRevision != "" || newEdit.Version <= edit.Version {
		t.Fatal("later save did not stay separate")
	}
	if _, err := policy.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 5, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "hold-stop")); err != nil {
		t.Fatal(err)
	}
	firstDone := pushWaitTask(t, client, base, first.ID)
	firstResult := pushDecodeResult(t, firstDone.Payload)
	if firstDone.Status != "succeeded" || firstResult.Outcome != "applied" || firstResult.Receipt == nil || !firstResult.Receipt.Data.Enforcement.Complete || firstResult.Receipt.Data.Enforcement.CoreBootID == "" {
		if firstResult.Receipt != nil {
			for _, stage := range firstResult.Receipt.Data.Apply.Stages {
				if stage.Error != "" {
					t.Logf("actual Node stage=%s error=%s", stage.Name, stage.Error)
				}
			}
		}
		t.Fatalf("full actual success did not reach Task: status=%s outcome=%s phase=%s code=%s", firstDone.Status, firstResult.Outcome, firstResult.Phase, firstResult.ErrorCode)
	}
	view := pushReadDraftHTTP(t, client, base, nodeID)
	if view.Draft.LastAppliedRevision != firstResult.RevisionID || view.Draft.Version != newEdit.Version || !reflect.DeepEqual(view.Draft.Document, newEdit.Document) || !view.Draft.UpdatedAt.Equal(newEdit.UpdatedAt) {
		t.Fatal("finalize overwrote the later edit or did not persist applied")
	}
	actualPolicy, err := statepolicy.NewRepository(nodeDB).CurrentTrafficPolicy(ctx)
	if err != nil || actualPolicy.NodeQuotaBytes == nil || *actualPolicy.NodeQuotaBytes != 1000 {
		t.Fatal("execution reread the new quota instead of its prepared policy")
	}
	users, err := xray.NewUserProvider(apiAddress).GetInboundUserEmails(ctx, "draft-compile-inbound")
	if err != nil || !reflect.DeepEqual(users, []string{"keep@stats.test"}) {
		t.Fatal("actual candidate users do not match the frozen eligibility")
	}
	var frozenJSON []byte
	if err := controllerDB.QueryRow(`SELECT frozen FROM node_revisions WHERE revision_id = ?`, firstResult.RevisionID).Scan(&frozenJSON); err != nil {
		t.Fatal(err)
	}
	var frozen controllerdrafts.FrozenCompilation
	if err := json.Unmarshal(frozenJSON, &frozen); err != nil {
		t.Fatal(err)
	}
	if frozen.Draft.Version != edit.Version || frozen.Draft.Document.Inbounds[0].Tag != "draft-compile-inbound" {
		t.Fatal("revision did not freeze the accepted source")
	}
	status, listRaw := pushHTTP(t, client, http.MethodGet, base+"/api/v1/tasks?limit=20", nil)
	if status != http.StatusOK || !bytes.Contains(listRaw, []byte(first.ID)) {
		t.Fatal("Task List lost the actual result")
	}
	t.Log("PASS center HTTP save→Push 202/queued→same-DB frozen revision/matched seven-field policy→authenticated SSH/SFTP→actual CLI/UDS/RunAgent→official Core/proc/API→Task/applied GET; browser request ended, later Draft/policy edit preserved")
	// The Node really installs the denied candidate, then its report write
	// fails. Production recovery consumes the retained first successful source.
	if _, err := nodeDB.Exec(`CREATE TRIGGER reject_denied_node BEFORE INSERT ON enforcement_states WHEN NEW.scope_type='node' AND NEW.allowed=0 BEGIN SELECT RAISE(ABORT,'controlled denied-node report failure'); END`); err != nil {
		t.Fatal(err)
	}
	partial := pushWaitTask(t, client, base, pushHTTPTask(t, client, base, nodeID).ID)
	partialResult := pushDecodeResult(t, partial.Payload)
	if partial.Status != "failed" || partialResult.Outcome != "failed" || partialResult.Receipt == nil {
		t.Fatal("actual failed receipt was lost")
	}
	data := partialResult.Receipt.Data
	if data.Enforcement.Complete || len(data.Enforcement.Actions) == 0 || len(data.Enforcement.Recorded) == 0 || data.Recovery == nil || !data.Recovery.Restored || !data.Recovery.Enforcement.Complete || data.Apply.RunningRevisionID != firstResult.RevisionID {
		t.Fatal("candidate partial and independent real recovery facts were not preserved")
	}
	if pushReadDraftHTTP(t, client, base, nodeID).Draft.LastAppliedRevision != firstResult.RevisionID {
		t.Fatal("partial advanced center applied")
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatal("Apply/recovery cleared or changed counters")
	}
	if _, err := nodeDB.Exec(`DROP TRIGGER reject_denied_node`); err != nil {
		t.Fatal(err)
	}
	t.Log("PASS real candidate report-write failure→nonzero SSH exit/valid Node data→Task keeps partial and independent completed recovery; applied and counters unchanged")
	// This receipt is lost only after the actual CLI/Node execution returns.
	if _, err := policy.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 1000, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	remote.mu.Lock()
	remote.dropNext = true
	remote.mu.Unlock()
	lost := pushWaitTask(t, client, base, pushHTTPTask(t, client, base, nodeID).ID)
	lostResult := pushDecodeResult(t, lost.Payload)
	if lost.Status != "succeeded" || lost.Phase != "applied" || lostResult.Outcome != "applied" || lostResult.Observation == nil || lostResult.Observation.RunningRevisionID != lostResult.RevisionID || lostResult.Observation.RequestID == "" || !lostResult.Observation.SectionAvailable["running_config"] {
		t.Fatal("lost receipt was not confirmed by the current owner")
	}
	if pushReadDraftHTTP(t, client, base, nodeID).Draft.LastAppliedRevision != lostResult.RevisionID {
		t.Fatal("current confirmation did not advance applied")
	}
	remote.mu.Lock()
	applyCount, snapshotCount, uploadCount := remote.applies, remote.snapshots, remote.uploads
	remote.mu.Unlock()
	if applyCount != 3 || snapshotCount != 1 || uploadCount != 3 {
		t.Fatalf("actual executions apply/snapshot/SFTP = %d/%d/%d", applyCount, snapshotCount, uploadCount)
	}
	var revisions int
	if err := controllerDB.QueryRow(`SELECT count(*) FROM node_revisions`).Scan(&revisions); err != nil || revisions != 3 {
		t.Fatal("Push did not create exactly one revision per request")
	}
	for _, payload := range [][]byte{firstDone.Payload, partial.Payload, lost.Payload} {
		for _, excluded := range []string{pushSSHPassword, "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222", "excluded-keep", "excluded-drop", `"Plan"`, `"CompleteConfig"`, `"TrafficPolicy"`, `"frozen"`} {
			if bytes.Contains(payload, []byte(excluded)) {
				t.Fatal("Task contains excluded configuration/authentication/plan/policy")
			}
		}
	}
	if c := lostResult.Observation.RuntimeConfirmation; c == nil || !c.Confirmed || c.RevisionID != lostResult.RevisionID || c.CoreBootID == "" || c.Limits == nil {
		t.Fatal("missing independent runtime confirmation")
	}
	t.Log("PASS actual Apply then lost SSH channel→one real snapshot/owner/Core tag+users/parser→Task succeeded/applied; three uploads/Apply, no replay; safe nine-field Task")
	stopController()
	select {
	case err := <-controllerDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("Controller shutdown did not finish Task runtime")
	}
	stopped = true
	// A previous-process queued Task is classified once on a real restart;
	// its missing private input never causes recompile/upload/Apply replay.
	old, err := storetasks.NewRepository(controllerDB, tx).Create(ctx, contracttask.Task{ID: "interrupted-push", Kind: deployment.PushTaskKind, NodeID: pushNodeID(nodeID), Payload: json.RawMessage(`{"revision_id":"interrupted-revision","outcome":"queued","phase":"prepared"}`), Status: contracttask.StatusQueued})
	if err != nil {
		t.Fatal(err)
	}
	restarted, err := BuildController(Dependencies{DB: controllerDB, SecretCodec: codec, HTTPServer: NewNetHTTPServer(address), SPA: controller.Services.SPA})
	if err != nil {
		t.Fatal(err)
	}
	restartCtx, restartStop := context.WithCancel(ctx)
	restartDone := make(chan error, 1)
	go func() { restartDone <- StartController(restartCtx, restarted) }()
	defer func() { restartStop(); <-restartDone }()
	pushWait(t, func() bool {
		got, err := storetasks.NewRepository(controllerDB, tx).Get(ctx, old.ID)
		return err == nil && got.Status == contracttask.StatusFailed && got.Phase == "unknown"
	})
	remote.mu.Lock()
	afterCount := remote.applies
	remote.mu.Unlock()
	if afterCount != 3 {
		t.Fatal("restart replayed an unconfirmed task")
	}
	if got, err := storedrafts.NewRepository(controllerDB, tx).GetOrCreate(ctx, nodeID); err != nil || got.LastAppliedRevision != lostResult.RevisionID {
		t.Fatal("persisted applied read changed after restart")
	}
	t.Log("PASS production startup classifies interrupted task as unknown without replay; process shutdown collects Task runtime before shared SSH/DB close")
}

func pushNodeID(id string) *string { return &id }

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
func pushSaveHTTP(t *testing.T, client *http.Client, base, id string, document controllerdrafts.Document) controllerdrafts.Draft {
	t.Helper()
	body, err := json.Marshal(httpdrafts.PatchDraftRequest{Inbounds: &document.Inbounds, Outbounds: &document.Outbounds, Core: &document.Core, RawPatch: &document.RawPatch})
	if err != nil {
		t.Fatal(err)
	}
	status, raw := pushHTTP(t, client, http.MethodPatch, base+"/api/v1/nodes/"+id+"/draft", body)
	var envelope struct {
		OK   bool
		Data controllerdrafts.Draft
	}
	if status != http.StatusOK || json.Unmarshal(raw, &envelope) != nil || !envelope.OK {
		t.Fatal("real center Draft save failed")
	}
	return envelope.Data
}
func pushReadDraftHTTP(t *testing.T, client *http.Client, base, id string) controllerdrafts.DraftView {
	t.Helper()
	status, raw := pushHTTP(t, client, http.MethodGet, base+"/api/v1/nodes/"+id+"/draft", nil)
	var envelope struct {
		OK   bool
		Data controllerdrafts.DraftView
	}
	if status != http.StatusOK || json.Unmarshal(raw, &envelope) != nil || !envelope.OK {
		t.Fatal("Draft/applied read failed")
	}
	return envelope.Data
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
	listener                    net.Listener
	config                      *ssh.ServerConfig
	hostKey                     ssh.PublicKey
	root                        string
	mu                          sync.Mutex
	conns                       []net.Conn
	applies, snapshots, uploads int
	dropNext                    bool
	wg                          sync.WaitGroup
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
		drop := false
		switch {
		case payload.Command == "mkdir -p -- /var/lib/xui/inbox":
			process = exec.Command("mkdir", "-p", "--", filepath.Join(s.root, "var/lib/xui/inbox"))
		case payload.Command == "xnode snapshot --json":
			s.mu.Lock()
			s.snapshots++
			s.mu.Unlock()
			process = exec.Command("chroot", s.root, "/usr/local/bin/xnode", "snapshot", "--json")
		case strings.HasPrefix(payload.Command, "xnode deploy apply --json --bundle '"):
			s.mu.Lock()
			s.applies++
			drop = s.dropNext
			s.dropNext = false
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

type pushDisk struct{ server *pushSSHServer }

func (d pushDisk) Filewrite(request *sftp.Request) (io.WriterAt, error) {
	path := filepath.Join(d.server.root, strings.TrimPrefix(request.Filepath, "/"))
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err == nil {
		d.server.mu.Lock()
		d.server.uploads++
		d.server.mu.Unlock()
	}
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
 process=subprocess.Popen(argv,stdout=log,stderr=log,start_new_session=True)
 host,port=os.environ['XUI_PUSH_API'].rsplit(':',1)
 for n in range(300):
  if process.poll() is not None: sys.exit(9)
  try:
   s=socket.create_connection((host,int(port)),.05);s.close();(r/'pid').write_text(str(process.pid));sys.exit(0)
  except OSError: time.sleep(.01)
 process.kill();sys.exit(9)
else: sys.exit(11)
`
	for _, tool := range []string{"systemctl", "busctl"} {
		if err := os.WriteFile(filepath.Join(root, tool), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_PUSH_SERVICE_ROOT", root)
	t.Setenv("XUI_PUSH_API", apiAddress)
	t.Cleanup(func() {
		raw, _ := os.ReadFile(filepath.Join(root, "pid"))
		pid, _ := strconv.Atoi(string(raw))
		if pid > 0 {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
}
