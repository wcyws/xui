package deploy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

// The script controls a real pinned Core process and exposes its PID to the
// production status provider. It isolates the host unit file and systemd; the
// test does not claim to exercise production systemd deployment/binding.
func TestInstallEffectiveConfigRealCoreAndF05(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("pinned official Xray: %v, %s", err, version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	root := t.TempDir()
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	complete := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	db, err := statecore.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	policy := effectiveTestPolicy()
	policyRepo := statepolicy.NewRepository(db)
	if err := policyRepo.ReplaceCurrentTrafficPolicy(ctx, policy); err != nil {
		t.Fatal(err)
	}
	counterRepo := counters.NewCounterRepo(db)
	if _, err := counterRepo.AddDelta(counters.TrafficScope{Type: "node", ID: "node-a"}, counters.TrafficDelta{}, 0, 0, 0, "initial"); err != nil {
		t.Fatal(err)
	}
	plan, err := quota.EvaluateAllPolicies(ctx, "node-a", policyRepo, counterRepo, time.Now())
	if err != nil || len(plan.Inbounds) != 2 || plan.Inbounds[0].Members[1].Decision.Allowed || plan.Inbounds[1].Members[1].Decision.Allowed {
		t.Fatalf("production F01 plan = %#v, %v", plan, err)
	}

	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, complete, 0o640); err != nil {
		t.Fatal(err)
	}
	core := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	runtime := newEffectiveTestRuntime(t, root)
	old, err := runtime.StartConfiguredCore(ctx, core)
	if err != nil || old.PID <= 0 {
		t.Fatalf("old official Core start = %#v, %v", old, err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 2)
	oldBytes, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}

	input := EffectiveInstallInput{RevisionID: "revision-mixed", Core: core, CompleteConfig: complete, Plan: plan}
	bad := input
	bad.CompleteConfig = bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(bad.CompleteConfig, complete) {
		t.Fatal("test did not corrupt outbound protocol")
	}
	rejected, err := InstallEffectiveConfig(ctx, runtime, bad)
	if err == nil || !strings.Contains(err.Error(), "phase=check") || !errors.Is(err, xray.ErrConfigInvalid) ||
		rejected.Check.RevisionID != input.RevisionID || rejected.Check.TestResult.ExitCode != 23 ||
		rejected.ConfigReplaced || rejected.StopStatus.PID != 0 || rejected.RebuiltStatus.PID != 0 || runtime.stops != 0 || runtime.starts != 1 {
		t.Fatalf("rejected candidate: check=%#v replaced=%t, error=%v; calls stop=%d start=%d", rejected.Check, rejected.ConfigReplaced, err, runtime.stops, runtime.starts)
	}
	if current, readErr := os.ReadFile(active); readErr != nil || !bytes.Equal(current, oldBytes) {
		t.Fatalf("check rejection changed active file: %v", readErr)
	}
	if current, statusErr := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx); statusErr != nil || current.PID != old.PID {
		t.Fatalf("check rejection changed old Core: %#v, %v", current, statusErr)
	}
	t.Setenv("XUI_STOP_IGNORED", "1")
	stillRunning, err := InstallEffectiveConfig(ctx, runtime, input)
	t.Setenv("XUI_STOP_IGNORED", "")
	if err == nil || !strings.Contains(err.Error(), "phase=stop") || stillRunning.StopStatus.PID != old.PID ||
		stillRunning.ConfigReplaced || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatalf("nonzero stopped PID: stop=%#v replaced=%t error=%v; calls stop=%d start=%d", stillRunning.StopStatus, stillRunning.ConfigReplaced, err, runtime.stops, runtime.starts)
	}
	if current, readErr := os.ReadFile(active); readErr != nil || !bytes.Equal(current, oldBytes) {
		t.Fatalf("nonzero stopped PID changed active file: %v", readErr)
	}

	installed, err := InstallEffectiveConfig(ctx, runtime, input)
	if err != nil || !installed.ConfigReplaced || installed.Check.RevisionID != input.RevisionID ||
		!installed.Check.TestResult.Started || installed.Check.TestResult.ExitCode != 0 ||
		installed.StopStatus.PID != 0 || installed.RebuiltStatus.PID <= 0 || installed.RebuiltStatus.PID == old.PID ||
		installed.RevisionID != input.RevisionID || installed.Core != core || runtime.stops != 2 || runtime.starts != 2 {
		t.Fatalf("effective install: check=%#v stop=%#v rebuilt=%#v replaced=%t, error=%v; calls stop=%d start=%d", installed.Check, installed.StopStatus, installed.RebuiltStatus, installed.ConfigReplaced, err, runtime.stops, runtime.starts)
	}
	if current, readErr := os.ReadFile(active); readErr != nil || !bytes.Equal(current, installed.EffectiveConfig) {
		t.Fatalf("active file differs from current candidate: %v", readErr)
	}
	if mode, statErr := os.Stat(active); statErr != nil || mode.Mode().Perm() != 0o640 {
		t.Fatalf("active file mode: %v, %v", mode, statErr)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 1)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	if !bytes.Contains(complete, []byte("hy-drop-auth")) || bytes.Contains(installed.EffectiveConfig, []byte("hy-drop-auth")) {
		t.Fatal("original auth source or effective filter changed")
	}
	report, err := quota.ApplyEnforcementPlan(ctx, xray.NewRuntimeStatusProvider(), enforcement.NewEnforcementRepo(db), quota.ApplyEnforcementRequest{
		Plan: plan, RevisionID: input.RevisionID, CoreType: "xray", Core: core,
		CompleteConfig: complete, EffectiveConfig: installed.EffectiveConfig,
		APIAddress: apiAddress, RebuiltStatus: &installed.RebuiltStatus,
	})
	if err != nil || !report.Complete || !report.CoreRebuilt || report.CoreBootID == "" || len(report.Recorded) == 0 {
		t.Fatalf("production F05 consumption = %#v, %v", report, err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 1)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)

	// The candidate remains valid for -test. Occupying the business port only
	// after Stop makes the real Core start fail after the single file rename.
	var occupied net.Listener
	runtime.afterStop = func() error {
		var listenErr error
		occupied, listenErr = net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort)))
		return listenErr
	}
	defer func() {
		if occupied != nil {
			occupied.Close()
		}
	}()
	failed, err := InstallEffectiveConfig(ctx, runtime, input)
	var exitErr *exec.ExitError
	if err == nil || !strings.Contains(err.Error(), "phase=start") || !errors.As(err, &exitErr) ||
		!failed.ConfigReplaced || failed.Check.TestResult.ExitCode != 0 || failed.StopStatus.PID != 0 ||
		failed.RebuiltStatus.PID != 0 || runtime.stops != 3 || runtime.starts != 3 {
		t.Fatalf("real start failure: check=%#v stop=%#v rebuilt=%#v replaced=%t, error=%v; calls stop=%d start=%d", failed.Check, failed.StopStatus, failed.RebuiltStatus, failed.ConfigReplaced, err, runtime.stops, runtime.starts)
	}
	if current, readErr := os.ReadFile(active); readErr != nil || !bytes.Equal(current, failed.EffectiveConfig) {
		t.Fatalf("start failure lost replaced file fact: %v", readErr)
	}
	coreLog, logErr := os.ReadFile(filepath.Join(root, "xray.log"))
	if logErr != nil || !bytes.Contains(coreLog, []byte("address already in use")) {
		t.Fatalf("expected real Core port binding error: %v, %s", logErr, coreLog)
	}
	if status, statusErr := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx); statusErr != nil || status.PID != 0 {
		t.Fatalf("start failure status = %#v, %v", status, statusErr)
	}
	occupied.Close()
	occupied = nil
	runtime.afterStop = nil
	if err := os.Remove(active); err != nil {
		t.Fatal(err)
	}
	first, err := InstallEffectiveConfig(ctx, runtime, input)
	if err != nil || !first.ConfigReplaced || first.RebuiltStatus.PID <= 0 {
		t.Fatalf("first install: replaced=%t rebuilt=%#v error=%v", first.ConfigReplaced, first.RebuiltStatus, err)
	}
	if mode, statErr := os.Stat(active); statErr != nil || mode.Mode().Perm() != 0o600 {
		t.Fatalf("first install file mode: %v, %v", mode, statErr)
	}
	if candidates, globErr := filepath.Glob(filepath.Join(root, ".xui-effective-*.json")); globErr != nil || len(candidates) != 0 {
		t.Fatalf("temporary candidates remain: %v, %v", candidates, globErr)
	}
}

func effectiveTestPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func effectiveTestConfig(t *testing.T, root string, api, vless, hysteria int) []byte {
	t.Helper()
	cert, key := currentBundleTestCertificate(t, root)
	config := map[string]any{
		"api": map[string]any{"tag": "api", "services": []string{"HandlerService"}},
		"inbounds": []any{
			map[string]any{"tag": "vless-main", "listen": "127.0.0.1", "port": vless, "protocol": "vless", "settings": map[string]any{"decryption": "none", "clients": []any{
				map[string]any{"email": "keep@example.test", "id": "11111111-1111-4111-8111-111111111111"},
				map[string]any{"email": "drop@example.test", "id": "22222222-2222-4222-8222-222222222222"},
			}}},
			map[string]any{"tag": "hy-main", "listen": "127.0.0.1", "port": hysteria, "protocol": "hysteria", "settings": map[string]any{"version": 2, "clients": []any{
				map[string]any{"auth": "hy-keep-auth", "email": "hy-keep@example.test"},
				map[string]any{"auth": "hy-drop-auth", "email": "hy-drop@example.test"},
			}}, "streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2},
				"tlsSettings": map[string]any{"certificates": []any{map[string]any{"certificateFile": cert, "keyFile": key}}}}},
			map[string]any{"tag": "api", "listen": "127.0.0.1", "port": api, "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}},
		},
		"outbounds": []any{map[string]any{"tag": "direct", "protocol": "freedom"}},
		"routing":   map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}},
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func effectiveTestPolicy() trafficpolicy.TrafficPolicyDocument {
	max := int64(100)
	return trafficpolicy.TrafficPolicyDocument{
		NodeUsageMode: trafficpolicy.NodeUsageModeSumInOut, NodeQuotaBytes: &max,
		ClientIdentities: []trafficpolicy.ClientTrafficIdentity{
			{ClientID: "keep", XrayUserStatIdentity: "keep@example.test"}, {ClientID: "drop", XrayUserStatIdentity: "drop@example.test"},
			{ClientID: "hy-keep", XrayUserStatIdentity: "hy-keep@example.test"}, {ClientID: "hy-drop", XrayUserStatIdentity: "hy-drop@example.test"},
		},
		InboundIdentities:  []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "vless-id", XrayTag: "vless-main"}, {ObjectID: "hy-id", XrayTag: "hy-main"}},
		OutboundIdentities: []trafficpolicy.TaggedTrafficIdentity{{ObjectID: "direct-id", XrayTag: "direct"}},
		ClientEligibilities: []trafficpolicy.ClientEligibility{
			{ClientID: "keep", Eligible: true}, {ClientID: "drop", Reason: "quota_exhausted"},
			{ClientID: "hy-keep", Eligible: true}, {ClientID: "hy-drop", Reason: "quota_exhausted"},
		},
		InboundMemberships: []trafficpolicy.InboundMembership{
			{InboundID: "vless-id", Protocol: "vless", ClientIDs: []string{"keep", "drop"}},
			{InboundID: "hy-id", Protocol: "hysteria", ClientIDs: []string{"hy-keep", "hy-drop"}},
		},
	}
}

