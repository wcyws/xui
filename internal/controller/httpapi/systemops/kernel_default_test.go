package systemops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type defaultHTTPSetter func(context.Context, string, domain.KernelDefaultSelection) (contracttask.Task, error)

func (f defaultHTTPSetter) SetDefaultKernel(ctx context.Context, id string, selection domain.KernelDefaultSelection) (contracttask.Task, error) {
	return f(ctx, id, selection)
}

type defaultHTTPReader func(context.Context, string) (domain.KernelDefaultState, error)

func (f defaultHTTPReader) GetKernelDefault(ctx context.Context, id string) (domain.KernelDefaultState, error) {
	return f(ctx, id)
}

func TestDefaultHTTPStrictConfirmationAndOriginal202(t *testing.T) {
	calls := 0
	selection := domain.KernelDefaultSelection{EntryID: "gnulinux-submenu>gnulinux-version-id", Snapshot: strings.Repeat("a", 64)}
	handler := NewKernelDefaultHandler(nil, defaultHTTPSetter(func(_ context.Context, id string, got domain.KernelDefaultSelection) (contracttask.Task, error) {
		calls++
		if id != "node / exact" || got != selection {
			t.Fatal(id, got)
		}
		return contracttask.Task{ID: "original", Kind: domain.KernelDefaultTaskKind, NodeID: &id, Status: contracttask.StatusQueued, Payload: json.RawMessage(`{"opaque":true}`)}, nil
	}))
	raw, _ := json.Marshal(selection)
	request := httptest.NewRequest("POST", "/", strings.NewReader(string(raw)))
	request.SetPathValue("id", "node / exact")
	response := httptest.NewRecorder()
	if err := handler.HandleKernelDefault(response, request); err != nil || response.Code != 202 || calls != 1 {
		t.Fatal(err, response.Code, calls)
	}
	var envelope struct {
		OK   bool                   `json:"ok"`
		Data map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || !envelope.OK || len(envelope.Data) != 9 || envelope.Data["kind"] != domain.KernelDefaultTaskKind || envelope.Data["status"] != "queued" {
		t.Fatal(response.Body.String(), err)
	}
	for _, body := range []string{
		`null`, `{}`, `{"entry_id":null,"snapshot":"x"}`, `{"entry_id":true,"snapshot":"x"}`,
		`{"entry_id":"a","snapshot":null}`, `{"entry_id":"a","snapshot":"x","snapshot":"y"}`,
		`{"entry_id":"a","entry_id":"b","snapshot":"x"}`, `{"entry_id":"a","snapshot":"x","command":"evil"}`,
		string(raw) + `{}`, string(raw) + ` null`,
	} {
		request := httptest.NewRequest("POST", "/", strings.NewReader(body))
		request.SetPathValue("id", "node / exact")
		response := httptest.NewRecorder()
		if err := handler.HandleKernelDefault(response, request); err == nil || response.Code != 400 || calls != 1 {
			t.Fatal(body, err, response.Code, calls)
		}
	}
}

func TestDefaultHTTPReadOnlyUnsupportedAndCauses(t *testing.T) {
	calls := 0
	handler := NewKernelDefaultHandler(defaultHTTPReader(func(_ context.Context, id string) (domain.KernelDefaultState, error) {
		calls++
		if id != "exact" {
			t.Fatal(id)
		}
		return domain.KernelDefaultState{NodeID: id, Status: "unsupported", Reason: "grub_tooling_missing", Installed: []domain.KernelDefaultInstalled{}, Entries: []domain.KernelDefaultEntry{}}, nil
	}), nil)
	request := httptest.NewRequest("GET", "/", nil)
	request.SetPathValue("id", "exact")
	response := httptest.NewRecorder()
	if err := handler.HandleKernelDefault(response, request); err != nil || response.Code != 200 || response.Header().Get("Cache-Control") != "no-store" || !strings.Contains(response.Body.String(), `"snapshot":null`) {
		t.Fatal(err, response.Code, response.Body.String())
	}
	for _, query := range []string{"/?extra=1", "/"} {
		body := ""
		if query == "/" {
			body = "{}"
		}
		request := httptest.NewRequest("GET", query, strings.NewReader(body))
		response := httptest.NewRecorder()
		if err := handler.HandleKernelDefault(response, request); err == nil || response.Code != 400 || calls != 1 {
			t.Fatal(err, response.Code, calls)
		}
	}
	cause := errors.New("real reader failure")
	handler = NewKernelDefaultHandler(defaultHTTPReader(func(context.Context, string) (domain.KernelDefaultState, error) {
		return domain.KernelDefaultState{}, derrors.Wrap(cause, derrors.CodeUnavailable, "actual read unavailable")
	}), nil)
	response = httptest.NewRecorder()
	if err := handler.HandleKernelDefault(response, httptest.NewRequest("GET", "/", nil)); !errors.Is(err, cause) || response.Code != 503 {
		t.Fatal(err, response.Code)
	}
}
