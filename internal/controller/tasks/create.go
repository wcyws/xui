// Package tasks owns Controller task creation.
package tasks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"reflect"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

const (
	// EventTaskCreate identifies the task create service operation. Its
	// diagnostics contain no payload.
	EventTaskCreate = "TASK_CREATED"
	operationCreate = "tasks.TaskCreator.CreateTask"
)

// TaskCreatorRepository is the narrow C01-F27 persistence seam consumed by
// the task create service.
type TaskCreatorRepository interface {
	Create(context.Context, contracttask.Task) (contracttask.Task, error)
}

type taskIDGenerator func() (string, error)

// TaskCreator composes opaque ID generation with the caller-owned task
// repository. It owns no database, transaction, migration, or connection
// lifecycle.
type TaskCreator struct {
	repository TaskCreatorRepository
	generateID taskIDGenerator
}

// NewTaskCreator binds the caller-owned task repository.
func NewTaskCreator(repository TaskCreatorRepository) *TaskCreator {
	return newTaskCreator(repository, generateTaskID)
}

func newTaskCreator(repository TaskCreatorRepository, generateID taskIDGenerator) *TaskCreator {
	return &TaskCreator{repository: repository, generateID: generateID}
}

// CreateTask generates one opaque task ID, builds the queued initial task,
// persists it through C01-F27, and returns the complete persisted entity.
func (c *TaskCreator) CreateTask(ctx context.Context, kind string, nodeID *string, payload json.RawMessage) (contracttask.Task, error) {
	if phase := taskCreateInvalidPhase(ctx, kind, nodeID, payload); phase != "" {
		var cause error
		if ctx != nil {
			cause = ctx.Err()
		}
		return contracttask.Task{}, taskCreateError(derrors.CodeInvalid, "task create input is invalid", phase, cause)
	}
	if c == nil || isNilLike(c.repository) || c.generateID == nil {
		return contracttask.Task{}, taskCreateError(derrors.CodeUnavailable, "task creator is unavailable", "dependencies", nil)
	}

	id, err := c.generateID()
	if err != nil {
		return contracttask.Task{}, preserveTaskCreateCause(err)
	}
	created, err := c.repository.Create(ctx, contracttask.Task{
		ID:      id,
		Kind:    kind,
		NodeID:  nodeID,
		Payload: payload,
		Status:  contracttask.StatusQueued,
	})
	if err != nil {
		return contracttask.Task{}, preserveTaskCreateCause(err)
	}
	slog.DebugContext(ctx, EventTaskCreate, "op", operationCreate, "phase", "persisted", "task_id", created.ID)
	return created, nil
}

func taskCreateInvalidPhase(ctx context.Context, kind string, nodeID *string, payload json.RawMessage) string {
	switch {
	case ctx == nil || ctx.Err() != nil:
		return "context"
	case kind == "" || strings.TrimSpace(kind) != kind:
		return "kind"
	case nodeID != nil && strings.TrimSpace(*nodeID) == "":
		return "node_id"
	case !json.Valid(payload):
		return "payload"
	default:
		return ""
	}
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func taskCreateError(code derrors.Code, message, phase string, cause error) error {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventTaskCreate,
			"phase", phase,
		).
		WithWrap(cause)
}

// taskCreateCause preserves errors.Is/errors.As traversal without rendering a
// dependency error that could contain an opaque payload.
type taskCreateCause struct {
	cause error
}

func (e *taskCreateCause) Error() string {
	return "task create dependency failed"
}

func (e *taskCreateCause) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func preserveTaskCreateCause(cause error) error {
	if cause == nil || isNilLike(cause) {
		return taskCreateError(derrors.CodeInternal, "task create dependency failed", "dependency", nil)
	}
	return &taskCreateCause{cause: cause}
}

func generateTaskID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}
