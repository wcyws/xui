package tasks_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/app"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storetasks "github.com/wcyws/xui/internal/controller/store/tasks"
)

func TestRepositoryListReturnsCompleteTasksAfterReopenInUpdatedOrder(t *testing.T) {
	db, path := openTaskDB(t)

	nodeOne := "node-list-one"
	nodeTwo := "node-list-two"
	fixtures := []struct {
		input      contracttask.Task
		createdRaw string
		updatedRaw string
	}{
		{
			input: contracttask.Task{
				ID:       "task-list-old",
				Kind:     "probe",
				NodeID:   &nodeOne,
				Payload:  json.RawMessage(` {"opaque":"old","n":1} `),
				Status:   contracttask.StatusRunning,
				Phase:    "probe",
				Progress: 42,
			},
			createdRaw: "2026-09-06T10:11:12.123456789Z",
			updatedRaw: "2026-09-06T10:11:13.123456789Z",
		},
		{
			input: contracttask.Task{
				ID:       "task-list-same-a",
				Kind:     "resume",
				Payload:  json.RawMessage(`["opaque",2]`),
				Status:   contracttask.StatusFailed,
				Phase:    "resume",
				Progress: 7,
			},
			createdRaw: "2026-09-06T11:11:12.123456789Z",
			updatedRaw: "2026-09-06T11:11:13.987654321Z",
		},
		{
			input: contracttask.Task{
				ID:       "task-list-same-z",
				Kind:     "probe",
				NodeID:   &nodeTwo,
				Payload:  json.RawMessage(`null`),
				Status:   contracttask.StatusSuccess,
				Phase:    "done",
				Progress: 100,
			},
			createdRaw: "2026-09-06T12:11:12.123456789Z",
			updatedRaw: "2026-09-06T11:11:13.987654321Z",
		},
	}

	creator := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for _, fixture := range fixtures {
		seed := fixture.input
		seed.Status = contracttask.StatusQueued
		seed.Phase = ""
		seed.Progress = 0
		if _, err := creator.Create(context.Background(), seed); err != nil {
			t.Fatalf("Create(%q) error = %v", fixture.input.ID, err)
		}
		var nodeID any
		if fixture.input.NodeID != nil {
			nodeID = *fixture.input.NodeID
		}
		if _, err := db.Exec(`
UPDATE tasks
SET node_id = ?, payload = ?, status = ?, phase = ?, progress = ?, created_at = ?, updated_at = ?
WHERE id = ?`, nodeID, string(fixture.input.Payload), fixture.input.Status, fixture.input.Phase, fixture.input.Progress, fixture.createdRaw, fixture.updatedRaw, fixture.input.ID); err != nil {
			t.Fatalf("fixture update %q: %v", fixture.input.ID, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close initial DB: %v", err)
	}
	reopened, err := app.OpenControllerDB(context.Background(), app.ControllerConfig{
		DatabasePath:        path,
		DatabaseBusyTimeout: time.Second,
	})
	if err != nil {
		t.Fatalf("reopen DB: %v", err)
	}
	defer reopened.Close()

	want := make([]contracttask.Task, 0, len(fixtures))
	for index := len(fixtures) - 1; index >= 0; index-- {
		fixture := fixtures[index]
		item := fixture.input
		var parseErr error
		item.CreatedAt, parseErr = time.Parse(time.RFC3339Nano, fixture.createdRaw)
		if parseErr != nil {
			t.Fatalf("parse created timestamp %q: %v", fixture.createdRaw, parseErr)
		}
		item.UpdatedAt, parseErr = time.Parse(time.RFC3339Nano, fixture.updatedRaw)
		if parseErr != nil {
			t.Fatalf("parse updated timestamp %q: %v", fixture.updatedRaw, parseErr)
		}
		item.CreatedAt = item.CreatedAt.UTC()
		item.UpdatedAt = item.UpdatedAt.UTC()
		want = append(want, item)
	}

	got, err := storetasks.NewRepository(reopened, &panicListTxRunner{}).List(context.Background(), contracttask.TaskFilter{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %#v, want %#v", got, want)
	}
	for index, item := range got {
		if item.CreatedAt.Location() != time.UTC || item.UpdatedAt.Location() != time.UTC {
			t.Fatalf("List()[%d] timestamp locations = (%v, %v), want UTC", index, item.CreatedAt.Location(), item.UpdatedAt.Location())
		}
	}
}

func TestRepositoryListFiltersByNodeKindAndStatus(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()

	targetNode := "node-list-filter-target"
	otherNode := "node-list-filter-other"
	seedListTask(t, db, contracttask.Task{
		ID:       "task-list-filter-node",
		Kind:     "probe",
		NodeID:   &targetNode,
		Payload:  json.RawMessage(`{"filter":"node"}`),
		Status:   contracttask.StatusRunning,
		Phase:    "probe",
		Progress: 20,
	}, "2026-09-06T10:00:00.000000000Z", "2026-09-06T13:00:00.000000000Z")
	seedListTask(t, db, contracttask.Task{
		ID:       "task-list-filter-kind",
		Kind:     "resume",
		NodeID:   &otherNode,
		Payload:  json.RawMessage(`{"filter":"kind"}`),
		Status:   contracttask.StatusRunning,
		Phase:    "resume",
		Progress: 40,
	}, "2026-09-06T10:00:00.000000000Z", "2026-09-06T12:00:00.000000000Z")
	seedListTask(t, db, contracttask.Task{
		ID:       "task-list-filter-status",
		Kind:     "probe",
		NodeID:   &otherNode,
		Payload:  json.RawMessage(`{"filter":"status"}`),
		Status:   contracttask.StatusFailed,
		Phase:    "probe",
		Progress: 60,
	}, "2026-09-06T10:00:00.000000000Z", "2026-09-06T11:00:00.000000000Z")
	seedListTask(t, db, contracttask.Task{
		ID:       "task-list-filter-combo",
		Kind:     "probe",
		NodeID:   &targetNode,
		Payload:  json.RawMessage(`{"filter":"combo"}`),
		Status:   contracttask.StatusFailed,
		Phase:    "probe",
		Progress: 80,
	}, "2026-09-06T10:00:00.000000000Z", "2026-09-06T10:00:00.000000000Z")

	repo := storetasks.NewRepository(db, nil)
	for _, tc := range []struct {
		name   string
		filter contracttask.TaskFilter
		want   []string
	}{
		{name: "node", filter: contracttask.TaskFilter{NodeID: targetNode}, want: []string{"task-list-filter-node", "task-list-filter-combo"}},
		{name: "kind", filter: contracttask.TaskFilter{Kind: "probe"}, want: []string{"task-list-filter-node", "task-list-filter-status", "task-list-filter-combo"}},
		{name: "status", filter: contracttask.TaskFilter{Status: contracttask.StatusFailed}, want: []string{"task-list-filter-status", "task-list-filter-combo"}},
		{name: "node_and_kind", filter: contracttask.TaskFilter{NodeID: targetNode, Kind: "probe"}, want: []string{"task-list-filter-node", "task-list-filter-combo"}},
		{name: "node_and_status", filter: contracttask.TaskFilter{NodeID: targetNode, Status: contracttask.StatusFailed}, want: []string{"task-list-filter-combo"}},
		{name: "kind_and_status", filter: contracttask.TaskFilter{Kind: "probe", Status: contracttask.StatusFailed}, want: []string{"task-list-filter-status", "task-list-filter-combo"}},
		{name: "combination", filter: contracttask.TaskFilter{NodeID: targetNode, Kind: "probe", Status: contracttask.StatusFailed}, want: []string{"task-list-filter-combo"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.List(context.Background(), tc.filter)
			if err != nil {
				t.Fatalf("List(%#v) error = %v", tc.filter, err)
			}
			assertTaskListIDs(t, got, tc.want)
		})
	}
}

func TestRepositoryListReturnsNonNilEmptyResultWhenNothingMatches(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()

	got, err := storetasks.NewRepository(db, nil).List(context.Background(), contracttask.TaskFilter{NodeID: "node-list-missing"})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if got == nil {
		t.Fatal("List() result is nil, want non-nil empty slice")
	}
	if len(got) != 0 {
		t.Fatalf("List() returned %d tasks, want empty result: %#v", len(got), got)
	}
}

func TestRepositoryListRejectsInvalidContextFilterAndDependencies(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	repo := storetasks.NewRepository(db, nil)

	got, err := repo.List(nil, contracttask.TaskFilter{})
	assertTaskListError(t, err, derrors.CodeInvalid, "context", nil)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("nil-context List() = %#v, want nil result", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err = repo.List(ctx, contracttask.TaskFilter{})
	assertTaskListError(t, err, storetasks.CodeTaskRepoListFailed, "context", context.Canceled)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("canceled List() = %#v, want nil result", got)
	}

	got, err = repo.List(context.Background(), contracttask.TaskFilter{Status: "paused"})
	assertTaskListError(t, err, derrors.CodeInvalid, "filter", nil)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("invalid-filter List() = %#v, want nil result", got)
	}

	var nilRepo *storetasks.Repository
	got, err = nilRepo.List(context.Background(), contracttask.TaskFilter{})
	assertTaskListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("nil-repository List() = %#v, want nil result", got)
	}

	got, err = storetasks.NewRepository(nil, nil).List(context.Background(), contracttask.TaskFilter{})
	assertTaskListError(t, err, derrors.CodeUnavailable, "dependencies", nil)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("nil-DB List() = %#v, want nil result", got)
	}
}

