package httpapi

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

func TestBuildRouter(t *testing.T) {
	var logs strings.Builder
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	services := routerTestServices{}
	nodeCreator := &routerNodeCreator{}
	spaCalls := 0
	router := BuildRouter(Services{
		CredentialReader:     &services.reader,
		CredentialListReader: &services.listReader,
		CredentialCreator:    &services.creator,
		CredentialUpdater:    &services.updater,
		CredentialDeleter:    &services.deleter,
		NodeCreator:          nodeCreator,
		SPA: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			spaCalls++
			_, _ = io.WriteString(w, "spa")
		}),
	})

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		service    string
		wantID     string
		wantStatus int
	}{
		{
			name:       "list",
			method:     http.MethodGet,
			path:       "/api/v1/credentials",
			service:    "list",
			wantStatus: http.StatusOK,
		},
		{
			name:       "create",
			method:     http.MethodPost,
			path:       "/api/v1/credentials",
			body:       `{"name":"created","type":"password","username":"root","secret":"secret"}`,
			service:    "create",
			wantStatus: http.StatusOK,
		},
		{
			name:       "get",
			method:     http.MethodGet,
			path:       "/api/v1/credentials/credential-123",
			service:    "get",
			wantID:     "credential-123",
			wantStatus: http.StatusOK,
		},
		{
			name:       "update",
			method:     http.MethodPatch,
			path:       "/api/v1/credentials/credential-123",
			body:       `{"name":"updated"}`,
			service:    "update",
			wantID:     "credential-123",
			wantStatus: http.StatusOK,
		},
		{
			name:       "delete",
			method:     http.MethodDelete,
			path:       "/api/v1/credentials/credential-123",
			service:    "delete",
			wantID:     "credential-123",
			wantStatus: http.StatusOK,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := map[string]int{
				"list":   services.listReader.calls,
				"create": services.creator.calls,
				"get":    services.reader.calls,
				"update": services.updater.calls,
				"delete": services.deleter.calls,
			}
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d; body=%s", recorder.Code, tc.wantStatus, recorder.Body.String())
			}
			calls := map[string]int{
				"list":   services.listReader.calls,
				"create": services.creator.calls,
				"get":    services.reader.calls,
				"update": services.updater.calls,
				"delete": services.deleter.calls,
			}
			if calls[tc.service]-before[tc.service] != 1 {
				t.Fatalf("%s service calls = %d, want one new call", tc.service, calls[tc.service]-before[tc.service])
			}
			for name, count := range calls {
				if name != tc.service && count-before[name] != 0 {
					t.Fatalf("unexpected %s service calls = %d, want 0 new calls", name, count-before[name])
				}
			}

			switch tc.service {
			case "get":
				if services.reader.id != tc.wantID {
					t.Fatalf("get service ID = %q, want %q", services.reader.id, tc.wantID)
				}
			case "update":
				if services.updater.id != tc.wantID {
					t.Fatalf("update service ID = %q, want %q", services.updater.id, tc.wantID)
				}
			case "delete":
				if services.deleter.id != tc.wantID {
					t.Fatalf("delete service ID = %q, want %q", services.deleter.id, tc.wantID)
				}
			}
		})
	}

	nodeResponse := httptest.NewRecorder()
	router.ServeHTTP(nodeResponse, httptest.NewRequest(
		http.MethodPost,
		"/api/v1/nodes",
		strings.NewReader(`{"alias":"router-node","host":"router-node.example","port":22,"credential":"credential-123"}`),
	))
	if nodeResponse.Code != http.StatusOK {
		t.Fatalf("node create status = %d, want %d; body=%s", nodeResponse.Code, http.StatusOK, nodeResponse.Body.String())
	}
	if nodeCreator.calls != 1 {
		t.Fatalf("node creator calls = %d, want 1", nodeCreator.calls)
	}

	unknownAPI := httptest.NewRecorder()
	router.ServeHTTP(unknownAPI, httptest.NewRequest(http.MethodGet, "/api/v1/unknown", nil))
	if unknownAPI.Code != http.StatusNotFound {
		t.Fatalf("unknown API status = %d, want %d", unknownAPI.Code, http.StatusNotFound)
	}
	if spaCalls != 0 {
		t.Fatalf("SPA calls after unknown API path = %d, want 0", spaCalls)
	}

	spaResponse := httptest.NewRecorder()
	router.ServeHTTP(spaResponse, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if spaResponse.Code != http.StatusOK || spaResponse.Body.String() != "spa" {
		t.Fatalf("SPA response = status %d body %q, want 200 and %q", spaResponse.Code, spaResponse.Body.String(), "spa")
	}
	if spaCalls != 1 {
		t.Fatalf("SPA calls = %d, want 1", spaCalls)
	}

	if got := strings.Count(logs.String(), EventRouterBuilt); got != 1 {
		t.Fatalf("router build log count = %d, want 1; logs=%s", got, logs.String())
	}
	if !strings.Contains(logs.String(), "route_count=7") {
		t.Fatalf("router build log route count missing: %s", logs.String())
	}
}

type routerTestServices struct {
	reader     routerCredentialReader
	listReader routerCredentialListReader
	creator    routerCredentialCreator
	updater    routerCredentialUpdater
	deleter    routerCredentialDeleter
}

type routerCredentialReader struct {
	calls int
	id    string
}

func (s *routerCredentialReader) GetCredential(_ context.Context, id string) (domaincredentials.CredentialView, error) {
	s.calls++
	s.id = id
	return domaincredentials.CredentialView{}, nil
}

type routerCredentialListReader struct {
	calls int
}

func (s *routerCredentialListReader) ListCredentials(context.Context) ([]domaincredentials.CredentialView, error) {
	s.calls++
	return []domaincredentials.CredentialView{}, nil
}

type routerCredentialCreator struct {
	calls int
}

func (s *routerCredentialCreator) CreateCredential(context.Context, domaincredentials.CreateCredentialInput) (domaincredentials.CredentialView, error) {
	s.calls++
	return domaincredentials.CredentialView{}, nil
}

type routerCredentialUpdater struct {
	calls int
	id    string
}

func (s *routerCredentialUpdater) UpdateCredential(_ context.Context, id string, _ domaincredentials.CredentialUpdatePatch) (domaincredentials.CredentialView, error) {
	s.calls++
	s.id = id
	return domaincredentials.CredentialView{}, nil
}

type routerCredentialDeleter struct {
	calls int
	id    string
}

func (s *routerCredentialDeleter) DeleteCredential(_ context.Context, id string) (domaincredentials.DeleteReport, error) {
	s.calls++
	s.id = id
	return domaincredentials.DeleteReport{ID: id}, nil
}

type routerNodeCreator struct {
	calls int
}

func (s *routerNodeCreator) CreateNode(context.Context, domainnodes.CreateNodeInput) (domainnodes.Node, error) {
	s.calls++
	return domainnodes.Node{ID: "router-node-id"}, nil
}
