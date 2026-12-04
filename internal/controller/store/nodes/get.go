package nodes

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	node "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	// EventNodeRepoGet identifies the Node Get repository operation in
	// diagnostics. It carries no node material beyond the opaque ID context.
	EventNodeRepoGet = "NODE_REPO_GET"
	// CodeNodeRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one Node.
	CodeNodeRepoGetFailed derrors.Code = "nodes.repo_get_failed"
	operationGet                       = "storenodes.Repository.Get"
)

const selectNodeGetSQL = `
SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at
FROM nodes
WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)`

// Get reads one Node by its exact ID from the caller-owned, already-migrated
// database. It is read-only and does not use the repository transaction seam.
func (r *Repository) Get(ctx context.Context, nodeID string) (node.Node, error) {
	if ctx == nil {
		return node.Node{}, invalidGetError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return node.Node{}, failedGetError(nodeID, "context", err)
	}
	if !validNodeText(nodeID) {
		return node.Node{}, invalidGetError(nodeID, "entity")
	}
	if r == nil || r.db == nil {
		return node.Node{}, unavailableGetError(nodeID)
	}

	var (
		got                        node.Node
		createdAtRaw, updatedAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectNodeGetSQL, nodeID).Scan(
		&got.ID,
		&got.Alias,
		&got.Host,
		&got.SSHPort,
		&got.CredentialID,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return node.Node{}, notFoundGetError(nodeID, err)
		}
		return node.Node{}, failedGetError(nodeID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return node.Node{}, failedGetError(nodeID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return node.Node{}, failedGetError(nodeID, "parse_updated_at", err)
	}
	got.CreatedAt = createdAt.UTC()
	got.UpdatedAt = updatedAt.UTC()
	return got, nil
}

func getQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticGetError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventNodeRepoGet,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidGetError(nodeID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "node get input is invalid", phase, nodeID, nil)
}

func unavailableGetError(nodeID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "node repository is unavailable", "dependencies", nodeID, nil)
}

func notFoundGetError(nodeID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "node was not found", "lookup", nodeID, cause)
}

func failedGetError(nodeID, phase string, cause error) error {
	return diagnosticGetError(CodeNodeRepoGetFailed, "node repository get failed", phase, nodeID, cause)
}
