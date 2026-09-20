//go:build linux

package metrics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

func TestXrayMetricsCollectorCollectsRuntimeVersionRestartAndOwnedListeners(t *testing.T) {
	startedAt := time.Date(2026, time.September, 20, 12, 34, 56, 0, time.UTC)
	collector := newTestXrayMetricsCollector(t, xray.RuntimeStatus{
		PID:        4242,
		RSSBytes:   120000 * 1024,
		StartedAt:  startedAt,
		ExitStatus: 0,
	})
	collector.commandRunner = &xrayMetricsCommandFake{
		outputs: map[string][]byte{
			"/proc/4242/exe version":                           []byte("Xray 26.7.28 (Xray, Penetrates Everything.) 5ca6f4b\n"),
			"systemctl show xray.service --property=NRestarts": []byte("NRestarts=7\n"),
		},
	}
	collector.listDir = func(path string) ([]string, error) {
		if path != "/proc/4242/fd" {
			t.Fatalf("listDir(%q), want /proc/4242/fd", path)
		}
		return []string{"3", "4", "5", "6", "7", "8", "9"}, nil
	}
	collector.readLink = func(path string) (string, error) {
		return map[string]string{
			"/proc/4242/fd/3": "socket:[100]",
			"/proc/4242/fd/4": "socket:[101]",
			"/proc/4242/fd/5": "socket:[102]",
			"/proc/4242/fd/6": "socket:[103]",
			"/proc/4242/fd/7": "pipe:[999]",
			"/proc/4242/fd/8": "socket:[104]",
			"/proc/4242/fd/9": "socket:[105]",
		}[path], nil
	}
	collector.readFile = func(path string) ([]byte, error) {
		return map[string][]byte{
			"/proc/4242/net/tcp": []byte("  sl local_address rem_address st tx_queue rx_queue tr tm->when retrnsmt uid timeout inode\n" +
				"   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 100 2\n" +
				"   1: 0100007F:1F91 00000000:0000 01 00000000:00000000 00:00000000 00000000 0 0 101 2\n" +
				"   2: 0100007F:1F92 00000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 999 2\n"),
			"/proc/4242/net/tcp6": []byte("  sl local_address rem_address st tx_queue rx_queue tr tm->when retrnsmt uid timeout inode\n" +
				"   0: 00000000000000000000000001000000:1F93 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000 0 0 102 2\n"),
			"/proc/4242/net/udp": []byte("  sl local_address rem_address st tx_queue rx_queue tr tm->when retrnsmt uid timeout inode\n" +
				"   0: 0100007F:1F94 00000000:0000 07 00000000:00000000 00:00000000 00000000 0 0 103 2\n" +
				"   1: 0100007F:1F95 0200007F:0035 01 00000000:00000000 00:00000000 00000000 0 0 104 2\n" +
				"   2: 0100007F:0000 00000000:0000 07 00000000:00000000 00:00000000 00000000 0 0 105 2\n"),
			"/proc/4242/net/udp6": []byte("  sl local_address rem_address st tx_queue rx_queue tr tm->when retrnsmt uid timeout inode\n"),
		}[path], nil
	}

	got := collector.CollectXrayMetrics(context.Background())
	wantVersion := "26.7.28"
	wantRestartCount := uint64(7)
	wantListeners := []XrayListener{
		{Protocol: "tcp", Address: "127.0.0.1", Port: 8080},
		{Protocol: "tcp6", Address: "::1", Port: 8083},
		{Protocol: "udp", Address: "127.0.0.1", Port: 8084},
	}

	if !reflect.DeepEqual(got.Runtime, &XrayRuntimeMetrics{PID: 4242, RSSBytes: 120000 * 1024, StartedAt: startedAt, ExitStatus: 0}) {
		t.Fatalf("Runtime = %#v, want active facts", got.Runtime)
	}
	if got.Version == nil || *got.Version != wantVersion {
		t.Fatalf("Version = %#v, want %q", got.Version, wantVersion)
	}
	if got.AutomaticRestartCount == nil || *got.AutomaticRestartCount != wantRestartCount {
		t.Fatalf("AutomaticRestartCount = %#v, want %d", got.AutomaticRestartCount, wantRestartCount)
	}
	if got.Listeners == nil || !reflect.DeepEqual(*got.Listeners, wantListeners) {
		t.Fatalf("Listeners = %#v, want %#v", got.Listeners, wantListeners)
	}
	if len(got.Unavailable) != 0 {
		t.Fatalf("Unavailable = %#v, want no failures", got.Unavailable)
	}
}

