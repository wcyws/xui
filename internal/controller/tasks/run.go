package tasks

import (
	"context"
	"errors"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

var (
	errTaskHandlerNotFound = errors.New("task handler is not registered")
	errTaskNotQueued       = errors.New("task is not queued")
)

// TaskRunnerRepository is the narrow persistence seam consumed by the task
// runner.
type TaskRunnerRepository interface {
	Get(context.Context, string) (contracttask.Task, error)
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}

// TaskRunner runs one queued Task through its exact registered handler.
type TaskRunner struct {
	repository TaskRunnerRepository
	registry   *HandlerRegistry
}

// NewTaskRunner binds the caller-owned Task repository and handler registry.
func NewTaskRunner(repository TaskRunnerRepository, registry *HandlerRegistry) *TaskRunner {
	return &TaskRunner{repository: repository, registry: registry}
}

// RunTask reads one Task, runs its exact registered handler once, and
// persists the running and terminal status transitions.
func (r *TaskRunner) RunTask(ctx context.Context, taskID string) (contracttask.Task, error) {
	task, err := r.repository.Get(ctx, taskID)
	if err != nil {
		return contracttask.Task{}, err
	}

	handler, ok := r.registry.LookupHandler(task.Kind)
	if !ok {
		return contracttask.Task{}, errTaskHandlerNotFound
	}
	if task.Status != contracttask.StatusQueued {
		return contracttask.Task{}, errTaskNotQueued
	}

	running, err := r.repository.UpdateStatus(
		ctx,
		taskID,
		contracttask.StatusRunning,
		task.Phase,
		task.Progress,
	)
	if err != nil {
		return contracttask.Task{}, err
	}

	if err := handler(ctx, running); err != nil {
		_, _ = r.repository.UpdateStatus(
			ctx,
			taskID,
			contracttask.StatusFailed,
			running.Phase,
			running.Progress,
		)
		return contracttask.Task{}, err
	}

	return r.repository.UpdateStatus(
		ctx,
		taskID,
		contracttask.StatusSuccess,
		running.Phase,
		running.Progress,
	)
}
