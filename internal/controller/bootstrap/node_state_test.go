package bootstrap

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	nodeschema "github.com/wcyws/xui/migrations/controller/nodes"
	"io"
	"net"
	"os/exec"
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
	"github.com/wcyws/xui/internal/node/install"
	"golang.org/x/crypto/ssh"
	_ "modernc.org/sqlite"
)

func TestNodeStateInitializerInitializeNodeStateUsesExactInputsAndStreams(t *testing.T) {
	plan := InitializeNodeStatePlan{
		NodeID:      "node state;'$`",
		AgentBinary: " /opt/uploaded agent;'$` ",
	}
	wantResult := install.InitResult{
		NodeID:      plan.NodeID,
		StateDBPath: "/var/lib/xui/state.db",
		Steps:       []string{"detect", "dirs", "state", "agent", "units"},
	}
	wantJSON, err := json.Marshal(wantResult)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	ctx := context.WithValue(context.Background(), nodeStateTestContextKey{}, "unchanged")
	var eventsMu sync.Mutex
	var events []nodeStateStreamEvent
	sink := func(stream sshtransport.Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, nodeStateStreamEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return nil
	}
	runner := &nodeStateRunStreamStub{
		responses: []nodeStateRunStreamResponse{{result: sshtransport.CommandResult{Stdout: wantJSON, Stderr: []byte("stderr-not-decoded")}}},
		onRun: func(sink sshtransport.StreamSink) {
			if err := sink(sshtransport.StreamStdout, []byte("stdout-part-1")); err != nil {
				t.Fatalf("stdout sink error = %v", err)
			}
			if err := sink(sshtransport.StreamStderr, []byte("stderr-part-1")); err != nil {
				t.Fatalf("stderr sink error = %v", err)
			}
			if err := sink(sshtransport.StreamStdout, []byte("stdout-part-2")); err != nil {
				t.Fatalf("stdout sink error = %v", err)
			}
		},
	}

	got, err := NewNodeStateInitializer(runner).InitializeNodeState(ctx, plan, sink)
	if err != nil {
		t.Fatalf("InitializeNodeState() error = %v", err)
	}
	if !reflect.DeepEqual(got, wantResult) {
		t.Fatalf("InitResult = %#v, want %#v", got, wantResult)
	}

	calls := runner.callsSnapshot()
	if len(calls) != 1 {
		t.Fatalf("RunStream calls = %d, want exactly one", len(calls))
	}
	call := calls[0]
	if call.ctx != ctx {
		t.Fatal("RunStream context was not passed unchanged")
	}
	if call.nodeID != plan.NodeID {
		t.Fatalf("RunStream node ID = %q, want %q", call.nodeID, plan.NodeID)
	}
	wantCommand := nodeStateCommand(plan)
	if call.command != wantCommand {
		t.Fatalf("RunStream command = %q, want %q", call.command, wantCommand)
	}
	if call.sink == nil || reflect.ValueOf(call.sink).Pointer() != reflect.ValueOf(sink).Pointer() {
		t.Fatal("RunStream sink was not passed unchanged")
	}

	eventsMu.Lock()
	gotEvents := append([]nodeStateStreamEvent(nil), events...)
	eventsMu.Unlock()
	wantEvents := []nodeStateStreamEvent{
		{stream: sshtransport.StreamStdout, data: []byte("stdout-part-1")},
		{stream: sshtransport.StreamStderr, data: []byte("stderr-part-1")},
		{stream: sshtransport.StreamStdout, data: []byte("stdout-part-2")},
	}
	if !reflect.DeepEqual(gotEvents, wantEvents) {
		t.Fatalf("typed sink events = %#v, want %#v", gotEvents, wantEvents)
	}
}

func TestShellSingleQuotePreservesCommandArgumentBytes(t *testing.T) {
	want := " value with spaces; '$`\\\n"
	command := "printf '%s' " + shellSingleQuote(want)
	got, err := exec.Command("sh", "-c", command).Output()
	if err != nil {
		t.Fatalf("shell-quoted command error = %v", err)
	}
	if string(got) != want {
		t.Fatalf("shell-quoted value = %q, want %q", got, want)
	}
}

