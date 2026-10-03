package nodes_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/binary"
	stderrors "errors"
	"io"
	"net"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/app"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	"golang.org/x/crypto/ssh"
)

const (
	nodeSSHIntegrationUser     = "node-ssh-test-user"
	nodeSSHIntegrationPassword = "node-ssh-test-password"
)

func TestNodeSSHTesterRealPersistedNodeCredentialHostKeyAndRunChain(t *testing.T) {
	server := startNodeSSHIntegrationServer(t)
	db, node, manager := newNodeSSHIntegrationManager(t, server, "node-test-integration")

	result, err := controllernodes.NewNodeSSHTester(nodeSSHRunAdapter{manager: manager}, manager).TestNodeSSH(context.Background(), node.ID)
	if err != nil {
		t.Fatalf("TestNodeSSH() error = %v", err)
	}
	wantResult := controllernodes.SSHTestResult{
		DNS:       true,
		Connect:   true,
		Auth:      true,
		Command:   true,
		Uname:     []byte("Linux node-ssh-test\n"),
		OSRelease: []byte("ID=debian\nVERSION_ID=12\n"),
	}
	if !reflect.DeepEqual(result, wantResult) {
		t.Fatalf("TestNodeSSH() = %#v, want %#v", result, wantResult)
	}

	if got := server.commandsSnapshot(); !reflect.DeepEqual(got, []string{"true", "uname", "cat /etc/os-release"}) {
		t.Fatalf("remote commands = %#v, want fixed read-only sequence", got)
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes = %d, want one authenticated pooled connection", got)
	}
	if got := server.execs.Load(); got != 3 {
		t.Fatalf("remote execs = %d, want one per fixed command", got)
	}

	var algorithm string
	var publicKey []byte
	var fingerprint string
	if err := db.QueryRow(`SELECT algorithm, public_key, fingerprint FROM node_ssh_host_keys WHERE node_id = ?`, node.ID).Scan(&algorithm, &publicKey, &fingerprint); err != nil {
		t.Fatalf("persisted host-key query error = %v", err)
	}
	if algorithm != server.signer.PublicKey().Type() || !bytes.Equal(publicKey, server.signer.PublicKey().Marshal()) || fingerprint != ssh.FingerprintSHA256(server.signer.PublicKey()) {
		t.Fatalf("persisted host key = algorithm %q/fingerprint %q/key %x, want server host key", algorithm, fingerprint, publicKey)
	}
}

type nodeSSHRunAdapter struct {
	manager *sshtransport.ConnectionManager
}

func (a nodeSSHRunAdapter) Run(ctx context.Context, nodeID, command string, stdin []byte) (controllernodes.SSHCommandResult, error) {
	result, err := a.manager.Run(ctx, nodeID, command, stdin)
	return controllernodes.SSHCommandResult{Stdout: result.Stdout, ExitCode: result.ExitCode}, err
}

