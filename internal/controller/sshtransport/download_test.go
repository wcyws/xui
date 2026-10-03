package sshtransport

import (
	"bytes"
	"context"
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

func TestConnectionManagerDownloadHappyPathUsesPooledSSHAndExactLocalContent(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{})
	_, node, manager := newUploadManager(t, server, "node-download-happy")

	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	content := bytes.Repeat([]byte("download-content\x00with-newline\n"), 4096)
	remotePath := "nested/exact source.bin"
	if err := os.WriteFile(filepath.Join(root, remotePath), content, 0o600); err != nil {
		t.Fatalf("WriteFile(remote) error = %v", err)
	}
	localPath := filepath.Join(t.TempDir(), "exact destination.bin")
	if err := os.WriteFile(localPath, bytes.Repeat([]byte("old destination"), 32), 0o600); err != nil {
		t.Fatalf("WriteFile(local) error = %v", err)
	}

	result, err := manager.Download(context.Background(), node.ID, remotePath, localPath)
	if err != nil {
		t.Fatalf("first Download() error = %v", err)
	}
	assertDownloadResult(t, result, int64(len(content)))
	assertDownloadFile(t, localPath, content)

	negativeContent := []byte("different length and different bytes\x00\n")
	negativeRemotePath := "nested/negative-control.bin"
	if err := os.WriteFile(filepath.Join(root, negativeRemotePath), negativeContent, 0o600); err != nil {
		t.Fatalf("WriteFile(negative remote) error = %v", err)
	}
	negativeLocalPath := filepath.Join(t.TempDir(), "negative destination.bin")
	negativeResult, err := manager.Download(context.Background(), node.ID, negativeRemotePath, negativeLocalPath)
	if err != nil {
		t.Fatalf("second Download() error = %v", err)
	}
	assertDownloadResult(t, negativeResult, int64(len(negativeContent)))
	assertDownloadFile(t, negativeLocalPath, negativeContent)
	if bytes.Equal(content, negativeContent) || len(content) == len(negativeContent) {
		t.Fatal("negative control did not use distinct content and length")
	}

	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes = %d, want one pooled connection", got)
	}
	if got := server.sftpSessions.Load(); got != 2 {
		t.Fatalf("SFTP sessions = %d, want one per Download call", got)
	}
}

func TestConnectionManagerDownloadProviderFailureReturnsUnchangedError(t *testing.T) {
	providerErr := stderrors.New("fixed download provider failure")
	manager := NewConnectionManager(
		&recordingManagerNodeRepository{err: providerErr},
		&recordingManagerAuthResolver{},
		controllernodes.NewHostKeyProvider(&recordingManagerHostKeyRepository{}),
		time.Second,
	)

	result, err := manager.Download(context.Background(), "node-download-provider", "remote", "local")
	if err != providerErr {
		t.Fatalf("Download() error = %v, want unchanged provider error %v", err, providerErr)
	}
	if result.Bytes != 0 || result.BytesPerSecond != 0 {
		t.Fatalf("provider failure result = %#v, want zero bytes and rate", result)
	}
}

