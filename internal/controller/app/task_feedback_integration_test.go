//go:build linux

package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/deployment"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/agent"
	"github.com/wcyws/xui/internal/node/install"
	"golang.org/x/crypto/ssh"
)

type feedbackProductionInput struct {
	Case       string `json:"case"`
	NodeA      string `json:"node_a"`
	NodeB      string `json:"node_b"`
	Client     string `json:"client"`
	Marker     string `json:"marker"`
	LegacyTask string `json:"legacy_task"`
	After      int64  `json:"after"`
}

// This opt-in fixture prepares private real Nodes and runs the normal, built
// cmd executable. HTTP/SPA, polling, Task dispatch and all persistence belong
// to that child process. Its file controls are test-only and outside the API.
// It reuses the accepted SSH/SFTP/private CLI chroot and system-manager fixture;
// both Agents and the pinned official Core are actual production code.
func TestTaskFeedbackProductionFixture(t *testing.T) {
	root := os.Getenv("TASK_FEEDBACK_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("run .local/task-feedback/run-production with external input/root/key")
	}
	if os.Geteuid() != 0 {
		t.Fatal("private CLI chroot requires root")
	}
	root, err := filepath.Abs(root)
	if err != nil || len(filepath.Join(root, "a/s")) >= 104 {
		t.Fatal("fixture root must fit the real Unix socket path")
	}
	var input feedbackProductionInput
	raw, err := os.ReadFile(os.Getenv("TASK_FEEDBACK_PRODUCTION_INPUT"))
	if err != nil || json.Unmarshal(raw, &input) != nil || input.NodeA == "" || input.NodeB == "" || input.NodeA == input.NodeB || input.Client == "" || input.Marker == "" || input.LegacyTask == "" {
		t.Fatal("external production input is required")
	}
	coreBinary := os.Getenv("XRAY_BINARY")
	version, err := exec.Command(coreBinary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatal("pinned official Core unavailable")
	}
	lock, err := os.OpenFile("/tmp/xui-1779-production.lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); _ = lock.Close() })
	const unit = "/etc/systemd/system/xray.service"
	if _, err := os.Lstat(unit); !os.IsNotExist(err) {
		t.Fatal("existing host xray.service preserved; fixture requires it initially absent")
	}
	t.Cleanup(func() { _ = os.Remove(unit) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cli, err := os.ReadFile(os.Getenv("TASK_FEEDBACK_XNODE_BINARY"))
	if err != nil {
		t.Fatal(err)
	}
	api := []string{fmt.Sprintf("127.0.0.1:%d", pushPort(t)), fmt.Sprintf("127.0.0.1:%d", pushPort(t))}
	nodeIDs := []string{input.NodeA, input.NodeB}
	nodeRoots := []string{filepath.Join(root, "a"), filepath.Join(root, "b")}
	active := []string{filepath.Join(nodeRoots[0], "var/lib/xui/active.json"), filepath.Join(nodeRoots[1], "var/lib/xui/active.json")}
	var remotes []*pushSSHServer
	for i, nodeRoot := range nodeRoots {
		for _, dir := range []string{"etc/xui/agent", "var/lib/xui", "usr/local/bin"} {
			pushWriteDir(t, filepath.Join(nodeRoot, dir))
		}
		pushWriteFile(t, filepath.Join(nodeRoot, "usr/local/bin/xnode"), cli)
		if err := os.Chmod(filepath.Join(nodeRoot, "usr/local/bin/xnode"), 0o700); err != nil {
			t.Fatal(err)
		}
		pushWriteFile(t, active[i], []byte(`{"outbounds":[{"protocol":"freedom","tag":"prepared-direct"}]}`))
		pushWriteFile(t, filepath.Join(nodeRoot, "etc/xui/agent/config.json"), []byte(fmt.Sprintf(`{"state_db_path":"/var/lib/xui/state.db","ipc_socket_path":"/s","core":{"type":"xray","api_address":%q}}`, api[i])))
		nodeDB := filepath.Join(nodeRoot, "var/lib/xui/state.db")
		initialized := install.NewBootstrapper().InitNode(install.InitNodeConfig{NodeID: nodeIDs[i], Root: nodeRoot, StateDBPath: nodeDB, AgentBinary: filepath.Join(nodeRoot, "usr/local/bin/xnode"), DryRun: true})
		if initialized.IsErr() {
			t.Fatal(initialized.Err())
		}
		agentCtx, stopAgent := context.WithCancel(ctx)
		agentDone := make(chan error, 1)
		socket := filepath.Join(nodeRoot, "s")
		go func() {
			agentDone <- agent.RunAgent(agentCtx, agent.AgentConfig{TrafficInterval: time.Hour, StateDBPath: nodeDB, IPCSocketPath: socket, Core: agent.AgentCoreConfig{Type: "xray", APIAddress: api[i]}})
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
				t.Error("real Agent did not stop")
			}
		})
		pushWait(t, func() bool { _, err := os.Stat(socket); return err == nil })
		remote := pushStartSSH(t, nodeRoot)
		remotes = append(remotes, remote)
		t.Cleanup(remote.close)
	}
	pushServiceTools(t, root, coreBinary, active[0], api[0])
	pushWriteFile(t, filepath.Join(root, "hold-stop"), nil)
	dbPath := filepath.Join(root, "controller.db")
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatal("fresh DB required; existing data preserved")
	}
	cfg := ControllerConfig{DatabasePath: dbPath, DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: filepath.Join(root, "secret-key")}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dbPath, 0o644); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	encrypted := codec.Encode([]byte(pushSSHPassword))
	if encrypted.IsErr() {
		t.Fatal(encrypted.Err())
	}
	credentialID := input.Marker + "/ssh"
	if _, err := storecredentials.NewRepository(db, tx).Create(ctx, controllercredentials.SSHCredential{ID: credentialID, Name: input.Marker, Kind: controllercredentials.CredentialKindPassword, Username: "root", EncryptedSecret: encrypted.Value()}); err != nil {
		t.Fatal(err)
	}
	clients := storeclients.NewRepository(db, tx)
	if _, err := clients.Create(ctx, controllerclients.GlobalClient{ID: input.Client, Name: input.Client, Email: input.Client + "@display.invalid", VLESSUUID: feedbackUUID(t), HY2Auth: input.Marker + "/auth", XrayUserStatIdentity: input.Client + "@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: input.Client, QuotaBytes: 1000000000, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	for i, id := range nodeIDs {
		remote := remotes[i]
		host, portRaw, _ := net.SplitHostPort(remote.listener.Addr().String())
		port, _ := strconv.Atoi(portRaw)
		nodes := storenodes.NewRepository(db, tx)
		if _, err := nodes.Create(ctx, domainnodes.Node{ID: id, Alias: id, Host: host, SSHPort: port, CredentialID: credentialID}); err != nil {
			t.Fatal(err)
		}
		if _, err := nodes.SaveHostKey(ctx, domainnodes.HostKeyRecord{NodeID: id, Endpoint: remote.listener.Addr().String(), Algorithm: remote.hostKey.Type(), MarshaledPublicKey: remote.hostKey.Marshal(), Fingerprint: ssh.FingerprintSHA256(remote.hostKey)}); err != nil {
			t.Fatal(err)
		}
		if _, err := clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: id, ClientID: input.Client, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := policy.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: id, QuotaBytes: 1000000000, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
			t.Fatal(err)
		}
		drafts := storedrafts.NewRepository(db, tx)
		draft, err := drafts.GetOrCreate(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		draft.Version++
		draft.Document = draftCompileDocument()
		draft.Document.Core.APIAddress = api[i]
		draft.Document.Inbounds[0].Port = pushPort(t)
		draft.Document.Inbounds[0].Tag = input.Marker + "/" + id
		if i == 1 {
			// The real Core cannot bind an address absent from this host. This
			// fails the original Apply/start path, not a mocked receipt.
			draft.Document.Inbounds[0].Listen = "192.0.2.249"
		}
		if _, err := drafts.Save(ctx, draft); err != nil {
			t.Fatal(err)
		}
	}
	repository := storetasks.NewRepository(db, tx)
	createHistory := func(id, kind string) {
		if _, err := repository.Create(ctx, contracttask.Task{ID: id, Kind: kind, Payload: json.RawMessage(`{}`), Status: contracttask.StatusQueued}); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.UpdateStatus(ctx, id, contracttask.StatusSuccess, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	createHistory(input.LegacyTask, "feedback.no_logs.fixture")
	boundaryID := input.Marker + "/boundary"
	createHistory(boundaryID, "feedback.boundary.fixture")
	address := fmt.Sprintf("127.0.0.1:%d", pushPort(t))
	config := map[string]any{"database": map[string]any{"path": dbPath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": mustFeedbackPort(t, address)}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": cfg.SecretKeyFile}}
	configPath := filepath.Join(root, "controller.json")
	feedbackJSON(t, configPath, config)
	var process *exec.Cmd
	var done chan error
	processNumber := 0
	start := func() {
		processNumber++
		log, err := os.OpenFile(filepath.Join(root, fmt.Sprintf("controller-%d.log", processNumber)), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		process = exec.Command(os.Getenv("TASK_FEEDBACK_CONTROLLER_BINARY"), "-config", configPath)
		for _, value := range os.Environ() {
			if !strings.HasPrefix(value, "XUI_CONTROLLER_") {
				process.Env = append(process.Env, value)
			}
		}
		process.Stdout, process.Stderr = log, log
		if err := process.Start(); err != nil {
			t.Fatal(err)
		}
		done = make(chan error, 1)
		go func() { err := process.Wait(); _ = log.Close(); done <- err }()
		pushWait(t, func() bool {
			conn, err := net.DialTimeout("tcp", address, 30*time.Millisecond)
			if err == nil {
				_ = conn.Close()
			}
			return err == nil
		})
		feedbackJSON(t, filepath.Join(root, "process.json"), map[string]any{"pid": process.Process.Pid, "generation": processNumber})
	}
	stop := func() {
		if process == nil {
			return
		}
		_ = process.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("normal Controller shutdown: %v", err)
			}
		case <-time.After(7 * time.Second):
			_ = process.Process.Kill()
			t.Error("normal Controller did not collect active SSE and Task runtime")
		}
		process = nil
	}
	t.Cleanup(stop)
	start()
	feedbackJSON(t, filepath.Join(root, "ready.json"), map[string]any{"base": "http://" + address, "db": dbPath, "input": input, "boundary_task": boundaryID, "node_roots": nodeRoots, "core_binary": coreBinary, "normal_binary": os.Getenv("TASK_FEEDBACK_CONTROLLER_BINARY"), "isolation": "real SSH/SFTP/CLI/UDS/Agent/official Core; private CLI chroot; isolated systemctl/busctl; no host daemon"})
	for {
		select {
		case <-ctx.Done():
			t.Fatal("production material control timed out")
		case <-time.After(25 * time.Millisecond):
		}
		raw, err := os.ReadFile(filepath.Join(root, "command.json"))
		if os.IsNotExist(err) {
			continue
		}
		var command struct {
			ID int    `json:"id"`
			Op string `json:"op"`
		}
		if err != nil || json.Unmarshal(raw, &command) != nil {
			t.Fatal("invalid fixture command")
		}
		if err := os.Remove(filepath.Join(root, "command.json")); err != nil {
			t.Fatal(err)
		}
		result := map[string]any{"op": command.Op}
		switch command.Op {
		case "release":
			if err := os.Remove(filepath.Join(root, "hold-stop")); err != nil {
				t.Fatal(err)
			}
		case "use-node-b":
			if output, err := exec.Command(filepath.Join(root, "systemctl"), "stop", "xray.service").CombinedOutput(); err != nil {
				t.Fatalf("stop A Core: %v %s", err, output)
			}
			feedbackJSON(t, filepath.Join(root, "loaded.json"), []string{"/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--", coreBinary, "run", "-config", active[1]})
			t.Setenv("XUI_PUSH_API", api[1])
		case "ssh-records":
			for i, remote := range remotes {
				remote.mu.Lock()
				result[nodeIDs[i]] = map[string]any{"applies": remote.applies, "snapshots": remote.snapshots, "uploads": remote.uploads, "execs": append([]pushSSHExec(nil), remote.execs...)}
				remote.mu.Unlock()
			}
		case "boundary":
			feedback := controllertasks.NewFeedback(repository)
			for i := 1; i <= 1030; i++ {
				if _, err := feedback.AppendLog(ctx, boundaryID, contracttask.StreamSystem, contracttask.SourceRunner, fmt.Sprintf("%s boundary %d <script>literal</script> 中文", input.Marker, i)); err != nil {
					t.Fatal(err)
				}
			}
			for i := 0; i < 21; i++ {
				createHistory(fmt.Sprintf("%s/history/%d", input.Marker, i), "feedback.history.fixture")
			}
		case "rollback":
			if _, err := db.ExecContext(ctx, `CREATE TRIGGER feedback_abort AFTER INSERT ON task_logs WHEN NEW.task_id = `+feedbackSQLLiteral(boundaryID)+` AND NEW.sequence = 1031 BEGIN SELECT RAISE(ABORT, 'feedback actual after-insert abort'); END`); err != nil {
				t.Fatal(err)
			}
			sequence, appendErr := repository.AppendLog(ctx, contracttask.TaskLog{TaskID: boundaryID, Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: input.Marker + " rollback"})
			if appendErr == nil || sequence != 0 || !strings.Contains(fmt.Sprintf("%+v", appendErr), "append") {
				t.Fatalf("actual transaction failure: sequence=%d error=%v", sequence, appendErr)
			}
			result["failed_sequence"], result["observable_error"] = sequence, appendErr.Error()
			if _, err := db.ExecContext(ctx, `DROP TRIGGER feedback_abort`); err != nil {
				t.Fatal(err)
			}
			sequence, err := repository.AppendLog(ctx, contracttask.TaskLog{TaskID: boundaryID, Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: input.Marker + " rollback restored"})
			if err != nil || sequence != 1031 {
				t.Fatalf("rollback did not preserve next sequence: %d %v", sequence, err)
			}
			result["restored_sequence"] = sequence
		case "rename-logs":
			if _, err := db.ExecContext(ctx, `ALTER TABLE task_logs RENAME TO feedback_preserved_logs`); err != nil {
				t.Fatal(err)
			}
		case "restore-logs":
			if _, err := db.ExecContext(ctx, `ALTER TABLE feedback_preserved_logs RENAME TO task_logs`); err != nil {
				t.Fatal(err)
			}
		case "seed-interrupted":
			for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
				id := input.Marker + "/old-" + string(status)
				payload, _ := json.Marshal(deployment.PushResult{RevisionID: input.Marker + "/old-revision-" + string(status)})
				if _, err := repository.Create(ctx, contracttask.Task{ID: id, Kind: deployment.PushTaskKind, NodeID: &input.NodeA, Payload: payload, Status: contracttask.StatusQueued}); err != nil {
					t.Fatal(err)
				}
				if status == contracttask.StatusRunning {
					if _, err := repository.UpdateStatus(ctx, id, status, "apply", 0); err != nil {
						t.Fatal(err)
					}
				}
				if status == contracttask.StatusRunning {
					if _, err := repository.AppendLog(ctx, contracttask.TaskLog{TaskID: id, Stream: contracttask.StreamSystem, Source: contracttask.SourceRunner, Message: input.Marker + " old reader record"}); err != nil {
						t.Fatal(err)
					}
				}
			}
		case "restart":
			stop()
			start()
			result["pid"], result["generation"] = process.Process.Pid, processNumber
		case "finish":
			stop()
			feedbackJSON(t, filepath.Join(root, fmt.Sprintf("response-%d.json", command.ID)), result)
			return
		default:
			t.Fatalf("unknown fixture command %q", command.Op)
		}
		feedbackJSON(t, filepath.Join(root, fmt.Sprintf("response-%d.json", command.ID)), result)
	}
}

func feedbackUUID(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("/proc/sys/kernel/random/uuid")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(raw))
}

func feedbackJSON(t *testing.T, path string, value any) {
	t.Helper()
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".tmp", raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		t.Fatal(err)
	}
}

func feedbackSQLLiteral(value string) string { return "'" + strings.ReplaceAll(value, "'", "''") + "'" }

func mustFeedbackPort(t *testing.T, address string) int {
	t.Helper()
	_, raw, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(raw)
	if err != nil {
		t.Fatal(err)
	}
	return port
}
