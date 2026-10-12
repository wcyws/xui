//go:build linux

package app

import (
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
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	domainkernel "github.com/wcyws/xui/internal/controller/systemops"
	"github.com/wcyws/xui/internal/controller/tasks"
	domaintraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"golang.org/x/crypto/ssh"
)

// Opt-in preparation/control for the normal executable, real authenticated
// SSH, real Debian chroots and actual apt processes. No command result is
// synthesized: even optional polling executes the actual missing xnode.
func TestKernelInstallProductionFixture(t *testing.T) {
	root := os.Getenv("KERNEL_PRODUCTION_ROOT")
	if root == "" {
		t.Skip("use .local/kernel-install/run-production with external input and fresh root/key")
	}
	if os.Geteuid() != 0 {
		t.Fatal("Debian chroot requires root")
	}
	var input struct {
		NodeA   string                       `json:"node_a"`
		NodeB   string                       `json:"node_b"`
		Case    string                       `json:"case"`
		Package domainkernel.KernelSelection `json:"package"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "input.json"))
	if err != nil || json.Unmarshal(raw, &input) != nil || input.NodeA == "" || input.NodeB == "" || input.NodeA == input.NodeB {
		t.Fatal("external input required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
	defer cancel()
	cfg := ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: 5 * time.Second, SecretKeyFile: filepath.Join(root, "secret-key")}
	db, err := OpenControllerDB(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	codec, err := LoadControllerSecretCodec(cfg)
	if err != nil {
		t.Fatal(err)
	}
	c, err := BuildController(Dependencies{DB: db, SecretCodec: codec, SPA: http.NotFoundHandler(), HTTPServer: &buildControllerServer{}})
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(c)
	var servers []*kernelFixtureSSH
	for i, id := range []string{input.NodeA, input.NodeB} {
		server := kernelStartSSH(t, filepath.Join(root, []string{"a", "b"}[i]))
		servers = append(servers, server)
		credential, err := c.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{Name: "kernel-fixture-" + strconv.Itoa(i), Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("isolated-kernel-test-password")})
		if err != nil {
			t.Fatal(err)
		}
		host, portText, _ := net.SplitHostPort(server.listener.Addr().String())
		port, _ := strconv.Atoi(portText)
		_, err = c.nodeRepository.Create(ctx, domainnodes.Node{ID: id, Alias: input.Case + []string{" Alpha", " Beta"}[i], Host: host, SSHPort: port, CredentialID: credential.ID})
		if err != nil {
			t.Fatal(err)
		}
	}

	// Independent saved configuration, immutable revision, identity/binding,
	// Node A/global B and old Task are prepared through their real repositories.
	// The apt producer must leave every row and BLOB unchanged.
	tx := storecore.NewTransactor(db)
	clients := storeclients.NewRepository(db, tx)
	clientID := input.Case + "/preserved-client"
	if _, err := clients.Create(ctx, domainclients.GlobalClient{ID: clientID, Name: clientID, Email: "preserved@example.invalid", VLESSUUID: "a7a18bc5-bc2e-4da4-8279-8d43fab594c6", HY2Auth: "fixture-preserved-auth", XrayUserStatIdentity: clientID + "@stat.invalid"}); err != nil {
		t.Fatal(err)
	}
	policy := storetraffic.NewRepository(db)
	if _, err := policy.PutClientPolicy(ctx, domaintraffic.GlobalClientPolicy{ClientID: clientID, QuotaBytes: 123456, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	for _, id := range []string{input.NodeA, input.NodeB} {
		if _, err := clients.UpsertBinding(ctx, domainclients.NodeClientBinding{NodeID: id, ClientID: clientID, InboundIDs: []string{"draft-compile-inbound"}, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		if _, err := policy.PutNodeQuota(ctx, domaintraffic.NodeQuotaPolicy{NodeID: id, QuotaBytes: 765432, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
			t.Fatal(err)
		}
		draft, err := drafts.GetOrCreate(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		draft.Version++
		draft.Document = draftCompileDocument()
		if _, err := drafts.Save(ctx, draft); err != nil {
			t.Fatal(err)
		}
		if _, err := drafts.CreateRevision(ctx, domaindrafts.NodeRevision{RevisionID: id + "/preserved", Frozen: domaindrafts.FrozenCompilation{Draft: draft, Compiled: compiler.CompiledNode{NodeID: id, JSON: []byte(`{"fixture":"preserved compiled revision"}`)}}}); err != nil {
			t.Fatal(err)
		}

	}
	historyRepo := storetasks.NewRepository(db, tx)
	old, err := tasks.NewTaskCreator(historyRepo).CreateTask(ctx, "preserved.terminal", &input.NodeB, json.RawMessage(`{"preserved":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := historyRepo.UpdateStatus(ctx, old.ID, contracttask.StatusSuccess, "preserved", 0); err != nil {
		t.Fatal(err)
	}
	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(pushPort(t)))
	config := map[string]any{"database": map[string]any{"path": cfg.DatabasePath, "busy_timeout": "5s"}, "http": map[string]any{"enabled": true, "bind_address": "127.0.0.1", "port": mustFeedbackPort(t, address)}, "https": map[string]any{"enabled": false}, "secret_codec": map[string]any{"key_file": cfg.SecretKeyFile}}
	kernelWriteJSON(t, filepath.Join(root, "controller.json"), config)
	var child *exec.Cmd
	var childDone chan error
	start := func() {
		child = exec.Command(os.Getenv("KERNEL_PRODUCTION_BINARY"), "-config", filepath.Join(root, "controller.json"))
		child.Env = os.Environ()
		log, err := os.OpenFile(filepath.Join(root, "controller.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		child.Stdout = log
		child.Stderr = log
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		childDone = make(chan error, 1)
		go func() { childDone <- child.Wait(); log.Close() }()
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			r, e := http.Get("http://" + address + "/api/v1/tasks?limit=20")
			if e == nil {
				r.Body.Close()
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatal("normal Controller did not start")
	}
	stop := func() {
		if child == nil {
			return
		}
		_ = child.Process.Signal(syscall.SIGTERM)
		select {
		case err := <-childDone:
			if err != nil {
				t.Errorf("normal Controller exit: %v", err)
			}
		case <-time.After(12 * time.Second):
			t.Error("Controller shutdown timed out")
			_ = child.Process.Kill()
			<-childDone
		}
		child = nil
	}
	defer stop()
	start()
	kernelWriteJSON(t, filepath.Join(root, "ready.json"), map[string]any{"base": "http://" + address, "pid": child.Process.Pid, "input": input})
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	processed := map[int]bool{}
	for ctx.Err() == nil {
		var command struct {
			ID int    `json:"id"`
			Op string `json:"op"`
		}
		raw, e := os.ReadFile(filepath.Join(root, "command.json"))
		if e != nil || json.Unmarshal(raw, &command) != nil || processed[command.ID] {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		processed[command.ID] = true
		response := map[string]any{"id": command.ID, "op": command.Op}
		switch command.Op {
		case "restart":
			stop()
			start()
			response["pid"] = child.Process.Pid
		case "disconnect":
			servers[0].disconnect()
			response["disconnected"] = true
		case "seed":
			for _, status := range []contracttask.Status{contracttask.StatusQueued, contracttask.StatusRunning} {
				task, e := tasks.NewTaskCreator(repo).CreateTask(ctx, domainkernel.KernelInstallTaskKind, &input.NodeB, mustKernelPayload(t, input.NodeB, input.Package))
				if e != nil {
					t.Fatal(e)
				}
				if status == contracttask.StatusRunning {
					if _, e := repo.UpdateStatus(ctx, task.ID, status, "kernel_installing", 0); e != nil {
						t.Fatal(e)
					}
				}
				response[string(status)] = task.ID
			}
		case "ssh":
			for i, s := range servers {
				s.mu.Lock()
				copyExecs := append([]kernelFixtureExec(nil), s.execs...)
				s.mu.Unlock()
				response[[]string{"a", "b"}[i]] = copyExecs
			}
		case "finish":
			stop()
			kernelWriteJSON(t, filepath.Join(root, fmt.Sprintf("response-%d.json", command.ID)), response)
			return
		default:
			t.Fatalf("unknown fixture control %s", command.Op)
		}
		kernelWriteJSON(t, filepath.Join(root, fmt.Sprintf("response-%d.json", command.ID)), response)
	}
	t.Fatal(ctx.Err())
}
func kernelWriteJSON(t *testing.T, path string, value any) {
	t.Helper()
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
}

type kernelFixtureExec struct {
	Command string     `json:"command"`
	Start   time.Time  `json:"start"`
	Exit    *int       `json:"exit"`
	End     *time.Time `json:"end"`
}
type kernelFixtureSSH struct {
	listener net.Listener
	config   *ssh.ServerConfig
	root     string
	mu       sync.Mutex
	conns    map[net.Conn]bool
	execs    []kernelFixtureExec
}

func kernelStartSSH(t *testing.T, root string) *kernelFixtureSSH {
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if meta.User() == "root" && string(password) == "isolated-kernel-test-password" {
			return nil, nil
		}
		return nil, errors.New("authentication failed")
	}}
	cfg.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &kernelFixtureSSH{listener: listener, config: cfg, root: root, conns: map[net.Conn]bool{}}
	t.Cleanup(func() { listener.Close(); s.disconnect() })
	go func() {
		for {
			c, e := listener.Accept()
			if e != nil {
				return
			}
			s.mu.Lock()
			s.conns[c] = true
			s.mu.Unlock()
			go s.serve(c)
		}
	}()
	return s
}
func (s *kernelFixtureSSH) disconnect() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		c.Close()
	}
}
func (s *kernelFixtureSSH) serve(conn net.Conn) {
	defer conn.Close()
	defer func() { s.mu.Lock(); delete(s.conns, conn); s.mu.Unlock() }()
	_, channels, reqs, err := ssh.NewServerConn(conn, s.config)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for next := range channels {
		if next.ChannelType() != "session" {
			next.Reject(ssh.UnknownChannelType, "session only")
			continue
		}
		channel, requests, e := next.Accept()
		if e != nil {
			return
		}
		go s.session(channel, requests)
	}
}
func (s *kernelFixtureSSH) session(channel ssh.Channel, reqs <-chan *ssh.Request) {
	defer channel.Close()
	for request := range reqs {
		if request.Type != "exec" {
			request.Reply(false, nil)
			continue
		}
		var payload struct{ Command string }
		if ssh.Unmarshal(request.Payload, &payload) != nil {
			request.Reply(false, nil)
			return
		}
		request.Reply(true, nil)
		s.mu.Lock()
		index := len(s.execs)
		s.execs = append(s.execs, kernelFixtureExec{Command: payload.Command, Start: time.Now().UTC()})
		s.mu.Unlock()
		process := exec.Command("chroot", s.root, "/bin/sh", "-c", payload.Command)
		process.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		process.Stdin = channel
		stdout, _ := os.OpenFile(filepath.Join(s.root, fmt.Sprintf("ssh-%d-stdout.log", index)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		stderr, _ := os.OpenFile(filepath.Join(s.root, fmt.Sprintf("ssh-%d-stderr.log", index)), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		process.Stdout = io.MultiWriter(stdout, channel)
		process.Stderr = io.MultiWriter(stderr, channel.Stderr())
		if err := process.Start(); err != nil {
			return
		}
		done := make(chan struct{})
		go func() {
			for range reqs {
			}
			select {
			case <-done:
				return
			default:
				_ = syscall.Kill(-process.Process.Pid, syscall.SIGKILL)
			}
		}()
		err := process.Wait()
		close(done)
		stdout.Close()
		stderr.Close()
		status := 0
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				status = exit.ExitCode()
			} else {
				status = 127
			}
		}
		now := time.Now().UTC()
		s.mu.Lock()
		s.execs[index].Exit = &status
		s.execs[index].End = &now
		s.mu.Unlock()
		var raw [4]byte
		binary.BigEndian.PutUint32(raw[:], uint32(status))
		channel.SendRequest("exit-status", false, raw[:])
		return
	}
}

func mustKernelPayload(t *testing.T, node string, p domainkernel.KernelSelection) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(domainkernel.KernelInstallResult{NodeID: node, Package: p, Outcome: "queued"})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestKernelInstallRecoveryPreservesRecordedFacts(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer closeControllerConnectionManager(c)
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	ctx := context.Background()
	node := "preserved exact / node"
	p := domainkernel.KernelSelection{Name: "linux-image-6.12.107+deb13-cloud-amd64", Version: "6.12.107-1", Architecture: "amd64"}
	zero := 0
	for _, code := range []*int{nil, &zero} {
		result := domainkernel.KernelInstallResult{NodeID: node, Package: p, Outcome: "queued", ExitCode: code}
		if code != nil {
			result.Installed = &domainkernel.InstalledKernel{KernelSelection: p, Status: "installed"}
		}
		raw, _ := json.Marshal(result)
		task, err := tasks.NewTaskCreator(repo).CreateTask(ctx, domainkernel.KernelInstallTaskKind, &node, raw)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = repo.UpdateStatus(ctx, task.ID, contracttask.StatusRunning, "kernel_installing", 0); err != nil {
			t.Fatal(err)
		}
		if err = c.kernelInstall.RecoverInterrupted(ctx); err != nil {
			t.Fatal(err)
		}
		latest, err := repo.Get(ctx, task.ID)
		if err != nil {
			t.Fatal(err)
		}
		var actual domainkernel.KernelInstallResult
		if err = json.Unmarshal(latest.Payload, &actual); err != nil {
			t.Fatal(err)
		}
		expected := result
		expected.Outcome = "unknown"
		expected.ErrorCode = "kernel.process_interrupted"
		want, _ := json.Marshal(expected)
		if latest.Status != contracttask.StatusFailed || string(latest.Payload) != string(want) {
			t.Fatal(latest, string(want))
		}
		if err = c.kernelInstall.RecoverInterrupted(ctx); err != nil {
			t.Fatal(err)
		}
		same, _ := repo.Get(ctx, task.ID)
		if string(same.Payload) != string(latest.Payload) || same.UpdatedAt != latest.UpdatedAt {
			t.Fatal("terminal changed")
		}
	}
}

type kernelEvidenceRunner struct {
	mode  string
	calls int
}

func (r *kernelEvidenceRunner) ListAvailableKernels(context.Context, string) ([]domainkernel.KernelPackage, error) {
	if r.mode == "prepare" {
		return []domainkernel.KernelPackage{}, nil
	}
	return []domainkernel.KernelPackage{{Name: "linux-image-6.12.107+deb13-cloud-amd64", Version: "6.12.107-1", Architecture: "amd64"}}, nil
}
func (r *kernelEvidenceRunner) Run(_ context.Context, _ string, cmd string, _ []byte) (sshtransport.CommandResult, error) {
	if cmd == "dpkg --print-architecture" {
		return sshtransport.CommandResult{Stdout: []byte("amd64\n")}, nil
	}
	// A true apt exit 0 is insufficient when the observed version differs.
	return sshtransport.CommandResult{Stdout: []byte("linux-image-6.12.107+deb13-cloud-amd64\t6.12.94-1\tamd64\tinstalled\n")}, nil
}
func (r *kernelEvidenceRunner) RunStream(_ context.Context, _ string, cmd string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.calls++
	if r.mode == "no-exit" {
		return sshtransport.CommandResult{}, &ssh.ExitMissingError{}
	}
	if r.mode == "feedback" {
		return sshtransport.CommandResult{}, sink(sshtransport.StreamStdout, []byte("remote output\n"))
	}
	return sshtransport.CommandResult{ExitCode: 0}, nil
}
func TestKernelInstallExecutionEvidence(t *testing.T) {
	for _, mode := range []string{"prepare", "unconfirmed", "no-exit", "feedback"} {
		t.Run(mode, func(t *testing.T) {
			deps, db, _, _, _ := buildControllerTestDependencies(t)
			c, err := BuildController(deps)
			if err != nil {
				t.Fatal(err)
			}
			defer closeControllerConnectionManager(c)
			ctx := context.Background()
			cred, err := c.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{Name: "kernel-evidence", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("fixture-only")})
			if err != nil {
				t.Fatal(err)
			}
			node := "evidence exact / node"
			if _, err = c.nodeRepository.Create(ctx, domainnodes.Node{ID: node, Alias: node, Host: "127.0.0.1", SSHPort: 22, CredentialID: cred.ID}); err != nil {
				t.Fatal(err)
			}
			repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
			registry := tasks.NewHandlerRegistry()
			dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(repo, registry))
			runner := &kernelEvidenceRunner{mode: mode}
			service := domainkernel.NewKernelInstallService(c.nodeRepository, runner, runner, runner, tasks.NewTaskCreator(repo), repo, dispatcher)
			if err = registry.RegisterHandler(domainkernel.KernelInstallTaskKind, service.HandleTask); err != nil {
				t.Fatal(err)
			}
			if mode == "feedback" {
				if _, err = db.Exec(`CREATE TRIGGER kernel_feedback_failure AFTER INSERT ON task_logs WHEN NEW.stream='stdout' BEGIN SELECT RAISE(ABORT,'actual SQLite append failure'); END`); err != nil {
					t.Fatal(err)
				}
			}
			dispatcher.Start(ctx)
			defer dispatcher.Shutdown()
			p := domainkernel.KernelSelection{Name: "linux-image-6.12.107+deb13-cloud-amd64", Version: "6.12.107-1", Architecture: "amd64"}
			task, err := service.InstallKernel(ctx, node, p)
			if err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(time.Second)
			var latest contracttask.Task
			for time.Now().Before(deadline) {
				latest, err = repo.Get(ctx, task.ID)
				if err != nil {
					t.Fatal(err)
				}
				if latest.Status == contracttask.StatusFailed {
					break
				}
				time.Sleep(time.Millisecond)
			}
			var actual domainkernel.KernelInstallResult
			if err = json.Unmarshal(latest.Payload, &actual); err != nil {
				t.Fatal(err)
			}
			if latest.Status != contracttask.StatusFailed || latest.Progress != 0 || actual.Package != p || actual.NodeID != node {
				t.Fatal(latest, actual)
			}
			switch mode {
			case "prepare":
				if runner.calls != 0 || actual.Outcome != "failed" || actual.ExitCode != nil {
					t.Fatal(actual, runner.calls)
				}
			case "unconfirmed":
				if runner.calls != 1 || actual.Outcome != "unknown" || actual.ExitCode == nil || *actual.ExitCode != 0 || actual.Installed == nil || actual.Installed.Version != "6.12.94-1" {
					t.Fatal(actual, runner.calls)
				}
			case "no-exit", "feedback":
				if runner.calls != 1 || actual.Outcome != "unknown" || actual.ExitCode != nil || actual.Installed != nil {
					t.Fatal(actual, runner.calls)
				}
			}
			if mode == "feedback" {
				logs, err := repo.ListLogs(ctx, task.ID, 0)
				if err != nil {
					t.Fatal(err)
				}
				for _, log := range logs {
					if log.Stream == contracttask.StreamStdout {
						t.Fatal("failed SQL append escaped")
					}
				}
			}
		})
	}
}
