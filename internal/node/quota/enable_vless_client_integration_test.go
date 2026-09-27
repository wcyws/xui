package quota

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

	"github.com/wcyws/xui/internal/node/xray"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestEnableVLESSClientAgainstPinnedXray(t *testing.T) {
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
	requestedA := loopbackEndpoint(t)
	requestedB := loopbackEndpoint(t)
	untouched := loopbackEndpoint(t)
	echo := startEnableVLESSEcho(t)
	control := xray.VLESSUser{UUID: "22222222-2222-4222-8222-222222222222", CoreEmail: "control@example.test"}
	target := xray.VLESSUser{UUID: "11111111-1111-4111-8111-111111111111", CoreEmail: "target@example.test"}
	partial := xray.VLESSUser{UUID: "33333333-3333-4333-8333-333333333333", CoreEmail: "partial@example.test"}
	later := xray.VLESSUser{UUID: "44444444-4444-4444-8444-444444444444", CoreEmail: "later@example.test"}
	canceledUser := xray.VLESSUser{UUID: "55555555-5555-4555-8555-555555555555", CoreEmail: "canceled@example.test"}
	payload := []byte("n06-f07-enable-vless-client")

	configPath := writePinnedEnableVLESSConfig(t, apiEndpoint, requestedA, requestedB, untouched, control)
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
	for _, endpoint := range []string{apiEndpoint, requestedA, requestedB, untouched} {
		waitForDisableVLESSClientTCP(t, endpoint, processDone)
	}
	for _, tag := range []string{"requested-a", "requested-b", "untouched"} {
		assertPinnedXrayUsers(t, binary, apiEndpoint, tag, control.CoreEmail)
	}
	for _, endpoint := range []string{requestedA, requestedB} {
		assertEnableVLESSAuthFails(t, endpoint, target.UUID, echo, payload)
		assertEnableVLESSRoundTrip(t, endpoint, control.UUID, echo, payload)
	}
	assertEnableVLESSRoundTrip(t, untouched, control.UUID, echo, payload)

	provider := xray.NewUserProvider(apiEndpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := EnableVLESSClient(ctx, provider, []VLESSClientEnableTarget{
		{InboundTag: "requested-a", User: target},
		{InboundTag: "requested-b", User: target},
	}); err != nil {
		t.Fatalf("EnableVLESSClient() against pinned Xray: %v", err)
	}
	for _, tag := range []string{"requested-a", "requested-b"} {
		assertPinnedXrayUsers(t, binary, apiEndpoint, tag, control.CoreEmail, target.CoreEmail)
	}
	assertPinnedXrayUsers(t, binary, apiEndpoint, "untouched", control.CoreEmail)
	for _, endpoint := range []string{requestedA, requestedB} {
		assertEnableVLESSRoundTrip(t, endpoint, target.UUID, echo, payload)
		assertEnableVLESSRoundTrip(t, endpoint, control.UUID, echo, payload)
	}
	assertEnableVLESSAuthFails(t, untouched, target.UUID, echo, payload)
	assertEnableVLESSRoundTrip(t, untouched, control.UUID, echo, payload)

	err = EnableVLESSClient(ctx, provider, []VLESSClientEnableTarget{
		{InboundTag: "requested-a", User: partial},
		{InboundTag: "missing-inbound", User: partial},
		{InboundTag: "requested-b", User: later},
	})
	if err == nil || !strings.Contains(err.Error(), `inbound_tag="missing-inbound"`) {
		t.Fatalf("EnableVLESSClient() partial error = %v, want failing tag", err)
	}
	providerErr := errors.Unwrap(err)
	coreErr := errors.Unwrap(providerErr)
	if providerErr == nil || coreErr == nil || status.Code(coreErr) != codes.Unknown || !strings.Contains(coreErr.Error(), "handler not found: missing-inbound") {
		t.Fatalf("EnableVLESSClient() cause = %v, want wrapped Core missing-handler error", err)
	}
	assertPinnedXrayUsers(t, binary, apiEndpoint, "requested-a", control.CoreEmail, target.CoreEmail, partial.CoreEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "requested-b", control.CoreEmail, target.CoreEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "untouched", control.CoreEmail)
	assertEnableVLESSRoundTrip(t, requestedA, partial.UUID, echo, payload)
	assertEnableVLESSAuthFails(t, requestedB, later.UUID, echo, payload)
	assertEnableVLESSRoundTrip(t, requestedB, control.UUID, echo, payload)

	canceled, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()
	err = EnableVLESSClient(canceled, provider, []VLESSClientEnableTarget{
		{InboundTag: "requested-a", User: canceledUser},
		{InboundTag: "requested-b", User: canceledUser},
	})
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), `inbound_tag="requested-a"`) {
		t.Fatalf("EnableVLESSClient() canceled error = %v, want wrapped cancellation and first tag", err)
	}
	assertPinnedXrayUsers(t, binary, apiEndpoint, "requested-a", control.CoreEmail, target.CoreEmail, partial.CoreEmail)
	assertPinnedXrayUsers(t, binary, apiEndpoint, "requested-b", control.CoreEmail, target.CoreEmail)
	assertEnableVLESSAuthFails(t, requestedA, canceledUser.UUID, echo, payload)
	assertEnableVLESSAuthFails(t, requestedB, canceledUser.UUID, echo, payload)
	t.Log("two requested inbounds added; control and untouched inbound preserved; real Core middle failure kept prior add and stopped later add; cancellation preserved")
}

