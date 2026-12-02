//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	domaintasks "github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

func TestOnboardingDownloadRecovery(t *testing.T) {
	ctx := t.Context()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	c.dispatcher.Start(ctx)
	t.Cleanup(func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) })
	node, task, public, err := (onboardingAdmission{db, deps.SecretCodec}).Admit(ctx, netip.MustParseAddr("192.0.2.26"), bootstrap.OnboardingRequest{Port: 22, Alias: "test node"})
	if err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	tasks := storetasks.NewRepository(db, tx)
	credentials := storecredentials.NewRepository(db, tx)
	credential, err := credentials.Get(ctx, node.CredentialID)
	if err != nil {
		t.Fatal(err)
	}

	const tag = "v0.1.7-pm07.3"
	release := makeManagementProofRelease(tag, strings.Repeat("a", 40), 2326, nil)
	transport := http.DefaultTransport
	http.DefaultTransport = managementProofTransport(func(r *http.Request) (*http.Response, error) {
		if data, ok := release.response(r.URL.String()); ok {
			return proofHTTPResponse(200, data), nil
		}
		return nil, errors.New("unexpected network in synthetic release fixture")
	})
	defer func() { http.DefaultTransport = transport }()
	plan, err := bootstrap.BuildBootstrapPlan(ctx, node.ID, bootstrap.Options{NodeRelease: tag, Core: bootstrap.CoreOptions{Type: "xray", Version: "26.11.9", APIAddress: "127.0.0.1:10085"}}, bootstrap.NewGitHubResolver())
	if err != nil {
		t.Fatal(err)
	}
	// Evaluate each ineligible history on its own fixture Node. The positive
	// source is frozen once before the HTTP recovery checks.
	failedSource := func(task contracttask.Task, planID, variant string) contracttask.Task {
		t.Helper()
		var r bootstrap.OnboardingResult
		if err := json.Unmarshal(task.Payload, &r); err != nil || r.OriginalKey == nil {
			t.Fatal("missing admission key", err)
		}
		r.InitialLogin, r.Phase, r.Management = "verified", "management", "failed"
		r.Bootstrap = &bootstrap.Result{NodeID: *task.NodeID, PlanID: planID, Outcome: "failed", Phase: "download", ErrorCode: "download_failed",
			Receipt: &bootstrap.Receipt{Outcome: "failed", Phase: "download", ErrorCode: "download_failed"}}
		switch variant {
		case "legacy":
			r.OriginalKey = nil
		case "unknown":
			r.Management = "unknown"
		case "installed":
			r.Bootstrap.Receipt.CompletedActions = []string{"installed-cli"}
		case "other-key":
			r.OriginalKey.Fingerprint = "SHA256:another-key"
		}
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		if err := tasks.UpdatePayload(ctx, task.ID, raw, "management", 15); err != nil {
			t.Fatal(err)
		}
		row, err := tasks.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "management", 15)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	original := failedSource(task, plan.ID, "")
	var origin bootstrap.OnboardingResult
	if err := json.Unmarshal(original.Payload, &origin); err != nil {
		t.Fatal(err)
	}

	// Real SSH authentication reads the public key installed by the transmitted
	// script in a private directory. Only the Node installation receipt and
	// systemd/sshd actions are modeled by this isolated peer.
	home := t.TempDir()
	var restricted atomic.Bool
	var connects, downloads, confirms atomic.Int32
	operation := make(chan string, 1)
	execute := func(ctx context.Context, cmd string, stdin []byte) (string, []byte, int) {
		script := string(stdin)
		switch {
		case cmd == "true" || cmd == "uname" || cmd == "cat /etc/os-release":
			args := strings.Fields(cmd)
			out, err := exec.CommandContext(ctx, args[0], args[1:]...).Output()
			if err == nil {
				return string(out), nil, 0
			}
		case cmd == "/bin/sh -s" && strings.Contains(script, "listeners=$(awk"):
			return "", nil, 0
		case cmd == "/bin/sh -s" && strings.Contains(script, "XUI_FROZEN_INPUT"):
			parts := strings.Split(script, "<<'XUI_FROZEN_INPUT'\n")
			var in struct {
				TaskID string `json:"task_id"`
				NodeID string `json:"node_id"`
				PlanID string `json:"plan_id"`
				Retry  string `json:"retry_of"`
			}
			if len(parts) != 3 || json.Unmarshal([]byte(strings.SplitN(parts[1], "\n", 2)[0]), &in) != nil || in.NodeID != node.ID || in.PlanID != plan.ID || in.TaskID == task.ID || in.TaskID == "" || in.Retry != "" ||
				!strings.Contains(script, "existing_installation_conflict") || !strings.Contains(script, "sha256sum") || downloads.Add(1) != 1 {
				t.Error("incorrect or repeated installation input")
				return "", nil, 1
			}
			operation <- in.TaskID
			return syntheticManagedReceipt(plan), nil, 0
		case cmd == "/bin/sh -s" && strings.Contains(script, "append_key()"):
			sh := exec.CommandContext(ctx, "/bin/sh", "-s")
			sh.Dir = home
			sh.Stdin = strings.NewReader(strings.Replace(script, "cd /root\n", "", 1))
			if err := sh.Run(); err == nil {
				return "", nil, 0
			}
		case strings.HasPrefix(cmd, "/bin/sh -s -- check "):
			return "", nil, 0
		case strings.HasPrefix(cmd, "/bin/sh -s -- restrict "):
			restricted.Store(true)
			return "", nil, 0
		case strings.HasPrefix(cmd, "/bin/sh -s -- confirm "):
			confirms.Add(1)
			return "", nil, 0
		}
		t.Errorf("unexpected or failed fixture command %q", cmd)
		return "", nil, 1
	}
	peer := startCoreFixtureSSH(t, "", execute, func(config *ssh.ServerConfig) {
		password := config.PasswordCallback
		config.PasswordCallback = func(meta ssh.ConnMetadata, secret []byte) (*ssh.Permissions, error) {
			connects.Add(1)
			return password(meta, secret)
		}
		config.PublicKeyCallback = func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			connects.Add(1)
			installed, _ := os.ReadFile(filepath.Join(home, ".ssh", "authorized_keys"))
			if meta.User() == "root" && bytes.Equal(bytes.TrimSpace(installed), bytes.TrimSpace(ssh.MarshalAuthorizedKey(key))) {
				return nil, nil
			}
			return nil, errors.New("key not installed")
		}
		keyOnly := ssh.ServerAuthCallbacks{PublicKeyCallback: config.PublicKeyCallback}
		config.NoClientAuth = true
		config.NoClientAuthCallback = func(ssh.ConnMetadata) (*ssh.Permissions, error) {
			if restricted.Load() {
				return nil, &ssh.PartialSuccessError{Next: keyOnly}
			}
			return nil, errors.New("authentication required")
		}
	})
	router := httpapi.BuildRouter(c.Services)
	call := func(method, suffix string, body any) (int, []byte) {
		data, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/nodes/"+node.ID+suffix, bytes.NewReader(data)))
		return w.Code, w.Body.Bytes()
	}
	want := func(method, suffix string, body any, status int) []byte {
		t.Helper()
		code, data := call(method, suffix, body)
		if code != status {
			t.Fatalf("%s: HTTP %d, expected %d", suffix, code, status)
		}
		return data
	}
	nodeStore := storenodes.NewRepository(db, tx)
	port := peer.listener.Addr().(*net.TCPAddr).Port
	want("PATCH", "", map[string]any{"host": "127.0.0.1", "ssh_port": port}, 200)
	if err := nodes.NewHostKeyProvider(nodeStore).VerifyHostKey(ctx, node.ID, peer.listener.Addr().String(), peer.hostKey.Type(), peer.hostKey.Marshal()); err != nil {
		t.Fatal(err)
	}
	const policy = "/onboarding/password-policy"
	var legacyNode string
	var interrupted contracttask.Task
	var diagnosticSibling nodes.Node
	for i, variant := range []string{"legacy", "unknown", "installed", "other-key", "interrupted"} {
		sibling, queued, _, err := (onboardingAdmission{db, deps.SecretCodec}).Admit(ctx, netip.MustParseAddr(fmt.Sprintf("192.0.2.%d", 40+i)), bootstrap.OnboardingRequest{Port: 22, Alias: "test node"})
		if err != nil {
			t.Fatal(err)
		}
		invalid := failedSource(queued, "fixture", variant)
		if err := nodes.NewHostKeyProvider(nodeStore).VerifyHostKey(ctx, sibling.ID, nodes.NodeEndpoint(sibling), peer.hostKey.Type(), peer.hostKey.Marshal()); err != nil {
			t.Fatal(err)
		}
		if variant == "interrupted" {
			r := bootstrap.NewOnboardingResult()
			r.SourceTask, r.AfterTask = invalid.ID, invalid.ID
			r.Phase, r.Management, r.InitialLogin = "install_key", "managed", "verified"
			b, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			op, err := domaintasks.NewTaskCreator(tasks).CreateTask(ctx, bootstrap.DownloadRecoveryKind, &sibling.ID, b)
			if err != nil {
				t.Fatal(err)
			}
			interrupted, err = tasks.UpdateStatus(ctx, op.ID, contracttask.StatusRunning, "install_key", 55)
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		view, err := c.bootstrap.PasswordPolicy(ctx, sibling.ID)
		if err != nil || view.Download != nil && view.Download.Target != nil {
			t.Fatal("ineligible source exposed a target", variant, err)
		}
		_, err = c.bootstrap.ContinueDownload(ctx, sibling.ID, bootstrap.DownloadRecoveryRequest{AfterTask: invalid.ID, Password: installedFixturePassword})
		if err == nil {
			t.Fatal("ineligible source accepted", variant)
		}
		if variant == "legacy" {
			diagnosticSibling = sibling
			legacyNode = sibling.ID
		}
	}
	const recover = "/onboarding/download-recovery"
	var state struct{ Data bootstrap.PasswordPolicyState }
	if err := json.Unmarshal(want("GET", policy, nil, 200), &state); err != nil || state.Data.Download == nil || state.Data.Download.Target == nil {
		t.Fatal("missing bound recovery target", err)
	}
	target := *state.Data.Download.Target
	// The confirmed peer is now also claimed by another logical Node.
	move := func(host string, port int) {
		w := httptest.NewRecorder()
		b, _ := json.Marshal(map[string]any{"host": host, "ssh_port": port})
		router.ServeHTTP(w, httptest.NewRequest("PATCH", "/api/v1/nodes/"+diagnosticSibling.ID, bytes.NewReader(b)))
		if w.Code != 200 {
			t.Fatal("fixture endpoint edit", w.Code)
		}
	}
	move(target.Host, target.Port)
	conflict, err := c.bootstrap.PasswordPolicy(ctx, node.ID)
	if err != nil || conflict.Download == nil || conflict.Download.Target != nil || conflict.Download.Reason == "" {
		t.Fatal("ambiguous target exposed", err)
	}
	move(diagnosticSibling.Host, diagnosticSibling.SSHPort)
	before := credentialProofSnapshot(t, db)
	input := bootstrap.DownloadRecoveryRequest{Target: target, AfterTask: task.ID, Password: installedFixturePassword}
	want("POST", recover, input, 409) // Explicit verification must precede admission.
	stale := input
	stale.Target.TrustVersion = "stale"
	want("POST", recover, stale, 409)
	stale = input
	stale.Target.CredentialUpdatedAt = target.CredentialUpdatedAt.Add(-time.Second)
	want("POST", recover, stale, 409)
	edit := nodes.EditAuthInput{Host: target.Host, Port: target.Port, CredentialID: node.CredentialID, CredentialUpdatedAt: target.CredentialUpdatedAt, TrustVersion: "stale", Password: installedFixturePassword}
	want("POST", "/verify-auth", edit, 409)
	if connects.Load() != 0 || !reflect.DeepEqual(before, credentialProofSnapshot(t, db)) {
		t.Fatal("stale identity reached admission or authentication")
	}

	module := os.Getenv("XUI_RECOVERY_PLAYWRIGHT")
	if module != "" {
		dist, err := filepath.Abs("../../../web/dist")
		if err != nil {
			t.Fatal(err)
		}
		c.Services.SPA = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/nodes" {
				http.ServeFile(w, r, filepath.Join(dist, "index.html"))
				return
			}
			http.FileServer(http.Dir(dist)).ServeHTTP(w, r)
		})
		server := httptest.NewServer(httpapi.BuildRouter(c.Services))
		defer server.Close()
		browser := exec.CommandContext(ctx, "node", "../../../web/tests/node-download-recovery.browser.mjs", server.URL, module, node.ID, task.ID, installedFixturePassword, legacyNode)
		if out, err := browser.CombinedOutput(); err != nil {
			t.Fatalf("browser: %v\n%s", err, out)
		}
	} else {
		edit.TrustVersion = target.TrustVersion
		var checks struct{ Data []nodes.EditAuthCheck }
		if err := json.Unmarshal(want("POST", "/verify-auth", edit, 200), &checks); err != nil || len(checks.Data) != 2 || checks.Data[0].Status != "rejected" || checks.Data[1].Status != "verified" {
			t.Fatal("separate authentication result", err)
		}
	}
	type answer struct {
		code int
		data []byte
	}
	answers := make(chan answer, 2)
	for range 2 {
		go func() { code, data := call("POST", recover, input); answers <- answer{code, data} }()
	}
	var id string
	for range 2 {
		reply := <-answers
		var accepted struct{ Data contracttask.Task }
		if reply.code != 202 || json.Unmarshal(reply.data, &accepted) != nil || accepted.Data.ID == "" || accepted.Data.ID == task.ID || id != "" && accepted.Data.ID != id {
			t.Fatal("failed independent/idempotent admission", reply.code)
		}
		id = accepted.Data.ID
	}
	deadline := time.Now().Add(5 * time.Second)
	var latest contracttask.Task
	for {
		latest, err = tasks.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if latest.Status == contracttask.StatusSuccess || latest.Status == contracttask.StatusFailed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("task not terminal")
		}
		time.Sleep(10 * time.Millisecond)
	}
	var result bootstrap.OnboardingResult
	if err := json.Unmarshal(latest.Payload, &result); err != nil {
		t.Fatal(err)
	}
	if latest.Status != contracttask.StatusSuccess || latest.Phase != "completed" || result.Key != "verified" || result.Management != "managed" || result.Password != "disabled" || result.Recovery != "verified" ||
		result.SourceTask != task.ID || result.AfterTask != task.ID || result.Bootstrap == nil || result.Bootstrap.PlanID != plan.ID || !reflect.DeepEqual(result.OriginalKey, origin.OriginalKey) || downloads.Load() != 1 || confirms.Load() != 1 {
		t.Fatalf("unexpected continuation phase=%s management=%s key=%s password=%s detail=%s", latest.Phase, result.Management, result.Key, result.Password, result.Detail)
	}
	if strings.Contains(string(latest.Payload), installedFixturePassword) {
		t.Fatal("request password in task payload")
	}
	var leaked int
	if err := db.QueryRow("SELECT COUNT(*) FROM task_logs WHERE message LIKE ?", "%"+installedFixturePassword+"%").Scan(&leaked); err != nil || leaked != 0 {
		t.Fatal("request password in task log", err)
	}
	if <-operation != id {
		t.Fatal("installation attributed to wrong operation")
	}
	installed, err := os.ReadFile(filepath.Join(home, ".ssh", "authorized_keys"))
	if err != nil || !bytes.Equal(bytes.TrimSpace(installed), bytes.TrimSpace(public)) {
		t.Fatal("different key installed", err)
	}
	preserved, err := tasks.Get(ctx, task.ID)
	if err != nil || !reflect.DeepEqual(preserved, original) {
		t.Fatal("original task changed", err)
	}
	seen, err := credentials.Get(ctx, node.CredentialID)
	if err != nil || !reflect.DeepEqual(credential, seen) {
		t.Fatal("credential changed", err)
	}
	http.DefaultTransport = transport
	reopened, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(reopened)
	if err := reopened.bootstrap.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	interruptedView, err := reopened.bootstrap.PasswordPolicy(ctx, *interrupted.NodeID)
	if err != nil || interruptedView.Download == nil || interruptedView.Download.Target != nil || interruptedView.Download.Latest == nil {
		t.Fatal("missing interrupted continuation", err)
	}
	stopped := interruptedView.Download.Latest
	var unknown bootstrap.OnboardingResult
	if stopped.ID != interrupted.ID || stopped.Status != contracttask.StatusFailed || stopped.Phase != "unknown" || json.Unmarshal(stopped.Payload, &unknown) != nil || unknown.Key != "unknown" || unknown.Management != "managed" || unknown.Password != "unchanged" {
		t.Fatal("interruption lost known/unknown phase facts")
	}
	view, err := reopened.bootstrap.PasswordPolicy(ctx, node.ID)
	if err != nil || view.Download == nil || view.Download.Target != nil || view.Download.Latest == nil || view.Download.Latest.ID != id {
		t.Fatal("reopened state lost the operation", err)
	}
	ops, err := tasks.List(ctx, contracttask.TaskFilter{NodeID: node.ID})
	if err != nil || len(ops) != 2 {
		t.Fatal("unexpected task count", len(ops), err)
	}
}

