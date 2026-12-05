package sshtransport

import (
	"bytes"
	"context"
	"database/sql"
	stderrors "errors"
	"net"
	"path/filepath"
	"strconv"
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
	nodeschema "github.com/wcyws/xui/migrations/controller/nodes"
	"golang.org/x/crypto/ssh"
	_ "modernc.org/sqlite"
)

func TestConnectionManagerCloseConnectionEvictsExactNodeOutsideLock(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	var targetCloseCalls atomic.Int32
	var adjacentCloseCalls atomic.Int32

	adjacent := trackedSSHConnection(func() error {
		adjacentCloseCalls.Add(1)
		return nil
	})
	manager.cache["node-adjacent"] = adjacent

	target := trackedSSHConnection(func() error {
		targetCloseCalls.Add(1)
		return manager.CloseConnection("node-adjacent")
	})
	manager.cache["node-target"] = target

	result := make(chan error, 1)
	go func() { result <- manager.CloseConnection("node-target") }()

	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("CloseConnection() error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("CloseConnection() held the cache lock while closing")
	}

	if got := targetCloseCalls.Load(); got != 1 {
		t.Fatalf("target close calls = %d, want 1", got)
	}
	if got := adjacentCloseCalls.Load(); got != 1 {
		t.Fatalf("adjacent close calls = %d, want 1", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache")
	}
	if _, ok := manager.cache["node-adjacent"]; ok {
		t.Fatal("adjacent entry remained in cache after explicit nested close")
	}
}

func TestConnectionManagerCloseConnectionLeavesAdjacentNode(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	var targetCloseCalls atomic.Int32
	var adjacentCloseCalls atomic.Int32

	target := trackedSSHConnection(func() error {
		targetCloseCalls.Add(1)
		return nil
	})
	adjacent := trackedSSHConnection(func() error {
		adjacentCloseCalls.Add(1)
		return nil
	})
	manager.cache["node-target"] = target
	manager.cache["node-adjacent"] = adjacent

	if err := manager.CloseConnection("node-target"); err != nil {
		t.Fatalf("CloseConnection() error = %v", err)
	}
	if got := targetCloseCalls.Load(); got != 1 {
		t.Fatalf("target close calls = %d, want 1", got)
	}
	if got := adjacentCloseCalls.Load(); got != 0 {
		t.Fatalf("adjacent close calls = %d, want 0", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache")
	}
	if got := manager.cache["node-adjacent"]; got != adjacent {
		t.Fatal("closing target changed the adjacent cache entry")
	}
}

func TestConnectionManagerCloseConnectionMissingAndRepeatedAreNoOps(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	var closeCalls atomic.Int32
	connection := trackedSSHConnection(func() error {
		closeCalls.Add(1)
		return nil
	})
	manager.cache["node-target"] = connection

	for _, nodeID := range []string{"node-missing", "node-target", "node-target", "node-missing"} {
		if err := manager.CloseConnection(nodeID); err != nil {
			t.Fatalf("CloseConnection(%q) error = %v", nodeID, err)
		}
	}

	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls = %d, want 1", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache")
	}
}

func TestConnectionManagerCloseConnectionConcurrentEvictionIsIdempotent(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	closeErr := stderrors.New("fixture close failure")
	closeStarted := make(chan struct{})
	releaseClose := make(chan struct{})
	var closeCalls atomic.Int32
	connection := trackedSSHConnection(func() error {
		closeCalls.Add(1)
		close(closeStarted)
		<-releaseClose
		return closeErr
	})
	manager.cache["node-target"] = connection

	const callers = 32
	results := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(callers)
	for range callers {
		go func() {
			defer group.Done()
			results <- manager.CloseConnection("node-target")
		}()
	}

	select {
	case <-closeStarted:
	case <-time.After(time.Second):
		t.Fatal("concurrent close did not reach the detached connection")
	}
	close(releaseClose)
	group.Wait()
	close(results)

	closeErrors := 0
	for err := range results {
		if err == nil {
			continue
		}
		closeErrors++
		if !stderrors.Is(err, closeErr) {
			t.Fatalf("CloseConnection() error = %v, want %v", err, closeErr)
		}
	}
	if closeErrors != 1 {
		t.Fatalf("close-error results = %d, want 1", closeErrors)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls = %d, want 1", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache after close error")
	}
	if err := manager.CloseConnection("node-target"); err != nil {
		t.Fatalf("repeated CloseConnection() error = %v, want nil", err)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls after repeat = %d, want 1", got)
	}
}

