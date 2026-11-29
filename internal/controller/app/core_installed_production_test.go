//go:build linux

package app

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"golang.org/x/crypto/ssh"
)

const installedFixturePassword = "isolated-w07-2293-password"

// Opt-in public production seam. Two private Linux roots contain real fixed
// official amd64 files and native read tools. The loaded unit is synthetic;
// neither systemd nor a business Core is started.
func TestBuildControllerInstalledCoreFiles(t *testing.T) {
	dir := os.Getenv("XUI_INSTALLED_CORE_PROOF_DIR")
	if dir == "" {
		t.Skip("prepare two isolated roots with the retained official native binaries")
	}
	if os.Geteuid() != 0 {
		t.Fatal("isolated unprivileged chroot requires root")
	}
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	record := func(name string, raw []byte) {
		t.Helper()
		must(os.WriteFile(filepath.Join(dir, name), raw, 0600))
	}
	recordJSON := func(name string, value any) {
		t.Helper()
		raw, err := json.MarshalIndent(value, "", "  ")
		must(err)
		record(name, raw)
	}
	a := startInstalledFixtureSSH(t, filepath.Join(dir, "node-a"))
	b := startInstalledFixtureSSH(t, filepath.Join(dir, "node-b"))
	cfg := ControllerConfig{DatabasePath: filepath.Join(dir, "controller.db"), DatabaseBusyTimeout: time.Second, SecretKeyFile: filepath.Join(dir, "secret-key")}
	open := func() (*sql.DB, *Controller, *httptest.Server) {
		db, err := OpenControllerDB(ctx, cfg)
		must(err)
		// One actual SQLite connection lets total_changes measure the entire
		// tested read window, including any attempted row updates.
		db.SetMaxOpenConns(1)
		_, err = RunControllerMigrations(ctx, db)
		must(err)
		codec, err := LoadControllerSecretCodec(cfg)
		must(err)
		c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
		must(err)
		return db, c, httptest.NewServer(httpapi.BuildRouter(c.Services))
	}
	db, controller, httpServer := open()
	defer func() { httpServer.Close(); _ = closeControllerConnectionManager(controller); _ = db.Close() }()
	type envelope struct {
		OK        bool            `json:"ok"`
		RequestID string          `json:"request_id"`
		Data      json.RawMessage `json:"data"`
		Error     struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	request := func(name, method, path, body string, wantStatus int) envelope {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, httpServer.URL+path, strings.NewReader(body))
		must(err)
		req.Header.Set("Content-Type", "application/json")
		res, err := httpServer.Client().Do(req)
		must(err)
		defer res.Body.Close()
		raw, err := io.ReadAll(res.Body)
		must(err)
		if name != "" {
			record(name+".get.json", raw)
		}
		if res.StatusCode != wantStatus {
			t.Fatalf("%s %s: HTTP %d, want %d: %s", method, path, res.StatusCode, wantStatus, raw)
		}
		var v envelope
		must(json.Unmarshal(raw, &v))
		if v.OK != (wantStatus == 200) || v.RequestID == "" || (!v.OK && len(v.Data) != 0) {
			t.Fatalf("%s: unexpected envelope: %s", path, raw)
		}
		if strings.Contains(path, "/core/installed") && res.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("installed read must not be cached")
		}
		return v
	}
	idFrom := func(raw json.RawMessage) string {
		var v struct{ ID string }
		must(json.Unmarshal(raw, &v))
		if v.ID == "" {
			t.Fatal("missing persisted ID")
		}
		return v.ID
	}
	credential := idFrom(request("", "POST", "/api/v1/credentials", `{"name":"installed-fixture","type":"password","username":"root","secret":"`+installedFixturePassword+`"}`, 200).Data)
	createNode := func(alias string, s *installedFixtureSSH, core, target string) string {
		t.Helper()
		id := idFrom(request("", "POST", "/api/v1/nodes", fmt.Sprintf(`{"alias":%q,"host":"127.0.0.1","port":%d,"credential":%q}`, alias, s.listener.Addr().(*net.TCPAddr).Port, credential), 200).Data)
		path := "/api/v1/nodes/" + id
		var tested struct{ DNS, Connect, Auth, Command bool }
		must(json.Unmarshal(request("", "POST", path+"/test-ssh", "{}", 200).Data, &tested))
		trust, err := controller.nodeRepository.ReadSSHTrust(ctx, id)
		must(err)
		if !tested.DNS || !tested.Connect || !tested.Auth || !tested.Command || !trust.Confirmed || trust.TrustEndpoint != trust.Endpoint || trust.CredentialID != credential {
			t.Fatal("normal persisted SSH trust not established")
		}
		request("", "PATCH", path+"/draft", fmt.Sprintf(`{"core":{"core_type":%q,"target_version":%q,"api_address":"127.0.0.1:19085"}}`, core, target), 200)
		return id
	}
	idA := createNode("安装核验甲", a, "xray", "26.7.28")
	idB := createNode("安装核验乙", b, "sing-box", "1.14.4")
	pathA, pathB := "/api/v1/nodes/"+idA, "/api/v1/nodes/"+idB
	// Independent persisted history, not an actual current running program.
	received := time.Date(2026, 11, 20, 8, 15, 0, 0, time.UTC)
	raw := []byte(fmt.Sprintf(`{"type":"response","request_id":"old-sample","ok":true,"data":{"schema_version":"snapshot.xui/v1","system":{"value":{},"duration_ns":1,"error":null},"xray":{"value":{"version":"26.7.28","runtime":{"pid":101,"rss_bytes":4096,"started_at":"2026-11-20T08:10:00Z","exit_status":0}},"duration_ns":2,"error":null},"running_config":{"value":null,"duration_ns":3,"error":null},"traffic":{"value":{"node_id":%q,"source":"persisted_node_counters","node":null,"clients":[],"inbounds":[],"outbounds":[]},"duration_ns":4,"error":null},"certificates":{"value":[],"duration_ns":5,"error":null}}}`, idA))
	tx := storecore.NewTransactor(db)
	must(storesnapshots.NewRepository(db, tx).UpsertObservation(ctx, telemetry.SavedNodeObservation{NodeID: idA, ReceivedAt: received, Raw: raw}))
	repo := storetasks.NewRepository(db, tx)
	task, err := tasks.NewTaskCreator(repo).CreateTask(ctx, "node.core.install", &idA, json.RawMessage(fmt.Sprintf(`{"node_id":%q,"core_type":"xray","version":"26.7.28","actual_version":"26.7.28","outcome":"installed","installed":true,"binary_path":"/opt/xui/cores/xray/26.7.28/xray"}`, idA)))
	must(err)
	_, err = repo.UpdateStatus(ctx, task.ID, contracttask.StatusSuccess, "complete", 100)
	must(err)
	taskPath := "/api/v1/tasks/" + task.ID

	// Reopen the real same database/key. Trust is already established; take
	// the zero-write baseline after this preparation, not before first SSH.
	httpServer.Close()
	must(closeControllerConnectionManager(controller))
	must(db.Close())
	db, controller, httpServer = open()
	oldTask := request("history-before", "GET", taskPath, "", 200).Data
	oldDetail := request("detail-before", "GET", pathA, "", 200).Data
	if !bytes.Contains(oldTask, []byte(`"status":"succeeded"`)) || !bytes.Contains(oldDetail, []byte(`"version":"26.7.28"`)) {
		t.Fatal("independent historical Task and saved running observation required")
	}
	before := clientDeleteDatabaseSnapshot(t, db, true)
	var changesBefore int
	must(db.QueryRow("SELECT total_changes()").Scan(&changesBefore))
	filesBefore := installedFixtureFiles(t, a.root, b.root)
	recordJSON("files-before.json", filesBefore)
	recordJSON("selected.json", map[string]string{"node_a": idA, "node_b": idB, "task": task.ID})
	// Expected rows are independent of product catalog/parser implementation:
	// the three official file identities were fixed by the pre-dispatch input.
	const olderSHA = "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a"
	const currentSHA = "e87bce586acdb9136aa5b1f1d9c8db9f1ea1d145b6d86368c7f6f662f9f6a66d"
	const singSHA = "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a"
	canonical := func(core, version, state string, actual, digest any) map[string]any {
		return map[string]any{"path": "/opt/xui/cores/" + core + "/" + version + "/" + core, "source": "versioned", "expected_version": version, "actual_version": actual, "state": state, "sha256": digest}
	}
	legacy := map[string]any{"path": "/opt/xui/legacy core/xray", "source": "loaded_xray", "expected_version": nil, "actual_version": "26.9.9", "state": "verified", "sha256": olderSHA}
	aRows := []map[string]any{
		canonical("xray", "26.7.28", "missing", nil, nil),
		canonical("xray", "26.9.9", "verified", "26.9.9", olderSHA),
		canonical("xray", "26.11.9", "verified", "26.11.9", currentSHA),
	}
	read := func(name, id, core string, rows []map[string]any, legacyPath any) {
		t.Helper()
		start := time.Now().UTC()
		v := request(name, "GET", "/api/v1/nodes/"+id+"/core/installed?core="+core, "", 200)
		var got map[string]any
		must(json.Unmarshal(v.Data, &got))
		at, ok := got["read_at"].(string)
		rt, err := time.Parse(time.RFC3339Nano, at)
		if !ok || err != nil || !strings.HasSuffix(at, "Z") || rt.Before(start) || rt.After(time.Now()) {
			t.Fatalf("read_at is not the observed center read completion: %v", got["read_at"])
		}
		want := map[string]any{"node_id": id, "core": core, "architecture": "amd64", "read_at": at, "files": rows, "legacy_xray_path": legacyPath}
		wantJSON, err := json.Marshal(want)
		must(err)
		var expected map[string]any
		must(json.Unmarshal(wantJSON, &expected))
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("%s: got %s\nwant %s", name, v.Data, wantJSON)
		}
		t.Logf("%s: %s", name, v.Data)
	}
	read("node-a-xray", idA, "xray", append(append([]map[string]any{}, aRows...), legacy), map[string]any{"state": "resolved", "path": "/opt/xui/legacy core/xray"})
	read("node-a-singbox", idA, "sing-box", []map[string]any{canonical("sing-box", "1.14.3", "missing", nil, nil), canonical("sing-box", "1.14.4", "verified", "1.14.4", singSHA)}, nil)
	read("node-b-xray", idB, "xray", []map[string]any{
		canonical("xray", "26.7.28", "missing", nil, nil),
		canonical("xray", "26.9.9", "unconfirmed", nil, nil),
		canonical("xray", "26.11.9", "unconfirmed", nil, nil),
	}, map[string]any{"state": "unconfirmed", "path": nil})
	read("node-b-singbox", idB, "sing-box", []map[string]any{canonical("sing-box", "1.14.3", "missing", nil, nil), canonical("sing-box", "1.14.4", "missing", nil, nil)}, nil)

	// Synthetic loaded unit changes only; a canonical binding must not add
	// a duplicate file row. The actual official files remain unchanged.
	bindingFile := filepath.Join(a.root, "etc/loaded-execstart.json")
	original, err := os.ReadFile(bindingFile)
	must(err)
	const canonicalPath = "/opt/xui/cores/xray/26.11.9/xray"
	must(os.WriteFile(bindingFile, []byte(`{"type":"a(sasbttttuii)","data":[["`+canonicalPath+`",["`+canonicalPath+`","run","-config","/etc/xui/config.json"],false,0,0,0,0,0,0,0]]}`), 0644))
	read("node-a-canonical-binding", idA, "xray", aRows, map[string]any{"state": "resolved", "path": canonicalPath})
	must(os.WriteFile(bindingFile, original, 0644))
	for _, query := range []string{"", "?core=", "?core=xray&core=sing-box", "?core=unknown", "?core=xray&path=/tmp/not-managed"} {
		if v := request("", "GET", pathA+"/core/installed"+query, "", 400); v.Error.Code != "INVALID_ARGUMENT" {
			t.Fatal("invalid selector not rejected", v)
		}
	}
	if v := request("", "GET", "/api/v1/nodes/no-such-node/core/installed?core=xray", "", 404); v.Error.Code != "NOT_FOUND" {
		t.Fatal("missing node not rejected", v)
	}
	// A protocol response that cannot prove architecture is unavailable, not
	// a successful empty inventory. This single negative reply is synthetic.
	a.mu.Lock()
	a.badArch = true
	a.mu.Unlock()
	if v := request("bad-architecture", "GET", pathA+"/core/installed?core=xray", "", 503); v.Error.Code != "UNAVAILABLE" {
		t.Fatal("untrusted architecture", v)
	}
	a.mu.Lock()
	a.badArch = false
	a.mu.Unlock()
	b.close()
	if v := request("disconnected", "GET", pathB+"/core/installed?core=xray", "", 503); v.Error.Code != "UNAVAILABLE" {
		t.Fatal("disconnected SSH is not unavailable", v)
	}
	if got := request("history-after", "GET", taskPath, "", 200).Data; !bytes.Equal(oldTask, got) {
		t.Fatal("historical installation Task changed")
	}
	detailAfter := request("detail-after", "GET", pathA, "", 200).Data
	observation := func(raw []byte) json.RawMessage {
		var v struct{ Observation json.RawMessage }
		must(json.Unmarshal(raw, &v))
		return v.Observation
	}
	if !bytes.Equal(observation(oldDetail), observation(detailAfter)) {
		t.Fatal("persisted runtime observation changed")
	}
	after := clientDeleteDatabaseSnapshot(t, db, true)
	var changesAfter int
	must(db.QueryRow("SELECT total_changes()").Scan(&changesAfter))
	filesAfter := installedFixtureFiles(t, a.root, b.root)
	recordJSON("files-after.json", filesAfter)
	if !reflect.DeepEqual(before, after) || changesBefore != changesAfter || !reflect.DeepEqual(filesBefore, filesAfter) {
		t.Fatal("read changed persisted Task/Draft/observation/trust or managed files")
	}
	if _, err := os.Stat(filepath.Join(b.root, "tmp/wrong-digest-ran")); !os.IsNotExist(err) {
		t.Fatal("mismatching file was executed")
	}
	recordJSON("ssh-a.json", a.observed())
	recordJSON("ssh-b.json", b.observed())
	recordJSON("preservation.json", map[string]any{"tables": len(before), "total_changes_before": changesBefore, "total_changes_after": changesAfter, "trusted_before_and_after": true, "logical_rows_unchanged": true, "managed_hash_mode_size_mtime_unchanged": true})
	t.Logf("already trusted: %d SQLite tables unchanged, total_changes %d→%d; managed hashes/modes/sizes/mtime, old Task, Draft and observation unchanged; wrong digest not executed", len(before), changesBefore, changesAfter)
}

