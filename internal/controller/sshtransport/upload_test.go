package sshtransport

import (
	"bytes"
	"context"
	"encoding/binary"
	stderrors "errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pkg/sftp"
	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	"golang.org/x/crypto/ssh"
)

func TestConnectionManagerUploadHappyPathUsesPooledSSHAndExactRemoteContent(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{})
	_, node, manager := newUploadManager(t, server, "node-upload-happy")

	content := bytes.Repeat([]byte("upload-content\x00with-newline\n"), 4096)
	localPath := writeUploadSource(t, content)
	remotePath := "nested/exact target.bin"
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	result, err := manager.Upload(context.Background(), node.ID, localPath, remotePath)
	if err != nil {
		t.Fatalf("first Upload() error = %v", err)
	}
	assertUploadResult(t, result, int64(len(content)))
	got, err := os.ReadFile(filepath.Join(root, remotePath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("remote content differs from local content")
	}

	secondContent := []byte("second pooled upload\x00\n")
	secondLocalPath := writeUploadSource(t, secondContent)
	secondResult, err := manager.Upload(context.Background(), node.ID, secondLocalPath, "second.bin")
	if err != nil {
		t.Fatalf("second Upload() error = %v", err)
	}
	assertUploadResult(t, secondResult, int64(len(secondContent)))
	secondGot, err := os.ReadFile(filepath.Join(root, "second.bin"))
	if err != nil {
		t.Fatalf("ReadFile(second) error = %v", err)
	}
	if !bytes.Equal(secondGot, secondContent) {
		t.Fatalf("second remote content differs from local content")
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes = %d, want one pooled connection", got)
	}
	if got := server.sftpSessions.Load(); got != 2 {
		t.Fatalf("SFTP sessions = %d, want one per Upload call", got)
	}
}

func TestConnectionManagerUploadProviderFailurePreservesCause(t *testing.T) {
	providerErr := stderrors.New("fixed upload provider failure")
	manager := NewConnectionManager(
		&recordingManagerNodeRepository{err: providerErr},
		&recordingManagerAuthResolver{},
		controllernodes.NewHostKeyProvider(&recordingManagerHostKeyRepository{}),
		time.Second,
	)

	result, err := manager.Upload(context.Background(), "node-upload-provider", "local", "remote")
	if err != providerErr {
		t.Fatalf("Upload() error = %v, want unchanged provider error %v", err, providerErr)
	}
	if result.Bytes != 0 || result.BytesPerSecond != 0 {
		t.Fatalf("provider failure result = %#v, want zero bytes and rate", result)
	}
}

func TestConnectionManagerUploadLocalOpenFailureUsesSafeDiagnostics(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{})
	_, node, manager := newUploadManager(t, server, "node-upload-local-open")
	localPath := filepath.Join(t.TempDir(), "missing-local-secret.bin")
	remotePath := "remote-secret-target.bin"

	result, err := manager.Upload(context.Background(), node.ID, localPath, remotePath)
	assertUploadError(t, err, node.ID, uploadPhaseLocalOpen)
	if !stderrors.Is(err, os.ErrNotExist) {
		t.Fatalf("Upload() error = %v, want os.ErrNotExist cause", err)
	}
	if result.Bytes != 0 {
		t.Fatalf("local-open result bytes = %d, want 0", result.Bytes)
	}
	if strings.Contains(err.Error(), localPath) || strings.Contains(err.Error(), remotePath) {
		t.Fatalf("local-open error leaked a path: %v", err)
	}
}

