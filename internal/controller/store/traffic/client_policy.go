package traffic

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

const (
	// CodeClientPolicyPutFailed identifies database failures while replacing one
	// global Client B policy.
	CodeClientPolicyPutFailed derrors.Code = "traffic.client_policy_put_failed"
	// CodeClientPolicyGetFailed identifies database failures while reading one
	// global Client B policy.
	CodeClientPolicyGetFailed derrors.Code = "traffic.client_policy_get_failed"
	operationPutClientPolicy               = "storetraffic.Repository.PutClientPolicy"
	operationGetClientPolicy               = "storetraffic.Repository.GetClientPolicy"
)

const (
	putClientPolicySQL = `
INSERT INTO client_quota_policies (client_id, quota_bytes, enabled, expires_at)
VALUES (?, ?, ?, ?)
ON CONFLICT(client_id) DO UPDATE SET
    quota_bytes = excluded.quota_bytes,
    enabled = excluded.enabled,
    expires_at = excluded.expires_at
RETURNING client_id, quota_bytes, enabled, expires_at`
	getClientPolicySQL = `
SELECT client_id, quota_bytes, enabled, expires_at
FROM client_quota_policies
WHERE client_id = ?`
)

// PutClientPolicy atomically replaces the explicit policy for one global
// Client and returns the values returned by SQLite. Expiry is normalized for
// storage without changing the caller's time value.
func (r *Repository) PutClientPolicy(ctx context.Context, policy controllertraffic.GlobalClientPolicy) (controllertraffic.GlobalClientPolicy, error) {
	if ctx == nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.Invalid("client policy input is invalid", operationPutClientPolicy, "phase", "context")
	}
	if err := ctx.Err(); err != nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyPutFailed, "client policy put failed").
			WithOp(operationPutClientPolicy).
			WithContext("phase", "context").
			WithWrap(err)
	}
	if err := policy.Validate(); err != nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.Invalid("client policy input is invalid", operationPutClientPolicy, "phase", "entity")
	}
	if r == nil || r.db == nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.Unavailable("client policy repository is unavailable", operationPutClientPolicy, "phase", "dependencies")
	}

	var expiresAtRaw any
	if policy.ExpiresAt != nil {
		expiresAtRaw = policy.ExpiresAt.UTC().Format(time.RFC3339Nano)
	}
	enabled := 0
	if policy.Enabled {
		enabled = 1
	}

	var (
		got          controllertraffic.GlobalClientPolicy
		enabledValue int64
		expiresAt    sql.NullString
	)
	if err := r.db.QueryRowContext(ctx, putClientPolicySQL, policy.ClientID, policy.QuotaBytes, enabled, expiresAtRaw).Scan(
		&got.ClientID,
		&got.QuotaBytes,
		&enabledValue,
		&expiresAt,
	); err != nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyPutFailed, "client policy put failed").
			WithOp(operationPutClientPolicy).
			WithContext("phase", "upsert", "client_id", policy.ClientID).
			WithWrap(err)
	}
	got.Enabled = enabledValue != 0
	if expiresAt.Valid {
		parsed, err := time.Parse(time.RFC3339Nano, expiresAt.String)
		if err != nil {
			return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyPutFailed, "client policy put failed").
				WithOp(operationPutClientPolicy).
				WithContext("phase", "parse_expiry", "client_id", policy.ClientID).
				WithWrap(err)
		}
		parsed = parsed.UTC()
		got.ExpiresAt = &parsed
	}
	return got, nil
}

// GetClientPolicy reads one explicit global Client policy. It does not create
// or default a missing row.
func (r *Repository) GetClientPolicy(ctx context.Context, clientID string) (controllertraffic.GlobalClientPolicy, error) {
	if ctx == nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.Invalid("client policy get input is invalid", operationGetClientPolicy, "phase", "context", "client_id", clientID)
	}
	if err := ctx.Err(); err != nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyGetFailed, "client policy get failed").
			WithOp(operationGetClientPolicy).
			WithContext("phase", "context", "client_id", clientID).
			WithWrap(err)
	}
	if clientID == "" {
		return controllertraffic.GlobalClientPolicy{}, derrors.Invalid("client policy get input is invalid", operationGetClientPolicy, "phase", "entity", "client_id", clientID)
	}
	if r == nil || r.db == nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.Unavailable("client policy repository is unavailable", operationGetClientPolicy, "phase", "dependencies", "client_id", clientID)
	}

	var (
		got          controllertraffic.GlobalClientPolicy
		enabledValue int64
		expiresAt    sql.NullString
	)
	if err := r.db.QueryRowContext(ctx, getClientPolicySQL, clientID).Scan(
		&got.ClientID,
		&got.QuotaBytes,
		&enabledValue,
		&expiresAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return controllertraffic.GlobalClientPolicy{}, derrors.NotFound("client policy was not found", operationGetClientPolicy, "phase", "lookup", "client_id", clientID).WithWrap(err)
		}
		return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyGetFailed, "client policy get failed").
			WithOp(operationGetClientPolicy).
			WithContext("phase", "query", "client_id", clientID).
			WithWrap(err)
	}
	got.Enabled = enabledValue != 0
	if expiresAt.Valid {
		parsed, err := time.Parse(time.RFC3339Nano, expiresAt.String)
		if err != nil {
			return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyGetFailed, "client policy get failed").
				WithOp(operationGetClientPolicy).
				WithContext("phase", "parse_expiry", "client_id", clientID).
				WithWrap(err)
		}
		parsed = parsed.UTC()
		got.ExpiresAt = &parsed
	}
	return got, nil
}