func installedFixtureFiles(t *testing.T, roots ...string) map[string]string {
	t.Helper()
	result := map[string]string{}
	for i, root := range roots {
		err := filepath.WalkDir(filepath.Join(root, "opt/xui"), func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			key := fmt.Sprintf("%d:%s", i, strings.TrimPrefix(path, root))
			result[key] = fmt.Sprintf("%v %d %s", info.Mode(), info.Size(), info.ModTime().UTC().Format(time.RFC3339Nano))
			if entry.Type().IsRegular() {
				raw, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				result[key] += fmt.Sprintf(" %x", sha256.Sum256(raw))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return result
}

// Adapt the #2290 targetCheckSSH fixture: authenticated loopback sessions
// execute the actual read commands inside the private root, now unprivileged.
// There are no host mounts, installation tools or real services.
type installedFixtureSSH struct {
	hostKey  ssh.PublicKey
	root     string
	listener net.Listener
	mu       sync.Mutex
	conns    map[net.Conn]bool
	execs    []targetCheckObservation
	badArch  bool
	execute  func(context.Context, string, []byte) (string, []byte, int)
}

func startInstalledFixtureSSH(t *testing.T, root string) *installedFixtureSSH {
	return startCoreFixtureSSH(t, root, nil)
}

func startCoreFixtureSSH(t *testing.T, root string, execute func(context.Context, string, []byte) (string, []byte, int), configure ...func(*ssh.ServerConfig)) *installedFixtureSSH {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, secret []byte) (*ssh.Permissions, error) {
		if meta.User() == "root" && string(secret) == installedFixturePassword {
			return nil, nil
		}
		return nil, errors.New("fixture authentication rejected")
	}}
	for _, apply := range configure {
		apply(config)
	}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &installedFixtureSSH{hostKey: signer.PublicKey(), root: root, listener: listener, conns: map[net.Conn]bool{}, execute: execute}
	t.Cleanup(s.close)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns[conn] = true
			s.mu.Unlock()
			go func() {
				defer conn.Close()
				defer func() { s.mu.Lock(); delete(s.conns, conn); s.mu.Unlock() }()
				_, channels, requests, err := ssh.NewServerConn(conn, config)
				if err != nil {
					return
				}
				go ssh.DiscardRequests(requests)
				for next := range channels {
					if next.ChannelType() != "session" {
						_ = next.Reject(ssh.UnknownChannelType, "session only")
						continue
					}
					ch, requests, err := next.Accept()
					if err == nil {
						go s.session(ch, requests)
					}
				}
			}()
		}
	}()
	return s
}

