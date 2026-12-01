package deploy

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
)

func TestSingBoxForwardedCountersPersistIndependently(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node.db")
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	repo := counters.NewCounterRepo(db)
	node := counters.TrafficScope{Type: "node", ID: "node"}
	if _, err := repo.AddDelta(node, counters.TrafficDelta{}, 0, 7, 11, "old-raw"); err != nil {
		t.Fatal(err)
	}
	forwarded := counters.ForwardedTraffic{Inbound: counters.TrafficDelta{Uplink: 13, Downlink: 8}, Outbound: counters.TrafficDelta{Uplink: 9, Downlink: 10}}
	if err := repo.AddForwardedTraffic(node.ID, "client-a", "inbound", "outbound", forwarded, 40); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_node BEFORE UPDATE ON traffic_counters WHEN OLD.scope_type='node' BEGIN SELECT RAISE(ABORT,'fixture'); END`); err != nil {
		t.Fatal(err)
	}
	if err := repo.AddForwardedTraffic(node.ID, "client-a", "inbound", "outbound", forwarded, 40); err == nil {
		t.Fatal("injected Node write failure was ignored")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	repo = counters.NewCounterRepo(reopened)
	for scope, expected := range map[counters.TrafficScope]counters.TrafficDelta{
		node:                               {Uplink: 21, Downlink: 19},
		{Type: "client", ID: "client-a"}:   forwarded.Inbound,
		{Type: "inbound", ID: "inbound"}:   forwarded.Inbound,
		{Type: "outbound", ID: "outbound"}: forwarded.Outbound,
	} {
		got, err := repo.Get(scope)
		if err != nil || got.UplinkTotal != expected.Uplink || got.DownlinkTotal != expected.Downlink {
			t.Fatalf("scope %v got %+v (%v), want %+v", scope, got, err, expected)
		}
		if scope == node && (got.CycleUsage != 40 || got.LastRawUplink != 7 || got.LastRawDownlink != 11 || got.XrayBootID != "old-raw") {
			t.Fatalf("wrong Node cycle or original raw state: %+v", got)
		}
	}
}

func TestSingBoxAccountingCandidateOfficial(t *testing.T) {
	binary := os.Getenv("XUI_ACCOUNTINGRELAY_SING_BOX")
	if binary == "" {
		t.Skip("requires the original official sing-box 1.14.6 binary")
	}
	original := []byte(`{"inbounds":[{"type":"vless","tag":"public-in","listen":"127.0.0.1","listen_port":38413,"users":[{"name":"stable-a","uuid":"86c987d2-2a6d-4f12-98b0-1073d55a214f"}]}],"outbounds":[{"type":"direct","tag":"original-out","inet4_bind_address":"127.0.0.1","domain_resolver":{"server":"local","strategy":"prefer_ipv4"}}],"route":{"final":"original-out"},"dns":{"servers":[{"type":"local","tag":"local"}]},"experimental":{"clash_api":{"external_controller":"127.0.0.1:39869"}}}`)
	policy := trafficpolicy.TrafficPolicyDocument{OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "original-out", XrayTag: "original-out"}}}
	plan := quota.EnforcementPlan{Inbounds: []quota.InboundPlan{{InboundID: "ingress-id", XrayTag: "public-in", Members: []quota.MemberPlan{{ClientID: "global-a", XrayUserStatIdentity: "stable-a"}}}}}
	prepared, err := prepareSingBoxAccountingConfig(original, "127.0.0.1:39756", []byte("independent-test-key"), policy, plan)
	if err != nil {
		t.Fatal(err)
	}
	if prepared.bindIPv4 != "127.0.0.1" || prepared.inboundID != "ingress-id" || len(prepared.members) != 1 || !json.Valid(prepared.file) {
		t.Fatal("effective configuration lost the exact direct bind and stable scope")
	}
	path := filepath.Join(t.TempDir(), "sing.json")
	if err := os.WriteFile(path, prepared.file, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, binary, "check", "-c", path).CombinedOutput(); err != nil {
		t.Fatalf("actual native candidate check: %v\n%s", err, out)
	}
}
