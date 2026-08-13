package sshtransport

import (
	stderrors "errors"
	"strings"
	"sync"

	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
)

const closeOperation = "sshtransport.CloseConnection"

// ConnectionManager owns the published per-node SSH connections.
//
// The cache is deliberately private: publishing and replacing connections are
// separate lifecycle work. CloseConnection only removes an exact cached entry
// and closes the detached connection.
type ConnectionManager struct {
	mu    sync.Mutex
	cache map[string]*SSHConnection
}

// NewConnectionManager constructs an empty connection manager.
func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{cache: make(map[string]*SSHConnection)}
}

// CloseConnection evicts the exact node entry, then closes the detached
// connection without holding the cache lock. A missing entry is a successful
// no-op. Eviction happens before Close so a close failure cannot return the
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
	delete(m.cache, nodeID)
	m.mu.Unlock()

	return connection.Close()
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
