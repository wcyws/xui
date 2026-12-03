package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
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
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/dd"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/node/install"

	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	"golang.org/x/crypto/ssh"
)

func TestOnboardSystemBusBeforeRelease(t *testing.T) {
	for _, tc := range []struct {
		name      string
		preflight int
		commands  []string
		phase     string
		detail    string
	}{
		{"port-in-use", 42, nil, "environment_check", "端口 10085 已占用"},
		{"ready", 0, []string{"busctl"}, "management", "无法取得已冻结的管理组件或安装计划"},
		{"missing", 0, []string{"busctl", "dpkg-query", "apt-get update", "apt-get install", "systemctl start", "busctl"}, "management", "无法取得已冻结的管理组件或安装计划"},
		{"installed", 0, []string{"busctl", "dpkg-query", "systemctl start", "busctl"}, "management", "无法取得已冻结的管理组件或安装计划"},
		{"apt-update-fails", 0, []string{"busctl", "dpkg-query", "apt-get update"}, "environment_check", "更新 Debian 软件包索引失败"},
		{"apt-install-fails", 0, []string{"busctl", "dpkg-query", "apt-get update", "apt-get install"}, "environment_check", "安装 Debian dbus 软件包失败"},
		{"start-fails", 0, []string{"busctl", "dpkg-query", "systemctl start"}, "environment_check", "启动 Debian 系统总线服务失败"},
		{"unit-unavailable", 0, []string{"busctl", "dpkg-query", "systemctl start", "busctl"}, "environment_check", "无法通过系统总线读取已加载"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range []string{"busctl", "dpkg-query", "apt-get", "systemctl"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(onboardSystemBusCommands), 0700); err != nil {
					t.Fatal(err)
				}
			}
			var preflights, busRuns atomic.Int32
			peer := startCoreFixtureSSH(t, "", func(ctx context.Context, command string, script []byte) (string, []byte, int) {
				switch {
				case command == "/bin/sh -s" && bytes.Contains(script, []byte("listeners=$(awk")):
					preflights.Add(1)
					return "", nil, tc.preflight
				case command == "/bin/sh -s" && bytes.Contains(script, []byte("org.freedesktop.systemd1.Manager GetUnit")):
					if preflights.Load() != 1 || tc.preflight != 0 {
						t.Error("system bus preparation ran without successful preflight")
					}
					busRuns.Add(1)
					sh := exec.CommandContext(ctx, "/bin/sh", "-s")
					sh.Env = append(os.Environ(), "PATH="+dir, "XUI_BUS_TEST_ROOT="+dir, "XUI_BUS_TEST_CASE="+tc.name)
					sh.Stdin = bytes.NewReader(script)
					var stderr bytes.Buffer
					sh.Stderr = &stderr
					output, err := sh.Output()
					if err == nil {
						return string(output), stderr.Bytes(), 0
					}
					var exit *exec.ExitError
					if !errors.As(err, &exit) {
						t.Error(err)
						return "", stderr.Bytes(), 127
					}
					return string(output), stderr.Bytes(), exit.ExitCode()
				default:
					t.Errorf("unexpected SSH command %q", command)
					return "", nil, 127
				}
			})
			deps, _, _, _, _ := buildControllerTestDependencies(t)
			c, err := BuildController(deps)
			if err != nil {
				t.Fatal(err)
			}
			originalTransport := http.DefaultTransport
			var releaseReads atomic.Int32
			http.DefaultTransport = managementProofTransport(func(r *http.Request) (*http.Response, error) {
				releaseReads.Add(1)
				if busRuns.Load() != 1 {
					t.Error("release lookup preceded system bus preparation")
				}
				if r.URL.String() != "https://api.github.com/repos/wcyws/xui/releases/tags/v0.1.7-pm07.3" {
					t.Errorf("unexpected release lookup %s", r.URL)
				}
				return proofHTTPResponse(http.StatusForbidden, []byte("{}")), nil
			})
			defer func() { http.DefaultTransport = originalTransport }()
			c.dispatcher.Start(t.Context())
			defer func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) }()
			router := httpapi.BuildRouter(c.Services)
			post := httptest.NewRecorder()
			router.ServeHTTP(post, httptest.NewRequest("POST", "/api/v1/nodes/onboard", strings.NewReader(fmt.Sprintf(`{"ip":"127.0.0.1","ssh_port":%d,"password":%q}`, peer.listener.Addr().(*net.TCPAddr).Port, installedFixturePassword))))
			var accepted struct{ Data contracttask.Task }
			if post.Code != http.StatusAccepted || json.Unmarshal(post.Body.Bytes(), &accepted) != nil || accepted.Data.ID == "" {
				t.Fatalf("normal ASYNC onboarding HTTP status %d", post.Code)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			for {
				task, err := c.Services.TaskReader.GetTask(ctx, accepted.Data.ID)
				if err != nil {
					t.Fatal(err)
				}
				if task.Status == contracttask.StatusFailed {
					read := httptest.NewRecorder()
					router.ServeHTTP(read, httptest.NewRequest("GET", "/api/v1/tasks/"+accepted.Data.ID, nil))
					var record struct {
						Data contracttask.Task
					}
					if read.Code != http.StatusOK || json.Unmarshal(read.Body.Bytes(), &record) != nil ||
						record.Data.ID != accepted.Data.ID || record.Data.Status != contracttask.StatusFailed ||
						bytes.Contains(read.Body.Bytes(), []byte(installedFixturePassword)) {
						t.Fatalf("invalid public Task readback (HTTP %d)", read.Code)
					}
					var result bootstrap.OnboardingResult
					if err := json.Unmarshal(record.Data.Payload, &result); err != nil {
						t.Fatal(err)
					}
					if record.Data.Kind != bootstrap.OnboardingKind || record.Data.Phase != tc.phase || result.Phase != tc.phase ||
						result.InitialLogin != "verified" || result.Management != "failed" || result.Password != "unchanged" ||
						result.Bootstrap != nil || !strings.Contains(result.Detail, tc.detail) {
						t.Errorf("onboarding stopped in %s with %q", record.Data.Phase, result.Detail)
					}
					t.Logf("HTTP %d -> Task %s, phase=%s, detail=%s", post.Code, record.Data.ID, record.Data.Phase, result.Detail)
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal("onboarding did not persist its Task failure")
				case <-time.After(10 * time.Millisecond):
				}
			}
			trace, err := os.ReadFile(filepath.Join(dir, "trace"))
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				t.Fatal(err)
			}
			var commands []string
			if len(trace) != 0 {
				commands = strings.Split(strings.TrimSpace(string(trace)), "\n")
			}
			if !reflect.DeepEqual(commands, tc.commands) {
				t.Errorf("system bus commands = %q, want %q", commands, tc.commands)
			}
			wantRelease := int32(0)
			if tc.phase == "management" {
				wantRelease = 1
			}
			if releaseReads.Load() != wantRelease || preflights.Load() != 1 {
				t.Errorf("release reads = %d, preflights = %d", releaseReads.Load(), preflights.Load())
			}
		})
	}
}