func TestRepositoryListPreservesQueryCause(t *testing.T) {
	db := openTaskListDriverDB(t, taskListDriverQuery)
	got, err := storetasks.NewRepository(db, nil).List(context.Background(), contracttask.TaskFilter{})
	assertTaskListError(t, err, storetasks.CodeTaskRepoListFailed, "query", errTaskListQuery)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("query-failure List() = %#v, want nil result", got)
	}
}

func TestRepositoryListMapsQueryCancellationToContextPhase(t *testing.T) {
	db := openTaskListDriverDB(t, taskListDriverCanceledQuery)
	got, err := storetasks.NewRepository(db, nil).List(context.Background(), contracttask.TaskFilter{})
	assertTaskListError(t, err, storetasks.CodeTaskRepoListFailed, "context", context.Canceled)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("canceled-query List() = %#v, want nil result", got)
	}
}

func TestRepositoryListPreservesScanCause(t *testing.T) {
	db := openTaskListDriverDB(t, taskListDriverScan)
	got, err := storetasks.NewRepository(db, nil).List(context.Background(), contracttask.TaskFilter{})
	assertTaskListError(t, err, storetasks.CodeTaskRepoListFailed, "scan", nil)
	if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
		t.Fatalf("scan-failure List() = %#v, want nil result", got)
	}
}

