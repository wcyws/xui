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

type upgradeHTTPService func(context.Context, string, string) (contracttask.Task, error)

func (f upgradeHTTPService) RunSystemUpgrade(ctx context.Context, id, mode string) (contracttask.Task, error) {
	return f(ctx, id, mode)
}
func TestSystemUpgradeHTTPExactBodyBeforeServiceAndOriginal202(t *testing.T) {
	for _, body := range []string{`{}`, `null`, `[]`, `"upgrade"`, `{"mode":null}`, `{"mode":0}`, `{"mode":""}`, `{"mode":" upgrade"}`, `{"mode":"Upgrade"}`, `{"mode":"upgrade","options":{}}`, `{"Mode":"upgrade"}`, `{"mode":"upgrade","mode":"upgrade"}`, `{"mode":"upgrade"}{}`, `{"mode":"upgrade"}garbage`, strings.Repeat(" ", 1<<20) + `{"mode":"upgrade"}`} {
		h := NewSystemUpgradeHandler(upgradeHTTPService(func(context.Context, string, string) (contracttask.Task, error) {
			t.Fatal("invalid input reached service", body[:min(80, len(body))])
			return contracttask.Task{}, nil
		}))
		w := httptest.NewRecorder()
		if err := h.HandleSystemUpgrade(w, httptest.NewRequest("POST", "/", strings.NewReader(body))); err == nil || w.Code != 400 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	for _, mode := range []string{"upgrade", "dist-upgrade"} {
		key := struct{}{}
		ctx := context.WithValue(context.Background(), key, "request")
		h := NewSystemUpgradeHandler(upgradeHTTPService(func(actual context.Context, id, m string) (contracttask.Task, error) {
			if actual.Value(key) != "request" || id != "node /%2F" || m != mode {
				t.Fatal(id, m)
			}
			return contracttask.Task{ID: "original", Kind: "node.system.upgrade", NodeID: &id, Status: contracttask.StatusQueued, Payload: json.RawMessage(`{"outcome":"queued"}`)}, nil
		}))
		r := httptest.NewRequest("POST", "/?mode=ignored", strings.NewReader(`{"mode":"`+mode+`"}`)).WithContext(ctx)
		r.SetPathValue("id", "node /%2F")
		w := httptest.NewRecorder()
		if err := h.HandleSystemUpgrade(w, r); err != nil || w.Code != 202 {
			t.Fatal(err, w.Code)
		}
		var env struct {
			Data map[string]any `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &env)
		if len(env.Data) != 9 || env.Data["node_id"] != "node /%2F" || env.Data["phase"] != "" || env.Data["progress"] != float64(0) {
			t.Fatal(w.Body.String())
		}
	}
}
func TestSystemUpgradeHTTPPreservesSafeErrorsAndCause(t *testing.T) {
	cause := errors.New("private original repository cause")
	for _, tc := range []struct {
		service SystemUpgrader
		status  int
	}{{nil, 503}, {upgradeHTTPService(func(context.Context, string, string) (contracttask.Task, error) {
		return contracttask.Task{}, derrors.Wrap(cause, derrors.CodeNotFound, "node not found")
	}), 404}, {upgradeHTTPService(func(context.Context, string, string) (contracttask.Task, error) { return contracttask.Task{}, cause }), 500}} {
		w := httptest.NewRecorder()
		err := NewSystemUpgradeHandler(tc.service).HandleSystemUpgrade(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"mode":"upgrade"}`)))
		if err == nil || w.Code != tc.status || tc.service != nil && !errors.Is(err, cause) || strings.Contains(w.Body.String(), cause.Error()) {
			t.Fatal(err, w.Code, w.Body.String())
		}
	}
}
