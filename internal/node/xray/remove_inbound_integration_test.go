package xray

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestUserProviderRemoveInboundAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray integration test")
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("XRAY_BINARY is not usable: %v", err)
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

	apiPort := freeTCPPort(t)
	targetPort := freeTCPPort(t)
	controlPort := freeTCPPort(t)
	echo := startLoopbackEcho(t)
	apiEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	targetEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(targetPort))
	controlEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(controlPort))
	targetID := "11111111-1111-4111-8111-111111111111"
	controlID := "22222222-2222-4222-8222-222222222222"
	payload := []byte("n06-f09-remove-inbound-roundtrip")

	configPath := writePinnedRemoveInboundConfig(t, apiPort, targetPort, controlPort, targetID, controlID)
	process := exec.Command(binary, "run", "-c", configPath)
	var logs bytes.Buffer
	process.Stdout = &logs
	process.Stderr = &logs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray: %v", err)
	}
	done := make(chan struct{})
	go func() { _ = process.Wait(); close(done) }()
	t.Cleanup(func() {
		_ = process.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("pinned Xray did not exit after cleanup")
		}
		if t.Failed() && logs.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", logs.String())
		}
	})
	waitForTCP(t, apiEndpoint, done)
	waitForTCP(t, targetEndpoint, done)
	waitForTCP(t, controlEndpoint, done)

	assertVLESSRoundTrip(t, targetEndpoint, targetID, echo, payload)
	assertVLESSRoundTrip(t, controlEndpoint, controlID, echo, payload)
	assertPinnedAPIResponds(t, binary, apiEndpoint)

	provider := NewUserProvider(apiEndpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := provider.RemoveInbound(ctx, "business-target"); err != nil {
		t.Fatalf("RemoveInbound() against pinned Xray: %v", err)
	}
	if _, err := vlessRoundTrip(targetEndpoint, targetID, echo.endpoint, payload); err == nil {
		t.Fatal("removed target inbound still accepted a new VLESS connection")
	}
	if echo.waitForConnection(500 * time.Millisecond) {
		t.Fatal("removed target inbound reached the loopback destination")
	}
	assertVLESSRoundTrip(t, controlEndpoint, controlID, echo, payload)
	assertPinnedAPIResponds(t, binary, apiEndpoint)

	unknownTagErr := provider.RemoveInbound(ctx, "missing-inbound")
	if unknownTagErr == nil || errors.Unwrap(unknownTagErr) == nil {
		t.Fatalf("RemoveInbound() unknown tag error = %v, want wrapped Core error", unknownTagErr)
	}
	if !strings.Contains(errors.Unwrap(unknownTagErr).Error(), "not enough information") {
		t.Fatalf("RemoveInbound() unknown tag cause = %v, want the pinned Core cause", errors.Unwrap(unknownTagErr))
	}
	t.Logf("pinned Xray unknown-tag cause: %q", errors.Unwrap(unknownTagErr))

	canceled, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()
	err = provider.RemoveInbound(canceled, "business-control")
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("RemoveInbound() canceled error = %v, want context cancellation", err)
	}
}

func writePinnedRemoveInboundConfig(t *testing.T, apiPort, targetPort, controlPort int, targetID, controlID string) string {
	t.Helper()
	vlessInbound := func(tag string, port int, id string) map[string]any {
		return map[string]any{
			"tag": tag, "listen": "127.0.0.1", "port": port, "protocol": "vless",
			"settings": map[string]any{
				"clients":    []any{map[string]any{"id": id, "email": tag + "@example.test"}},
				"decryption": "none",
			},
			"streamSettings": map[string]any{"network": "tcp"},
		}
	}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{"tag": "api", "services": []string{"HandlerService"}},
		"inbounds": []any{
			map[string]any{"tag": "api", "listen": "127.0.0.1", "port": apiPort, "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}},
			vlessInbound("business-target", targetPort, targetID),
			vlessInbound("business-control", controlPort, controlID),
		},
		"outbounds": []any{map[string]any{
			"tag": "direct", "protocol": "freedom",
			"settings": map[string]any{"finalRules": []any{map[string]any{"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"}}}},
		}},
		"routing": map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}},
	}
	contents, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal pinned Xray test config: %v", err)
	}
	path := t.TempDir() + "/config.json"
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write pinned Xray test config: %v", err)
	}
	return path
}

func assertPinnedAPIResponds(t *testing.T, binary, endpoint string) {
	t.Helper()
	output, err := exec.Command(binary, "api", "lsi", "--server="+endpoint).CombinedOutput()
	if err != nil {
		t.Fatalf("pinned Xray API did not respond: %v (%s)", err, output)
	}
	if len(bytes.TrimSpace(output)) == 0 {
		t.Fatal("pinned Xray API returned an empty response")
	}
	if !strings.Contains(string(output), "business-control") {
		t.Fatalf("pinned Xray API response = %q, missing control inbound", output)
	}
}
