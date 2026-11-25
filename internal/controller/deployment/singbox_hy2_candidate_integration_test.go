package deployment_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	controllerclients "github.com/wcyws/xui/internal/controller/clients"
	controllercredentials "github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	controllernodes "github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storenodes "github.com/wcyws/xui/internal/controller/store/nodes"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/quota"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// Test the real persisted-revision producer. The optional proof directory
// retains the exact wire and independently seeded Node databases for the
// existing xnode/Agent entry in an isolated official-core fixture.
func TestSingBoxHY2MatchedBundleFromPersistedRevision(t *testing.T) {
	const (
		nodeID      = "w2299-birch-node"
		inID        = "in-birch"
		outID       = "out-birch"
		allowedID   = "w2299-cedar"
		deniedID    = "w2299-willow"
		disabledID  = "w2299-ash"
		allowedName = "stat-w2299-cedar"
		deniedName  = "stat-w2299-willow"
		allowedAuth = "Birch-2299-Ab"
		deniedAuth  = "birch-2299-ab"
		certPath    = "/srv/w2299/leaf.crt"
		keyPath     = "/srv/w2299/leaf.key"
	)
	ctx := context.Background()
	proofDir := os.Getenv("XUI_HY2_CANDIDATE_PROOF_DIR")
	dir := t.TempDir()
	ports := struct {
		Inbound    int `json:"inbound"`
		Management int `json:"management"`
	}{48293, 48294}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	if proofDir != "" {
		dir = proofDir
		raw, err := os.ReadFile(filepath.Join(dir, "ports.json"))
		must(err)
		must(json.Unmarshal(raw, &ports))
	}
	keep := func(name string, raw []byte) {
		t.Helper()
		if proofDir != "" {
			must(os.WriteFile(filepath.Join(dir, name), raw, 0600))
		}
	}
	keepJSON := func(name string, value any) {
		t.Helper()
		raw, err := json.Marshal(value)
		must(err)
		keep(name, raw)
	}
	cfg := app.ControllerConfig{DatabasePath: filepath.Join(dir, "controller.db"), DatabaseBusyTimeout: time.Second}
	db, err := app.OpenControllerDB(ctx, cfg)
	must(err)
	defer func() { _ = db.Close() }()
	_, err = app.RunControllerMigrations(ctx, db)
	must(err)
	tx := storecore.NewTransactor(db)
	_, err = storecredentials.NewRepository(db, tx).Create(ctx, controllercredentials.SSHCredential{
		ID: "w2299-credential", Name: "synthetic-w2299", Kind: controllercredentials.CredentialKindPassword,
		Username: "root", EncryptedSecret: []byte("synthetic-unused-ciphertext"),
	})
	must(err)
	_, err = storenodes.NewRepository(db, tx).Create(ctx, controllernodes.Node{
		ID: nodeID, Alias: "Birch candidate", Host: "127.0.0.1", SSHPort: 22, CredentialID: "w2299-credential",
	})
	must(err)
	clients := storeclients.NewRepository(db, tx)
	for _, c := range []struct {
		id, name, uuid, auth string
		enabled              bool
	}{
		{allowedID, allowedName, "3b251137-dcc7-4321-924a-5b7c344089c1", allowedAuth, true},
		{deniedID, deniedName, "7bbd8916-6b24-4fb9-99e1-5d30c2f31316", deniedAuth, true},
		{disabledID, "stat-w2299-ash", "faeeb0da-3c33-4937-b7a2-7c6fa4c4c7ae", "w2299-disabled", false},
	} {
		_, err := clients.Create(ctx, controllerclients.GlobalClient{
			ID: c.id, Name: c.id, Email: c.id + "@example.test", VLESSUUID: c.uuid,
			HY2Auth: c.auth, XrayUserStatIdentity: c.name,
		})
		must(err)
		_, err = clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{
			NodeID: nodeID, ClientID: c.id, InboundIDs: []string{inID}, Enabled: c.enabled,
		})
		must(err)
	}
	drafts := storedrafts.NewRepository(db, tx)
	inbounds := []controllerdrafts.InboundConfig{{
		ID: inID, Tag: "birch-quic", Protocol: ir.ProtocolHysteria2, Listen: "127.0.0.1", Port: ports.Inbound,
		DefaultOutboundID: outID, ProtocolConfig: json.RawMessage(`{"version":2}`),
		Transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2}},
		Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{
			Certificates: []security.TLSCertificate{{CertificateFile: certPath, KeyFile: keyPath}},
		}},
	}}
	outbounds := []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{
		ID: outID, Tag: "birch-direct", Protocol: ir.ProtocolFreedom,
	}}}
	apiAddress := fmt.Sprintf("127.0.0.1:%d", ports.Management)
	coreMeta := controllerdrafts.CoreMetadata{CoreType: compiler.SingBoxCoreType, TargetVersion: compiler.SingBoxTargetVersion, APIAddress: apiAddress}
	saved, err := controllerdrafts.NewPatchService(drafts).PatchDraft(ctx, nodeID, controllerdrafts.Patch{
		Inbounds: &inbounds, Outbounds: &outbounds, Core: &coreMeta,
	})
	must(err)
	// Read the committed inputs again, using the same production database.
	must(db.Close())
	db, err = app.OpenControllerDB(ctx, cfg)
	must(err)
	tx = storecore.NewTransactor(db)
	clients = storeclients.NewRepository(db, tx)
	drafts = storedrafts.NewRepository(db, tx)
	read, err := drafts.GetOrCreate(ctx, nodeID)
	must(err)
	if !reflect.DeepEqual(saved, read) || read.LastAppliedRevision != "" {
		t.Fatal("saved Draft did not round trip, or became applied")
	}
	frozen, err := controllerdrafts.NewPreviewService(tx, drafts, clients).CompileFrozen(ctx, nodeID)
	must(err)
	created, err := controllerdrafts.NewRevisionService(drafts).CreateRevision(ctx, frozen)
	must(err)
	revision, err := drafts.GetRevision(ctx, created.RevisionID)
	must(err)
	compiled := revision.Frozen.Compiled
	if revision.RevisionID == "" || !bytes.Equal(frozen.Compiled.JSON, compiled.JSON) ||
		!reflect.DeepEqual(compiled.ClientIdentities, []compiler.ClientIdentity{
			{ClientID: allowedID, CoreEmail: allowedName}, {ClientID: deniedID, CoreEmail: deniedName},
		}) || !reflect.DeepEqual(compiled.InboundBindings, []compiler.InboundBinding{{
		InboundID: inID, Tag: "birch-quic", Protocol: "hysteria2", ClientIDs: []string{allowedID, deniedID},
	}}) {
		t.Fatal("persisted revision lost the compiled native protocol or stable enabled members")
	}
	expected := fmt.Sprintf(`{"inbounds":[{"type":"hysteria2","tag":"birch-quic","listen":"127.0.0.1","listen_port":%d,"udp_timeout":"60s","tls":{"enabled":true,"certificate_path":%q,"key_path":%q},"users":[{"name":%q,"password":%q},{"name":%q,"password":%q}]}],"outbounds":[{"type":"direct","tag":"birch-direct"}],"route":{"final":"birch-direct"},"experimental":{"clash_api":{"external_controller":%q}}}`,
		ports.Inbound, certPath, keyPath, allowedName, allowedAuth, deniedName, deniedAuth, apiAddress)
	var want, got any
	must(json.Unmarshal([]byte(expected), &want))
	must(json.Unmarshal(compiled.JSON, &got))
	if !reflect.DeepEqual(want, got) {
		t.Fatal("ordinary compiled HY2 differs from the saved native shape")
	}
	keep("native.json", compiled.JSON)
	keepJSON("revision.json", revision)
	keepJSON("saved.json", read)
	quotaRepo := storetraffic.NewRepository(db)
	ledgerRepo := storetraffic.NewContributionRepository(db)
	now := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	_, err = quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 700, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	for _, q := range []controllertraffic.GlobalClientPolicy{
		{ClientID: allowedID, QuotaBytes: 111, Enabled: true},
		{ClientID: deniedID, QuotaBytes: 83, Enabled: true},
	} {
		_, err := quotaRepo.PutClientPolicy(ctx, q)
		must(err)
	}
	for _, n := range []struct {
		node     string
		up, down int64
	}{
		{nodeID, 17, 12}, {"w2299-other-source", 31, 23},
	} {
		_, err := ledgerRepo.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{
			NodeID: n.node, Source: "persisted_node_counters",
			Clients: []trafficcontract.DirectionalTrafficObservation{
				{ScopeID: allowedID, UplinkTotal: 5, DownlinkTotal: 3, UpdatedAt: now},
				{ScopeID: deniedID, UplinkTotal: n.up, DownlinkTotal: n.down, UpdatedAt: now},
			},
		})
		must(err)
	}
	ledger, err := ledgerRepo.GetClientLedger(ctx, deniedID)
	must(err)
	if ledger.Usage == nil || ledger.Usage.CycleUplink != 48 || ledger.Usage.CycleDownlink != 35 || len(ledger.Watermarks) != 2 {
		t.Fatal("B quota must be reached by two actual contribution sources")
	}
	eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, ledgerRepo)
	allowed, err := eligibility.GetClientEligibility(ctx, allowedID, now)
	must(err)
	denied, err := eligibility.GetClientEligibility(ctx, deniedID, now)
	must(err)
	if !allowed.Eligible || denied.Eligible || denied.Reason != controllertraffic.ClientEligibilityReasonQuotaExhausted {
		t.Fatal("unexpected real center B decisions")
	}
	keepJSON("seed-eligibility.json", []controllertraffic.ClientEligibility{allowed, denied})
	keepJSON("denied-ledger.json", ledger)
	nodeQuota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
	must(err)
	keepJSON("seed-quota.json", nodeQuota)

	built, err := deployment.BuildMatchedPolicyBundle(ctx, revision, nodeQuota, eligibility, now)
	must(err)
	wire, err := json.Marshal(built)
	must(err)
	var received bundle.Bundle
	must(json.Unmarshal(wire, &received))
	manifest := received.Manifest()
	if manifest.NodeID != nodeID || manifest.RevisionID != revision.RevisionID || manifest.CoreType != compiler.SingBoxCoreType ||
		manifest.CoreVersion != compiler.SingBoxTargetVersion || !jsonBytesEqual(t, received.CoreConfig(), compiled.JSON) {
		t.Fatal("matched wire is not the same persisted revision and native Core config")
	}
	var fields map[string]json.RawMessage
	must(json.Unmarshal(received.TrafficPolicy(), &fields))
	if len(fields) != 7 || string(fields["node_quota_bytes"]) != "700" ||
		string(fields["node_usage_mode"]) != `"sum_in_out"` {
		t.Fatal("ordinary matched Bundle must retain the original seven fields and A seed")
	}
	var members []trafficpolicy.InboundMembership
	must(json.Unmarshal(fields["inbound_memberships"], &members))
	if !reflect.DeepEqual(members, []trafficpolicy.InboundMembership{{InboundID: inID, Protocol: "hysteria2", ClientIDs: []string{allowedID, deniedID}}}) {
		t.Fatal("native HY2 and both stable members, including the B denial, must be carried")
	}
	var decisions []trafficpolicy.ClientEligibility
	must(json.Unmarshal(fields["client_eligibilities"], &decisions))
	if !reflect.DeepEqual(decisions, []trafficpolicy.ClientEligibility{{ClientID: allowedID, Eligible: true}, {ClientID: deniedID, Reason: "quota_exhausted"}}) {
		t.Fatal("matched policy did not retain actual B seed decisions")
	}
	var legacy trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(received.TrafficPolicy(), &legacy); err == nil {
		t.Fatal("the generic historical decoder unexpectedly accepted native HY2")
	}
	// Negative discriminator regressions only: the actual transmitted Bundle
	// remains the unchanged persisted sing-box revision above.
	for _, coreType := range []string{"", "xray"} {
		unscoped := compiled
		unscoped.CoreType = coreType
		if p, err := controllertraffic.BuildTrafficPolicy(ctx, nodeQuota, unscoped, eligibility, now); err == nil ||
			!strings.Contains(err.Error(), "inbound_memberships[0].protocol is invalid") ||
			!reflect.DeepEqual(p, trafficpolicy.TrafficPolicyDocument{}) {
			t.Fatal("native HY2 must not be accepted for an unscoped or Xray compiled source")
		}
	}
	keep("bundle.json", wire)
	keep("matched-policy.json", received.TrafficPolicy())

	// Prepare isolated old collection/ledger state and independent A/B receipts
	// using the real repositories. These are not writes by candidate checking.
	for _, caseName := range []string{"seed", "override", "parent"} {
		nodeDB, err := statecore.OpenStateDB(filepath.Join(dir, caseName+".db"))
		must(err)
		_, err = statecore.MigrateStateDB(nodeDB)
		must(err)
		meta := statecore.NewMetaRepository(nodeDB)
		must(meta.SetMeta(statecore.NodeIDMetaKey, nodeID))
		policyRepo := statepolicy.NewRepository(nodeDB)
		store := statepolicy.NewEligibilityStore(meta, policyRepo)
		collection, err := controllertraffic.BuildCollectionPolicy(nodeQuota, compiled)
		must(err)
		must(policyRepo.ReplaceCurrentTrafficPolicy(ctx, collection))
		counter := counters.NewCounterRepo(nodeDB)
		_, err = counter.AddDelta(counters.TrafficScope{Type: "node", ID: nodeID}, counters.TrafficDelta{Uplink: 800, Downlink: 900}, 73, 512, 640, "synthetic-previous-boot")
		must(err)
		// Keep a stable member's existing counter even when its eligibility changes.
		_, err = counter.AddDelta(counters.TrafficScope{Type: "client", ID: deniedID}, counters.TrafficDelta{Uplink: 48, Downlink: 35}, 83, 48, 35, "synthetic-previous-boot")
		must(err)
		if caseName != "seed" {
			// An independent newer B receipt overrides the rejected seed;
			// the other received-eligible member is locally expired.
			expiry := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
			for _, e := range []trafficpolicy.ClientEligibility{
				{ClientID: deniedID, Eligible: true},
				{ClientID: allowedID, Eligible: true, ExpiresAt: &expiry},
			} {
				must(store.SaveEligibility(ctx, trafficpolicy.EligibilityRequest{NodeID: nodeID, ReceivedEligibility: trafficpolicy.ReceivedEligibility{
					ClientID: e.ClientID, PolicyID: trafficpolicy.EligibilityContentID(e), Eligible: e.Eligible,
					Reason: e.Reason, ExpiresAt: e.ExpiresAt,
				}}))
			}
			limit := int64(74)
			if caseName == "parent" {
				limit = 73
			}
			mode := trafficpolicy.NodeUsageModeOutboundOnly
			must(store.SaveNodeQuota(ctx, trafficpolicy.NodeQuotaRequest{NodeID: nodeID, ReceivedNodeQuota: trafficpolicy.ReceivedNodeQuota{
				PolicyID: trafficpolicy.NodeQuotaContentID(limit, mode), NodeQuotaBytes: limit, NodeUsageMode: mode,
			}}))
		}
		// Verify the real full-policy reader, receipt resolver and F01 against
		// this exact wire and migrated counter before the Node fixture uses it.
		p, err := trafficpolicy.DecodeSingBoxMatchedPolicy(received.TrafficPolicy())
		must(err)
		effective, err := store.ResolveEligibility(ctx, p)
		must(err)
		plan, err := quota.EvaluateAllPolicies(ctx, nodeID, candidatePolicyValue{effective}, counter, now)
		must(err)
		wantLimit, wantMode := int64(700), trafficpolicy.NodeUsageModeSumInOut
		wantNode := quota.Decision{Allowed: true}
		wantInbound := wantNode
		wantFirst, wantSecond := wantNode, quota.Decision{Reason: "quota_exhausted"}
		if caseName != "seed" {
			wantLimit, wantMode = 74, trafficpolicy.NodeUsageModeOutboundOnly
			wantFirst, wantSecond = quota.Decision{Reason: "expired"}, wantNode
		}
		if caseName == "parent" {
			wantLimit, wantNode = 73, quota.Decision{Reason: "node_quota"}
			wantInbound = quota.Decision{Reason: "parent_disabled"}
			wantFirst, wantSecond = wantInbound, wantInbound
		}
		if *effective.NodeQuotaBytes != wantLimit || effective.NodeUsageMode != wantMode ||
			plan.NodeID != nodeID || plan.Node != wantNode || len(plan.Inbounds) != 1 {
			t.Fatalf("%s: actual resolved A or F01 parent differs", caseName)
		}
		in := plan.Inbounds[0]
		if in.InboundID != inID || in.Protocol != "hysteria2" || in.XrayTag != "birch-quic" ||
			in.Decision != wantInbound || !reflect.DeepEqual(in.Members, []quota.MemberPlan{
			{ClientID: allowedID, XrayUserStatIdentity: allowedName, Decision: wantFirst},
			{ClientID: deniedID, XrayUserStatIdentity: deniedName, Decision: wantSecond},
		}) {
			t.Fatalf("%s: actual F01 member eligibility differs", caseName)
		}
		keepJSON(caseName+"-plan.json", plan)
		must(nodeDB.Close())
	}
	t.Log("persisted ordinary native HY2 producer, actual B contribution/seed, exact original wire, and synthetic independent Node receipts")
}

type candidatePolicyValue struct {
	policy trafficpolicy.TrafficPolicyDocument
}

func (r candidatePolicyValue) CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error) {
	return r.policy, nil
}

// Bundle JSON embeds and compacts the native JSON; compare the same content
// without requiring gratuitous whitespace preservation in the outer JSON.
func jsonBytesEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y bytes.Buffer
	if err := json.Compact(&x, a); err != nil {
		t.Fatal(err)
	}
	if err := json.Compact(&y, b); err != nil {
		t.Fatal(err)
	}
	return bytes.Equal(x.Bytes(), y.Bytes())
}
