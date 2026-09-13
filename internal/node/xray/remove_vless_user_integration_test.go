package xray

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

func TestRemoveVLESSUserAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray integration test")
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("XRAY_BINARY is not usable: %v", err)
	}

	apiPort := freeTCPPort(t)
	vlessPort := freeTCPPort(t)
	echo := startLoopbackEcho(t)
	apiEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	vlessEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort))
	targetEmail := "remove-target@example.test"
	keepEmail := "keep-user@example.test"
	targetID := "11111111-1111-4111-8111-111111111111"
	keepID := "22222222-2222-4222-8222-222222222222"
	payload := []byte("n04-f08-remove-vless-user-roundtrip")

	versionOutput, err := exec.Command(binary, "version").Output()
	if err != nil {
		t.Fatalf("read pinned Xray version: %v", err)
	}
	version := strings.TrimSpace(string(versionOutput))
	if !strings.Contains(version, "26.7.28") || !strings.Contains(version, "5ca6f4b") {
		t.Fatalf("XRAY_BINARY version = %q, want pinned v26.7.28 / 5ca6f4b", version)
	}
	t.Logf("pinned Xray: %s", version)

	configPath := writePinnedXrayTestConfig(t, apiPort, vlessPort, targetID, targetEmail, keepID, keepEmail)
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
	waitForTCP(t, vlessEndpoint, processDone)
	assertXrayUsers(t, binary, apiEndpoint, "vless-test", targetEmail, keepEmail)
	assertVLESSRoundTrip(t, vlessEndpoint, targetID, echo, payload)
	assertVLESSRoundTrip(t, vlessEndpoint, keepID, echo, payload)

	provider := NewUserProvider(apiEndpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := provider.RemoveVLESSUser(ctx, "vless-test", targetEmail); err != nil {
		t.Fatalf("RemoveVLESSUser() against pinned Xray: %v", err)
	}
	assertXrayUsers(t, binary, apiEndpoint, "vless-test", keepEmail)
	if _, err := vlessRoundTrip(vlessEndpoint, targetID, echo.endpoint, payload); err == nil {
		t.Fatal("removed target VLESS user still authenticated")
	}
	if echo.waitForConnection(500 * time.Millisecond) {
		t.Fatal("removed target VLESS user reached the loopback destination")
	}
	if got, err := vlessRoundTrip(vlessEndpoint, keepID, echo.endpoint, payload); err != nil {
		t.Fatalf("control VLESS user failed after target removal: %v", err)
	} else if !bytes.Equal(got, payload) {
		t.Fatalf("control VLESS round-trip = %q, want %q", got, payload)
	}
	if !echo.waitForConnection(time.Second) {
		t.Fatal("control VLESS user did not reach the loopback destination")
	}

	unknownTagErr := provider.RemoveVLESSUser(ctx, "missing-inbound", keepEmail)
	assertCoreRemovalError(t, unknownTagErr, "app/proxyman/command: failed to get handler: missing-inbound > app/proxyman/inbound: handler not found: missing-inbound")
	unknownUserErr := provider.RemoveVLESSUser(ctx, "vless-test", "missing-user@example.test")
	assertCoreRemovalError(t, unknownUserErr, "proxy/vless: User missing-user@example.test not found.")
	canceled, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()
	err = provider.RemoveVLESSUser(canceled, "vless-test", keepEmail)
	if err == nil || (!errors.Is(err, context.Canceled) && !strings.Contains(err.Error(), "context canceled")) {
		t.Fatalf("RemoveVLESSUser() canceled error = %v, want context cancellation", err)
	}
}

func writePinnedXrayTestConfig(t *testing.T, apiPort, vlessPort int, targetID, targetEmail, keepID, keepEmail string) string {
	t.Helper()
	config := map[string]any{
		"log": map[string]any{
			"loglevel": "warning",
		},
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
			map[string]any{
				"tag":      "vless-test",
				"listen":   "127.0.0.1",
				"port":     vlessPort,
				"protocol": "vless",
				"settings": map[string]any{
					"clients": []any{
						map[string]any{"id": targetID, "email": targetEmail},
						map[string]any{"id": keepID, "email": keepEmail},
					},
					"decryption": "none",
				},
				"streamSettings": map[string]any{"network": "tcp"},
			},
		},
		"outbounds": []any{
			map[string]any{
				"tag":      "direct",
				"protocol": "freedom",
				"settings": map[string]any{
					"finalRules": []any{
						map[string]any{
							"action":  "allow",
							"network": "tcp",
							"ip":      []string{"127.0.0.0/8"},
						},
					},
				},
			},
		},
		"routing": map[string]any{
			"rules": []any{
				map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"},
			},
		},
	}
	contents, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		t.Fatalf("marshal pinned Xray test config: %v", err)
	}
	configPath := t.TempDir() + "/config.json"
	if err := os.WriteFile(configPath, contents, 0o600); err != nil {
		t.Fatalf("write pinned Xray test config: %v", err)
	}
	return configPath
}

