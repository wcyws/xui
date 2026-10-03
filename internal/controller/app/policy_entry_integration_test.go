package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	credentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	nodes "github.com/wcyws/xui/internal/controller/nodes"
	traffic "github.com/wcyws/xui/internal/controller/traffic"
)

func TestPolicyEntryProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = c.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{Name: "policy", Type: credentials.CredentialKindPassword, Username: "root", Secret: []byte("fixture")})
	if err != nil {
		t.Fatal(err)
	}
	var credential string
	if err := db.QueryRow("SELECT id FROM ssh_credentials WHERE name='policy'").Scan(&credential); err != nil {
		t.Fatal(err)
	}
	n, err := c.Services.NodeCreator.CreateNode(ctx, nodes.CreateNodeInput{Alias: "policy", Host: "127.0.0.1", Port: 1, Credential: credential})
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(c.Services)
	request := func(method, path, body string, status int) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s got %d: %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	request("POST", "/api/v1/clients", `{"id":"policy-client","name":"Policy","email":"display@example.test","vless_uuid":"11111111-1111-4111-8111-111111111111","hy2_auth":"fixture","xray_user_stat_identity":"policy-stat"}`, 200)
	a := "/api/v1/nodes/" + n.ID + "/traffic-policy"
	b := "/api/v1/clients/policy-client/traffic-policy"
	request("GET", a, "", 404)
	request("GET", b, "", 404)
	request("PATCH", "/api/v1/nodes/missing/traffic-policy", `{"quota_bytes":1,"node_usage_mode":"sum_in_out"}`, 404)
	for _, body := range []string{`{}`, `{"quota_bytes":1}`, `{"quota_bytes":null}`, `{"quota_bytes":-1,"node_usage_mode":"sum_in_out"}`, `{"quota_bytes":1,"node_usage_mode":"wrong"}`, `{"quota_bytes":1,"node_usage_mode":"sum_in_out","reset":true}`} {
		request("PATCH", a, body, 400)
	}
	bad := request("PATCH", a, `{"quota_bytes":"1","node_usage_mode":"sum_in_out"}`, 400)
	if !strings.Contains(string(bad), "API_BAD_JSON") {
		t.Fatal(string(bad))
	}
	raw := request("PATCH", a, `{"quota_bytes":9223372036854775807,"node_usage_mode":"sum_in_out"}`, 200)
	var saved struct {
		OK   bool                         `json:"ok"`
		Data traffic.NodePolicySaveResult `json:"data"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if !saved.OK || !saved.Data.Saved || saved.Data.SyncError == nil || saved.Data.Policy.QuotaBytes != 9223372036854775807 || saved.Data.Sync.Received != nil {
		t.Fatalf("save with transport failure: %s", raw)
	}
	request("PATCH", b, `{"quota_bytes":0}`, 400)
	raw = request("PATCH", b, `{"quota_bytes":9223372036854775807,"enabled":false,"expires_at":"2030-01-02T03:04:05.123456789+08:00"}`, 200)
	var client struct {
		Data traffic.ClientPolicySaveResult `json:"data"`
	}
	_ = json.Unmarshal(raw, &client)
	if !client.Data.Saved || client.Data.Policy.Enabled || client.Data.SyncError != nil || len(client.Data.Sync.Nodes) != 0 || client.Data.Policy.ExpiresAt.Format("2006-01-02T15:04:05.999999999Z07:00") != "2030-01-01T19:04:05.123456789Z" {
		t.Fatalf("B no-target readback: %s", raw)
	}
	raw = request("PATCH", b, `{"enabled":true}`, 200)
	if !strings.Contains(string(raw), "123456789Z") {
		t.Fatal("absent expiry changed")
	}
	raw = request("PATCH", b, `{"expires_at":null}`, 200)
	if !strings.Contains(string(raw), `"expires_at":null`) {
		t.Fatal("null expiry not cleared")
	}
	// A new production composition over the same persistent DB reads only central facts.
	reopened, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	router = httpapi.BuildRouter(reopened.Services)
	raw = request(http.MethodGet, a, "", 200)
	if !strings.Contains(string(raw), "9223372036854775807") || strings.Contains(string(raw), "sync") {
		t.Fatal("GET changed policy or implied execution")
	}
}
