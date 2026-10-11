package app

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
	controllertasks "github.com/wcyws/xui/internal/controller/tasks"
)

var (
	errStartControllerHTTP    = errors.New("start controller HTTP failure")
	errStartControllerHTTPS   = errors.New("start controller HTTPS failure")
	errStartControllerPolling = errors.New("start controller polling failure")
)

func TestStartControllerStartsHTTPOnceWithoutPolling(t *testing.T) {
	var typedNil *startControllerScheduler
	for _, test := range []struct {
		name      string
		scheduler NodePollingScheduler
	}{
		{name: "nil", scheduler: nil},
		{name: "typed nil", scheduler: typedNil},
	} {
		t.Run(test.name, func(t *testing.T) {
			logs := captureStartControllerLogs(t)
			server := &startControllerHTTPServer{
				called: make(chan struct{}),
				err:    errStartControllerHTTP,
			}

			err := StartController(context.Background(), startControllerTestController(server, test.scheduler))
			if !errors.Is(err, errStartControllerHTTP) {
				t.Fatalf("StartController() error = %v, want HTTP cause", err)
			}
			if server.calls != 1 {
				t.Fatalf("HTTPServer.Start calls = %d, want 1", server.calls)
			}
			if server.handler == nil {
				t.Fatal("HTTPServer.Start handler is nil")
			}
			if got := strings.Count(logs.String(), "msg="+httpapi.EventRouterBuilt); got != 1 {
				t.Fatalf("router build log count = %d, want 1; logs=%s", got, logs.String())
			}
			if !strings.Contains(logs.String(), EventAppComponentUnavailable) ||
				!strings.Contains(logs.String(), "component=node_polling") {
				t.Fatalf("polling unavailable log = %q, want event and component", logs.String())
			}
		})
	}
}

func TestStartControllerPollingFailureDoesNotBlockHTTP(t *testing.T) {
	logs := captureStartControllerLogs(t)
	scheduler := &startControllerScheduler{
		called: make(chan struct{}),
		err:    errStartControllerPolling,
	}
	server := &startControllerHTTPServer{
		called: make(chan struct{}),
		err:    errStartControllerHTTP,
	}

	err := StartController(context.Background(), startControllerTestController(server, scheduler))
	if !errors.Is(err, errStartControllerHTTP) {
		t.Fatalf("StartController() error = %v, want HTTP cause", err)
	}
	if scheduler.calls != 1 {
		t.Fatalf("NodePollingScheduler.ScheduleNodePolling calls = %d, want 1", scheduler.calls)
	}
	if server.calls != 1 {
		t.Fatalf("HTTPServer.Start calls = %d, want 1", server.calls)
	}
	logOutput := logs.String()
	if !strings.Contains(logOutput, "msg="+EventAppComponentUnavailable) ||
		!strings.Contains(logOutput, "component=node_polling") ||
		!strings.Contains(logOutput, errStartControllerPolling.Error()) {
		t.Fatalf("polling failure log = %q, want event, component, and cause", logOutput)
	}
}

func TestStartControllerHTTPFailureCancelsPollingContextAndPreservesCause(t *testing.T) {
	scheduler := &startControllerScheduler{called: make(chan struct{})}
	server := &startControllerHTTPServer{
		called: make(chan struct{}),
		err:    errStartControllerHTTP,
	}

	err := StartController(context.Background(), startControllerTestController(server, scheduler))
	if !errors.Is(err, errStartControllerHTTP) {
		t.Fatalf("StartController() error = %v, want HTTP cause", err)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("StartController() error = %T, want *DomainError: %v", err, err)
	}
	if domainErr.Code != CodeAppStart {
		t.Fatalf("StartController() error code = %q, want %q", domainErr.Code, CodeAppStart)
	}
	if got := buildControllerContext(domainErr, "event"); got != EventAppStart {
		t.Fatalf("StartController() event = %q, want %q", got, EventAppStart)
	}
	if got := buildControllerContext(domainErr, "component"); got != "http" {
		t.Fatalf("StartController() component = %q, want http", got)
	}
	if scheduler.ctx == nil || server.ctx == nil || scheduler.ctx.Done() != server.ctx.Done() {
		t.Fatal("scheduler and HTTP server did not receive the same child context")
	}
	select {
	case <-scheduler.ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("HTTP failure did not cancel the scheduler child context")
	}
}

