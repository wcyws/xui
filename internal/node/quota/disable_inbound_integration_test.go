package quota

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

func TestDisableInboundAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray integration test")
	}
	versionOutput, err := exec.Command(binary, "version").Output()
	if err != nil {
		t.Fatalf("read pinned Xray version: %v", err)
	}
	version := strings.TrimSpace(string(versionOutput))
	if !strings.Contains(version, "26.7.28") || !strings.Contains(version, "5ca6f4b") {
		t.Fatalf("XRAY_BINARY version = %q, want pinned v26.7.28 / 5ca6f4b", version)
	}
	t.Logf("pinned Xray: %s", version)

	apiEndpoint := loopbackEndpoint(t)
	targetEndpoint := loopbackEndpoint(t)
	controlEndpoint := loopbackEndpoint(t)
	echo := startEnableVLESSEcho(t)
	targetID := "11111111-1111-4111-8111-111111111111"
	controlID := "22222222-2222-4222-8222-222222222222"
	targetEmail := "disable-inbound-target@example.test"
	controlEmail := "disable-inbound-control@example.test"
	configPath := writePinnedDisableInboundConfig(t, apiEndpoint, targetEndpoint, controlEndpoint, targetID, controlID, targetEmail, controlEmail)
	completeConfig, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read complete config: %v", err)
	}

	process := exec.Command(binary, "run", "-c", configPath)
	var logs bytes.Buffer
	process.Stdout, process.Stderr = &logs, &logs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray: %v", err)
	}
	processDone := make(chan struct{})
	go func() { _ = process.Wait(); close(processDone) }()
	t.Cleanup(func() {
		_ = process.Process.Kill()
		select {
		case <-processDone:
		case <-time.After(2 * time.Second):
			t.Error("pinned Xray did not exit after cleanup")
		}
		if t.Failed() && logs.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", logs.String())
		}
	})
	for _, endpoint := range []string{apiEndpoint, targetEndpoint, controlEndpoint} {
		waitForDisableVLESSClientTCP(t, endpoint, processDone)
	}
	payload := []byte("n06-f09-quota-consumer-roundtrip")
	assertEnableVLESSRoundTrip(t, targetEndpoint, targetID, echo, payload)
	assertEnableVLESSRoundTrip(t, controlEndpoint, controlID, echo, payload)
	assertDisableInboundAPIReturns(t, binary, apiEndpoint)

	provider := xray.NewUserProvider(apiEndpoint)
	err = DisableInbound(context.Background(), provider, InboundDisableRequest{
		InboundID: "stable-target",
		Plan: EnforcementPlan{Inbounds: []InboundPlan{
			{InboundID: "stable-target", XrayTag: "business-target", Protocol: "vless"},
			{InboundID: "stable-control", XrayTag: "business-control", Protocol: "vless"},
		}},
		CompleteConfig: completeConfig,
	})
	if err != nil {
		t.Fatalf("DisableInbound() against pinned Xray: %v", err)
	}
	assertEnableVLESSAuthFails(t, targetEndpoint, targetID, echo, payload)
	assertEnableVLESSRoundTrip(t, controlEndpoint, controlID, echo, payload)
	assertDisableInboundAPIReturns(t, binary, apiEndpoint)
	t.Log("quota consumer resolved the stable target, removed it through the production provider, and preserved the control inbound and API")
}

func writePinnedDisableInboundConfig(t *testing.T, apiEndpoint, targetEndpoint, controlEndpoint, targetID, controlID, targetEmail, controlEmail string) string {
	t.Helper()
	vlessInbound := func(tag, endpoint, id, email string) map[string]any {
		return map[string]any{
			"tag": tag, "listen": "127.0.0.1", "port": portFromEndpoint(endpoint), "protocol": "vless",
			"settings":       map[string]any{"clients": []any{map[string]any{"id": id, "email": email}}, "decryption": "none"},
			"streamSettings": map[string]any{"network": "tcp"},
		}
	}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{"tag": "api", "services": []string{"HandlerService"}},
		"inbounds": []any{
			map[string]any{"tag": "api", "listen": "127.0.0.1", "port": portFromEndpoint(apiEndpoint), "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}},
			vlessInbound("business-target", targetEndpoint, targetID, targetEmail),
			vlessInbound("business-control", controlEndpoint, controlID, controlEmail),
		},
		"outbounds": []any{map[string]any{"tag": "direct", "protocol": "freedom", "settings": map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"}}}}}},
		"routing":   map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}},
	}
	contents, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal pinned Xray config: %v", err)
	}
	path := t.TempDir() + "/config.json"
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write pinned Xray config: %v", err)
	}
	return path
}

func assertDisableInboundAPIReturns(t *testing.T, binary, endpoint string) {
	t.Helper()
	output, err := exec.Command(binary, "api", "lsi", "--server="+endpoint).CombinedOutput()
	if err != nil {
		t.Fatalf("pinned Xray API did not respond: %v (%s)", err, output)
	}
	if len(bytes.TrimSpace(output)) == 0 || !strings.Contains(string(output), "business-control") {
		t.Fatalf("pinned Xray API response = %q, want control inbound", output)
	}
}