func TestNodeStateInitializerInitializeNodeStateReplaysSamePlan(t *testing.T) {
	plan := InitializeNodeStatePlan{NodeID: "node-state-replay", AgentBinary: "/opt/xui/xnode-agent"}
	payload, err := json.Marshal(install.InitResult{NodeID: plan.NodeID})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	runner := &nodeStateRunStreamStub{
		responses: []nodeStateRunStreamResponse{
			{result: sshtransport.CommandResult{Stdout: payload}},
			{result: sshtransport.CommandResult{Stdout: payload}},
		},
	}
	initializer := NewNodeStateInitializer(runner)
	for run := 0; run < 2; run++ {
		got, err := initializer.InitializeNodeState(context.Background(), plan, func(sshtransport.Stream, []byte) error { return nil })
		if err != nil {
			t.Fatalf("InitializeNodeState() replay %d error = %v", run+1, err)
		}
		if got.NodeID != plan.NodeID {
			t.Fatalf("replay %d NodeID = %q, want %q", run+1, got.NodeID, plan.NodeID)
		}
	}
	if got := len(runner.callsSnapshot()); got != 2 {
		t.Fatalf("RunStream calls = %d, want one per replay", got)
	}
}

func TestNodeStateInitializerInitializeNodeStateRejectsInvalidInputsBeforeRun(t *testing.T) {
	runner := &nodeStateRunStreamStub{}
	sink := func(sshtransport.Stream, []byte) error { return nil }
	cases := []struct {
		name  string
		plan  InitializeNodeStatePlan
		sink  sshtransport.StreamSink
		phase string
	}{
		{name: "empty-node-id", plan: InitializeNodeStatePlan{AgentBinary: "/opt/agent"}, sink: sink, phase: nodeStatePhaseInput},
		{name: "leading-node-space", plan: InitializeNodeStatePlan{NodeID: " node", AgentBinary: "/opt/agent"}, sink: sink, phase: nodeStatePhaseInput},
		{name: "trailing-node-space", plan: InitializeNodeStatePlan{NodeID: "node ", AgentBinary: "/opt/agent"}, sink: sink, phase: nodeStatePhaseInput},
		{name: "empty-agent-path", plan: InitializeNodeStatePlan{NodeID: "node"}, sink: sink, phase: nodeStatePhaseInput},
		{name: "nil-sink", plan: InitializeNodeStatePlan{NodeID: "node", AgentBinary: "/opt/agent"}, phase: nodeStatePhaseInput},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(runner.callsSnapshot())
			_, err := NewNodeStateInitializer(runner).InitializeNodeState(context.Background(), tc.plan, tc.sink)
			assertNodeStateError(t, err, derrors.CodeInvalid, tc.phase, tc.plan.NodeID, nil)
			if got := len(runner.callsSnapshot()); got != before {
				t.Fatalf("RunStream calls = %d, want unchanged %d", got, before)
			}
		})
	}
	_, err := NewNodeStateInitializer(runner).InitializeNodeState(
		nil,
		InitializeNodeStatePlan{NodeID: "node-state-nil-context", AgentBinary: "/opt/agent"},
		sink,
	)
	assertNodeStateError(t, err, derrors.CodeInvalid, nodeStatePhaseInput, "node-state-nil-context", nil)

	var nilRunner *nodeStateRunStreamStub
	_, err = NewNodeStateInitializer(nilRunner).InitializeNodeState(
		context.Background(),
		InitializeNodeStatePlan{NodeID: "node-state-dependency", AgentBinary: "/opt/agent"},
		sink,
	)
	assertNodeStateError(t, err, derrors.CodeUnavailable, nodeStatePhaseDependency, "node-state-dependency", nil)

	var nilInitializer *NodeStateInitializer
	_, err = nilInitializer.InitializeNodeState(
		context.Background(),
		InitializeNodeStatePlan{NodeID: "node-state-nil-receiver", AgentBinary: "/opt/agent"},
		sink,
	)
	assertNodeStateError(t, err, derrors.CodeUnavailable, nodeStatePhaseDependency, "node-state-nil-receiver", nil)
}

