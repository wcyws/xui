package tasks

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

// The first statement is a write, so SQLite serializes the MAX/read and insert
// without upgrading an earlier read snapshot. The caller still owns the tx.
const appendLogSQL = `INSERT INTO task_logs
    (task_id, sequence, stream, source, message, created_at)
SELECT id, COALESCE((SELECT MAX(sequence) FROM task_logs WHERE task_id = ?), 0) + 1,
       ?, ?, ?, ?
FROM tasks WHERE id = ?
RETURNING sequence`

func (r *Repository) AppendLog(ctx context.Context, log contracttask.TaskLog) (int64, error) {
	if ctx == nil || !log.ValidInput(contracttask.MaxLogMessageBytes) {
		return 0, logError(derrors.CodeInvalid, "task log input is invalid", "append", log.TaskID, nil)
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return 0, logError(derrors.CodeUnavailable, "task log repository is unavailable", "append", log.TaskID, nil)
	}
	var sequence int64
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		if tx == nil {
			return errors.New("task log transaction is unavailable")
		}
		return tx.QueryRowContext(ctx, appendLogSQL, log.TaskID, log.Stream, log.Source,
			log.Message, time.Now().UTC().Format(time.RFC3339Nano), log.TaskID).Scan(&sequence)
	})
	if err != nil {
		code := derrors.Code("tasks.repo_append_log_failed")
		if errors.Is(err, sql.ErrNoRows) {
			code = derrors.CodeNotFound
		}
		return 0, logError(code, "task log could not be appended", "append", log.TaskID, err)
	}
	if sequence == 0 {
		return 0, logError(derrors.CodeInternal, "task log transaction did not write a record", "append", log.TaskID, nil)
	}
	return sequence, nil
}

// ListLogs releases every query before returning; an events reader never
// holds a transaction while waiting for a producer.
func (r *Repository) ListLogs(ctx context.Context, taskID string, after int64) ([]contracttask.TaskLog, error) {
	if ctx == nil || taskID == "" || after < 0 {
		return nil, logError(derrors.CodeInvalid, "task log cursor is invalid", "list", taskID, nil)
	}
	if r == nil || r.db == nil {
		return nil, logError(derrors.CodeUnavailable, "task log repository is unavailable", "list", taskID, nil)
	}
	var exists int
	if err := r.db.QueryRowContext(ctx, `SELECT 1 FROM tasks WHERE id = ?`, taskID).Scan(&exists); err != nil {
		code := derrors.Code("tasks.repo_list_logs_failed")
		if errors.Is(err, sql.ErrNoRows) {
			code = derrors.CodeNotFound
		}
		return nil, logError(code, "task logs could not be read", "list", taskID, err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT task_id, sequence, stream, source, message, created_at
FROM task_logs WHERE task_id = ? AND sequence > ? ORDER BY sequence ASC LIMIT ?`,
		taskID, after, contracttask.LogBatchSize)
	if err != nil {
		return nil, logError("tasks.repo_list_logs_failed", "task logs could not be read", "list", taskID, err)
	}
	defer rows.Close()
	logs := make([]contracttask.TaskLog, 0)
	for rows.Next() {
		var log contracttask.TaskLog
		var timestamp string
		if err := rows.Scan(&log.TaskID, &log.Sequence, &log.Stream, &log.Source, &log.Message, &timestamp); err != nil {
			return nil, logError("tasks.repo_list_logs_failed", "task logs could not be read", "list", taskID, err)
		}
		created, err := time.Parse(time.RFC3339Nano, timestamp)
		if err != nil {
			return nil, logError("tasks.repo_list_logs_failed", "task log timestamp is invalid", "list", taskID, err)
		}
		log.CreatedAt = created.UTC()
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, logError("tasks.repo_list_logs_failed", "task logs could not be read", "list", taskID, err)
	}
	return logs, nil
}

func logError(code derrors.Code, message, operation, taskID string, cause error) error {
	return derrors.New(code, message).WithOp("storetasks."+operation).
		WithContext("task_id", taskID).WithWrap(cause)
}
