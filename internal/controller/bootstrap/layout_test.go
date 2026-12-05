package bootstrap

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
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

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"golang.org/x/crypto/ssh"
	_ "modernc.org/sqlite"
)

func TestLayoutInstallerInstallNodeLayoutUsesExactCommandNodeAndSink(t *testing.T) {
	var eventsMu sync.Mutex
	var events []layoutStreamEvent
	sink := func(stream sshtransport.Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, layoutStreamEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return nil
	}

	runner := &layoutRunStreamStub{
		responses: []layoutRunStreamResponse{{}, {}},
		onRun: func(sink sshtransport.StreamSink) {
			if err := sink(sshtransport.StreamStdout, []byte("stdout")); err != nil {
				t.Fatalf("stdout sink error = %v", err)
			}
			if err := sink(sshtransport.StreamStderr, []byte("stderr")); err != nil {
				t.Fatalf("stderr sink error = %v", err)
			}
		},
	}
	installer := NewLayoutInstaller(runner)
	ctx := context.Background()
	plan := InstallNodeLayoutPlan{NodeID: "node-layout-exact"}

	for run := 0; run < 2; run++ {
		if err := installer.InstallNodeLayout(ctx, plan, sink); err != nil {
			t.Fatalf("InstallNodeLayout() run %d error = %v", run+1, err)
		}
	}

	calls := runner.callsSnapshot()
	if len(calls) != 2 {
		t.Fatalf("RunStream calls = %d, want 2", len(calls))
	}
	wantSinkPointer := reflect.ValueOf(sink).Pointer()
	for index, call := range calls {
		if call.ctx != ctx {
			t.Errorf("call %d context was not passed unchanged", index)
		}
		if call.nodeID != plan.NodeID {
			t.Errorf("call %d node ID = %q, want %q", index, call.nodeID, plan.NodeID)
		}
		if call.command != layoutCommand {
			t.Errorf("call %d command = %q, want %q", index, call.command, layoutCommand)
		}
		if call.sink == nil || reflect.ValueOf(call.sink).Pointer() != wantSinkPointer {
			t.Errorf("call %d sink was not passed unchanged", index)
		}
	}
	for _, forbidden := range []string{"/etc/systemd/system", "/opt/xnode", "/var/lib/xnode", "/etc/xnode"} {
		if strings.Contains(layoutCommand, forbidden) {
			t.Fatalf("layout command contains forbidden path %q: %s", forbidden, layoutCommand)
		}
	}

	eventsMu.Lock()
	gotEvents := append([]layoutStreamEvent(nil), events...)
	eventsMu.Unlock()
	wantEvents := []layoutStreamEvent{
		{stream: sshtransport.StreamStdout, data: []byte("stdout")},
		{stream: sshtransport.StreamStderr, data: []byte("stderr")},
		{stream: sshtransport.StreamStdout, data: []byte("stdout")},
		{stream: sshtransport.StreamStderr, data: []byte("stderr")},
	}
	if !reflect.DeepEqual(gotEvents, wantEvents) {
		t.Fatalf("typed sink events = %#v, want %#v", gotEvents, wantEvents)
	}
}

