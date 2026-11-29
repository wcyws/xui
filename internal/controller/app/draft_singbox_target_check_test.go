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

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"golang.org/x/crypto/ssh"
)

const targetCheckPassword = "isolated-w07-2290-password"

// Opt-in real router/SQLite/authenticated SSH/native chroot proof. The runner
// prepares a private root with real Linux tools, the pinned official program
// and synthetic TLS files; it never starts a business Core or manages a host.
func TestBuildControllerSingBoxTargetCheck(t *testing.T) {
	proofDir := os.Getenv("XUI_SINGBOX_TARGET_PROOF_DIR")
	if proofDir == "" {
		t.Skip("use .local/target-check/run.sh with the official native amd64 program")
	}
	if os.Geteuid() != 0 {
		t.Fatal("isolated chroot requires root")
	}
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	write := func(name string, body []byte) {
		t.Helper()
		must(os.WriteFile(filepath.Join(proofDir, name), body, 0600))
	}
	root := filepath.Join(proofDir, "node-root")
	expectedCommand, err := os.ReadFile(filepath.Join(proofDir, "expected-fixed-command.txt"))
	must(err)
	server := startTargetCheckSSH(t, root, strings.TrimSuffix(string(expectedCommand), "\n"))
	cfg := ControllerConfig{DatabasePath: filepath.Join(proofDir, "controller.db"), DatabaseBusyTimeout: time.Second, SecretKeyFile: filepath.Join(proofDir, "secret-key")}
	open := func() (*sql.DB, *Controller, http.Handler) {
		db, err := OpenControllerDB(ctx, cfg)
		must(err)
		_, err = RunControllerMigrations(ctx, db)
		must(err)
		codec, err := LoadControllerSecretCodec(cfg)
		must(err)
		c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
		must(err)
		return db, c, httpapi.BuildRouter(c.Services)
	}
	db, controller, router := open()
	defer func() { _ = closeControllerConnectionManager(controller); _ = db.Close() }()
	request := func(method, path string, body []byte) (int, []byte) {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(body)))
		return w.Code, w.Body.Bytes()
	}
	postOK := func(method, path string, input any) json.RawMessage {
		t.Helper()
		body, err := json.Marshal(input)
		must(err)
		status, raw := request(method, path, body)
		var env struct {
			OK   bool            `json:"ok"`
			Data json.RawMessage `json:"data"`
		}
		must(json.Unmarshal(raw, &env))
		if status != 200 || !env.OK {
			t.Fatalf("%s %s: HTTP %d", method, path, status)
		}
		return env.Data
	}
	var credential, node struct {
		ID string `json:"id"`
	}
	must(json.Unmarshal(postOK("POST", "/api/v1/credentials", map[string]string{
		"name": "maple-2290-local", "type": "password", "username": "root", "secret": targetCheckPassword,
	}), &credential))
	addr := server.listener.Addr().(*net.TCPAddr)
	must(json.Unmarshal(postOK("POST", "/api/v1/nodes", map[string]any{
		"alias": "Maple target 2290", "host": "127.0.0.1", "port": addr.Port, "credential": credential.ID,
	}), &node))
	path := "/api/v1/nodes/" + node.ID
	// First trust is recorded by normal authenticated SSH, not a seeded row.
	var sshTest struct{ DNS, Connect, Auth, Command bool }
	must(json.Unmarshal(postOK("POST", path+"/test-ssh", struct{}{}), &sshTest))
	trust, err := controller.nodeRepository.ReadSSHTrust(ctx, node.ID)
	must(err)
	if !sshTest.DNS || !sshTest.Connect || !sshTest.Auth || !sshTest.Command || !trust.Confirmed || trust.Endpoint != addr.String() || trust.TrustEndpoint != trust.Endpoint || trust.CredentialID != credential.ID || trust.Key == "" {
		t.Fatal("normal persisted Node SSH trust not established")
	}
	const clientID = "maple-2290-client"
	postOK("POST", "/api/v1/clients", map[string]string{
		"id": clientID, "name": "Maple fixture", "email": "maple-2290@example.test", "vless_uuid": "76d72fc6-47ef-4ab0-9ff5-9b643b19db47", "hy2_auth": "synthetic-maple", "xray_user_stat_identity": "maple-stat-2290",
	})
	const certPath = "/srv/w07-2290/tls/server.crt"
	const keyPath = "/srv/w07-2290/tls/server.key"
	var saved drafts.Draft
	must(json.Unmarshal(postOK("PATCH", path+"/draft", json.RawMessage(`{
  "core":{"core_type":"sing-box","target_version":"1.14.4","api_address":"127.0.0.1:27142"},
  "inbounds":[{"id":"maple-in","tag":"maple-2290","protocol":"vless","port":27141,"listen":"127.0.0.1","default_outbound_id":"maple-out","protocol_config":{"decryption":"none"},"transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"tls","TLS":{"Certificates":[{"certificateFile":"`+certPath+`","keyFile":"`+keyPath+`","usage":"encipherment"}]}}}],
  "outbounds":[{"id":"maple-out","tag":"maple-direct","protocol":"freedom","freedom":{}}]
}`)), &saved))
	postOK("POST", "/api/v1/clients/"+clientID+"/assign", map[string]any{"node_id": node.ID, "inbound_ids": []string{"maple-in"}, "enabled": true})
	policies := storetraffic.NewRepository(db)
	nodePolicy, err := policies.PutNodeQuota(ctx, traffic.NodeQuotaPolicy{NodeID: node.ID, QuotaBytes: 2290123, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	clientPolicy, err := policies.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: clientID, QuotaBytes: 2290456, Enabled: true})
	must(err)
	status, before, apiErr := getDraftThroughRouter(t, router, node.ID)
	if status != 200 || apiErr != nil || !reflect.DeepEqual(before.Draft, saved) || len(before.NodeClients) != 1 || saved.LastAppliedRevision != "" {
		t.Fatal("saved Draft and selected identity must be available")
	}
	must(closeControllerConnectionManager(controller))
	must(db.Close())
	db, controller, router = open()
	policies = storetraffic.NewRepository(db)
	assertUnchanged := func() {
		t.Helper()
		status, read, apiErr := getDraftThroughRouter(t, router, node.ID)
		gotTrust, err := controller.nodeRepository.ReadSSHTrust(ctx, node.ID)
		must(err)
		gotA, err := policies.GetNodeQuota(ctx, node.ID)
		must(err)
		gotB, err := policies.GetClientPolicy(ctx, clientID)
		must(err)
		if status != 200 || apiErr != nil || !reflect.DeepEqual(read, before) || gotTrust != trust || !reflect.DeepEqual(gotA, nodePolicy) || !reflect.DeepEqual(gotB, clientPolicy) {
			t.Fatal("read/check changed Draft, identities, SSH trust or A/B policies")
		}
		for _, table := range []string{"node_revisions", "tasks"} {
			var count int
			must(db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count))
			if count != 0 {
				t.Fatalf("%s unexpectedly contains %d rows", table, count)
			}
		}
	}
	assertUnchanged()
	viewJSON, err := json.Marshal(before)
	must(err)
	write("draft-view.json", viewJSON)
	// Compile/Preview stay pure reads, and expose the exact frozen native JSON
	// against which the actual bytes arriving on the SSH channel are compared.
	prior := len(server.observed())
	status, compiled, apiErr := postDraftCompileThroughRouter(t, router, node.ID)
	frozen, err := controller.Services.DraftCompiler.(*drafts.PreviewService).CompileFrozen(ctx, node.ID)
	must(err)
	if status != 200 || apiErr != nil || !compiled.Validation.Valid || !reflect.DeepEqual(frozen.Draft, saved) || !bytes.Equal(compiled.JSON, frozen.Compiled.JSON) || len(server.observed()) != prior {
		t.Fatal("pure Compile/Frozen did not return the same native bytes")
	}
	write("compiled.json", compiled.JSON)
	compiledSHA := sha256.Sum256(compiled.JSON)
	t.Logf("selected persisted node %s, SSH trust version %s, same DB/key reopen draft v%d; native SHA256=%x len=%d; Compile/Frozen no SSH", node.ID, trust.Version, saved.Version, compiledSHA, len(compiled.JSON))
	// Existing constructor callers without the target runner retain the honest
	// unavailable result, never a local check of these node-held files.
	tx := storecore.NewTransactor(db)
	legacy := drafts.NewValidationService(tx, storedrafts.NewRepository(db, tx), storeclients.NewRepository(db, tx))
	legacyReport, err := legacy.ValidateDraft(ctx, node.ID)
	if !errors.Is(err, derrors.ErrUnavailable) || !reflect.DeepEqual(legacyReport, ir.ValidationReport{}) || len(server.observed()) != prior {
		t.Fatal("original constructor without target runner must remain unavailable")
	}
	t.Log("legacy constructor without target provider: zero report / unavailable, no SSH")

	var fixedCommand string
	validate := func(name string, wantStatus int, valid bool, stdout string, exit int) {
		t.Helper()
		prior := len(server.observed())
		status, raw := request("POST", path+"/draft/validate", []byte(`{}`))
		write(name+"-response.json", raw)
		var env struct {
			OK    bool                `json:"ok"`
			Data  ir.ValidationReport `json:"data"`
			Error *common.APIError    `json:"error"`
		}
		must(json.Unmarshal(raw, &env))
		t.Logf("%s: HTTP %d ok=%t valid=%t error=%v", name, status, env.OK, env.Data.Valid, env.Error)
		if status != wantStatus || env.OK != (wantStatus == 200) || env.Data.Valid != valid {
			t.Fatalf("%s: want HTTP %d valid=%t from actual target checker, got %d valid=%t (SSH new sessions=%d)", name, wantStatus, valid, status, env.Data.Valid, len(server.observed())-prior)
		}
		if status == 200 {
			if env.Error != nil || valid && !reflect.DeepEqual(env.Data, compiled.Validation) {
				t.Fatal("official pass must preserve the compiled validation report")
			}
			if !valid && (len(env.Data.Findings) != 1 || env.Data.Findings[0].Code != "singbox.config_rejected" || env.Data.Findings[0].Path != "config" || !strings.Contains(env.Data.Findings[0].Message, "所选节点") || !strings.Contains(env.Data.Findings[0].Message, "拒绝")) {
				t.Fatal("wrong key must be a node official rejection finding")
			}
		} else if env.Error == nil || env.Error.Code != common.APIUnavailable || !strings.Contains(env.Error.Message, "未能") || !strings.Contains(env.Error.Message, "所选节点") || !reflect.DeepEqual(env.Data, ir.ValidationReport{}) {
			t.Fatal("unavailable is not a rejection or successful report")
		}
		observed := server.observed()
		if len(observed) != prior+1 {
			t.Fatal("expected one actual SSH command to selected target")
		}
		last := observed[prior]
		if fixedCommand == "" {
			fixedCommand = last.Command
			write("fixed-command.txt", []byte(fixedCommand))
		}
		if last.Command != fixedCommand || last.SHA256 != compiledSHA || last.Length != len(compiled.JSON) || last.Stdout != stdout || last.StderrBytes != 0 || last.Exit != exit {
			t.Fatalf("%s: target execution did not consume the exact native bytes and return expected safe marker/exit", name)
		}
		t.Logf("%s: actual SSH stdin SHA256=%x len=%d, exit=%d marker=%q stderr_bytes=%d", name, last.SHA256, last.Length, last.Exit, last.Stdout, last.StderrBytes)
		assertUnchanged()
	}
	validate("paired", 200, true, "xui-sing-box-check:passed\n", 0)
	keyFile := filepath.Join(root, keyPath)
	key, err := os.ReadFile(keyFile)
	must(err)
	wrongKey, err := os.ReadFile(filepath.Join(proofDir, "wrong.key"))
	must(err)
	must(os.WriteFile(keyFile, wrongKey, 0600))
	validate("wrong-key", 200, false, "xui-sing-box-check:rejected\n", 0)
	must(os.WriteFile(keyFile, key, 0600))
	binaryFile := filepath.Join(root, "opt/xui/cores/sing-box/1.14.4/sing-box")
	must(os.Rename(binaryFile, binaryFile+".original"))
	validate("missing-binary", 503, false, "", 2)
	must(os.WriteFile(binaryFile, []byte("not the fixed official program\n"), 0755))
	validate("wrong-digest", 503, false, "", 2)
	must(os.Rename(binaryFile+".original", binaryFile))
	validate("restored", 200, true, "xui-sing-box-check:passed\n", 0)
	server.close()
	status, report, apiErr := postDraftValidateThroughRouter(t, router, node.ID)
	if status != 503 || apiErr == nil || apiErr.Code != common.APIUnavailable || !strings.Contains(apiErr.Message, "所选节点") || !reflect.DeepEqual(report, ir.ValidationReport{}) {
		t.Fatal("disconnected SSH must return unavailable, not official rejection")
	}
	t.Logf("closed actual SSH target: HTTP %d %s (zero report)", status, apiErr.Message)
	status, push := request("POST", path+"/push", []byte(`{}`))
	if status != 503 || !bytes.Contains(push, []byte("sing-box 业务下发暂不可用")) {
		t.Fatal("original Push 503 changed")
	}
	assertUnchanged()
	t.Log("Draft/selected identity/trust/A/B unchanged, zero revision/Task; Push 503 retained")
}

