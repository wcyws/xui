package sshtransport

import (
	"context"
	stderrors "errors"
	"net"
	"reflect"
	"strings"
	"sync"
	"time"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/nodes"
)

const (
	closeOperation         = "sshtransport.CloseConnection"
	getConnectionOperation = "sshtransport.GetConnection"
	getConnectionEvent     = "SSH_GET_CONNECTION"
)

// ConnectionNodeRepository is the narrow Node persistence seam consumed by
// ConnectionManager.
type ConnectionNodeRepository interface {
	Get(context.Context, string) (nodes.Node, error)
}

// ConnectionAuthResolver is the narrow credential/auth seam consumed by
// ConnectionManager.
type ConnectionAuthResolver interface {
	ResolveAuth(context.Context, credentials.CredentialRef) (credentials.AuthMaterial, error)
}

// ConnectionManager owns the published per-node SSH connections.
//
// The cache is deliberately private: publishing and replacing connections are
// separate lifecycle work. CloseConnection invalidates the exact Node generation
// and closes its detached connection.
type ConnectionManager struct {
	mu              sync.Mutex
	cache           map[string]*SSHConnection
	snapshots       map[string]nodes.SSHTrustSnapshot
	generations     map[string]uint64
	nodeRepository  ConnectionNodeRepository
	authResolver    ConnectionAuthResolver
	hostKeyProvider *nodes.HostKeyProvider
	connectTimeout  time.Duration
	connectCount    uint64
	closed          bool
}

// NewConnectionManager constructs a connection manager from caller-owned Node,
// auth, and host-key dependencies. The timeout is passed to each new Dialer
// Endpoint and is not a product configuration value.
func NewConnectionManager(
	nodeRepository ConnectionNodeRepository,
	authResolver ConnectionAuthResolver,
	hostKeyProvider *nodes.HostKeyProvider,
	connectTimeout time.Duration,
) *ConnectionManager {
	return &ConnectionManager{
		cache:           make(map[string]*SSHConnection),
		snapshots:       make(map[string]nodes.SSHTrustSnapshot),
		generations:     make(map[string]uint64),
		nodeRepository:  nodeRepository,
		authResolver:    authResolver,
		hostKeyProvider: hostKeyProvider,
		connectTimeout:  connectTimeout,
	}
}

// GetConnection returns the published connection for nodeID or creates one
// through the persisted Node/auth providers and authenticated SSH Dialer. A
// concurrent miss may dial more than once, but only one new connection is
// published; every loser is closed before returning the published owner.
func (m *ConnectionManager) GetConnection(ctx context.Context, nodeID string) (*SSHConnection, error) {
	if ctx == nil {
		return nil, newGetConnectionError(
			domainerrors.CodeInvalid,
			"SSH connection input is invalid",
			phaseInput,
			nodeID,
		)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return nil, newGetConnectionError(
			domainerrors.CodeInvalid,
			"SSH connection input is invalid",
			phaseInput,
			nodeID,
		)
	}
	if m == nil {
		return nil, newGetConnectionError(
			domainerrors.CodeUnavailable,
			"SSH connection manager unavailable",
			phaseDependencies,
			nodeID,
		)
	}

	if isNilConnectionManagerDependency(m.nodeRepository) || isNilConnectionManagerDependency(m.authResolver) || m.hostKeyProvider == nil {
		return nil, newGetConnectionError(domainerrors.CodeUnavailable, "SSH connection manager dependencies unavailable", phaseDependencies, nodeID)
	}
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, newGetConnectionError(domainerrors.CodeUnavailable, "SSH connection manager is closed", "shutdown", nodeID)
	}
	generation := m.generations[nodeID]
	cached := m.cache[nodeID]
	if cached != nil {
		snapshot, err := m.hostKeyProvider.ReadSSHTrust(ctx, nodeID)
		if err != nil {
			m.mu.Unlock()
			return nil, err
		}
		if snapshot.Confirmed && snapshot.Endpoint == snapshot.TrustEndpoint && m.snapshots[nodeID] == snapshot {
			m.mu.Unlock()
			return cached, nil
		}
		delete(m.cache, nodeID)
		delete(m.snapshots, nodeID)
	}
	m.mu.Unlock()
	if cached != nil {
		_ = cached.Close()
	}
	node, err := m.nodeRepository.Get(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	auth, err := m.authResolver.ResolveAuth(ctx, credentials.CredentialRef{ID: node.CredentialID})
	if err != nil {
		return nil, err
	}
	var verified nodes.SSHTrustSnapshot
	var handshakeKey string

	dialer := NewDialer(func(hostPort string, _ net.Addr, algorithm string, marshaledKey []byte) error {
		if err := m.hostKeyProvider.VerifyHostKey(ctx, nodeID, hostPort, algorithm, marshaledKey); err != nil {
			return err
		}
		handshakeKey = string(marshaledKey)
		var err error
		verified, err = m.hostKeyProvider.ReadSSHTrust(ctx, nodeID)
		return err
	})
	connection, err := dialer.Dial(ctx, Endpoint{
		Host:           node.Host,
		Port:           node.SSHPort,
		ConnectTimeout: m.connectTimeout,
	}, auth)
	if err != nil {
		return nil, err
	}
	if connection == nil {
		return nil, newGetConnectionError(
			domainerrors.CodeUnavailable,
			"SSH dial returned no connection",
			"dial",
			nodeID,
		)
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		_ = connection.Close()
		return nil, newGetConnectionError(
			domainerrors.CodeUnavailable,
			"SSH connection manager is closed",
			"shutdown",
			nodeID,
		)
	}
	if err := ctx.Err(); err != nil {
		m.mu.Unlock()
		_ = connection.Close()
		return nil, err
	}
	current, readErr := m.hostKeyProvider.ReadSSHTrust(ctx, nodeID)
	if readErr != nil || m.generations[nodeID] != generation || current != verified || !current.Confirmed || current.Endpoint != current.TrustEndpoint || current.Endpoint != nodes.NodeEndpoint(node) || current.CredentialID != node.CredentialID || current.Key != handshakeKey {
		m.mu.Unlock()
		_ = connection.Close()
		if readErr != nil {
			return nil, readErr
		}
		return nil, newGetConnectionError(domainerrors.CodeConflict, "SSH connection state changed; retry explicitly", "publish", nodeID)
	}
	published := m.cache[nodeID]
	if published != nil && m.snapshots[nodeID] == current {
		m.mu.Unlock()
		_ = connection.Close()
		return published, nil
	}
	m.cache[nodeID] = connection
	m.snapshots[nodeID] = current
	m.connectCount++
	m.mu.Unlock()
	if published != nil {
		_ = published.Close()
	}
	return connection, nil
}

