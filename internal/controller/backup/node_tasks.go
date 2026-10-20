package backup

import (
	"context"
	"encoding/json"
	"errors"

	task "github.com/wcyws/xui/internal/contracts/task"
)

func (s *NodeRecoveryService) nodeInterrupted(ctx context.Context, t task.Task) error {
	var value NodeRestoreResult
	if err := json.Unmarshal(t.Payload, &value); err != nil {
		return err
	}
	value.Outcome = "unknown"
	value.ErrorCode = "node.restore_process_interrupted"
	return errors.Join(errors.New("original Node restore admission unavailable"), s.persistNodeRestore(ctx, t.ID, value))
}
func (s *NodeRecoveryService) RecoverInterrupted(ctx context.Context) error {
	list, err := s.store.List(ctx, task.TaskFilter{Kind: NodeRestoreTaskKind})
	if err != nil {
		return err
	}
	for _, t := range list {
		if t.Status != task.StatusQueued && t.Status != task.StatusRunning {
			continue
		}
		var value NodeRestoreResult
		if err := json.Unmarshal(t.Payload, &value); err != nil {
			return err
		}
		value.Outcome = "unknown"
		value.ErrorCode = "node.restore_process_interrupted"
		if err := s.persistNodeRestore(ctx, t.ID, value); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, task.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
