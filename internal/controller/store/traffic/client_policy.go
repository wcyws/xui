package traffic

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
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
RETURNING client_id, quota_bytes, enabled, expires_at, reset_policy, recent_reset_policy`
	getClientPolicySQL = `
SELECT client_id, quota_bytes, enabled, expires_at, reset_policy, recent_reset_policy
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

	var active, recent sql.NullString
	var (
		got          controllertraffic.GlobalClientPolicy
		enabledValue int64
		expiresAt    sql.NullString
	)
	if err := r.db.QueryRowContext(ctx, putClientPolicySQL, policy.ClientID, policy.QuotaBytes, enabled, expiresAtRaw).Scan(
		&got.ClientID,
		&got.QuotaBytes,
		&enabledValue,
		&expiresAt, &active, &recent,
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
	for _, field := range []struct {
		raw sql.NullString
		dst **trafficpolicy.FixedResetPolicy
	}{{active, &got.ResetPolicy}, {recent, &got.RecentResetPolicy}} {
		if field.raw.Valid {
			var p trafficpolicy.FixedResetPolicy
			if err := json.Unmarshal([]byte(field.raw.String), &p); err != nil {
				return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyPutFailed, "client policy put failed").WithWrap(err)
			}
			*field.dst = &p
		}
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

	return getClientPolicy(ctx, r.db, clientID)
}

type clientPolicyQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func getClientPolicy(ctx context.Context, q clientPolicyQueryer, clientID string) (controllertraffic.GlobalClientPolicy, error) {
	var (
		got          controllertraffic.GlobalClientPolicy
		enabledValue int64
		expiresAt    sql.NullString
	)
	var active, recent sql.NullString
	if err := q.QueryRowContext(ctx, getClientPolicySQL, clientID).Scan(
		&got.ClientID,
		&got.QuotaBytes,
		&enabledValue,
		&expiresAt, &active, &recent,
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
	for _, field := range []struct {
		raw sql.NullString
		dst **trafficpolicy.FixedResetPolicy
	}{{active, &got.ResetPolicy}, {recent, &got.RecentResetPolicy}} {
		if field.raw.Valid {
			var p trafficpolicy.FixedResetPolicy
			if err := json.Unmarshal([]byte(field.raw.String), &p); err != nil {
				return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyGetFailed, "client policy get failed").WithWrap(err)
			}
			*field.dst = &p
		}
	}
	return got, nil
}

// LockClientPolicyTx takes SQLite write ownership before identity/policy reads.
func (r *Repository) LockClientPolicyTx(ctx context.Context, tx *sql.Tx, id string) error {
	_, err := tx.ExecContext(ctx, `UPDATE client_quota_policies SET client_id=client_id WHERE client_id=?`, id)
	return err
}
func (r *Repository) GetClientPolicyTx(ctx context.Context, tx *sql.Tx, id string) (controllertraffic.GlobalClientPolicy, error) {
	return getClientPolicy(ctx, tx, id)
}
func (r *Repository) PutClientPolicyTx(ctx context.Context, tx *sql.Tx, p controllertraffic.GlobalClientPolicy) (controllertraffic.GlobalClientPolicy, error) {
	if err := p.Validate(); err != nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.Invalid("client policy input is invalid", operationPutClientPolicy).WithWrap(err)
	}
	var expiry, active, recent any
	if p.ExpiresAt != nil {
		expiry = p.ExpiresAt.UTC().Format(time.RFC3339Nano)
	}
	if p.ResetPolicy != nil {
		raw, err := json.Marshal(p.ResetPolicy)
		if err != nil {
			return controllertraffic.GlobalClientPolicy{}, err
		}
		active = string(raw)
	}
	if p.RecentResetPolicy != nil {
		raw, err := json.Marshal(p.RecentResetPolicy)
		if err != nil {
			return controllertraffic.GlobalClientPolicy{}, err
		}
		recent = string(raw)
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO client_quota_policies(client_id,quota_bytes,enabled,expires_at,reset_policy,recent_reset_policy) VALUES(?,?,?,?,?,?)
      ON CONFLICT(client_id) DO UPDATE SET quota_bytes=excluded.quota_bytes,enabled=excluded.enabled,expires_at=excluded.expires_at,reset_policy=excluded.reset_policy,recent_reset_policy=excluded.recent_reset_policy`, p.ClientID, p.QuotaBytes, p.Enabled, expiry, active, recent)
	if err != nil {
		return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyPutFailed, "client policy put failed").WithWrap(err)
	}
	if p.RecentResetPolicy != nil {
		_, err = tx.ExecContext(ctx, `INSERT INTO client_cycle_state(client_id,progress_plan_id,next_reset_at) VALUES(?,?,?) ON CONFLICT(client_id) DO UPDATE SET progress_plan_id=excluded.progress_plan_id,next_reset_at=excluded.next_reset_at,last_reset_at=NULL,last_committed_at=NULL WHERE progress_plan_id<>excluded.progress_plan_id`, p.ClientID, p.RecentResetPolicy.ID(), p.RecentResetPolicy.FirstResetAt.Format(time.RFC3339Nano))
		if err != nil {
			return controllertraffic.GlobalClientPolicy{}, derrors.New(CodeClientPolicyPutFailed, "client policy progress put failed").WithWrap(err)
		}
	}
	return getClientPolicy(ctx, tx, p.ClientID)
}
