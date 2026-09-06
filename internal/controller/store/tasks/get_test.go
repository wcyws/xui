package tasks_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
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

func TestRepositoryGetReadsCompleteTasksAfterReopen(t *testing.T) {
	db, path := openTaskDB(t)

	nodeID := "node-get-target"
	targetPayload := []byte(` {"opaque":"target-payload","n":1} `)
	nullPayload := []byte(` ["opaque-null-payload",2] `)
	target := contracttask.Task{
		ID:      "task-get-target",
		Kind:    "probe",
		NodeID:  &nodeID,
		Payload: targetPayload,
		Status:  contracttask.StatusQueued,
	}
	nullNode := contracttask.Task{
		ID:      "task-get-null-node",
		Kind:    "resume",
		Payload: nullPayload,
		Status:  contracttask.StatusQueued,
	}
	creator := storetasks.NewRepository(db, storecore.NewTransactor(db))
	for _, input := range []contracttask.Task{target, nullNode} {
		if _, err := creator.Create(context.Background(), input); err != nil {
			t.Fatalf("Create(%q) error = %v", input.ID, err)
		}
	}

	const (
		targetCreatedRaw = "2026-09-06T10:11:12.123456789+08:00"
		targetUpdatedRaw = "2026-09-06T10:11:13.987654321+08:00"
		nullCreatedRaw   = "2026-09-06T11:11:12.123456789+08:00"
		nullUpdatedRaw   = "2026-09-06T11:11:13.987654321+08:00"
	)
	if _, err := db.Exec(`
UPDATE tasks
SET node_id = ?, payload = ?, status = ?, phase = ?, progress = ?, created_at = ?, updated_at = ?
WHERE id = ?`, nodeID, string(targetPayload), "running", "probe", 42, targetCreatedRaw, targetUpdatedRaw, target.ID); err != nil {
		t.Fatalf("target fixture update: %v", err)
	}
	if _, err := db.Exec(`
UPDATE tasks
SET node_id = NULL, payload = ?, status = ?, phase = ?, progress = ?, created_at = ?, updated_at = ?
WHERE id = ?`, string(nullPayload), "paused", "resume", 7, nullCreatedRaw, nullUpdatedRaw, nullNode.ID); err != nil {
		t.Fatalf("null-node fixture update: %v", err)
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

	previousLogger := slog.Default()
	var logs bytes.Buffer
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	targetCreated, err := time.Parse(time.RFC3339Nano, targetCreatedRaw)
	if err != nil {
		t.Fatalf("parse target created timestamp: %v", err)
	}
	targetUpdated, err := time.Parse(time.RFC3339Nano, targetUpdatedRaw)
	if err != nil {
		t.Fatalf("parse target updated timestamp: %v", err)
	}
	nullCreated, err := time.Parse(time.RFC3339Nano, nullCreatedRaw)
	if err != nil {
		t.Fatalf("parse null-node created timestamp: %v", err)
	}
	nullUpdated, err := time.Parse(time.RFC3339Nano, nullUpdatedRaw)
	if err != nil {
		t.Fatalf("parse null-node updated timestamp: %v", err)
	}
	wantTarget := target
	wantTarget.Status = "running"
	wantTarget.Phase = "probe"
	wantTarget.Progress = 42
	wantTarget.CreatedAt = targetCreated.UTC()
	wantTarget.UpdatedAt = targetUpdated.UTC()
	wantNullNode := nullNode
	wantNullNode.Status = "paused"
	wantNullNode.Phase = "resume"
	wantNullNode.Progress = 7
	wantNullNode.CreatedAt = nullCreated.UTC()
	wantNullNode.UpdatedAt = nullUpdated.UTC()

	repo := storetasks.NewRepository(reopened, &panicGetTxRunner{})
	for _, tc := range []struct {
		name string
		id   string
		want contracttask.Task
	}{
		{name: "target", id: target.ID, want: wantTarget},
		{name: "null_node", id: nullNode.ID, want: wantNullNode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.Get(context.Background(), tc.id)
			if err != nil {
				t.Fatalf("Get(%q) error = %v", tc.id, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Get(%q) = %#v, want %#v", tc.id, got, tc.want)
			}
			if got.CreatedAt.Location() != time.UTC || got.UpdatedAt.Location() != time.UTC {
				t.Fatalf("Get(%q) timestamp locations = (%v, %v), want UTC", tc.id, got.CreatedAt.Location(), got.UpdatedAt.Location())
			}
		})
	}
	if logsText := logs.String(); !strings.Contains(logsText, storetasks.EventTaskRepoGet) || !strings.Contains(logsText, target.ID) || !strings.Contains(logsText, nullNode.ID) {
		t.Fatalf("Get() debug log = %q, want task event and opaque IDs", logsText)
	}
	for _, forbidden := range []string{string(targetPayload), string(nullPayload), target.Kind, nullNode.Kind} {
		if strings.Contains(logs.String(), forbidden) {
			t.Fatalf("Get() debug log exposes %q: %q", forbidden, logs.String())
		}
	}
	var one int
	if err := reopened.QueryRow("SELECT 1").Scan(&one); err != nil {
		t.Fatalf("database after Get() = %v, want caller-owned DB to remain open", err)
	}
}

func TestRepositoryGetUsesExactNonEmptyTaskID(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()

	const exactID = " task-get-exact "
	const createdRaw = "2026-09-06T12:11:12.123456789Z"
	const updatedRaw = "2026-09-06T12:11:13.987654321Z"
	if _, err := db.Exec(`
INSERT INTO tasks
    (id, kind, node_id, payload, status, phase, progress, created_at, updated_at)
VALUES (?, ?, NULL, ?, ?, ?, ?, ?, ?)`, exactID, "opaque", `{"exact":true}`, "running", "phase", 3, createdRaw, updatedRaw); err != nil {
		t.Fatalf("exact task fixture insert: %v", err)
	}

	got, err := storetasks.NewRepository(db, nil).Get(context.Background(), exactID)
	if err != nil {
		t.Fatalf("Get(%q) error = %v", exactID, err)
	}
	if got.ID != exactID || got.NodeID != nil || string(got.Payload) != `{"exact":true}` || got.Status != "running" || got.Phase != "phase" || got.Progress != 3 {
		t.Fatalf("Get(%q) = %#v, want exact persisted fields", exactID, got)
	}
	trimmed, err := storetasks.NewRepository(db, nil).Get(context.Background(), strings.TrimSpace(exactID))
	assertTaskGetError(t, err, derrors.CodeNotFound, "lookup", strings.TrimSpace(exactID), sql.ErrNoRows)
	if !reflect.DeepEqual(trimmed, contracttask.Task{}) {
		t.Fatalf("Get(trimmed ID) = %#v, want zero task", trimmed)
	}
}

func TestRepositoryGetRejectsInvalidContextAndDependencies(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()
	repo := storetasks.NewRepository(db, &panicGetTxRunner{})

	got, err := repo.Get(context.Background(), "")
	assertTaskGetError(t, err, derrors.CodeInvalid, "entity", "", nil)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("empty-ID Get() = %#v, want zero task", got)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err = repo.Get(ctx, "task-get-canceled")
	assertTaskGetError(t, err, storetasks.CodeTaskRepoGetFailed, "context", "task-get-canceled", context.Canceled)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("canceled Get() = %#v, want zero task", got)
	}

	var nilRepo *storetasks.Repository
	got, err = nilRepo.Get(context.Background(), "task-get-nil-repo")
	assertTaskGetError(t, err, derrors.CodeUnavailable, "dependencies", "task-get-nil-repo", nil)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("nil-repository Get() = %#v, want zero task", got)
	}

	got, err = storetasks.NewRepository(nil, nil).Get(context.Background(), "task-get-nil-db")
	assertTaskGetError(t, err, derrors.CodeUnavailable, "dependencies", "task-get-nil-db", nil)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("nil-DB Get() = %#v, want zero task", got)
	}
}