type effectiveTestRuntime struct {
	t         *testing.T
	stops     int
	starts    int
	afterStop func() error
}

func newEffectiveTestRuntime(t *testing.T, root string) *effectiveTestRuntime {
	t.Helper()
	pid := filepath.Join(root, "service.pid")
	if err := os.WriteFile(pid, []byte("0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	commands := filepath.Join(root, "systemctl.commands")
	script := `#!/bin/sh
printf '%s\n' "$1" >> "$XUI_SERVICE_COMMANDS"
case "$1" in
stop)
  if [ "$XUI_STOP_IGNORED" = "1" ]; then exit 0; fi
  old=$(cat "$XUI_SERVICE_PID")
  if [ "$old" -gt 0 ]; then kill "$old" || exit 7; fi
  printf '0\n' > "$XUI_SERVICE_PID"
  sleep 0.3
  ;;
start)
  "$XUI_SERVICE_BINARY" run -config "$XUI_SERVICE_CONFIG" >"$XUI_SERVICE_LOG" 2>&1 &
  new=$!
  for n in $(seq 1 40); do
    if ! kill -0 "$new" 2>/dev/null; then
      printf '0\n' > "$XUI_SERVICE_PID"
      exit 9
    fi
    actual=$(readlink "/proc/$new/exe")
    if [ "$actual" = "$XUI_SERVICE_BINARY" ]; then
      sleep 0.5
      if [ "$(readlink "/proc/$new/exe")" = "$XUI_SERVICE_BINARY" ]; then
        printf '%s\n' "$new" > "$XUI_SERVICE_PID"
        exit 0
      fi
      printf '0\n' > "$XUI_SERVICE_PID"
      exit 9
    fi
    sleep 0.05
  done
  printf '0\n' > "$XUI_SERVICE_PID"
  exit 9
  ;;
show)
  case "$3" in
    --property=MainPID)
      pid=$(cat "$XUI_SERVICE_PID")
      printf 'MainPID=%s\nExecMainStartTimestamp=n/a\nExecMainStatus=0\n' "$pid"
      ;;
    *) exit 11 ;;
  esac
  ;;
*) exit 11 ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "systemctl"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_SERVICE_PID", pid)
	t.Setenv("XUI_SERVICE_COMMANDS", commands)
	t.Setenv("XUI_SERVICE_LOG", filepath.Join(root, "xray.log"))
	t.Cleanup(func() {
		data, err := os.ReadFile(pid)
		if err == nil {
			current, parseErr := strconv.Atoi(strings.TrimSpace(string(data)))
			if parseErr == nil && current > 0 {
				if process, findErr := os.FindProcess(current); findErr == nil {
					_ = process.Kill()
				}
			}
		}
		if t.Failed() {
			logs, _ := os.ReadFile(filepath.Join(root, "xray.log"))
			t.Logf("official Core log: %s", logs)
		}
	})
	return &effectiveTestRuntime{t: t}
}

func (r *effectiveTestRuntime) StopActive(ctx context.Context) (xray.RuntimeStatus, error) {
	r.stops++
	status, err := xray.NewRuntimeStatusProvider().StopActive(ctx)
	if err == nil && r.afterStop != nil {
		err = r.afterStop()
	}
	return status, err
}

func (r *effectiveTestRuntime) StartConfiguredCore(ctx context.Context, core xray.ConfiguredCore) (xray.RuntimeStatus, error) {
	r.starts++
	command := exec.CommandContext(ctx, "systemctl", "start", "xray.service")
	command.Env = append(os.Environ(), "XUI_SERVICE_BINARY="+core.Binary, "XUI_SERVICE_CONFIG="+core.ConfigPath)
	if _, err := command.Output(); err != nil {
		status, statusErr := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)
		if statusErr != nil {
			r.t.Fatalf("observe failed start: %v", statusErr)
		}
		return status, err
	}
	status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx)
	if err != nil || status.PID <= 0 {
		return status, err
	}
	return status, nil
}

func effectiveWaitForUsers(t *testing.T, ctx context.Context, api, tag string, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		probe, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
		users, err := xray.NewUserProvider(api).GetInboundUserEmails(probe, tag)
		cancel()
		if err == nil && len(users) == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("running users for %s: %v, %v; want %d", tag, users, err, want)
		}
		time.Sleep(25 * time.Millisecond)
	}
}