func TestStartControllerParentCancellationLogsShutdown(t *testing.T) {
	logs := captureStartControllerLogs(t)
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := &startControllerHTTPServer{
		called: make(chan struct{}),
		run: func(ctx context.Context, _ http.Handler) error {
			<-ctx.Done()
			return nil
		},
	}
	result := make(chan error, 1)
	go func() {
		result <- StartController(parent, startControllerTestController(server, nil))
	}()

	select {
	case <-server.called:
	case <-time.After(time.Second):
		t.Fatal("HTTPServer.Start was not called")
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("StartController() after parent cancellation = %v, want nil", err)
		}
	case <-time.After(time.Second):
		t.Fatal("StartController() did not return after parent cancellation")
	}
	select {
	case <-server.ctx.Done():
	default:
		t.Fatal("parent cancellation did not reach HTTP server child context")
	}
	if !strings.Contains(logs.String(), "msg="+EventAppShutdown) {
		t.Fatalf("shutdown log = %q, want %s", logs.String(), EventAppShutdown)
	}
}

func TestStartControllerCoordinatorFailurePreservesHTTPSComponentAndWaitsSibling(t *testing.T) {
	logs := captureStartControllerLogs(t)
	release := make(chan struct{})
	httpServer := newCoordinatorTestServer()
	httpServer.cancelObserved = make(chan struct{})
	httpServer.release = release
	httpsServer := newCoordinatorTestServer()
	httpsServer.err = errStartControllerHTTPS

	coordinator, err := NewHTTPServerCoordinator(httpServer, httpsServer)
	if err != nil {
		t.Fatalf("NewHTTPServerCoordinator() error = %v", err)
	}
	result := make(chan error, 1)
	go func() {
		result <- StartController(context.Background(), startControllerTestController(coordinator, nil))
	}()
	waitForCoordinatorCall(t, httpServer)
	waitForCoordinatorCall(t, httpsServer)

	select {
	case <-httpServer.cancelObserved:
	case <-time.After(time.Second):
		t.Fatal("HTTPS failure did not cancel the HTTP sibling")
	}
	select {
	case err := <-result:
		t.Fatalf("StartController returned before HTTP sibling exited: %v", err)
	default:
	}

	close(release)
	var startErr error
	select {
	case startErr = <-result:
	case <-time.After(time.Second):
		t.Fatal("StartController did not wait for the HTTP sibling")
	}
	if !errors.Is(startErr, errStartControllerHTTPS) {
		t.Fatalf("StartController() error = %v, want HTTPS cause", startErr)
	}
	var domainErr *derrors.DomainError
	if !errors.As(startErr, &domainErr) {
		t.Fatalf("StartController() error = %T, want *DomainError: %v", startErr, startErr)
	}
	if got := buildControllerContext(domainErr, "component"); got != "https" {
		t.Fatalf("StartController() component = %q, want https", got)
	}
	if !strings.Contains(logs.String(), "msg="+EventAppStart) || !strings.Contains(logs.String(), "component=https") {
		t.Fatalf("APP_START log = %q, want HTTPS component", logs.String())
	}
}

func captureStartControllerLogs(t *testing.T) *strings.Builder {
	t.Helper()
	var output strings.Builder
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })
	return &output
}

func startControllerTestController(server HTTPServer, scheduler NodePollingScheduler) *Controller {
	return &Controller{
		Services:             httpapi.Services{SPA: http.NotFoundHandler()},
		HTTPServer:           server,
		NodePollingScheduler: scheduler,
	}
}

type startControllerHTTPServer struct {
	calls   int
	ctx     context.Context
	handler http.Handler
	called  chan struct{}
	err     error
	run     func(context.Context, http.Handler) error
}

func (s *startControllerHTTPServer) Start(ctx context.Context, handler http.Handler) error {
	s.calls++
	s.ctx = ctx
	s.handler = handler
	close(s.called)
	if s.run != nil {
		return s.run(ctx, handler)
	}
	return s.err
}

type startControllerScheduler struct {
	calls  int
	ctx    context.Context
	called chan struct{}
	err    error
}

func (s *startControllerScheduler) ScheduleNodePolling(ctx context.Context) error {
	s.calls++
	s.ctx = ctx
	close(s.called)
	return s.err
}

