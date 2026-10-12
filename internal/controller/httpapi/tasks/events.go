package tasks

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

const (
	taskEventInterval = 500 * time.Millisecond
	maxEventPageLogs  = 1024
)

type TaskLogReader interface {
	Get(context.Context, string) (contracttask.Task, error)
	ListLogs(context.Context, string, int64) ([]contracttask.TaskLog, error)
}

type EventsHandler struct {
	logs TaskLogReader
}

func NewEventsHandler(logs TaskLogReader) *EventsHandler {
	return &EventsHandler{logs: logs}
}

func (h *EventsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h.HandleTaskEvents(w, r); err != nil && r.Context().Err() == nil {
		slog.ErrorContext(r.Context(), "API_TASK_EVENTS_FAILED", "task_id", r.PathValue("id"), "cause", err)
	}
}

// HandleTaskEvents validates and performs the initial reads before committing
// the stream's status, so common HTTP errors remain observable.
func (h *EventsHandler) HandleTaskEvents(w http.ResponseWriter, r *http.Request) error {
	taskID := r.PathValue("id")
	after, err := parseTaskEventCursor(r)
	if err == nil && (h == nil || isNilLike(h.logs)) {
		err = derrors.Unavailable("task events are unavailable", "httpapi.tasks.HandleTaskEvents")
	}
	var task contracttask.Task
	var logs []contracttask.TaskLog
	if err == nil {
		task, logs, err = h.readTaskEvents(r.Context(), taskID, after)
	}
	if err != nil {
		return joinErrors(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	return h.StreamTaskEvents(w, r, taskID, after, task, logs)
}

// StreamTaskEvents uses short independent reads of the original DB. It never
// invokes a writer or takes ownership of task execution.
func (h *EventsHandler) StreamTaskEvents(w http.ResponseWriter, r *http.Request, taskID string, after int64, task contracttask.Task, logs []contracttask.TaskLog) error {
	controller := http.NewResponseController(w)
	var lastTask []byte
	delivered := 0
	ticker := time.NewTicker(taskEventInterval)
	defer ticker.Stop()
	for {
		encoded, err := json.Marshal(taskResponseFromDomain(task))
		if err != nil {
			return eventReadError(w, controller, err)
		}
		if !bytes.Equal(encoded, lastTask) {
			if err := writeTaskEvent(w, controller, "task", 0, encoded); err != nil {
				return err
			}
			lastTask = encoded
		}
		for _, log := range logs {
			if err := writeJSONTaskEvent(w, controller, "log", log.Sequence, log); err != nil {
				return err
			}
			after = log.Sequence
			delivered++
			if delivered == maxEventPageLogs {
				return writeJSONTaskEvent(w, controller, "page", 0, struct {
					After int64 `json:"after"`
					More  bool  `json:"more"`
				}{after, true})
			}
		}
		// A full batch may have more records; drain it without waiting or
		// declaring a terminal task complete before reading its remaining logs.
		if len(logs) < contracttask.LogBatchSize {
			if task.Status == contracttask.StatusSuccess || task.Status == contracttask.StatusFailed {
				return writeJSONTaskEvent(w, controller, "end", 0, struct {
					After int64 `json:"after"`
				}{after})
			}
			select {
			case <-r.Context().Done():
				return nil
			case <-ticker.C:
			}
		}
		if err := r.Context().Err(); err != nil {
			return nil
		}
		var readErr error
		task, logs, readErr = h.readTaskEvents(r.Context(), taskID, after)
		if readErr != nil {
			if r.Context().Err() != nil {
				return nil
			}
			return eventReadError(w, controller, readErr)
		}
	}
}

// The stream's initial and subsequent reads share the same repository seam.
func (h *EventsHandler) readTaskEvents(ctx context.Context, taskID string, after int64) (contracttask.Task, []contracttask.TaskLog, error) {
	task, err := h.logs.Get(ctx, taskID)
	if err != nil {
		return task, nil, err
	}
	logs, err := h.logs.ListLogs(ctx, taskID, after)
	return task, logs, err
}

func parseTaskEventCursor(r *http.Request) (int64, error) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return 0, invalidEventCursor()
	}
	raw := "0"
	if values, present := query["after"]; present {
		if len(values) != 1 {
			return 0, invalidEventCursor()
		}
		raw = values[0]
		if _, err := decimalEventCursor(raw); err != nil {
			return 0, err
		}
	}
	if values, present := r.Header["Last-Event-Id"]; present {
		if len(values) != 1 {
			return 0, invalidEventCursor()
		}
		raw = values[0]
	}
	return decimalEventCursor(raw)
}

func decimalEventCursor(raw string) (int64, error) {
	if raw == "" {
		return 0, invalidEventCursor()
	}
	for _, char := range raw {
		if char < '0' || char > '9' {
			return 0, invalidEventCursor()
		}
	}
	cursor, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, invalidEventCursor()
	}
	return cursor, nil
}

func invalidEventCursor() error {
	return derrors.Invalid("task events cursor must be one nonnegative decimal int64", "httpapi.tasks.HandleTaskEvents")
}

func writeJSONTaskEvent(w http.ResponseWriter, controller *http.ResponseController, event string, id int64, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return writeTaskEvent(w, controller, event, id, data)
}

func writeTaskEvent(w http.ResponseWriter, controller *http.ResponseController, event string, id int64, data []byte) error {
	if id > 0 {
		if _, err := fmt.Fprintf(w, "id: %d\n", id); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
		return err
	}
	return controller.Flush()
}

func eventReadError(w http.ResponseWriter, controller *http.ResponseController, cause error) error {
	writeErr := writeJSONTaskEvent(w, controller, "error", 0, struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}{"TASK_EVENTS_READ_FAILED", "Task events could not be read. Reconnect to read existing records."})
	return joinErrors(cause, writeErr)
}
