package relay_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/relay"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storerelay "github.com/wcyws/xui/internal/controller/store/relay"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/deploy/xrayconfig"
	"github.com/wcyws/xui/internal/node/events"
	"github.com/wcyws/xui/internal/node/quota"
	nodestate "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	nodepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

type relayFixture struct {
	db      *sql.DB
	tx      *storecore.Transactor
	docs    *storedrafts.Repository
	clients *storeclients.Repository
	links   *storerelay.Repository
	service *relay.Service
	preview *drafts.PreviewService
}

func newRelayFixture(t *testing.T) relayFixture {
	t.Helper()
	ctx := context.Background()
	db, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(t.TempDir(), "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if _, err = app.RunControllerMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx := storecore.NewTransactor(db)
	docs := storedrafts.NewRepository(db, tx)
	cl := storeclients.NewRepository(db, tx)
	links := storerelay.NewRepository(db, tx)
	for n, id := range []string{"source", "landing"} {
		if _, err = storecredentials.NewRepository(db, tx).Create(ctx, credentials.SSHCredential{ID: id + "-credential", Name: id, Kind: credentials.CredentialKindPassword, Username: "root", EncryptedSecret: []byte("fixture-opaque-ciphertext")}); err != nil {
			t.Fatal(err)
		}
		if _, err = storenodes.NewRepository(db, tx).Create(ctx, nodes.Node{ID: id, Alias: id, Host: "127.0.0.1", SSHPort: 22, CredentialID: id + "-credential"}); err != nil {
			t.Fatal(err)
		}
		if _, err = docs.GetOrCreate(ctx, id); err != nil {
			t.Fatal(err)
		}
		document := drafts.EmptyDocument()
		document.Core = drafts.CoreMetadata{CoreType: "xray", TargetVersion: "26.7.28", APIAddress: []string{"127.0.0.1:32401", "127.0.0.1:32402"}[n]}
		document.Outbounds = []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "direct", Tag: "direct", Protocol: ir.ProtocolFreedom}}}
		if id == "source" {
			document.Inbounds = []drafts.InboundConfig{{ID: "ordinary-entry", Tag: "ordinary-entry", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: 32403, DefaultOutboundID: "direct", ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}}
		}
		if _, err = docs.Save(ctx, drafts.Draft{NodeID: id, Version: 7, Document: document}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = cl.Create(ctx, clients.GlobalClient{ID: "ordinary-client", Name: "ordinary", Email: "display@example.test", VLESSUUID: "11111111-2222-4333-8444-555555555555", HY2Auth: "ordinary-hy2", XrayUserStatIdentity: "ordinary-stats@example.test"}); err != nil {
		t.Fatal(err)
	}
	if _, err = cl.UpsertBinding(ctx, clients.NodeClientBinding{NodeID: "source", ClientID: "ordinary-client", InboundIDs: []string{"ordinary-entry"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	service := relay.NewService(tx, links, docs, cl)
	return relayFixture{db, tx, docs, cl, links, service, drafts.NewPreviewService(tx, docs, cl, service)}
}
func relayInput() relay.CreateInput {
	return relay.CreateInput{SourceNodeID: "source", LandingNodeID: "landing", SourceInboundIDs: []string{"ordinary-entry"}, Mode: relay.Mode, Connection: relay.Connection{LandingAddress: "landing.example.test", LandingListen: "0.0.0.0", LandingPort: 32404, RealityTarget: "www.example.com:443", ServerName: "www.example.com", Fingerprint: "chrome"}}
}
func (f relayFixture) document(t *testing.T, id string) drafts.Draft {
	t.Helper()
	var d drafts.Draft
	err := f.tx.WithTx(context.Background(), func(tx *sql.Tx) error { var err error; d, err = f.docs.GetTx(context.Background(), tx, id); return err })
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRelaySavedProvenanceStrictPolicyAndExactMaintenance(t *testing.T) {
	f := newRelayFixture(t)
	ctx := context.Background()
	beforeS, beforeL := f.document(t, "source"), f.document(t, "landing")
	if _, err := f.db.Exec(`CREATE TRIGGER reject_relay AFTER INSERT ON relay_links BEGIN SELECT RAISE(ABORT,'relay write rejected'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.CreateRelayLink(ctx, relayInput()); err == nil {
		t.Fatal("real SQL failure accepted")
	}
	if !reflect.DeepEqual(beforeS, f.document(t, "source")) || !reflect.DeepEqual(beforeL, f.document(t, "landing")) {
		t.Fatal("failed transaction left a partial Draft")
	}
	if _, err := f.db.Exec(`DROP TRIGGER reject_relay`); err != nil {
		t.Fatal(err)
	}
	result, err := f.service.CreateRelayLink(ctx, relayInput())
	if err != nil {
		t.Fatal(err)
	}
	source, err := f.preview.CompileFrozen(ctx, "source")
	if err != nil {
		t.Fatal(err)
	}
	landing, err := f.preview.CompileFrozen(ctx, "landing")
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Compiled.ClientIdentities) != 1 || len(source.Compiled.RelayOutbounds) != 1 || len(landing.Compiled.ClientIdentities) != 0 || len(landing.Compiled.ServiceIdentities) != 1 || len(landing.Compiled.InboundBindings[0].ServiceIDs) != 1 {
		t.Fatal("ordinary and service maps were not separated")
	}
	if len(landing.Clients) != 0 || len(landing.Bindings) != 0 {
		t.Fatal("service became an ordinary Client or Binding")
	}
	if _, err := drafts.NewValidationService(f.tx, f.docs, f.clients, f.service).ValidateDraft(ctx, "landing"); err != nil {
		t.Fatal(err)
	}
	// Safe Relay DTOs never return the private authentication or REALITY key.
	stored, err := f.links.Get(ctx, result.Link.ID)
	if err != nil {
		t.Fatal(err)
	}
	var private struct {
		Credential struct {
			VLESSUUID string `json:"vless_uuid"`
		} `json:"credential"`
		RealityPair security.KeyPair `json:"reality_pair"`
	}
	if err := json.Unmarshal(stored.Payload, &private); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(result)
	if strings.Contains(string(raw), private.Credential.VLESSUUID) || strings.Contains(string(raw), private.RealityPair.PrivateKey) {
		t.Fatal("private relay material escaped safe DTO")
	}
	repository := storetraffic.NewRepository(f.db)
	if _, err := repository.PutClientPolicy(ctx, traffic.GlobalClientPolicy{ClientID: "ordinary-client", QuotaBytes: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	eligibility := traffic.NewClientEligibilityService(repository, storetraffic.NewContributionRepository(f.db))
	packageServiceSets := map[string][]events.PackageServiceMember{}
	for _, frozen := range []drafts.FrozenCompilation{source, landing} {
		p, err := traffic.BuildTrafficPolicy(ctx, traffic.NodeQuotaPolicy{NodeID: frozen.Draft.NodeID, QuotaBytes: 1000000, Mode: trafficpolicy.NodeUsageModeSumInOut}, frozen.Compiled, eligibility, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		wire, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		packageSource := deploy.CurrentBundleConfig{NodeID: frozen.Draft.NodeID, CompleteConfig: frozen.Compiled.JSON, TrafficPolicyJSON: wire}
		packageServices, err := events.PackageServices(packageSource)
		if err != nil {
			t.Fatal(err)
		}
		ordinaryMembers, err := events.PackageMembers(packageSource)
		if err != nil {
			t.Fatal(err)
		}
		if len(packageServices) != 1 || len(ordinaryMembers) != len(frozen.Compiled.ClientIdentities) {
			t.Fatal("complete package conflated ordinary and service associations")
		}
		if err := f.service.VerifyPackageServices(ctx, frozen.Draft.NodeID, packageServices); err != nil {
			t.Fatal(err)
		}
		packageServiceSets[frozen.Draft.NodeID] = packageServices
		var root map[string]json.RawMessage
		if err := json.Unmarshal(wire, &root); err != nil {
			t.Fatal(err)
		}
		if len(root) != 9 {
			t.Fatalf("Relay full policy fields = %d", len(root))
		}
		checkRelayWireRejections(t, frozen.Draft.NodeID, wire)
		for _, broken := range [][]byte{[]byte(strings.Replace(string(wire), `"service_identities":`, `"unknown_service":`, 1)), []byte(strings.Replace(string(wire), `"relay_outbounds":`, `"relay_outbounds":null,"duplicate":`, 1))} {
			var v trafficpolicy.TrafficPolicyDocument
			if json.Unmarshal(broken, &v) == nil {
				t.Fatal("noncanonical Relay shape accepted")
			}
		}
		db, err := nodestate.OpenStateDB(filepath.Join(t.TempDir(), "node.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		if _, err := nodestate.MigrateStateDB(db); err != nil {
			t.Fatal(err)
		}
		current := nodepolicy.NewRepository(db)
		if _, err := deploy.ApplyPolicyDocument(ctx, wire, current); err != nil {
			t.Fatal(err)
		}
		counter := counters.NewCounterRepo(db)
		if _, err := counter.AddDelta(counters.TrafficScope{Type: "node", ID: frozen.Draft.NodeID}, counters.TrafficDelta{}, 0, 0, 0, "fixture-boot"); err != nil {
			t.Fatal(err)
		}
		plan, err := quota.EvaluateAllPolicies(ctx, frozen.Draft.NodeID, current, counter, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		member := plan.Inbounds[0].Members[0]
		if frozen.Draft.NodeID == "source" && (member.Decision.Allowed || member.ServiceID != "") {
			t.Fatal("ordinary B0 was bypassed")
		}
		if frozen.Draft.NodeID == "landing" && (!member.Decision.Allowed || member.ClientID != "" || member.ServiceID == "") {
			t.Fatal("service was assigned ordinary B")
		}
		effective, err := xrayconfig.PrepareEffectiveConfig(frozen.Compiled.JSON, plan)
		if err != nil {
			t.Fatal(err)
		}
		if frozen.Draft.NodeID == "landing" && !strings.Contains(string(effective), private.Credential.VLESSUUID) {
			t.Fatal("allowed internal member missing")
		}
		zero := int64(0)
		p.NodeQuotaBytes = &zero
		if err := current.ReplaceCurrentTrafficPolicy(ctx, p); err != nil {
			t.Fatal(err)
		}
		denied, err := quota.EvaluateAllPolicies(ctx, frozen.Draft.NodeID, current, counter, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		effective, err = xrayconfig.PrepareEffectiveConfig(frozen.Compiled.JSON, denied)
		if err != nil {
			t.Fatal(err)
		}
		if denied.Inbounds[0].Members[0].Decision.Allowed || (frozen.Draft.NodeID == "landing" && strings.Contains(string(effective), private.Credential.VLESSUUID)) {
			t.Fatal("A0 failed to restrict the internal member")
		}
	}
	// A prior raw rule that intercepts the selected entry must fail even when a
	// correct later rule remains present.
	modified := f.document(t, "source")
	var config map[string]any
	if err := json.Unmarshal(source.Compiled.JSON, &config); err != nil {
		t.Fatal(err)
	}
	rules := config["routing"].(map[string]any)["rules"].([]any)
	rules = append(rules[:1], append([]any{map[string]any{"type": "field", "outboundTag": "direct"}}, rules[1:]...)...)
	patch, _ := json.Marshal(map[string]any{"routing": map[string]any{"rules": rules}})
	modified.Document.RawPatch = drafts.RawPatch{Present: true, Value: patch}
	modified.Version++
	if _, err := f.docs.Save(ctx, modified); err != nil {
		t.Fatal(err)
	}
	if compiled, err := f.preview.CompilePreview(ctx, "source"); err == nil || len(compiled.JSON) != 0 {
		t.Fatal("intercepting raw route accepted")
	}
	modified.Document.RawPatch = drafts.RawPatch{}
	modified.Version++
	if _, err := f.docs.Save(ctx, modified); err != nil {
		t.Fatal(err)
	}
	port := 32405
	updated, err := f.service.UpdateRelayLink(ctx, result.Link.ID, relay.UpdateInput{LandingPort: &port})
	if err != nil {
		t.Fatal(err)
	}
	reread, err := f.links.Get(ctx, result.Link.ID)
	if err != nil {
		t.Fatal(err)
	}
	var after map[string]json.RawMessage
	var before map[string]json.RawMessage
	json.Unmarshal(reread.Payload, &after)
	json.Unmarshal(stored.Payload, &before)
	for _, key := range []string{"service_id", "stat_identity", "credential", "reality_pair", "short_id", "source_outbound_id", "landing_inbound_id", "landing_outbound_id"} {
		if string(after[key]) != string(before[key]) {
			t.Fatal("update rebuilt stable internal state")
		}
	}
	for nodeID, members := range packageServiceSets {
		if err := f.service.VerifyPackageServices(ctx, nodeID, members); err == nil {
			t.Fatal("old package revived an incompatible relay version")
		}
	}
	if updated.Link.Version != 2 {
		t.Fatal("link version did not advance")
	}
	if _, err := f.service.DeleteRelayLink(ctx, result.Link.ID); err == nil {
		t.Fatal("Delete silently detached a live source route")
	}
	detached := f.document(t, "source")
	detached.Document.Inbounds[0].DefaultOutboundID = "direct"
	detached.Version++
	if _, err := f.docs.Save(ctx, detached); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.DeleteRelayLink(ctx, result.Link.ID); err != nil {
		t.Fatal(err)
	}
	for nodeID, members := range packageServiceSets {
		if err := f.service.VerifyPackageServices(ctx, nodeID, members); err == nil {
			t.Fatal("old package revived a deleted relay")
		}
	}
	if len(f.document(t, "source").Document.Outbounds) != 1 || len(f.document(t, "landing").Document.Inbounds) != 0 {
		t.Fatal("exact owned deletion failed")
	}
	var ordinaryCount int
	if err := f.db.QueryRow(`SELECT COUNT(*) FROM clients`).Scan(&ordinaryCount); err != nil {
		t.Fatal(err)
	}
	if ordinaryCount != 1 {
		t.Fatal("ordinary identity changed")
	}
	if _, err := f.preview.CompilePreview(ctx, "source"); err != nil {
		t.Fatal(err)
	}
}

// Start with actual same-DB compiler output, then exercise the public decoder
// used by Bundle installation. A malformed service extension must never become
// an ordinary four/seven-field policy or acquire ordinary B membership.
func checkRelayWireRejections(t *testing.T, role string, wire []byte) {
	t.Helper()
	var valid trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(wire, &valid); err != nil {
		t.Fatal(err)
	}
	if err := valid.ValidateFull(); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(map[string]any){
		"missing-service-map":  func(v map[string]any) { delete(v, "service_identities") },
		"missing-outbound-map": func(v map[string]any) { delete(v, "relay_outbounds") },
		"null-services":        func(v map[string]any) { v["service_identities"] = nil },
		"null-outbounds":       func(v map[string]any) { v["relay_outbounds"] = nil },
		"missing-full-quota":   func(v map[string]any) { delete(v, "node_quota_bytes") },
		"unknown-field":        func(v map[string]any) { v["service_identity"] = []any{} },
	}
	field := "relay_outbounds"
	if role == "landing" {
		field = "service_identities"
		cases["unpaired-membership"] = func(v map[string]any) {
			v["inbound_memberships"].([]any)[0].(map[string]any)["service_ids"] = []any{"unknown"}
		}
		cases["missing-membership"] = func(v map[string]any) {
			delete(v["inbound_memberships"].([]any)[0].(map[string]any), "service_ids")
		}
	} else {
		cases["ordinary-client-collision"] = func(v map[string]any) {
			v[field].([]any)[0].(map[string]any)["service_id"] = "ordinary-client"
		}
		cases["unknown-outbound"] = func(v map[string]any) {
			v[field].([]any)[0].(map[string]any)["outbound_id"] = "unknown"
		}
	}
	cases["unknown-member-field"] = func(v map[string]any) {
		v[field].([]any)[0].(map[string]any)["credential"] = "not-a-wire-field"
	}
	cases["null-version"] = func(v map[string]any) {
		v[field].([]any)[0].(map[string]any)["version"] = nil
	}
	cases["duplicate-association"] = func(v map[string]any) {
		items := v[field].([]any)
		v[field] = append(items, items[0])
	}
	for name, mutate := range cases {
		t.Run(role+"/"+name, func(t *testing.T) {
			var value map[string]any
			if err := json.Unmarshal(wire, &value); err != nil {
				t.Fatal(err)
			}
			mutate(value)
			broken, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			var decoded trafficpolicy.TrafficPolicyDocument
			if err := json.Unmarshal(broken, &decoded); err == nil {
				t.Fatal("invalid Relay policy accepted by public decoder")
			}
		})
	}
	for name, broken := range map[string]string{
		"duplicate-map":     strings.Replace(string(wire), `"service_identities":`, `"service_identities":[],"service_identities":`, 1),
		"duplicate-version": strings.Replace(string(wire), `"version":`, `"version":1,"version":`, 1),
	} {
		t.Run(role+"/"+name, func(t *testing.T) {
			var decoded trafficpolicy.TrafficPolicyDocument
			if err := json.Unmarshal([]byte(broken), &decoded); err == nil {
				t.Fatal("duplicate Relay wire key accepted")
			}
		})
	}
}
