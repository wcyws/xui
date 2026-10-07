package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/xraymodel/security"
)

func TestBuildControllerRealityShortID(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	before := clientDeleteDatabaseSnapshot(t, db, true)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.ValueOf(controller.Services.RealityShortIDGenerator).Pointer() != reflect.ValueOf(security.GenerateRealityShortID).Pointer() {
		t.Fatal("composition must bind real generator")
	}
	router := httpapi.BuildRouter(controller.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/security/reality/short-id", nil))
	var response struct {
		OK        bool
		RequestID string `json:"request_id"`
		Data      struct {
			ShortID string `json:"short_id"`
		}
	}
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &response) != nil || !response.OK || response.RequestID == "" {
		t.Fatal("real route generation failed")
	}
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(response.Data.ShortID) {
		t.Fatal("real HTTP short ID format mismatch")
	}
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("build or generation changed DB")
	}
	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/security/reality/short-id", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatal("API must retain exact method and avoid SPA")
		}
	}
}
