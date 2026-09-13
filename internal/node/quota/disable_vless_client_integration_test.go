package quota

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

func TestDisableVLESSClientAgainstPinnedXray(t *testing.T) {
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

	apiEndpoint := loopbackEndpoint(t)
	requestedA := loopbackEndpoint(t)
	requestedB := loopbackEndpoint(t)
	untouched := loopbackEndpoint(t)
	targetEmail := "disable-target@example.test"
	controlEmail := "disable-control@example.test"
	configPath := writePinnedDisableVLESSClientConfig(
		t,
		portFromEndpoint(apiEndpoint),
		portFromEndpoint(requestedA),
		portFromEndpoint(requestedB),
		portFromEndpoint(untouched),
		targetEmail,
		controlEmail,
	)

	process := exec.Command(binary, "run", "-c", configPath)
	var logs bytes.Buffer
	process.Stdout = &logs
	process.Stderr = &logs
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
		}
		if t.Failed() && logs.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", logs.String())
		}
	})

	waitForDisableVLESSClientTCP(t, apiEndpoint, processDone)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "vless-requested-a", targetEmail, controlEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "vless-requested-b", targetEmail, controlEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "vless-untouched", targetEmail, controlEmail)

	provider := xray.NewUserProvider(apiEndpoint)
	if err := DisableVLESSClient(context.Background(), provider, VLESSClientBinding{
		Email:       targetEmail,
		InboundTags: []string{"vless-requested-a", "vless-requested-b"},
	}); err != nil {
		t.Fatalf("DisableVLESSClient() against pinned Xray: %v", err)
	}

	assertPinnedXrayUsers(t, binary, apiEndpoint, "vless-requested-a", controlEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "vless-requested-b", controlEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "vless-untouched", targetEmail, controlEmail)
}

func writePinnedDisableVLESSClientConfig(t *testing.T, apiPort, requestedAPort, requestedBPort, untouchedPort int, targetEmail, controlEmail string) string {
	t.Helper()
	const (
		targetID  = "11111111-1111-4111-8111-111111111111"
		controlID = "22222222-2222-4222-8222-222222222222"
	)
	users := []any{
		map[string]any{"id": targetID, "email": targetEmail},
		map[string]any{"id": controlID, "email": controlEmail},
	}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{
			"tag":      "api",
			"services": []string{"HandlerService"},
		},
		"inbounds": []any{
			map[string]any{
				"tag":      "api",
				"listen":   "127.0.0.1",
				"port":     apiPort,
				"protocol": "dokodemo-door",
				"settings": map[string]any{"address": "127.0.0.1"},
			},
			vlessInboundConfig("vless-requested-a", requestedAPort, users),
			vlessInboundConfig("vless-requested-b", requestedBPort, users),
			vlessInboundConfig("vless-untouched", untouchedPort, users),
		},
		"outbounds": []any{
			map[string]any{"tag": "direct", "protocol": "freedom"},
		},
		"routing": map[string]any{
			"rules": []any{
				map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"},
			},
		},
	}
	contents, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		t.Fatalf("marshal pinned Xray config: %v", err)
	}
	configPath := t.TempDir() + "/config.json"
	if err := os.WriteFile(configPath, contents, 0o600); err != nil {
		t.Fatalf("write pinned Xray config: %v", err)
	}
	return configPath
}

func vlessInboundConfig(tag string, port int, users []any) map[string]any {
	return map[string]any{
		"tag":      tag,
		"listen":   "127.0.0.1",
		"port":     port,
		"protocol": "vless",
		"settings": map[string]any{
			"clients":    users,
			"decryption": "none",
		},
		"streamSettings": map[string]any{"network": "tcp"},
	}
}

func assertPinnedXrayUsers(t *testing.T, binary, endpoint, tag string, expectedEmails ...string) {
	t.Helper()
	output, err := exec.Command(binary, "api", "inbounduser", "--server="+endpoint, "-tag="+tag).CombinedOutput()
	if err != nil {
		t.Fatalf("query pinned Xray users for %s: %v", tag, err)
	}
	var response struct {
		Users []struct {
			Email string `json:"email"`
		} `json:"users"`
	}
	if err := json.Unmarshal(output, &response); err != nil {
		t.Fatalf("decode pinned Xray users for %s: %v", tag, err)
	}
	got := make(map[string]bool, len(response.Users))
	for _, user := range response.Users {
		got[user.Email] = true
	}
	if len(got) != len(expectedEmails) {
		t.Fatalf("pinned Xray users for %s = %d, want %d", tag, len(got), len(expectedEmails))
	}
	for _, email := range expectedEmails {
		if !got[email] {
			t.Fatalf("pinned Xray users for %s missing %q", tag, email)
		}
	}
}

func loopbackEndpoint(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve loopback port: %v", err)
	}
	endpoint := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release loopback port: %v", err)
	}
	return endpoint
}

func portFromEndpoint(endpoint string) int {
	_, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		panic(err)
	}
	value, err := strconv.Atoi(port)
	if err != nil {
		panic(err)
	}
	return value
}

func waitForDisableVLESSClientTCP(t *testing.T, endpoint string, processDone <-chan struct{}) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", endpoint, 200*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return
		}
		select {
		case <-processDone:
			t.Fatalf("pinned Xray exited before %s became ready", endpoint)
		default:
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("pinned Xray endpoint %s did not become ready", endpoint)
}
