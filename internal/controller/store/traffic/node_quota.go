// Package traffic provides Controller traffic persistence seams.
package traffic

import (
	"context"
	"database/sql"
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
INSERT INTO node_quota_policies (node_id, quota_bytes, mode)
VALUES (?, ?, ?)
ON CONFLICT(node_id) DO UPDATE SET
    quota_bytes = excluded.quota_bytes,
    mode = excluded.mode
RETURNING node_id, quota_bytes, mode`
	getNodeQuotaSQL = `
SELECT node_id, quota_bytes, mode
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
		got      controllertraffic.NodeQuotaPolicy
		modeText string
	)
	if err := r.db.QueryRowContext(ctx, putNodeQuotaSQL, policy.NodeID, policy.QuotaBytes, policy.Mode).Scan(
		&got.NodeID,
		&got.QuotaBytes,
		&modeText,
	); err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaPutFailed, "node quota policy put failed").
			WithOp(operationPut).
			WithContext("phase", "upsert").
			WithWrap(err)
	}
	got.Mode = trafficpolicy.NodeUsageMode(modeText)
	return got, nil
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
		got      controllertraffic.NodeQuotaPolicy
		modeText string
	)
	if err := r.db.QueryRowContext(ctx, getNodeQuotaSQL, nodeID).Scan(
		&got.NodeID,
		&got.QuotaBytes,
		&modeText,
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
	return got, nil
}