// Adapt the existing aptUpdate production fixture's authenticated SSH
// session -> chroot execution. Observing channel stdin here is necessary to
// compare bytes independently; no command result is synthesized.
type targetCheckObservation struct {
	Command     string
	SHA256      [32]byte
	Length      int
	Stdout      string
	StderrBytes int
	Exit        int
}

type targetCheckSSH struct {
	listener net.Listener
	root     string
	command  string
	mu       sync.Mutex
	conns    map[net.Conn]bool
	execs    []targetCheckObservation
}

func startTargetCheckSSH(t *testing.T, root, command string) *targetCheckSSH {
	t.Helper()
	return startTargetCheckSSHWithPassword(t, root, command, targetCheckPassword)
}

func startTargetCheckSSHWithPassword(t *testing.T, root, command, password string) *targetCheckSSH {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, supplied []byte) (*ssh.Permissions, error) {
		if meta.User() == "root" && string(supplied) == password {
			return nil, nil
		}
		return nil, errors.New("fixture authentication rejected")
	}}
	cfg.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &targetCheckSSH{listener: listener, root: root, command: command, conns: make(map[net.Conn]bool)}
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
			go s.serve(conn, cfg)
		}
	}()
	return s
}

func (s *targetCheckSSH) close() {
	_ = s.listener.Close()
	s.mu.Lock()
	defer s.mu.Unlock()
	for conn := range s.conns {
		_ = conn.Close()
	}
}

