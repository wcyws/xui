package sshtransport_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/pem"
	stderrors "errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"golang.org/x/crypto/ssh"
)

const testSSHUser = "fixture-user"

var testSSHPassword = []byte("fixture-password")

type testSSHServer struct {
	listener net.Listener
	release  chan struct{}
	done     chan error
	ready    chan struct{}

	releaseOnce sync.Once
	connMu      sync.Mutex
	conn        net.Conn
}

func TestDialPasswordSuccessUsesExactEndpointAndVerifier(t *testing.T) {
	hostSigner := newTestSigner(t, 0x11)
	var observedUser string
	var observedMu sync.Mutex
	serverConfig := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			observedMu.Lock()
			observedUser = meta.User()
			observedMu.Unlock()
			if meta.User() != testSSHUser || !bytes.Equal(password, testSSHPassword) {
				return nil, stderrors.New("test password rejected")
			}
			return nil, nil
		},
	}
	serverConfig.AddHostKey(hostSigner)
	server := startTestSSHServer(t, serverConfig)

	endpoint := server.endpoint(t)
	var verifierCalls int
	verifier := func(hostPort string, remote net.Addr, algorithm string, marshaledKey []byte) error {
		verifierCalls++
		if hostPort != net.JoinHostPort(endpoint.Host, strconv.Itoa(endpoint.Port)) {
			return fmt.Errorf("unexpected host port")
		}
		if remote == nil {
			return fmt.Errorf("missing remote address")
		}
		if algorithm != hostSigner.PublicKey().Type() {
			return fmt.Errorf("unexpected host-key algorithm")
		}
		if !bytes.Equal(marshaledKey, hostSigner.PublicKey().Marshal()) {
			return fmt.Errorf("unexpected host key")
		}
		return nil
	}

	connection, err := sshtransport.NewDialer(verifier).Dial(
		context.Background(),
		endpoint,
		credentials.AuthMaterial{
			Username: testSSHUser,
			Password: append([]byte(nil), testSSHPassword...),
		},
	)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	if connection == nil {
		t.Fatal("Dial() returned a nil connection")
	}
	if verifierCalls != 1 {
		t.Fatalf("host-key verifier calls = %d, want 1", verifierCalls)
	}
	observedMu.Lock()
	gotUser := observedUser
	observedMu.Unlock()
	if gotUser != testSSHUser {
		t.Fatalf("server observed username %q, want exact %q", gotUser, testSSHUser)
	}
	closeConcurrentlyAndRepeatedly(t, connection)
}

func TestDialPrivateKeySuccess(t *testing.T) {
	hostSigner := newTestSigner(t, 0x31)
	clientPrivateKey := newTestPrivateKey(0x71)
	clientSigner, err := ssh.NewSignerFromKey(clientPrivateKey)
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	var observedUser string
	var observedMu sync.Mutex
	serverConfig := &ssh.ServerConfig{
		PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			observedMu.Lock()
			observedUser = meta.User()
			observedMu.Unlock()
			if meta.User() != testSSHUser {
				return nil, stderrors.New("test public-key username rejected")
			}
			if !bytes.Equal(key.Marshal(), clientSigner.PublicKey().Marshal()) {
				return nil, stderrors.New("test public key rejected")
			}
			return nil, nil
		},
	}
	serverConfig.AddHostKey(hostSigner)
	server := startTestSSHServer(t, serverConfig)
	endpoint := server.endpoint(t)

	verifier := func(hostPort string, remote net.Addr, algorithm string, marshaledKey []byte) error {
		if hostPort != net.JoinHostPort(endpoint.Host, strconv.Itoa(endpoint.Port)) {
			return fmt.Errorf("unexpected host port")
		}
		if remote == nil || algorithm != hostSigner.PublicKey().Type() {
			return fmt.Errorf("unexpected host-key metadata")
		}
		if !bytes.Equal(marshaledKey, hostSigner.PublicKey().Marshal()) {
			return fmt.Errorf("unexpected host key")
		}
		return nil
	}
	privateKeyPEM := marshalTestPrivateKey(t, clientPrivateKey)

	connection, err := sshtransport.NewDialer(verifier).Dial(
		context.Background(),
		endpoint,
		credentials.AuthMaterial{
			Username:   testSSHUser,
			PrivateKey: privateKeyPEM,
		},
	)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	if connection == nil {
		t.Fatal("Dial() returned a nil connection")
	}
	observedMu.Lock()
	gotUser := observedUser
	observedMu.Unlock()
	if gotUser != testSSHUser {
		t.Fatalf("server observed username %q, want exact %q", gotUser, testSSHUser)
	}
	if err := connection.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestDialHostKeyRejectionPreservesCause(t *testing.T) {
	hostSigner := newTestSigner(t, 0x41)
	serverConfig := &ssh.ServerConfig{
		PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) {
			return nil, nil
		},
	}
	serverConfig.AddHostKey(hostSigner)
	server := startTestSSHServer(t, serverConfig)
	endpoint := server.endpoint(t)
	hostKeyErr := stderrors.New("fixed host-key rejection")

	_, err := sshtransport.NewDialer(func(string, net.Addr, string, []byte) error {
		return hostKeyErr
	}).Dial(
		context.Background(),
		endpoint,
		credentials.AuthMaterial{Username: testSSHUser, Password: append([]byte(nil), testSSHPassword...)},
	)
	assertDomainError(t, err, sshtransport.CodeSSHAuth, hostKeyErr)
}