func TestConnectionManagerUploadRemoteCreateFailurePreservesCauseAndPool(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{})
	_, node, manager := newUploadManager(t, server, "node-upload-remote-create")
	localPath := writeUploadSource(t, []byte("remote-create-source"))
	remotePath := "missing-directory/remote-secret-target.bin"

	result, err := manager.Upload(context.Background(), node.ID, localPath, remotePath)
	assertUploadError(t, err, node.ID, uploadPhaseRemoteCreate)
	if !stderrors.Is(err, os.ErrNotExist) {
		t.Fatalf("Upload() error = %v, want os.ErrNotExist cause", err)
	}
	if result.Bytes != 0 {
		t.Fatalf("remote-create result bytes = %d, want 0", result.Bytes)
	}
	if strings.Contains(err.Error(), remotePath) {
		t.Fatalf("remote-create error leaked remote path: %v", err)
	}

	validContent := []byte("pool remains usable")
	validResult, err := manager.Upload(context.Background(), node.ID, writeUploadSource(t, validContent), "after-create-failure.bin")
	if err != nil {
		t.Fatalf("Upload() after remote-create failure error = %v", err)
	}
	assertUploadResult(t, validResult, int64(len(validContent)))
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after remote-create failure = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerUploadCopyFailureReturnsReadBytesAndKeepsPool(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{copyFailAfterWrites: 1})
	_, node, manager := newUploadManager(t, server, "node-upload-copy-failure")

	content := bytes.Repeat([]byte("copy-failure-content"), 8192)
	result, err := manager.Upload(
		context.Background(),
		node.ID,
		writeUploadSource(t, content),
		"copy-failure.bin",
	)
	assertUploadError(t, err, node.ID, uploadPhaseCopy)
	// The library may read this entire short file before the remote error.
	// A full read count must still return the actual copy failure above.
	if result.Bytes <= 0 || result.Bytes > int64(len(content)) {
		t.Fatalf("copy-failure read bytes = %d, want within (0,%d]", result.Bytes, len(content))
	}

	validContent := []byte("pool after copy failure")
	validResult, err := manager.Upload(context.Background(), node.ID, writeUploadSource(t, validContent), "after-copy-failure.bin")
	if err != nil {
		t.Fatalf("Upload() after copy failure error = %v", err)
	}
	assertUploadResult(t, validResult, int64(len(validContent)))
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after copy failure = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerUploadRemoteCloseFailureReturnsCopiedBytesAndKeepsPool(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{failRemoteClose: true})
	_, node, manager := newUploadManager(t, server, "node-upload-remote-close")

	content := []byte("remote-close-content\x00\n")
	remotePath := "remote-close.bin"
	result, err := manager.Upload(context.Background(), node.ID, writeUploadSource(t, content), remotePath)
	assertUploadError(t, err, node.ID, uploadPhaseRemoteClose)
	if result.Bytes != int64(len(content)) {
		t.Fatalf("remote-close bytes = %d, want copied bytes %d", result.Bytes, len(content))
	}
	if got, readErr := os.ReadFile(filepath.Join(root, remotePath)); readErr != nil || !bytes.Equal(got, content) {
		t.Fatalf("remote-close remote file = (%q, %v), want exact content", got, readErr)
	}

	validContent := []byte("pool after remote close failure")
	validResult, err := manager.Upload(context.Background(), node.ID, writeUploadSource(t, validContent), "after-remote-close-failure.bin")
	if err != nil {
		t.Fatalf("Upload() after remote-close failure error = %v", err)
	}
	assertUploadResult(t, validResult, int64(len(validContent)))
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after remote-close failure = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerUploadCancellationReturnsReadBytesCauseAndKeepsPool(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{delayWriteResponse: 2})
	_, node, manager := newUploadManager(t, server, "node-upload-cancel")

	content := bytes.Repeat([]byte("cancellation-content"), 8192)
	localPath := writeUploadSource(t, content)
	cancelCause := stderrors.New("fixed upload cancellation cause")
	cancelCtx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	resultCh := make(chan struct {
		result TransferResult
		err    error
	}, 1)
	go func() {
		result, err := manager.Upload(cancelCtx, node.ID, localPath, "cancel.bin")
		resultCh <- struct {
			result TransferResult
			err    error
		}{result: result, err: err}
	}()

	server.waitForDelayedWrite(t)
	cancel(cancelCause)
	server.releaseDelayedWrite()

	var canceled struct {
		result TransferResult
		err    error
	}
	select {
	case canceled = <-resultCh:
	case <-time.After(time.Second):
		t.Fatal("Upload() did not return promptly after cancellation")
	}
	assertUploadError(t, canceled.err, node.ID, uploadPhaseCopy)
	if !stderrors.Is(canceled.err, cancelCause) {
		t.Fatalf("canceled error = %v, want cancellation cause %v", canceled.err, cancelCause)
	}
	if canceled.result.Bytes <= 0 || canceled.result.Bytes > int64(len(content)) {
		t.Fatalf("canceled read bytes = %d, want within (0,%d]", canceled.result.Bytes, len(content))
	}

	validContent := []byte("pool after cancellation")
	validResult, err := manager.Upload(context.Background(), node.ID, writeUploadSource(t, validContent), "after-cancel.bin")
	if err != nil {
		t.Fatalf("Upload() after cancellation error = %v", err)
	}
	assertUploadResult(t, validResult, int64(len(validContent)))
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after cancellation = %d, want one pooled connection", got)
	}
}