func TestLayoutInstallerInstallNodeLayoutPreservesRunStreamCausesSafely(t *testing.T) {
	cases := []struct {
		name   string
		result sshtransport.CommandResult
	}{
		{name: "provider", result: sshtransport.CommandResult{}},
		{name: "sink", result: sshtransport.CommandResult{}},
		{name: "non-zero", result: sshtransport.CommandResult{ExitCode: 23}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cause := &layoutTestCause{message: tc.name + " secret cause"}
			runner := &layoutRunStreamStub{
				responses: []layoutRunStreamResponse{{result: tc.result, err: cause}},
			}
			if tc.name == "sink" {
				runner.onRun = func(sink sshtransport.StreamSink) {
					if err := sink(sshtransport.StreamStderr, []byte("typed sink output")); !errors.Is(err, cause) {
						t.Fatalf("sink callback error = %v, want %v", err, cause)
					}
				}
			}

			err := NewLayoutInstaller(runner).InstallNodeLayout(
				context.Background(),
				InstallNodeLayoutPlan{NodeID: "node-layout-" + tc.name},
				func(_ sshtransport.Stream, _ []byte) error { return cause },
			)
			if err == nil {
				t.Fatal("InstallNodeLayout() error = nil, want preserved cause")
			}
			if !errors.Is(err, cause) {
				t.Fatalf("InstallNodeLayout() error = %v, want cause %v", err, cause)
			}
			var gotCause *layoutTestCause
			if !errors.As(err, &gotCause) || gotCause != cause {
				t.Fatalf("InstallNodeLayout() cause = %T/%v, want %T/%v", gotCause, gotCause, cause, cause)
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) {
				t.Fatalf("InstallNodeLayout() error = %T, want *DomainError", err)
			}
			if domainErr.Code != CodeLayoutFailed {
				t.Fatalf("layout error code = %q, want %q", domainErr.Code, CodeLayoutFailed)
			}
			wantContext := []derrors.KeyValue{
				{Key: "event", Value: EventBootstrapLayout},
				{Key: "phase", Value: layoutPhaseRun},
				{Key: "node_id", Value: "node-layout-" + tc.name},
			}
			if !reflect.DeepEqual(domainErr.Context, wantContext) {
				t.Fatalf("layout error context = %#v, want %#v", domainErr.Context, wantContext)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatalf("layout error leaked cause details: %v", err)
			}
		})
	}
}

func TestLayoutInstallerInstallNodeLayoutReturnsContextCauseUnchanged(t *testing.T) {
	cancelCause := errors.New("fixed layout cancellation cause")
	cancelCtx, cancel := context.WithCancelCause(context.Background())
	cancel(cancelCause)
	runner := &layoutRunStreamStub{}
	if err := NewLayoutInstaller(runner).InstallNodeLayout(
		cancelCtx,
		InstallNodeLayoutPlan{NodeID: "node-layout-canceled"},
		func(sshtransport.Stream, []byte) error { return nil },
	); err != cancelCause {
		t.Fatalf("canceled error = %v, want unchanged cause %v", err, cancelCause)
	}
	if got := len(runner.callsSnapshot()); got != 0 {
		t.Fatalf("RunStream calls after pre-cancel = %d, want 0", got)
	}

	deadlineCtx, cancelDeadline := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancelDeadline()
	runner = &layoutRunStreamStub{}
	if err := NewLayoutInstaller(runner).InstallNodeLayout(
		deadlineCtx,
		InstallNodeLayoutPlan{NodeID: "node-layout-deadline"},
		func(sshtransport.Stream, []byte) error { return nil },
	); err != context.DeadlineExceeded {
		t.Fatalf("deadline error = %v, want unchanged %v", err, context.DeadlineExceeded)
	}
	if got := len(runner.callsSnapshot()); got != 0 {
		t.Fatalf("RunStream calls after deadline = %d, want 0", got)
	}

	runCause := errors.New("fixed in-flight cancellation cause")
	runCtx, cancelRun := context.WithCancelCause(context.Background())
	runner = &layoutRunStreamStub{
		responses: []layoutRunStreamResponse{{err: errors.New("transport returned after cancellation")}},
		onRun:     func(sshtransport.StreamSink) { cancelRun(runCause) },
	}
	if err := NewLayoutInstaller(runner).InstallNodeLayout(
		runCtx,
		InstallNodeLayoutPlan{NodeID: "node-layout-in-flight"},
		func(sshtransport.Stream, []byte) error { return nil },
	); err != runCause {
		t.Fatalf("in-flight cancellation error = %v, want unchanged cause %v", err, runCause)
	}
}

