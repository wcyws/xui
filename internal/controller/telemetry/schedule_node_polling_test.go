//go:build linux

package telemetry

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

type scheduleListResult struct {
	nodes []nodes.Node
	err   error
}

type scheduleLister struct {
	mu      sync.Mutex
	results []scheduleListResult
	calls   int
}

func (l *scheduleLister) List(context.Context, nodes.NodeFilter) ([]nodes.Node, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	if len(l.results) == 0 {
		return nil, nil
	}
	result := l.results[0]
	l.results = l.results[1:]
	return result.nodes, result.err
}

func (l *scheduleLister) callCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.calls
}

type scheduleRunner struct {
	calls chan string
	err   error
}

func (r *scheduleRunner) Run(_ context.Context, nodeID, _ string, _ []byte) (sshtransport.CommandResult, error) {
	r.calls <- nodeID
	return sshtransport.CommandResult{}, r.err
}

type scheduleLogHandler struct{ records chan slog.Record }

func (h *scheduleLogHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *scheduleLogHandler) Handle(_ context.Context, record slog.Record) error {
	h.records <- record.Clone()
	return nil
}
func (h *scheduleLogHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *scheduleLogHandler) WithGroup(string) slog.Handler      { return h }

func TestScheduleNodePollingStartup(t *testing.T) {
	firstListCause := errors.New("list failed")
	poller := NewNodeSnapshotPoller(&scheduleRunner{calls: make(chan string, 1), err: errors.New("unused")}, nil)
	for _, test := range []struct {
		name      string
		scheduler *NodePollingScheduler
		ctx       context.Context
		cause     error
		lister    *scheduleLister
	}{
		{name: "nil context", scheduler: NewNodePollingScheduler(&scheduleLister{}, poller)},
		{name: "nil source", scheduler: NewNodePollingScheduler(nil, poller), ctx: context.Background()},
		{name: "nil poller", scheduler: NewNodePollingScheduler(&scheduleLister{}, nil), ctx: context.Background()},
		{name: "first list failure", scheduler: NewNodePollingScheduler(&scheduleLister{results: []scheduleListResult{{err: firstListCause}}}, poller), ctx: context.Background(), cause: firstListCause},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.scheduler.ScheduleNodePolling(test.ctx)
			if err == nil || (test.cause != nil && !errors.Is(err, test.cause)) {
				t.Fatalf("startup error=%v, expected cause=%v", err, test.cause)
			}
		})
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	lister := &scheduleLister{}
	if err := NewNodePollingScheduler(lister, poller).ScheduleNodePolling(ctx); !errors.Is(err, context.Canceled) || lister.callCount() != 0 {
		t.Fatalf("pre-canceled startup error=%v, list calls=%d", err, lister.callCount())
	}

	first := &scheduleLister{results: []scheduleListResult{{nodes: []nodes.Node{{ID: "first"}}}}}
	runner := &scheduleRunner{calls: make(chan string, 1), err: errors.New("poll failed")}
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	if err := NewNodePollingScheduler(first, NewNodeSnapshotPoller(runner, nil)).ScheduleNodePolling(ctx); err != nil {
		t.Fatalf("successful startup: %v", err)
	}
	select {
	case nodeID := <-runner.calls:
		if nodeID != "first" || first.callCount() != 1 {
			t.Fatalf("immediate first poll=%q, list calls=%d", nodeID, first.callCount())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first poll did not begin asynchronously")
	}
	if err := NewNodePollingScheduler(&scheduleLister{}, poller).ScheduleNodePolling(ctx); err != nil {
		t.Fatalf("empty first list must start: %v", err)
	}
}

func TestNodePollingSchedulerRunningFailuresAndDynamicList(t *testing.T) {
	oldLogger := slog.Default()
	logs := &scheduleLogHandler{records: make(chan slog.Record, 8)}
	slog.SetDefault(slog.New(logs))
	defer func() {
		slog.SetDefault(oldLogger)
		log.SetOutput(os.Stderr)
	}()

	listCause := errors.New("running list failed")
	pollCause := errors.New("remote poll failed")
	lister := &scheduleLister{results: []scheduleListResult{
		{err: listCause},
		{nodes: []nodes.Node{{ID: "a"}, {ID: "b"}, {ID: "new"}}},
	}}
	runner := &scheduleRunner{calls: make(chan string, 5), err: pollCause}
	scheduler := NewNodePollingScheduler(lister, NewNodeSnapshotPoller(runner, nil))
	ctx, cancel := context.WithCancel(context.Background())
	ticks := make(chan time.Time, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		scheduler.run(ctx, []nodes.Node{{ID: "a"}, {ID: "b"}}, ticks)
	}()
	defer func() { cancel(); <-done }()

	for _, want := range []string{"a", "b"} {
		if got := receiveScheduleCall(t, runner.calls); got != want {
			t.Fatalf("first round node=%q, want %q", got, want)
		}
	}
	ticks <- time.Now()
	waitScheduleListCalls(t, lister, 1)
	if got := len(runner.calls); got != 0 {
		t.Fatalf("failed List must not poll previous list: queued=%d", got)
	}
	ticks <- time.Now()
	for _, want := range []string{"a", "b", "new"} {
		if got := receiveScheduleCall(t, runner.calls); got != want {
			t.Fatalf("new round node=%q, want %q", got, want)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(logs.records) < 6 {
		if time.Now().After(deadline) {
			t.Fatalf("logged failures=%d, want 6", len(logs.records))
		}
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
	ticks <- time.Now()
	if lister.callCount() != 2 || len(runner.calls) != 0 {
		t.Fatalf("polling continued after cancellation: lists=%d queued=%d", lister.callCount(), len(runner.calls))
	}

	var listLog, newPollLog bool
	for len(logs.records) > 0 {
		record := <-logs.records
		if record.Message != EventNodePollSchedule {
			t.Fatalf("unexpected event=%q", record.Message)
		}
		attrs := make(map[string]any)
		record.Attrs(func(attr slog.Attr) bool { attrs[attr.Key] = attr.Value.Any(); return true })
		if attrs["phase"] == "list" && errors.Is(attrs["cause"].(error), listCause) {
			listLog = true
		}
		if attrs["phase"] == "poll" && attrs["node_id"] == "new" && errors.Is(attrs["cause"].(error), pollCause) {
			newPollLog = true
		}
	}
	if !listLog || !newPollLog {
		t.Fatalf("missing original error diagnostics: list=%v poll=%v", listLog, newPollLog)
	}
}

func receiveScheduleCall(t *testing.T, calls <-chan string) string {
	t.Helper()
	select {
	case nodeID := <-calls:
		return nodeID
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for scheduled poll")
		return ""
	}
}

func waitScheduleListCalls(t *testing.T, lister *scheduleLister, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for lister.callCount() < want {
		if time.Now().After(deadline) {
			t.Fatalf("list calls=%d, want %d", lister.callCount(), want)
		}
		time.Sleep(time.Millisecond)
	}
}
