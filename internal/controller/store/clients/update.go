package clients

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const EventClientRepoUpdate = "CLIENT_REPO_UPDATE"
const CodeClientRepoUpdateFailed derrors.Code = "clients.repo_update_failed"

// Update saves the mutable fields in one injected transaction and returns persisted state.
func (r *Repository) Update(ctx context.Context, input client.GlobalClient) (client.GlobalClient, error) {
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.GlobalClient{}, updateError(derrors.CodeUnavailable, "client repository is unavailable", input.ID, nil)
	}
	var updated client.GlobalClient
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		var err error
		updated, err = r.UpdateTx(ctx, tx, input)
		return err
	})
	if err != nil {
		return client.GlobalClient{}, derrors.Wrap(err, CodeClientRepoUpdateFailed, "client repository update failed")
	}
	return updated, nil
}

// UpdateTx changes only four identity fields and the repository's UTC timestamp.
// It never opens or ends the caller's transaction, or writes stable fields.
func (r *Repository) UpdateTx(ctx context.Context, tx *sql.Tx, input client.GlobalClient) (client.GlobalClient, error) {
	if ctx == nil || !validClientText(input.ID) || !validClientText(input.Name) || !validClientText(input.Email) || !validClientText(input.VLESSUUID) || !validClientText(input.HY2Auth) {
		return client.GlobalClient{}, updateError(derrors.CodeInvalid, "client update input is invalid", input.ID, nil)
	}
	if tx == nil {
		return client.GlobalClient{}, updateError(derrors.CodeUnavailable, "client repository is unavailable", input.ID, nil)
	}
	result, err := tx.ExecContext(ctx, `UPDATE clients SET name = ?, email = ?, vless_uuid = ?, hy2_auth = ?, updated_at = ? WHERE id = ?`,
		input.Name, input.Email, input.VLESSUUID, input.HY2Auth, time.Now().UTC().Format(time.RFC3339Nano), input.ID)
	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return client.GlobalClient{}, updateError(derrors.CodeConflict, "client protocol identity already exists", input.ID, err)
		}
		return client.GlobalClient{}, updateError(CodeClientRepoUpdateFailed, "client repository update failed", input.ID, err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return client.GlobalClient{}, updateError(CodeClientRepoUpdateFailed, "client repository update failed", input.ID, err)
	}
	if count == 0 {
		return client.GlobalClient{}, updateError(derrors.CodeNotFound, "client was not found", input.ID, sql.ErrNoRows)
	}
	updated, err := r.GetTx(ctx, tx, input.ID)
	if err != nil {
		return client.GlobalClient{}, err
	}
	slog.DebugContext(ctx, EventClientRepoUpdate, "client_id", input.ID)
	return updated, nil
}

func updateError(code derrors.Code, message, clientID string, cause error) error {
	return derrors.New(code, message).WithOp("storeclients.Repository.Update").WithContext("event", EventClientRepoUpdate, "client_id", clientID).WithWrap(cause)
}