func TestConnectionManagerDownloadRemoteOpenFailureLeavesLocalUntouched(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{})
	_, node, manager := newUploadManager(t, server, "node-download-remote-open")
	remotePath := "missing/remote-secret.bin"
	localPath := filepath.Join(t.TempDir(), "local-secret.bin")
	sentinel := bytes.Repeat([]byte("caller-owned destination"), 32)
	if err := os.WriteFile(localPath, sentinel, 0o600); err != nil {
		t.Fatalf("WriteFile(local) error = %v", err)
	}

	result, err := manager.Download(context.Background(), node.ID, remotePath, localPath)
	assertDownloadError(t, err, node.ID, downloadPhaseRemoteOpen, remotePath, localPath)
	if !stderrors.Is(err, os.ErrNotExist) {
		t.Fatalf("Download() error = %v, want os.ErrNotExist cause", err)
	}
	if result.Bytes != 0 {
		t.Fatalf("remote-open result bytes = %d, want 0", result.Bytes)
	}
	assertDownloadFile(t, localPath, sentinel)

	validContent := []byte("pool after remote-open failure")
	validRemotePath := "valid-after-remote-open.bin"
	if err := os.WriteFile(filepath.Join(root, validRemotePath), validContent, 0o600); err != nil {
		t.Fatalf("WriteFile(valid remote) error = %v", err)
	}
	validLocalPath := filepath.Join(t.TempDir(), "valid-after-remote-open.bin")
	validResult, err := manager.Download(context.Background(), node.ID, validRemotePath, validLocalPath)
	if err != nil {
		t.Fatalf("Download() after remote-open failure error = %v", err)
	}
	assertDownloadResult(t, validResult, int64(len(validContent)))
	assertDownloadFile(t, validLocalPath, validContent)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after remote-open failure = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerDownloadLocalOpenFailurePreservesDestinationAndPool(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{})
	_, node, manager := newUploadManager(t, server, "node-download-local-open")
	remotePath := "local-open-source.bin"
	remoteContent := []byte("remote content for local-open failure")
	if err := os.WriteFile(filepath.Join(root, remotePath), remoteContent, 0o600); err != nil {
		t.Fatalf("WriteFile(remote) error = %v", err)
	}
	localPath := filepath.Join(t.TempDir(), "missing-parent", "local-secret.bin")

	result, err := manager.Download(context.Background(), node.ID, remotePath, localPath)
	assertDownloadError(t, err, node.ID, downloadPhaseLocalOpen, remotePath, localPath)
	if !stderrors.Is(err, os.ErrNotExist) {
		t.Fatalf("Download() error = %v, want os.ErrNotExist cause", err)
	}
	if result.Bytes != 0 {
		t.Fatalf("local-open result bytes = %d, want 0", result.Bytes)
	}
	if _, statErr := os.Stat(localPath); !stderrors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("local destination stat error = %v, want os.ErrNotExist", statErr)
	}

	validContent := []byte("pool after local-open failure")
	validRemotePath := "valid-after-local-open.bin"
	if err := os.WriteFile(filepath.Join(root, validRemotePath), validContent, 0o600); err != nil {
		t.Fatalf("WriteFile(valid remote) error = %v", err)
	}
	validLocalPath := filepath.Join(t.TempDir(), "valid-after-local-open.bin")
	validResult, err := manager.Download(context.Background(), node.ID, validRemotePath, validLocalPath)
	if err != nil {
		t.Fatalf("Download() after local-open failure error = %v", err)
	}
	assertDownloadResult(t, validResult, int64(len(validContent)))
	assertDownloadFile(t, validLocalPath, validContent)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after local-open failure = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerDownloadCopyFailureReturnsPartialAndKeepsPool(t *testing.T) {
	root := t.TempDir()
	server := startDownloadSSHServer(t, root, downloadSSHServerOptions{failAfterDataPackets: 1})
	node, manager := newDownloadManager(t, server, "node-download-copy")
	content := bytes.Repeat([]byte("copy-failure-content\x00\n"), 8192)
	remotePath := "copy-failure-source.bin"
	if err := os.WriteFile(filepath.Join(root, remotePath), content, 0o600); err != nil {
		t.Fatalf("WriteFile(remote) error = %v", err)
	}
	localPath := filepath.Join(t.TempDir(), "copy-failure-destination.bin")

	result, err := manager.Download(context.Background(), node.ID, remotePath, localPath)
	assertDownloadError(t, err, node.ID, downloadPhaseCopy, remotePath, localPath)
	if result.Bytes <= 0 || result.Bytes >= int64(len(content)) {
		t.Fatalf("copy-failure bytes = %d, want a positive partial result below %d", result.Bytes, len(content))
	}
	assertDownloadFile(t, localPath, content[:result.Bytes])

	validContent := []byte("pool after copy failure")
	validRemotePath := "valid-after-copy-failure.bin"
	if err := os.WriteFile(filepath.Join(root, validRemotePath), validContent, 0o600); err != nil {
		t.Fatalf("WriteFile(valid remote) error = %v", err)
	}
	validLocalPath := filepath.Join(t.TempDir(), "valid-after-copy-failure.bin")
	validResult, err := manager.Download(context.Background(), node.ID, validRemotePath, validLocalPath)
	if err != nil {
		t.Fatalf("Download() after copy failure error = %v", err)
	}
	assertDownloadResult(t, validResult, int64(len(validContent)))
	assertDownloadFile(t, validLocalPath, validContent)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after copy failure = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerDownloadCancellationReturnsPartialCauseAndKeepsPool(t *testing.T) {
	root := t.TempDir()
	server := startDownloadSSHServer(t, root, downloadSSHServerOptions{delayDataPacket: 2})
	node, manager := newDownloadManager(t, server, "node-download-cancel")
	content := bytes.Repeat([]byte("cancellation-content\x00\n"), 8192)
	remotePath := "cancellation-source.bin"
	if err := os.WriteFile(filepath.Join(root, remotePath), content, 0o600); err != nil {
		t.Fatalf("WriteFile(remote) error = %v", err)
	}
	localPath := filepath.Join(t.TempDir(), "cancellation-destination.bin")
	cancelCause := stderrors.New("fixed download cancellation cause")
	cancelCtx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	resultCh := make(chan struct {
		result TransferResult
		err    error
	}, 1)
	go func() {
		result, err := manager.Download(cancelCtx, node.ID, remotePath, localPath)
		resultCh <- struct {
			result TransferResult
			err    error
		}{result: result, err: err}
	}()

	server.waitForDelayedData(t)
	cancel(cancelCause)
	server.releaseDelayedData()

	var canceled struct {
		result TransferResult
		err    error
	}
	select {
	case canceled = <-resultCh:
	case <-time.After(time.Second):
		t.Fatal("Download() did not return promptly after cancellation")
	}
	assertDownloadError(t, canceled.err, node.ID, downloadPhaseCopy, remotePath, localPath)
	if !stderrors.Is(canceled.err, cancelCause) {
		t.Fatalf("canceled error = %v, want cancellation cause %v", canceled.err, cancelCause)
	}
	if canceled.result.Bytes <= 0 || canceled.result.Bytes >= int64(len(content)) {
		t.Fatalf("canceled bytes = %d, want a positive partial result below %d", canceled.result.Bytes, len(content))
	}
	assertDownloadFile(t, localPath, content[:canceled.result.Bytes])

	validContent := []byte("pool after cancellation")
	validRemotePath := "valid-after-cancel.bin"
	if err := os.WriteFile(filepath.Join(root, validRemotePath), validContent, 0o600); err != nil {
		t.Fatalf("WriteFile(valid remote) error = %v", err)
	}
	validLocalPath := filepath.Join(t.TempDir(), "valid-after-cancel.bin")
	validResult, err := manager.Download(context.Background(), node.ID, validRemotePath, validLocalPath)
	if err != nil {
		t.Fatalf("Download() after cancellation error = %v", err)
	}
	assertDownloadResult(t, validResult, int64(len(validContent)))
	assertDownloadFile(t, validLocalPath, validContent)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after cancellation = %d, want one pooled connection", got)
	}
}