func assertXrayUsers(t *testing.T, binary, endpoint, tag string, expectedEmails ...string) {
	t.Helper()
	output, err := exec.Command(binary, "api", "inbounduser", "--server="+endpoint, "-tag="+tag).CombinedOutput()
	if err != nil {
		t.Fatalf("query pinned Xray inbound users: %v", err)
	}
	var response struct {
		Users []struct {
			Email string `json:"email"`
		} `json:"users"`
	}
	if err := json.Unmarshal(output, &response); err != nil {
		t.Fatalf("decode pinned Xray inbound users: %v", err)
	}
	got := make(map[string]bool, len(response.Users))
	for _, user := range response.Users {
		got[user.Email] = true
	}
	if len(got) != len(expectedEmails) {
		t.Fatalf("pinned Xray user count = %d, want %d", len(got), len(expectedEmails))
	}
	for _, email := range expectedEmails {
		if !got[email] {
			t.Fatalf("pinned Xray users missing %q", email)
		}
	}
}

func assertVLESSRoundTrip(t *testing.T, endpoint, id string, echo *loopbackEcho, payload []byte) {
	t.Helper()
	got, err := vlessRoundTrip(endpoint, id, echo.endpoint, payload)
	if err != nil {
		t.Fatalf("VLESS round-trip for %s: %v", id, err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("VLESS round-trip = %q, want %q", got, payload)
	}
	if !echo.waitForConnection(time.Second) {
		t.Fatalf("VLESS round-trip for %s did not reach the loopback destination", id)
	}
}

func vlessRoundTrip(endpoint, id, destination string, payload []byte) ([]byte, error) {
	connection, err := net.DialTimeout("tcp", endpoint, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer connection.Close()
	_ = connection.SetDeadline(time.Now().Add(2 * time.Second))

	decodedID, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil || len(decodedID) != 16 {
		return nil, fmt.Errorf("decode VLESS UUID: %w", err)
	}
	destinationHost, destinationPort, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, fmt.Errorf("split VLESS destination: %w", err)
	}
	port, err := strconv.ParseUint(destinationPort, 10, 16)
	if err != nil {
		return nil, fmt.Errorf("parse VLESS destination port: %w", err)
	}
	destinationIP := net.ParseIP(destinationHost).To4()
	if destinationIP == nil {
		return nil, fmt.Errorf("VLESS destination is not IPv4: %s", destinationHost)
	}
	request := make([]byte, 0, 29+len(payload))
	request = append(request, 0)
	request = append(request, decodedID...)
	request = append(request, 0, 1, byte(port>>8), byte(port), 1)
	request = append(request, destinationIP...)
	request = append(request, payload...)
	if _, err := connection.Write(request); err != nil {
		return nil, err
	}

	responseHeader := make([]byte, 2)
	if _, err := io.ReadFull(connection, responseHeader); err != nil {
		return nil, err
	}
	if responseHeader[0] != 0 {
		return nil, fmt.Errorf("unexpected VLESS response version %d", responseHeader[0])
	}
	if responseHeader[1] != 0 {
		addons := make([]byte, int(responseHeader[1]))
		if _, err := io.ReadFull(connection, addons); err != nil {
			return nil, err
		}
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(connection, response); err != nil {
		return nil, err
	}
	return response, nil
}

func assertCoreRemovalError(t *testing.T, err error, wantCore string) {
	t.Helper()
	if err == nil {
		t.Fatalf("RemoveVLESSUser() error = nil, want Core error containing %q", wantCore)
	}
	unwrapped := errors.Unwrap(err)
	if unwrapped == nil {
		t.Fatalf("RemoveVLESSUser() error = %q, does not preserve RPC cause", err)
	}
	if status.Code(err) != codes.Unknown || status.Code(unwrapped) != codes.Unknown {
		t.Fatalf("RemoveVLESSUser() status.Code(error) = %s, status.Code(cause) = %s, want %s", status.Code(err), status.Code(unwrapped), codes.Unknown)
	}
	if !strings.Contains(unwrapped.Error(), wantCore) {
		t.Fatalf("RemoveVLESSUser() Core cause = %q, missing exact cause %q", unwrapped, wantCore)
	}
	t.Logf("pinned Xray Core error: %q (status=%s)", unwrapped, status.Code(unwrapped))
}

type loopbackEcho struct {
	endpoint    string
	connections chan struct{}
}

func startLoopbackEcho(t *testing.T) *loopbackEcho {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for loopback echo: %v", err)
	}
	echo := &loopbackEcho{
		endpoint:    listener.Addr().String(),
		connections: make(chan struct{}, 8),
	}
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			select {
			case echo.connections <- struct{}{}:
			default:
			}
			go func() {
				defer connection.Close()
				buffer := make([]byte, 32*1024)
				for {
					read, err := connection.Read(buffer)
					if read > 0 {
						if _, writeErr := connection.Write(buffer[:read]); writeErr != nil {
							return
						}
					}
					if err != nil {
						return
					}
				}
			}()
		}
	}()
	t.Cleanup(func() {
		_ = listener.Close()
	})
	return echo
}

func (e *loopbackEcho) waitForConnection(timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-e.connections:
		return true
	case <-timer.C:
		return false
	}
}

func freeTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local TCP port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release local TCP port: %v", err)
	}
	return port
}

func waitForTCP(t *testing.T, endpoint string, processDone <-chan struct{}) {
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
