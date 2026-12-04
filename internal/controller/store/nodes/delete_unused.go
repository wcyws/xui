package nodes

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const operationDeleteUnused = "storenodes.Repository.DeleteUnused"

// Only a terminal failure before the first authentication can be retired with its trust intact.
const failedFirstLoginSQL = `kind='node.onboard' AND status='failed' AND phase IN ('password_login','key_login')
    AND json_extract(payload,'$.initial_login')='failed' AND json_extract(payload,'$.management')='pending'
    AND json_extract(payload,'$.trust_conflict') IS NULL`

const nodeUseSQL = `SELECT CASE
    WHEN EXISTS (SELECT 1 FROM node_drafts WHERE node_id=?1) THEN '节点配置草稿'
    WHEN EXISTS (SELECT 1 FROM node_revisions WHERE node_id=?1) THEN '配置修订'
    WHEN EXISTS (SELECT 1 FROM node_client_bindings WHERE node_id=?1) THEN '用户绑定'
    WHEN EXISTS (SELECT 1 FROM node_snapshots WHERE node_id=?1) THEN '管理状态记录'
    WHEN EXISTS (SELECT 1 FROM node_quota_policies WHERE node_id=?1) THEN '节点额度策略'
    WHEN EXISTS (SELECT 1 FROM client_contribution_watermarks WHERE node_id=?1) THEN '用户用量记录'
    WHEN EXISTS (SELECT 1 FROM node_observations WHERE node_id=?1) THEN '节点观察'
    WHEN EXISTS (SELECT 1 FROM node_traffic_history WHERE node_id=?1) THEN '流量历史'
    WHEN EXISTS (SELECT 1 FROM hostnames WHERE node_id=?1) THEN '域名'
    WHEN EXISTS (SELECT 1 FROM certificate_profiles WHERE node_id=?1) THEN '证书配置'
    WHEN EXISTS (SELECT 1 FROM node_proxy_probes WHERE node_id=?1) THEN '代理探测'
    WHEN EXISTS (SELECT 1 FROM client_contribution_history WHERE node_id=?1) THEN '用户流量历史'
    WHEN EXISTS (SELECT 1 FROM tasks WHERE node_id=?1 AND NOT COALESCE((` + failedFirstLoginSQL + `),0)) THEN '执行任务或接入历史'
    WHEN EXISTS (SELECT 1 FROM tasks WHERE node_id=?1) THEN 'failed_registration'
    WHEN EXISTS (SELECT 1 FROM node_ssh_host_keys WHERE node_id=?1) THEN 'SSH 主机信任'
    ELSE '' END`

// DeleteUnused removes only an existing Node with no row in its twelve
// persistent consumers. Existence, guards and DELETE share the original TxRunner.
// The general Delete entry point and SQLite cascade rules remain unchanged.
func (r *Repository) DeleteUnused(ctx context.Context, nodeID string) error {
	if ctx == nil || !validNodeText(nodeID) {
		return unusedDeleteError(derrors.CodeInvalid, "node delete input is invalid", nodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return unusedDeleteError(CodeNodeRepoDeleteFailed, "node repository delete failed", nodeID, err)
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unusedDeleteError(derrors.CodeUnavailable, "node repository is unavailable", nodeID, nil)
	}
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		if tx == nil {
			return errors.New("transaction callback received nil transaction")
		}
		var exists int
		if err := tx.QueryRowContext(ctx, `SELECT 1 FROM nodes WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)`, nodeID).Scan(&exists); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return unusedDeleteError(derrors.CodeNotFound, "node was not found", nodeID, err)
			}
			return err
		}
		var usage string
		if err := tx.QueryRowContext(ctx, nodeUseSQL, nodeID).Scan(&usage); err != nil {
			return err
		}
		switch usage {
		case "failed_registration":
			_, err := tx.ExecContext(ctx, `INSERT INTO removed_node_registrations(node_id) VALUES (?)`, nodeID)
			return err
		case "":
		default:
			return unusedDeleteError(derrors.CodeConflict, "节点仍有"+usage+"，无法移除。", nodeID, nil)
		}
		_, err := tx.ExecContext(ctx, deleteNodeSQL, nodeID)
		return err
	})
	if err != nil {
		if errors.Is(err, derrors.ErrNotFound) || errors.Is(err, derrors.ErrConflict) {
			return err
		}
		return unusedDeleteError(CodeNodeRepoDeleteFailed, "node repository delete failed", nodeID, err)
	}
	slog.DebugContext(ctx, EventNodeRepoDelete, "op", operationDeleteUnused, "phase", "commit", "node_id", nodeID)
	return nil
}

func unusedDeleteError(code derrors.Code, message, nodeID string, cause error) error {
	return derrors.New(code, message).WithOp(operationDeleteUnused).
		WithContext("event", EventNodeRepoDelete, "node_id", nodeID).WithWrap(cause)
}
