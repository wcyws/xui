package tasks_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

func TestDispatcherShutdownCollectsAcceptedTasks(t *testing.T) {
	ctx := context.Background()
	db := openTaskRunnerDB(t, ctx)
	repository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	registry := controllertasks.NewHandlerRegistry()
	started := make(chan string, 2)
	if err := registry.RegisterHandler("shutdown-probe", func(ctx context.Context, task contracttask.Task) error {
		started <- task.ID
		<-ctx.Done()
		persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		return errors.Join(ctx.Err(), repository.UpdatePayload(persistCtx, task.ID, json.RawMessage(`{"outcome":"unknown"}`), "unknown", 0))
	}); err != nil {
		t.Fatal(err)
	}
	dispatcher := controllertasks.NewDispatcher(controllertasks.NewTaskRunner(repository, registry))
	dispatcher.Start(ctx)
	t.Cleanup(dispatcher.Shutdown)
	requestCtx, finishRequest := context.WithCancel(ctx)
	defer finishRequest()
	create := func(id string) (contracttask.Task, error) {
		return dispatcher.Enqueue(func() (contracttask.Task, error) {
			return repository.Create(requestCtx, contracttask.Task{ID: id, Kind: "shutdown-probe", Payload: json.RawMessage(`{"outcome":"queued"}`), Status: contracttask.StatusQueued})
		})
	}
	first, err := create("accepted-running")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case id := <-started:
		if id != first.ID {
			t.Fatal("execution order changed")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("accepted task did not start")
	}
	second, err := create("accepted-queued")
	if err != nil {
		t.Fatal(err)
	}
	finishRequest()
	if got, err := repository.Get(ctx, second.ID); err != nil || got.Status != contracttask.StatusQueued {
		t.Fatal("queued task overlapped the running task")
	}
	collected := make(chan struct{})
	go func() { dispatcher.Shutdown(); close(collected) }()
	select {
	case <-collected:
	case <-time.After(3 * time.Second):
		t.Fatal("shutdown did not collect accepted tasks")
	}
	for _, id := range []string{first.ID, second.ID} {
		got, err := repository.Get(ctx, id)
		if err != nil || got.Status != contracttask.StatusFailed || got.Phase != "unknown" || string(got.Payload) != `{"outcome":"unknown"}` {
			t.Fatal("shutdown returned before terminal result persistence")
		}
	}
	createdAfterStop := false
	if _, err := dispatcher.Enqueue(func() (contracttask.Task, error) {
		createdAfterStop = true
		return contracttask.Task{}, nil
	}); err == nil || createdAfterStop {
		t.Fatal("stopped dispatcher persisted another task")
	}
	// The caller can close its database immediately after collection.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTaskRunnerCollectsFinishedTaskDuringShutdownDatabaseWait(t *testing.T) {
	ctx := context.Background()
	db := openTaskRunnerDB(t, ctx)
	db.SetMaxOpenConns(1)
	repository := storetasks.NewRepository(db, storecore.NewTransactor(db))
	created, err := repository.Create(ctx, contracttask.Task{ID: "finished-before-shutdown", Kind: "finished-probe", Payload: json.RawMessage(`{"outcome":"queued"}`), Status: contracttask.StatusQueued})
	if err != nil {
		t.Fatal(err)
	}
	registry := controllertasks.NewHandlerRegistry()
	handlerFinished := make(chan struct{})
	releaseHandler := make(chan struct{})
	if err := registry.RegisterHandler(created.Kind, func(ctx context.Context, task contracttask.Task) error {
		if err := repository.UpdatePayload(ctx, task.ID, json.RawMessage(`{"outcome":"complete"}`), "complete", 100); err != nil {
			return err
		}
		close(handlerFinished)
		<-releaseHandler
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	processCtx, stopProcess := context.WithCancel(ctx)
	defer stopProcess()
	type result struct {
		task contracttask.Task
		err  error
	}
	done := make(chan result, 1)
	go func() {
		task, err := controllertasks.NewTaskRunner(repository, registry).RunTask(processCtx, created.ID)
		done <- result{task: task, err: err}
	}()
	select {
	case <-handlerFinished:
	case <-time.After(3 * time.Second):
		t.Fatal("handler did not finish its actual persisted result")
	}
	// Hold the only actual SQLite connection while the runner collects its
	// already-completed result. Stop the process during that real DB wait.
	connection, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	waitCount := db.Stats().WaitCount
	close(releaseHandler)
	deadline := time.Now().Add(3 * time.Second)
	for db.Stats().WaitCount == waitCount && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if db.Stats().WaitCount == waitCount {
		t.Fatal("runner did not reach the actual database wait")
	}
	stopProcess()
	select {
	case early := <-done:
		_ = connection.Close()
		t.Fatalf("finished task was abandoned during shutdown: status=%s error=%v", early.task.Status, early.err)
	case <-time.After(50 * time.Millisecond):
	}
	if err := connection.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-done:
		if got.err != nil || got.task.Status != contracttask.StatusSuccess || got.task.Phase != "complete" || got.task.Progress != 100 || string(got.task.Payload) != `{"outcome":"complete"}` {
			t.Fatal("finished task was not collected with its persistent result")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("runner did not finish after the SQLite resource was released")
	}
}