func TestLayoutInstallerInstallNodeLayoutRejectsInvalidInputsWithoutRun(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
		plan InstallNodeLayoutPlan
		sink sshtransport.StreamSink
	}{
		{name: "empty-node-id", ctx: context.Background(), plan: InstallNodeLayoutPlan{}, sink: func(sshtransport.Stream, []byte) error { return nil }},
		{name: "trimmed-node-id", ctx: context.Background(), plan: InstallNodeLayoutPlan{NodeID: " node"}, sink: func(sshtransport.Stream, []byte) error { return nil }},
		{name: "nil-sink", ctx: context.Background(), plan: InstallNodeLayoutPlan{NodeID: "node-layout"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runner := &layoutRunStreamStub{}
			err := NewLayoutInstaller(runner).InstallNodeLayout(tc.ctx, tc.plan, tc.sink)
			if err == nil {
				t.Fatal("InstallNodeLayout() error = nil, want invalid input error")
			}
			var domainErr *derrors.DomainError
			if !errors.As(err, &domainErr) || domainErr.Code != derrors.CodeInvalid {
				t.Fatalf("input error = %T/%v, want invalid DomainError", err, err)
			}
			if got := len(runner.callsSnapshot()); got != 0 {
				t.Fatalf("RunStream calls = %d, want 0", got)
			}
		})
	}

	var nilRunner *layoutRunStreamStub
	err := NewLayoutInstaller(nilRunner).InstallNodeLayout(
		context.Background(),
		InstallNodeLayoutPlan{NodeID: "node-layout-dependency"},
		func(sshtransport.Stream, []byte) error { return nil },
	)
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != derrors.CodeUnavailable {
		t.Fatalf("dependency error = %T/%v, want unavailable DomainError", err, err)
	}
}