func TestNodeStateInitializerInitializeNodeStatePreservesCancellation(t *testing.T) {
	plan := InitializeNodeStatePlan{NodeID: "node-state-cancel", AgentBinary: "/opt/agent"}
	cause := errors.New("fixed cancellation cause")
	cancelled, cancel := context.WithCancelCause(context.Background())
	cancel(cause)
	runner := &nodeStateRunStreamStub{}
	_, err := NewNodeStateInitializer(runner).InitializeNodeState(cancelled, plan, func(sshtransport.Stream, []byte) error { return nil })
	if err != cause {
		t.Fatalf("pre-cancel error = %v, want unchanged cause %v", err, cause)
	}
	if got := len(runner.callsSnapshot()); got != 0 {
		t.Fatalf("RunStream calls after pre-cancel = %d, want 0", got)
	}

	inFlightCause := errors.New("fixed in-flight cancellation cause")
	inFlight, cancelInFlight := context.WithCancelCause(context.Background())
	runner = &nodeStateRunStreamStub{
		responses: []nodeStateRunStreamResponse{{err: errors.New("transport returned after cancellation")}},
		onRun:     func(sshtransport.StreamSink) { cancelInFlight(inFlightCause) },
	}
	_, err = NewNodeStateInitializer(runner).InitializeNodeState(inFlight, plan, func(sshtransport.Stream, []byte) error { return nil })
	if err != inFlightCause {
		t.Fatalf("in-flight cancellation error = %v, want unchanged cause %v", err, inFlightCause)
	}
}

func TestNodeStateInitializerInitializeNodeStateClassifiesFailuresSafely(t *testing.T) {
	plan := InitializeNodeStatePlan{
		NodeID:      "node-state-safe",
		AgentBinary: "/opt/secret agent;do-not-run",
	}

	t.Run("provider", func(t *testing.T) {
		cause := &nodeStateTestCause{message: "provider stdout-secret stderr-secret agent-secret command-secret"}
		runner := &nodeStateRunStreamStub{responses: []nodeStateRunStreamResponse{{err: cause}}}
		_, err := NewNodeStateInitializer(runner).InitializeNodeState(context.Background(), plan, func(sshtransport.Stream, []byte) error { return nil })
		assertNodeStateError(t, err, CodeNodeStateFailed, nodeStatePhaseRun, plan.NodeID, []string{"stdout-secret", "stderr-secret", "agent-secret", "command-secret"})
		if !errors.Is(err, cause) {
			t.Fatalf("provider cause is not preserved: %v", err)
		}
		var gotCause *nodeStateTestCause
		if !errors.As(err, &gotCause) || gotCause != cause {
			t.Fatalf("provider cause = %T/%v, want original %T/%v", gotCause, gotCause, cause, cause)
		}
	})

	t.Run("sink", func(t *testing.T) {
		cause := &nodeStateTestCause{message: "sink stdout-secret stderr-secret"}
		runner := &nodeStateRunStreamStub{
			responses: []nodeStateRunStreamResponse{{err: cause}},
			onRun: func(sink sshtransport.StreamSink) {
				if err := sink(sshtransport.StreamStderr, []byte("stream-secret")); !errors.Is(err, cause) {
					t.Fatalf("sink callback error = %v, want %v", err, cause)
				}
			},
		}
		_, err := NewNodeStateInitializer(runner).InitializeNodeState(context.Background(), plan, func(sshtransport.Stream, []byte) error { return cause })
		assertNodeStateError(t, err, CodeNodeStateFailed, nodeStatePhaseRun, plan.NodeID, []string{"sink stdout-secret stderr-secret", "stream-secret", "agent-secret", "command-secret"})
		if !errors.Is(err, cause) {
			t.Fatalf("sink cause is not preserved: %v", err)
		}
	})

	t.Run("remote-non-zero", func(t *testing.T) {
		runner := &nodeStateRunStreamStub{responses: []nodeStateRunStreamResponse{{result: sshtransport.CommandResult{
			Stdout:   []byte("stdout-secret"),
			Stderr:   []byte("stderr-secret"),
			ExitCode: 23,
		}}}}
		_, err := NewNodeStateInitializer(runner).InitializeNodeState(context.Background(), plan, func(sshtransport.Stream, []byte) error { return nil })
		assertNodeStateError(t, err, CodeNodeStateFailed, nodeStatePhaseRun, plan.NodeID, []string{"stdout-secret", "stderr-secret", "agent-secret", "command-secret"})
		var exitErr nodeStateExitError
		if !errors.As(err, &exitErr) || exitErr.code != 23 {
			t.Fatalf("remote exit cause = %#v, want exit code 23", exitErr)
		}
	})

	t.Run("invalid-json", func(t *testing.T) {
		runner := &nodeStateRunStreamStub{responses: []nodeStateRunStreamResponse{{result: sshtransport.CommandResult{
			Stdout: []byte("invalid-json stdout-secret"),
			Stderr: []byte("stderr-secret"),
		}}}}
		_, err := NewNodeStateInitializer(runner).InitializeNodeState(context.Background(), plan, func(sshtransport.Stream, []byte) error { return nil })
		assertNodeStateError(t, err, CodeNodeStateFailed, nodeStatePhaseDecode, plan.NodeID, []string{"invalid-json", "stdout-secret", "stderr-secret", "agent-secret", "command-secret"})
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Fatalf("decode cause = %T/%v, want *json.SyntaxError", err, err)
		}
	})

	t.Run("node-id-mismatch", func(t *testing.T) {
		payload, err := json.Marshal(install.InitResult{NodeID: "returned-secret-node"})
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		runner := &nodeStateRunStreamStub{responses: []nodeStateRunStreamResponse{{result: sshtransport.CommandResult{
			Stdout: payload,
			Stderr: []byte("stderr-secret"),
		}}}}
		_, err = NewNodeStateInitializer(runner).InitializeNodeState(context.Background(), plan, func(sshtransport.Stream, []byte) error { return nil })
		assertNodeStateError(t, err, CodeNodeStateFailed, nodeStatePhaseVerify, plan.NodeID, []string{"returned-secret-node", "stderr-secret", "agent-secret", "command-secret"})
		var mismatch nodeStateNodeIDMismatch
		if !errors.As(err, &mismatch) || mismatch.requested != plan.NodeID || mismatch.returned != "returned-secret-node" {
			t.Fatalf("mismatch cause = %#v", mismatch)
		}
	})
}

