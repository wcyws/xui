package traffic_test

import (
	"context"
	"errors"
	api "github.com/wcyws/xui/internal/controller/httpapi/traffic"
	domain "github.com/wcyws/xui/internal/controller/traffic"
	"net/http/httptest"
	"strings"
	"testing"
)

type cycleReaderFunc func(context.Context, string) (domain.ClientCycleView, error)

func (f cycleReaderFunc) GetClientCycle(ctx context.Context, id string) (domain.ClientCycleView, error) {
	return f(ctx, id)
}
func TestClientCycleHandlerBodylessPureReadAndCause(t *testing.T) {
	cause := errors.New("actual SQL failure")
	calls := 0
	h := api.NewClientCycleHandler(cycleReaderFunc(func(_ context.Context, id string) (domain.ClientCycleView, error) {
		calls++
		if id != "exact/%2F?" {
			t.Fatal(id)
		}
		return domain.ClientCycleView{}, cause
	}))
	request := httptest.NewRequest("GET", "/", strings.NewReader("invalid ignored body"))
	request.SetPathValue("id", "exact/%2F?")
	recorder := httptest.NewRecorder()
	err := h.HandleGetClientCycle(recorder, request)
	if !errors.Is(err, cause) || recorder.Code != 500 || calls != 1 || recorder.Header().Get("Cache-Control") != "no-store" || strings.Contains(recorder.Body.String(), cause.Error()) || strings.Contains(recorder.Body.String(), `"data"`) {
		t.Fatal(err, recorder.Code, recorder.Body.String())
	}
	request.SetPathValue("id", "known")
	recorder = httptest.NewRecorder()
	h = api.NewClientCycleHandler(nil)
	h.ServeHTTP(recorder, request)
	if recorder.Code != 503 {
		t.Fatal(recorder.Code)
	}
}