func TestLayoutInstallerInstallNodeLayoutUsesPersistedConnectionManagerRunStream(t *testing.T) {
	server := startLayoutIntegrationSSHServer(t)
	db, manager := newLayoutIntegrationManager(t, server, "node-layout-integration")

	var eventsMu sync.Mutex
	var events []layoutStreamEvent
	sink := func(stream sshtransport.Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, layoutStreamEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return nil
	}
	installer := NewLayoutInstaller(manager)
	plan := InstallNodeLayoutPlan{NodeID: "node-layout-integration"}
	for run := 0; run < 2; run++ {
		if err := installer.InstallNodeLayout(context.Background(), plan, sink); err != nil {
			t.Fatalf("InstallNodeLayout() integration run %d error = %v", run+1, err)
		}
	}

	if got := server.commandsSnapshot(); !reflect.DeepEqual(got, []string{layoutCommand, layoutCommand}) {
		t.Fatalf("remote commands = %#v, want two exact layout commands", got)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes = %d, want one pooled connection", got)
	}
	if got := server.execs.Load(); got != 2 {
		t.Fatalf("SSH sessions = %d, want one per RunStream call", got)
	}
	var hostKeyRows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_ssh_host_keys WHERE node_id = ?`, plan.NodeID).Scan(&hostKeyRows); err != nil {
		t.Fatalf("host-key query error = %v", err)
	}
	if hostKeyRows != 1 {
		t.Fatalf("host-key rows = %d, want one persisted trust record", hostKeyRows)
	}

	eventsMu.Lock()
	gotEvents := append([]layoutStreamEvent(nil), events...)
	eventsMu.Unlock()
	if got := layoutStreamBytes(gotEvents, sshtransport.StreamStdout); string(got) != "layout-stdoutlayout-stdout" {
		t.Fatalf("integration streamed stdout = %q, want two exact stdout payloads", got)
	}
	if got := layoutStreamBytes(gotEvents, sshtransport.StreamStderr); string(got) != "layout-stderrlayout-stderr" {
		t.Fatalf("integration streamed stderr = %q, want two exact stderr payloads", got)
	}
	if len(gotEvents) != 4 {
		t.Fatalf("integration typed sink event count = %d, want 4", len(gotEvents))
	}
}

type layoutStreamEvent struct {
	stream sshtransport.Stream
	data   []byte
}

type layoutRunStreamResponse struct {
	result sshtransport.CommandResult
	err    error
}

type layoutRunStreamCall struct {
	ctx     context.Context
	nodeID  string
	command string
	sink    sshtransport.StreamSink
}

type layoutRunStreamStub struct {
	mu        sync.Mutex
	calls     []layoutRunStreamCall
	responses []layoutRunStreamResponse
	onRun     func(sshtransport.StreamSink)
}

func (r *layoutRunStreamStub) RunStream(ctx context.Context, nodeID, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.mu.Lock()
	index := len(r.calls)
	r.calls = append(r.calls, layoutRunStreamCall{ctx: ctx, nodeID: nodeID, command: command, sink: sink})
	var response layoutRunStreamResponse
	if index < len(r.responses) {
		response = r.responses[index]
	}
	onRun := r.onRun
	r.mu.Unlock()
	if onRun != nil {
		onRun(sink)
	}
	return response.result, response.err
}

func (r *layoutRunStreamStub) callsSnapshot() []layoutRunStreamCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]layoutRunStreamCall(nil), r.calls...)
}

func layoutStreamBytes(events []layoutStreamEvent, stream sshtransport.Stream) []byte {
	var result []byte
	for _, event := range events {
		if event.stream == stream {
			result = append(result, event.data...)
		}
	}
	return result
}

type layoutTestCause struct {
	message string
}

func (c *layoutTestCause) Error() string { return c.message }

type layoutIntegrationSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	sessionGroup sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn

	handshakes atomic.Int32
	execs      atomic.Int32

	dataMu    sync.Mutex
	commands  []string
	closeOnce sync.Once
}

func startLayoutIntegrationSSHServer(t *testing.T) *layoutIntegrationSSHServer {
	t.Helper()
	signer, err := ssh.NewSignerFromKey(integrationPrivateKey(0x72))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != integrationUser || !bytes.Equal(password, []byte(integrationPassword)) {
				return nil, errors.New("layout integration SSH authentication rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &layoutIntegrationSSHServer{listener: listener, config: config}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *layoutIntegrationSSHServer) accept() {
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

func (s *layoutIntegrationSSHServer) handleConnection(raw net.Conn) {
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
			_ = newChannel.Reject(ssh.UnknownChannelType, "layout integration server supports sessions only")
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

func (s *layoutIntegrationSSHServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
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

func (s *layoutIntegrationSSHServer) executeCommand(channel ssh.Channel, command string) {
	if command != layoutCommand {
		_, _ = channel.Stderr().Write([]byte("unexpected layout command"))
		s.sendExitStatus(channel, 1)
		return
	}
	_, _ = channel.Write([]byte("layout-stdout"))
	_, _ = channel.Stderr().Write([]byte("layout-stderr"))
	s.sendExitStatus(channel, 0)
}

func (s *layoutIntegrationSSHServer) sendExitStatus(channel ssh.Channel, code uint32) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, code)
	_, _ = channel.SendRequest("exit-status", false, payload)
}

func (s *layoutIntegrationSSHServer) recordCommand(command string) {
	s.dataMu.Lock()
	s.commands = append(s.commands, command)
	s.dataMu.Unlock()
}

func (s *layoutIntegrationSSHServer) commandsSnapshot() []string {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *layoutIntegrationSSHServer) close() {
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

func newLayoutIntegrationManager(t *testing.T, server *layoutIntegrationSSHServer, nodeID string) (*sql.DB, *sshtransport.ConnectionManager) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "layout.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(1000)")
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
	host, portText, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		t.Fatalf("SplitHostPort() error = %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("parse port error = %v", err)
	}
	credentialID := nodeID + "-credential"
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x42}, 32))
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
