package tasks_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	httptasks "github.com/wcyws/xui/internal/controller/httpapi/tasks"
)

func TestHandleGetTaskSuccessUsesExactPathContextAndCompleteDTO(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), taskContextKey{}, "caller"), "task-request")
	nodeID := "node-from-provider"
	createdAt := time.Date(2026, time.August, 9, 10, 11, 12, 123456789, time.UTC)
	updatedAt := time.Date(2026, time.August, 9, 10, 12, 13, 987654321, time.UTC)
	providerTask := contracttask.Task{
		ID:        "task-from-provider",
		Kind:      "probe",
		NodeID:    &nodeID,
		Payload:   json.RawMessage(`{"opaque":["value",{"secret":"payload-must-survive"}]}`),
		Status:    contracttask.StatusSuccess,
		Phase:     "terminal",
		Progress:  100,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	reader := &recordingTaskReader{task: providerTask}
	handler := httptasks.NewHandler(reader)
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/tasks/path-task-id?task_id=query-task-id",
		nil,
	).WithContext(ctx)
	request.SetPathValue("id", " exact-path-task-id ")
	recorder := httptest.NewRecorder()

	if err := handler.HandleGetTask(recorder, request); err != nil {
		t.Fatalf("HandleGetTask() error = %v", err)
	}
	if reader.calls != 1 {
		t.Fatalf("reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.id != " exact-path-task-id " {
		t.Fatalf("reader task ID = %q, want exact path value", reader.id)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	if got := recorder.Header().Get(common.RequestIDHeader); got != "task-request" {
		t.Fatalf("request ID header = %q, want task-request", got)
	}

	var envelope struct {
		OK        bool            `json:"ok"`
		RequestID string          `json:"request_id"`
		Data      json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode success envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "task-request" {
		t.Fatalf("success envelope = %#v, want ok and request ID", envelope)
	}

	var data map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Data, &data); err != nil {
		t.Fatalf("decode task data: %v", err)
	}
	if got := sortedJSONKeys(data); !reflect.DeepEqual(got, []string{
		"created_at", "id", "kind", "node_id", "payload", "phase", "progress", "status", "updated_at",
	}) {
		t.Fatalf("task DTO fields = %v, want complete nine-field DTO", got)
	}
	assertJSONString(t, data["id"], providerTask.ID)
	assertJSONString(t, data["kind"], providerTask.Kind)
	assertJSONString(t, data["node_id"], nodeID)
	assertJSONString(t, data["status"], "succeeded")
	assertJSONString(t, data["phase"], providerTask.Phase)
	assertJSONNumber(t, data["progress"], providerTask.Progress)
	assertJSONString(t, data["created_at"], createdAt.Format(time.RFC3339Nano))
	assertJSONString(t, data["updated_at"], updatedAt.Format(time.RFC3339Nano))
	if string(data["payload"]) != string(providerTask.Payload) {
		t.Fatalf("payload = %s, want unchanged %s", data["payload"], providerTask.Payload)
	}
}

func TestHandleGetTaskPreservesExistingStatuses(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status contracttask.Status
	}{
		{name: "queued", status: contracttask.StatusQueued},
		{name: "running", status: contracttask.StatusRunning},
		{name: "failed", status: contracttask.StatusFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingTaskReader{task: contracttask.Task{
				ID: "status-task", Status: tc.status, Payload: json.RawMessage(`{}`),
			}}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/status-task", nil)
			request.SetPathValue("id", "status-task")

			if err := httptasks.NewHandler(reader).HandleGetTask(recorder, request); err != nil {
				t.Fatalf("HandleGetTask() error = %v", err)
			}
			var envelope struct {
				Data struct {
					Status string `json:"status"`
				} `json:"data"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("decode status envelope: %v", err)
			}
			if envelope.Data.Status != string(tc.status) {
				t.Fatalf("wire status = %q, want %q", envelope.Data.Status, tc.status)
			}
		})
	}
}

func TestHandleGetTaskDoesNotLogOpaquePayload(t *testing.T) {
	var logs strings.Builder
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	payload := json.RawMessage(`{"opaque":"payload-secret-must-not-be-logged"}`)
	reader := &recordingTaskReader{task: contracttask.Task{ID: "opaque-task", Payload: payload}}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/opaque-task", nil)
	request.SetPathValue("id", "opaque-task")

	if err := httptasks.NewHandler(reader).HandleGetTask(recorder, request); err != nil {
		t.Fatalf("HandleGetTask() error = %v", err)
	}
	if strings.Contains(logs.String(), "payload-secret-must-not-be-logged") {
		t.Fatalf("opaque payload appeared in logs: %s", logs.String())
	}
}

func TestHandleGetTaskNilAndTypedNilReadersReturnUnavailable(t *testing.T) {
	var typedNil *recordingTaskReader
	for _, tc := range []struct {
		name   string
		reader httptasks.TaskReader
	}{
		{name: "nil reader", reader: nil},
		{name: "typed nil reader", reader: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/unavailable", nil)
			request.SetPathValue("id", "unavailable")
			recorder := httptest.NewRecorder()

			gotErr := httptasks.NewHandler(tc.reader).HandleGetTask(recorder, request)
			var domainErr *derrors.DomainError
			if !errors.As(gotErr, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", gotErr)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "httpapi.tasks.HandleGetTask" {
				t.Fatalf("domain error = code %q/op %q, want unavailable/httpapi.tasks.HandleGetTask", domainErr.Code, domainErr.Op)
			}
			assertTaskErrorEnvelope(t, recorder, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

func TestHandleGetTaskPreservesProviderErrorsAndMapsThem(t *testing.T) {
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "not found", err: derrors.NotFound("task was not found", "tasks.TaskReader.GetTask"), wantStatus: http.StatusNotFound, wantCode: "NOT_FOUND"},
		{name: "unavailable", err: derrors.Unavailable("task reader is unavailable", "tasks.TaskReader.GetTask"), wantStatus: http.StatusServiceUnavailable, wantCode: "UNAVAILABLE"},
		{name: "unknown provider", err: errors.New("opaque provider cause"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
		{name: "cancellation", err: context.Canceled, wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingTaskReader{err: tc.err}
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/error-task", nil)
			request.SetPathValue("id", "error-task")

			gotErr := httptasks.NewHandler(reader).HandleGetTask(recorder, request)
			if gotErr != tc.err {
				t.Fatalf("HandleGetTask() error = %p/%v, want exact provider error %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if reader.calls != 1 {
				t.Fatalf("reader calls = %d, want 1", reader.calls)
			}
			assertTaskErrorEnvelope(t, recorder, tc.wantStatus, tc.wantCode)
			if strings.Contains(recorder.Body.String(), "opaque provider cause") {
				t.Fatalf("unknown provider cause leaked in response: %s", recorder.Body.String())
			}
		})
	}
}

func TestHandleGetTaskPreservesProviderAndWriterCauses(t *testing.T) {
	providerCause := errors.New("task provider sentinel")
	reader := &recordingTaskReader{err: providerCause}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/error-task", nil)
	request.SetPathValue("id", "error-task")

	err := httptasks.NewHandler(reader).HandleGetTask(&brokenResponseWriter{}, request)
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want provider cause %v", err, providerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleGetTaskReturnsWriterFailureOnSuccess(t *testing.T) {
	reader := &recordingTaskReader{task: contracttask.Task{ID: "writer-task", Payload: json.RawMessage(`{}`)}}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/writer-task", nil)
	request.SetPathValue("id", "writer-task")

	err := httptasks.NewHandler(reader).HandleGetTask(&brokenResponseWriter{}, request)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("HandleGetTask() error = %v, want writer error %v", err, io.ErrClosedPipe)
	}
}

func TestHandleListTasksUsesExactLimitContextAndCompleteOrderedDTO(t *testing.T) {
	ctx := common.WithRequestID(context.WithValue(context.Background(), taskContextKey{}, "caller"), "list-request")
	nodeID := "list-node"
	createdAt := time.Date(2026, time.September, 8, 10, 11, 12, 123456789, time.UTC)
	updatedAt := time.Date(2026, time.September, 8, 10, 12, 13, 987654321, time.UTC)
	items := []contracttask.Task{
		{
			ID:        "task-newest",
			Kind:      "opaque-newest-kind",
			NodeID:    &nodeID,
			Payload:   json.RawMessage(`{"opaque":["newest",{"secret":"must-survive"}]}`),
			Status:    contracttask.StatusSuccess,
			Phase:     "terminal",
			Progress:  100,
			CreatedAt: createdAt,
			UpdatedAt: updatedAt,
		},
		{
			ID:        "task-older",
			Kind:      "opaque-older-kind",
			Payload:   json.RawMessage(`{"opaque":"older"}`),
			Status:    contracttask.StatusFailed,
			Phase:     "failed",
			Progress:  13,
			CreatedAt: createdAt.Add(-time.Hour),
			UpdatedAt: updatedAt.Add(-time.Hour),
		},
	}
	reader := &recordingTaskListReader{items: items}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=2", nil).WithContext(ctx)
	recorder := httptest.NewRecorder()

	if err := httptasks.NewListHandler(reader).HandleListTasks(recorder, request); err != nil {
		t.Fatalf("HandleListTasks() error = %v", err)
	}
	if reader.calls != 1 {
		t.Fatalf("list reader calls = %d, want 1", reader.calls)
	}
	if reader.ctx != ctx {
		t.Fatalf("list reader context = %p, want exact context %p", reader.ctx, ctx)
	}
	if reader.limit != 2 {
		t.Fatalf("list reader limit = %d, want 2", reader.limit)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	var envelope struct {
		OK        bool              `json:"ok"`
		RequestID string            `json:"request_id"`
		Data      []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode list success envelope: %v; body=%s", err, recorder.Body.String())
	}
	if !envelope.OK || envelope.RequestID != "list-request" || len(envelope.Data) != len(items) {
		t.Fatalf("list success envelope = %#v, want request ID and %d items", envelope, len(items))
	}
	for index, item := range items {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(envelope.Data[index], &fields); err != nil {
			t.Fatalf("decode task %d DTO: %v", index, err)
		}
		if got := sortedJSONKeys(fields); !reflect.DeepEqual(got, []string{
			"created_at", "id", "kind", "node_id", "payload", "phase", "progress", "status", "updated_at",
		}) {
			t.Fatalf("task %d DTO fields = %v, want complete nine-field DTO", index, got)
		}
		assertJSONString(t, fields["id"], item.ID)
		assertJSONString(t, fields["kind"], item.Kind)
		if item.NodeID == nil {
			if string(fields["node_id"]) != "null" {
				t.Fatalf("task %d node_id = %s, want null", index, fields["node_id"])
			}
		} else {
			assertJSONString(t, fields["node_id"], *item.NodeID)
		}
		wantStatus := string(item.Status)
		if item.Status == contracttask.StatusSuccess {
			wantStatus = "succeeded"
		}
		assertJSONString(t, fields["status"], wantStatus)
		assertJSONString(t, fields["phase"], item.Phase)
		assertJSONNumber(t, fields["progress"], item.Progress)
		assertJSONString(t, fields["created_at"], item.CreatedAt.Format(time.RFC3339Nano))
		assertJSONString(t, fields["updated_at"], item.UpdatedAt.Format(time.RFC3339Nano))
		if string(fields["payload"]) != string(item.Payload) {
			t.Fatalf("task %d payload = %s, want unchanged %s", index, fields["payload"], item.Payload)
		}
	}
}

func TestHandleListTasksRejectsInvalidLimitsWithoutProviderCall(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
	}{
		{name: "missing", path: "/api/v1/tasks"},
		{name: "empty", path: "/api/v1/tasks?limit="},
		{name: "malformed", path: "/api/v1/tasks?limit=not-an-integer"},
		{name: "fractional", path: "/api/v1/tasks?limit=1.5"},
		{name: "zero", path: "/api/v1/tasks?limit=0"},
		{name: "negative", path: "/api/v1/tasks?limit=-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingTaskListReader{}
			ctx := common.WithRequestID(context.Background(), "invalid-"+tc.name)
			request := httptest.NewRequest(http.MethodGet, tc.path, nil).WithContext(ctx)
			recorder := httptest.NewRecorder()

			gotErr := httptasks.NewListHandler(reader).HandleListTasks(recorder, request)
			var domainErr *derrors.DomainError
			if !errors.As(gotErr, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", gotErr)
			}
			if domainErr.Code != derrors.CodeInvalid || domainErr.Op != "httpapi.tasks.HandleListTasks" {
				t.Fatalf("domain error = code %q/op %q, want invalid/httpapi.tasks.HandleListTasks", domainErr.Code, domainErr.Op)
			}
			assertTaskErrorEnvelope(t, recorder, http.StatusBadRequest, "INVALID_ARGUMENT")
			if reader.calls != 0 {
				t.Fatalf("provider calls = %d, want 0 for invalid limit", reader.calls)
			}
		})
	}
}

func TestHandleListTasksPreservesProviderErrorsAndMapsThem(t *testing.T) {
	cause := errors.New("task list provider cause")
	for _, tc := range []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantCause  error
	}{
		{
			name:       "not found",
			err:        derrors.NotFound("task list was not found", "dashboard.RecentTaskReader.GetRecentTasks"),
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
		{
			name:       "unavailable with cause",
			err:        derrors.Unavailable("task list is unavailable", "dashboard.RecentTaskReader.GetRecentTasks").WithWrap(cause),
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "UNAVAILABLE",
			wantCause:  cause,
		},
		{
			name:       "unknown provider",
			err:        errors.New("opaque task list provider failure"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &recordingTaskListReader{err: tc.err}
			request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=2", nil)
			recorder := httptest.NewRecorder()

			gotErr := httptasks.NewListHandler(reader).HandleListTasks(recorder, request)
			if gotErr != tc.err {
				t.Fatalf("HandleListTasks() error = %p/%v, want exact provider error %p/%v", gotErr, gotErr, tc.err, tc.err)
			}
			if tc.wantCause != nil && !errors.Is(gotErr, tc.wantCause) {
				t.Fatalf("HandleListTasks() error = %v, want cause %v", gotErr, tc.wantCause)
			}
			if reader.calls != 1 {
				t.Fatalf("list reader calls = %d, want 1", reader.calls)
			}
			assertTaskErrorEnvelope(t, recorder, tc.wantStatus, tc.wantCode)
			if strings.Contains(recorder.Body.String(), "opaque task list provider failure") || strings.Contains(recorder.Body.String(), "task list provider cause") {
				t.Fatalf("provider details leaked in response: %s", recorder.Body.String())
			}
		})
	}
}

func TestHandleListTasksPreservesProviderAndWriterCauses(t *testing.T) {
	providerCause := errors.New("task list provider sentinel")
	reader := &recordingTaskListReader{err: providerCause}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=1", nil)

	err := httptasks.NewListHandler(reader).HandleListTasks(&brokenResponseWriter{}, request)
	if !errors.Is(err, providerCause) {
		t.Fatalf("error = %v, want provider cause %v", err, providerCause)
	}
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("error = %v, want writer cause %v", err, io.ErrClosedPipe)
	}
}

func TestHandleListTasksReturnsWriterFailureOnSuccess(t *testing.T) {
	reader := &recordingTaskListReader{items: []contracttask.Task{{ID: "writer-task", Payload: json.RawMessage(`{}`)}}}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=1", nil)

	err := httptasks.NewListHandler(reader).HandleListTasks(&brokenResponseWriter{}, request)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("HandleListTasks() error = %v, want writer error %v", err, io.ErrClosedPipe)
	}
}

func TestHandleListTasksNilAndTypedNilReadersReturnUnavailable(t *testing.T) {
	var typedNil *recordingTaskListReader
	for _, tc := range []struct {
		name   string
		reader httptasks.TaskListReader
	}{
		{name: "nil reader", reader: nil},
		{name: "typed nil reader", reader: typedNil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/v1/tasks?limit=1", nil)
			recorder := httptest.NewRecorder()

			gotErr := httptasks.NewListHandler(tc.reader).HandleListTasks(recorder, request)
			var domainErr *derrors.DomainError
			if !errors.As(gotErr, &domainErr) {
				t.Fatalf("error = %v, want *DomainError", gotErr)
			}
			if domainErr.Code != derrors.CodeUnavailable || domainErr.Op != "httpapi.tasks.HandleListTasks" {
				t.Fatalf("domain error = code %q/op %q, want unavailable/httpapi.tasks.HandleListTasks", domainErr.Code, domainErr.Op)
			}
			assertTaskErrorEnvelope(t, recorder, http.StatusServiceUnavailable, "UNAVAILABLE")
		})
	}
}

type recordingTaskReader struct {
	task  contracttask.Task
	err   error
	calls int
	ctx   context.Context
	id    string
}

func (r *recordingTaskReader) GetTask(ctx context.Context, taskID string) (contracttask.Task, error) {
	r.calls++
	r.ctx = ctx
	r.id = taskID
	if r.err != nil {
		return contracttask.Task{}, r.err
	}
	return r.task, nil
}

type recordingTaskListReader struct {
	items []contracttask.Task
	err   error
	calls int
	ctx   context.Context
	limit int
}

func (r *recordingTaskListReader) GetRecentTasks(ctx context.Context, limit int) ([]contracttask.Task, error) {
	r.calls++
	r.ctx = ctx
	r.limit = limit
	return r.items, r.err
}

type taskContextKey struct{}

type brokenResponseWriter struct {
	header http.Header
}

func (w *brokenResponseWriter) Header() http.Header {
	if w.header == nil {
		w.header = make(http.Header)
	}
	return w.header
}

func (w *brokenResponseWriter) WriteHeader(int) {}

func (w *brokenResponseWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func sortedJSONKeys(fields map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func assertJSONString(t *testing.T, raw json.RawMessage, want string) {
	t.Helper()
	var got string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode JSON string %s: %v", raw, err)
	}
	if got != want {
		t.Fatalf("JSON string = %q, want %q", got, want)
	}
}

func assertJSONNumber(t *testing.T, raw json.RawMessage, want int) {
	t.Helper()
	var got int
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode JSON number %s: %v", raw, err)
	}
	if got != want {
		t.Fatalf("JSON number = %d, want %d", got, want)
	}
}

func assertTaskErrorEnvelope(t *testing.T, recorder *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if recorder.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body=%s", recorder.Code, wantStatus, recorder.Body.String())
	}
	var envelope struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
		Error     *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error envelope: %v; body=%s", err, recorder.Body.String())
	}
	if envelope.OK || envelope.RequestID == "" || envelope.Error == nil || envelope.Error.Code != wantCode {
		t.Fatalf("error envelope = %#v, want failure with request ID and code %q", envelope, wantCode)
	}
}