func TestConnectionManagerCloseConnectionInvalidInputAndDependencyDoNotClose(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	var closeCalls atomic.Int32
	connection := trackedSSHConnection(func() error {
		closeCalls.Add(1)
		return nil
	})
	manager.cache["node-target"] = connection

	for _, nodeID := range []string{"", " node-target", "node-target ", "\tnode-target"} {
		if err := manager.CloseConnection(nodeID); err == nil {
			t.Fatalf("CloseConnection(%q) error = nil, want invalid-input error", nodeID)
		}
	}
	if got := closeCalls.Load(); got != 0 {
		t.Fatalf("underlying close calls after invalid input = %d, want 0", got)
	}
	if got := manager.cache["node-target"]; got != connection {
		t.Fatal("invalid input evicted the target entry")
	}

	var nilManager *ConnectionManager
	if err := nilManager.CloseConnection("node-target"); err == nil {
		t.Fatal("nil manager CloseConnection() error = nil, want dependency error")
	}
	if got := closeCalls.Load(); got != 0 {
		t.Fatalf("underlying close calls after nil manager = %d, want 0", got)
	}
}

func TestConnectionManagerCloseConnectionNilEntryIsEvictedNoOp(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	manager.cache["node-nil"] = nil

	if err := manager.CloseConnection("node-nil"); err != nil {
		t.Fatalf("CloseConnection() error = %v, want nil", err)
	}
	if _, ok := manager.cache["node-nil"]; ok {
		t.Fatal("nil entry remained in cache")
	}
}

func trackedSSHConnection(close func() error) *SSHConnection {
	return &SSHConnection{client: &ssh.Client{Conn: &fakeSSHConn{close: close}}}
}

