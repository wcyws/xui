package app

import (
	"bytes"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/xraymodel/security"
)

func TestBuildControllerRealityKeyPair(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	before := clientDeleteDatabaseSnapshot(t, db, true)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.ValueOf(controller.Services.RealityKeyPairGenerator).Pointer() != reflect.ValueOf(security.GenerateRealityKeyPair).Pointer() {
		t.Fatal("composition must bind real generator")
	}
	router := httpapi.BuildRouter(controller.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/security/reality/keypair", nil))
	var response struct {
		OK        bool
		RequestID string `json:"request_id"`
		Data      struct {
			PrivateKey string `json:"private_key"`
			PublicKey  string `json:"public_key"`
		}
	}
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" || json.Unmarshal(w.Body.Bytes(), &response) != nil || !response.OK || response.RequestID == "" {
		t.Fatal("real route generation failed")
	}
	private, _ := base64.RawURLEncoding.DecodeString(response.Data.PrivateKey)
	public, _ := base64.RawURLEncoding.DecodeString(response.Data.PublicKey)
	key, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil || !bytes.Equal(public, key.PublicKey().Bytes()) {
		t.Fatal("real HTTP pair mismatch")
	}
	if !reflect.DeepEqual(before, clientDeleteDatabaseSnapshot(t, db, true)) {
		t.Fatal("build or generation changed DB")
	}
	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, "/api/v1/security/reality/keypair", nil))
		if w.Code != http.StatusMethodNotAllowed {
			t.Fatal("API must retain exact method and avoid SPA")
		}
	}
}
