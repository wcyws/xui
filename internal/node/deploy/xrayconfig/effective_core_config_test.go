package xrayconfig

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/quota"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

const officialXray = "/work/xui/.local/pm08-n04-f07-1524/xray"

type samePolicyValue struct {
	value trafficpolicy.TrafficPolicyDocument
}

func (r samePolicyValue) CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error) {
	return r.value, nil
}

func TestPrepareEffectiveConfigFromBuiltPolicyAndPersistedNodeCycle(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	cert, key := testCertificate(t, root)
	const nodeID = "node-a"
	const keepEmail = "keep@example.test"
	const dropEmail = "drop@example.test"
	vlessKeep := map[string]any{"id": "11111111-1111-4111-8111-111111111111", "flow": "", "email": keepEmail, "level": 2}
	vlessDrop := map[string]any{"id": "22222222-2222-4222-8222-222222222222", "flow": "", "email": dropEmail, "level": 3}
	hysteriaKeep := map[string]any{"auth": "keep-auth", "email": keepEmail, "level": 4}
	hysteriaDrop := map[string]any{"auth": "drop-auth", "email": dropEmail, "level": 5}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{
			map[string]any{"tag": "vless-main", "listen": "127.0.0.1", "port": 12001, "protocol": "vless",
				"settings": map[string]any{"decryption": "none", "clients": []any{vlessDrop, vlessKeep}}},
			map[string]any{"tag": "hy-main", "listen": "127.0.0.1", "port": 12002, "protocol": "hysteria",
				"settings": map[string]any{"version": 2, "users": []any{map[string]any{"auth": "legacy-auth", "email": "legacy@example.test"}},
					"clients": []any{hysteriaKeep, hysteriaDrop}},
				"streamSettings": map[string]any{"network": "hysteria", "security": "tls",
					"hysteriaSettings": map[string]any{"version": 2},
					"tlsSettings":      map[string]any{"certificates": []any{map[string]any{"certificateFile": cert, "keyFile": key}}}}},
			map[string]any{"tag": "control", "listen": "127.0.0.1", "port": 12003, "protocol": "dokodemo-door",
				"settings": map[string]any{"address": "127.0.0.1", "port": 12004}},
		},
		"outbounds": []any{map[string]any{"tag": "direct", "protocol": "freedom", "settings": map[string]any{}}},
		"routing":   map[string]any{"domainStrategy": "AsIs", "rules": []any{}},
		"policy":    map[string]any{"levels": map[string]any{"0": map[string]any{"statsUserUplink": true}}},
	}
	original, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	originalCopy := bytes.Clone(original)
	compiled := compiler.CompiledNode{
		NodeID: nodeID, JSON: original,
		ClientIdentities: []compiler.ClientIdentity{
			{ClientID: "keep", CoreEmail: keepEmail}, {ClientID: "drop", CoreEmail: dropEmail},
		},
		InboundBindings: []compiler.InboundBinding{
			{InboundID: "in-vless", Tag: "vless-main", Protocol: "vless", ClientIDs: []string{"drop", "keep"}},
			{InboundID: "in-hy", Tag: "hy-main", Protocol: "hysteria", ClientIDs: []string{"keep", "drop"}},
		},
		OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "out-direct", Tag: "direct", Protocol: "freedom"}},
	}
	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = controllerDB.Close() })
	if _, err := app.RunControllerMigrations(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	policies := storetraffic.NewRepository(controllerDB)
	for _, policy := range []controllertraffic.GlobalClientPolicy{
		{ClientID: "keep", QuotaBytes: 100, Enabled: true},
		{ClientID: "drop", QuotaBytes: 100, Enabled: false},
	} {
		if _, err := policies.PutClientPolicy(ctx, policy); err != nil {
			t.Fatal(err)
		}
	}
	nodeQuota := controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 5, Mode: trafficpolicy.NodeUsageModeSumInOut}
	if _, err := policies.PutNodeQuota(ctx, nodeQuota); err != nil {
		t.Fatal(err)
	}
	nodeQuota, err = policies.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(policies, storetraffic.NewContributionRepository(controllerDB))
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	builtPolicy, err := controllertraffic.BuildTrafficPolicy(ctx, nodeQuota, compiled, eligibility, now)
	if err != nil || builtPolicy.ValidateFull() != nil {
		t.Fatalf("production seven-field policy: %v", err)
	}
	nodeDB, err := statecore.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nodeDB.Close() })
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	counterRepo := counters.NewCounterRepo(nodeDB)
	scope := counters.TrafficScope{Type: "node", ID: nodeID}
	if _, err := counterRepo.AddDelta(scope, counters.TrafficDelta{Uplink: 100, Downlink: 80}, 4, 120, 90, "boot-a"); err != nil {
		t.Fatal(err)
	}
	check := func(wantNodeAllowed bool, wantVless, wantHY []any) {
		t.Helper()
		counter, err := counterRepo.Get(scope)
		if err != nil || counter.CycleUsage == counter.UplinkTotal || counter.CycleUsage == counter.LastRawUplink {
			t.Fatalf("actual persisted cycle counter = %#v, %v", counter, err)
		}
		plan, err := quota.EvaluateAllPolicies(ctx, nodeID, samePolicyValue{builtPolicy}, counterRepo, now)
		if err != nil || plan.Node.Allowed != wantNodeAllowed || len(plan.Inbounds) != 2 {
			t.Fatalf("real F01 plan = %#v, %v", plan, err)
		}
		candidate, err := PrepareEffectiveConfig(original, plan)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(original, originalCopy) {
			t.Fatal("original CoreConfig changed")
		}
		var got map[string]any
		if err := json.Unmarshal(candidate, &got); err != nil {
			t.Fatal(err)
		}
		var expected map[string]any
		if err := json.Unmarshal(original, &expected); err != nil {
			t.Fatal(err)
		}
		expectedInbounds := expected["inbounds"].([]any)
		expectedInbounds[0].(map[string]any)["settings"].(map[string]any)["clients"] = wantVless
		expectedInbounds[1].(map[string]any)["settings"].(map[string]any)["clients"] = wantHY
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("candidate changed requested or unrequested content: %s", candidate)
		}
		path := filepath.Join(root, "candidate.json")
		if err := os.WriteFile(path, candidate, 0o600); err != nil {
			t.Fatal(err)
		}
		if result, err := xray.TestConfig(officialXray, path); err != nil {
			t.Fatalf("official Xray TestConfig: %v: %s", err, result.Stderr)
		}
	}
	check(true, []any{map[string]any{"id": vlessKeep["id"], "flow": "", "email": keepEmail, "level": float64(2)}},
		[]any{map[string]any{"auth": "keep-auth", "email": keepEmail, "level": float64(4)}})
	if _, err := counterRepo.AddDelta(scope, counters.TrafficDelta{}, 1, 120, 90, "boot-a"); err != nil {
		t.Fatal(err)
	}
	check(false, []any{}, []any{}) // Explicit arrays also override the original Hysteria users.

	// A real pairing failure must produce no candidate, even after earlier inbounds matched.
	var mismatched map[string]any
	if err := json.Unmarshal(original, &mismatched); err != nil {
		t.Fatal(err)
	}
	mismatched["inbounds"].([]any)[1].(map[string]any)["tag"] = "different-hy-tag"
	wrong, err := json.Marshal(mismatched)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := quota.EvaluateAllPolicies(ctx, nodeID, samePolicyValue{builtPolicy}, counterRepo, now)
	if err != nil {
		t.Fatal(err)
	}
	if candidate, err := PrepareEffectiveConfig(wrong, plan); candidate != nil || err == nil {
		t.Fatalf("tag mismatch = %s, %v; want nil candidate and error", candidate, err)
	}
}

func testCertificate(t *testing.T, root string) (string, string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	cert := filepath.Join(root, "test.crt")
	key := filepath.Join(root, "test.key")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	return cert, key
}