func TestConnectionManagerGetConnectionPersistsAndCaches(t *testing.T) {
	server := startManagerSSHServer(t, []byte("manager-password"))
	db, node, manager := newRealManager(t, server, "node-manager-real")

	operationContext := context.WithValue(context.Background(), managerContextKey("operation"), "marker")
	first, err := manager.GetConnection(operationContext, node.ID)
	if err != nil {
		t.Fatalf("first GetConnection() error = %v", err)
	}
	if first == nil {
		t.Fatal("first GetConnection() returned nil connection")
	}
	waitForManagerCount(t, "first handshake", server.handshakes.Load, 1)
	waitForManagerCount(t, "first active connection", server.active.Load, 1)

	var persistedKeys int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_ssh_host_keys WHERE node_id = ?`, node.ID).Scan(&persistedKeys); err != nil {
		t.Fatalf("host-key persistence query error = %v", err)
	}
	if persistedKeys != 1 {
		t.Fatalf("persisted host-key rows = %d, want 1", persistedKeys)
	}
	if manager.connectCount != 1 {
		t.Fatalf("connect_count after first publish = %d, want 1", manager.connectCount)
	}

	second, err := manager.GetConnection(operationContext, node.ID)
	if err != nil {
		t.Fatalf("cache-hit GetConnection() error = %v", err)
	}
	if second != first {
		t.Fatal("cache hit returned a different connection")
	}
	if got := server.handshakes.Load(); got != 1 {
		t.Fatalf("handshakes after cache hit = %d, want 1", got)
	}
	if manager.connectCount != 1 {
		t.Fatalf("connect_count after cache hit = %d, want 1", manager.connectCount)
	}

	if err := manager.CloseConnection(node.ID); err != nil {
		t.Fatalf("CloseConnection() error = %v", err)
	}
	waitForManagerCount(t, "connection after CloseConnection", server.active.Load, 0)
	if err := manager.Close(); err != nil {
		t.Fatalf("Close() after per-node close error = %v", err)
	}
}

func TestConnectionManagerProviderFailureDoesNotPublishAndPreservesContext(t *testing.T) {
	server := startManagerSSHServer(t, []byte("manager-password"))
	host, port := managerServerEndpoint(t, server)
	node := controllernodes.Node{ID: "node-manager-provider", Host: host, SSHPort: port, CredentialID: "credential-manager-provider"}
	operationContext := context.WithValue(context.Background(), managerContextKey("operation"), "provider")
	providerErr := stderrors.New("fixed host-key provider failure")
	hostKeyRepository := &recordingManagerHostKeyRepository{err: providerErr}
	nodeRepository := &recordingManagerNodeRepository{node: node}
	authResolver := &recordingManagerAuthResolver{material: managerAuthMaterial()}
	manager := NewConnectionManager(
		nodeRepository,
		authResolver,
		controllernodes.NewHostKeyProvider(hostKeyRepository),
		time.Second,
	)

	_, err := manager.GetConnection(operationContext, node.ID)
	if err == nil {
		t.Fatal("provider failure GetConnection() error = nil")
	}
	if !stderrors.Is(err, providerErr) {
		t.Fatalf("errors.Is(provider failure, cause) = false: %v", err)
	}
	if nodeRepository.ctx != operationContext || nodeRepository.id != node.ID {
		t.Fatalf("Node Get call = (%p, %q), want (%p, %q)", nodeRepository.ctx, nodeRepository.id, operationContext, node.ID)
	}
	if authResolver.ctx != operationContext || authResolver.ref.ID != node.CredentialID {
		t.Fatalf("Auth Resolve call = (%p, %#v), want (%p, %#v)", authResolver.ctx, authResolver.ref, operationContext, controllercredentials.CredentialRef{ID: node.CredentialID})
	}
	if hostKeyRepository.ctx != operationContext || hostKeyRepository.record.NodeID != node.ID {
		t.Fatalf("HostKey Save call = (%p, %q), want (%p, %q)", hostKeyRepository.ctx, hostKeyRepository.record.NodeID, operationContext, node.ID)
	}
	if manager.connectCount != 0 {
		t.Fatalf("connect_count after provider failure = %d, want 0", manager.connectCount)
	}
	if len(manager.cache) != 0 {
		t.Fatal("provider failure published a connection")
	}
	waitForManagerCount(t, "provider-failed connection cleanup", server.active.Load, 0)
	if err := manager.Close(); err != nil {
		t.Fatalf("Close() after provider failure error = %v", err)
	}
}

func TestConnectionManagerDialFailureDoesNotPublish(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	host, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		_ = listener.Close()
		t.Fatalf("SplitHostPort() error = %v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		_ = listener.Close()
		t.Fatalf("Atoi() error = %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatalf("close unused listener error = %v", err)
	}

	node := controllernodes.Node{ID: "node-manager-dial", Host: host, SSHPort: port, CredentialID: "credential-manager-dial"}
	nodeRepository := &recordingManagerNodeRepository{node: node}
	authResolver := &recordingManagerAuthResolver{material: managerAuthMaterial()}
	hostKeyRepository := &recordingManagerHostKeyRepository{credentialID: node.CredentialID}
	manager := NewConnectionManager(
		nodeRepository,
		authResolver,
		controllernodes.NewHostKeyProvider(hostKeyRepository),
		time.Second,
	)

	_, err = manager.GetConnection(context.Background(), node.ID)
	if err == nil {
		t.Fatal("Dial failure GetConnection() error = nil")
	}
	if manager.connectCount != 0 {
		t.Fatalf("connect_count after Dial failure = %d, want 0", manager.connectCount)
	}
	if len(manager.cache) != 0 {
		t.Fatal("Dial failure published a connection")
	}
	if hostKeyRepository.calls != 0 {
		t.Fatalf("host-key provider calls after connect failure = %d, want 0", hostKeyRepository.calls)
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("Close() after Dial failure error = %v", err)
	}
}

func TestConnectionManagerCanceledOperationDoesNotPublish(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	manager := NewConnectionManager(nil, nil, nil, time.Second)

	_, err := manager.GetConnection(ctx, "node-manager-canceled")
	if !stderrors.Is(err, context.Canceled) {
		t.Fatalf("canceled GetConnection() error = %v, want context.Canceled", err)
	}
	if manager.connectCount != 0 {
		t.Fatalf("connect_count after cancellation = %d, want 0", manager.connectCount)
	}
	if len(manager.cache) != 0 {
		t.Fatal("canceled operation published a connection")
	}
}

func TestConnectionManagerConcurrentMissClosesLoserAndCountsOwnerOnly(t *testing.T) {
	server := startManagerSSHServer(t, []byte("manager-password"))
	host, port := managerServerEndpoint(t, server)
	node := controllernodes.Node{ID: "node-manager-race", Host: host, SSHPort: port, CredentialID: "credential-manager-race"}
	nodeBarrier := newManagerCallBarrier()
	authBarrier := newManagerCallBarrier()
	nodeRepository := &barrierManagerNodeRepository{node: node, barrier: nodeBarrier}
	authResolver := &barrierManagerAuthResolver{material: managerAuthMaterial(), barrier: authBarrier}
	hostKeyRepository := &recordingManagerHostKeyRepository{credentialID: node.CredentialID}
	manager := NewConnectionManager(
		nodeRepository,
		authResolver,
		controllernodes.NewHostKeyProvider(hostKeyRepository),
		time.Second,
	)
	t.Cleanup(func() { _ = manager.Close() })

	const callers = 2
	start := make(chan struct{})
	results := make(chan *SSHConnection, callers)
	errors := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(callers)
	for range callers {
		go func() {
			defer group.Done()
			<-start
			connection, err := manager.GetConnection(context.Background(), node.ID)
			results <- connection
			errors <- err
		}()
	}
	close(start)
	group.Wait()
	close(results)
	close(errors)

	var owner *SSHConnection
	for connection := range results {
		if connection == nil {
			t.Fatal("concurrent GetConnection() returned nil connection")
		}
		if owner == nil {
			owner = connection
			continue
		}
		if connection != owner {
			t.Fatal("concurrent misses returned different published connections")
		}
	}
	for err := range errors {
		if err != nil {
			t.Fatalf("concurrent GetConnection() error = %v", err)
		}
	}
	waitForManagerCount(t, "concurrent handshakes", server.handshakes.Load, callers)
	waitForManagerCount(t, "concurrent loser cleanup", server.active.Load, 1)
	if manager.connectCount != 1 {
		t.Fatalf("connect_count after concurrent misses = %d, want 1", manager.connectCount)
	}
	if len(manager.cache) != 1 || manager.cache[node.ID] != owner {
		t.Fatal("pool owner was not the sole published connection")
	}

	if err := manager.Close(); err != nil {
		t.Fatalf("Close() after concurrent misses error = %v", err)
	}
	waitForManagerCount(t, "owner cleanup after manager Close", server.active.Load, 0)
}

func TestConnectionManagerCloseDetachesAllConnectionsAndIsIdempotent(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)
	closeErr := stderrors.New("manager close failure")
	var closeCalls atomic.Int32
	manager.cache["node-manager-close"] = trackedSSHConnection(func() error {
		closeCalls.Add(1)
		return closeErr
	})

	if err := manager.Close(); !stderrors.Is(err, closeErr) {
		t.Fatalf("first Close() error = %v, want %v", err, closeErr)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls after first Close() = %d, want 1", got)
	}
	if len(manager.cache) != 0 {
		t.Fatal("manager Close() left cached connections")
	}
	if !manager.closed {
		t.Fatal("manager Close() did not mark manager closed")
	}
	if err := manager.Close(); err != nil {
		t.Fatalf("repeated Close() error = %v, want nil", err)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls after repeated Close() = %d, want 1", got)
	}
	if err := manager.CloseConnection("node-manager-close"); err != nil {
		t.Fatalf("CloseConnection() after manager Close error = %v", err)
	}
	if _, err := manager.GetConnection(context.Background(), "node-manager-close"); err != nil {
		code, ok := domainerrors.CodeOf(err)
		if !ok || code != domainerrors.CodeUnavailable {
			t.Fatalf("GetConnection() after manager Close error = %v, want unavailable", err)
		}
	} else {
		t.Fatal("GetConnection() after manager Close error = nil, want unavailable")
	}
}

type managerContextKey string

type recordingManagerNodeRepository struct {
	mu    sync.Mutex
	node  controllernodes.Node
	err   error
	ctx   context.Context
	id    string
	calls int
}

func (r *recordingManagerNodeRepository) Get(ctx context.Context, id string) (controllernodes.Node, error) {
	r.mu.Lock()
	r.ctx = ctx
	r.id = id
	r.calls++
	r.mu.Unlock()
	if r.err != nil {
		return controllernodes.Node{}, r.err
	}
	return r.node, nil
}

type recordingManagerAuthResolver struct {
	mu       sync.Mutex
	material controllercredentials.AuthMaterial
	err      error
	ctx      context.Context
	ref      controllercredentials.CredentialRef
	calls    int
}

func (r *recordingManagerAuthResolver) ResolveAuth(ctx context.Context, ref controllercredentials.CredentialRef) (controllercredentials.AuthMaterial, error) {
	r.mu.Lock()
	r.ctx = ctx
	r.ref = ref
	r.calls++
	r.mu.Unlock()
	if r.err != nil {
		return controllercredentials.AuthMaterial{}, r.err
	}
	return r.material, nil
}

type recordingManagerHostKeyRepository struct {
	mu           sync.Mutex
	ctx          context.Context
	record       controllernodes.HostKeyRecord
	calls        int
	err          error
	observation  controllernodes.HostKeyObservation
	credentialID string
}

func (r *recordingManagerHostKeyRepository) SaveHostKey(ctx context.Context, record controllernodes.HostKeyRecord) (controllernodes.HostKeyObservation, error) {
	r.mu.Lock()
	r.ctx = ctx
	r.record = record
	r.calls++
	observation := r.observation
	err := r.err
	r.mu.Unlock()
	if err != nil {
		return controllernodes.HostKeyObservation{}, err
	}
	if observation.Change == "" {
		observation.Change = controllernodes.HostKeyUnchanged
	}
	return observation, nil
}

type managerCallBarrier struct {
	release chan struct{}
	calls   atomic.Int32
	once    sync.Once
}

func newManagerCallBarrier() *managerCallBarrier {
	return &managerCallBarrier{release: make(chan struct{})}
}

func (b *managerCallBarrier) wait(ctx context.Context) error {
	if b.calls.Add(1) == 2 {
		b.once.Do(func() { close(b.release) })
	}
	select {
	case <-b.release:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type barrierManagerNodeRepository struct {
	node    controllernodes.Node
	barrier *managerCallBarrier
}

func (r *barrierManagerNodeRepository) Get(ctx context.Context, _ string) (controllernodes.Node, error) {
	if err := r.barrier.wait(ctx); err != nil {
		return controllernodes.Node{}, err
	}
	return r.node, nil
}

type barrierManagerAuthResolver struct {
	material controllercredentials.AuthMaterial
	barrier  *managerCallBarrier
}

func (r *barrierManagerAuthResolver) ResolveAuth(ctx context.Context, _ controllercredentials.CredentialRef) (controllercredentials.AuthMaterial, error) {
	if err := r.barrier.wait(ctx); err != nil {
		return controllercredentials.AuthMaterial{}, err
	}
	return r.material, nil
}

func managerAuthMaterial() controllercredentials.AuthMaterial {
	return controllercredentials.AuthMaterial{
		Username: "manager-user",
		Password: []byte("manager-password"),
	}
}

func newRealManager(t *testing.T, server *managerSSHServer, nodeID string) (*sql.DB, controllernodes.Node, *ConnectionManager) {
	t.Helper()
	db := openManagerDatabase(t)
	host, port := managerServerEndpoint(t, server)
	credentialID := nodeID + "-credential"
	codecResult := controllercredentials.NewSecretCodec(bytes.Repeat([]byte{0x42}, 32))
	if codecResult.IsErr() {
		t.Fatalf("NewSecretCodec() error = %v", codecResult.Err())
	}
	codec := codecResult.Value()
	encryptedResult := codec.Encode([]byte("manager-password"))
	if encryptedResult.IsErr() {
		t.Fatalf("SecretCodec.Encode() error = %v", encryptedResult.Err())
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := db.Exec(
		`INSERT INTO ssh_credentials (id, name, kind, username, encrypted_secret, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		credentialID,
		credentialID,
		string(controllercredentials.CredentialKindPassword),
		"manager-user",
		encryptedResult.Value(),
		now,
		now,
	); err != nil {
		t.Fatalf("insert manager credential error = %v", err)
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
		t.Fatalf("insert manager node error = %v", err)
	}

	nodeRepository := storenodes.NewRepository(db, nil)
	credentialRepository := storecredentials.NewRepository(db, nil)
	authResolver := controllercredentials.NewAuthResolver(credentialRepository, codec)
	hostKeyProvider := controllernodes.NewHostKeyProvider(storenodes.NewRepository(db, storecore.NewTransactor(db)))
	manager := NewConnectionManager(nodeRepository, authResolver, hostKeyProvider, time.Second)
	return db, node, manager
}