func TestNodeStateInitializerInitializeNodeStateUsesPersistedConnectionManager(t *testing.T) {
	plan := InitializeNodeStatePlan{
		NodeID:      "node-state-integration",
		AgentBinary: " /opt/uploaded node agent' ",
	}
	wantResult := install.InitResult{
		NodeID:      plan.NodeID,
		StateDBPath: "/var/lib/xui/state.db",
		Steps:       []string{"detect", "dirs", "state", "agent", "units"},
	}
	payload, err := json.Marshal(wantResult)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	server := startNodeStateIntegrationSSHServer(t, nodeStateCommand(plan), payload)
	db, manager := newNodeStateIntegrationManager(t, server, plan.NodeID)

	var eventsMu sync.Mutex
	var events []nodeStateStreamEvent
	sink := func(stream sshtransport.Stream, data []byte) error {
		eventsMu.Lock()
		events = append(events, nodeStateStreamEvent{stream: stream, data: append([]byte(nil), data...)})
		eventsMu.Unlock()
		return nil
	}
	initializer := NewNodeStateInitializer(manager)
	for run := 0; run < 2; run++ {
		got, err := initializer.InitializeNodeState(context.Background(), plan, sink)
		if err != nil {
			t.Fatalf("InitializeNodeState() integration run %d error = %v", run+1, err)
		}
		if !reflect.DeepEqual(got, wantResult) {
			t.Fatalf("integration InitResult run %d = %#v, want %#v", run+1, got, wantResult)
		}
	}

	if got := server.commandsSnapshot(); !reflect.DeepEqual(got, []string{nodeStateCommand(plan), nodeStateCommand(plan)}) {
		t.Fatalf("remote commands = %#v, want two exact commands", got)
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
	gotEvents := append([]nodeStateStreamEvent(nil), events...)
	eventsMu.Unlock()
	if got := nodeStateStreamBytes(gotEvents, sshtransport.StreamStdout); string(got) != string(payload)+string(payload) {
		t.Fatalf("integration streamed stdout = %q, want two complete payloads", got)
	}
	if got := nodeStateStreamBytes(gotEvents, sshtransport.StreamStderr); string(got) != "node-state-stderrnode-state-stderr" {
		t.Fatalf("integration streamed stderr = %q, want two exact stderr payloads", got)
	}
}

func assertNodeStateError(t *testing.T, err error, wantCode derrors.Code, wantPhase, nodeID string, forbidden []string) *derrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want failure")
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %T/%v, want *DomainError", err, err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("error code = %q, want %q", domainErr.Code, wantCode)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: EventBootstrapNodeState},
		{Key: "phase", Value: wantPhase},
		{Key: "node_id", Value: nodeID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("error context = %#v, want %#v", domainErr.Context, wantContext)
	}
	for _, text := range forbidden {
		if strings.Contains(err.Error(), text) {
			t.Fatalf("error leaked %q: %v", text, err)
		}
	}
	return domainErr
}

type nodeStateTestContextKey struct{}

type nodeStateStreamEvent struct {
	stream sshtransport.Stream
	data   []byte
}

type nodeStateRunStreamResponse struct {
	result sshtransport.CommandResult
	err    error
}

