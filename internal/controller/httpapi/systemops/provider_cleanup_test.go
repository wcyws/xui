package systemops

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type cleanupHTTPService struct {
	reads, writes int
	node          string
	cause         error
}

func (s *cleanupHTTPService) PrepareProviderCleanup(_ context.Context, node string, selection domain.CleanupSelection) (domain.CleanupPlan, error) {
	s.reads++
	s.node = node
	return domain.CleanupPlan{NodeID: node, Selection: selection, Status: "blocked", Reasons: []string{"declared actual plan"}, AptActions: []domain.CleanupAction{}}, s.cause
}
func (s *cleanupHTTPService) RemoveProviderBloat(_ context.Context, node string, _ domain.CleanupRequest) (contracttask.Task, error) {
	s.writes++
	s.node = node
	return contracttask.Task{ID: "accepted", NodeID: &node, Kind: domain.ProviderCleanupTaskKind, Status: contracttask.StatusQueued, Payload: json.RawMessage(`{"outcome":"queued"}`)}, s.cause
}

func TestProviderCleanupHTTPKeepsCommonErrors(t *testing.T) {
	for _, test := range []struct {
		cause  error
		status int
	}{
		{derrors.New(derrors.CodeNotFound, "actual missing node"), 404},
		{derrors.New(derrors.CodeUnavailable, "actual unavailable runtime"), 503},
		{derrors.New(derrors.CodeInternal, "private failure detail"), 500},
	} {
		for _, method := range []string{"GET", "POST"} {
			s := &cleanupHTTPService{cause: test.cause}
			path, body := "/?service=fixture.service", ""
			if method == "POST" {
				path, body = "/", `{"services":["fixture.service"],"packages":[],"snapshot":"`+strings.Repeat("a", 64)+`"}`
			}
			r := httptest.NewRequest(method, path, strings.NewReader(body))
			r.SetPathValue("id", "exact / node")
			w := httptest.NewRecorder()
			NewProviderCleanupHandler(s).ServeHTTP(w, r)
			if w.Code != test.status || !strings.Contains(w.Body.String(), `"ok":false`) || w.Header().Get("Cache-Control") != "no-store" || test.status == 500 && strings.Contains(w.Body.String(), "private failure detail") {
				t.Fatal(w.Code, w.Body.String())
			}
		}
	}
}

func TestProviderCleanupStrictHTTPAndReadOnlyPrepare(t *testing.T) {
	valid := `{"services":["fixture.service"],"packages":[{"name":"fixture-main","architecture":"all"}],"snapshot":"` + strings.Repeat("a", 64) + `"}`
	for _, body := range []string{valid, `null`, `[]`, `{}`, strings.Replace(valid, `"services":`, `"services":[],"services":`, 1), strings.Replace(valid, `"name":`, `"extra":1,"name":`, 1), strings.Replace(valid, `"architecture":"all"`, `"architecture":null`, 1), strings.Replace(valid, `"services":["fixture.service"]`, `"services":null`, 1), valid + `{}`} {
		s := &cleanupHTTPService{}
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.SetPathValue("id", "opaque / node")
		w := httptest.NewRecorder()
		NewProviderCleanupHandler(s).ServeHTTP(w, r)
		if body == valid {
			if w.Code != 202 || s.writes != 1 || s.node != "opaque / node" || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal(w.Code, s, w.Body.String())
			}
		} else if w.Code != 400 || s.writes != 0 {
			t.Fatal(body, w.Code, s)
		}
	}
	for _, query := range []string{"service=fixture.service&package=fixture-main:all", "service=fixture.service&unknown=1", "service=fixture.service&service=fixture.service"} {
		s := &cleanupHTTPService{}
		r := httptest.NewRequest("GET", "/?"+query, nil)
		r.SetPathValue("id", "exact / node")
		w := httptest.NewRecorder()
		NewProviderCleanupHandler(s).ServeHTTP(w, r)
		if query == "service=fixture.service&package=fixture-main:all" {
			if w.Code != 200 || s.reads != 1 || s.writes != 0 || s.node != "exact / node" {
				t.Fatal(w.Code, s)
			}
		} else if w.Code != 400 || s.reads != 0 || s.writes != 0 {
			t.Fatal(query, w.Code, s)
		}
	}
}
