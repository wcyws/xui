package bootstrap

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	stderrors "errors"
	nodeschema "github.com/wcyws/xui/migrations/controller/nodes"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"github.com/wcyws/xui/internal/node/install"
	"golang.org/x/crypto/ssh"
	_ "modernc.org/sqlite"
)

func TestEnvironmentProberProbeBootstrapEnvironmentExactCommandsAndNilStdin(t *testing.T) {
	runner := newRecordingRunner(successResponses("12", "x86_64", "run", "0"))
	prober := NewEnvironmentProber(runner)

	before := time.Now().UTC()
	report, err := prober.ProbeBootstrapEnvironment(context.Background(), "node-probe-exact")
	if err != nil {
		t.Fatalf("ProbeBootstrapEnvironment() error = %v", err)
	}
	if report.OS != "debian" || report.OSVersion != "12" || report.OSFamily != "debian" {
		t.Fatalf("distribution report = %#v", report)
	}
	if report.Kernel != "6.1.0-xui" || report.Arch != "amd64" || !report.IsRoot {
		t.Fatalf("host report = %#v", report)
	}
	wantSystemd := install.SystemdInfo{
		Available: true,
		Reason:    "/run/systemd/system exists",
		UnitDir:   "/etc/systemd/system",
	}
	if !reflect.DeepEqual(report.Systemd, wantSystemd) {
		t.Fatalf("systemd report = %#v, want %#v", report.Systemd, wantSystemd)
	}
	if !reflect.DeepEqual(report.Paths, install.Layout{}.Paths()) {
		t.Fatalf("paths = %#v, want production layout", report.Paths)
	}
	if report.DetectedAt.IsZero() || report.DetectedAt.Location() != time.UTC || report.DetectedAt.Before(before) {
		t.Fatalf("DetectedAt = %v, want current UTC", report.DetectedAt)
	}

	wantCommands := []string{osReleaseCommand, kernelCommand, archCommand, systemdCommand, uidCommand}
	if got := runner.commandList(); !reflect.DeepEqual(got, wantCommands) {
		t.Fatalf("commands = %#v, want %#v", got, wantCommands)
	}
	for index, call := range runner.callsSnapshot() {
		if call.stdin != nil {
			t.Fatalf("call %d stdin = %#v, want nil", index, call.stdin)
		}
		if call.nodeID != "node-probe-exact" {
			t.Fatalf("call %d node ID = %q, want node-probe-exact", index, call.nodeID)
		}
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentSupportsDebianVersionsAndKnownArchitectures(t *testing.T) {
	cases := []struct {
		name     string
		version  string
		rawArch  string
		wantArch string
	}{
		{name: "debian-12-amd64", version: "12", rawArch: "x86_64", wantArch: "amd64"},
		{name: "debian-13-arm64", version: "13", rawArch: "aarch64", wantArch: "arm64"},
		{name: "debian-12-arm", version: "12", rawArch: "armv7l", wantArch: "arm"},
		{name: "debian-13-386", version: "13", rawArch: "i686", wantArch: "386"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := newRecordingRunner(successResponses(tc.version, tc.rawArch, "none", "1000"))
			report, err := NewEnvironmentProber(runner).ProbeBootstrapEnvironment(context.Background(), tc.name)
			if err != nil {
				t.Fatalf("ProbeBootstrapEnvironment() error = %v", err)
			}
			if report.OSVersion != tc.version || report.Arch != tc.wantArch || report.IsRoot {
				t.Fatalf("report = %#v", report)
			}
			if !reflect.DeepEqual(runner.commandList(), []string{osReleaseCommand, kernelCommand, archCommand, systemdCommand, uidCommand}) {
				t.Fatalf("commands = %#v", runner.commandList())
			}
		})
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentUnsupportedReturnsFilledReport(t *testing.T) {
	cases := []struct {
		name     string
		os       string
		version  string
		rawArch  string
		wantArch string
	}{
		{name: "unsupported-os", os: "ubuntu", version: "24.04", rawArch: "x86_64", wantArch: "amd64"},
		{name: "unsupported-version", os: "debian", version: "11", rawArch: "x86_64", wantArch: "amd64"},
		{name: "unknown-architecture", os: "debian", version: "12", rawArch: "s390x", wantArch: "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := newRecordingRunner(successResponsesForOS(tc.os, tc.version, tc.rawArch, "path", "0"))
			report, err := NewEnvironmentProber(runner).ProbeBootstrapEnvironment(context.Background(), tc.name)
			assertEnvironmentError(t, err, CodeEnvironmentUnsupported, phaseSupport, tc.name)
			if report.OS != tc.os || report.OSVersion != tc.version || report.Kernel != "6.1.0-xui" || report.Arch != tc.wantArch || !report.Systemd.Available || !report.IsRoot {
				t.Fatalf("filled unsupported report = %#v", report)
			}
			if !reflect.DeepEqual(report.Paths, install.Layout{}.Paths()) || report.DetectedAt.IsZero() {
				t.Fatalf("filled unsupported report omitted derived fields = %#v", report)
			}
		})
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentMalformedOutputFailsSafely(t *testing.T) {
	cases := []struct {
		name          string
		responses     []runnerResponse
		wantPhase     string
		wantCalls     int
		forbiddenText []string
	}{
		{
			name:          "os-release",
			responses:     []runnerResponse{{stdout: []byte("ID=debian\nVERSION_ID=12\nmalformed-secret")}},
			wantPhase:     phaseOSRelease,
			wantCalls:     1,
			forbiddenText: []string{"malformed-secret"},
		},
		{
			name:          "kernel",
			responses:     append(successResponses("12", "x86_64", "run", "0")[:1], runnerResponse{stdout: []byte("kernel-secret release")}),
			wantPhase:     phaseKernel,
			wantCalls:     2,
			forbiddenText: []string{"kernel-secret"},
		},
		{
			name: "architecture",
			responses: []runnerResponse{
				newRunnerResponse("ID=debian\nVERSION_ID=12\n"),
				newRunnerResponse("6.1.0-xui\n"),
				newRunnerResponse("x86_64 extra-secret\n"),
			},
			wantPhase:     phaseArch,
			wantCalls:     3,
			forbiddenText: []string{"extra-secret"},
		},
		{
			name: "systemd",
			responses: []runnerResponse{
				newRunnerResponse("ID=debian\nVERSION_ID=12\n"),
				newRunnerResponse("6.1.0-xui\n"),
				newRunnerResponse("x86_64\n"),
				newRunnerResponse("systemd-secret\n"),
			},
			wantPhase:     phaseSystemd,
			wantCalls:     4,
			forbiddenText: []string{"systemd-secret"},
		},
		{
			name: "uid",
			responses: []runnerResponse{
				newRunnerResponse("ID=debian\nVERSION_ID=12\n"),
				newRunnerResponse("6.1.0-xui\n"),
				newRunnerResponse("x86_64\n"),
				newRunnerResponse("none\n"),
				newRunnerResponse("uid-secret value\n"),
			},
			wantPhase:     phaseUID,
			wantCalls:     5,
			forbiddenText: []string{"uid-secret"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &recordingRunner{responses: tc.responses}
			report, err := NewEnvironmentProber(runner).ProbeBootstrapEnvironment(context.Background(), tc.name)
			if !reflect.DeepEqual(report, install.EnvironmentReport{}) {
				t.Fatalf("report = %#v, want zero report", report)
			}
			assertEnvironmentError(t, err, CodeEnvironmentProbeFailed, tc.wantPhase, tc.name)
			for _, forbidden := range tc.forbiddenText {
				if strings.Contains(err.Error(), forbidden) {
					t.Fatalf("error leaked malformed output %q: %v", forbidden, err)
				}
			}
			if got := len(runner.callsSnapshot()); got != tc.wantCalls {
				t.Fatalf("calls = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentRunFailurePreservesCauseSafely(t *testing.T) {
	cause := stderrors.New("remote stdout-secret stderr-secret credential-secret " + systemdCommand)
	runner := &recordingRunner{responses: []runnerResponse{{
		result: sshtransport.CommandResult{
			Stdout: []byte("stdout-secret"),
			Stderr: []byte("stderr-secret"),
		},
		err: cause,
	}}}

	report, err := NewEnvironmentProber(runner).ProbeBootstrapEnvironment(context.Background(), "node-run-failure")
	if !reflect.DeepEqual(report, install.EnvironmentReport{}) {
		t.Fatalf("report = %#v, want zero report", report)
	}
	assertEnvironmentError(t, err, CodeEnvironmentProbeFailed, phaseOSRelease, "node-run-failure")
	if !stderrors.Is(err, cause) {
		t.Fatalf("probe error = %v, want preserved cause", err)
	}
	for _, forbidden := range []string{"stdout-secret", "stderr-secret", "credential-secret", systemdCommand} {
		if strings.Contains(err.Error(), forbidden) {
			t.Fatalf("probe error leaked %q: %v", forbidden, err)
		}
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentCancellationStopsLaterCommands(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	runner := newRecordingRunner(successResponses("12", "x86_64", "run", "0"))
	runner.afterRun = func(index int) {
		if index == 0 {
			cancel()
		}
	}

	report, err := NewEnvironmentProber(runner).ProbeBootstrapEnvironment(ctx, "node-canceled")
	if err != ctx.Err() || err != context.Canceled {
		t.Fatalf("error = %v, want unchanged context.Canceled", err)
	}
	if !reflect.DeepEqual(report, install.EnvironmentReport{}) {
		t.Fatalf("report = %#v, want zero report", report)
	}
	if got := len(runner.callsSnapshot()); got != 1 {
		t.Fatalf("calls after cancellation = %d, want 1", got)
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentDeadlineStopsBeforeRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), -time.Second)
	defer cancel()
	runner := newRecordingRunner(successResponses("12", "x86_64", "run", "0"))

	report, err := NewEnvironmentProber(runner).ProbeBootstrapEnvironment(ctx, "node-deadline")
	if err != ctx.Err() || err != context.DeadlineExceeded {
		t.Fatalf("error = %v, want unchanged context.DeadlineExceeded", err)
	}
	if !reflect.DeepEqual(report, install.EnvironmentReport{}) || len(runner.callsSnapshot()) != 0 {
		t.Fatalf("deadline report/calls = %#v/%d, want zero/0", report, len(runner.callsSnapshot()))
	}
}

func TestEnvironmentProberProbeBootstrapEnvironmentUsesPersistedConnectionManagerAndOnlyReadCommands(t *testing.T) {
	server := startIntegrationSSHServer(t)
	db, manager := newIntegrationManager(t, server, "node-probe-integration")

	report, err := NewEnvironmentProber(manager).ProbeBootstrapEnvironment(context.Background(), "node-probe-integration")
	if err != nil {
		t.Fatalf("ProbeBootstrapEnvironment() error = %v", err)
	}
	if report.OS != "debian" || report.OSVersion != "12" || report.OSFamily != "debian" || report.Kernel != "6.1.0-xui" || report.Arch != "amd64" || !report.IsRoot {
		t.Fatalf("integration report = %#v", report)
	}
	wantSystemd := install.SystemdInfo{
		Available: true,
		Reason:    "/run/systemd/system exists",
		UnitDir:   "/etc/systemd/system",
	}
	if !reflect.DeepEqual(report.Systemd, wantSystemd) || !reflect.DeepEqual(report.Paths, install.Layout{}.Paths()) {
		t.Fatalf("integration derived report = %#v", report)
	}

	wantCommands := []string{osReleaseCommand, kernelCommand, archCommand, systemdCommand, uidCommand}
	if got := server.commandsSnapshot(); !reflect.DeepEqual(got, wantCommands) {
		t.Fatalf("remote commands = %#v, want %#v", got, wantCommands)
	}
	if got := server.execs.Load(); got != int32(len(wantCommands)) {
		t.Fatalf("remote sessions = %d, want %d", got, len(wantCommands))
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes = %d, want pooled single connection", got)
	}
	if got := server.remoteWrites.Load(); got != 0 {
		t.Fatalf("remote writes = %d, want 0", got)
	}
	var hostKeyRows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_ssh_host_keys WHERE node_id = ?`, "node-probe-integration").Scan(&hostKeyRows); err != nil {
		t.Fatalf("host-key query error = %v", err)
	}
	if hostKeyRows != 1 {
		t.Fatalf("host-key rows = %d, want one first connection trust record", hostKeyRows)
	}
}

func assertEnvironmentError(t *testing.T, err error, wantCode domainerrors.Code, wantPhase, nodeID string) *domainerrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %s", wantCode)
	}
	var domainErr *domainerrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain error code = %s, want %s", domainErr.Code, wantCode)
	}
	wantContext := []domainerrors.KeyValue{
		{Key: "event", Value: eventEnvironmentProbe},
		{Key: "phase", Value: wantPhase},
		{Key: "node_id", Value: nodeID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain error context = %#v, want %#v", domainErr.Context, wantContext)
	}
	return domainErr
}

type runnerResponse struct {
	stdout []byte
	result sshtransport.CommandResult
	err    error
}

func newRunnerResponse(stdout string) runnerResponse {
	return runnerResponse{stdout: []byte(stdout)}
}

func successResponses(version, rawArch, systemd, uid string) []runnerResponse {
	return successResponsesForOS("debian", version, rawArch, systemd, uid)
}

func successResponsesForOS(osID, version, rawArch, systemd, uid string) []runnerResponse {
	return []runnerResponse{
		newRunnerResponse("ID=" + osID + "\nVERSION_ID=\"" + version + "\"\nID_LIKE=debian\n"),
		newRunnerResponse("6.1.0-xui\n"),
		newRunnerResponse(rawArch + "\n"),
		newRunnerResponse(systemd + "\n"),
		newRunnerResponse(uid + "\n"),
	}
}

type recordedCall struct {
	nodeID  string
	command string
	stdin   []byte
}

type recordingRunner struct {
	mu        sync.Mutex
	responses []runnerResponse
	calls     []recordedCall
	afterRun  func(int)
}

func newRecordingRunner(responses []runnerResponse) *recordingRunner {
	return &recordingRunner{responses: responses}
}

func (r *recordingRunner) Run(_ context.Context, nodeID, command string, stdin []byte) (sshtransport.CommandResult, error) {
	r.mu.Lock()
	index := len(r.calls)
	r.calls = append(r.calls, recordedCall{nodeID: nodeID, command: command, stdin: stdin})
	response := r.responses[index]
	afterRun := r.afterRun
	r.mu.Unlock()
	if afterRun != nil {
		afterRun(index)
	}
	result := response.result
	if result.Stdout == nil && response.stdout != nil {
		result.Stdout = append([]byte(nil), response.stdout...)
	}
	return result, response.err
}

func (r *recordingRunner) callsSnapshot() []recordedCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recordedCall(nil), r.calls...)
}

func (r *recordingRunner) commandList() []string {
	calls := r.callsSnapshot()
	commands := make([]string, len(calls))
	for index := range calls {
		commands[index] = calls[index].command
	}
	return commands
}

type integrationSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	sessionGroup sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn

	handshakes   atomic.Int32
	execs        atomic.Int32
	remoteWrites atomic.Int32

	dataMu    sync.Mutex
	commands  []string
	closeOnce sync.Once
}

const (
	integrationUser     = "probe-user"
	integrationPassword = "probe-password"
)

func startIntegrationSSHServer(t *testing.T) *integrationSSHServer {
	t.Helper()
	signer, err := ssh.NewSignerFromKey(integrationPrivateKey(0x71))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != integrationUser || !bytes.Equal(password, []byte(integrationPassword)) {
				return nil, stderrors.New("integration SSH authentication rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &integrationSSHServer{listener: listener, config: config}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *integrationSSHServer) accept() {
	defer s.acceptGroup.Done()
	for {
		raw, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.connectionMu.Lock()
		s.rawConns = append(s.rawConns, raw)
		s.connectionMu.Unlock()
		s.connGroup.Add(1)
		go s.handleConnection(raw)
	}
}

func (s *integrationSSHServer) handleConnection(raw net.Conn) {
	defer s.connGroup.Done()
	defer raw.Close()
	serverConn, channels, requests, err := ssh.NewServerConn(raw, s.config)
	if err != nil {
		return
	}
	s.connectionMu.Lock()
	s.serverConns = append(s.serverConns, serverConn)
	s.connectionMu.Unlock()
	s.handshakes.Add(1)
	go func() {
		for request := range requests {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
		}
	}()
	for newChannel := range channels {
		if newChannel.ChannelType() != "session" {
			_ = newChannel.Reject(ssh.UnknownChannelType, "integration server supports sessions only")
			continue
		}
		channel, sessionRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		s.sessionGroup.Add(1)
		s.execs.Add(1)
		go func() {
			defer s.sessionGroup.Done()
			s.handleSession(channel, sessionRequests)
		}()
	}
}

func (s *integrationSSHServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type != "exec" {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
			continue
		}
		var message struct{ Command string }
		if err := ssh.Unmarshal(request.Payload, &message); err != nil {
			_ = request.Reply(false, nil)
			return
		}
		s.recordCommand(message.Command)
		if !request.WantReply || request.Reply(true, nil) != nil {
			return
		}
		_, _ = io.ReadAll(channel)
		s.executeCommand(channel, message.Command)
		return
	}
}

func (s *integrationSSHServer) executeCommand(channel ssh.Channel, command string) {
	var stdout string
	switch command {
	case osReleaseCommand:
		stdout = "ID=debian\nVERSION_ID=12\nID_LIKE=debian\n"
	case kernelCommand:
		stdout = "6.1.0-xui\n"
	case archCommand:
		stdout = "x86_64\n"
	case systemdCommand:
		stdout = "run\n"
	case uidCommand:
		stdout = "0\n"
	default:
		s.remoteWrites.Add(1)
		_, _ = channel.Stderr().Write([]byte("unexpected remote command"))
		s.sendExitStatus(channel, 1)
		return
	}
	_, _ = channel.Write([]byte(stdout))
	s.sendExitStatus(channel, 0)
}

func (s *integrationSSHServer) sendExitStatus(channel ssh.Channel, code uint32) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, code)
	_, _ = channel.SendRequest("exit-status", false, payload)
}

func (s *integrationSSHServer) recordCommand(command string) {
	s.dataMu.Lock()
	s.commands = append(s.commands, command)
	s.dataMu.Unlock()
}

func (s *integrationSSHServer) commandsSnapshot() []string {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *integrationSSHServer) close() {
	s.closeOnce.Do(func() {
		_ = s.listener.Close()
		s.acceptGroup.Wait()

		s.connectionMu.Lock()
		rawConns := append([]net.Conn(nil), s.rawConns...)
		serverConns := append([]*ssh.ServerConn(nil), s.serverConns...)
		s.connectionMu.Unlock()
		for _, connection := range serverConns {
			_ = connection.Close()
		}
		for _, connection := range rawConns {
			_ = connection.Close()
		}
		s.connGroup.Wait()
		s.sessionGroup.Wait()
	})
}

func newIntegrationManager(t *testing.T, server *integrationSSHServer, nodeID string) (*sql.DB, *sshtransport.ConnectionManager) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "probe.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(1000)")
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`
CREATE TABLE ssh_credentials (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    kind TEXT NOT NULL,
    username TEXT NOT NULL,
    encrypted_secret BLOB NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE nodes (
    id TEXT PRIMARY KEY,
    alias TEXT NOT NULL,
    host TEXT NOT NULL,
    ssh_port INTEGER NOT NULL,
    credential_id TEXT NOT NULL REFERENCES ssh_credentials(id),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE node_ssh_host_keys (
    node_id TEXT PRIMARY KEY REFERENCES nodes(id),
    algorithm TEXT NOT NULL,
    public_key BLOB NOT NULL,
    fingerprint TEXT NOT NULL,
    first_seen_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);` + nodeschema.AddNodeSSHTrustSQL + ";" + nodeschema.RemoveRegistrationSQL); err != nil {
		t.Fatalf("create integration schema error = %v", err)
	}
	host, port := integrationServerEndpoint(t, server)
	credentialID := nodeID + "-credential"
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x41}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	codec := codecResult.Value()
	encryptedResult := codec.Encode([]byte(integrationPassword))
	if encryptedResult.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encryptedResult.Err())
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := db.Exec(
		`INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		credentialID,
		credentialID,
		string(controllercredentials.CredentialKindPassword),
		integrationUser,
		encryptedResult.Value(),
		now,
		now,
	); err != nil {
		t.Fatalf("insert integration credential error = %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		nodeID,
		nodeID,
		host,
		port,
		credentialID,
		now,
		now,
	); err != nil {
		t.Fatalf("insert integration node error = %v", err)
	}
	manager := sshtransport.NewConnectionManager(
		storenodes.NewRepository(db, nil),
		controllercredentials.NewAuthResolver(storecredentials.NewRepository(db, nil), codec),
		controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db))),
		time.Second,
	)
	t.Cleanup(func() { _ = manager.Close() })
	return db, manager
}

func integrationServerEndpoint(t *testing.T, server *integrationSSHServer) (string, int) {
	t.Helper()
	host, portText, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		t.Fatalf("SplitHostPort() error = %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("Atoi() error = %v", err)
	}
	return host, port
}

func integrationPrivateKey(seed byte) ed25519.PrivateKey {
	seedBytes := make([]byte, ed25519.SeedSize)
	for index := range seedBytes {
		seedBytes[index] = seed + byte(index)
	}
	return ed25519.NewKeyFromSeed(seedBytes)
}
