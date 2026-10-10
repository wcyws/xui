package drafts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	draft "github.com/wcyws/xui/internal/controller/drafts"
)

// GetOrCreateTx initializes only the explicit target in its caller's transaction.
// The original pure GetTx and standalone GetOrCreate retain their contracts.
func (r *Repository) GetOrCreateTx(ctx context.Context, tx *sql.Tx, nodeID string) (draft.Draft, error) {
	current, err := r.GetTx(ctx, tx, nodeID)
	if err == nil {
		return current, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return draft.Draft{}, err
	}
	encoded, err := json.Marshal(draft.EmptyDocument())
	if err != nil {
		return draft.Draft{}, failedGetOrCreateError(nodeID, "document", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := tx.ExecContext(ctx, insertDraftSQL, nodeID, int64(1), string(encoded), now, now); err != nil {
		return draft.Draft{}, failedGetOrCreateError(nodeID, "insert", err)
	}
	return r.GetTx(ctx, tx, nodeID)
}
