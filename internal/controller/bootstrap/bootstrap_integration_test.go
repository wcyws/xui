package bootstrap_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type proofNode struct{}

func (proofNode) Get(context.Context, string) (nodes.Node, error) {
	return nodes.Node{ID: "node-proof"}, nil
}

type proofRelease struct{}

func (proofRelease) Resolve(_ context.Context, tag string) (bootstrap.Release, error) {
	r := bootstrap.Release{Tag: tag, Commit: strings.Repeat("a", 40), ID: 1, CLI: map[string]bootstrap.Asset{}, Agent: map[string]bootstrap.Asset{}}
	for _, arch := range []string{"amd64", "arm64"} {
		a := bootstrap.Asset{Name: "fixture", URL: "https://github.com/wcyws/xui-releases/fixture", SHA256: strings.Repeat("b", 64), Size: 1, ID: 1}
		r.CLI[arch] = a
		r.Agent[arch] = a
	}
	return r, nil
}

type lostReceipt struct {
	entered chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func (r *lostReceipt) Run(ctx context.Context, _ string, _ string, _ []byte) (sshtransport.CommandResult, error) {
	r.calls.Add(1)
	close(r.entered)
	select {
	case <-r.release:
	case <-ctx.Done():
		return sshtransport.CommandResult{}, ctx.Err()
	}
	return sshtransport.CommandResult{Stdout: []byte(`{"outcome":`)}, errors.New("connection lost after remote start")
}
func TestHTTPBootstrapLostReceiptPersistsUnknownWithoutReplay(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	registry := tasks.NewHandlerRegistry()
	dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(repo, registry))
	remote := &lostReceipt{entered: make(chan struct{}), release: make(chan struct{})}
	service := bootstrap.NewService(proofNode{}, proofRelease{}, remote, tasks.NewTaskCreator(repo), repo, dispatcher)
	if err := registry.RegisterHandler(bootstrap.TaskKind, service.HandleTask); err != nil {
		t.Fatal(err)
	}
	if err := service.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	dispatcher.Start(ctx)
	defer dispatcher.Shutdown()
	router := httpapi.BuildRouter(httpapi.Services{NodeBootstrapper: service, TaskReader: tasks.NewTaskReader(repo), SPA: http.NotFoundHandler()})
	body := `{"node_release":"v0.1.0-proof","core":{"type":"xray","version":"26.7.28","api_address":"127.0.0.1:19813"}}`
	requestCtx, cancel := context.WithCancel(ctx)
	request := httptest.NewRequest("POST", "/api/v1/nodes/node-proof/bootstrap", strings.NewReader(body)).WithContext(requestCtx)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != 202 {
		t.Fatalf("HTTP %d %s", response.Code, response.Body)
	}
	var accepted struct {
		Data contracttask.Task `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &accepted); err != nil {
		t.Fatal(err)
	}
	if accepted.Data.Status != contracttask.StatusQueued || accepted.Data.Kind != bootstrap.TaskKind {
		t.Fatalf("accepted %s", response.Body)
	}
	cancel()
	select {
	case <-remote.entered:
	case <-time.After(time.Second):
		t.Fatal("handler not dispatched")
	}
	close(remote.release)
	var terminal contracttask.Task
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		terminal, err = repo.Get(ctx, accepted.Data.ID)
		if err != nil {
			t.Fatal(err)
		}
		if terminal.Status == contracttask.StatusFailed {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	var result bootstrap.Result
	_ = json.Unmarshal(terminal.Payload, &result)
	if terminal.Status != contracttask.StatusFailed || terminal.Phase != "unknown" || result.Outcome != "unknown" {
		t.Fatalf("terminal %#v result %#v", terminal, result)
	}
	// A new process classifies persisted queued input; it cannot rebuild private plans.
	old, err := tasks.NewTaskCreator(repo).CreateTask(ctx, bootstrap.TaskKind, terminal.NodeID, terminal.Payload)
	if err != nil {
		t.Fatal(err)
	}
	restarted := bootstrap.NewService(proofNode{}, proofRelease{}, remote, tasks.NewTaskCreator(repo), repo, dispatcher)
	if err := restarted.RecoverInterrupted(ctx); err != nil {
		t.Fatal(err)
	}
	previous, err := repo.Get(ctx, old.ID)
	if err != nil {
		t.Fatal(err)
	}
	if previous.Status != contracttask.StatusFailed || previous.Phase != "unknown" || remote.calls.Load() != 1 {
		t.Fatalf("replayed/interrupted task %#v", previous)
	}
	retry := strings.Replace(body, `"core":`, `"retry_of":"`+terminal.ID+`","core":`, 1)
	rejected := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/api/v1/nodes/node-proof/bootstrap", strings.NewReader(retry))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rejected, req)
	if rejected.Code != 409 {
		t.Fatalf("unknown retry HTTP %d %s", rejected.Code, rejected.Body)
	}
	read := httptest.NewRecorder()
	router.ServeHTTP(read, httptest.NewRequest("GET", "/api/v1/tasks/"+terminal.ID, nil))
	if read.Code != 200 || !strings.Contains(read.Body.String(), `"status":"failed"`) {
		t.Fatalf("GET %d %s", read.Code, read.Body)
	}
}

func TestDDInlineBootstrapUsesOriginalDispatcherTask(t *testing.T) {
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	repo := storetasks.NewRepository(db, storecore.NewTransactor(db))
	registry := tasks.NewHandlerRegistry()
	dispatcher := tasks.NewDispatcher(tasks.NewTaskRunner(repo, registry))
	creator := tasks.NewTaskCreator(repo)
	remote := &lostReceipt{entered: make(chan struct{}), release: make(chan struct{})}
	close(remote.release)
	service := bootstrap.NewService(proofNode{}, proofRelease{}, remote, creator, repo, dispatcher)
	plan, err := bootstrap.BuildReinstallPlan(ctx, "node-proof", bootstrap.Options{NodeRelease: "v0.1.4", Core: bootstrap.CoreOptions{Type: "xray", Version: "26.9.9", APIAddress: "127.0.0.1:19815"}}, proofRelease{})
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.RegisterHandler("node.dd", func(ctx context.Context, task contracttask.Task) error {
		_, err := service.ExecutePlan(ctx, task.ID, plan, func(result bootstrap.Result, progress int) error {
			raw, err := json.Marshal(result)
			if err != nil {
				return err
			}
			return repo.UpdatePayload(ctx, task.ID, raw, result.Phase, progress)
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	dispatcher.Start(ctx)
	defer dispatcher.Shutdown()
	node := "node-proof"
	task, err := dispatcher.Enqueue(func() (contracttask.Task, error) {
		return creator.CreateTask(ctx, "node.dd", &node, json.RawMessage(`{}`))
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		current, err := repo.Get(ctx, task.ID)
		if err != nil {
			t.Fatal(err)
		}
		if current.Status == contracttask.StatusFailed {
			var result bootstrap.Result
			if err := json.Unmarshal(current.Payload, &result); err != nil || result.Outcome != "unknown" {
				t.Fatalf("lost receipt misclassified: %s %v", current.Payload, err)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("inline execution did not settle on the single Dispatcher")
		}
		time.Sleep(10 * time.Millisecond)
	}
	list, err := repo.List(ctx, contracttask.TaskFilter{})
	if err != nil || len(list) != 1 || list[0].ID != task.ID {
		t.Fatalf("execution created another Task: %#v %v", list, err)
	}
}