func TestXrayMetricsCollectorKeepsRestartCountWhenRuntimeIsInactive(t *testing.T) {
	collector := newTestXrayMetricsCollector(t, xray.RuntimeStatus{PID: 0, ExitStatus: 23})
	collector.commandRunner = &xrayMetricsCommandFake{
		outputs: map[string][]byte{
			"systemctl show xray.service --property=NRestarts": []byte("NRestarts=0\n"),
		},
	}
	collector.listDir = func(string) ([]string, error) { t.Fatal("listDir called for inactive service"); return nil, nil }
	collector.readLink = func(string) (string, error) { t.Fatal("readLink called for inactive service"); return "", nil }
	collector.readFile = func(string) ([]byte, error) { t.Fatal("readFile called for inactive service"); return nil, nil }

	got := collector.CollectXrayMetrics(context.Background())
	if got.Runtime == nil || got.Runtime.PID != 0 || got.Runtime.ExitStatus != 23 {
		t.Fatalf("Runtime = %#v, want inactive facts", got.Runtime)
	}
	if got.Version != nil || got.Listeners != nil {
		t.Fatalf("inactive Version/Listeners = %#v/%#v, want unavailable", got.Version, got.Listeners)
	}
	if got.AutomaticRestartCount == nil || *got.AutomaticRestartCount != 0 {
		t.Fatalf("AutomaticRestartCount = %#v, want 0", got.AutomaticRestartCount)
	}
	for _, segment := range []string{"version", "listeners"} {
		if !strings.Contains(got.Unavailable[segment], "MainPID=0") {
			t.Errorf("Unavailable[%q] = %q, want inactive cause", segment, got.Unavailable[segment])
		}
	}
}

func TestXrayMetricsCollectorPreservesIndependentFailuresAndSuccesses(t *testing.T) {
	runtimeCause := errors.New("systemctl unavailable")
	collector := newTestXrayMetricsCollectorWithProvider(t, &xrayRuntimeStatusFake{err: runtimeCause})
	collector.commandRunner = &xrayMetricsCommandFake{
		outputs: map[string][]byte{
			"systemctl show xray.service --property=NRestarts": []byte("NRestarts=4\n"),
		},
	}

	got := collector.CollectXrayMetrics(context.Background())
	if got.Runtime != nil {
		t.Fatalf("Runtime = %#v, want nil after provider failure", got.Runtime)
	}
	if got.AutomaticRestartCount == nil || *got.AutomaticRestartCount != 4 {
		t.Fatalf("AutomaticRestartCount = %#v, want successful independent segment", got.AutomaticRestartCount)
	}
	for _, segment := range []string{"runtime", "version", "listeners"} {
		if !strings.Contains(got.Unavailable[segment], runtimeCause.Error()) {
			t.Errorf("Unavailable[%q] = %q, want provider cause", segment, got.Unavailable[segment])
		}
	}
}

