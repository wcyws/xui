package nodes

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	node "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	// EventNodeRepoUpdate identifies the Node Update repository operation in
	// diagnostics. Only opaque identifiers are emitted.
	EventNodeRepoUpdate = "NODE_REPO_UPDATE"
	// CodeNodeRepoUpdateFailed identifies transaction and persistence failures
	// while updating a Node.
	CodeNodeRepoUpdateFailed derrors.Code = "nodes.repo_update_failed"
	operationUpdate                       = "storenodes.Repository.Update"
)

const (
	selectNodeCreatedAtSQL = `
SELECT created_at, host, ssh_port
FROM nodes
WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)`

	updateNodeSQL = `
UPDATE nodes
SET alias = ?, host = ?, ssh_port = ?, credential_id = ?, updated_at = ?
WHERE id = ?`
)

// Update replaces the mutable fields of one existing Node on the caller-owned
// database. It uses the injected transaction runner exactly once for valid
// input and returns the persisted entity with its stored creation time and
// repository-owned update time.
func (r *Repository) Update(ctx context.Context, input node.Node) (node.Node, error) {
	if ctx == nil {
		return node.Node{}, invalidUpdateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return node.Node{}, failedUpdateError(input, "context", err)
	}
	if err := validateNode(input); err != nil {
		return node.Node{}, invalidUpdateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return node.Node{}, unavailableUpdateError(input)
	}

	// Generate one repository-owned UTC timestamp before entering the
	// transaction. The same instant is persisted and returned verbatim; caller
	// timestamps are deliberately ignored.
	now := time.Now().UTC()
	updated := input
	updated.UpdatedAt = now

	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "callback"
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "query"
		var createdAtRaw, oldHost string
		var oldPort int
		if err := tx.QueryRowContext(ctx, selectNodeCreatedAtSQL, input.ID).Scan(&createdAtRaw, &oldHost, &oldPort); err != nil {
			callbackErr = err
			return err
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			callbackPhase = "parse_created_at"
			callbackErr = err
			return err
		}

		callbackPhase = "exec"
		result, err := tx.ExecContext(
			ctx,
			updateNodeSQL,
			input.Alias,
			input.Host,
			input.SSHPort,
			input.CredentialID,
			now.Format(time.RFC3339Nano),
			input.ID,
		)
		if err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "rows_affected"
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = sql.ErrNoRows
			return sql.ErrNoRows
		}

		if oldHost != input.Host || oldPort != input.SSHPort {
			callbackPhase = "invalidate_trust"
			if _, err := tx.ExecContext(ctx, `UPDATE node_ssh_host_keys SET confirmed = 0, trust_version = trust_version + 1 WHERE node_id = ?`, input.ID); err != nil {
				callbackErr = err
				return err
			}
		}
		updated.CreatedAt = createdAt.UTC()
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if callbackEntered && errors.Is(callbackErr, sql.ErrNoRows) && errors.Is(err, sql.ErrNoRows) {
			return node.Node{}, notFoundUpdateError(input, err)
		}
		return node.Node{}, failedUpdateError(input, updateFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return node.Node{}, failedUpdateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		"node repository update",
		"event", EventNodeRepoUpdate,
		"op", operationUpdate,
		"phase", "commit",
		"node_id", input.ID,
		"credential_id", input.CredentialID,
	)
	return updated, nil
}

func updateFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return "callback"
}

func diagnosticUpdateError(code derrors.Code, message, phase string, input node.Node, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdate).
		WithContext(
			"event", EventNodeRepoUpdate,
			"phase", phase,
			"node_id", input.ID,
			"credential_id", input.CredentialID,
		).
		WithWrap(cause)
}

func invalidUpdateError(input node.Node, phase string) error {
	return diagnosticUpdateError(derrors.CodeInvalid, "node input is invalid", phase, input, nil)
}

func unavailableUpdateError(input node.Node) error {
	return diagnosticUpdateError(derrors.CodeUnavailable, "node repository is unavailable", "dependencies", input, nil)
}

func notFoundUpdateError(input node.Node, cause error) error {
	return diagnosticUpdateError(derrors.CodeNotFound, "node was not found", "lookup", input, cause)
}

func failedUpdateError(input node.Node, phase string, cause error) error {
	return diagnosticUpdateError(CodeNodeRepoUpdateFailed, "node repository update failed", phase, input, cause)
}
