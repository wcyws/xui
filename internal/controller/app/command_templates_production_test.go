package app

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi"
)

func TestCommandTemplateProductionComposition(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.ReleaseUnstartedResources()
	if c.commandTemplates == nil || c.Services.CommandTemplates != c.commandTemplates {
		t.Fatal("production service was not shared")
	}
	router := httpapi.BuildRouter(c.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/system/command-templates", nil))
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || !strings.Contains(w.Body.String(), "https-basic-status") {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, action := range []string{"preview", "run"} {
		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/nodes/missing/command-templates/journal-unit/"+action, strings.NewReader(`{"template_version":"1","params":{"unit":"fixture.service","lines":"2"}}`)))
		if w.Code != 404 {
			t.Fatal(action, w.Code, w.Body.String())
		}
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil || count != 0 {
		t.Fatal("preview/rejected run created Task", count, err)
	}
}
