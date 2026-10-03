package app

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"sort"
	"testing"
	"time"

	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	domaincredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	httpdrafts "github.com/wcyws/xui/internal/controller/httpapi/drafts"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestClientIdentityUpdateProductionPersistenceAndCompiler(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	built, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = built.connectionManager.Close() })
	credential, err := built.Services.CredentialCreator.CreateCredential(ctx, domaincredentials.CreateCredentialInput{
		Name: "identity-update-fixture", Type: domaincredentials.CredentialKindPassword, Username: "root", Secret: []byte("local-test-fixture"),
	})
	if err != nil {
		t.Fatal(err)
	}
	var nodeIDs []string
	for _, alias := range []string{"identity-update-vless", "identity-update-hy2"} {
		node, err := built.Services.NodeCreator.CreateNode(ctx, domainnodes.CreateNodeInput{Alias: alias, Host: "127.0.0.1", Port: 22, Credential: credential.ID})
		if err != nil {
			t.Fatal(err)
		}
		nodeIDs = append(nodeIDs, node.ID)
	}
	router := httpapi.BuildRouter(built.Services)
	created := bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"identity-update-target","name":"Before","email":"before@example.test","vless_uuid":"11111111-1111-4111-8111-111111111111","hy2_auth":"before-fixture-auth","xray_user_stat_identity":"stable-update-stat"}`)
	bindingRequest[clientHTTPResponse](t, router, http.MethodPost, "/api/v1/clients", `{"id":"identity-update-other","name":"Other","email":"other@example.test","vless_uuid":"33333333-3333-4333-8333-333333333333","hy2_auth":"other-fixture-auth","xray_user_stat_identity":"other-update-stat"}`)
	documents := []struct {
		nodeID, inboundID string
		body              string
	}{
		{nodeIDs[0], "draft-compile-inbound", `true`},
		{nodeIDs[1], "hy2-inbound", `false`},
	}
	for i, target := range documents {
		document := draftCompileDocument()
		if i == 1 {
			document.Inbounds[0].ID = target.inboundID
			document.Inbounds[0].Tag = target.inboundID
			document.Inbounds[0].Protocol = ir.ProtocolHysteria2
			document.Inbounds[0].ProtocolConfig = json.RawMessage(`{"version":2}`)
			document.Inbounds[0].Transport = transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 77}}
			document.Inbounds[0].Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: "identity-update.example.test"}}
		}
		patchDraftThroughRouter(t, router, target.nodeID, document)
		bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/identity-update-target/assign", `{"node_id":"`+target.nodeID+`","inbound_ids":["`+target.inboundID+`"],"enabled":`+target.body+`}`)
	}
	ledger := storetraffic.NewContributionRepository(db)
	for _, nodeID := range nodeIDs {
		_, err := ledger.IngestClientContributions(ctx, contracttraffic.TrafficContributionSnapshot{NodeID: nodeID, Source: "persisted_node_counters", Clients: []contracttraffic.DirectionalTrafficObservation{{ScopeID: created.ID, UplinkTotal: 700, DownlinkTotal: 900, UpdatedAt: time.Date(2026, 10, 4, 0, 0, 0, 123456789, time.UTC)}}})
		if err != nil {
			t.Fatal(err)
		}
	}
	beforeLedger, err := ledger.GetClientLedger(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	beforeDrafts := make([]json.RawMessage, 0, 2)
	for _, nodeID := range nodeIDs {
		beforeDrafts = append(beforeDrafts, bindingRequest[json.RawMessage](t, router, http.MethodGet, "/api/v1/nodes/"+nodeID+"/draft", ""))
	}
	assertCompiled := func(nodeID, tag, key, wantCredential string) httpdrafts.CompileDraftResponse {
		t.Helper()
		status, compiled, apiErr := postDraftCompileThroughRouter(t, router, nodeID)
		if status != http.StatusOK || apiErr != nil {
			t.Fatal("original production compiler failed")
		}
		if len(compiled.ClientIdentities) != 1 || compiled.ClientIdentities[0].ClientID != created.ID || compiled.ClientIdentities[0].CoreEmail != created.XrayUserStatIdentity {
			t.Fatal("compiler changed stable ClientID/stat mapping")
		}
		var root struct {
			Inbounds []struct {
				Tag      string `json:"tag"`
				Settings struct {
					Clients []map[string]any `json:"clients"`
				} `json:"settings"`
			} `json:"inbounds"`
		}
		if err := json.Unmarshal(compiled.JSON, &root); err != nil {
			t.Fatal(err)
		}
		for _, inbound := range root.Inbounds {
			if inbound.Tag == tag && len(inbound.Settings.Clients) == 1 && inbound.Settings.Clients[0][key] == wantCredential && inbound.Settings.Clients[0]["email"] == created.XrayUserStatIdentity {
				return compiled
			}
		}
		t.Fatal("final compiler credential/stat projection does not match saved identity")
		return httpdrafts.CompileDraftResponse{}
	}
	beforeCompiled := assertCompiled(nodeIDs[0], "draft-compile-inbound", "id", created.VLESSUUID)
	updated := bindingRequest[clientUpdateHTTPResponse](t, router, http.MethodPatch, "/api/v1/clients/identity-update-target", `{"name":"After","email":"after@example.test","vless_uuid":"22222222-2222-4222-8222-222222222222","hy2_auth":"after-fixture-auth"}`)
	expectedNodes := append([]string(nil), nodeIDs...)
	sort.Strings(expectedNodes)
	if !reflect.DeepEqual(updated.AffectedNodeIDs, expectedNodes) {
		t.Fatal("save must report both actual bindings, including disabled")
	}
	if updated.Client.ID != created.ID || updated.Client.XrayUserStatIdentity != created.XrayUserStatIdentity || !updated.Client.CreatedAt.Equal(created.CreatedAt) || !updated.Client.UpdatedAt.After(created.UpdatedAt) || updated.Client.Name != "After" || updated.Client.Email != "after@example.test" {
		t.Fatal("persisted edit did not preserve immutable identity/time or save display fields")
	}
	if got := bindingRequest[clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients/identity-update-target", ""); !reflect.DeepEqual(got, updated.Client) {
		t.Fatal("exact Get does not read the saved edit")
	}
	listed := bindingRequest[[]clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients", "")
	if len(listed) != 2 || !reflect.DeepEqual(listed[1], updated.Client) {
		t.Fatal("original global list does not read the saved edit")
	}
	for i, nodeID := range nodeIDs {
		if got := bindingRequest[json.RawMessage](t, router, http.MethodGet, "/api/v1/nodes/"+nodeID+"/draft", ""); !reflect.DeepEqual(got, beforeDrafts[i]) {
			t.Fatal("identity save changed Draft/applied/Binding/stat view")
		}
	}
	afterLedger, err := ledger.GetClientLedger(ctx, created.ID)
	if err != nil || !reflect.DeepEqual(afterLedger, beforeLedger) {
		t.Fatal("identity save changed B usage/history/watermarks")
	}
	for _, table := range []string{"tasks", "node_revisions", "node_quota_policies", "client_quota_policies"} {
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil || count != 0 {
			t.Fatal("identity save unexpectedly created Task/revision/A/B state")
		}
	}
	assertBindingHTTPError(t, router, http.MethodPatch, "/api/v1/clients/identity-update-target", `{"name":"Conflict candidate","vless_uuid":"33333333-3333-4333-8333-333333333333"}`, http.StatusConflict, "CONFLICT")
	assertBindingHTTPError(t, router, http.MethodPatch, "/api/v1/clients/missing", `{"name":"Missing"}`, http.StatusNotFound, "NOT_FOUND")
	if got := bindingRequest[clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients/identity-update-target", ""); !reflect.DeepEqual(got, updated.Client) {
		t.Fatal("failed edit changed the existing identity")
	}
	afterCompiled := assertCompiled(nodeIDs[0], "draft-compile-inbound", "id", updated.Client.VLESSUUID)
	if reflect.DeepEqual(beforeCompiled.JSON, afterCompiled.JSON) || !reflect.DeepEqual(beforeCompiled.ClientIdentities, afterCompiled.ClientIdentities) {
		t.Fatal("explicit compile must consume new credential with stable maps")
	}
	// Explicitly enable the existing HY2 binding after proving save preserved it.
	// This is a separate original Binding action, not an identity-save effect.
	bindingRequest[bindingHTTPResponse](t, router, http.MethodPost, "/api/v1/clients/identity-update-target/assign", `{"node_id":"`+nodeIDs[1]+`","inbound_ids":["hy2-inbound"],"enabled":true}`)
	assertCompiled(nodeIDs[1], "hy2-inbound", "auth", updated.Client.HY2Auth)
	var path string
	if err := db.QueryRow("SELECT file FROM pragma_database_list WHERE name='main'").Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := OpenControllerDB(ctx, ControllerConfig{DatabasePath: path, DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	deps.DB = reopened
	restarted, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = restarted.connectionManager.Close() })
	router = httpapi.BuildRouter(restarted.Services)
	if got := bindingRequest[clientHTTPResponse](t, router, http.MethodGet, "/api/v1/clients/identity-update-target", ""); !reflect.DeepEqual(got, updated.Client) {
		t.Fatal("same-database restart lost the saved identity")
	}
	assertCompiled(nodeIDs[0], "draft-compile-inbound", "id", updated.Client.VLESSUUID)
	t.Log("production PATCH/list/Get/reopen, complete binding scope, stable identity/B history, no automatic Push and original VLESS/HY2 compiler consumption passed")
}

type clientUpdateHTTPResponse struct {
	Client          clientHTTPResponse `json:"client"`
	AffectedNodeIDs []string           `json:"affected_node_ids"`
}