type nodeStateRunStreamCall struct {
	ctx     context.Context
	nodeID  string
	command string
	sink    sshtransport.StreamSink
}

type nodeStateRunStreamStub struct {
	mu        sync.Mutex
	calls     []nodeStateRunStreamCall
	responses []nodeStateRunStreamResponse
	onRun     func(sshtransport.StreamSink)
}

func (r *nodeStateRunStreamStub) RunStream(ctx context.Context, nodeID, command string, sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
	r.mu.Lock()
	index := len(r.calls)
	r.calls = append(r.calls, nodeStateRunStreamCall{ctx: ctx, nodeID: nodeID, command: command, sink: sink})
	var response nodeStateRunStreamResponse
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

func (r *nodeStateRunStreamStub) callsSnapshot() []nodeStateRunStreamCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]nodeStateRunStreamCall(nil), r.calls...)
}

type nodeStateTestCause struct {
	message string
}

func (c *nodeStateTestCause) Error() string { return c.message }

func nodeStateStreamBytes(events []nodeStateStreamEvent, stream sshtransport.Stream) []byte {
	var result []byte
	for _, event := range events {
		if event.stream == stream {
			result = append(result, event.data...)
		}
	}
	return result
}

type nodeStateIntegrationSSHServer struct {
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

	dataMu      sync.Mutex
	commands    []string
	wantCommand string
	stdout      []byte
	closeOnce   sync.Once
}

func startNodeStateIntegrationSSHServer(t *testing.T, wantCommand string, stdout []byte) *nodeStateIntegrationSSHServer {
	t.Helper()
	signer, err := ssh.NewSignerFromKey(nodeStateIntegrationPrivateKey(0x73))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != nodeStateIntegrationUser || !bytes.Equal(password, []byte(nodeStateIntegrationPassword)) {
				return nil, errors.New("node state integration SSH authentication rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &nodeStateIntegrationSSHServer{
		listener:    listener,
		config:      config,
		wantCommand: wantCommand,
		stdout:      append([]byte(nil), stdout...),
	}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *nodeStateIntegrationSSHServer) accept() {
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

func (s *nodeStateIntegrationSSHServer) handleConnection(raw net.Conn) {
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
			_ = newChannel.Reject(ssh.UnknownChannelType, "node state integration server supports sessions only")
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

func (s *nodeStateIntegrationSSHServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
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

func (s *nodeStateIntegrationSSHServer) executeCommand(channel ssh.Channel, command string) {
	if command != s.wantCommand {
		_, _ = channel.Stderr().Write([]byte("unexpected node state command"))
		s.sendExitStatus(channel, 1)
		return
	}
	middle := len(s.stdout) / 2
	_, _ = channel.Write(s.stdout[:middle])
	_, _ = channel.Write(s.stdout[middle:])
	_, _ = channel.Stderr().Write([]byte("node-state-stderr"))
	s.sendExitStatus(channel, 0)
}

func (s *nodeStateIntegrationSSHServer) sendExitStatus(channel ssh.Channel, code uint32) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, code)
	_, _ = channel.SendRequest("exit-status", false, payload)
}

func (s *nodeStateIntegrationSSHServer) recordCommand(command string) {
	s.dataMu.Lock()
	s.commands = append(s.commands, command)
	s.dataMu.Unlock()
}

func (s *nodeStateIntegrationSSHServer) commandsSnapshot() []string {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *nodeStateIntegrationSSHServer) close() {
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

const (
	nodeStateIntegrationUser     = "node-state-user"
	nodeStateIntegrationPassword = "node-state-password"
)

func nodeStateIntegrationPrivateKey(seed byte) ed25519.PrivateKey {
	seedBytes := make([]byte, ed25519.SeedSize)
	for index := range seedBytes {
		seedBytes[index] = seed + byte(index)
	}
	return ed25519.NewKeyFromSeed(seedBytes)
}

func newNodeStateIntegrationManager(t *testing.T, server *nodeStateIntegrationSSHServer, nodeID string) (*sql.DB, *sshtransport.ConnectionManager) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "node-state.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(1000)")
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
		t.Fatalf("Atoi() error = %v", err)
	}
	credentialID := nodeID + "-credential"
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x44}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	codec := codecResult.Value()
	encryptedResult := codec.Encode([]byte(nodeStateIntegrationPassword))
	if encryptedResult.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encryptedResult.Err())
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := db.Exec(
		`INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		credentialID,
		credentialID,
		string(controllercredentials.CredentialKindPassword),
		nodeStateIntegrationUser,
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