func writePinnedEnableVLESSConfig(t *testing.T, api, a, b, untouched string, control xray.VLESSUser) string {
	t.Helper()
	users := []any{map[string]any{"id": control.UUID, "email": control.CoreEmail}}
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"api": map[string]any{"tag": "api", "services": []string{"HandlerService"}},
		"inbounds": []any{
			map[string]any{"tag": "api", "listen": "127.0.0.1", "port": portFromEndpoint(api), "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}},
			vlessInboundConfig("requested-a", portFromEndpoint(a), users),
			vlessInboundConfig("requested-b", portFromEndpoint(b), users),
			vlessInboundConfig("untouched", portFromEndpoint(untouched), users),
		},
		"outbounds": []any{map[string]any{
			"tag": "direct", "protocol": "freedom",
			"settings": map[string]any{"finalRules": []any{map[string]any{
				"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"},
			}}},
		}},
		"routing": map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}},
	}
	contents, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	path := t.TempDir() + "/config.json"
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

type enableVLESSEcho struct {
	endpoint    string
	connections chan struct{}
}

func startEnableVLESSEcho(t *testing.T) *enableVLESSEcho {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	echo := &enableVLESSEcho{endpoint: listener.Addr().String(), connections: make(chan struct{}, 16)}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			echo.connections <- struct{}{}
			go func() { defer conn.Close(); _, _ = io.Copy(conn, conn) }()
		}
	}()
	t.Cleanup(func() { _ = listener.Close() })
	return echo
}

func (e *enableVLESSEcho) reached(timeout time.Duration) bool {
	select {
	case <-e.connections:
		return true
	case <-time.After(timeout):
		return false
	}
}

func assertEnableVLESSAuthFails(t *testing.T, endpoint, id string, echo *enableVLESSEcho, payload []byte) {
	t.Helper()
	if _, err := enableVLESSRoundTrip(endpoint, id, echo.endpoint, payload); err == nil {
		t.Fatalf("new VLESS authentication unexpectedly succeeded on %s", endpoint)
	}
	if echo.reached(400 * time.Millisecond) {
		t.Fatalf("unauthorized VLESS user reached echo through %s", endpoint)
	}
}

func assertEnableVLESSRoundTrip(t *testing.T, endpoint, id string, echo *enableVLESSEcho, payload []byte) {
	t.Helper()
	got, err := enableVLESSRoundTrip(endpoint, id, echo.endpoint, payload)
	if err != nil || !bytes.Equal(got, payload) || !echo.reached(time.Second) {
		t.Fatalf("VLESS round trip on %s: response=%q err=%v, want payload and echo connection", endpoint, got, err)
	}
}

func enableVLESSRoundTrip(endpoint, id, destination string, payload []byte) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", endpoint, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	uuidBytes, err := hex.DecodeString(strings.ReplaceAll(id, "-", ""))
	if err != nil {
		return nil, err
	}
	host, portText, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, err
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, err
	}
	request := []byte{0}
	request = append(request, uuidBytes...)
	request = append(request, 0, 1, byte(port>>8), byte(port), 1)
	request = append(request, net.ParseIP(host).To4()...)
	request = append(request, payload...)
	if _, err := conn.Write(request); err != nil {
		return nil, err
	}
	header := make([]byte, 2)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err
	}
	if header[0] != 0 || header[1] != 0 {
		return nil, fmt.Errorf("unexpected VLESS response header %v", header)
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, response); err != nil {
		return nil, err
	}
	return response, nil
}