func TestXrayMetricsCollectorKeepsListenersWhenVersionFails(t *testing.T) {
	collector := newTestXrayMetricsCollector(t, xray.RuntimeStatus{PID: 4242})
	versionCause := errors.New("version command failed")
	collector.commandRunner = &xrayMetricsCommandFake{
		outputs: map[string][]byte{
			"/proc/4242/exe version":                           nil,
			"systemctl show xray.service --property=NRestarts": []byte("NRestarts=2\n"),
		},
		errors: map[string]error{"/proc/4242/exe version": versionCause},
	}
	collector.listDir = func(string) ([]string, error) { return []string{"3"}, nil }
	collector.readLink = func(string) (string, error) { return "socket:[100]", nil }
	collector.readFile = func(path string) ([]byte, error) {
		if path == "/proc/4242/net/tcp" {
			return []byte("header\n0: 0100007F:1F90 00000000:0000 0A 0 0 0 0 0 100\n"), nil
		}
		return []byte("header\n"), nil
	}

	got := collector.CollectXrayMetrics(context.Background())
	if got.Version != nil || !strings.Contains(got.Unavailable["version"], versionCause.Error()) {
		t.Fatalf("Version/unavailable = %#v/%q, want version cause", got.Version, got.Unavailable["version"])
	}
	if got.Listeners == nil || len(*got.Listeners) != 1 || (*got.Listeners)[0].Port != 8080 {
		t.Fatalf("Listeners = %#v, want successful independent listener", got.Listeners)
	}
}

func TestXrayMetricsCollectorAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned Xray integration test")
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("XRAY_BINARY is not usable: %v", err)
	}

	tcpPort := reserveTCPPort(t)
	udpPort := reserveUDPPort(t)
	otherListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen control socket: %v", err)
	}
	t.Cleanup(func() { _ = otherListener.Close() })
	otherPort := otherListener.Addr().(*net.TCPAddr).Port

	configPath := filepath.Join(t.TempDir(), "xray.json")
	config := map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{
			map[string]any{
				"listen": "127.0.0.1", "port": tcpPort, "protocol": "dokodemo-door",
				"settings": map[string]any{"network": "tcp", "address": "127.0.0.1", "port": tcpPort},
			},
			map[string]any{
				"listen": "127.0.0.1", "port": udpPort, "protocol": "dokodemo-door",
				"settings": map[string]any{"network": "udp", "address": "127.0.0.1", "port": udpPort},
			},
		},
		"outbounds": []any{map[string]any{"protocol": "freedom"}},
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal Xray fixture config: %v", err)
	}
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatalf("write Xray fixture config: %v", err)
	}

	process := exec.Command(binary, "run", "-c", configPath)
	var xrayOutput bytes.Buffer
	process.Stdout = &xrayOutput
	process.Stderr = &xrayOutput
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
		if t.Failed() && xrayOutput.Len() > 0 {
			t.Logf("pinned Xray logs:\n%s", xrayOutput.String())
		}
	})

	waitForXrayTCP(t, tcpPort, processDone)
	startTimestamp := time.Now().In(time.Local).Format("Mon 2006-01-02 15:04:05 MST")
	fixtureDir := t.TempDir()
	systemctlPath := filepath.Join(fixtureDir, "systemctl")
	systemctl := fmt.Sprintf("#!/bin/sh\nif [ \"$1\" = show ] && [ \"$2\" = xray.service ]; then\n  if [ \"$3\" = --property=NRestarts ]; then\n    printf 'NRestarts=3\\n'\n    exit 0\n  fi\n  printf 'MainPID=%d\\nExecMainStartTimestamp=%s\\nExecMainStatus=0\\n'\n  exit 0\nfi\nprintf 'unexpected systemctl fixture request\\n' >&2\nexit 1\n", process.Process.Pid, startTimestamp)
	if err := os.WriteFile(systemctlPath, []byte(systemctl), 0o700); err != nil {
		t.Fatalf("write systemctl fixture: %v", err)
	}
	t.Setenv("PATH", fixtureDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	got := NewXrayMetricsCollector().CollectXrayMetrics(context.Background())
	if got.Runtime == nil || got.Runtime.PID != process.Process.Pid || got.Runtime.RSSBytes == 0 {
		t.Fatalf("Runtime = %#v, want real Xray PID/RSS", got.Runtime)
	}
	if got.Version == nil || *got.Version != "26.7.28" {
		t.Fatalf("Version = %#v, want pinned 26.7.28", got.Version)
	}
	if got.AutomaticRestartCount == nil || *got.AutomaticRestartCount != 3 {
		t.Fatalf("AutomaticRestartCount = %#v, want fixture value 3", got.AutomaticRestartCount)
	}
	if got.Listeners == nil {
		t.Fatalf("Listeners = nil, want real proc observation: unavailable=%#v", got.Unavailable)
	}
	var foundTCP, foundUDP, foundOther bool
	for _, listener := range *got.Listeners {
		if listener.Protocol == "tcp" && listener.Address == "127.0.0.1" && int(listener.Port) == tcpPort {
			foundTCP = true
		}
		if listener.Protocol == "udp" && listener.Address == "127.0.0.1" && int(listener.Port) == udpPort {
			foundUDP = true
		}
		if int(listener.Port) == otherPort {
			foundOther = true
		}
	}
	if !foundTCP || !foundUDP {
		t.Fatalf("Listeners = %#v, want Xray TCP %d and UDP %d", *got.Listeners, tcpPort, udpPort)
	}
	if foundOther {
		t.Fatalf("Listeners = %#v, included control process port %d", *got.Listeners, otherPort)
	}
	if len(got.Unavailable) != 0 {
		t.Fatalf("Unavailable = %#v, want no failures", got.Unavailable)
	}
}