func (s *targetCheckSSH) observed() []targetCheckObservation {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]targetCheckObservation(nil), s.execs...)
}

func (s *targetCheckSSH) serve(conn net.Conn, config *ssh.ServerConfig) {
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
		channel, requests, err := next.Accept()
		if err == nil {
			go s.session(channel, requests)
		}
	}
}

func (s *targetCheckSSH) session(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		var payload struct{ Command string }
		if request.Type != "exec" || ssh.Unmarshal(request.Payload, &payload) != nil {
			_ = request.Reply(false, nil)
			continue
		}
		// The local fixture accepts only the existing SSH test reads and the
		// independently recorded, frozen target operation, not arbitrary exec.
		switch payload.Command {
		case "true", "uname", "cat /etc/os-release", s.command:
		default:
			_ = request.Reply(false, nil)
			return
		}
		_ = request.Reply(true, nil)
		stdin, err := io.ReadAll(channel)
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		process := exec.CommandContext(ctx, "chroot", s.root, "/bin/sh", "-c", payload.Command)
		process.Env = []string{"PATH=/usr/bin:/bin", "LANG=C"}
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
		s.execs = append(s.execs, targetCheckObservation{payload.Command, sha256.Sum256(stdin), len(stdin), stdout.String(), stderr.Len(), status})
		s.mu.Unlock()
		_, _ = channel.Write(stdout.Bytes())
		_, _ = channel.Stderr().Write(stderr.Bytes())
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], uint32(status))
		_, _ = channel.SendRequest("exit-status", false, raw[:])
		return
	}
}
