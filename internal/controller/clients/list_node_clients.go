package clients

import (
	"context"
	"errors"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventNodeClientList identifies the node-client identity view service.
	// Its diagnostics contain only opaque node and client identifiers.
	EventNodeClientList     = "NODE_CLIENT_LIST"
	operationNodeClientList = "clients.NodeClientListReader.ListNodeClients"

	nodeClientListBindingsPhase = "list_bindings"
	nodeClientGetPhase          = "get_client"
)

// NodeClientRepository is the consumer-owned seam for the two reads needed to
// build a node-client identity view. The provider owns ordering of bindings.
type NodeClientRepository interface {
	ListBindingsByNode(context.Context, string) ([]NodeClientBinding, error)
	Get(context.Context, string) (GlobalClient, error)
}

// NodeClientView pairs one node binding with the stable statistics identity of
// its global client. Display fields and protocol credentials are intentionally
// not part of this view.
type NodeClientView struct {
	ClientID             string
	Binding              NodeClientBinding
	XrayUserStatIdentity string
}

// NodeClientListReader composes the caller-owned node-client repository into a
// complete typed identity view. It owns no database, repository, cache, or
// client lifecycle.
type NodeClientListReader struct {
	repository NodeClientRepository
}

// NewNodeClientListReader binds the caller-owned repository. Dependency
// validation is deferred to ListNodeClients so nil and typed-nil dependencies
// remain safe at the call boundary.
func NewNodeClientListReader(repository NodeClientRepository) *NodeClientListReader {
	return &NodeClientListReader{repository: repository}
}

// ListNodeClients reads the node's bindings once, then reads each bound global
// client serially in the provider-supplied order. A failed read returns no
// partial view; a successful empty binding list returns a non-nil empty slice.
func (r *NodeClientListReader) ListNodeClients(ctx context.Context, nodeID string) ([]NodeClientView, error) {
	if r == nil || nodeClientRepositoryIsNil(r.repository) {
		return nil, nodeClientListError(derrors.CodeUnavailable, "node client list reader is unavailable", "dependencies", nodeID, "")
	}

	bindings, err := r.repository.ListBindingsByNode(ctx, nodeID)
	if err != nil {
		return nil, preserveNodeClientListError(err, nodeClientListBindingsPhase, nodeID, "")
	}

	views := make([]NodeClientView, 0, len(bindings))
	for _, binding := range bindings {
		global, err := r.repository.Get(ctx, binding.ClientID)
		if err != nil {
			return nil, preserveNodeClientListError(err, nodeClientGetPhase, nodeID, binding.ClientID)
		}
		views = append(views, NodeClientView{
			ClientID:             binding.ClientID,
			Binding:              binding,
			XrayUserStatIdentity: global.XrayUserStatIdentity,
		})
	}

	return views, nil
}

func nodeClientRepositoryIsNil(repository NodeClientRepository) bool {
	if repository == nil {
		return true
	}

	value := reflect.ValueOf(repository)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func nodeClientListError(code derrors.Code, message, phase, nodeID, clientID string) *derrors.DomainError {
	pairs := []string{
		"event", EventNodeClientList,
		"phase", phase,
		"node_id", nodeID,
	}
	if clientID != "" {
		pairs = append(pairs, "client_id", clientID)
	}
	return derrors.New(code, message).
		WithOp(operationNodeClientList).
		WithContext(pairs...)
}

// preserveNodeClientListError keeps a provider DomainError's code and direct
// cause while adding only this service's phase and opaque IDs. Non-structured
// causes are wrapped so errors.Is/errors.As still observe the original cause.
func preserveNodeClientListError(cause error, phase, nodeID, clientID string) error {
	if cause == nil {
		return nodeClientListError(derrors.CodeInternal, "node client list dependency failed", phase, nodeID, clientID)
	}

	var providerErr *derrors.DomainError
	if errors.As(cause, &providerErr) && providerErr != nil {
		pairs := []string{"phase", phase, "node_id", nodeID}
		if clientID != "" {
			pairs = append(pairs, "client_id", clientID)
		}
		return providerErr.WithContext(pairs...)
	}

	return nodeClientListError(
		derrors.CodeInternal,
		"node client list dependency failed",
		phase,
		nodeID,
		clientID,
	).WithWrap(cause)
}
