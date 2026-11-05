package clients

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

const (
	EventBindingRepoGet                   = "BINDING_REPO_GET"
	CodeBindingRepoGetFailed derrors.Code = "clients.binding_get_failed"
)

// GetBinding reads the exact relationship without using the transaction runner.
func (r *Repository) GetBinding(ctx context.Context, nodeID, clientID string) (client.NodeClientBinding, error) {
	if r == nil || r.db == nil {
		return client.NodeClientBinding{}, bindingGetError(derrors.CodeUnavailable, nodeID, clientID, "dependencies", nil)
	}
	return getBinding(ctx, r.db, nodeID, clientID)
}

// GetBindingTx uses only the caller's transaction, including uncommitted state.
func (r *Repository) GetBindingTx(ctx context.Context, tx *sql.Tx, nodeID, clientID string) (client.NodeClientBinding, error) {
	if tx == nil {
		return client.NodeClientBinding{}, bindingGetError(derrors.CodeUnavailable, nodeID, clientID, "dependencies", nil)
	}
	return getBinding(ctx, tx, nodeID, clientID)
}

func getBinding(ctx context.Context, queryer sqlQueryer, nodeID, clientID string) (client.NodeClientBinding, error) {
	if ctx == nil || !validBindingText(nodeID) || !validBindingText(clientID) {
		return client.NodeClientBinding{}, bindingGetError(derrors.CodeInvalid, nodeID, clientID, "input", nil)
	}
	if err := ctx.Err(); err != nil {
		return client.NodeClientBinding{}, bindingGetError(CodeBindingRepoGetFailed, nodeID, clientID, "context", err)
	}
	got, err := scanBinding(ctx, queryer, nodeID, clientID)
	if err != nil {
		code := CodeBindingRepoGetFailed
		if errors.Is(err, sql.ErrNoRows) {
			code = derrors.CodeNotFound
		}
		return client.NodeClientBinding{}, bindingGetError(code, nodeID, clientID, "read", err)
	}
	slog.DebugContext(ctx, EventBindingRepoGet, "node_id", nodeID, "client_id", clientID)
	return got, nil
}

func bindingGetError(code derrors.Code, nodeID, clientID, phase string, cause error) error {
	return derrors.New(code, "binding read failed").WithOp("storeclients.Repository.GetBinding").
		WithContext("event", EventBindingRepoGet, "node_id", nodeID, "client_id", clientID, "phase", phase).WithWrap(cause)
}
