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
	// EventClientRepoListBindingsByNode identifies the binding list repository
	// operation. Only the opaque node ID is emitted.
	EventClientRepoListBindingsByNode = "BINDING_REPO_LIST_NODE"
	// CodeClientRepoListBindingsByNodeFailed identifies query, scan,
	// iteration, decode, and timestamp failures while reading bindings.
	CodeClientRepoListBindingsByNodeFailed derrors.Code = "clients.repo_list_bindings_by_node_failed"
	operationListBindingsByNode                         = "storeclients.Repository.ListBindingsByNode"
	// EventClientRepoListBindingsByClient identifies the client binding list
	// operation. Only the opaque client ID is emitted.
	EventClientRepoListBindingsByClient = "BINDING_REPO_LIST_CLIENT"
	// CodeClientRepoListBindingsByClientFailed identifies query, scan,
	// iteration, decode, and timestamp failures while reading bindings.
	CodeClientRepoListBindingsByClientFailed derrors.Code = "clients.repo_list_bindings_by_client_failed"
	operationListBindingsByClient                         = "storeclients.Repository.ListBindingsByClient"
)

const selectBindingListByNodeSQL = `
SELECT node_id, client_id, inbound_ids, enabled, created_at, updated_at
FROM node_client_bindings
WHERE node_id = ?
ORDER BY client_id ASC`

const selectBindingListByClientSQL = `
SELECT node_id, client_id, inbound_ids, enabled, created_at, updated_at
FROM node_client_bindings
WHERE client_id = ?
ORDER BY node_id ASC`

// ListBindingsByNode reads all bindings for one existing node from the
// caller-owned, already-migrated database. It does not use the transaction
// runner and does not own any database lifecycle.
func (r *Repository) ListBindingsByNode(ctx context.Context, nodeID string) ([]client.NodeClientBinding, error) {
	if ctx == nil {
		return nil, invalidListBindingsByNodeError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListBindingsByNodeError(nodeID, "context", err)
	}
	if !validBindingText(nodeID) {
		return nil, invalidListBindingsByNodeError(nodeID, "entity")
	}
	if r == nil || r.db == nil {
		return nil, unavailableListBindingsByNodeError(nodeID)
	}
	return listBindingsByNode(ctx, r.db, nodeID)
}

// ListBindingsByNodeTx reads all bindings for one existing node using only the
// caller-owned transaction. It does not read the repository database or own
// any transaction lifecycle.
func (r *Repository) ListBindingsByNodeTx(ctx context.Context, tx *sql.Tx, nodeID string) ([]client.NodeClientBinding, error) {
	if ctx == nil {
		return nil, invalidListBindingsByNodeError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListBindingsByNodeError(nodeID, "context", err)
	}
	if !validBindingText(nodeID) {
		return nil, invalidListBindingsByNodeError(nodeID, "entity")
	}
	if tx == nil {
		return nil, unavailableListBindingsByNodeError(nodeID)
	}
	return listBindingsByNode(ctx, tx, nodeID)
}

func listBindingsByNode(ctx context.Context, queryer sqlQueryer, nodeID string) ([]client.NodeClientBinding, error) {
	var exists int
	if err := queryer.QueryRowContext(ctx, selectBindingNodeSQL, nodeID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFoundListBindingsByNodeError(nodeID, err)
		}
		return nil, failedListBindingsByNodeError(nodeID, "node_lookup", err)
	}

	rows, err := queryer.QueryContext(ctx, selectBindingListByNodeSQL, nodeID)
	if err != nil {
		return nil, failedListBindingsByNodeError(nodeID, listBindingsByNodeQueryFailurePhase(err), err)
	}

	items := make([]client.NodeClientBinding, 0)
	for rows.Next() {
		var (
			rowNodeID, clientID string
			inboundIDsRaw       string
			enabledValue        int64
			createdAtRaw        string
			updatedAtRaw        string
		)
		if err := rows.Scan(
			&rowNodeID,
			&clientID,
			&inboundIDsRaw,
			&enabledValue,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			_ = rows.Close()
			return nil, failedListBindingsByNodeError(nodeID, "scan", err)
		}

		binding, err := decodeBinding(rowNodeID, clientID, inboundIDsRaw, enabledValue, createdAtRaw, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListBindingsByNodeError(nodeID, "decode", err)
		}
		items = append(items, binding)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListBindingsByNodeError(nodeID, "rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListBindingsByNodeError(nodeID, "rows", err)
	}

	slog.DebugContext(
		ctx,
		EventClientRepoListBindingsByNode,
		"op", operationListBindingsByNode,
		"node_id", nodeID,
	)
	return items, nil
}

func listBindingsByNodeQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticListBindingsByNodeError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationListBindingsByNode).
		WithContext(
			"event", EventClientRepoListBindingsByNode,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidListBindingsByNodeError(nodeID, phase string) error {
	return diagnosticListBindingsByNodeError(derrors.CodeInvalid, "node binding list input is invalid", phase, nodeID, nil)
}

func unavailableListBindingsByNodeError(nodeID string) error {
	return diagnosticListBindingsByNodeError(derrors.CodeUnavailable, "node binding repository is unavailable", "dependencies", nodeID, nil)
}

func notFoundListBindingsByNodeError(nodeID string, cause error) error {
	return diagnosticListBindingsByNodeError(derrors.CodeNotFound, "node was not found", "lookup", nodeID, cause)
}

func failedListBindingsByNodeError(nodeID, phase string, cause error) error {
	return diagnosticListBindingsByNodeError(CodeClientRepoListBindingsByNodeFailed, "node binding repository list failed", phase, nodeID, cause)
}

// ListBindingsByClient reads every binding for one existing global client from
// the caller-owned, already-migrated database. It does not use the transaction
// runner or own any database lifecycle.
func (r *Repository) ListBindingsByClient(ctx context.Context, clientID string) ([]client.NodeClientBinding, error) {
	if ctx == nil {
		return nil, invalidListBindingsByClientError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListBindingsByClientError(clientID, "context", err)
	}
	if !validBindingText(clientID) {
		return nil, invalidListBindingsByClientError(clientID, "entity")
	}
	if r == nil || r.db == nil {
		return nil, unavailableListBindingsByClientError(clientID)
	}

	return listBindingsByClient(ctx, r.db, clientID)
}

// ListBindingsByClientTx reads all bindings using only the caller-owned transaction.
func (r *Repository) ListBindingsByClientTx(ctx context.Context, tx *sql.Tx, clientID string) ([]client.NodeClientBinding, error) {
	if ctx == nil {
		return nil, invalidListBindingsByClientError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListBindingsByClientError(clientID, "context", err)
	}
	if !validBindingText(clientID) {
		return nil, invalidListBindingsByClientError(clientID, "entity")
	}
	if tx == nil {
		return nil, unavailableListBindingsByClientError(clientID)
	}
	return listBindingsByClient(ctx, tx, clientID)
}

func listBindingsByClient(ctx context.Context, queryer sqlQueryer, clientID string) ([]client.NodeClientBinding, error) {
	var exists int
	if err := queryer.QueryRowContext(ctx, selectBindingClientSQL, clientID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFoundListBindingsByClientError(clientID, err)
		}
		return nil, failedListBindingsByClientError(clientID, "client_lookup", err)
	}

	rows, err := queryer.QueryContext(ctx, selectBindingListByClientSQL, clientID)
	if err != nil {
		phase := "query"
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			phase = "context"
		}
		return nil, failedListBindingsByClientError(clientID, phase, err)
	}

	items := make([]client.NodeClientBinding, 0)
	for rows.Next() {
		var (
			rowNodeID, rowClientID string
			inboundIDsRaw          string
			enabledValue           int64
			createdAtRaw           string
			updatedAtRaw           string
		)
		if err := rows.Scan(
			&rowNodeID,
			&rowClientID,
			&inboundIDsRaw,
			&enabledValue,
			&createdAtRaw,
			&updatedAtRaw,
		); err != nil {
			_ = rows.Close()
			return nil, failedListBindingsByClientError(clientID, "scan", err)
		}

		binding, err := decodeBinding(rowNodeID, rowClientID, inboundIDsRaw, enabledValue, createdAtRaw, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListBindingsByClientError(clientID, "decode", err)
		}
		items = append(items, binding)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListBindingsByClientError(clientID, "rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListBindingsByClientError(clientID, "rows", err)
	}

	slog.DebugContext(
		ctx,
		EventClientRepoListBindingsByClient,
		"op", operationListBindingsByClient,
		"client_id", clientID,
	)
	return items, nil
}

func diagnosticListBindingsByClientError(code derrors.Code, message, phase, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationListBindingsByClient).
		WithContext(
			"event", EventClientRepoListBindingsByClient,
			"phase", phase,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidListBindingsByClientError(clientID, phase string) error {
	return diagnosticListBindingsByClientError(derrors.CodeInvalid, "client binding list input is invalid", phase, clientID, nil)
}

func unavailableListBindingsByClientError(clientID string) error {
	return diagnosticListBindingsByClientError(derrors.CodeUnavailable, "client binding repository is unavailable", "dependencies", clientID, nil)
}

func notFoundListBindingsByClientError(clientID string, cause error) error {
	return diagnosticListBindingsByClientError(derrors.CodeNotFound, "client was not found", "lookup", clientID, cause)
}

func failedListBindingsByClientError(clientID, phase string, cause error) error {
	return diagnosticListBindingsByClientError(CodeClientRepoListBindingsByClientFailed, "client binding repository list failed", phase, clientID, cause)
}
