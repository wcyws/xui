// Package tasks contains the PM00 Task HTTP adapter.
package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

const (
	eventTaskGet  = "API_TASK_GET"
	eventTaskList = "API_TASK_LIST"
	operationGet  = "httpapi.tasks.HandleGetTask"
	operationList = "httpapi.tasks.HandleListTasks"
)

// TaskReader is the narrow C06-F10 service seam consumed by this handler. The
// HTTP adapter does not know about repositories, databases, or task storage.
type TaskReader interface {
	GetTask(context.Context, string) (contracttask.Task, error)
}

// TaskListReader is the narrow C28-F04 service seam consumed by this handler.
// The HTTP adapter does not know about task filters, repositories, databases,
// or task storage.
type TaskListReader interface {
	GetRecentTasks(context.Context, int) ([]contracttask.Task, error)
}

// TaskResponse is the complete nine-field HTTP DTO for C02-F56. Status is a
// wire-only string so the persisted success state can be rendered as
// succeeded without changing the domain contract.
type TaskResponse struct {
	ID        string          `json:"id"`
	Kind      string          `json:"kind"`
	NodeID    *string         `json:"node_id"`
	Payload   json.RawMessage `json:"payload"`
	Status    string          `json:"status"`
	Phase     string          `json:"phase"`
	Progress  int             `json:"progress"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Handler serves the Task read endpoint. Its reader is caller-owned and the
// handler does not construct a repository or database.
type Handler struct {
	reader TaskReader
}

// ListHandler serves the generic Task list endpoint. Its reader is caller-owned
// and the handler does not construct a repository or database.
type ListHandler struct {
	reader TaskListReader
}

// NewHandler binds the existing C06-F10 Task reader without registering a
// route or constructing a process dependency.
func NewHandler(reader TaskReader) *Handler {
	return &Handler{reader: reader}
}

// NewListHandler binds the existing C28-F04 recent-task reader without
// registering a route or constructing a process dependency.
func NewListHandler(reader TaskListReader) *ListHandler {
	return &ListHandler{reader: reader}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe reader or response-writer failures should invoke
// HandleGetTask directly; ServeHTTP has no error return in net/http.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetTask(w, r)
}

// HandleGetTask implements GET /api/v1/tasks/{id}. It passes the exact request
// context and path value to C06-F10 once, maps only the HTTP success status
// spelling, and writes the complete Task through the shared response envelope.
// Provider and response-writer failures remain observable, including when
// both occur.
func (h *Handler) HandleGetTask(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	taskID := r.PathValue("id")
	if isNilLike(h.reader) {
		dependencyErr := taskHandlerError(taskID)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[TaskResponse](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	task, readErr := h.reader.GetTask(ctx, taskID)
	if readErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[TaskResponse](readErr))
		return joinErrors(readErr, writeErr)
	}

	return common.WriteAPIResultContext(w, ctx, result.Ok(taskResponseFromDomain(task)))
}

// ServeHTTP makes ListHandler usable as a standard library http.Handler.
// Callers that need to observe reader or response-writer failures should invoke
// HandleListTasks directly; ServeHTTP has no error return in net/http.
func (h *ListHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleListTasks(w, r)
}

// HandleListTasks implements GET /api/v1/tasks. It validates the required
// positive decimal limit before invoking C28-F04 exactly once with the exact
// request context, then writes the complete provider-ordered Task DTOs through
// the shared response envelope. Provider and response-writer failures remain
// observable, including when both occur.
func (h *ListHandler) HandleListTasks(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if h == nil || isNilLike(h.reader) {
		dependencyErr := taskListHandlerError()
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]TaskResponse](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	limit, limitErr := parseTaskListLimit(r)
	if limitErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]TaskResponse](limitErr))
		return joinErrors(limitErr, writeErr)
	}

	tasks, listErr := h.reader.GetRecentTasks(ctx, limit)
	if listErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[[]TaskResponse](listErr))
		return joinErrors(listErr, writeErr)
	}

	responses := make([]TaskResponse, len(tasks))
	for index, task := range tasks {
		responses[index] = taskResponseFromDomain(task)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(responses))
}

func parseTaskListLimit(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("limit")
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return 0, invalidTaskListLimitError(raw)
	}
	return limit, nil
}

func taskResponseFromDomain(input contracttask.Task) TaskResponse {
	status := string(input.Status)
	if input.Status == contracttask.StatusSuccess {
		status = "succeeded"
	}
	return TaskResponse{
		ID:        input.ID,
		Kind:      input.Kind,
		NodeID:    input.NodeID,
		Payload:   input.Payload,
		Status:    status,
		Phase:     input.Phase,
		Progress:  input.Progress,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
}

func taskHandlerError(taskID string) error {
	return derrors.Unavailable(
		"task HTTP handler is unavailable",
		operationGet,
		"event", eventTaskGet,
		"phase", "dependencies",
		"task_id", taskID,
	)
}

func taskListHandlerError() error {
	return derrors.Unavailable(
		"task list HTTP handler is unavailable",
		operationList,
		"event", eventTaskList,
		"phase", "dependencies",
	)
}

func invalidTaskListLimitError(raw string) error {
	return derrors.Invalid(
		"task list limit must be a positive integer",
		operationList,
		"event", eventTaskList,
		"phase", "input",
		"limit", raw,
	)
}

func joinErrors(primary, secondary error) error {
	switch {
	case primary == nil:
		return secondary
	case secondary == nil:
		return primary
	default:
		return errors.Join(primary, secondary)
	}
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
