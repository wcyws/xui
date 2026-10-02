package tasks

import (
	"context"
	"log/slog"
	"sync"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

// Dispatcher runs accepted tasks in process order. It never restores or
// replays a previous process's queue. Shutdown cancels execution and collects
// every accepted task before the caller closes its resources.
type Dispatcher struct {
	runner    *TaskRunner
	mu        sync.Mutex
	queue     []string
	accepting bool
	ctx       context.Context
	cancel    context.CancelFunc
	wake      chan struct{}
	done      chan struct{}
}

func NewDispatcher(runner *TaskRunner) *Dispatcher {
	return &Dispatcher{runner: runner, wake: make(chan struct{}, 1), done: make(chan struct{})}
}

func (d *Dispatcher) Start(ctx context.Context) {
	d.mu.Lock()
	d.ctx, d.cancel = context.WithCancel(ctx)
	d.accepting = true
	d.mu.Unlock()
	go d.run()
}

// Enqueue persists and attaches the domain's frozen input before the task can
// run. Creation and acceptance share the shutdown lock; request context is
// used only by create, while execution uses the process context.
func (d *Dispatcher) Enqueue(create func() (contracttask.Task, error)) (contracttask.Task, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.accepting || d.ctx.Err() != nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "task dispatcher is not accepting tasks")
	}
	task, err := create()
	if err != nil {
		return contracttask.Task{}, err
	}
	d.queue = append(d.queue, task.ID)
	select {
	case d.wake <- struct{}{}:
	default:
	}
	return task, nil
}

func (d *Dispatcher) Shutdown() {
	d.mu.Lock()
	d.accepting = false
	d.cancel()
	d.mu.Unlock()
	select {
	case d.wake <- struct{}{}:
	default:
	}
	<-d.done
}

func (d *Dispatcher) run() {
	defer close(d.done)
	for {
		d.mu.Lock()
		if len(d.queue) > 0 {
			id := d.queue[0]
			d.queue = d.queue[1:]
			d.mu.Unlock()
			if _, err := d.runner.RunTask(d.ctx, id); err != nil {
				// Domain result/cause lives in its safe persistent payload.
				slog.Debug("TASK_EXECUTION_FAILED", "task_id", id)
			}
			continue
		}
		stopped := !d.accepting
		d.mu.Unlock()
		if stopped {
			return
		}
		<-d.wake
	}
}
