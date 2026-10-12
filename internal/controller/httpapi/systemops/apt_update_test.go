package systemops

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

type aptHTTPService func(context.Context, string) (contracttask.Task, error)

func (f aptHTTPService) RunAptUpdate(c context.Context, id string) (contracttask.Task, error) {
	return f(c, id)
}
func TestAptUpdateHTTPExactTargetAndError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nodes/id/system/apt-update?command=ignored", strings.NewReader(`{"command":"ignored"}`))
	req.SetPathValue("id", "target / exact")
	now := time.Now().UTC()
	calls := 0
	h := NewAptUpdateHandler(aptHTTPService(func(c context.Context, id string) (contracttask.Task, error) {
		calls++
		if c != req.Context() || id != "target / exact" {
			t.Fatal("target/context changed")
		}
		return contracttask.Task{ID: "opaque", Kind: "node.apt.update", NodeID: &id, Payload: []byte(`{"outcome":"queued"}`), Status: contracttask.StatusQueued, CreatedAt: now, UpdatedAt: now}, nil
	}))
	w := httptest.NewRecorder()
	if e := h.HandleAptUpdate(w, req); e != nil {
		t.Fatal(e)
	}
	if w.Code != 202 || calls != 1 || !strings.Contains(w.Body.String(), `"status":"queued"`) {
		t.Fatal(w.Code, w.Body)
	}
	cause := derrors.New(derrors.CodeNotFound, "Node not found")
	h.service = aptHTTPService(func(context.Context, string) (contracttask.Task, error) { return contracttask.Task{}, cause })
	w = httptest.NewRecorder()
	if e := h.HandleAptUpdate(w, req); !errors.Is(e, cause) {
		t.Fatal(e)
	}
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
	h.service = nil
	w = httptest.NewRecorder()
	if e := h.HandleAptUpdate(w, req); e == nil || w.Code != 503 {
		t.Fatal(e, w.Code)
	}
}

type aptBrokenWriter struct {
	cause  error
	header http.Header
}

func (w aptBrokenWriter) Header() http.Header       { return w.header }
func (w aptBrokenWriter) WriteHeader(int)           {}
func (w aptBrokenWriter) Write([]byte) (int, error) { return 0, w.cause }
func TestAptUpdateHTTPPreservesWriterAndProviderCauses(t *testing.T) {
	provider := errors.New("original database error")
	writer := errors.New("original writer error")
	h := NewAptUpdateHandler(aptHTTPService(func(context.Context, string) (contracttask.Task, error) { return contracttask.Task{}, provider }))
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	recorder := httptest.NewRecorder()
	if err := h.HandleAptUpdate(recorder, request); !errors.Is(err, provider) || recorder.Code != http.StatusInternalServerError || strings.Contains(recorder.Body.String(), provider.Error()) {
		t.Fatal(err, recorder.Code, recorder.Body)
	}
	err := h.HandleAptUpdate(aptBrokenWriter{writer, make(http.Header)}, request)
	if !errors.Is(err, provider) || !errors.Is(err, writer) {
		t.Fatal(err)
	}
}
