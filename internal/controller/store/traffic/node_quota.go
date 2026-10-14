// Package traffic provides Controller traffic persistence seams.
package traffic

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

const (
	// CodeNodeQuotaPutFailed identifies database failures while replacing one
	// Node quota policy.
	CodeNodeQuotaPutFailed derrors.Code = "traffic.node_quota_put_failed"
	// CodeNodeQuotaGetFailed identifies database failures while reading one
	// Node quota policy.
	CodeNodeQuotaGetFailed derrors.Code = "traffic.node_quota_get_failed"
	operationPut                        = "storetraffic.Repository.PutNodeQuota"
	operationGet                        = "storetraffic.Repository.GetNodeQuota"
)

const (
	putNodeQuotaSQL = `
INSERT INTO node_quota_policies (node_id, quota_bytes, mode,reset_policy,recent_reset_policy)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(node_id) DO UPDATE SET
    quota_bytes = excluded.quota_bytes,
    mode = excluded.mode,
 reset_policy=excluded.reset_policy,
 recent_reset_policy=excluded.recent_reset_policy
RETURNING node_id, quota_bytes, mode,reset_policy,recent_reset_policy`
	getNodeQuotaSQL = `
SELECT node_id, quota_bytes, mode,reset_policy,recent_reset_policy
FROM node_quota_policies
WHERE node_id = ?`
)

// Repository binds the caller-owned Controller database. It does not open,
// migrate, or close the database.
type Repository struct {
	db *sql.DB
}

// NewRepository binds db without taking ownership of its lifecycle.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// PutNodeQuota atomically replaces the explicit policy for one Node and
// returns the values returned by SQLite. It does not touch any other Node or
// interpret quota zero.
func (r *Repository) PutNodeQuota(ctx context.Context, policy controllertraffic.NodeQuotaPolicy) (controllertraffic.NodeQuotaPolicy, error) {
	if ctx == nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Invalid("node quota policy input is invalid", operationPut, "phase", "context")
	}
	if err := ctx.Err(); err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaPutFailed, "node quota policy put failed").
			WithOp(operationPut).
			WithContext("phase", "context").
			WithWrap(err)
	}
	if err := policy.Validate(); err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Invalid("node quota policy input is invalid", operationPut, "phase", "entity")
	}
	if r == nil || r.db == nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Unavailable("node quota repository is unavailable", operationPut, "phase", "dependencies")
	}

	var (
		got                 controllertraffic.NodeQuotaPolicy
		modeText            string
		resetRaw, recentRaw sql.NullString
	)
	if err := r.db.QueryRowContext(ctx, putNodeQuotaSQL, policy.NodeID, policy.QuotaBytes, policy.Mode, encodeReset(policy.ResetPolicy), encodeReset(policy.RecentResetPolicy)).Scan(
		&got.NodeID,
		&got.QuotaBytes,
		&modeText,
		&resetRaw, &recentRaw,
	); err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaPutFailed, "node quota policy put failed").
			WithOp(operationPut).
			WithContext("phase", "upsert").
			WithWrap(err)
	}
	got.Mode = trafficpolicy.NodeUsageMode(modeText)
	return decodeResetPolicy(got, resetRaw, recentRaw)
}

// GetNodeQuota reads one explicit Node policy. It does not create or default a
// missing row.
func (r *Repository) GetNodeQuota(ctx context.Context, nodeID string) (controllertraffic.NodeQuotaPolicy, error) {
	if ctx == nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Invalid("node quota policy get input is invalid", operationGet, "phase", "context", "node_id", nodeID)
	}
	if err := ctx.Err(); err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaGetFailed, "node quota policy get failed").
			WithOp(operationGet).
			WithContext("phase", "context", "node_id", nodeID).
			WithWrap(err)
	}
	if nodeID == "" {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Invalid("node quota policy get input is invalid", operationGet, "phase", "entity", "node_id", nodeID)
	}
	if r == nil || r.db == nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Unavailable("node quota repository is unavailable", operationGet, "phase", "dependencies", "node_id", nodeID)
	}

	var (
		got                 controllertraffic.NodeQuotaPolicy
		modeText            string
		resetRaw, recentRaw sql.NullString
	)
	if err := r.db.QueryRowContext(ctx, getNodeQuotaSQL, nodeID).Scan(
		&got.NodeID,
		&got.QuotaBytes,
		&modeText,
		&resetRaw, &recentRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return controllertraffic.NodeQuotaPolicy{}, derrors.NotFound("node quota policy was not found", operationGet, "phase", "lookup", "node_id", nodeID).WithWrap(err)
		}
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaGetFailed, "node quota policy get failed").
			WithOp(operationGet).
			WithContext("phase", "query", "node_id", nodeID).
			WithWrap(err)
	}
	got.Mode = trafficpolicy.NodeUsageMode(modeText)
	return decodeResetPolicy(got, resetRaw, recentRaw)
}

func encodeReset(p *trafficpolicy.FixedResetPolicy) any {
	if p == nil {
		return nil
	}
	raw, _ := json.Marshal(p)
	return string(raw)
}
func decodeResetPolicy(p controllertraffic.NodeQuotaPolicy, reset, recent sql.NullString) (controllertraffic.NodeQuotaPolicy, error) {
	if reset.Valid {
		if err := json.Unmarshal([]byte(reset.String), &p.ResetPolicy); err != nil {
			return controllertraffic.NodeQuotaPolicy{}, err
		}
	}
	if recent.Valid {
		if err := json.Unmarshal([]byte(recent.String), &p.RecentResetPolicy); err != nil {
			return controllertraffic.NodeQuotaPolicy{}, err
		}
	}
	return p, nil
}
