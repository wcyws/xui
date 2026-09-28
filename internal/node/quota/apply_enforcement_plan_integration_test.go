package quota

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/deploy"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

// The only substituted boundary is systemctl: it controls real pinned Xray
// processes in this test, while all F05 providers and Node repositories are
// production implementations. This does not attest to a deployed Agent.
func TestApplyEnforcementPlanAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned official Xray integration test")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("expected official Xray 26.7.28/5ca6f4b: %v", err)
	}
	ctx := context.Background()
	root := t.TempDir()
	api, target, control := loopbackEndpoint(t), loopbackEndpoint(t), loopbackEndpoint(t)
	echo := startEnableVLESSEcho(t)
	const targetUUID = "11111111-1111-4111-8111-111111111111"
	const controlUUID = "22222222-2222-4222-8222-222222222222"
	const targetEmail = "target@example.test"
	const controlEmail = "control@example.test"
	active := writePinnedDisableInboundConfig(t, api, target, control, targetUUID, controlUUID, targetEmail, controlEmail)
	complete, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	core := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	policy := trafficpolicy.TrafficPolicyDocument{
		NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities: []trafficpolicy.ClientTrafficIdentity{
			{ClientID: "target-id", XrayUserStatIdentity: targetEmail},
			{ClientID: "control-id", XrayUserStatIdentity: controlEmail},
		},
		InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{
			{ObjectID: "target-inbound", XrayTag: "business-target"},
			{ObjectID: "control-inbound", XrayTag: "business-control"},
		},
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "direct-id", XrayTag: "direct"}},
		NodeQuotaBytes:     applyInt64(10),
		ClientEligibilities: []trafficpolicy.ClientEligibility{
			{ClientID: "target-id", Reason: "quota_exhausted"},
			{ClientID: "control-id", Eligible: true},
		},
		InboundMemberships: []trafficpolicy.InboundMembership{
			{InboundID: "target-inbound", Protocol: "vless", ClientIDs: []string{"target-id"}},
			{InboundID: "control-inbound", Protocol: "vless", ClientIDs: []string{"control-id"}},
		},
	}
	policyJSON, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	const revision = "revision-enforced-1"
	packed := bundle.NewBundle(bundle.Manifest{SchemaVersion: bundle.SchemaVersionV2, NodeID: "node-a", RevisionID: revision, CoreType: "xray", CoreVersion: "26.7.28"})
	if err := packed.AddComponent(bundle.ComponentDescriptor{Name: "core", Kind: bundle.KindCoreConfig, JSON: complete}); err != nil {
		t.Fatal(err)
	}
	if err := packed.AddComponent(bundle.ComponentDescriptor{Name: "policy", Kind: bundle.KindTrafficPolicy, JSON: policyJSON}); err != nil {
		t.Fatal(err)
	}
	wire, err := json.Marshal(packed)
	if err != nil {
		t.Fatal(err)
	}
	received := filepath.Join(root, "received.json")
	if err := os.WriteFile(received, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := deploy.InspectBundle(received); err != nil {
		t.Fatal(err)
	}
	extracted, err := deploy.ExtractBundle(received, filepath.Join(root, "extracted"))
	if err != nil {
		t.Fatal(err)
	}
	fromBundle, err := os.ReadFile(extracted.CoreConfigPath)
	if err != nil || !bytes.Equal(fromBundle, complete) {
		t.Fatalf("received Bundle changed original Core config: %v", err)
	}
	dbPath := filepath.Join(root, "node.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	policyRepo := statepolicy.NewRepository(db)
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	countRepo := counters.NewCounterRepo(db)
	if _, err := countRepo.AddDelta(counters.TrafficScope{Type: "node", ID: "node-a"}, counters.TrafficDelta{}, 0, 0, 0, "initial"); err != nil {
		t.Fatal(err)
	}
	stateRepo := enforcement.NewEnforcementRepo(db)
	plan := func() EnforcementPlan {
		t.Helper()
		p, err := EvaluateAllPolicies(ctx, "node-a", policyRepo, countRepo, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	effective := fixtureEffectiveClients(t, complete, map[string][]string{
		"business-target": {}, "business-control": {controlEmail},
	})
	if err := os.WriteFile(active, effective, 0o600); err != nil {
		t.Fatal(err)
	}

	process := exec.Command(binary, "run", "-c", active)
	var logs bytes.Buffer
	process.Stdout, process.Stderr = &logs, &logs
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = process.Wait(); close(done) }()
	pidFile := filepath.Join(root, "service.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(process.Process.Pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	commands := runtimeControlledHysteriaService(t, root, binary, active, pidFile)
	t.Cleanup(func() {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				if running, err := os.FindProcess(pid); err == nil {
					_ = running.Kill()
				}
			}
		}
		_ = process.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("initial official Xray process did not exit")
		}
		if t.Failed() {
			t.Logf("official Xray output: %s", logs.String())
		}
	})
	for _, endpoint := range []string{api, target, control} {
		waitForDisableVLESSClientTCP(t, endpoint, done)
	}
	runtime := xray.NewRuntimeStatusProvider()
	initial, err := runtime.GetRuntimeStatus(ctx)
	if err != nil || initial.PID != process.Process.Pid {
		t.Fatalf("initial production runtime status = %#v, %v", initial, err)
	}
	request := ApplyEnforcementRequest{Plan: plan(), RevisionID: revision, CoreType: "xray", Core: core, CompleteConfig: fromBundle, EffectiveConfig: effective, APIAddress: api, RebuiltStatus: &initial}
	unproven := request
	unproven.RebuiltStatus = nil
	if receipt, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, unproven); err == nil || receipt.Complete || len(receipt.Actions) != 0 || len(receipt.Recorded) != 0 {
		t.Fatalf("unproven live PID was accepted: %#v, %v", receipt, err)
	}
	first, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !first.Complete || !first.CoreRebuilt || len(first.Actions) != 0 {
		t.Fatalf("first full apply = %#v, %v", first, err)
	}
	payload := []byte("f05-current-restrictions")
	assertEnableVLESSAuthFails(t, target, targetUUID, echo, payload)
	assertEnableVLESSRoundTrip(t, control, controlUUID, echo, payload)

	// Retain only after the actual Core and first F05 execution succeeded.
	observed := stateslots.RunningConfigState{RequestedRevisionID: revision, RunningRevisionID: revision,
		CoreType: "xray", CoreVersion: "26.7.28", BinaryPath: binary, ConfigPath: active,
		RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded}
	if err := deploy.RetainAppliedBundle(received, dbPath, observed, core); err != nil {
		t.Fatal(err)
	}
	if err := stateslots.NewRunningConfigRepo(db).Upsert(observed); err != nil {
		t.Fatal(err)
	}
	source, err := deploy.ReadCurrentBundle(dbPath, stateslots.NewRunningConfigRepo(db), core)
	if err != nil || source.RevisionID != revision || !bytes.Equal(source.CompleteConfig, complete) {
		t.Fatalf("same-revision original Bundle source = %#v, %v", source.RevisionID, err)
	}
	request.CompleteConfig = source.CompleteConfig
	request.RebuiltStatus = nil
	request.Previous = &first
	policy.ClientEligibilities[0] = trafficpolicy.ClientEligibility{ClientID: "target-id", Eligible: true}
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	request.Plan = plan()
	request.EffectiveConfig = complete
	restored, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !restored.Complete || restored.CoreRebuilt || len(restored.Actions) != 1 || restored.Actions[0].Kind != "add_vless_user" {
		t.Fatalf("same-boot VLESS restoration = %#v, %v", restored, err)
	}
	assertEnableVLESSRoundTrip(t, target, targetUUID, echo, payload)
	if restored.CoreBootID != first.CoreBootID {
		t.Fatal("same-boot restoration changed Core lifetime")
	}
	request.Previous = &restored
	policy.ClientEligibilities[0] = trafficpolicy.ClientEligibility{ClientID: "target-id", Reason: "quota_exhausted"}
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	request.Plan = plan()
	request.EffectiveConfig = effective
	rebuilt, err := runtime.RestartActive(ctx)
	if err != nil || rebuilt.PID <= 0 {
		t.Fatalf("controlled production restart = %#v, %v", rebuilt, err)
	}
	request.RebuiltStatus = &rebuilt
	fullAgain, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !fullAgain.Complete || !fullAgain.CoreRebuilt || fullAgain.CoreBootID == restored.CoreBootID || len(fullAgain.Actions) != 0 {
		t.Fatalf("post-rebuild full restrictions = %#v, %v", fullAgain, err)
	}
	assertEnableVLESSAuthFails(t, target, targetUUID, echo, payload)
	assertEnableVLESSRoundTrip(t, control, controlUUID, echo, payload)
	if got := runtimeCountLines(t, commands); got < 1 {
		t.Fatalf("controlled restart was not called: %d", got)
	}

	// The real Core has already lost the second handler when F10 attempts it.
	// F05 must retain the first removal and its committed F16 row, then stop.
	request.Previous, request.RebuiltStatus = &fullAgain, nil
	if _, err := countRepo.AddDelta(counters.TrafficScope{Type: "node", ID: "node-a"}, counters.TrafficDelta{}, 10, 0, 0, fullAgain.CoreBootID); err != nil {
		t.Fatal(err)
	}
	request.Plan = plan()
	request.EffectiveConfig = fixtureEffectiveClients(t, complete, map[string][]string{"business-target": {}, "business-control": {}})
	if err := xray.NewUserProvider(api).RemoveInbound(ctx, "business-control"); err != nil {
		t.Fatal(err)
	}
	partial, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err == nil || !strings.Contains(err.Error(), "remove-inbound") || partial.Complete ||
		!reflect.DeepEqual(partial.Actions, []ApplyAction{{Kind: "remove_inbound", InboundID: "target-inbound"}}) ||
		len(partial.Recorded) != 1 || partial.Recorded[0].Scope.ID != "target-inbound" {
		t.Fatalf("actual partial Core/repository failure = %#v, %v", partial, err)
	}
	rows, err := stateRepo.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 { // two clients, two inbounds, and Node.
		t.Fatalf("production report rows after partial apply = %#v", rows)
	}
	if rows[3].Allowed || rows[3].Scope.ID != "target-inbound" || !rows[4].Allowed {
		t.Fatalf("partial report claimed complete node enforcement: %#v", rows)
	}

	// A later call discards the partial receipt and supplies a fresh real Core
	// rebuild. A SQLite failure after the first committed F16 row retains both
	// completed Core removals and that row, without claiming Node success.
	if _, err := db.Exec(`CREATE TRIGGER fail_second_enforcement_row BEFORE UPDATE ON enforcement_states
		WHEN NEW.scope_type = 'inbound' AND NEW.scope_id = 'control-inbound'
		BEGIN SELECT RAISE(FAIL, 'second inbound report rejected'); END`); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(active, request.EffectiveConfig, 0o600); err != nil {
		t.Fatal(err)
	}
	rebuilt, err = runtime.RestartActive(ctx)
	if err != nil || rebuilt.PID <= 0 {
		t.Fatalf("rebuild after partial failure: %#v, %v", rebuilt, err)
	}
	request.Previous, request.RebuiltStatus = nil, &rebuilt
	repoPartial, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err == nil || !strings.Contains(err.Error(), "second inbound report rejected") || repoPartial.Complete ||
		!reflect.DeepEqual(repoPartial.Actions, []ApplyAction{
			{Kind: "remove_inbound", InboundID: "target-inbound"},
			{Kind: "remove_inbound", InboundID: "control-inbound"},
		}) || len(repoPartial.Recorded) != 1 || repoPartial.Recorded[0].Scope.ID != "target-inbound" {
		t.Fatalf("actual partial SQLite failure = %#v, %v", repoPartial, err)
	}
	if _, err := db.Exec(`DROP TRIGGER fail_second_enforcement_row`); err != nil {
		t.Fatal(err)
	}
	rebuilt, err = runtime.RestartActive(ctx)
	if err != nil {
		t.Fatalf("controlled rebuild after SQLite failure: %v", err)
	}
	request.RebuiltStatus = &rebuilt
	nodeDisabled, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !nodeDisabled.Complete || nodeDisabled.Recorded[len(nodeDisabled.Recorded)-1].Allowed {
		t.Fatalf("full Node A disable after rebuild = %#v, %v", nodeDisabled, err)
	}
	if _, err := db.Exec(`UPDATE traffic_counters SET cycle_usage = 0 WHERE scope_type = 'node' AND scope_id = 'node-a'`); err != nil {
		t.Fatal(err)
	}
	request.Plan = plan()
	request.EffectiveConfig = effective
	request.Previous, request.RebuiltStatus = &nodeDisabled, nil
	if err := os.WriteFile(active, effective, 0o600); err != nil {
		t.Fatal(err)
	}
	restoredHandler, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !restoredHandler.Complete || !restoredHandler.CoreRebuilt || restoredHandler.CoreBootID == nodeDisabled.CoreBootID ||
		len(restoredHandler.Actions) != 1 || restoredHandler.Actions[0].Kind != "restart_active" {
		t.Fatalf("whole-handler recovery/full restrictions = %#v, %v", restoredHandler, err)
	}
	assertEnableVLESSAuthFails(t, target, targetUUID, echo, payload)
	assertEnableVLESSRoundTrip(t, control, controlUUID, echo, payload)
}

