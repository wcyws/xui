package clients

import (
	"context"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
	"log/slog"
	"time"
)

const (
	// EventClientRepoList identifies the List repository operation in
	// diagnostics. It carries no client material.
	EventClientRepoList = "CLIENT_REPO_LIST"
	// CodeClientRepoListFailed identifies query, scan, iteration, and
	// timestamp failures while reading clients.
	CodeClientRepoListFailed derrors.Code = "clients.repo_list_failed"
	operationList                         = "storeclients.Repository.List"
)

const selectClientListSQL = `
SELECT id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity, created_at, updated_at
FROM clients
ORDER BY id ASC`

// List reads every persisted client in deterministic ID order from the
// caller-owned, already-migrated database. It is read-only and does not use
// the repository transaction seam; callers may construct the repository with a
// nil or typed-nil runner. The filter is currently the empty all-client
// representation and is intentionally not expanded here.
func (r *Repository) List(ctx context.Context, filter client.ClientFilter) ([]client.GlobalClient, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, selectClientListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]client.GlobalClient, 0)
	for rows.Next() {
		var (
			got                        client.GlobalClient
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&got.ID, &got.Name, &got.Email, &got.VLESSUUID, &got.HY2Auth, &got.XrayUserStatIdentity, &createdAtRaw, &updatedAtRaw); err != nil {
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
		got.CreatedAt = createdAt.UTC()
		got.UpdatedAt = updatedAt.UTC()
		items = append(items, got)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListError("rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListError("rows", err)
	}
	slog.DebugContext(ctx, EventClientRepoList, "op", operationList)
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
			"event", EventClientRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "client list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeClientRepoListFailed, "client repository list failed", phase, cause)
}
