package credentials

import (
	"context"
	"log/slog"
	"sync"

	"github.com/wcyws/xui/internal/controller/nodes"
)

const EventCredentialInvalidation = "CREDENTIAL_INVALIDATION"

// ChangeNodeLister reads the current persisted relationship after a save.
type ChangeNodeLister interface {
	List(context.Context, nodes.NodeFilter) ([]nodes.Node, error)
}

type changeBinding struct {
	callback func(context.Context, []string) error
}

// ChangeEvents is one Controller's synchronous credential-to-node source.
// It retains no credential material or relationship cache.
type ChangeEvents struct {
	nodes   ChangeNodeLister
	mu      sync.Mutex
	binding *changeBinding
}

func NewChangeEvents(nodes ChangeNodeLister) *ChangeEvents {
	return &ChangeEvents{nodes: nodes}
}

// Bind installs the Controller callback. Unbinding prevents later notifications
// from querying or invoking it; an already executing callback finishes normally.
func (s *ChangeEvents) Bind(callback func(context.Context, []string) error) func() {
	binding := &changeBinding{callback: callback}
	s.mu.Lock()
	s.binding = binding
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		if s.binding == binding {
			s.binding = nil
		}
		s.mu.Unlock()
	}
}

// CredentialChanged is called only after a successful authentication save.
// The request context, exact identities and repository order are preserved.
func (s *ChangeEvents) CredentialChanged(ctx context.Context, credentialID string) error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	binding := s.binding
	s.mu.Unlock()
	if binding == nil {
		return nil
	}
	items, err := s.nodes.List(ctx, nodes.NodeFilter{})
	if err != nil {
		return warnCredentialInvalidation(ctx, credentialID, "list_nodes", nil, err)
	}
	ids := make([]string, 0)
	for _, node := range items {
		if node.CredentialID == credentialID {
			ids = append(ids, node.ID)
		}
	}
	if err := binding.callback(ctx, ids); err != nil {
		return warnCredentialInvalidation(ctx, credentialID, "close_connection", ids, err)
	}
	return nil
}

// Error rendering never exposes dependency diagnostics; Unwrap retains the
// actual cause, including every failed close, for programmatic inspection.
type invalidationCause struct{ cause error }

func (e *invalidationCause) Error() string { return "credential connection invalidation failed" }
func (e *invalidationCause) Unwrap() error { return e.cause }

func warnCredentialInvalidation(ctx context.Context, credentialID, phase string, nodeIDs []string, cause error) error {
	err := &invalidationCause{cause: cause}
	slog.WarnContext(ctx, EventCredentialInvalidation,
		"phase", phase, "credential_id", credentialID, "node_ids", nodeIDs, "cause", err)
	return err
}