func assertUploadResult(t *testing.T, result TransferResult, wantBytes int64) {
	t.Helper()
	if result.Bytes != wantBytes {
		t.Fatalf("Upload() bytes = %d, want %d", result.Bytes, wantBytes)
	}
	if result.Duration <= 0 {
		t.Fatalf("Upload() duration = %s, want positive duration", result.Duration)
	}
	if result.Bytes == 0 && result.BytesPerSecond != 0 {
		t.Fatalf("Upload() zero-byte rate = %f, want 0", result.BytesPerSecond)
	}
	if result.Bytes > 0 && result.BytesPerSecond <= 0 {
		t.Fatalf("Upload() bytes per second = %f, want positive rate", result.BytesPerSecond)
	}
}

func assertUploadError(t *testing.T, err error, nodeID, phase string) *domainerrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("Upload() error = nil, want SSH_UPLOAD/%s", phase)
	}
	var domainErr *domainerrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("Upload() error type = %T, want *DomainError", err)
	}
	if domainErr.Code != CodeSSHUpload {
		t.Fatalf("Upload() error code = %s, want %s", domainErr.Code, CodeSSHUpload)
	}
	if domainErr.Op != uploadOperation {
		t.Fatalf("Upload() error operation = %q, want %q", domainErr.Op, uploadOperation)
	}
	wantContext := []domainerrors.KeyValue{
		{Key: "event", Value: uploadEvent},
		{Key: "phase", Value: phase},
		{Key: "node_id", Value: nodeID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("Upload() error context = %#v, want %#v", domainErr.Context, wantContext)
	}
	return domainErr
}

func writeUploadSource(t *testing.T, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "source.bin")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

func newUploadManager(t *testing.T, server *uploadSSHServer, nodeID string) (*recordingManagerNodeRepository, controllernodes.Node, *ConnectionManager) {
	t.Helper()
	host, port := uploadServerEndpoint(t, server)
	node := controllernodes.Node{
		ID:           nodeID,
		Alias:        nodeID,
		Host:         host,
		SSHPort:      port,
		CredentialID: nodeID + "-credential",
	}
	nodeRepository := &recordingManagerNodeRepository{node: node}
	manager := NewConnectionManager(
		nodeRepository,
		&recordingManagerAuthResolver{material: managerAuthMaterial()},
		controllernodes.NewHostKeyProvider(&recordingManagerHostKeyRepository{credentialID: node.CredentialID}),
		time.Second,
	)
	t.Cleanup(func() {
		if err := manager.Close(); err != nil {
			t.Errorf("ConnectionManager.Close() error = %v", err)
		}
	})
	return nodeRepository, node, manager
}

type uploadSSHServerOptions struct {
	copyFailAfterWrites int
	failRemoteClose     bool
	delayWriteResponse  int
}

type uploadSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
	root     string
	options  uploadSSHServerOptions

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	sessionGroup sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn

	handshakes   atomic.Int32
	sftpSessions atomic.Int32
	faultUsed    atomic.Bool

	delayedWriteSeen chan struct{}
	releaseWrite     chan struct{}
	delayedWriteOnce sync.Once
	releaseWriteOnce sync.Once
	closeOnce        sync.Once
}

func startUploadSSHServer(t *testing.T, root string, options uploadSSHServerOptions) *uploadSSHServer {
	t.Helper()
	hostSigner, err := ssh.NewSignerFromKey(fixturePrivateKey(0x75))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != "manager-user" || !bytes.Equal(password, []byte("manager-password")) {
				return nil, stderrors.New("upload test password rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(hostSigner)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &uploadSSHServer{
		listener: listener,
		config:   config,
		root:     root,
		options:  options,
	}
	if options.delayWriteResponse > 0 {
		server.delayedWriteSeen = make(chan struct{})
		server.releaseWrite = make(chan struct{})
	}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *uploadSSHServer) accept() {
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

func (s *uploadSSHServer) handleConnection(raw net.Conn) {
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
			_ = newChannel.Reject(ssh.UnknownChannelType, "upload test supports sessions only")
			continue
		}
		channel, sessionRequests, err := newChannel.Accept()
		if err != nil {
			continue
		}
		s.sessionGroup.Add(1)
		s.sftpSessions.Add(1)
		go func() {
			defer s.sessionGroup.Done()
			s.handleSession(channel, sessionRequests)
		}()
	}
}