func TestDialServerAuthRejectionIsSSHAuth(t *testing.T) {
	hostSigner := newTestSigner(t, 0x51)
	serverAuthErr := stderrors.New("test server authentication rejected")
	serverConfig := &ssh.ServerConfig{
		PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) {
			return nil, serverAuthErr
		},
	}
	serverConfig.AddHostKey(hostSigner)
	server := startTestSSHServer(t, serverConfig)
	endpoint := server.endpoint(t)

	_, err := sshtransport.NewDialer(func(string, net.Addr, string, []byte) error {
		return nil
	}).Dial(
		context.Background(),
		endpoint,
		credentials.AuthMaterial{Username: testSSHUser, Password: append([]byte(nil), testSSHPassword...)},
	)
	assertDomainError(t, err, sshtransport.CodeSSHAuth, nil)
	if err != nil && bytes.Contains([]byte(err.Error()), testSSHPassword) {
		t.Fatalf("server-auth error contains password")
	}
}

func newTestPrivateKey(seed byte) ed25519.PrivateKey {
	seedBytes := make([]byte, ed25519.SeedSize)
	for index := range seedBytes {
		seedBytes[index] = seed + byte(index)
	}
	return ed25519.NewKeyFromSeed(seedBytes)
}

func newTestSigner(t *testing.T, seed byte) ssh.Signer {
	t.Helper()
	signer, err := ssh.NewSignerFromKey(newTestPrivateKey(seed))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	return signer
}

func marshalTestPrivateKey(t *testing.T, privateKey ed25519.PrivateKey) []byte {
	t.Helper()
	block, err := ssh.MarshalPrivateKey(privateKey, "fixture")
	if err != nil {
		t.Fatalf("MarshalPrivateKey() error = %v", err)
	}
	return pem.EncodeToMemory(block)
}

func startTestSSHServer(t *testing.T, config *ssh.ServerConfig) *testSSHServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &testSSHServer{
		listener: listener,
		release:  make(chan struct{}),
		done:     make(chan error, 1),
		ready:    make(chan struct{}),
	}
	t.Cleanup(server.close)
	go func() {
		raw, acceptErr := listener.Accept()
		if acceptErr != nil {
			server.done <- acceptErr
			return
		}
		server.connMu.Lock()
		server.conn = raw
		server.connMu.Unlock()
		serverConn, channels, requests, handshakeErr := ssh.NewServerConn(raw, config)
		if handshakeErr != nil {
			server.done <- handshakeErr
			return
		}
		close(server.ready)
		go func() {
			for channel := range channels {
				_ = channel.Reject(ssh.UnknownChannelType, "test server does not open channels")
			}
		}()
		go func() {
			for request := range requests {
				if request.WantReply {
					_ = request.Reply(true, nil)
				}
			}
		}()
		<-server.release
		server.done <- serverConn.Close()
	}()
	return server
}

func (s *testSSHServer) endpoint(t *testing.T) sshtransport.Endpoint {
	t.Helper()
	host, portText, err := net.SplitHostPort(s.listener.Addr().String())
	if err != nil {
		t.Fatalf("SplitHostPort() error = %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("Atoi() error = %v", err)
	}
	return sshtransport.Endpoint{Host: host, Port: port, ConnectTimeout: time.Second}
}

func (s *testSSHServer) close() {
	s.releaseOnce.Do(func() { close(s.release) })
	_ = s.listener.Close()
	s.connMu.Lock()
	conn := s.conn
	s.connMu.Unlock()
	if conn != nil {
		_ = conn.Close()
	}
	select {
	case <-s.done:
	case <-time.After(2 * time.Second):
	}
}

func assertDomainError(t *testing.T, err error, wantCode domainerrors.Code, wantCause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want %s", wantCode)
	}
	var domainErr *domainerrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("error type = %T, want wrapped domain error", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain error code = %s, want %s", domainErr.Code, wantCode)
	}
	if wantCause != nil && !stderrors.Is(err, wantCause) {
		t.Fatalf("errors.Is(error, cause) = false: %v", err)
	}
}

func closeConcurrentlyAndRepeatedly(t *testing.T, connection *sshtransport.SSHConnection) {
	t.Helper()
	const callers = 32
	results := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(callers)
	for range callers {
		go func() {
			defer group.Done()
			results <- connection.Close()
		}()
	}
	group.Wait()
	close(results)

	var first error
	index := 0
	for err := range results {
		if index == 0 {
			first = err
			index++
			continue
		}
		if !sameCloseResult(first, err) {
			t.Fatalf("concurrent Close() result %v differs from first result %v", err, first)
		}
		index++
	}
	if err := connection.Close(); !sameCloseResult(first, err) {
		t.Fatalf("repeated Close() result %v differs from first result %v", err, first)
	}
}

func sameCloseResult(first, next error) bool {
	if first == nil || next == nil {
		return first == nil && next == nil
	}
	return first.Error() == next.Error()
}