func syntheticManagedReceipt(p bootstrap.Plan) string {
	r := bootstrap.Receipt{NodeID: p.NodeID, NodeRelease: p.Options.NodeRelease, Arch: "amd64", CoreType: "xray", CoreVersion: "26.11.9", Phase: "completed", Outcome: "managed", CoreBootID: "26:fixture",
		CompletedActions:  strings.Fields("verified-assets installed-cli installed-core init-state init-agent-config init-agent init-units core-checked core-started services-enabled agent-started fresh-health fresh-snapshot"),
		AgentConfigSHA256: fmt.Sprintf("%x", sha256.Sum256(p.AgentConfig)), CoreConfigSHA256: fmt.Sprintf("%x", sha256.Sum256(p.CoreConfig)),
		Health: &command.AgentHealth{DBHealthy: true, CoreHealthy: true, CoreType: "xray"}, HealthRequestID: "fixture-health", SnapshotRequestID: "fixture-snapshot", ObservedAt: time.Now().UTC(),
		Snapshot: json.RawMessage(`{"schema_version":"snapshot.xui/v1","traffic":{"value":{"node_id":"` + p.NodeID + `","source":"persisted_node_counters","node":{}}},"running_config":{"value":null},"xray":{"value":{"version":"26.11.9","runtime":{"pid":26},"listeners":[{"address":"127.0.0.1","port":10085}]}}}`)}
	raw, _ := json.Marshal(r)
	return string(raw)
}
