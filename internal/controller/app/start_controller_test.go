package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/httpapi"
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