func TestConnectionManagerDownloadRemoteCloseFailureReturnsCopiedBytesAndKeepsPool(t *testing.T) {
	root := t.TempDir()
	server := startUploadSSHServer(t, root, uploadSSHServerOptions{failRemoteClose: true})
	_, node, manager := newUploadManager(t, server, "node-download-remote-close")
	content := []byte("remote-close-content\x00\n")
	remotePath := "remote-close-source.bin"
	if err := os.WriteFile(filepath.Join(root, remotePath), content, 0o600); err != nil {
		t.Fatalf("WriteFile(remote) error = %v", err)
	}
	localPath := filepath.Join(t.TempDir(), "remote-close-destination.bin")

	result, err := manager.Download(context.Background(), node.ID, remotePath, localPath)
	assertDownloadError(t, err, node.ID, downloadPhaseRemoteClose, remotePath, localPath)
	if result.Bytes != int64(len(content)) {
		t.Fatalf("remote-close bytes = %d, want copied bytes %d", result.Bytes, len(content))
	}
	assertDownloadFile(t, localPath, content)

	validContent := []byte("pool after remote close failure")
	validRemotePath := "valid-after-remote-close.bin"
	if err := os.WriteFile(filepath.Join(root, validRemotePath), validContent, 0o600); err != nil {
		t.Fatalf("WriteFile(valid remote) error = %v", err)
	}
	validLocalPath := filepath.Join(t.TempDir(), "valid-after-remote-close.bin")
	validResult, err := manager.Download(context.Background(), node.ID, validRemotePath, validLocalPath)
	if err != nil {
		t.Fatalf("Download() after remote-close failure error = %v", err)
	}
	assertDownloadResult(t, validResult, int64(len(validContent)))
	assertDownloadFile(t, validLocalPath, validContent)
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("SSH handshakes after remote-close failure = %d, want one pooled connection", got)
	}
}