func TestCredentialInvalidationLifecycleOrdering(t *testing.T) {
	for _, kind := range []string{"normal", "http-failure", "recovery-failure"} {
		t.Run(kind, func(t *testing.T) {
			deps, db, _, _, _ := buildControllerTestDependencies(t)
			serverReturned := false
			var processCtx context.Context
			deps.HTTPServer = &startControllerHTTPServer{called: make(chan struct{}), run: func(ctx context.Context, _ http.Handler) error {
				processCtx = ctx
				serverReturned = true
				if kind == "http-failure" {
					return errStartControllerHTTP
				}
				return nil
			}}
			controller, err := BuildController(deps)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			original := controller.unbindCredentialInvalidation
			controller.unbindCredentialInvalidation = func() {
				calls++
				if kind != "recovery-failure" && (!serverReturned || processCtx.Err() == nil) {
					t.Fatal("unbind preceded HTTP return/process cancellation")
				}
				_, err := controller.connectionManager.GetConnection(context.Background(), "missing-lifecycle-node")
				if errors.Is(err, derrors.ErrUnavailable) {
					t.Fatal("manager closed before unbind")
				}
				original()
			}
			if kind == "recovery-failure" {
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			err = StartController(context.Background(), controller)
			if kind == "normal" && err != nil {
				t.Fatal(err)
			}
			if kind == "http-failure" && !errors.Is(err, errStartControllerHTTP) {
				t.Fatal("HTTP failure cause lost", err)
			}
			if kind == "recovery-failure" && (err == nil || serverReturned) {
				t.Fatal("recovery failure did not stop before HTTP")
			}
			if calls != 1 {
				t.Fatal("binding not removed exactly once during shutdown")
			}
			if _, err := controller.connectionManager.GetConnection(context.Background(), "missing-lifecycle-node"); !errors.Is(err, derrors.ErrUnavailable) {
				t.Fatal("manager not closed after unbind", err)
			}
		})
	}
}

// Real Dispatcher/TaskRunner and SQLite terminal persistence must settle before
// unbinding. The task handler is only a controlled cancellation fixture; this
// does not execute Bootstrap, Push or any remote business operation.
func TestCredentialInvalidationUnbindAfterDispatcherDrain(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	registry := controllertasks.NewHandlerRegistry()
	tasks := storetasks.NewRepository(db, storecore.NewTransactor(db))
	entered, settled := make(chan struct{}), make(chan struct{})
	if err := registry.RegisterHandler("credential-lifecycle-fixture", func(ctx context.Context, _ contracttask.Task) error {
		close(entered)
		<-ctx.Done()
		close(settled)
		return ctx.Err()
	}); err != nil {
		t.Fatal(err)
	}
	controller.dispatcher = controllertasks.NewDispatcher(controllertasks.NewTaskRunner(tasks, registry))
	controller.HTTPServer = &startControllerHTTPServer{called: make(chan struct{}), run: func(context.Context, http.Handler) error {
		if _, err := controller.dispatcher.Enqueue(func() (contracttask.Task, error) {
			return tasks.Create(context.Background(), contracttask.Task{ID: "credential-lifecycle-task", Kind: "credential-lifecycle-fixture", Payload: json.RawMessage(`{"fixture":"drain"}`), Status: contracttask.StatusQueued})
		}); err != nil {
			t.Fatal(err)
		}
		<-entered
		return errStartControllerHTTP
	}}
	unbound := false
	original := controller.unbindCredentialInvalidation
	controller.unbindCredentialInvalidation = func() {
		select {
		case <-settled:
		default:
			t.Fatal("unbound while accepted handler still executing")
		}
		terminal, err := tasks.Get(context.Background(), "credential-lifecycle-task")
		if err != nil || terminal.Status != contracttask.StatusFailed {
			t.Fatal("unbind preceded real terminal persistence", err)
		}
		original()
		unbound = true
	}
	if err := StartController(context.Background(), controller); !errors.Is(err, errStartControllerHTTP) {
		t.Fatal(err)
	}
	if !unbound {
		t.Fatal("actual unbind missing")
	}
	if err := db.Ping(); err != nil {
		t.Fatal("caller DB closed before drain")
	}
}