const onboardSystemBusCommands = `#!/bin/sh
set -eu
tool=${0##*/}
case "$tool" in
busctl)
    printf '%s\n' busctl >> "$XUI_BUS_TEST_ROOT/trace"
    [ "$*" = '--system --timeout=5s call org.freedesktop.systemd1 /org/freedesktop/systemd1 org.freedesktop.systemd1.Manager GetUnit s sysinit.target' ] || exit 2
    if [ "$XUI_BUS_TEST_CASE" = ready ] || [ -f "$XUI_BUS_TEST_ROOT/started" ]; then
        printf '%s\n' 'o "/org/freedesktop/systemd1/unit/sysinit_2etarget"'
    else
        exit 1
    fi
    ;;
dpkg-query)
    printf '%s\n' dpkg-query >> "$XUI_BUS_TEST_ROOT/trace"
    case "$XUI_BUS_TEST_CASE" in installed|start-fails|unit-unavailable) printf 'installed';; *) exit 1;; esac
    ;;
apt-get)
    printf 'apt-get %s\n' "$1" >> "$XUI_BUS_TEST_ROOT/trace"
    case "$1" in
    update) [ "$#" = 1 ] && [ "$XUI_BUS_TEST_CASE" != apt-update-fails ];;
    install)
        [ "$*" = 'install -y --no-install-recommends dbus' ] && [ "$DEBIAN_FRONTEND" = noninteractive ]
        [ "$XUI_BUS_TEST_CASE" != apt-install-fails ]
        ;;
    *) exit 2;;
    esac
    ;;
systemctl)
    printf 'systemctl %s\n' "$1" >> "$XUI_BUS_TEST_ROOT/trace"
    [ "$*" = 'start dbus.service' ]
    [ "$XUI_BUS_TEST_CASE" != start-fails ]
    if [ "$XUI_BUS_TEST_CASE" != unit-unavailable ]; then : > "$XUI_BUS_TEST_ROOT/started"; fi
    ;;
*) exit 2;;
esac
`