func openManagerDatabase(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open(
		"sqlite",
		filepath.Join(t.TempDir(), "manager.db")+"?_pragma=busy_timeout%3D1000&_pragma=foreign_keys%3DON",
	)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	var journalMode string
	if err := db.QueryRow(`PRAGMA journal_mode = WAL`).Scan(&journalMode); err != nil {
		t.Fatalf("configure manager test journal mode error = %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("manager test journal mode = %q, want %q", journalMode, "wal")
	}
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
    endpoint TEXT,
    confirmed INTEGER NOT NULL DEFAULT 0,
    trust_version INTEGER NOT NULL DEFAULT 1,
    updated_at TEXT NOT NULL
);` + nodeschema.RemoveRegistrationSQL); err != nil {
		t.Fatalf("create manager test schema error = %v", err)
	}
	return db
}

type managerSSHServer struct {
	listener net.Listener
	config   *ssh.ServerConfig

	acceptGroup  sync.WaitGroup
	connGroup    sync.WaitGroup
	connectionMu sync.Mutex
	rawConns     []net.Conn
	serverConns  []*ssh.ServerConn
	handshakes   atomic.Int32
	active       atomic.Int32
	closeOnce    sync.Once
}

func startManagerSSHServer(t *testing.T, password []byte, configure ...func(*ssh.ServerConfig)) *managerSSHServer {
	t.Helper()
	hostSigner, err := ssh.NewSignerFromKey(fixturePrivateKey(0x21))
	if err != nil {
		t.Fatalf("NewSignerFromKey() error = %v", err)
	}
	passwordCopy := append([]byte(nil), password...)
	config := &ssh.ServerConfig{
		PasswordCallback: func(meta ssh.ConnMetadata, got []byte) (*ssh.Permissions, error) {
			if meta.User() != "manager-user" || !bytes.Equal(got, passwordCopy) {
				return nil, stderrors.New("manager test password rejected")
			}
			return nil, nil
		},
	}
	config.AddHostKey(hostSigner)
	for _, setup := range configure {
		setup(config)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	server := &managerSSHServer{listener: listener, config: config}
	server.acceptGroup.Add(1)
	go server.accept()
	t.Cleanup(server.close)
	return server
}

func (s *managerSSHServer) accept() {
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
		go s.handle(raw)
	}
}

func (s *managerSSHServer) handle(raw net.Conn) {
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
	s.active.Add(1)
	go func() {
		for channel := range channels {
			_ = channel.Reject(ssh.UnknownChannelType, "manager test does not open channels")
		}
	}()
	go func() {
		for request := range requests {
			if request.WantReply {
				_ = request.Reply(true, nil)
			}
		}
	}()
	_ = serverConn.Wait()
	s.active.Add(-1)
}

func (s *managerSSHServer) close() {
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
	})
}

func managerServerEndpoint(t *testing.T, server *managerSSHServer) (string, int) {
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

func waitForManagerCount(t *testing.T, name string, current func() int32, want int) {
	t.Helper()
	deadline := time.NewTimer(time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()
	for {
		if current() == int32(want) {
			return
		}
		select {
		case <-deadline.C:
			t.Fatalf("%s = %d, want %d", name, current(), want)
		case <-ticker.C:
		}
	}
}

func (r *recordingManagerHostKeyRepository) ReadSSHTrust(ctx context.Context, id string) (controllernodes.SSHTrustSnapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return controllernodes.SSHTrustSnapshot{Endpoint: r.record.Endpoint, TrustEndpoint: r.record.Endpoint, CredentialID: r.credentialID, Algorithm: r.record.Algorithm, Key: string(r.record.MarshaledPublicKey), Version: "1", Confirmed: true}, nil
}

func TestConnectionManagerInvalidationRejectsLateDialAndOldCache(t *testing.T) {
	authStarted, releaseAuth := make(chan struct{}), make(chan struct{})
	var once sync.Once
	server := startManagerSSHServer(t, []byte("manager-password"), func(config *ssh.ServerConfig) {
		original := config.PasswordCallback
		config.PasswordCallback = func(meta ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
			once.Do(func() { close(authStarted); <-releaseAuth })
			return original(meta, password)
		}
	})
	db, node, manager := newRealManager(t, server, "late-dial")
	defer manager.Close()
	done := make(chan error, 1)
	go func() { _, err := manager.GetConnection(context.Background(), node.ID); done <- err }()
	select {
	case <-authStarted:
	case <-time.After(5 * time.Second):
		t.Fatal("authentication did not arrive")
	}
	if err := manager.CloseConnection(node.ID); err != nil {
		t.Fatal(err)
	}
	close(releaseAuth)
	if err := <-done; err == nil {
		t.Fatal("late dial was published")
	}
	fresh, err := manager.GetConnection(context.Background(), node.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Update through the real repository, without the service's pool close: reuse
	// must still observe current same-DB trust and reject the cached connection.
	repo := storenodes.NewRepository(db, storecore.NewTransactor(db))
	node.Host = "localhost"
	if _, err := repo.Update(context.Background(), node); err != nil {
		t.Fatal(err)
	}
	node.Host = "127.0.0.1"
	if _, err := repo.Update(context.Background(), node); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.GetConnection(context.Background(), node.ID); err == nil {
		t.Fatal("pending trust reused old cache")
	}
	if _, _, err := fresh.client.SendRequest("old-cache-probe", true, nil); err == nil {
		t.Fatal("evicted cached connection remained usable")
	}
	t.Log("Close while authenticating rejects late publish; same-DB address away/back rejects and closes old cache")
}