func TestXrayMetricsCollectorReportsRealSystemdFailure(t *testing.T) {
	if os.Getenv("XUI_EXPECT_SYSTEMD_UNAVAILABLE") != "1" {
		t.Skip("set XUI_EXPECT_SYSTEMD_UNAVAILABLE=1 to verify the un-injected production systemd failure")
	}

	got := NewXrayMetricsCollector().CollectXrayMetrics(context.Background())
	if got.Runtime != nil {
		t.Fatalf("Runtime = %#v, want unavailable without a systemd fixture", got.Runtime)
	}
	if got.Unavailable["runtime"] == "" || got.Unavailable["version"] == "" || got.Unavailable["listeners"] == "" {
		t.Fatalf("Unavailable = %#v, want runtime-dependent causes", got.Unavailable)
	}
	t.Logf("real un-injected systemd failure retained: runtime=%q restart=%q", got.Unavailable["runtime"], got.Unavailable["automatic_restart_count"])
}

type xrayRuntimeStatusFake struct {
	status xray.RuntimeStatus
	err    error
}

func (f *xrayRuntimeStatusFake) GetRuntimeStatus(context.Context) (xray.RuntimeStatus, error) {
	return f.status, f.err
}

type xrayMetricsCommandFake struct {
	outputs map[string][]byte
	errors  map[string]error
}

func (f *xrayMetricsCommandFake) Output(_ context.Context, name string, args ...string) ([]byte, error) {
	key := strings.Join(append([]string{name}, args...), " ")
	return f.outputs[key], f.errors[key]
}

func newTestXrayMetricsCollector(t *testing.T, status xray.RuntimeStatus) *XrayMetricsCollector {
	t.Helper()
	return newTestXrayMetricsCollectorWithProvider(t, &xrayRuntimeStatusFake{status: status})
}

func newTestXrayMetricsCollectorWithProvider(t *testing.T, provider *xrayRuntimeStatusFake) *XrayMetricsCollector {
	t.Helper()
	collector := NewXrayMetricsCollector()
	collector.runtimeProvider = provider
	return collector
}

func reserveTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve TCP port: %v", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release TCP port: %v", err)
	}
	return port
}

func reserveUDPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("reserve UDP port: %v", err)
	}
	port := listener.LocalAddr().(*net.UDPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatalf("release UDP port: %v", err)
	}
	return port
}

func waitForXrayTCP(t *testing.T, port int, processDone <-chan struct{}) {
	t.Helper()
	endpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		connection, err := net.DialTimeout("tcp", endpoint, 100*time.Millisecond)
		if err == nil {
			_ = connection.Close()
			return
		}
		select {
		case <-processDone:
			t.Fatalf("pinned Xray exited before TCP listener became ready")
		default:
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for Xray TCP listener %s", endpoint)
}