// The IPv6 documentation endpoint is deliberately unreachable. This
// exercises the production admission, failure projection and return path
// without supplying a real machine or executing any remote mutation.
func TestOnboardHTTPAdmissionAndOriginalTask(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	newController := func() (*Controller, http.Handler) {
		c, err := BuildController(deps)
		if err != nil {
			t.Fatal(err)
		}
		c.dispatcher.Start(context.Background())
		return c, httpapi.BuildRouter(c.Services)
	}
	post := func(router http.Handler, body string) (int, contracttask.Task) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("POST", "/api/v1/nodes/onboard", strings.NewReader(body)))
		var envelope struct {
			Data contracttask.Task `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
			t.Error(err)
		}
		if strings.Contains(response.Body.String(), "private-input") {
			t.Error("password leaked")
		}
		return response.Code, envelope.Data
	}
	c, router := newController()
	shutdown := func(c *Controller) { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) }
	if status, _ := post(router, `{"ip":"invalid","password":"private-input"}`); status != 400 {
		t.Error(status)
	}
	body := `{"ip":"2001:db8::2322","password":"private-input"}`
	results := make(chan contracttask.Task, 2)
	for range 2 {
		go func() {
			status, task := post(router, body)
			if status != 202 {
				t.Error(status)
			}
			results <- task
		}()
	}
	a, b := <-results, <-results
	if a.NodeID == nil || b.NodeID == nil || *a.NodeID != *b.NodeID || a.ID == "" || a.ID != b.ID {
		t.Fatal("different node/task for concurrent input")
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		var status contracttask.Status
		if err := db.QueryRow("SELECT status FROM tasks WHERE id=?", a.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status == contracttask.StatusFailed {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("onboarding task did not finish: %s", status)
		}
		time.Sleep(10 * time.Millisecond)
	}
	shutdown(c)
	var id string
	if err := db.QueryRow("SELECT credential_id FROM nodes WHERE id=?", *a.NodeID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	auth, err := credentials.NewAuthResolver(storecredentials.NewRepository(db, nil), deps.SecretCodec).ResolveAuth(context.Background(), credentials.CredentialRef{ID: id})
	if err != nil {
		t.Fatal(err)
	}
	if auth.Username != "root" || len(auth.Password) != 0 {
		t.Fatal("unexpected saved login")
	}
	signer, err := ssh.ParsePrivateKey(auth.PrivateKey)
	if err != nil {
		t.Fatal("saved private key did not decode")
	}
	var encrypted []byte
	if err = db.QueryRow("SELECT encrypted_secret FROM ssh_credentials WHERE id=?", id).Scan(&encrypted); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(encrypted, []byte("PRIVATE KEY")) {
		t.Fatal("key persisted in clear")
	}
	c, router = newController()
	defer shutdown(c)
	status, again := post(router, body)
	if status != 202 || again.ID != a.ID || again.Status != contracttask.StatusFailed {
		t.Fatalf("original task after reopen = %d %s %s", status, again.ID, again.Status)
	}
	for _, record := range []contracttask.Task{a, b, again} {
		var result bootstrap.OnboardingResult
		if err := json.Unmarshal(record.Payload, &result); err != nil || result.OriginalKey == nil ||
			result.OriginalKey.CredentialID != id || result.OriginalKey.Fingerprint != ssh.FingerprintSHA256(signer.PublicKey()) {
			t.Fatal("admission key missing or changed across queue, failure or reopening")
		}
	}
	var facts map[string]any
	if err = json.Unmarshal(again.Payload, &facts); err != nil {
		t.Fatal(err)
	}
	if facts["initial_login"] != "failed" || facts["password"] != "unchanged" || facts["management"] != "pending" {
		t.Fatalf("unexpected failure phases %v", facts)
	}
	for _, table := range []string{"tasks", "nodes", "ssh_credentials"} {
		var count int
		if err = db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); err != nil || count != 1 {
			t.Fatalf("%s count=%d err=%v", table, count, err)
		}
	}
	var logs int
	if err = db.QueryRow("SELECT count(*) FROM task_logs WHERE message LIKE '%private-input%'").Scan(&logs); err != nil || logs != 0 {
		t.Fatalf("unsafe log count=%d err=%v", logs, err)
	}
	// Editing the endpoint invalidates the existing trust version. Neither
	// its previous address nor its edited address may admit another identity.
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO node_ssh_host_keys
      (node_id,algorithm,public_key,fingerprint,first_seen_at,updated_at,endpoint,confirmed,trust_version)
      VALUES (?,?,?,?,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP,?,0,2)`,
		*a.NodeID, key.Type(), key.Marshal(), ssh.FingerprintSHA256(key), "[2001:db8::2322]:22"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE nodes SET host=? WHERE id=?", "2001:db8::2323", *a.NodeID); err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"2001:db8::2322", "2001:db8::2323"} {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest("POST", "/api/v1/nodes/onboard", strings.NewReader(`{"ip":"`+ip+`","password":"private-input"}`)))
		if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), *a.NodeID) || !strings.Contains(response.Body.String(), "版本 2") {
			t.Fatalf("target %s did not stop at the original node and trust version", ip)
		}
	}

}

