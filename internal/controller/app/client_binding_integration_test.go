package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	domainclients "github.com/wcyws/xui/internal/controller/clients"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

func TestClientBindingWorkspacePersistsThroughProductionRouter(t *testing.T) {
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	controller, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = controller.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name: "binding-fixture", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("fixture-secret"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var credentialID string
	if err := db.QueryRowContext(ctx, "SELECT id FROM ssh_credentials WHERE name = ?", "binding-fixture").Scan(&credentialID); err != nil {
		t.Fatal(err)
	}
	node, err := controller.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{
		Alias: "binding-node", Host: "127.0.0.1", Port: 22, Credential: credentialID,
	})
	if err != nil {
		t.Fatal(err)
	}
	router := httpapi.BuildRouter(controller.Services)
	created := bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"workspace-client","name":"Workspace client","email":"display@example.test","vless_uuid":"11111111-1111-4111-8111-111111111111","hy2_auth":"workspace-hy2-auth","xray_user_stat_identity":"workspace-stat"}`)
	if created.ID != "workspace-client" || created.XrayUserStatIdentity != "workspace-stat" {
		t.Fatalf("created identity = %#v", created)
	}
	persisted := bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/workspace-client/assign", `{"node_id":"`+node.ID+`","inbound_ids":[],"enabled":false}`)
	if persisted.NodeID != node.ID || persisted.ClientID != created.ID || persisted.Enabled || !reflect.DeepEqual(persisted.InboundIDs, []string{}) || persisted.CreatedAt.IsZero() || !persisted.CreatedAt.Equal(persisted.UpdatedAt) {
		t.Fatalf("complete persisted binding = %#v", persisted)
	}
	view := bindingRequest[struct {
		NodeClients []struct {
			Binding domainclients.NodeClientBinding
		} `json:"node_clients"`
	}](t, router, http.MethodGet, "/api/v1/nodes/"+node.ID+"/draft", "")
	if len(view.NodeClients) != 1 || !reflect.DeepEqual(view.NodeClients[0].Binding, persisted.domain()) {
		t.Fatalf("readback = %#v", view)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
}

type bindingHTTPResponse struct {
	NodeID     string    `json:"node_id"`
	ClientID   string    `json:"client_id"`
	InboundIDs []string  `json:"inbound_ids"`
	Enabled    bool      `json:"enabled"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (b bindingHTTPResponse) domain() domainclients.NodeClientBinding {
	return domainclients.NodeClientBinding{NodeID: b.NodeID, ClientID: b.ClientID, InboundIDs: b.InboundIDs, Enabled: b.Enabled, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt}
}

func bindingRequest[T any](t *testing.T, router http.Handler, method, path, body string) T {
	t.Helper()
	r := httptest.NewRecorder()
	router.ServeHTTP(r, httptest.NewRequest(method, path, strings.NewReader(body)))
	if r.Code != http.StatusOK {
		t.Fatalf("%s %s: status=%d body=%s", method, path, r.Code, r.Body.String())
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data T    `json:"data"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if !envelope.OK {
		t.Fatalf("%s %s: %s", method, path, r.Body.String())
	}
	return envelope.Data
}
