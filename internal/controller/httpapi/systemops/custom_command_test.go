package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type commandHTTPRunner struct {
	calls         int
	node, command string
	err           error
}

func (s *commandHTTPRunner) RunCustomCommand(_ context.Context, node, command string) (contracttask.Task, error) {
	s.calls++
	s.node, s.command = node, command
	return contracttask.Task{ID: "accepted", Kind: "node.custom.command", NodeID: &node, Status: contracttask.StatusQueued, Payload: json.RawMessage(`{"outcome":"queued"}`)}, s.err
}

func TestCustomCommandStrictBodyAndOriginalEnvelope(t *testing.T) {
	command := "  printf '%s' 'a | b'\n echo stderr >&2  "
	raw, _ := json.Marshal(map[string]string{"command": command})
	for _, tc := range []struct {
		body   string
		status int
	}{
		{string(raw), 202}, {`{}`, 400}, {`null`, 400}, {`[]`, 400}, {`"command"`, 400},
		{`{"command":null}`, 400}, {`{"command":3}`, 400}, {`{"command":" "}`, 400}, {`{"command":"a\u0000b"}`, 400},
		{`{"command":"x","command":"x"}`, 400}, {`{"command":"x","extra":1}`, 400}, {`{"extra":1,"command":"x"}`, 400},
		{`{"command":"x"}{}`, 400}, {`{"command":"x"}garbage`, 400}, {"", 400},
		{`{"command":"` + strings.Repeat("x", int(common.MaxJSONBody)) + `"}`, 400},
	} {
		t.Run(tc.body[:min(40, len(tc.body))], func(t *testing.T) {
			s := &commandHTTPRunner{}
			h := NewCustomCommandHandler(s)
			r := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/exact/commands", strings.NewReader(tc.body))
			r.SetPathValue("id", "exact")
			r = r.WithContext(common.WithRequestID(r.Context(), "request-proof"))
			w := httptest.NewRecorder()
			err := h.HandleRunCommand(w, r)
			if w.Code != tc.status || (err == nil) != (tc.status == 202) {
				t.Fatal(w.Code, err)
			}
			if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get(common.RequestIDHeader) != "request-proof" || !strings.Contains(w.Body.String(), `"request_id":"request-proof"`) {
				t.Fatal(w.Body.String())
			}
			if tc.status == 202 {
				if s.calls != 1 || s.node != "exact" || s.command != command {
					t.Fatal(s)
				}
				var envelope struct{ Data map[string]any }
				if json.Unmarshal(w.Body.Bytes(), &envelope) != nil || len(envelope.Data) != 9 || envelope.Data["status"] != "queued" {
					t.Fatal(w.Body.String())
				}
			} else if s.calls != 0 {
				t.Fatal("ran invalid body")
			}
		})
	}
}

type commandFailWriter struct {
	header http.Header
	err    error
}

func (w commandFailWriter) Header() http.Header       { return w.header }
func (w commandFailWriter) WriteHeader(int)           {}
func (w commandFailWriter) Write([]byte) (int, error) { return 0, w.err }
func TestCustomCommandErrorsPreserveCauseAndWriter(t *testing.T) {
	writerErr := errors.New("writer failure")
	for _, tc := range []struct {
		err    error
		status int
	}{
		{derrors.New(derrors.CodeNotFound, "node missing"), 404},
		{derrors.New(derrors.CodeUnavailable, "runtime unavailable"), 503},
		{errors.New("dependency detail must stay private"), 500},
	} {
		s := &commandHTTPRunner{err: tc.err}
		h := NewCustomCommandHandler(s)
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{"command":"true"}`))
		w := httptest.NewRecorder()
		err := h.HandleRunCommand(w, r)
		if !errors.Is(err, tc.err) || w.Code != tc.status || strings.Contains(w.Body.String(), "dependency detail") {
			t.Fatal(w.Code, w.Body.String(), err)
		}
		r = httptest.NewRequest("POST", "/", strings.NewReader(`{"command":"true"}`))
		err = h.HandleRunCommand(commandFailWriter{make(http.Header), writerErr}, r)
		if !errors.Is(err, tc.err) || !errors.Is(err, writerErr) {
			t.Fatal(err)
		}
	}
}