func TestRepositoryListPreservesTimestampParseCauseAndZeroResult(t *testing.T) {
	for _, tc := range []struct {
		name   string
		column string
		phase  string
	}{
		{name: "created", column: "created_at", phase: "parse_created_at"},
		{name: "updated", column: "updated_at", phase: "parse_updated_at"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := openTaskDB(t)
			defer db.Close()
			input := contracttask.Task{
				ID:      "task-list-parse-" + tc.name,
				Kind:    "parse-kind",
				Payload: json.RawMessage(`{"parse":true}`),
				Status:  contracttask.StatusQueued,
			}
			seedListTask(t, db, input, "2026-09-06T10:00:00.000000000Z", "2026-09-06T11:00:00.000000000Z")
			if _, err := db.Exec("UPDATE tasks SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", input.ID); err != nil {
				t.Fatalf("timestamp fixture update: %v", err)
			}

			got, err := storetasks.NewRepository(db, nil).List(context.Background(), contracttask.TaskFilter{})
			assertTaskListError(t, err, storetasks.CodeTaskRepoListFailed, tc.phase, nil)
			var parseErr *time.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
			}
			if !reflect.DeepEqual(got, []contracttask.Task(nil)) {
				t.Fatalf("timestamp-failure List() = %#v, want nil result", got)
			}
		})
	}
}

func TestRepositoryListLogsSafeDiagnosticEvent(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	input := contracttask.Task{
		ID:      "task-list-log",
		Kind:    "list-log-kind",
		Payload: json.RawMessage(`{"secret":"list-log-payload"}`),
		Status:  contracttask.StatusQueued,
	}
	seedListTask(t, db, input, "2026-09-06T10:00:00.000000000Z", "2026-09-06T11:00:00.000000000Z")

	previousLogger := slog.Default()
	var output bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&output, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	if _, err := storetasks.NewRepository(db, nil).List(context.Background(), contracttask.TaskFilter{}); err != nil {
		t.Fatalf("List() error = %v", err)
	}
	logs := output.String()
	if !strings.Contains(logs, storetasks.EventTaskRepoList) {
		t.Fatalf("List() debug log = %q, want task list event", logs)
	}
	for _, forbidden := range []string{string(input.Payload), input.Kind} {
		if strings.Contains(logs, forbidden) {
			t.Fatalf("List() debug log exposes %q: %q", forbidden, logs)
		}
	}
}

func seedListTask(t *testing.T, db *sql.DB, input contracttask.Task, createdRaw, updatedRaw string) {
	t.Helper()
	seed := input
	seed.Status = contracttask.StatusQueued
	seed.Phase = ""
	seed.Progress = 0
	if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), seed); err != nil {
		t.Fatalf("Create(%q) error = %v", input.ID, err)
	}
	var nodeID any
	if input.NodeID != nil {
		nodeID = *input.NodeID
	}
	if _, err := db.Exec(`
UPDATE tasks
SET node_id = ?, payload = ?, status = ?, phase = ?, progress = ?, created_at = ?, updated_at = ?
WHERE id = ?`, nodeID, string(input.Payload), input.Status, input.Phase, input.Progress, createdRaw, updatedRaw, input.ID); err != nil {
		t.Fatalf("fixture update %q: %v", input.ID, err)
	}
}

