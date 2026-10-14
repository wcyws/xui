package traffic

import (
	"context"
	"database/sql"
	"errors"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

// GetNodeQuotaTx reads only the explicit A row in the caller's transaction.
func (r *Repository) GetNodeQuotaTx(ctx context.Context, tx *sql.Tx, id string) (controllertraffic.NodeQuotaPolicy, error) {
	if ctx == nil || id == "" {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Invalid("node quota policy get input is invalid", operationGet)
	}
	if r == nil || tx == nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Unavailable("node quota repository is unavailable", operationGet)
	}
	var p controllertraffic.NodeQuotaPolicy
	var mode string
	var reset, recent sql.NullString
	err := tx.QueryRowContext(ctx, getNodeQuotaSQL, id).Scan(&p.NodeID, &p.QuotaBytes, &mode, &reset, &recent)
	if errors.Is(err, sql.ErrNoRows) {
		return controllertraffic.NodeQuotaPolicy{}, derrors.NotFound("node quota policy was not found", operationGet).WithWrap(err)
	}
	if err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaGetFailed, "node quota policy get failed").WithOp(operationGet).WithWrap(err)
	}
	p.Mode = trafficpolicy.NodeUsageMode(mode)
	return decodeResetPolicy(p, reset, recent)
}

// PutNodeQuotaTx preserves the original exact zero/mode and SQL readback.
func (r *Repository) PutNodeQuotaTx(ctx context.Context, tx *sql.Tx, p controllertraffic.NodeQuotaPolicy) (controllertraffic.NodeQuotaPolicy, error) {
	if ctx == nil || p.Validate() != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Invalid("node quota policy input is invalid", operationPut)
	}
	if r == nil || tx == nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.Unavailable("node quota repository is unavailable", operationPut)
	}
	var got controllertraffic.NodeQuotaPolicy
	var mode string
	var reset, recent sql.NullString
	if err := tx.QueryRowContext(ctx, putNodeQuotaSQL, p.NodeID, p.QuotaBytes, p.Mode, encodeReset(p.ResetPolicy), encodeReset(p.RecentResetPolicy)).Scan(&got.NodeID, &got.QuotaBytes, &mode, &reset, &recent); err != nil {
		return controllertraffic.NodeQuotaPolicy{}, derrors.New(CodeNodeQuotaPutFailed, "node quota policy put failed").WithOp(operationPut).WithWrap(err)
	}
	got.Mode = trafficpolicy.NodeUsageMode(mode)
	return decodeResetPolicy(got, reset, recent)
}
