package sshtransport

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	stderrors "errors"
	"io"
	"net"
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
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"golang.org/x/crypto/ssh"
)

const (
	runTestUser     = "run-user"
	runTestPassword = "run-password"

	runSuccessCommand = "printf-run --literal-argument 'alpha beta'"
	runFailureCommand = "run-failure --remote-argument"
	runCancelCommand  = "run-cancel --cancel-secret-argument"
	runRejectCommand  = "run-reject --start-secret-argument"
)

func TestRunConfirmedDoesNotUseAnUnconfirmedOrChangedIdentity(t *testing.T) {
	server := startRunSSHServer(t)
	db, node, manager := newRunManager(t, server, "node-management-update")
	ctx := t.Context()
	readTrust := func() controllernodes.SSHTrustSnapshot {
		t.Helper()
		trust, err := manager.hostKeyProvider.ReadSSHTrust(ctx, node.ID)
		if err != nil {
			t.Fatal(err)
		}
		return trust
	}
	if _, err := manager.RunConfirmed(ctx, node.ID, readTrust(), runSuccessCommand, nil); err == nil || server.handshakes.Load() != 0 {
		t.Fatalf("unconfirmed trust opened a connection: %v", err)
	}
	if _, err := manager.GetConnection(ctx, node.ID); err != nil {
		t.Fatal(err)
	}
	bound := readTrust()
	res, err := manager.RunConfirmed(ctx, node.ID, bound, runSuccessCommand, []byte("approved"))
	if err != nil || string(res.Stdout) != "stdout:approved" {
		t.Fatalf("confirmed command: %+v, %v", res, err)
	}
	if _, err := db.Exec(`UPDATE node_ssh_host_keys SET trust_version = trust_version + 1 WHERE node_id = ?`, node.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.RunConfirmed(ctx, node.ID, bound, runSuccessCommand, nil); err == nil {
		t.Fatal("stale approved trust was accepted")
	}
	if got := server.commandsSnapshot(); len(got) != 1 || got[0] != runSuccessCommand {
		t.Fatalf("unexpected command after trust change: %#v", got)
	}
}

func TestConnectionManagerRunUsesPersistedProvidersAndReusesPoolAfterCancellation(t *testing.T) {
	server := startRunSSHServer(t)
	db, node, manager := newRunManager(t, server, "node-run-real")

	stdin := []byte("run-stdin\x00with-newline\n")
	first, err := manager.Run(context.Background(), node.ID, runSuccessCommand, stdin)
	if err != nil {
		t.Fatalf("successful Run() error = %v", err)
	}
	if got, want := string(first.Stdout), "stdout:"+string(stdin); got != want {
		t.Fatalf("successful stdout = %q, want %q", got, want)
	}
	if got, want := string(first.Stderr), "stderr:"+string(stdin); got != want {
		t.Fatalf("successful stderr = %q, want %q", got, want)
	}
	if first.ExitCode != 0 {
		t.Fatalf("successful exit code = %d, want 0", first.ExitCode)
	}
	if got := server.commandsSnapshot(); len(got) != 1 || got[0] != runSuccessCommand {
		t.Fatalf("recorded command = %#v, want exact command %q", got, runSuccessCommand)
	}
	if got := server.stdinSnapshot(); len(got) != 1 || !bytes.Equal(got[0], stdin) {
		t.Fatalf("recorded stdin = %#v, want exact %q", got, stdin)
	}
	waitForManagerCount(t, "initial pooled handshake", server.handshakes.Load, 1)
	waitForManagerCount(t, "initial active session", server.activeSessions.Load, 0)

	var persistedKeys int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_ssh_host_keys WHERE node_id = ?`, node.ID).Scan(&persistedKeys); err != nil {
		t.Fatalf("host-key persistence query error = %v", err)
	}
	if persistedKeys != 1 {
		t.Fatalf("persisted host-key rows = %d, want 1", persistedKeys)
	}

	failedInput := []byte("failure-secret-input")
	failed, err := manager.Run(context.Background(), node.ID, runFailureCommand, failedInput)
	if err == nil {
		t.Fatal("non-zero Run() error = nil")
	}
	if got, want := string(failed.Stdout), "failure-stdout"; got != want {
		t.Fatalf("non-zero stdout = %q, want %q", got, want)
	}
	if got, want := string(failed.Stderr), "failure-stderr"; got != want {
		t.Fatalf("non-zero stderr = %q, want %q", got, want)
	}
	if failed.ExitCode != 23 {
		t.Fatalf("non-zero exit code = %d, want 23", failed.ExitCode)
	}
	var exitErr *ssh.ExitError
	if !stderrors.As(err, &exitErr) {
		t.Fatalf("non-zero error = %T, want *ssh.ExitError cause", err)
	}
	assertRunDiagnostics(t, err, node.ID, "run-failure", "wait", "23", runFailureCommand, []string{
		string(failedInput),
		"failure-stdout",
		"failure-stderr",
	})

	cancelCtx, cancel := context.WithCancel(context.Background())
	cancelResult := make(chan struct {
		result CommandResult
		err    error
	}, 1)
	go func() {
		result, runErr := manager.Run(cancelCtx, node.ID, runCancelCommand, nil)
		cancelResult <- struct {
			result CommandResult
			err    error
		}{result: result, err: runErr}
	}()
	select {
	case <-server.cancelStarted:
		cancel()
	case <-time.After(time.Second):
		cancel()
		t.Fatal("cancellation command did not start")
	}

	var canceled struct {
		result CommandResult
		err    error
	}
	select {
	case canceled = <-cancelResult:
	case <-time.After(time.Second):
		t.Fatal("Run() did not return promptly after cancellation")
	}
	if !stderrors.Is(canceled.err, context.Canceled) {
		t.Fatalf("canceled Run() error = %v, want context.Canceled", canceled.err)
	}
	if got, want := string(canceled.result.Stdout), "cancel-partial-stdout"; got != want {
		t.Fatalf("canceled stdout = %q, want preserved %q", got, want)
	}
	if got, want := string(canceled.result.Stderr), "cancel-partial-stderr"; got != want {
		t.Fatalf("canceled stderr = %q, want preserved %q", got, want)
	}
	waitForManagerCount(t, "canceled session cleanup", server.activeSessions.Load, 0)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after cancellation = %d, want pooled connection reuse", got)
	}

	reused, err := manager.Run(context.Background(), node.ID, runSuccessCommand, []byte("reused-stdin"))
	if err != nil {
		t.Fatalf("Run() after cancellation error = %v", err)
	}
	if got, want := string(reused.Stdout), "stdout:reused-stdin"; got != want {
		t.Fatalf("reused stdout = %q, want %q", got, want)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after pooled reuse = %d, want 1", got)
	}
	if got := server.execs.Load(); got != 4 {
		t.Fatalf("remote exec count = %d, want one session per Run call", got)
	}
}

func TestConnectionManagerRunPropagatesProviderErrorUnchanged(t *testing.T) {
	providerErr := stderrors.New("fixed Run provider failure")
	manager := NewConnectionManager(
		&recordingManagerNodeRepository{err: providerErr},
		&recordingManagerAuthResolver{},
		controllernodes.NewHostKeyProvider(&recordingManagerHostKeyRepository{}),
		time.Second,
	)

	result, err := manager.Run(context.Background(), "node-run-provider", "command --secret", []byte("stdin-secret"))
	if err != providerErr {
		t.Fatalf("Run() error = %v, want unchanged provider error %v", err, providerErr)
	}
	if result.Stdout != nil || result.Stderr != nil || result.ExitCode != 0 {
		t.Fatalf("provider failure result = %#v, want zero result", result)
	}
}

func TestConnectionManagerRunStartFailureDiagnosticsAreSafe(t *testing.T) {
	server := startRunSSHServer(t)
	_, node, manager := newRunManager(t, server, "node-run-start-failure")

	secretArgument := "start-secret-argument"
	secretInput := []byte("start-secret-input")
	result, err := manager.Run(context.Background(), node.ID, runRejectCommand, secretInput)
	if err == nil {
		t.Fatal("start-failure Run() error = nil")
	}
	if result.Stdout != nil || result.Stderr != nil || result.ExitCode != 0 {
		t.Fatalf("start-failure result = %#v, want zero result", result)
	}
	assertRunDiagnostics(t, err, node.ID, "run-reject", "start", "", runRejectCommand, []string{secretArgument, string(secretInput)})
	if stringsContainAny(err.Error(), []string{secretArgument, string(secretInput), runRejectCommand}) {
		t.Fatalf("start-failure error leaked command or secret: %v", err)
	}
}

func assertRunDiagnostics(t *testing.T, err error, nodeID, commandName, phase, exitCode, fullCommand string, forbidden []string) {
	t.Helper()
	var domainErr *domainerrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error = %T, want *DomainError", err)
	}
	if domainErr.Code != CodeSSHRun {
		t.Fatalf("domain error code = %s, want %s", domainErr.Code, CodeSSHRun)
	}
	if domainErr.Op != runOperation {
		t.Fatalf("domain error operation = %q, want %q", domainErr.Op, runOperation)
	}
	wantContext := []domainerrors.KeyValue{
		{Key: "event", Value: runEvent},
		{Key: "phase", Value: phase},
		{Key: "node_id", Value: nodeID},
		{Key: "command_name", Value: commandName},
	}
	if exitCode != "" {
		wantContext = append(wantContext, domainerrors.KeyValue{Key: "exit_code", Value: exitCode})
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain error context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if stringsContainAny(domainErr.Error(), append(forbidden, fullCommand)) {
		t.Fatalf("domain error diagnostics leaked command or secret: %v", domainErr)
	}
}

func stringsContainAny(value string, forbidden []string) bool {
	for _, candidate := range forbidden {
		if candidate != "" && strings.Contains(value, candidate) {
			return true
		}
	}
	return false
}

func newRunManager(t *testing.T, server *runSSHServer, nodeID string) (*sql.DB, controllernodes.Node, *ConnectionManager) {
	t.Helper()
	db := openManagerDatabase(t)
	host, port := runServerEndpoint(t, server)
	credentialID := nodeID + "-credential"
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x53}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	codec := codecResult.Value()
	encryptedResult := codec.Encode([]byte(runTestPassword))
	if encryptedResult.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encryptedResult.Err())
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := db.Exec(
		`INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		credentialID,
		credentialID,
		string(controllercredentials.CredentialKindPassword),
		runTestUser,
		encryptedResult.Value(),
		now,
		now,
	); err != nil {
		t.Fatalf("insert Run credential error = %v", err)
	}
	node := controllernodes.Node{
		ID:           nodeID,
		Alias:        nodeID,
		Host:         host,
		SSHPort:      port,
		CredentialID: credentialID,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	if _, err := db.Exec(
		`INSERT INTO nodes (id, alias, host, ssh_port, credential_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		node.ID,
		node.Alias,
		node.Host,
		node.SSHPort,
		node.CredentialID,
		node.CreatedAt.Format(time.RFC3339Nano),
		node.UpdatedAt.Format(time.RFC3339Nano),
	); err != nil {
		t.Fatalf("insert Run node error = %v", err)
	}

	manager := NewConnectionManager(
		storenodes.NewRepository(db, nil),
		controllercredentials.NewAuthResolver(storecredentials.NewRepository(db, nil), codec),
		controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db))),
		time.Second,
	)
	t.Cleanup(func() { _ = manager.Close() })
	return db, node, manager
}

type runSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	sessionGroup sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn

	handshakes     atomic.Int32
	activeSessions atomic.Int32
	execs          atomic.Int32
	cancelStarted  chan struct{}
	cancelOnce     sync.Once

	dataMu    sync.Mutex
	commands  []string
	stdins    [][]byte
	closeOnce sync.Once
}

func startRunSSHServer(t *testing.T) *runSSHServer {
	t.Helper()
	hostSigner, err := ssh.NewSignerFromKey(fixturePrivateKey(0x63))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != runTestUser || !bytes.Equal(password, []byte(runTestPassword)) {
				return nil, stderrors.New("Run test password rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(hostSigner)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &runSSHServer{
		listener:      listener,
		config:        config,
		cancelStarted: make(chan struct{}),
	}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *runSSHServer) accept() {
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

func (s *runSSHServer) handleConnection(raw net.Conn) {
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
			_ = newChannel.Reject(ssh.UnknownChannelType, "Run test supports sessions only")
			continue
		}
		channel, sessionRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		s.sessionGroup.Add(1)
		s.activeSessions.Add(1)
		go func() {
			defer s.sessionGroup.Done()
			defer s.activeSessions.Add(-1)
			s.handleSession(channel, sessionRequests)
		}()
	}
}

func (s *runSSHServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type != "exec" {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
			continue
		}
		var message struct {
			Command string
		}
		if err := ssh.Unmarshal(request.Payload, &message); err != nil {
			_ = request.Reply(false, nil)
			return
		}
		s.recordCommand(message.Command)
		if message.Command == runRejectCommand {
			_ = request.Reply(false, nil)
			return
		}
		if !request.WantReply || !replySSHRequest(request) {
			return
		}
		s.execs.Add(1)
		stdin, _ := io.ReadAll(channel)
		s.recordStdin(stdin)
		s.executeCommand(channel, requests, message.Command, stdin)
		return
	}
}

func replySSHRequest(request *ssh.Request) bool {
	return request.Reply(true, nil) == nil
}

func (s *runSSHServer) executeCommand(channel ssh.Channel, requests <-chan *ssh.Request, command string, stdin []byte) {
	switch command {
	case runSuccessCommand:
		_, _ = channel.Write(append([]byte("stdout:"), stdin...))
		_, _ = channel.Stderr().Write(append([]byte("stderr:"), stdin...))
		s.sendExitStatus(channel, 0)
	case runFailureCommand:
		_, _ = channel.Write([]byte("failure-stdout"))
		_, _ = channel.Stderr().Write([]byte("failure-stderr"))
		s.sendExitStatus(channel, 23)
	case runCancelCommand:
		_, _ = channel.Write([]byte("cancel-partial-stdout"))
		_, _ = channel.Stderr().Write([]byte("cancel-partial-stderr"))
		s.cancelOnce.Do(func() { close(s.cancelStarted) })
		for range requests {
		}
	default:
		s.sendExitStatus(channel, 0)
	}
}

func (s *runSSHServer) sendExitStatus(channel ssh.Channel, code uint32) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, code)
	_, _ = channel.SendRequest("exit-status", false, payload)
}

func (s *runSSHServer) recordCommand(command string) {
	s.dataMu.Lock()
	s.commands = append(s.commands, command)
	s.dataMu.Unlock()
}

func (s *runSSHServer) recordStdin(stdin []byte) {
	s.dataMu.Lock()
	s.stdins = append(s.stdins, append([]byte(nil), stdin...))
	s.dataMu.Unlock()
}

func (s *runSSHServer) commandsSnapshot() []string {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *runSSHServer) stdinSnapshot() [][]byte {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	result := make([][]byte, len(s.stdins))
	for index := range s.stdins {
		result[index] = append([]byte(nil), s.stdins[index]...)
	}
	return result
}

func (s *runSSHServer) close() {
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

func runServerEndpoint(t *testing.T, server *runSSHServer) (string, int) {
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