func TestRepositoryGetNotFoundPreservesSQLCause(t *testing.T) {
	db, _ := openTaskDB(t)
	defer db.Close()

	got, err := storetasks.NewRepository(db, &panicGetTxRunner{}).Get(context.Background(), "task-get-missing")
	assertTaskGetError(t, err, derrors.CodeNotFound, "lookup", "task-get-missing", sql.ErrNoRows)
	if !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("Get() error = %v, want not-found sentinel", err)
	}
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("missing Get() = %#v, want zero task", got)
	}
}

func TestRepositoryGetPreservesQueryCauseAndExactQuery(t *testing.T) {
	db := openTaskGetDriverDB(t)
	defer db.Close()

	got, err := storetasks.NewRepository(db, nil).Get(context.Background(), "task-get-query")
	assertTaskGetError(t, err, storetasks.CodeTaskRepoGetFailed, "query", "task-get-query", errTaskGetQuery)
	if !reflect.DeepEqual(got, contracttask.Task{}) {
		t.Fatalf("query failure Get() = %#v, want zero task", got)
	}
}

func TestRepositoryGetPreservesTimestampCauseAndZeroResult(t *testing.T) {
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
			input := validTask()
			input.ID = "task-get-parse-" + tc.name
			if _, err := storetasks.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), input); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			if _, err := db.Exec("UPDATE tasks SET "+tc.column+" = ? WHERE id = ?", "not-a-rfc3339-timestamp", input.ID); err != nil {
				t.Fatalf("timestamp fixture update: %v", err)
			}

			got, err := storetasks.NewRepository(db, nil).Get(context.Background(), input.ID)
			assertTaskGetError(t, err, storetasks.CodeTaskRepoGetFailed, tc.phase, input.ID, nil)
			var parseErr *time.ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("timestamp error = %v, want *time.ParseError cause", err)
			}
			if !reflect.DeepEqual(got, contracttask.Task{}) {
				t.Fatalf("timestamp failure Get() = %#v, want zero task", got)
			}
		})
	}
}