// A reopened node management page reads only local state. A legacy receipt
// can be continued without any historical timestamp or initial trust version.
func TestPasswordPolicyOriginalReceiptAndConcurrentAdmission(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	c.dispatcher.Start(t.Context())
	t.Cleanup(func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) })
	router := httpapi.BuildRouter(c.Services)
	n := "aaaaaaaaaaaaaaaaaaaaaaaaaa005993"
	original := "bbbbbbbbbbbbbbbbbbbbbbbbbb005993"
	credentialID := "cccccccccccccccccccccccccc005993"
	// A fresh synthetic endpoint deliberately has no peer. The native browser
	// and OpenSSH fixture covers the subsequent successful remote operations.
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(priv, "")
	if err != nil {
		t.Fatal(err)
	}
	encrypted := deps.SecretCodec.Encode(pem.EncodeToMemory(block)).Value()
	host, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO ssh_credentials(id,name,kind,username,encrypted_secret,created_at,updated_at) VALUES(?,?,?,?,?,?,?)", credentialID, "test", "private_key", "root", encrypted, ts, ts)
	exec("INSERT INTO nodes(id,alias,host,ssh_port,credential_id,created_at,updated_at) VALUES(?,?,?,?,?,?,?)", n, "before", "2001:db8::5993", 22, credentialID, ts, ts)
	exec("INSERT INTO node_ssh_host_keys(node_id,algorithm,public_key,fingerprint,first_seen_at,updated_at,endpoint,confirmed,trust_version) VALUES(?,?,?,?,?,?,?,?,?)", n, host.Type(), host.Marshal(), ssh.FingerprintSHA256(host), ts, ts, "[2001:db8::5993]:22", 1, 7)
	path := "/api/v1/nodes/" + n + "/onboarding/password-policy"
	request := func(method, url, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		return w
	}
	var r = bootstrap.OnboardingResult{Phase: "observe_password", InitialLogin: "verified", Key: "verified", Password: "restored", Management: "managed", Recovery: "unknown",
		Bootstrap: &bootstrap.Result{NodeID: n, PlanID: "test-plan", Phase: "completed", Outcome: "managed", Receipt: &bootstrap.Receipt{NodeID: n, Outcome: "managed"}}}
	payload, _ := json.Marshal(r)
	exec("INSERT INTO tasks(id,kind,node_id,payload,status,phase,progress,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", original, bootstrap.OnboardingKind, n, string(payload), "failed", r.Phase, 90, ts, ts)
	state := func() bootstrap.PasswordPolicyState {
		t.Helper()
		w := request("GET", path, "")
		var env struct {
			Data bootstrap.PasswordPolicyState `json:"data"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &env) != nil {
			t.Fatal("state read", w.Code)
		}
		return env.Data
	}
	body := `{"after_task_id":"` + original + `"}`
	if state().CanContinue || request("POST", path, body).Code != 409 {
		t.Fatal("unknown recovery admitted")
	}
	r.Recovery = "restored"
	payload, _ = json.Marshal(r)
	exec("UPDATE tasks SET payload=? WHERE id=?", string(payload), original)
	if w := request("PATCH", "/api/v1/nodes/"+n, `{"alias":"改名后的原节点"}`); w.Code != 200 {
		t.Fatal("alias edit", w.Code)
	}
	if !state().CanContinue || state().Latest != nil {
		t.Fatal("alias edit invalidated identity or started work")
	}
	exec("UPDATE node_ssh_host_keys SET confirmed=0 WHERE node_id=?", n)
	if state().CanContinue || request("POST", path, body).Code != 409 {
		t.Fatal("unconfirmed peer admitted")
	}
	exec("UPDATE node_ssh_host_keys SET confirmed=1 WHERE node_id=?", n)
	if request("POST", path, `{"after_task_id":"unrelated"}`).Code != 409 {
		t.Fatal("wrong source task admitted")
	}
	accepted := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { accepted <- request("POST", path, body) }()
	}
	var id string
	for range 2 {
		w := <-accepted
		var env struct {
			Data contracttask.Task `json:"data"`
		}
		if w.Code != 202 || json.Unmarshal(w.Body.Bytes(), &env) != nil || env.Data.ID == "" || env.Data.NodeID == nil || *env.Data.NodeID != n || env.Data.Kind != bootstrap.PasswordPolicyKind {
			t.Fatal("invalid accepted task", w.Code)
		}
		if id != "" && env.Data.ID != id {
			t.Fatal("duplicate operation")
		}
		id = env.Data.ID
	}
	final := state()
	if final.Original == nil || final.Original.ID != original || final.Original.Status != contracttask.StatusFailed || !bytes.Equal(final.Original.Payload, payload) || final.Latest == nil || final.Latest.ID != id {
		t.Fatal("original receipt or association lost")
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tasks WHERE node_id=?", n).Scan(&count); err != nil || count != 2 {
		t.Fatal("wrong number of tasks", count, err)
	}
}

func TestOnboardHTTPPrivateKeyAndSavedCredential(t *testing.T) {
	for _, source := range []string{"private_key", "credential_id"} {
		t.Run(source, func(t *testing.T) {
			pub, key, err := ed25519.GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			authorized, err := ssh.NewPublicKey(pub)
			if err != nil {
				t.Fatal(err)
			}
			block, err := ssh.MarshalPrivateKey(key, "")
			if err != nil {
				t.Fatal(err)
			}
			encoded := string(pem.EncodeToMemory(block))
			var logins atomic.Int32
			peer := startCoreFixtureSSH(t, "", func(_ context.Context, cmd string, script []byte) (string, []byte, int) {
				if cmd != "/bin/sh -s" || !bytes.Contains(script, []byte("listeners=$(awk")) {
					t.Error("unexpected command")
				}
				return "", nil, 42 // known port conflict, after an authenticated SSH command
			}, func(config *ssh.ServerConfig) {
				config.PasswordCallback = nil
				config.PublicKeyCallback = func(meta ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
					if meta.User() != "root" || !bytes.Equal(k.Marshal(), authorized.Marshal()) {
						return nil, errors.New("rejected")
					}
					logins.Add(1)
					return nil, nil
				}
			})
			deps, _, _, _, _ := buildControllerTestDependencies(t)
			c, err := BuildController(deps)
			if err != nil {
				t.Fatal(err)
			}
			c.dispatcher.Start(t.Context())
			defer func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) }()
			router := httpapi.BuildRouter(c.Services)
			call := onboardingHTTP(t, router)
			input := map[string]any{"ip": "127.0.0.1", "ssh_port": peer.listener.Addr().(*net.TCPAddr).Port, "alias": "local key test"}
			value := encoded
			if source == "credential_id" {
				var saved credentials.CredentialView
				call("POST", "/api/v1/credentials", map[string]string{"name": "test key", "type": "private_key", "username": "root", "secret": encoded}, 200, &saved)
				value = saved.ID
			}
			input[source] = value
			var accepted, duplicate contracttask.Task
			call("POST", "/api/v1/nodes/onboard", input, 202, &accepted)
			call("POST", "/api/v1/nodes/onboard", input, 202, &duplicate)
			if accepted.NodeID == nil || accepted.ID == "" || duplicate.ID != accepted.ID {
				t.Fatal("original task missing")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			for {
				var task contracttask.Task
				call("GET", "/api/v1/tasks/"+accepted.ID, nil, 200, &task)
				if task.Status == contracttask.StatusFailed {
					var receipt bootstrap.OnboardingResult
					if err := json.Unmarshal(task.Payload, &receipt); err != nil {
						t.Fatal(err)
					}
					if task.NodeID == nil || *task.NodeID != *accepted.NodeID || task.Phase != "environment_check" || receipt.InitialLogin != "verified" || receipt.Password != "unchanged" || receipt.OriginalKey == nil || receipt.OriginalKey.Fingerprint != ssh.FingerprintSHA256(authorized) || logins.Load() != 1 {
						t.Fatal("key admission, handshake or failure receipt mismatch")
					}
					if source == "credential_id" && receipt.OriginalKey.CredentialID != value {
						t.Fatal("saved key was replaced")
					}
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				case <-time.After(10 * time.Millisecond):
				}
			}
		})
	}
}

// A saved manual installation has no node.onboard task. Revisit that same
// node over three actual key-only connections without reloading SSH.
func TestRevisitManagedKeyOnlyNode(t *testing.T) {
	for _, source := range []string{"manual", "dd-resume", "dd-marker-mismatch"} {
		t.Run(source, func(t *testing.T) { revisitManagedKeyOnlyNode(t, source) })
	}
}
func revisitManagedKeyOnlyNode(t *testing.T, source string) {
	ctx := t.Context()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewPublicKey(pub)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(key, "")
	if err != nil {
		t.Fatal(err)
	}
	const planID = "original-managed-plan"
	var nodeID, originalID string
	markerRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(markerRoot, "run"), 0755); err != nil {
		t.Fatal(err)
	}
	var logins, checks atomic.Int32
	peer := startCoreFixtureSSH(t, "", func(_ context.Context, cmd string, _ []byte) (string, []byte, int) {
		switch {
		case strings.HasPrefix(cmd, "/bin/sh -s -- managed-state "):
			raw, err := os.ReadFile(filepath.Join(markerRoot, "var/lib/xui/bootstrap-input.json"))
			if err != nil {
				return "", nil, 1
			}
			return string(raw), nil, 0
		case strings.HasPrefix(cmd, "/bin/sh -s -- check "):
			checks.Add(1)
			return "", nil, 0
		default:
			t.Errorf("unexpected remote action %s", cmd)
			return "", nil, 1
		}
	}, func(cfg *ssh.ServerConfig) {
		cfg.PasswordCallback = nil
		cfg.PublicKeyCallback = func(meta ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			if meta.User() != "root" || !bytes.Equal(k.Marshal(), signer.Marshal()) {
				return nil, errors.New("rejected")
			}
			logins.Add(1)
			return nil, nil
		}
	})
	c.dispatcher.Start(ctx)
	defer func() { c.dispatcher.Shutdown(); _ = closeControllerConnectionManager(c) }()
	router := httpapi.BuildRouter(c.Services)
	call := onboardingHTTP(t, router)
	var saved credentials.CredentialView
	call("POST", "/api/v1/credentials", map[string]string{"name": "legacy", "type": "private_key", "username": "root", "secret": string(pem.EncodeToMemory(block))}, 200, &saved)
	var node struct{ ID string }
	port := peer.listener.Addr().(*net.TCPAddr).Port
	call("POST", "/api/v1/nodes", map[string]any{"alias": "existing", "host": "127.0.0.1", "port": port, "credential": saved.ID}, 200, &node)
	nodeID = node.ID
	path := "/api/v1/nodes/" + nodeID + "/onboarding/password-policy"
	var state bootstrap.PasswordPolicyState
	call("GET", path, nil, 200, &state)
	if state.CanContinue || state.Original != nil || state.Managed != nil || logins.Load() != 0 {
		t.Fatal("registration enabled SSH policy")
	}
	// Existing persisted installation and trust from the same node.
	originalID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	installation := bootstrap.Result{NodeID: nodeID, PlanID: planID, Phase: "completed", Outcome: "managed", Receipt: &bootstrap.Receipt{NodeID: nodeID, Outcome: "managed"}}
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	insertTask := func(id, kind, status string, payload any, created string) {
		t.Helper()
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec("INSERT INTO tasks(id,kind,node_id,payload,status,phase,progress,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)", id, kind, nodeID, string(raw), status, "completed", 100, created, created); err != nil {
			t.Fatal(err)
		}
	}
	rootID := originalID
	markerID := rootID
	if source == "manual" {
		insertTask(originalID, bootstrap.TaskKind, "success", installation, ts)
	} else {
		// Local public-result fixtures exercise HTTP wiring. The remote owner
		// bytes come from the actual Node writer with an independent root.
		originalID = "cccccccccccccccccccccccccccccccc"
		old := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339Nano)
		insertTask("old-install", bootstrap.TaskKind, "success", installation, old)
		insertTask("old-policy", bootstrap.PasswordPolicyKind, "success", bootstrap.OnboardingResult{SourceTask: "old-install"}, old)
		r := dd.Result{NodeID: nodeID, RootTaskID: rootID, InstallationID: "local-installation",
			Target: dd.Target{NodeID: nodeID, Endpoint: peer.listener.Addr().String(), CredentialID: saved.ID}, Management: dd.ManagementSummary{PlanID: planID},
			Outcome: "failed", Phase: "wait-system"}
		insertTask(rootID, dd.TaskKind, "failed", r, old)
		r.PreviousTaskID, r.Outcome, r.Phase = rootID, "complete", "complete"
		r.Attempts.Bootstrap = dd.Step{ID: rootID, Attempted: true, Completed: true}
		r.Attempts.Restore = r.Attempts.Bootstrap
		r.Bootstrap = &installation
		if source == "dd-resume" {
			r.Attempts.Bootstrap.Completed = false
			r.Bootstrap = &bootstrap.Result{Outcome: "failed", Phase: "download"}
			r.BootstrapContinuation = &dd.BootstrapContinuation{PreviousTaskID: rootID, Attempt: dd.Step{ID: originalID, Attempted: true, Completed: true}, Result: &installation}
		}
		r.FinalSystem = &dd.FinalSystem{NodeID: nodeID, InstallationID: r.InstallationID}
		r.Restore = &dd.RestoreSummary{NodeID: nodeID, Outcome: "complete", Installed: &command.StateRestoreResult{NodeID: nodeID, RestoreID: rootID, Outcome: "complete"}}
		r.Verification = &dd.Verification{RequestID: "local-observation"}
		insertTask(originalID, dd.TaskKind, "success", r, ts)
		if source == "dd-marker-mismatch" {
			markerID = originalID
		}
	}
	marker, err := install.BeginBootstrap(markerRoot, markerID, "", nodeID, planID)
	if err != nil {
		t.Fatal(err)
	}
	marker.Close()
	if _, err := db.Exec("INSERT INTO node_ssh_host_keys(node_id,algorithm,public_key,fingerprint,first_seen_at,updated_at,endpoint,confirmed,trust_version) VALUES(?,?,?,?,?,?,?,1,1)", nodeID, peer.hostKey.Type(), peer.hostKey.Marshal(), ssh.FingerprintSHA256(peer.hostKey), ts, ts, peer.listener.Addr().String()); err != nil {
		t.Fatal(err)
	}
	call("GET", path, nil, 200, &state)
	if state.Original != nil || state.Managed == nil || state.Managed.ID != originalID || !state.CanContinue || logins.Load() != 0 {
		t.Fatal("managed source mismatch")
	}
	if source != "manual" {
		if state.DD == nil || state.DD.TaskID != rootID || state.DD.PreviousTaskID != rootID || state.Latest != nil {
			t.Fatal("DD source adopted stale policy or lost installation owner")
		}
		for _, stale := range []string{"old-policy", "old-install", rootID} {
			call("POST", path, map[string]string{"after_task_id": stale}, 409, nil)
		}
	}
	var accepted contracttask.Task
	if module := os.Getenv("XUI_RECOVERY_PLAYWRIGHT"); source == "dd-resume" && module != "" {
		dist, err := filepath.Abs("../../../web/dist")
		if err != nil {
			t.Fatal(err)
		}
		c.Services.SPA = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/nodes" || r.URL.Path == "/tasks" {
				http.ServeFile(w, r, filepath.Join(dist, "index.html"))
				return
			}
			http.FileServer(http.Dir(dist)).ServeHTTP(w, r)
		})
		server := httptest.NewServer(httpapi.BuildRouter(c.Services))
		defer server.Close()
		cmd := exec.CommandContext(ctx, "node", "../../../web/tests/dd-password-policy.browser.mjs", server.URL, module, nodeID, originalID, rootID, planID, "390")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("browser: %v\n%s", err, out)
		}
		var fresh bootstrap.PasswordPolicyState
		call("GET", path, nil, 200, &fresh)
		if fresh.Latest == nil {
			t.Fatal("missing browser submission")
		}
		accepted = *fresh.Latest
	} else {
		call("POST", path, map[string]string{"after_task_id": originalID}, 202, &accepted)
	}
	deadline := time.After(3 * time.Second)
	for {
		var task contracttask.Task
		call("GET", "/api/v1/tasks/"+accepted.ID, nil, 200, &task)
		if task.Status == contracttask.StatusFailed {
			if source == "dd-marker-mismatch" && task.Phase == "policy_state" && logins.Load() == 1 && checks.Load() == 0 {
				return
			}
			t.Fatalf("key-only revisit failed at %s", task.Phase)
		}
		if task.Status == "succeeded" { // public GET wire
			var result bootstrap.OnboardingResult
			if err := json.Unmarshal(task.Payload, &result); err != nil {
				t.Fatal(err)
			}
			if source != "manual" && (source == "dd-marker-mismatch" || result.DD == nil || result.ObservedMarker == nil || result.ObservedMarker.TaskID != rootID || *result.ObservedMarker != result.DD.InstallationMarker) {
				t.Fatal("accepted the wrong remote installation marker")
			}
			if task.NodeID == nil || *task.NodeID != nodeID || result.SourceTask != originalID || result.Password != "disabled" || result.Recovery != "verified" || result.Identity == nil || result.Key != "verified" || logins.Load() != 3 || checks.Load() != 2 {
				t.Fatal("independent handshake or original task binding mismatch")
			}
			break
		}
		select {
		case <-deadline:
			t.Fatal("task did not settle")
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func onboardingHTTP(t *testing.T, router http.Handler) func(string, string, any, int, any) {
	t.Helper()
	return func(method, path string, body any, status int, out any) {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(raw)))
		if w.Code != status || strings.Contains(w.Body.String(), "PRIVATE KEY-----") {
			t.Fatalf("unexpected HTTP status or content: %d", w.Code)
		}
		if out != nil {
			var env struct{ Data json.RawMessage }
			if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(env.Data, out); err != nil {
				t.Fatal(err)
			}
		}
	}
}
