package deploy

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
	"fmt"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/controller/app"
	controllerdeployment "github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/quota"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	statecounters "github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// This is a source handoff proof, not a complete ApplyBundle or F05 caller.
// The official Core and N04-F09 provider are real; only systemctl is confined
// to a test command script so the host service is untouched.
func TestCurrentBundleSourceThroughMatchedBundleAndHysteriaReplacement(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("official Xray binary is not 26.7.28/5ca6f4b: %v", err)
	}
	ctx := context.Background()
	root := t.TempDir()
	cert, key := currentBundleTestCertificate(t, root)
	listener, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.LocalAddr().(*net.UDPAddr).Port
	listener.Close()
	const nodeID = "source-node"
	const keepEmail = "keep@example.test"
	const dropEmail = "drop@example.test"
	complete, err := json.Marshal(map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{map[string]any{
			"tag": "hysteria-main", "listen": "127.0.0.1", "port": port, "protocol": "hysteria",
			"settings": map[string]any{"version": 2, "clients": []any{
				map[string]any{"auth": "keep-original-auth", "email": keepEmail, "level": 2},
				map[string]any{"auth": "drop-original-auth", "email": dropEmail, "level": 3},
			}},
			"streamSettings": map[string]any{
				"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2},
				"tlsSettings": map[string]any{"certificates": []any{map[string]any{"certificateFile": cert, "keyFile": key}}},
			},
		}},
		"outbounds": []any{map[string]any{"tag": "direct", "protocol": "freedom", "settings": map[string]any{
			"finalRules": []any{map[string]any{"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"}}}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer controllerDB.Close()
	if _, err := app.RunControllerMigrations(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	compiled := compiler.CompiledNode{
		NodeID: nodeID, CoreType: "xray", TargetVersion: "26.7.28", JSON: complete,
		ClientIdentities:   []compiler.ClientIdentity{{ClientID: "keep", CoreEmail: keepEmail}, {ClientID: "drop", CoreEmail: dropEmail}},
		InboundBindings:    []compiler.InboundBinding{{InboundID: "hy-inbound", Tag: "hysteria-main", Protocol: "hysteria", ClientIDs: []string{"keep", "drop"}}},
		OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "direct-outbound", Tag: "direct", Protocol: "freedom"}},
	}
	revision, err := storedrafts.NewRepository(controllerDB, storecore.NewTransactor(controllerDB)).CreateRevision(ctx, controllerdrafts.NodeRevision{
		RevisionID: "revision-source-1",
		Frozen:     controllerdrafts.FrozenCompilation{Draft: controllerdrafts.Draft{NodeID: nodeID, Version: 1}, Compiled: compiled},
	})
	if err != nil {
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
	if _, err := policies.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{NodeID: nodeID, QuotaBytes: 1000, Mode: trafficpolicy.NodeUsageModeSumInOut}); err != nil {
		t.Fatal(err)
	}
	nodeQuota, err := policies.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(policies, storetraffic.NewContributionRepository(controllerDB))
	built, err := controllerdeployment.BuildMatchedPolicyBundle(ctx, revision, nodeQuota, eligibility, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(built.CoreConfig(), complete) {
		t.Fatal("matched Bundle lost complete original Core JSON")
	}
	wire, err := json.Marshal(built)
	if err != nil {
		t.Fatal(err)
	}
	received := filepath.Join(root, "received.json")
	if err := os.WriteFile(received, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	manifest, err := InspectBundle(received)
	if err != nil || manifest.RevisionID != revision.RevisionID || manifest.SchemaVersion != bundle.SchemaVersionV2 {
		t.Fatalf("InspectBundle did not find persisted revision: %v", err)
	}
	extracted, err := ExtractBundle(received, filepath.Join(root, "staging"))
	if err != nil || extracted.CoreConfigPath == "" || extracted.TrafficPolicyPath == "" {
		t.Fatalf("ExtractBundle failed: %v", err)
	}
	stateDBPath := filepath.Join(root, "node.db")
	nodeDB, err := statecore.OpenStateDB(stateDBPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(nodeDB); err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(root, "active.json")
	extractedJSON, err := os.ReadFile(extracted.CoreConfigPath)
	if err != nil || !bytes.Equal(extractedJSON, complete) {
		t.Fatalf("extracted complete Core config differs: %v", err)
	}
	if err := os.WriteFile(active, extractedJSON, 0o600); err != nil {
		t.Fatal(err)
	}
	actualCore := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	if _, err := xray.TestConfig(binary, active); err != nil {
		t.Fatalf("official complete Xray config check failed: %v", err)
	}
	policyJSON, err := os.ReadFile(extracted.TrafficPolicyPath)
	if err != nil {
		t.Fatal(err)
	}
	var policy trafficpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(policyJSON, &policy); err != nil || len(policy.ClientEligibilities) != 2 || policy.ClientEligibilities[1].Eligible {
		t.Fatalf("matched policy did not carry disabled client: %v", err)
	}
	policyRepo := statepolicy.NewRepository(nodeDB)
	if applied, err := ApplyPolicyDocument(ctx, policyJSON, policyRepo); err != nil || !applied.Applied {
		t.Fatalf("production policy store failed: %v", err)
	}
	counterRepo := statecounters.NewCounterRepo(nodeDB)
	if _, err := counterRepo.AddDelta(statecounters.TrafficScope{Type: "node", ID: nodeID}, statecounters.TrafficDelta{}, 0, 0, 0, "boot-1"); err != nil {
		t.Fatal(err)
	}
	plan, err := quota.EvaluateAllPolicies(ctx, nodeID, policyRepo, counterRepo, time.Now())
	if err != nil || len(plan.Inbounds) != 1 || len(plan.Inbounds[0].Members) != 2 ||
		!plan.Inbounds[0].Members[0].Decision.Allowed || plan.Inbounds[0].Members[1].Decision.Allowed {
		t.Fatalf("production matched policy evaluation failed: %v", err)
	}
	currentBundleTestSystemctl(t, root, binary, active)
	result, err := quota.ApplyHysteriaClientChanges(ctx, xray.NewRuntimeStatusProvider(), quota.HysteriaClientChanges{
		Plan: plan, Core: actualCore, CompleteConfig: built.CoreConfig(),
	})
	if err != nil || !result.ConfigReplaced || result.RuntimeStatus.PID <= 0 {
		t.Fatalf("real F08→F09 replacement failed: %v", err)
	}
	filtered, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(filtered, []byte("drop-original-auth")) || bytes.Contains(filtered, []byte(dropEmail)) {
		t.Fatal("effective file still contains disabled user")
	}
	observed := stateslots.RunningConfigState{
		RequestedRevisionID: revision.RevisionID, RunningRevisionID: revision.RevisionID,
		CoreType: manifest.CoreType, CoreVersion: manifest.CoreVersion,
		BinaryPath: binary, ConfigPath: active, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	if err := RetainAppliedBundle(received, stateDBPath, observed, actualCore); err != nil {
		t.Fatal(err)
	}
	if err := stateslots.NewRunningConfigRepo(nodeDB).Upsert(observed); err != nil {
		t.Fatal(err)
	}
	if err := nodeDB.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := statecore.OpenStateDB(stateDBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	current, err := ReadCurrentBundle(stateDBPath, stateslots.NewRunningConfigRepo(reopened), actualCore)
	if err != nil || current.RevisionID != revision.RevisionID || current.Core != actualCore || !bytes.Equal(current.CompleteConfig, complete) {
		t.Fatalf("reopened source did not return complete same-version binding: %v", err)
	}
	if !bytes.Contains(current.CompleteConfig, []byte("drop-original-auth")) || !bytes.Contains(current.CompleteConfig, []byte(dropEmail)) || !bytes.Contains(current.CompleteConfig, []byte(`"level":3`)) {
		t.Fatal("reopened original source lost disabled user's auth/email/level")
	}
}

func currentBundleTestCertificate(t *testing.T, root string) (string, string) {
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

func currentBundleTestSystemctl(t *testing.T, root, binary, active string) {
	t.Helper()
	pidFile := filepath.Join(root, "service.pid")
	script := `#!/bin/sh
case "$1" in
restart)
  "$XUI_SERVICE_BINARY" run -config "$XUI_SERVICE_CONFIG" >/dev/null 2>&1 &
  new=$!
  printf '%s\n' "$new" > "$XUI_SERVICE_PID"
  for n in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
    actual=$(readlink "/proc/$new/exe")
    if [ "$actual" = "$XUI_SERVICE_BINARY" ]; then exit 0; fi
    sleep 0.05
  done
  exit 9
  ;;
show)
  pid=$(cat "$XUI_SERVICE_PID")
  printf 'MainPID=%s\nExecMainStartTimestamp=n/a\nExecMainStatus=0\n' "$pid"
  ;;
*) exit 11 ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "systemctl"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_SERVICE_PID", pidFile)
	t.Setenv("XUI_SERVICE_BINARY", binary)
	t.Setenv("XUI_SERVICE_CONFIG", active)
	t.Cleanup(func() {
		contents, err := os.ReadFile(pidFile)
		if err != nil {
			return
		}
		var pid int
		if _, err := fmt.Sscanf(strings.TrimSpace(string(contents)), "%d", &pid); err == nil && pid > 0 {
			if process, err := os.FindProcess(pid); err == nil {
				_ = process.Kill()
			}
		}
	})
}