func assertTaskGetError(t *testing.T, err error, wantCode derrors.Code, wantPhase, taskID string, cause error) {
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
	if domainErr.Op != "storetasks.Repository.Get" {
		t.Fatalf("domain op = %q, want storetasks.Repository.Get", domainErr.Op)
	}
	wantContext := []derrors.KeyValue{
		{Key: "event", Value: storetasks.EventTaskRepoGet},
		{Key: "phase", Value: wantPhase},
		{Key: "task_id", Value: taskID},
	}
	if !reflect.DeepEqual(domainErr.Context, wantContext) {
		t.Fatalf("domain context = %#v, want %#v", domainErr.Context, wantContext)
	}
	if cause != nil && !errors.Is(err, cause) {
		t.Fatalf("error = %v, want cause %v", err, cause)
	}
}

type panicGetTxRunner struct{}

func (*panicGetTxRunner) WithTx(context.Context, func(*sql.Tx) error) error {
	panic("Get must not call TxRunner")
}

var (
	errTaskGetQuery   = errors.New("controlled task get query failure")
	taskGetDriverOnce sync.Once
)

const taskGetTestDriverName = "xui_tasks_get_test"

func openTaskGetDriverDB(t *testing.T) *sql.DB {
	t.Helper()
	taskGetDriverOnce.Do(func() {
		sql.Register(taskGetTestDriverName, taskGetDriver{})
	})
	db, err := sql.Open(taskGetTestDriverName, "")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close task get test DB: %v", err)
		}
	})
	return db
}

type taskGetDriver struct{}

func (taskGetDriver) Open(string) (driver.Conn, error) {
	return &taskGetDriverConn{}, nil
}

type taskGetDriverConn struct{}

func (*taskGetDriverConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("task get test driver does not prepare statements")
}

func (*taskGetDriverConn) Close() error { return nil }

func (*taskGetDriverConn) Begin() (driver.Tx, error) {
	return nil, errors.New("task get test driver must not begin transactions")
}

func (*taskGetDriverConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if got := strings.Join(strings.Fields(query), " "); got != "SELECT id, kind, node_id, payload, status, phase, progress, created_at, updated_at FROM tasks WHERE id = ?" {
		return nil, errors.New("unexpected task get query: " + got)
	}
	if len(args) != 1 || args[0].Value != "task-get-query" {
		return nil, errors.New("unexpected task get arguments")
	}
	return nil, errTaskGetQuery
}

var _ driver.Driver = taskGetDriver{}
var _ driver.Conn = (*taskGetDriverConn)(nil)
var _ driver.QueryerContext = (*taskGetDriverConn)(nil)
var _ storetasks.TxRunner = (*panicGetTxRunner)(nil)
