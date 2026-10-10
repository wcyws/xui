package nodes

import (
	"context"
	"database/sql"
	"errors"
	"time"

	node "github.com/wcyws/xui/internal/controller/nodes"
)

// GetTx uses the original record SQL and errors without reading the separate DB.
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, nodeID string) (node.Node, error) {
	if ctx == nil || !validNodeText(nodeID) {
		return node.Node{}, invalidGetError(nodeID, "entity")
	}
	if err := ctx.Err(); err != nil {
		return node.Node{}, failedGetError(nodeID, "context", err)
	}
	if r == nil || tx == nil {
		return node.Node{}, unavailableGetError(nodeID)
	}
	var got node.Node
	var created, updated string
	err := tx.QueryRowContext(ctx, selectNodeGetSQL, nodeID).Scan(&got.ID, &got.Alias, &got.Host, &got.SSHPort, &got.CredentialID, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return node.Node{}, notFoundGetError(nodeID, err)
	}
	if err != nil {
		return node.Node{}, failedGetError(nodeID, getQueryFailurePhase(err), err)
	}
	got.CreatedAt, err = time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return node.Node{}, failedGetError(nodeID, "parse_created_at", err)
	}
	got.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated)
	if err != nil {
		return node.Node{}, failedGetError(nodeID, "parse_updated_at", err)
	}
	got.CreatedAt, got.UpdatedAt = got.CreatedAt.UTC(), got.UpdatedAt.UTC()
	return got, nil
}

// CreateTx preserves standalone Create's validation, dependency, SQL, timestamp
// and conflict semantics. Only its caller owns commit and rollback.
func (r *Repository) CreateTx(ctx context.Context, tx *sql.Tx, input node.Node) (node.Node, error) {
	if ctx == nil {
		return node.Node{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return node.Node{}, failedCreateError(input, "context", err)
	}
	if err := validateNode(input); err != nil {
		return node.Node{}, invalidCreateError(input, "entity")
	}
	if r == nil || tx == nil {
		return node.Node{}, unavailableCreateError(input, "dependencies", nil)
	}
	var foreignKeys int
	if err := tx.QueryRowContext(ctx, foreignKeysSQL).Scan(&foreignKeys); err != nil {
		return node.Node{}, unavailableCreateError(input, "foreign_keys", err)
	}
	if foreignKeys != 1 {
		return node.Node{}, unavailableCreateError(input, "foreign_keys", errForeignKeysDisabled)
	}
	var exists int
	if err := tx.QueryRowContext(ctx, selectCredentialSQL, input.CredentialID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return node.Node{}, notFoundCreateError(input, err)
		}
		return node.Node{}, failedCreateError(input, "credential_lookup", err)
	}
	now := time.Now().UTC()
	result, err := tx.ExecContext(ctx, insertNodeSQL, input.ID, input.Alias, input.Host, input.SSHPort, input.CredentialID, now.Format(time.RFC3339Nano), now.Format(time.RFC3339Nano))
	if err != nil {
		return node.Node{}, failedCreateError(input, "insert", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return node.Node{}, failedCreateError(input, "insert", err)
	}
	if rows == 0 {
		return node.Node{}, conflictCreateError(input, errNodeConflict)
	}
	input.CreatedAt, input.UpdatedAt = now, now
	return input, nil
}
