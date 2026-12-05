package nodes

import (
	"context"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	node "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	// EventNodeRepoList identifies the Node List repository operation in
	// diagnostics. It carries no node material.
	EventNodeRepoList = "NODE_REPO_LIST"
	// CodeNodeRepoListFailed identifies query, scan, iteration, and timestamp
	// failures while reading Nodes.
	CodeNodeRepoListFailed derrors.Code = "nodes.repo_list_failed"
	operationList                       = "storenodes.Repository.List"
)

const selectNodeListSQL = `
SELECT id, alias, host, ssh_port, credential_id, created_at, updated_at
FROM nodes
WHERE id NOT IN (SELECT node_id FROM removed_node_registrations)
ORDER BY id ASC`

// List reads every persisted Node in deterministic ID order from the
// caller-owned, already-migrated database. The filter is currently the empty
// all-node representation and is intentionally not expanded here.
func (r *Repository) List(ctx context.Context, filter node.NodeFilter) ([]node.Node, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, selectNodeListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]node.Node, 0)
	for rows.Next() {
		var (
			id, alias, host, credentialID string
			sshPort                       int
			createdAtRaw, updatedAtRaw    string
		)
		if err := rows.Scan(&id, &alias, &host, &sshPort, &credentialID, &createdAtRaw, &updatedAtRaw); err != nil {
			_ = rows.Close()
			return nil, failedListError("scan", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_updated_at", err)
		}
		items = append(items, node.Node{
			ID:           id,
			Alias:        alias,
			Host:         host,
			SSHPort:      sshPort,
			CredentialID: credentialID,
			CreatedAt:    createdAt.UTC(),
			UpdatedAt:    updatedAt.UTC(),
		})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListError("rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListError("rows", err)
	}
	return items, nil
}

func listQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticListError(code derrors.Code, message, phase string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationList).
		WithContext(
			"event", EventNodeRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "node list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "node repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeNodeRepoListFailed, "node repository list failed", phase, cause)
}
