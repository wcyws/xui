package nodes

import (
	"context"
	"encoding/json"
	"errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/tasks"
	"sync"
	"time"
)

const ProbeTaskKind = "node.probe"

type ProbeNodeReader interface {
	Get(context.Context, string) (Node, error)
}
type ProbeTaskStore interface {
	UpdatePayload(context.Context, string, json.RawMessage, string, int) error
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
	List(context.Context, contracttask.TaskFilter) ([]contracttask.Task, error)
}
type ProbeService struct {
	Nodes      ProbeNodeReader
	Check      func(context.Context, string) error
	Creator    *tasks.TaskCreator
	Store      ProbeTaskStore
	Dispatcher *tasks.Dispatcher
	admission  sync.Map
}

func (s *ProbeService) ProbeNodeNow(ctx context.Context, id string) (contracttask.Task, error) {
	if _, err := s.Nodes.Get(ctx, id); err != nil {
		return contracttask.Task{}, err
	}
	return s.Dispatcher.Enqueue(func() (contracttask.Task, error) {
		raw, _ := json.Marshal(map[string]string{"node_id": id, "outcome": "queued"})
		task, err := s.Creator.CreateTask(ctx, ProbeTaskKind, &id, raw)
		if err == nil {
			s.admission.Store(task.ID, id)
		}
		return task, err
	})
}
func (s *ProbeService) HandleTask(ctx context.Context, task contracttask.Task) error {
	node, ok := s.admission.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("probe was not accepted by this process")
	}
	err := s.Check(ctx, node.(string))
	outcome := "completed"
	if err != nil {
		outcome = "checks_not_successful"
	}
	raw, _ := json.Marshal(map[string]string{"node_id": node.(string), "outcome": outcome})
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return errors.Join(err, s.Store.UpdatePayload(persistCtx, task.ID, raw, outcome, 100))
}
func (s *ProbeService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.Store.List(ctx, contracttask.TaskFilter{Kind: ProbeTaskKind})
	if err != nil {
		return err
	}
	for _, task := range previous {
		if task.Status != contracttask.StatusQueued && task.Status != contracttask.StatusRunning {
			continue
		}
		// Preserve the existing payload evidence; never replay its stored input.
		if _, err := s.Store.UpdateStatus(ctx, task.ID, contracttask.StatusFailed, "process_interrupted", task.Progress); err != nil {
			return err
		}
	}
	return nil
}