func assertDownloadResult(t *testing.T, result TransferResult, wantBytes int64) {
	t.Helper()
	if result.Bytes != wantBytes {
		t.Fatalf("Download() bytes = %d, want %d", result.Bytes, wantBytes)
	}
	if result.Duration <= 0 {
		t.Fatalf("Download() duration = %s, want positive duration", result.Duration)
	}
	if result.Bytes == 0 && result.BytesPerSecond != 0 {
		t.Fatalf("Download() zero-byte rate = %f, want 0", result.BytesPerSecond)
	}
	if result.Bytes > 0 && result.BytesPerSecond <= 0 {
		t.Fatalf("Download() bytes per second = %f, want positive rate", result.BytesPerSecond)
	}
}

func assertDownloadFile(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("downloaded file %q = %d bytes, want exact %d bytes", path, len(got), len(want))
	}
}

func assertDownloadError(t *testing.T, err error, nodeID, phase, remotePath, localPath string) *domainerrors.DomainError {
	t.Helper()
	if err == nil {
		t.Fatalf("Download() error = nil, want SSH_DOWNLOAD/%s", phase)
	}
	var domainErr *domainerrors.DomainError
	if !stderrors.As(err, &domainErr) {
		t.Fatalf("Download() error type = %T, want *DomainError", err)
	}
	if domainErr.Code != CodeSSHDownload {
		t.Fatalf("Download() error code = %s, want %s", domainErr.Code, CodeSSHDownload)
	}
	if domainErr.Op != downloadOperation {
		t.Fatalf("Download() error operation = %q, want %q", domainErr.Op, downloadOperation)
	}
	wantContext := []domainerrors.KeyValue{
		{Key: "event", Value: downloadEvent},
		{Key: "phase", Value: phase},
		{Key: "node_id", Value: nodeID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("Download() error context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if domainErr.Err == nil {
		t.Fatalf("Download() error cause = nil, want preserved cause")
	}
	if strings.Contains(err.Error(), remotePath) || strings.Contains(err.Error(), localPath) {
		t.Fatalf("Download() error leaked a path: %v", err)
	}
	return domainErr
}

type downloadSSHServerOptions struct {
	failAfterDataPackets int
	delayDataPacket      int
}

type downloadSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig
	root     string
	options  downloadSSHServerOptions

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	sessionGroup sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn

	handshakes   atomic.Int32
	sftpSessions atomic.Int32
	faultUsed    atomic.Bool

	delayedDataSeen chan struct{}
	releaseData     chan struct{}
	delayedDataOnce sync.Once
	releaseDataOnce sync.Once
	closeOnce       sync.Once
}

func startDownloadSSHServer(t *testing.T, root string, options downloadSSHServerOptions) *downloadSSHServer {
	t.Helper()
	hostSigner, err := ssh.NewSignerFromKey(fixturePrivateKey(0x76))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			if meta.User() != "manager-user" || !bytes.Equal(password, []byte("manager-password")) {
				return nil, stderrors.New("download test password rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(hostSigner)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &downloadSSHServer{
		listener: listener,
		config:   config,
		root:     root,
		options:  options,
	}
	if options.delayDataPacket > 0 {
		server.delayedDataSeen = make(chan struct{})
		server.releaseData = make(chan struct{})
	}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *downloadSSHServer) accept() {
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

func (s *downloadSSHServer) handleConnection(raw net.Conn) {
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
			_ = newChannel.Reject(ssh.UnknownChannelType, "download test supports sessions only")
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

func (s *downloadSSHServer) handleSession(channel ssh.Channel, requests <-chan *ssh.Request) {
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
		connection := newDownloadSFTPConn(channel, s)
		server, err := sftp.NewServer(connection, sftp.WithServerWorkingDirectory(s.root))
		if err == nil {
			_ = server.Serve()
		}
		return
	}
}

func (s *downloadSSHServer) waitForDelayedData(t *testing.T) {
	t.Helper()
	select {
	case <-s.delayedDataSeen:
	case <-time.After(time.Second):
		t.Fatal("SFTP data response was not delayed")
	}
}

func (s *downloadSSHServer) releaseDelayedData() {
	if s.releaseData == nil {
		return
	}
	s.releaseDataOnce.Do(func() { close(s.releaseData) })
}

func (s *downloadSSHServer) close() {
	s.closeOnce.Do(func() {
		s.releaseDelayedData()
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

func downloadServerEndpoint(t *testing.T, server *downloadSSHServer) (string, int) {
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

func newDownloadManager(t *testing.T, server *downloadSSHServer, nodeID string) (controllernodes.Node, *ConnectionManager) {
	t.Helper()
	host, port := downloadServerEndpoint(t, server)
	node := controllernodes.Node{
		ID:           nodeID,
		Alias:        nodeID,
		Host:         host,
		SSHPort:      port,
		CredentialID: nodeID + "-credential",
	}
	manager := NewConnectionManager(
		&recordingManagerNodeRepository{node: node},
		&recordingManagerAuthResolver{material: managerAuthMaterial()},
		controllernodes.NewHostKeyProvider(&recordingManagerHostKeyRepository{credentialID: node.CredentialID}),
		time.Second,
	)
	t.Cleanup(func() {
		if err := manager.Close(); err != nil {
			t.Errorf("ConnectionManager.Close() error = %v", err)
		}
	})
	return node, manager
}

type downloadSFTPConn struct {
	channel ssh.Channel
	server  *downloadSSHServer

	faultEnabled   bool
	mu             sync.Mutex
	outgoing       uploadSFTPFrameObserver
	dataPackets    int
	writeBlockOnce sync.Once
}

func newDownloadSFTPConn(channel ssh.Channel, server *downloadSSHServer) *downloadSFTPConn {
	faultEnabled := false
	if server.options.failAfterDataPackets > 0 || server.options.delayDataPacket > 0 {
		faultEnabled = server.faultUsed.CompareAndSwap(false, true)
	}
	return &downloadSFTPConn{channel: channel, server: server, faultEnabled: faultEnabled}
}

func (c *downloadSFTPConn) Read(p []byte) (int, error) {
	return c.channel.Read(p)
}

func (c *downloadSFTPConn) Write(p []byte) (int, error) {
	shouldFail := false
	shouldDelay := false
	c.mu.Lock()
	for _, packetType := range c.outgoing.packetTypes(p) {
		if packetType != downloadSFTPData {
			continue
		}
		c.dataPackets++
		if c.faultEnabled && c.server.options.failAfterDataPackets > 0 && c.dataPackets > c.server.options.failAfterDataPackets {
			shouldFail = true
		}
		if c.faultEnabled && c.server.options.delayDataPacket == c.dataPackets {
			shouldDelay = true
		}
	}
	c.mu.Unlock()

	if shouldFail {
		_ = c.channel.Close()
		return 0, io.ErrClosedPipe
	}
	if shouldDelay {
		c.writeBlockOnce.Do(func() { close(c.server.delayedDataSeen) })
		<-c.server.releaseData
	}
	return c.channel.Write(p)
}

func (c *downloadSFTPConn) Close() error {
	return c.channel.Close()
}

const downloadSFTPData = byte(103)
