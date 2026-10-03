package traffic_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	task "github.com/wcyws/xui/internal/contracts/task"
	traffichttp "github.com/wcyws/xui/internal/controller/httpapi/traffic"
)

type resetHTTPProvider struct {
	id  string
	err error
}

func (p *resetHTTPProvider) ResetClientTraffic(_ context.Context, id string) (task.Task, error) {
	p.id = id
	return task.Task{ID: "reset-task", Kind: "client.traffic.reset", Payload: json.RawMessage(`{"client_id":" path / ","outcome":"queued","reset_committed":null,"usage_present":null,"sync":null}`), Status: task.StatusQueued}, p.err
}

type unreadableResetBody struct{}

func (unreadableResetBody) Read([]byte) (int, error) { panic("body must not be consumed") }
func (unreadableResetBody) Close() error             { return nil }

func TestResetHTTPPathOnlyAndSafeErrors(t *testing.T) {
	provider := &resetHTTPProvider{}
	h := traffichttp.NewClientResetHandler(provider)
	r := httptest.NewRequest("POST", "/", nil)
	r.SetPathValue("id", " path / ")
	r.Body = unreadableResetBody{}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 202 || provider.id != " path / " {
		t.Fatal("exact path or bodyless contract lost")
	}
	var envelope struct{ Data map[string]json.RawMessage }
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if len(envelope.Data) != 9 {
		t.Fatal("Task not complete")
	}
	for _, tc := range []struct {
		code   derrors.Code
		status int
	}{{derrors.CodeNotFound, 404}, {derrors.CodeUnavailable, 503}, {derrors.CodeConflict, 409}, {derrors.CodeInternal, 500}} {
		provider.err = derrors.New(tc.code, "safe reset error").WithWrap(errors.New("private reset cause"))
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status {
			t.Fatal("wrong common error status", w.Code)
		}
		if string(w.Body.Bytes()) == "" {
			t.Fatal("missing error")
		}
		var e struct{ Error struct{ Message string } }
		_ = json.Unmarshal(w.Body.Bytes(), &e)
		if strings.Contains(w.Body.String(), "private reset cause") {
			t.Fatal("cause exposed")
		}
	}
	w = httptest.NewRecorder()
	traffichttp.NewClientResetHandler(nil).ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatal("nil provider not unavailable")
	}
}