// CloseConnection evicts the exact node entry, then closes the detached
// connection without holding the cache lock. Even a missing entry invalidates in-flight dials. Eviction happens before Close so a close failure cannot return the
// connection to the cache.
func (m *ConnectionManager) CloseConnection(nodeID string) error {
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID {
		return newCloseError(
			domainerrors.CodeInvalid,
			"invalid SSH connection close input",
			stderrors.New("node ID must be non-empty and untrimmed"),
			phaseInput,
			nodeID,
		)
	}
	if m == nil {
		return newCloseError(
			domainerrors.CodeUnavailable,
			"SSH connection manager unavailable",
			stderrors.New("connection manager is required"),
			phaseDependencies,
			nodeID,
		)
	}

	m.mu.Lock()
	connection := m.cache[nodeID]
	if m.generations == nil {
		m.generations = make(map[string]uint64)
	}
	m.generations[nodeID]++
	delete(m.snapshots, nodeID)
	delete(m.cache, nodeID)
	m.mu.Unlock()

	return connection.Close()
}

// Close stops new publication, detaches every cached connection, and closes
// the detached connections without holding the cache lock. Repeated calls are
// successful no-ops after the first close pass.
func (m *ConnectionManager) Close() error {
	if m == nil {
		return nil
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	m.closed = true
	connections := make([]*SSHConnection, 0, len(m.cache))
	for nodeID, connection := range m.cache {
		connections = append(connections, connection)
		delete(m.cache, nodeID)
	}
	m.mu.Unlock()

	var closeErr error
	for _, connection := range connections {
		err := connection.Close()
		if err == nil {
			continue
		}
		if closeErr == nil {
			closeErr = err
			continue
		}
		closeErr = stderrors.Join(closeErr, err)
	}
	return closeErr
}

func newGetConnectionError(code domainerrors.Code, message, phase, nodeID string) *domainerrors.DomainError {
	return domainerrors.New(code, message).
		WithOp(getConnectionOperation).
		WithContext(
			"event", getConnectionEvent,
			"phase", phase,
			"node_id", nodeID,
		)
}

func isNilConnectionManagerDependency(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}

func newCloseError(
	code domainerrors.Code,
	message string,
	cause error,
	phase string,
	nodeID string,
) *domainerrors.DomainError {
	return &domainerrors.DomainError{
		Code:    code,
		Message: message,
		Op:      closeOperation,
		Context: []domainerrors.KeyValue{
			{Key: "event", Value: "SSH_CLOSE"},
			{Key: "phase", Value: phase},
			{Key: "node_id", Value: nodeID},
		},
		Err: cause,
	}
}
