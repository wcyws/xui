package nodes

import (
	"context"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventNodeList identifies the persisted Node list service operation.
	EventNodeList     = "NODE_LIST"
	operationNodeList = "nodes.NodeListReader.ListNodes"
)

// NodeLister is the narrow C01-F10 persistence seam consumed by the Node list
// service. The repository owns deterministic ID ordering and filtering is
// intentionally empty until a broader contract is frozen.
type NodeLister interface {
	List(context.Context, NodeFilter) ([]Node, error)
}

// NodeListReader composes the caller-owned Node repository into persisted Node
// summaries. It owns no database, repository, status, Snapshot, or lifecycle.
type NodeListReader struct {
	lister NodeLister
}

// NewNodeListReader binds the caller-owned C01-F10 Node lister. Dependency
// validation is deferred to ListNodes so nil and typed-nil dependencies remain
// safe at the call boundary.
func NewNodeListReader(lister NodeLister) *NodeListReader {
	return &NodeListReader{lister: lister}
}

// ListNodes calls the repository exactly once and maps each persisted Node to
// a summary in the repository's order. Provider errors are returned unchanged.
func (r *NodeListReader) ListNodes(ctx context.Context, filter NodeFilter) ([]NodeSummary, error) {
	if r == nil || nodeListerIsNil(r.lister) {
		return nil, nodeListUnavailableError()
	}

	entities, err := r.lister.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	summaries := make([]NodeSummary, 0, len(entities))
	for _, entity := range entities {
		summaries = append(summaries, NodeSummary{
			ID:           entity.ID,
			Alias:        entity.Alias,
			Host:         entity.Host,
			SSHPort:      entity.SSHPort,
			CredentialID: entity.CredentialID,
			CreatedAt:    entity.CreatedAt,
			UpdatedAt:    entity.UpdatedAt,
		})
	}
	return summaries, nil
}

func nodeListerIsNil(lister NodeLister) bool {
	if lister == nil {
		return true
	}

	value := reflect.ValueOf(lister)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func nodeListUnavailableError() error {
	return derrors.New(derrors.CodeUnavailable, "node list reader is unavailable").
		WithOp(operationNodeList).
		WithContext(
			"event", EventNodeList,
			"phase", "dependencies",
		)
}