func (s *installedFixtureSSH) close() {
	_ = s.listener.Close()
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		_ = c.Close()
	}
}

func (s *installedFixtureSSH) observed() []targetCheckObservation {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]targetCheckObservation(nil), s.execs...)
}

func (s *installedFixtureSSH) session(ch ssh.Channel, requests <-chan *ssh.Request) {
	defer ch.Close()
	for req := range requests {
		var payload struct{ Command string }
		if req.Type != "exec" || ssh.Unmarshal(req.Payload, &payload) != nil {
			_ = req.Reply(false, nil)
			continue
		}
		cmd := payload.Command
		if s.execute == nil && cmd != "true" && cmd != "uname" && cmd != "uname -m" && cmd != "cat /etc/os-release" &&
			!strings.HasPrefix(cmd, "busctl --system --json=short ") && !strings.HasPrefix(cmd, "sh -c '") {
			_ = req.Reply(false, nil)
			return
		}
		_ = req.Reply(true, nil)
		stdin, err := io.ReadAll(ch)
		if err != nil {
			return
		}
		if s.execute != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			stdout, stderr, status := s.execute(ctx, cmd, stdin)
			cancel()
			s.recordAndReply(ch, cmd, stdin, stdout, stderr, status)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		process := exec.CommandContext(ctx, "chroot", "--userspec=65534:65534", "--groups=", s.root, "/bin/sh", "-c", cmd)
		process.Env = []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}
		process.Stdin = bytes.NewReader(stdin)
		var stdout, stderr bytes.Buffer
		process.Stdout, process.Stderr = &stdout, &stderr
		err = process.Run()
		cancel()
		status := 0
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				status = exit.ExitCode()
			} else {
				status = 127
			}
		}
		s.mu.Lock()
		if cmd == "uname -m" && s.badArch {
			stdout.WriteString("synthetic-untrusted-architecture\n")
		}
		s.mu.Unlock()
		s.recordAndReply(ch, cmd, stdin, stdout.String(), stderr.Bytes(), status)
		return
	}
}

func (s *installedFixtureSSH) recordAndReply(ch ssh.Channel, command string, stdin []byte, stdout string, stderr []byte, status int) {
	s.mu.Lock()
	s.execs = append(s.execs, targetCheckObservation{command, sha256.Sum256(stdin), len(stdin), stdout, len(stderr), status})
	s.mu.Unlock()
	if status < 0 {
		return // Test the original session losing its exit status.
	}
	_, _ = io.WriteString(ch, stdout)
	_, _ = ch.Stderr().Write(stderr)
	var raw [4]byte
	binary.BigEndian.PutUint32(raw[:], uint32(status))
	_, _ = ch.SendRequest("exit-status", false, raw[:])
}
