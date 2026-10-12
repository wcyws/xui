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
)

type rebootHTTPService func(context.Context, string) (contracttask.Task, error)

func (f rebootHTTPService) RebootNode(ctx context.Context, id string) (contracttask.Task, error) {
	return f(ctx, id)
}

func TestNodeRebootHTTPUsesExactPathAndOriginalQueued202(t *testing.T) {
	calls := 0
	key := struct{}{}
	ctx := context.WithValue(context.Background(), key, "original request context")
	handler := NewNodeRebootHandler(rebootHTTPService(func(actual context.Context, id string) (contracttask.Task, error) {
		calls++
		if id != "node / exact" || actual.Value(key) != "original request context" {
			t.Fatal("path or context replaced", id)
		}
		return contracttask.Task{ID: "original", Kind: "node.reboot", NodeID: &id, Status: contracttask.StatusQueued, Payload: json.RawMessage(`{"outcome":"queued"}`)}, nil
	}))
	request := httptest.NewRequest("POST", "/?id=other&command=ignored", strings.NewReader(`{"node_id":"other","force":true}`)).WithContext(ctx)
	request.SetPathValue("id", "node / exact")
	response := httptest.NewRecorder()
	if err := handler.HandleNodeReboot(response, request); err != nil || response.Code != 202 || calls != 1 {
		t.Fatal(err, response.Code, calls)
	}
	var envelope struct {
		OK   bool           `json:"ok"`
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil || !envelope.OK || len(envelope.Data) != 9 || envelope.Data["kind"] != "node.reboot" || envelope.Data["node_id"] != "node / exact" || envelope.Data["status"] != "queued" {
		t.Fatal(response.Body.String(), err)
	}
}

func TestNodeRebootHTTPKeepsUnavailableAndNotFoundCauses(t *testing.T) {
	cause := errors.New("original node repository cause")
	for _, test := range []struct {
		service NodeRebooter
		status  int
	}{
		{nil, 503},
		{rebootHTTPService(func(context.Context, string) (contracttask.Task, error) {
			return contracttask.Task{}, derrors.Wrap(cause, derrors.CodeNotFound, "node not found")
		}), 404},
	} {
		response := httptest.NewRecorder()
		err := NewNodeRebootHandler(test.service).HandleNodeReboot(response, httptest.NewRequest("POST", "/", nil))
		if err == nil || response.Code != test.status || test.service != nil && !errors.Is(err, cause) {
			t.Fatal(err, response.Code)
		}
	}
}
