package clients

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

const (
	// EventClientRepoGet identifies the Client Get repository operation in
	// diagnostics. Only the opaque stable client ID is emitted.
	EventClientRepoGet = "CLIENT_REPO_GET"
	// CodeClientRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one client.
	CodeClientRepoGetFailed derrors.Code = "clients.repo_get_failed"
	operationGet                         = "storeclients.Repository.Get"
)

const selectClientGetSQL = `
SELECT id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at
FROM clients
WHERE id = ?`

// Get reads one GlobalClient by its exact stable ID from the caller-owned,
// already-migrated database. It does not use the repository transaction seam or
// own any database lifecycle.
func (r *Repository) Get(ctx context.Context, clientID string) (client.GlobalClient, error) {
	if ctx == nil {
		return client.GlobalClient{}, invalidGetError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.GlobalClient{}, failedGetError(clientID, "context", err)
	}
	if !validClientText(clientID) {
		return client.GlobalClient{}, invalidGetError(clientID, "entity")
	}
	if r == nil || r.db == nil {
		return client.GlobalClient{}, unavailableGetError(clientID)
	}
	return getClient(ctx, r.db, clientID)
}

// GetTx reads one GlobalClient using only the caller-owned transaction. It
// does not read the repository database or own any transaction lifecycle.
func (r *Repository) GetTx(ctx context.Context, tx *sql.Tx, clientID string) (client.GlobalClient, error) {
	if ctx == nil {
		return client.GlobalClient{}, invalidGetError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.GlobalClient{}, failedGetError(clientID, "context", err)
	}
	if !validClientText(clientID) {
		return client.GlobalClient{}, invalidGetError(clientID, "entity")
	}
	if tx == nil {
		return client.GlobalClient{}, unavailableGetError(clientID)
	}
	return getClient(ctx, tx, clientID)
}

func getClient(ctx context.Context, queryer sqlQueryer, clientID string) (client.GlobalClient, error) {
	var (
		got                        client.GlobalClient
		createdAtRaw, updatedAtRaw string
	)
	if err := queryer.QueryRowContext(ctx, selectClientGetSQL, clientID).Scan(
		&got.ID,
		&got.Name,
		&got.Email,
		&got.VLESSUUID,
		&got.HY2Auth,
		&got.XrayUserStatIdentity,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return client.GlobalClient{}, notFoundGetError(clientID, err)
		}
		return client.GlobalClient{}, failedGetError(clientID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return client.GlobalClient{}, failedGetError(clientID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return client.GlobalClient{}, failedGetError(clientID, "parse_updated_at", err)
	}
	got.CreatedAt = createdAt.UTC()
	got.UpdatedAt = updatedAt.UTC()

	slog.DebugContext(
		ctx,
		EventClientRepoGet,
		"op", operationGet,
		"client_id", clientID,
	)
	return got, nil
}

func getQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticGetError(code derrors.Code, message, phase, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventClientRepoGet,
			"phase", phase,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidGetError(clientID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "client get input is invalid", phase, clientID, nil)
}

func unavailableGetError(clientID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", clientID, nil)
}

func notFoundGetError(clientID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "client was not found", "lookup", clientID, cause)
}

func failedGetError(clientID, phase string, cause error) error {
	return diagnosticGetError(CodeClientRepoGetFailed, "client repository get failed", phase, clientID, cause)
}
