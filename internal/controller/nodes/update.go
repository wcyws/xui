package nodes

import (
	"context"
	"log/slog"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventNodeUpdate identifies the Node update service operation.
	EventNodeUpdate = "NODE_UPDATED"
	// EventNodeUpdateConnectionCloseFailed identifies a post-persist connection
	// cleanup failure. Its warning context contains only opaque identifiers.
	EventNodeUpdateConnectionCloseFailed = "NODE_UPDATE_CONNECTION_CLOSE_FAILED"
	operationUpdate                      = "nodes.NodeUpdater.UpdateNode"
)

// UpdateNodePatch carries presence for the persisted fields accepted by
// UpdateNode. A nil pointer means that field was not present in the request.
type UpdateNodePatch struct {
	Alias        *string
	Host         *string
	SSHPort      *int
	CredentialID *string
}

// NodeUpdaterRepository is the narrow Node persistence seam consumed by the
// update service. Get supplies the complete current entity and Update owns
// persistence timestamps and returns the committed entity.
type NodeUpdaterRepository interface {
	Get(context.Context, string) (Node, error)
	Update(context.Context, Node) (Node, error)
}

// NodeConnectionCloser is the narrow C05-F03 seam consumed after connection
// metadata changes. The transport package adapts to this interface without a
// dependency from nodes back into transport.
type NodeConnectionCloser interface {
	CloseConnection(string) error
}

// NodeUpdater composes the caller-owned Node repository and connection pool
// invalidation seam. It owns no database, repository, or connection lifecycle.
type NodeUpdater struct {
	repository NodeUpdaterRepository
	closer     NodeConnectionCloser
}

// NewNodeUpdater binds the caller-owned Node persistence and connection seams.
func NewNodeUpdater(repository NodeUpdaterRepository, closer NodeConnectionCloser) *NodeUpdater {
	return &NodeUpdater{repository: repository, closer: closer}
}

// UpdateNode loads one persisted Node, merges only present patch fields,
// persists the complete result, and invalidates the pooled connection only
// when connection metadata actually changed.
func (u *NodeUpdater) UpdateNode(ctx context.Context, nodeID string, patch UpdateNodePatch) (Node, error) {
	if phase := updateNodeInvalidPhase(ctx, nodeID, patch); phase != "" {
		return Node{}, updateNodeError(derrors.CodeInvalid, "node update input is invalid", phase)
	}
	if u == nil || isNilNodeUpdaterDependency(u.repository) {
		return Node{}, updateNodeError(derrors.CodeUnavailable, "node updater is unavailable", "dependencies")
	}

	current, err := u.repository.Get(ctx, nodeID)
	if err != nil {
		return Node{}, err
	}

	merged := current
	if patch.Alias != nil {
		merged.Alias = *patch.Alias
	}
	if patch.Host != nil {
		merged.Host = *patch.Host
	}
	if patch.SSHPort != nil {
		merged.SSHPort = *patch.SSHPort
	}
	if patch.CredentialID != nil {
		merged.CredentialID = *patch.CredentialID
	}
	connectionChanged := nodeConnectionFieldsChanged(current, merged)
	if connectionChanged && isNilNodeUpdaterDependency(u.closer) {
		return Node{}, updateNodeError(derrors.CodeUnavailable, "node updater is unavailable", "dependencies")
	}

	updated, err := u.repository.Update(ctx, merged)
	if err != nil {
		return Node{}, err
	}

	if connectionChanged {
		if closeErr := u.closer.CloseConnection(nodeID); closeErr != nil {
			slog.WarnContext(
				ctx,
				EventNodeUpdateConnectionCloseFailed,
				"op", operationUpdate,
				"phase", "close_connection",
				"node_id", nodeID,
				"cause", closeErr,
			)
		}
	}
	return updated, nil
}

func updateNodeInvalidPhase(ctx context.Context, nodeID string, patch UpdateNodePatch) string {
	switch {
	case ctx == nil:
		return "context"
	case patch == (UpdateNodePatch{}):
		return "patch"
	default:
		return ""
	}
}

func nodeConnectionFieldsChanged(previous, current Node) bool {
	return previous.Host != current.Host ||
		previous.SSHPort != current.SSHPort ||
		previous.CredentialID != current.CredentialID
}

func isNilNodeUpdaterDependency(value any) bool {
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

func updateNodeError(code derrors.Code, message, phase string) error {
	return derrors.New(code, message).
		WithOp(operationUpdate).
		WithContext(
			"event", EventNodeUpdate,
			"phase", phase,
		)
}