func (s *uploadSSHServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
	defer channel.Close()
	for request := range requests {
		if request.Type != "subsystem" {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
			continue
		}
		var payload struct {
			Name string
		}
		if err := ssh.Unmarshal(request.Payload, &payload); err != nil || payload.Name != "sftp" {
			if request.WantReply {
				_ = request.Reply(false, nil)
			}
			return
		}
		if request.WantReply && request.Reply(true, nil) != nil {
			return
		}
		connection := newUploadSFTPConn(channel, s)
		server, err := sftp.NewServer(connection, sftp.WithServerWorkingDirectory(s.root))
		if err == nil {
			_ = server.Serve()
		}
		return
	}
}

func (s *uploadSSHServer) waitForDelayedWrite(t *testing.T) {
	t.Helper()
	select {
	case <-s.delayedWriteSeen:
	case <-time.After(time.Second):
		t.Fatal("SFTP write response was not delayed")
	}
}

func (s *uploadSSHServer) releaseDelayedWrite() {
	if s.releaseWrite == nil {
		return
	}
	s.releaseWriteOnce.Do(func() { close(s.releaseWrite) })
}

func (s *uploadSSHServer) close() {
	s.closeOnce.Do(func() {
		s.releaseDelayedWrite()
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

func uploadServerEndpoint(t *testing.T, server *uploadSSHServer) (string, int) {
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

type uploadSFTPConn struct {
	channel      ssh.Channel
	server       *uploadSSHServer
	faultEnabled bool

	mu                 sync.Mutex
	incoming           uploadSFTPFrameObserver
	outgoing           uploadSFTPFrameObserver
	writeResponses     int
	remoteClosePending bool
	writeBlockOnce     sync.Once
}

func newUploadSFTPConn(channel ssh.Channel, server *uploadSSHServer) *uploadSFTPConn {
	faultEnabled := false
	if server.options.copyFailAfterWrites > 0 || server.options.failRemoteClose || server.options.delayWriteResponse > 0 {
		faultEnabled = server.faultUsed.CompareAndSwap(false, true)
	}
	return &uploadSFTPConn{channel: channel, server: server, faultEnabled: faultEnabled}
}

func (c *uploadSFTPConn) Read(p []byte) (int, error) {
	n, err := c.channel.Read(p)
	if n > 0 {
		for _, packetType := range c.incoming.packetTypes(p[:n]) {
			if c.faultEnabled && packetType == uploadSFTPClientClose && c.server.options.failRemoteClose {
				c.mu.Lock()
				c.remoteClosePending = true
				c.mu.Unlock()
			}
		}
	}
	return n, err
}

func (c *uploadSFTPConn) Write(p []byte) (int, error) {
	shouldFail := false
	shouldDelay := false
	c.mu.Lock()
	for _, packetType := range c.outgoing.packetTypes(p) {
		if c.remoteClosePending {
			shouldFail = true
			continue
		}
		if packetType != uploadSFTPStatus {
			continue
		}
		c.writeResponses++
		if c.faultEnabled && c.server.options.copyFailAfterWrites > 0 && c.writeResponses > c.server.options.copyFailAfterWrites {
			shouldFail = true
		}
		if c.faultEnabled && c.server.options.delayWriteResponse == c.writeResponses {
			shouldDelay = true
		}
	}
	c.mu.Unlock()

	if shouldFail {
		_ = c.channel.Close()
		return 0, io.ErrClosedPipe
	}
	if shouldDelay {
		c.writeBlockOnce.Do(func() { close(c.server.delayedWriteSeen) })
		<-c.server.releaseWrite
	}
	return c.channel.Write(p)
}

func (c *uploadSFTPConn) Close() error {
	return c.channel.Close()
}

type uploadSFTPFrameObserver struct {
	buffer []byte
}

func (o *uploadSFTPFrameObserver) packetTypes(data []byte) []byte {
	o.buffer = append(o.buffer, data...)
	var packetTypes []byte
	for len(o.buffer) >= 4 {
		length := int(binary.BigEndian.Uint32(o.buffer[:4]))
		if length < 1 || length > 16<<20 {
			o.buffer = nil
			break
		}
		if len(o.buffer) < 4+length {
			break
		}
		packetTypes = append(packetTypes, o.buffer[4])
		o.buffer = o.buffer[4+length:]
	}
	return packetTypes
}

const (
	uploadSFTPStatus      = byte(101)
	uploadSFTPClientClose = byte(4)
)
