package tasks

import (
	"context"
	"errors"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

var (
	errTaskHandlerNotFound = errors.New("task handler is not registered")
	errTaskNotQueued       = errors.New("task is not queued")
)

const taskPersistenceTimeout = 5 * time.Second

// TaskRunnerRepository is the narrow persistence seam consumed by the task
// runner.
type TaskRunnerRepository interface {
	FeedbackRepository
	Get(context.Context, string) (contracttask.Task, error)
	UpdateStatus(context.Context, string, contracttask.Status, string, int) (contracttask.Task, error)
}

// TaskRunner runs one queued Task through its exact registered handler.
type TaskRunner struct {
	repository TaskRunnerRepository
	registry   *HandlerRegistry
	feedback   *Feedback
}

// NewTaskRunner binds the caller-owned Task repository and handler registry.
func NewTaskRunner(repository TaskRunnerRepository, registry *HandlerRegistry) *TaskRunner {
	return &TaskRunner{repository: repository, registry: registry, feedback: NewFeedback(repository)}
}

// RunTask reads one Task, runs its exact registered handler once, and
// persists the running and terminal status transitions.
func (r *TaskRunner) RunTask(ctx context.Context, taskID string) (contracttask.Task, error) {
	// Persistence must finish even when process shutdown cancels execution.
	persistCtx, cancelPersistence := context.WithTimeout(context.WithoutCancel(ctx), taskPersistenceTimeout)
	defer cancelPersistence()
	task, err := r.repository.Get(persistCtx, taskID)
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
		persistCtx,
		taskID,
		contracttask.StatusRunning,
		task.Phase,
		task.Progress,
	)
	if err != nil {
		return contracttask.Task{}, err
	}

	_, feedbackErr := r.feedback.AppendLog(persistCtx, taskID, contracttask.StreamSystem, contracttask.SourceRunner, "Task running.")
	cancelPersistence()
	handlerErr := handler(ctx, running)
	// Cancellation can arrive while the repository waits for its connection,
	// after the handler has finished. Give terminal persistence its own bound.
	persistCtx, cancelTerminal := context.WithTimeout(context.WithoutCancel(ctx), taskPersistenceTimeout)
	defer cancelTerminal()
	message := "Task handler completed."
	if handlerErr != nil {
		message = "Task handler returned an error."
	}
	_, logErr := r.feedback.AppendLog(persistCtx, taskID, contracttask.StreamSystem, contracttask.SourceRunner, message)
	if feedbackErr != nil || logErr != nil {
		handlerErr = errors.Join(handlerErr, feedbackErr, logErr)
	}
	latest, readErr := r.repository.Get(persistCtx, taskID)
	if readErr != nil {
		return contracttask.Task{}, errors.Join(handlerErr, readErr)
	}
	status := contracttask.StatusSuccess
	if handlerErr != nil {
		status = contracttask.StatusFailed
	}
	terminal, writeErr := r.repository.UpdateStatus(
		persistCtx,
		taskID,
		status,
		latest.Phase,
		latest.Progress,
	)
	if handlerErr != nil || writeErr != nil {
		if writeErr == nil {
			return contracttask.Task{}, handlerErr
		}
		return contracttask.Task{}, errors.Join(handlerErr, writeErr)
	}
	return terminal, nil
}
