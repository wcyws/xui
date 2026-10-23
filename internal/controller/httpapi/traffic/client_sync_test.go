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

type syncReaderFunc func(context.Context, string) (domain.ClientSyncView, error)

func (f syncReaderFunc) GetClientSync(ctx context.Context, id string) (domain.ClientSyncView, error) {
	return f(ctx, id)
}
func TestClientSyncHandlerBodylessPureReadAndCause(t *testing.T) {
	cause := errors.New("actual SQL failure")
	calls := 0
	h := api.NewClientSyncHandler(syncReaderFunc(func(_ context.Context, id string) (domain.ClientSyncView, error) {
		calls++
		if id != "exact/%2F?" {
			t.Fatal(id)
		}
		return domain.ClientSyncView{}, cause
	}))
	request := httptest.NewRequest("GET", "/", strings.NewReader("invalid ignored body"))
	request.SetPathValue("id", "exact/%2F?")
	recorder := httptest.NewRecorder()
	err := h.HandleGetClientSync(recorder, request)
	if !errors.Is(err, cause) || recorder.Code != 500 || calls != 1 || recorder.Header().Get("Cache-Control") != "no-store" || strings.Contains(recorder.Body.String(), cause.Error()) || strings.Contains(recorder.Body.String(), `"data"`) {
		t.Fatal(err, recorder.Code, recorder.Body.String())
	}
	request.SetPathValue("id", "known")
	recorder = httptest.NewRecorder()
	h = api.NewClientSyncHandler(nil)
	h.ServeHTTP(recorder, request)
	if recorder.Code != 503 {
		t.Fatal(recorder.Code)
	}
}
