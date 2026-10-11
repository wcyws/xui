package app

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/httpapi"
	"github.com/wcyws/xui/internal/controller/nodes"
	sc "github.com/wcyws/xui/internal/controller/store/clients"
	core "github.com/wcyws/xui/internal/controller/store/core"
	sn "github.com/wcyws/xui/internal/controller/store/nodes"
	ss "github.com/wcyws/xui/internal/controller/store/snapshots"
	st "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
)

func TestClientObservationSameDatabase(t *testing.T) {
	ctx := context.Background()
	deps, db, _, _, _ := buildControllerTestDependencies(t)
	c, err := BuildController(deps)
	if err != nil {
		t.Fatal(err)
	}
	defer c.connectionManager.Close()
	tx := core.NewTransactor(db)
	client := sc.NewRepository(db, tx)
	node := sn.NewRepository(db, tx)
	_, err = client.Create(ctx, clients.GlobalClient{ID: "exact", Name: "exact", Email: "exact", VLESSUUID: "v", HY2Auth: "h", XrayUserStatIdentity: "s"})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"empty", "no-policy"} {
		_, err = client.Create(ctx, clients.GlobalClient{ID: id, Name: id, Email: id, VLESSUUID: id, HY2Auth: id, XrayUserStatIdentity: id})
		if err != nil {
			t.Fatal(err)
		}
	}
	created, err := c.Services.CredentialCreator.CreateCredential(ctx, credentials.CreateCredentialInput{Name: "test", Type: credentials.CredentialKindPassword, Username: "test", Secret: []byte("test")})
	if err != nil {
		t.Fatal(err)
	}
	credential := created.ID
	for i, id := range []string{"a", "b"} {
		_, err = node.Create(ctx, nodes.Node{ID: id, Alias: id, Host: "127.0.0.1", SSHPort: 22, CredentialID: credential})
		if err != nil {
			t.Fatal(err)
		}
		_, err = client.UpsertBinding(ctx, clients.NodeClientBinding{ClientID: "exact", NodeID: id, InboundIDs: []string{}, Enabled: i == 1})
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = st.NewRepository(db).PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "exact", QuotaBytes: 100, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 10, 10, 1, 2, 3, 4, time.UTC)
	section := func(v any) any { return map[string]any{"value": v, "duration_ns": 1, "error": nil} }
	raw, err := json.Marshal(map[string]any{"type": "response", "request_id": "storage-association-only", "ok": true, "data": map[string]any{"schema_version": "snapshot.xui/v1", "system": section(map[string]any{}), "xray": section(map[string]any{}), "running_config": section(nil), "traffic": section(map[string]any{"node_id": "a", "source": "persisted_node_counters", "node": nil, "clients": []any{}, "inbounds": []any{}, "outbounds": []any{}}), "certificates": section([]any{}), "runtime_confirmation": section(map[string]any{"node_id": "a", "revision_id": "fixture", "core_type": "xray", "core_version": "fixture", "core_boot_id": "fixture", "observed_at": at, "confirmed": true, "reason": "", "limits": map[string]any{"node_usage_mode": "sum_in_out", "node_quota_bytes": 100, "node_cycle_usage": 0, "client_eligibilities": []any{map[string]any{"client_id": "other", "eligible": false, "reason": "disabled", "expires_at": nil}, map[string]any{"client_id": "exact", "eligible": true, "reason": "", "expires_at": nil}}, "decisions": []any{map[string]any{"scope": map[string]any{"type": "node", "id": "a"}, "allowed": true, "reason": ""}}}})}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ss.NewRepository(db, tx).UpsertObservation(ctx, telemetry.SavedNodeObservation{NodeID: "a", ReceivedAt: at.Add(time.Second), Raw: raw}); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("PRAGMA query_only=ON"); err != nil {
		t.Fatal(err)
	}
	got, err := c.Services.ClientObservationReader.GetClientObservation(ctx, "exact")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Nodes) != 2 || got.Nodes[0].BindingEnabled || got.Nodes[0].Comparison != "same" || got.Nodes[0].Value == nil || !got.Nodes[0].Value.Eligible || got.Nodes[1].Value != nil || *got.Nodes[1].UnknownReason != "observation_missing" || !got.Nodes[0].ObservedAt.Equal(at) {
		t.Fatalf("wrong observation: %+v", got)
	}
	for _, id := range []string{"empty", "no-policy"} {
		v, e := c.Services.ClientObservationReader.GetClientObservation(ctx, id)
		if e != nil || v.Nodes == nil || len(v.Nodes) != 0 || v.CenterB.Value != nil || *v.CenterB.UnknownReason != "client_policy_missing" {
			t.Fatal(v, e)
		}
	}
	router := httpapi.BuildRouter(c.Services)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/clients/exact/observation", nil))
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/clients/missing/observation", nil))
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
	if _, err = db.Exec("PRAGMA query_only=OFF"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{[]byte(`{"type":"response","ok":true}`), []byte(strings.ReplaceAll(string(raw), `"node_id":"a"`, `"node_id":"wrong"`))} {
		if _, err = db.Exec("UPDATE node_observations SET raw=? WHERE node_id='a'", bad); err != nil {
			t.Fatal(err)
		}
		v, e := c.Services.ClientObservationReader.GetClientObservation(ctx, "exact")
		if e == nil || !reflect.DeepEqual(v, traffic.ClientObservation{}) {
			t.Fatal("corrupt/wrong target became success", v, e)
		}
	}
	if _, err = db.Exec("UPDATE node_observations SET raw=? WHERE node_id='a'", raw); err != nil {
		t.Fatal(err)
	}
	restored, e := c.Services.ClientObservationReader.GetClientObservation(ctx, "exact")
	if e != nil || restored.Nodes[0].Comparison != "same" {
		t.Fatal(restored, e)
	}
	before := got
	db.Close()
	zero, e := c.Services.ClientObservationReader.GetClientObservation(ctx, "exact")
	if e == nil || !reflect.DeepEqual(zero, traffic.ClientObservation{}) {
		t.Fatal("failure became partial success", before, zero, e)
	}
}
