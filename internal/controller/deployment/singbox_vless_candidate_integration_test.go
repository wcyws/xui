package deployment_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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

// The same saved VLESS members must reach the real matched Bundle for every
// ordinary transport/TLS combination. Retain the original wire and real
// migrated Node fixtures when running the public CLI/Agent candidate proof.
func TestSingBoxVLESSMatchedBundleFromPersistedRevision(t *testing.T) {
	const (
		nodeID      = "w2300-quartz-node"
		inID        = "quartz-in"
		outID       = "quartz-out"
		firstID     = "w2300-opal"
		secondID    = "w2300-sable"
		firstName   = "stat-w2300-opal"
		secondName  = "stat-w2300-sable"
		firstUUID   = "8ecab113-1527-4fd0-a53b-ff54cbe19930"
		secondUUID  = "19a2fd84-e2cc-4f7a-9a32-7f7111370484"
		wsPath      = "/quartz/sheet-2300"
		serviceName = "Quartz.2300"
		certPath    = "/srv/w2300/leaf.crt"
		keyPath     = "/srv/w2300/leaf.key"
	)
	ctx := context.Background()
	proofDir := os.Getenv("XUI_VLESS_CANDIDATE_PROOF_DIR")
	dir := t.TempDir()
	ports := struct {
		Inbound    int `json:"inbound"`
		Management int `json:"management"`
	}{43178, 43177}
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
	_, err = storecredentials.NewRepository(db, tx).Create(ctx, controllercredentials.SSHCredential{ID: "w2300-credential", Name: "synthetic-w2300", Kind: controllercredentials.CredentialKindPassword, Username: "root", EncryptedSecret: []byte("synthetic-unused-ciphertext")})
	must(err)
	_, err = storenodes.NewRepository(db, tx).Create(ctx, controllernodes.Node{ID: nodeID, Alias: "Quartz candidate", Host: "127.0.0.1", SSHPort: 22, CredentialID: "w2300-credential"})
	must(err)
	clients := storeclients.NewRepository(db, tx)
	for _, c := range []struct {
		id, name, uuid string
		enabled        bool
	}{
		{firstID, firstName, firstUUID, true}, {secondID, secondName, secondUUID, true},
		{"w2300-void", "stat-w2300-void", "ac82ebc8-7deb-45b1-bbed-6a71e414cb34", false},
	} {
		_, err := clients.Create(ctx, controllerclients.GlobalClient{ID: c.id, Name: c.id, Email: c.id + "@example.test", VLESSUUID: c.uuid, HY2Auth: "unused-hy2-" + c.id, XrayUserStatIdentity: c.name})
		must(err)
		_, err = clients.UpsertBinding(ctx, controllerclients.NodeClientBinding{NodeID: nodeID, ClientID: c.id, InboundIDs: []string{inID}, Enabled: c.enabled})
		must(err)
	}
	// Real B ledger: the second member reaches precisely 91 bytes from two
	// contribution sources; the first remains below its independently saved B.
	seedAt := time.Now().UTC().Add(-2 * time.Minute)
	quotaRepo := storetraffic.NewRepository(db)
	ledgerRepo := storetraffic.NewContributionRepository(db)
	_, err = quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 1000, Mode: trafficpolicy.NodeUsageModeSumInOut})
	must(err)
	for _, q := range []controllertraffic.GlobalClientPolicy{{ClientID: firstID, QuotaBytes: 140, Enabled: true}, {ClientID: secondID, QuotaBytes: 91, Enabled: true}} {
		_, err := quotaRepo.PutClientPolicy(ctx, q)
		must(err)
	}
	for _, n := range []struct {
		node     string
		up, down int64
	}{{nodeID, 20, 10}, {"w2300-other-source", 35, 26}} {
		_, err := ledgerRepo.IngestClientContributions(ctx, trafficcontract.TrafficContributionSnapshot{NodeID: n.node, Source: "persisted_node_counters", Clients: []trafficcontract.DirectionalTrafficObservation{
			{ScopeID: firstID, UplinkTotal: 8, DownlinkTotal: 4, UpdatedAt: seedAt},
			{ScopeID: secondID, UplinkTotal: n.up, DownlinkTotal: n.down, UpdatedAt: seedAt},
		}})
		must(err)
	}
	ledger, err := ledgerRepo.GetClientLedger(ctx, secondID)
	must(err)
	if ledger.Usage == nil || ledger.Usage.CycleUplink != 55 || ledger.Usage.CycleDownlink != 36 || len(ledger.Watermarks) != 2 {
		t.Fatal("B must reach quota from the two real contributions")
	}
	keepJSON("seed-denied-ledger.json", ledger)

	raw := transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
	ws := transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Path: wsPath}}
	grpc := transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{ServiceName: serviceName}}
	emptyGRPC := transport.Config{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{}}
	none := security.SecurityConfig{Kind: security.KindNone}
	tls := security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{Certificates: []security.TLSCertificate{{CertificateFile: certPath, KeyFile: keyPath}}}}
	apiAddress := fmt.Sprintf("127.0.0.1:%d", ports.Management)
	core := controllerdrafts.CoreMetadata{CoreType: compiler.SingBoxCoreType, TargetVersion: compiler.SingBoxTargetVersion, APIAddress: apiAddress}
	outbounds := []controllerdrafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: outID, Tag: "quartz-direct", Protocol: ir.ProtocolFreedom}}}
	var oldCollection trafficpolicy.TrafficPolicyDocument
	var receipts []trafficpolicy.TrafficPolicyDocument
	for _, c := range []struct {
		name string
		tr   transport.Config
		sec  security.SecurityConfig
	}{
		{"raw-none", raw, none}, {"raw-tls", raw, tls}, {"ws-none", ws, none}, {"ws-tls", ws, tls}, {"grpc-none", grpc, none}, {"grpc-tls", grpc, tls}, {"grpc-empty-tls", emptyGRPC, tls},
	} {
		t.Log(c.name)
		drafts := storedrafts.NewRepository(db, tx)
		inbounds := []controllerdrafts.InboundConfig{{ID: inID, Tag: "quartz-vless", Protocol: ir.ProtocolVLESS, Listen: "127.0.0.1", Port: ports.Inbound, DefaultOutboundID: outID, ProtocolConfig: json.RawMessage(`{"decryption":"none"}`), Transport: c.tr, Security: c.sec}}
		saved, err := controllerdrafts.NewPatchService(drafts).PatchDraft(ctx, nodeID, controllerdrafts.Patch{Inbounds: &inbounds, Outbounds: &outbounds, Core: &core})
		must(err)
		must(db.Close())
		db, err = app.OpenControllerDB(ctx, cfg)
		must(err)
		tx = storecore.NewTransactor(db)
		drafts = storedrafts.NewRepository(db, tx)
		clients = storeclients.NewRepository(db, tx)
		read, err := drafts.GetOrCreate(ctx, nodeID)
		must(err)
		if !reflect.DeepEqual(saved, read) || read.LastAppliedRevision != "" {
			t.Fatal("saved Draft did not round trip or became applied")
		}
		frozen, err := controllerdrafts.NewPreviewService(tx, drafts, clients).CompileFrozen(ctx, nodeID)
		must(err)
		created, err := controllerdrafts.NewRevisionService(drafts).CreateRevision(ctx, frozen)
		must(err)
		revision, err := drafts.GetRevision(ctx, created.RevisionID)
		must(err)
		compiled := revision.Frozen.Compiled
		if revision.RevisionID == "" || !bytes.Equal(frozen.Compiled.JSON, compiled.JSON) || !reflect.DeepEqual(compiled.ClientIdentities, []compiler.ClientIdentity{{ClientID: firstID, CoreEmail: firstName}, {ClientID: secondID, CoreEmail: secondName}}) || !reflect.DeepEqual(compiled.InboundBindings, []compiler.InboundBinding{{InboundID: inID, Tag: "quartz-vless", Protocol: "vless", ClientIDs: []string{firstID, secondID}}}) {
			t.Fatal("persisted revision lost the same compiled bytes or stable enabled members")
		}
		keep(c.name+"-native.json", compiled.JSON)
		keepJSON(c.name+"-saved.json", read)
		keepJSON(c.name+"-revision.json", revision)
		quotaRepo = storetraffic.NewRepository(db)
		ledgerRepo = storetraffic.NewContributionRepository(db)
		eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, ledgerRepo)
		nodeQuota, err := quotaRepo.GetNodeQuota(ctx, nodeID)
		must(err)
		built, err := deployment.BuildMatchedPolicyBundle(ctx, revision, nodeQuota, eligibility, seedAt)
		must(err)
		wire, err := json.Marshal(built)
		must(err)
		var received bundle.Bundle
		must(json.Unmarshal(wire, &received))
		manifest := received.Manifest()
		if manifest.NodeID != nodeID || manifest.RevisionID != revision.RevisionID || manifest.CoreType != compiler.SingBoxCoreType || manifest.CoreVersion != compiler.SingBoxTargetVersion || !jsonBytesEqual(t, received.CoreConfig(), compiled.JSON) {
			t.Fatal("matched wire lost the persisted native revision")
		}
		p, err := trafficpolicy.DecodeSingBoxMatchedPolicy(received.TrafficPolicy())
		must(err)
		if *p.NodeQuotaBytes != 1000 || p.NodeUsageMode != trafficpolicy.NodeUsageModeSumInOut || !reflect.DeepEqual(p.ClientEligibilities, []trafficpolicy.ClientEligibility{{ClientID: firstID, Eligible: true}, {ClientID: secondID, Reason: "quota_exhausted"}}) || !reflect.DeepEqual(p.InboundMemberships, []trafficpolicy.InboundMembership{{InboundID: inID, Protocol: "vless", ClientIDs: []string{firstID, secondID}}}) {
			t.Fatal("actual matched policy lost A/B seed or native stable members")
		}
		receipts = append(receipts, p)
		if c.name == "raw-none" {
			oldCollection, err = controllertraffic.BuildCollectionPolicy(nodeQuota, compiled)
			must(err)
		}
		keep(c.name+"-bundle.json", wire)
		keep(c.name+"-matched-policy.json", received.TrafficPolicy())
	}
	// Produce independent newer B receipts from the real updated central
	// policies/ledger, then save them via the existing Node receipt store. The
	// first was eligible at receipt time but expires before the Node check.
	expiry := seedAt.Add(time.Minute)
	for _, q := range []controllertraffic.GlobalClientPolicy{{ClientID: firstID, QuotaBytes: 140, Enabled: true, ExpiresAt: &expiry}, {ClientID: secondID, QuotaBytes: 120, Enabled: true}} {
		_, err := quotaRepo.PutClientPolicy(ctx, q)
		must(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(quotaRepo, ledgerRepo)
	var newer []trafficpolicy.ReceivedEligibility
	for _, id := range []string{firstID, secondID} {
		e, err := eligibility.GetClientEligibility(ctx, id, seedAt)
		must(err)
		if !e.Eligible {
			t.Fatal("recent receipt must be eligible at its explicit observation time")
		}
		value := trafficpolicy.ClientEligibility{ClientID: id, Eligible: e.Eligible, Reason: string(e.Reason), ExpiresAt: e.ExpiresAt}
		newer = append(newer, trafficpolicy.ReceivedEligibility{ClientID: id, PolicyID: trafficpolicy.EligibilityContentID(value), Eligible: value.Eligible, Reason: value.Reason, ExpiresAt: value.ExpiresAt})
	}
	keepJSON("newer-b-receipts.json", newer)
	for _, scenario := range []string{"seed", "override", "parent"} {
		nodeDB, err := statecore.OpenStateDB(filepath.Join(dir, scenario+".db"))
		must(err)
		_, err = statecore.MigrateStateDB(nodeDB)
		must(err)
		meta := statecore.NewMetaRepository(nodeDB)
		must(meta.SetMeta(statecore.NodeIDMetaKey, nodeID))
		policyRepo := statepolicy.NewRepository(nodeDB)
		must(policyRepo.ReplaceCurrentTrafficPolicy(ctx, oldCollection))
		store := statepolicy.NewEligibilityStore(meta, policyRepo)
		counter := counters.NewCounterRepo(nodeDB)
		_, err = counter.AddDelta(counters.TrafficScope{Type: "node", ID: nodeID}, counters.TrafficDelta{Uplink: 380, Downlink: 510}, 37, 380, 510, "synthetic-prior-boot")
		must(err)
		_, err = counter.AddDelta(counters.TrafficScope{Type: "client", ID: secondID}, counters.TrafficDelta{Uplink: 55, Downlink: 36}, 91, 55, 36, "synthetic-prior-boot")
		must(err)
		if scenario != "seed" {
			for _, e := range newer {
				must(store.SaveEligibility(ctx, trafficpolicy.EligibilityRequest{NodeID: nodeID, ReceivedEligibility: e}))
			}
			limit := int64(38)
			if scenario == "parent" {
				limit = 37
			}
			_, err = quotaRepo.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: limit, Mode: trafficpolicy.NodeUsageModeOutboundOnly})
			must(err)
			q, err := quotaRepo.GetNodeQuota(ctx, nodeID)
			must(err)
			must(store.SaveNodeQuota(ctx, trafficpolicy.NodeQuotaRequest{NodeID: nodeID, ReceivedNodeQuota: trafficpolicy.ReceivedNodeQuota{PolicyID: trafficpolicy.NodeQuotaContentID(q.QuotaBytes, q.Mode), NodeQuotaBytes: q.QuotaBytes, NodeUsageMode: q.Mode}}))
		}
		for _, p := range receipts {
			effective, err := store.ResolveEligibility(ctx, p)
			must(err)
			plan, err := quota.EvaluateAllPolicies(ctx, nodeID, candidatePolicyValue{effective}, counter, seedAt.Add(2*time.Minute))
			must(err)
			wantNode := quota.Decision{Allowed: true}
			wantInbound, wantFirst, wantSecond := wantNode, wantNode, quota.Decision{Reason: "quota_exhausted"}
			if scenario != "seed" {
				wantFirst, wantSecond = quota.Decision{Reason: "expired"}, wantNode
			}
			if scenario == "parent" {
				wantNode = quota.Decision{Reason: "node_quota"}
				wantInbound = quota.Decision{Reason: "parent_disabled"}
				wantFirst, wantSecond = wantInbound, wantInbound
			}
			if plan.Node != wantNode || len(plan.Inbounds) != 1 || plan.Inbounds[0].Protocol != "vless" || plan.Inbounds[0].Decision != wantInbound || !reflect.DeepEqual(plan.Inbounds[0].Members, []quota.MemberPlan{{ClientID: firstID, XrayUserStatIdentity: firstName, Decision: wantFirst}, {ClientID: secondID, XrayUserStatIdentity: secondName, Decision: wantSecond}}) {
				t.Fatalf("%s: actual node counter, latest A/B or local expiry differs", scenario)
			}
			keepJSON(scenario+"-plan.json", plan)
		}
		must(nodeDB.Close())
	}
}
