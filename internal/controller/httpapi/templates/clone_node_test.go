package templates

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/templates"
)

type cloneHTTPFunc func(context.Context, string, templates.CloneNodeInput) (templates.CloneNodeResult, error)

func (f cloneHTTPFunc) CloneNode(ctx context.Context, id string, input templates.CloneNodeInput) (templates.CloneNodeResult, error) {
	return f(ctx, id, input)
}
func TestCloneNodeStrictWireSingleCallAndCause(t *testing.T) {
	body := `{"alias":"new","host":"127.0.0.62","port":23062,"credential":"existing","api_address":"127.0.0.1:17102"}`
	cases := []struct {
		body   string
		status int
		code   string
	}{
		{`{}`, 400, "INVALID_ARGUMENT"}, {`null`, 400, "INVALID_ARGUMENT"},
		{strings.Replace(body, `"credential":"existing"`, `"credential":null`, 1), 400, "INVALID_ARGUMENT"},
		{strings.Replace(body, `"port":23062`, `"port":"23062"`, 1), 400, "API_BAD_JSON"},
		{strings.TrimSuffix(body, "}") + `,"target_node_id":"unknown"}`, 400, "INVALID_ARGUMENT"},
		{body + `{}`, 400, "API_BAD_JSON"},
	}
	calls := 0
	provider := cloneHTTPFunc(func(context.Context, string, templates.CloneNodeInput) (templates.CloneNodeResult, error) {
		calls++
		return templates.CloneNodeResult{}, nil
	})
	for _, c := range cases {
		r := httptest.NewRequest("POST", "/", strings.NewReader(c.body))
		r.SetPathValue("id", "source")
		w := httptest.NewRecorder()
		NewCloneNodeHandler(provider).ServeHTTP(w, r)
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.code) || strings.Contains(w.Body.String(), `"data"`) {
			t.Fatal(w.Code, w.Body)
		}
	}
	if calls != 0 {
		t.Fatal("invalid input reached service")
	}
	cause := errors.New("secret SQL detail")
	provider = cloneHTTPFunc(func(ctx context.Context, id string, in templates.CloneNodeInput) (templates.CloneNodeResult, error) {
		calls++
		if id != "source" || in.Port != 23062 || in.APIAddress != "127.0.0.1:17102" {
			t.Fatal("input mismatch")
		}
		return templates.CloneNodeResult{}, derrors.New(derrors.CodeInternal, "operation failed").WithWrap(cause)
	})
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	r.SetPathValue("id", "source")
	w := httptest.NewRecorder()
	err := NewCloneNodeHandler(provider).HandleCloneNode(w, r)
	if calls != 1 || !errors.Is(err, cause) || w.Code != 500 || strings.Contains(w.Body.String(), cause.Error()) || strings.Contains(w.Body.String(), `"data"`) || !strings.Contains(w.Body.String(), "request_id") {
		t.Fatal(calls, err, w.Body)
	}
	writeCause := errors.New("writer failed")
	err = NewCloneNodeHandler(provider).HandleCloneNode(cloneFailedWriter{writeCause}, rClone(body))
	if !errors.Is(err, cause) || !errors.Is(err, writeCause) {
		t.Fatal("provider/writer cause lost", err)
	}
	w = httptest.NewRecorder()
	NewCloneNodeHandler(nil).ServeHTTP(w, rClone(body))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
func rClone(body string) *http.Request {
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	r.SetPathValue("id", "source")
	return r
}

type cloneFailedWriter struct{ cause error }

func (w cloneFailedWriter) Header() http.Header       { return make(http.Header) }
func (w cloneFailedWriter) WriteHeader(int)           {}
func (w cloneFailedWriter) Write([]byte) (int, error) { return 0, w.cause }