func newNodeSSHIntegrationManager(t *testing.T, server *nodeSSHIntegrationServer, nodeID string) (*sql.DB, controllernodes.Node, *sshtransport.ConnectionManager) {
	t.Helper()
	db, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        filepath.Join(t.TempDir(), "node-ssh-test.db"),
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("OpenControllerDB() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := app.RunControllerMigrations(context.Background(), db); err != nil {
		t.Fatalf("RunControllerMigrations() error = %v", err)
	}

	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x4a}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	codec := codecResult.Value()
	encryptedResult := codec.Encode([]byte(nodeSSHIntegrationPassword))
	if encryptedResult.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encryptedResult.Err())
	}
	credentialID := nodeID + "-credential"
	credentialRepository := storecredentials.NewRepository(db, storecore.NewTransactor(db))
	if _, err := credentialRepository.Create(context.Background(), controllercredentials.SSHCredential{
		ID:              credentialID,
		Name:            credentialID,
		Kind:            controllercredentials.CredentialKindPassword,
		Username:        nodeSSHIntegrationUser,
		EncryptedSecret: encryptedResult.Value(),
	}); err != nil {
		t.Fatalf("credential Repository.Create() error = %v", err)
	}

	host, port := nodeSSHIntegrationServerEndpoint(t, server)
	nodeRepository := storenodes.NewRepository(db, storecore.NewTransactor(db))
	node, err := controllernodes.NewNodeCreator(nodeRepository).CreateNode(context.Background(), controllernodes.CreateNodeInput{
		Alias:      nodeID,
		Host:       host,
		Port:       port,
		Credential: credentialID,
	})
	if err != nil {
		t.Fatalf("NodeCreator.CreateNode() error = %v", err)
	}

	manager := sshtransport.NewConnectionManager(
		storenodes.NewRepository(db, nil),
		controllercredentials.NewAuthResolver(storecredentials.NewRepository(db, nil), codec),
		controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db))),
		time.Second,
	)
	t.Cleanup(func() { _ = manager.Close() })
	return db, node, manager
}

type nodeSSHIntegrationServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
	signer   ssh.Signer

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

func startNodeSSHIntegrationServer(t *testing.T) *nodeSSHIntegrationServer {
	t.Helper()
	signer, err := ssh.NewSignerFromKey(nodeSSHIntegrationPrivateKey(0x72))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != nodeSSHIntegrationUser || !bytes.Equal(password, []byte(nodeSSHIntegrationPassword)) {
				return nil, stderrors.New("node SSH integration authentication rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &nodeSSHIntegrationServer{listener: listener, config: config, signer: signer}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *nodeSSHIntegrationServer) accept() {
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

func (s *nodeSSHIntegrationServer) handleConnection(raw net.Conn) {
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
			_ = newChannel.Reject(ssh.UnknownChannelType, "node SSH integration supports sessions only")
			continue
		}
		channel, sessionRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		s.sessionGroup.Add(1)
		go func() {
			defer s.sessionGroup.Done()
			s.handleSession(channel, sessionRequests)
		}()
	}
}

func (s *nodeSSHIntegrationServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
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
		s.execs.Add(1)
		_, _ = io.ReadAll(channel)
		s.executeCommand(channel, message.Command)
		return
	}
}

func (s *nodeSSHIntegrationServer) executeCommand(channel ssh.Channel, command string) {
	var stdout string
	switch command {
	case "true":
	case "uname":
		stdout = "Linux node-ssh-test\n"
	case "cat /etc/os-release":
		stdout = "ID=debian\nVERSION_ID=12\n"
	default:
		_, _ = channel.Stderr().Write([]byte("unexpected command"))
		s.sendExitStatus(channel, 1)
		return
	}
	_, _ = channel.Write([]byte(stdout))
	s.sendExitStatus(channel, 0)
}

func (s *nodeSSHIntegrationServer) sendExitStatus(channel ssh.Channel, code uint32) {
	payload := make([]byte, 4)
	binary.BigEndian.PutUint32(payload, code)
	_, _ = channel.SendRequest("exit-status", false, payload)
}

func (s *nodeSSHIntegrationServer) recordCommand(command string) {
	s.dataMu.Lock()
	s.commands = append(s.commands, command)
	s.dataMu.Unlock()
}

func (s *nodeSSHIntegrationServer) commandsSnapshot() []string {
	s.dataMu.Lock()
	defer s.dataMu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *nodeSSHIntegrationServer) close() {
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

func nodeSSHIntegrationServerEndpoint(t *testing.T, server *nodeSSHIntegrationServer) (string, int) {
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

func nodeSSHIntegrationPrivateKey(seed byte) ed25519.PrivateKey {
	seedBytes := make([]byte, ed25519.SeedSize)
	for index := range seedBytes {
		seedBytes[index] = seed + byte(index)
	}
	return ed25519.NewKeyFromSeed(seedBytes)
}
