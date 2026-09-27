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

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAddVLESSUserAgainstPinnedXray(t *testing.T) {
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

	apiPort := freeTCPPort(t)
	requestedPort := freeTCPPort(t)
	unrequestedPort := freeTCPPort(t)
	echo := startLoopbackEcho(t)
	apiEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	requestedEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(requestedPort))
	unrequestedEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(unrequestedPort))
	target := VLESSUser{
		UUID:      "11111111-1111-4111-8111-111111111111",
		CoreEmail: "add-target@example.test",
	}
	requestedControl := VLESSUser{
		UUID:      "22222222-2222-4222-8222-222222222222",
		CoreEmail: "requested-control@example.test",
	}
	unrequestedControl := VLESSUser{
		UUID:      "33333333-3333-4333-8333-333333333333",
		CoreEmail: "unrequested-control@example.test",
	}
	payload := []byte("n04-f07-add-vless-user-roundtrip")

	configPath := writePinnedXrayAddTestConfig(t, apiPort, requestedPort, unrequestedPort, requestedControl, unrequestedControl)
	process := exec.Command(binary, "run", "-c", configPath)
	var xrayLogs bytes.Buffer
	process.Stdout = &xrayLogs
	process.Stderr = &xrayLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start pinned Xray: %v", err)
	}
	processDone := make(chan struct{})
	go func() {
		_ = process.Wait()
		close(processDone)
	}()
	t.Cleanup(func() {
		_ = process.Process.Kill()
		select {
		case <-processDone:
		case <-time.After(2 * time.Second):
			t.Error("pinned Xray did not exit after cleanup")
			return
		}
		if t.Failed() && xrayLogs.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", xrayLogs.String())
		}
	})
	waitForTCP(t, apiEndpoint, processDone)
	waitForTCP(t, requestedEndpoint, processDone)
	waitForTCP(t, unrequestedEndpoint, processDone)

	assertXrayUsers(t, binary, apiEndpoint, "requested", requestedControl.CoreEmail)
	assertXrayUsers(t, binary, apiEndpoint, "unrequested", unrequestedControl.CoreEmail)
	assertVLESSAuthFails(t, requestedEndpoint, target.UUID, echo, payload)
	assertVLESSRoundTrip(t, requestedEndpoint, requestedControl.UUID, echo, payload)
	assertVLESSRoundTrip(t, unrequestedEndpoint, unrequestedControl.UUID, echo, payload)

	provider := NewUserProvider(apiEndpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := provider.AddVLESSUser(ctx, "requested", target); err != nil {
		t.Fatalf("AddVLESSUser() against pinned Xray: %v", err)
	}
	assertXrayUsers(t, binary, apiEndpoint, "requested", requestedControl.CoreEmail, target.CoreEmail)
	assertXrayUsers(t, binary, apiEndpoint, "unrequested", unrequestedControl.CoreEmail)
	assertVLESSRoundTrip(t, requestedEndpoint, target.UUID, echo, payload)
	assertVLESSAuthFails(t, unrequestedEndpoint, target.UUID, echo, payload)
	assertVLESSRoundTrip(t, requestedEndpoint, requestedControl.UUID, echo, payload)
	assertVLESSRoundTrip(t, unrequestedEndpoint, unrequestedControl.UUID, echo, payload)

	unknownTagErr := provider.AddVLESSUser(ctx, "missing-inbound", VLESSUser{
		UUID:      "44444444-4444-4444-8444-444444444444",
		CoreEmail: "missing-inbound@example.test",
	})
	if unknownTagErr == nil || errors.Unwrap(unknownTagErr) == nil {
		t.Fatalf("AddVLESSUser() unknown tag error = %v, want wrapped Core error", unknownTagErr)
	}
	if status.Code(errors.Unwrap(unknownTagErr)) != codes.Unknown || !strings.Contains(errors.Unwrap(unknownTagErr).Error(), "handler not found: missing-inbound") {
		t.Fatalf("AddVLESSUser() Core cause = %v, want missing handler", errors.Unwrap(unknownTagErr))
	}
	t.Logf("pinned Xray Core error: %q", errors.Unwrap(unknownTagErr))

	canceled, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()
	err = provider.AddVLESSUser(canceled, "requested", VLESSUser{
		UUID:      "55555555-5555-4555-8555-555555555555",
		CoreEmail: "canceled@example.test",
	})
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("AddVLESSUser() canceled error = %v, want context cancellation", err)
	}
	assertXrayUsers(t, binary, apiEndpoint, "requested", requestedControl.CoreEmail, target.CoreEmail)
}

func assertVLESSAuthFails(t *testing.T, endpoint, id string, echo *loopbackEcho, payload []byte) {
	t.Helper()
	if _, err := vlessRoundTrip(endpoint, id, echo.endpoint, payload); err == nil {
		t.Fatalf("VLESS user %s authenticated on %s unexpectedly", id, endpoint)
	}
	if echo.waitForConnection(500 * time.Millisecond) {
		t.Fatalf("VLESS user %s reached the loopback destination on %s", id, endpoint)
	}
}

func writePinnedXrayAddTestConfig(t *testing.T, apiPort, requestedPort, unrequestedPort int, requestedControl, unrequestedControl VLESSUser) string {
	t.Helper()
	vlessInbound := func(tag string, port int, user VLESSUser) map[string]any {
		return map[string]any{
			"tag":      tag,
			"listen":   "127.0.0.1",
			"port":     port,
			"protocol": "vless",
			"settings": map[string]any{
				"clients":    []any{map[string]any{"id": user.UUID, "email": user.CoreEmail}},
				"decryption": "none",
			},
			"streamSettings": map[string]any{"network": "tcp"},
		}
	}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{"tag": "api", "services": []string{"HandlerService"}},
		"inbounds": []any{
			map[string]any{
				"tag":      "api",
				"listen":   "127.0.0.1",
				"port":     apiPort,
				"protocol": "dokodemo-door",
				"settings": map[string]any{"address": "127.0.0.1"},
			},
			vlessInbound("requested", requestedPort, requestedControl),
			vlessInbound("unrequested", unrequestedPort, unrequestedControl),
		},
		"outbounds": []any{
			map[string]any{
				"tag":      "direct",
				"protocol": "freedom",
				"settings": map[string]any{
					"finalRules": []any{map[string]any{
						"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"},
					}},
				},
			},
		},
		"routing": map[string]any{
			"rules": []any{map[string]any{
				"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api",
			}},
		},
	}
	contents, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal pinned Xray test config: %v", err)
	}
	configPath := t.TempDir() + "/config.json"
	if err := os.WriteFile(configPath, contents, 0o600); err != nil {
		t.Fatalf("write pinned Xray test config: %v", err)
	}
	return configPath
}
