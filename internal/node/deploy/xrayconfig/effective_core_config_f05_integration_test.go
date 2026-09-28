package xrayconfig

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

func TestPrepareEffectiveConfigF05PrefilteredAndNodeRestore(t *testing.T) {
	checkF05Binary(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	api, vless := f05Port(t), f05Port(t)
	original := f05Config(t, api, vless, 0)
	policy := f05Policy(false)
	policy.NodeQuotaBytes = f05Int64(5)
	db, policies, countersRepo, reports := f05State(t, policy)
	defer db.Close()
	plan := f05Plan(t, ctx, policies, countersRepo)
	effective := f05Effective(t, original, plan)
	active, commands, initial := f05Start(t, api, effective)
	runtime := xray.NewRuntimeStatusProvider()
	request := quota.ApplyEnforcementRequest{Plan: plan, RevisionID: "revision-a", CoreType: "xray",
		Core: xray.ConfiguredCore{Binary: officialXray, ConfigPath: active}, CompleteConfig: original,
		EffectiveConfig: effective, APIAddress: f05Address(api), RebuiltStatus: &initial}
	first, err := quota.ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err != nil || !first.Complete || !first.CoreRebuilt || len(first.Actions) != 0 || f05RestartCount(t, commands) != 0 {
		t.Fatalf("prefiltered boot = %#v, %v", first, err)
	}
	f05Emails(t, ctx, api, "vless-main", "keep@example.test")
	if _, err := countersRepo.AddDelta(counters.TrafficScope{Type: "node", ID: "node-a"}, counters.TrafficDelta{}, 5, 0, 0, first.CoreBootID); err != nil {
		t.Fatal(err)
	}
	request.Plan = f05Plan(t, ctx, policies, countersRepo)
	request.EffectiveConfig = f05Effective(t, original, request.Plan)
	request.Previous, request.RebuiltStatus = &first, nil
	disabled, err := quota.ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err != nil || !disabled.Complete || len(disabled.Actions) != 1 || disabled.Actions[0].Kind != "remove_inbound" {
		t.Fatalf("Node A disable = %#v, %v", disabled, err)
	}
	if err := os.WriteFile(active, request.EffectiveConfig, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE traffic_counters SET cycle_usage=0 WHERE scope_type='node' AND scope_id='node-a'`); err != nil {
		t.Fatal(err)
	}
	request.Plan = f05Plan(t, ctx, policies, countersRepo)
	request.EffectiveConfig = f05Effective(t, original, request.Plan)
	request.Previous = &disabled
	stale, err := quota.ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err == nil || !strings.Contains(err.Error(), "current effective file differs") || stale.Complete || len(stale.Actions) != 0 || f05RestartCount(t, commands) != 0 {
		t.Fatalf("stale active file restarted: %#v, %v", stale, err)
	}
	if err := os.WriteFile(active, request.EffectiveConfig, 0o600); err != nil {
		t.Fatal(err)
	}
	restored, err := quota.ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err != nil || !restored.Complete || !restored.CoreRebuilt || len(restored.Actions) != 1 || restored.Actions[0].Kind != "restart_active" || f05RestartCount(t, commands) != 1 {
		t.Fatalf("current effective file recovery = %#v, %v", restored, err)
	}
	f05Emails(t, ctx, api, "vless-main", "keep@example.test")
}

func TestPrepareEffectiveConfigF05MixedRestartKeepsVLESSFiltered(t *testing.T) {
	checkF05Binary(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	api, vless, hy := f05Port(t), f05Port(t), f05Port(t)
	original := f05Config(t, api, vless, hy)
	policy := f05Policy(true)
	policy.NodeQuotaBytes = f05Int64(100)
	db, policies, countersRepo, reports := f05State(t, policy)
	defer db.Close()
	plan := f05Plan(t, ctx, policies, countersRepo)
	effective := f05Effective(t, original, plan)
	active, commands, initial := f05Start(t, api, effective)
	runtime := xray.NewRuntimeStatusProvider()
	request := quota.ApplyEnforcementRequest{Plan: plan, RevisionID: "revision-mixed", CoreType: "xray",
		Core: xray.ConfiguredCore{Binary: officialXray, ConfigPath: active}, CompleteConfig: original,
		EffectiveConfig: effective, APIAddress: f05Address(api), RebuiltStatus: &initial}
	first, err := quota.ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err != nil || !first.Complete || len(first.Actions) != 0 || f05RestartCount(t, commands) != 0 {
		t.Fatalf("mixed prefiltered boot = %#v, %v", first, err)
	}
	f05Emails(t, ctx, api, "vless-main", "keep@example.test")
	f05Emails(t, ctx, api, "hy-main", "hy-keep@example.test")
	policy.ClientEligibilities[3] = trafficpolicy.ClientEligibility{ClientID: "hy-drop", Eligible: true}
	if err := policies.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	request.Plan = f05Plan(t, ctx, policies, countersRepo)
	request.EffectiveConfig = f05Effective(t, original, request.Plan)
	request.Previous, request.RebuiltStatus = &first, nil
	changed, err := quota.ApplyEnforcementPlan(ctx, runtime, reports, request)
	if err != nil || !changed.Complete || !changed.CoreRebuilt || !changed.ConfigReplaced ||
		len(changed.Actions) != 2 || f05RestartCount(t, commands) != 1 {
		t.Fatalf("mixed Hysteria rebuild = %#v, %v", changed, err)
	}
	f05Emails(t, ctx, api, "vless-main", "keep@example.test")
	f05Emails(t, ctx, api, "hy-main", "hy-keep@example.test", "hy-drop@example.test")
	activeBytes, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	var actual struct {
		Inbounds []struct {
			Tag      string `json:"tag"`
			Settings struct {
				Clients []json.RawMessage `json:"clients"`
			} `json:"settings"`
		} `json:"inbounds"`
	}
	if err := json.Unmarshal(activeBytes, &actual); err != nil || len(actual.Inbounds) != 3 || len(actual.Inbounds[0].Settings.Clients) != 1 {
		t.Fatalf("active candidate reintroduced denied VLESS: %s, %v", activeBytes, err)
	}
}

func checkF05Binary(t *testing.T) {
	t.Helper()
	version, err := exec.Command(officialXray, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("official pinned Xray version: %v, %s", err, version)
	}
}

func f05Address(port int) string  { return "127.0.0.1:" + strconv.Itoa(port) }
func f05Int64(value int64) *int64 { return &value }

func f05Port(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func f05Config(t *testing.T, api, vless, hy int) []byte {
	t.Helper()
	inbounds := []any{
		map[string]any{"tag": "vless-main", "listen": "127.0.0.1", "port": vless, "protocol": "vless", "settings": map[string]any{"decryption": "none", "clients": []any{
			map[string]any{"email": "keep@example.test", "id": "11111111-1111-4111-8111-111111111111"},
			map[string]any{"email": "drop@example.test", "id": "22222222-2222-4222-8222-222222222222"}}}},
	}
	if hy != 0 {
		cert, key := testCertificate(t, t.TempDir())
		inbounds = append(inbounds, map[string]any{"tag": "hy-main", "listen": "127.0.0.1", "port": hy, "protocol": "hysteria",
			"settings": map[string]any{"version": 2, "clients": []any{
				map[string]any{"auth": "hy-keep-auth", "email": "hy-keep@example.test"},
				map[string]any{"auth": "hy-drop-auth", "email": "hy-drop@example.test"}}},
			"streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2},
				"tlsSettings": map[string]any{"certificates": []any{map[string]any{"certificateFile": cert, "keyFile": key}}}}})
	}
	inbounds = append(inbounds, map[string]any{"tag": "api", "listen": "127.0.0.1", "port": api, "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}})
	config := map[string]any{"api": map[string]any{"tag": "api", "services": []string{"HandlerService"}}, "inbounds": inbounds,
		"outbounds": []any{map[string]any{"tag": "direct", "protocol": "freedom"}},
		"routing":   map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}}}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func f05Policy(mixed bool) trafficpolicy.TrafficPolicyDocument {
	policy := trafficpolicy.TrafficPolicyDocument{NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut,
		ClientIdentities:    []trafficpolicy.ClientTrafficIdentity{{ClientID: "keep", XrayUserStatIdentity: "keep@example.test"}, {ClientID: "drop", XrayUserStatIdentity: "drop@example.test"}},
		InboundIdentities:   []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "vless-id", XrayTag: "vless-main"}},
		OutboundIdentities:  []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "direct-id", XrayTag: "direct"}},
		ClientEligibilities: []trafficpolicy.ClientEligibility{{ClientID: "keep", Eligible: true}, {ClientID: "drop", Reason: "quota_exhausted"}},
		InboundMemberships:  []trafficpolicy.InboundMembership{{InboundID: "vless-id", Protocol: "vless", ClientIDs: []string{"keep", "drop"}}}}
	if mixed {
		policy.ClientIdentities = append(policy.ClientIdentities, trafficpolicy.ClientTrafficIdentity{ClientID: "hy-keep", XrayUserStatIdentity: "hy-keep@example.test"}, trafficpolicy.ClientTrafficIdentity{ClientID: "hy-drop", XrayUserStatIdentity: "hy-drop@example.test"})
		policy.ClientEligibilities = append(policy.ClientEligibilities, trafficpolicy.ClientEligibility{ClientID: "hy-keep", Eligible: true}, trafficpolicy.ClientEligibility{ClientID: "hy-drop", Reason: "quota_exhausted"})
		policy.InboundIdentities = append(policy.InboundIdentities, trafficpolicy.TaggedTrafficIdentity{ObjectID: "hy-id", XrayTag: "hy-main"})
		policy.InboundMemberships = append(policy.InboundMemberships, trafficpolicy.InboundMembership{InboundID: "hy-id", Protocol: "hysteria", ClientIDs: []string{"hy-keep", "hy-drop"}})
	}
	return policy
}

func f05State(t *testing.T, policy trafficpolicy.TrafficPolicyDocument) (*sql.DB, *statepolicy.Repository, *counters.CounterRepo, *enforcement.EnforcementRepo) {
	t.Helper()
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	policies := statepolicy.NewRepository(db)
	if err := policies.ReplaceCurrentTrafficPolicy(context.Background(), policy); err != nil {
		db.Close()
		t.Fatal(err)
	}
	countersRepo := counters.NewCounterRepo(db)
	if _, err := countersRepo.AddDelta(counters.TrafficScope{Type: "node", ID: "node-a"}, counters.TrafficDelta{}, 0, 0, 0, "initial"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	return db, policies, countersRepo, enforcement.NewEnforcementRepo(db)
}

func f05Plan(t *testing.T, ctx context.Context, policies *statepolicy.Repository, countersRepo *counters.CounterRepo) quota.EnforcementPlan {
	t.Helper()
	plan, err := quota.EvaluateAllPolicies(ctx, "node-a", policies, countersRepo, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func f05Effective(t *testing.T, original []byte, plan quota.EnforcementPlan) []byte {
	t.Helper()
	effective, err := PrepareEffectiveConfig(original, plan)
	if err != nil {
		t.Fatal(err)
	}
	return effective
}

func f05Start(t *testing.T, api int, config []byte) (string, string, xray.RuntimeStatus) {
	t.Helper()
	root := t.TempDir()
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, config, 0o600); err != nil {
		t.Fatal(err)
	}
	if checked, err := xray.TestConfig(officialXray, active); err != nil {
		t.Fatalf("official config check: %#v, %v", checked, err)
	}
	process := exec.Command(officialXray, "run", "-config", active)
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
	commands := filepath.Join(root, "systemctl.commands")
	script := `#!/bin/sh
printf '%s\n' "$1" >> "$XUI_SERVICE_COMMANDS"
case "$1" in
restart)
  old=$(cat "$XUI_SERVICE_PID")
  kill "$old" || exit 7
  sleep 0.2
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
	t.Setenv("XUI_SERVICE_COMMANDS", commands)
	t.Setenv("XUI_SERVICE_PID", pidFile)
	t.Setenv("XUI_SERVICE_BINARY", officialXray)
	t.Setenv("XUI_SERVICE_CONFIG", active)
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
			t.Error("initial official Core did not exit")
		}
		if t.Failed() {
			t.Logf("official Core logs: %s", logs.String())
		}
	})
	deadline := time.Now().Add(5 * time.Second)
	for {
		probeCtx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		_, err := xray.NewUserProvider(f05Address(api)).GetInboundUserEmails(probeCtx, "vless-main")
		cancel()
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("official Core API did not start: %v", err)
		}
		select {
		case <-done:
			t.Fatalf("official Core exited before API ready: %s", logs.String())
		default:
		}
		time.Sleep(20 * time.Millisecond)
	}
	status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(context.Background())
	if err != nil || status.PID != process.Process.Pid {
		t.Fatalf("official Core initial status: %#v, %v", status, err)
	}
	return active, commands, status
}

func f05RestartCount(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(data), "restart\n")
}

func f05Emails(t *testing.T, ctx context.Context, api int, tag string, want ...string) {
	t.Helper()
	got, err := xray.NewUserProvider(f05Address(api)).GetInboundUserEmails(ctx, tag)
	if err != nil || len(got) != len(want) {
		t.Fatalf("running users for %s: %v, %v; want %v", tag, got, err, want)
	}
	for _, email := range got {
		found := false
		for _, expected := range want {
			if email == expected {
				found = true
			}
		}
		if !found {
			t.Fatalf("running users for %s: %v; want %v", tag, got, want)
		}
	}
}