func assertTaskListIDs(t *testing.T, got []contracttask.Task, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("List() returned %d tasks, want %d: %#v", len(got), len(want), got)
	}
	for index, wantID := range want {
		if got[index].ID != wantID {
			t.Fatalf("List()[%d].ID = %q, want %q; got %#v", index, got[index].ID, wantID, got)
		}
	}
}

func assertTaskListError(t *testing.T, err error, wantCode derrors.Code, wantPhase string, cause error) {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want code %q", wantCode)
	}
	var domainErr *derrors.DomainError
	if !errors.As(err, &domainErr) {
		t.Fatalf("error = %v, want *DomainError", err)
	}
	if domainErr.Code != wantCode {
		t.Fatalf("domain code = %q, want %q", domainErr.Code, wantCode)
	}
	if domainErr.Op != "storetasks.Repository.List" {
		t.Fatalf("domain op = %q, want storetasks.Repository.List", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetasks.EventTaskRepoList},
		{Key: "phase", Value: wantPhase},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

const (
	taskListDriverQuery         = "query"
	taskListDriverCanceledQuery = "canceled_query"
	taskListDriverScan          = "scan"
)

var (
	errTaskListQuery        = errors.New("controlled task list query failure")
	taskListQueryDriverOnce sync.Once
	taskListCanceledOnce    sync.Once
	taskListScanDriverOnce  sync.Once
)

func openTaskListDriverDB(t *testing.T, mode string) *sql.DB {
	t.Helper()
	var driverName string
	switch mode {
	case taskListDriverQuery:
		driverName = "xui_tasks_list_query_test"
		taskListQueryDriverOnce.Do(func() { sql.Register(driverName, taskListQueryDriver{cause: errTaskListQuery}) })
	case taskListDriverCanceledQuery:
		driverName = "xui_tasks_list_canceled_query_test"
		taskListCanceledOnce.Do(func() { sql.Register(driverName, taskListQueryDriver{cause: context.Canceled}) })
	case taskListDriverScan:
		driverName = "xui_tasks_list_scan_test"
		taskListScanDriverOnce.Do(func() { sql.Register(driverName, taskListScanDriver{}) })
	default:
		t.Fatalf("unknown task list driver mode %q", mode)
	}
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("sql.Open(%q) error = %v", driverName, err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close task list test DB: %v", err)
		}
	})
	return db
}

type taskListQueryDriver struct {
	cause error
}

func (d taskListQueryDriver) Open(string) (driver.Conn, error) {
	return &taskListQueryConn{cause: d.cause}, nil
}

type taskListQueryConn struct {
	cause error
}

func (*taskListQueryConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("task list test driver does not prepare statements")
}

func (*taskListQueryConn) Close() error { return nil }

func (*taskListQueryConn) Begin() (driver.Tx, error) {
	return nil, errors.New("task list test driver must not begin transactions")
}

func (c *taskListQueryConn) QueryContext(ctx context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, c.cause
}

type taskListScanDriver struct{}

func (taskListScanDriver) Open(string) (driver.Conn, error) {
	return &taskListScanConn{}, nil
}

type taskListScanConn struct{}

func (*taskListScanConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("task list scan driver does not prepare statements")
}

func (*taskListScanConn) Close() error { return nil }

func (*taskListScanConn) Begin() (driver.Tx, error) {
	return nil, errors.New("task list scan driver must not begin transactions")
}

func (*taskListScanConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &taskListScanRows{}, nil
}

type taskListScanRows struct {
	emitted bool
}

func (*taskListScanRows) Columns() []string {
	return []string{"id", "kind", "node_id", "payload", "status", "phase", "progress", "created_at", "updated_at"}
}

func (*taskListScanRows) Close() error { return nil }

func (r *taskListScanRows) Next(dest []driver.Value) error {
	if r.emitted {
		return io.EOF
	}
	r.emitted = true
	values := []driver.Value{
		"task-list-scan",
		"scan-kind",
		nil,
		[]byte(`{"scan":true}`),
		"running",
		"scan",
		"not-an-int",
		"2026-09-06T10:00:00.000000000Z",
		"2026-09-06T11:00:00.000000000Z",
	}
	copy(dest, values)
	return nil
}

var _ driver.Driver = taskListQueryDriver{}
var _ driver.Conn = (*taskListQueryConn)(nil)
var _ driver.QueryerContext = (*taskListQueryConn)(nil)
var _ driver.Driver = taskListScanDriver{}
var _ driver.Conn = (*taskListScanConn)(nil)
var _ driver.QueryerContext = (*taskListScanConn)(nil)

type panicListTxRunner struct{}

func (*panicListTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("List must not call TxRunner")
}