func applyInt64(value int64) *int64 { return &value }

// fixtureEffectiveClients supplies known test inputs in this package. The
// production preparation and F05 pairing are exercised together in xrayconfig.
func fixtureEffectiveClients(t *testing.T, original []byte, keep map[string][]string) []byte {
	t.Helper()
	var config map[string]any
	if err := json.Unmarshal(original, &config); err != nil {
		t.Fatal(err)
	}
	for _, value := range config["inbounds"].([]any) {
		inbound := value.(map[string]any)
		emails, business := keep[inbound["tag"].(string)]
		if !business {
			continue
		}
		settings := inbound["settings"].(map[string]any)
		clients := make([]any, 0, len(emails))
		for _, value := range settings["clients"].([]any) {
			client := value.(map[string]any)
			for _, email := range emails {
				if client["email"] == email {
					clients = append(clients, client)
				}
			}
		}
		settings["clients"] = clients
	}
	result, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestApplyEnforcementPlanHysteriaRestartKeepsVLESSFiltered(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned official Xray integration test")
	}
	ctx := context.Background()
	root := t.TempDir()
	cert, key, pin := runtimeHysteriaTestCertificate(t, root)
	hyPort, controlPort := runtimeFreeHysteriaUDPPort(t), runtimeFreeHysteriaUDPPort(t)
	api, vless := loopbackEndpoint(t), loopbackEndpoint(t)
	hyEcho := runtimeStartLoopbackEcho(t)
	vlessEcho := startEnableVLESSEcho(t)
	const hyEmail = "hy-recover@example.test"
	const controlEmail = "hy-control@example.test"
	const vlessEmail = "vless-still-denied@example.test"
	const vlessUUID = "33333333-3333-4333-8333-333333333333"
	config := runtimeHysteriaServerConfig(hyPort, controlPort, cert, key,
		[]any{map[string]any{"auth": "recover-auth", "email": hyEmail}, map[string]any{"auth": "control-auth", "email": controlEmail}},
		[]any{})
	config["api"] = map[string]any{"tag": "api", "services": []string{"HandlerService"}}
	inbounds := config["inbounds"].([]any)
	inbounds = append(inbounds,
		vlessInboundConfig("vless-denied", portFromEndpoint(vless), []any{map[string]any{"id": vlessUUID, "email": vlessEmail}}),
		map[string]any{"tag": "api", "listen": "127.0.0.1", "port": portFromEndpoint(api), "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}},
	)
	config["inbounds"] = inbounds
	config["routing"] = map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}}
	complete, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	initialEffective := fixtureEffectiveClients(t, complete, map[string][]string{
		"target": {controlEmail}, "control": {}, "vless-denied": {},
	})
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, initialEffective, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := xray.TestConfig(binary, active); err != nil {
		t.Fatalf("official mixed config check: %v", err)
	}
	policy := trafficpolicy.TrafficPolicyDocument{
		NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities: []trafficpolicy.ClientTrafficIdentity{
			{ClientID: "hy-recover", XrayUserStatIdentity: hyEmail},
			{ClientID: "hy-control", XrayUserStatIdentity: controlEmail},
			{ClientID: "vless-denied", XrayUserStatIdentity: vlessEmail},
		},
		InboundIdentities: []trafficpolicy.TaggedTrafficIdentity{
			{ObjectID: "hy-target-id", XrayTag: "target"},
			{ObjectID: "hy-control-id", XrayTag: "control"},
			{ObjectID: "vless-id", XrayTag: "vless-denied"},
		},
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "direct-id", XrayTag: "direct"}},
		NodeQuotaBytes:     applyInt64(100),
		ClientEligibilities: []trafficpolicy.ClientEligibility{
			{ClientID: "hy-recover", Reason: "quota_exhausted"},
			{ClientID: "hy-control", Eligible: true},
			{ClientID: "vless-denied", Reason: "quota_exhausted"},
		},
		InboundMemberships: []trafficpolicy.InboundMembership{
			{InboundID: "hy-target-id", Protocol: "hysteria", ClientIDs: []string{"hy-recover", "hy-control"}},
			{InboundID: "hy-control-id", Protocol: "hysteria", ClientIDs: []string{}},
			{InboundID: "vless-id", Protocol: "vless", ClientIDs: []string{"vless-denied"}},
		},
	}
	// The second Hysteria handler has no configured users; its empty member
	// entry remains part of the exact Plan/config pairing and must stay live.
	db, err := statecore.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	policyRepo := statepolicy.NewRepository(db)
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	countRepo := counters.NewCounterRepo(db)
	if _, err := countRepo.AddDelta(counters.TrafficScope{Type: "node", ID: "node-mixed"}, counters.TrafficDelta{}, 0, 0, 0, "initial"); err != nil {
		t.Fatal(err)
	}
	plan := func() EnforcementPlan {
		t.Helper()
		p, err := EvaluateAllPolicies(ctx, "node-mixed", policyRepo, countRepo, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	process := exec.Command(binary, "run", "-config", active)
	var logs bytes.Buffer
	process.Stdout, process.Stderr = &logs, &logs
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = process.Wait(); close(done) }()
	pidFile := filepath.Join(root, "service.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(process.Process.Pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	commands := runtimeControlledHysteriaService(t, root, binary, active, pidFile)
	t.Cleanup(func() {
		if data, err := os.ReadFile(pidFile); err == nil {
			if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				if running, err := os.FindProcess(pid); err == nil {
					_ = running.Kill()
				}
			}
		}
		_ = process.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("initial mixed Xray process did not exit")
		}
		if t.Failed() {
			t.Logf("official mixed Xray output: %s", strings.ReplaceAll(logs.String(), "recover-auth", "[redacted]"))
		}
	})
	waitForDisableVLESSClientTCP(t, api, done)
	waitForDisableVLESSClientTCP(t, vless, done)
	runtime := xray.NewRuntimeStatusProvider()
	initial, err := runtime.GetRuntimeStatus(ctx)
	if err != nil || initial.PID != process.Process.Pid {
		t.Fatalf("initial mixed runtime status = %#v, %v", initial, err)
	}
	request := ApplyEnforcementRequest{Plan: plan(), RevisionID: "mixed-revision", CoreType: "xray",
		Core: xray.ConfiguredCore{Binary: binary, ConfigPath: active}, CompleteConfig: complete, EffectiveConfig: initialEffective, APIAddress: api, RebuiltStatus: &initial}
	stateRepo := enforcement.NewEnforcementRepo(db)
	first, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !first.Complete || first.ConfigReplaced || !first.CoreRebuilt || len(first.Actions) != 0 {
		t.Fatalf("initial Hysteria/VLESS plan = %#v, %v", first, err)
	}
	payload := []byte("f05-hysteria-reapply")
	runtimeAssertHysteriaRoundTrip(t, binary, hyPort, "recover-auth", pin, hyEcho, payload, false)
	runtimeAssertHysteriaRoundTrip(t, binary, hyPort, "control-auth", pin, hyEcho, payload, true)
	assertEnableVLESSAuthFails(t, vless, vlessUUID, vlessEcho, payload)
	policy.ClientEligibilities[0] = trafficpolicy.ClientEligibility{ClientID: "hy-recover", Eligible: true}
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	request.Plan = plan()
	request.EffectiveConfig = fixtureEffectiveClients(t, complete, map[string][]string{
		"target": {hyEmail, controlEmail}, "control": {}, "vless-denied": {},
	})
	request.Previous, request.RebuiltStatus = &first, nil
	second, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err != nil || !second.Complete || !second.CoreRebuilt || !second.ConfigReplaced || second.CoreBootID == first.CoreBootID ||
		!reflect.DeepEqual(second.Actions, []ApplyAction{{Kind: "replace_hysteria_users"}, {Kind: "restart_active"}}) {
		t.Fatalf("Hysteria change/filtered VLESS restart = %#v, %v", second, err)
	}
	runtimeAssertHysteriaRoundTrip(t, binary, hyPort, "recover-auth", pin, hyEcho, payload, true)
	assertEnableVLESSAuthFails(t, vless, vlessUUID, vlessEcho, payload)
	if data, err := os.ReadFile(commands); err != nil || strings.Count(string(data), "restart\n") != 1 {
		t.Fatalf("wanted one controlled restart per Hysteria change: %v, %q", err, data)
	}
	// The real F08 provider has already replaced the active file when this
	// controlled systemctl restart fails. F05 must retain that partial fact
	// and the original command cause without recording new F16 results.
	policy.ClientEligibilities[0] = trafficpolicy.ClientEligibility{ClientID: "hy-recover", Reason: "quota_exhausted"}
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	request.Plan = plan()
	request.EffectiveConfig = initialEffective
	request.Previous = &second
	failingSystemctl := `#!/bin/sh
case "$1" in
show) pid=$(cat "$XUI_SERVICE_PID"); printf 'MainPID=%s\nExecMainStartTimestamp=n/a\nExecMainStatus=0\n' "$pid" ;;
restart) exit 23 ;;
*) exit 11 ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "systemctl"), []byte(failingSystemctl), 0o700); err != nil {
		t.Fatal(err)
	}
	failedRestart, err := ApplyEnforcementPlan(ctx, runtime, stateRepo, request)
	if err == nil || !strings.Contains(err.Error(), "exit status 23") || failedRestart.Complete || !failedRestart.ConfigReplaced ||
		len(failedRestart.Actions) != 1 || failedRestart.Actions[0].Kind != "replace_hysteria_users" || len(failedRestart.Recorded) != 0 {
		t.Fatalf("real file replacement followed by failed restart = %#v, %v", failedRestart, err)
	}
}

func TestApplyEnforcementPlanSharedClientReportsOnlyAfterAllTargets(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned official Xray integration test")
	}
	ctx := context.Background()
	root := t.TempDir()
	api := loopbackEndpoint(t)
	first, second, third := loopbackEndpoint(t), loopbackEndpoint(t), loopbackEndpoint(t)
	const targetEmail = "shared-target@example.test"
	const controlEmail = "shared-control@example.test"
	active := writePinnedDisableVLESSClientConfig(t, portFromEndpoint(api), portFromEndpoint(first),
		portFromEndpoint(second), portFromEndpoint(third), targetEmail, controlEmail)
	complete, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	allow := Decision{Allowed: true}
	plan := EnforcementPlan{NodeID: "shared-node", Node: allow}
	for index, tag := range []string{"vless-requested-a", "vless-requested-b", "vless-untouched"} {
		plan.Inbounds = append(plan.Inbounds, InboundPlan{InboundID: "inbound-" + strconv.Itoa(index), XrayTag: tag,
			Protocol: "vless", Decision: allow, Members: []MemberPlan{
				{ClientID: "shared-target", XrayUserStatIdentity: targetEmail, Decision: allow},
				{ClientID: "shared-control", XrayUserStatIdentity: controlEmail, Decision: allow},
			}})
	}
	db, err := statecore.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	reports := enforcement.NewEnforcementRepo(db)
	process := exec.Command(binary, "run", "-config", active)
	var logs bytes.Buffer
	process.Stdout, process.Stderr = &logs, &logs
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = process.Wait(); close(done) }()
	pidFile := filepath.Join(root, "service.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(process.Process.Pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	runtimeControlledHysteriaService(t, root, binary, active, pidFile)
	t.Cleanup(func() {
		_ = process.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("shared-client Xray did not exit")
		}
		if t.Failed() {
			t.Logf("official Xray output: %s", logs.String())
		}
	})
	waitForDisableVLESSClientTCP(t, api, done)
	runtime := xray.NewRuntimeStatusProvider()
	status, err := runtime.GetRuntimeStatus(ctx)
	if err != nil || status.PID != process.Process.Pid {
		t.Fatalf("shared-client Core status = %#v, %v", status, err)
	}
	request := ApplyEnforcementRequest{Plan: plan, RevisionID: "shared-revision", CoreType: "xray",
		Core: xray.ConfiguredCore{Binary: binary, ConfigPath: active}, CompleteConfig: complete, EffectiveConfig: complete,
		APIAddress: api, RebuiltStatus: &status}
	receipt, err := ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err != nil || !receipt.Complete || len(receipt.Actions) != 0 {
		t.Fatalf("initial shared-client receipt = %#v, %v", receipt, err)
	}
	if err := xray.NewUserProvider(api).RemoveVLESSUser(ctx, "vless-requested-b", targetEmail); err != nil {
		t.Fatal(err)
	}
	for index := range plan.Inbounds {
		plan.Inbounds[index].Members[0].Decision = Decision{Reason: "quota_exhausted"}
	}
	request.Plan, request.Previous, request.RebuiltStatus = plan, &receipt, nil
	request.EffectiveConfig = fixtureEffectiveClients(t, complete, map[string][]string{
		"vless-requested-a": {controlEmail}, "vless-requested-b": {controlEmail}, "vless-untouched": {controlEmail},
	})
	partial, err := ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err == nil || !strings.Contains(err.Error(), "vless-requested-b") || partial.Complete ||
		!reflect.DeepEqual(partial.Actions, []ApplyAction{{Kind: "remove_vless_user", InboundID: "inbound-0", ClientID: "shared-target"}}) ||
		len(partial.Recorded) != 0 {
		t.Fatalf("shared-client partial Core action was misreported: %#v, %v", partial, err)
	}
	stored, err := reports.Get(counters.TrafficScope{Type: "client", ID: "shared-target"})
	if err != nil || !stored.Allowed {
		t.Fatalf("shared-client F16 row changed before all target operations succeeded: %#v, %v", stored, err)
	}
}
