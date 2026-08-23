package spa

import (
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestNewHandlerRequiresStagedIndex(t *testing.T) {
	_, err := newHandler(fstest.MapFS{
		"assets/app.js": &fstest.MapFile{Data: []byte("asset")},
	})
	if err == nil {
		t.Fatal("newHandler() error = nil, want missing index failure")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("newHandler() error = %v, want fs.ErrNotExist", err)
	}
}

func TestHandlerServesAssetsAndBrowserFallbackWithoutAPIFallback(t *testing.T) {
	handler, err := newHandler(fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<html>app</html>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	})
	if err != nil {
		t.Fatalf("newHandler() error = %v", err)
	}

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "root", method: http.MethodGet, path: "/", wantStatus: http.StatusOK, wantBody: "<html>app</html>"},
		{name: "exact index", method: http.MethodGet, path: "/index.html", wantStatus: http.StatusOK, wantBody: "<html>app</html>"},
		{name: "browser route", method: http.MethodGet, path: "/dashboard", wantStatus: http.StatusOK, wantBody: "<html>app</html>"},
		{name: "exact asset", method: http.MethodGet, path: "/assets/app.js", wantStatus: http.StatusOK, wantBody: "console.log('app')"},
		{name: "missing asset", method: http.MethodGet, path: "/assets/missing.js", wantStatus: http.StatusNotFound},
		{name: "API route", method: http.MethodGet, path: "/api/v1/unknown", wantStatus: http.StatusNotFound},
		{name: "API root", method: http.MethodGet, path: "/api/v1", wantStatus: http.StatusNotFound},
		{name: "unsupported browser method", method: http.MethodPost, path: "/dashboard", wantStatus: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, nil)
			handler.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if test.wantBody != "" && recorder.Body.String() != test.wantBody {
				t.Fatalf("body = %q, want %q", recorder.Body.String(), test.wantBody)
			}
		})
	}
}
