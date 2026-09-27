package xray

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestReplaceHysteriaUsersAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !strings.Contains(string(version), "26.7.28") || !strings.Contains(string(version), "5ca6f4b") {
		t.Fatalf("official Xray version does not match v26.7.28/5ca6f4b: error=%v", err)
	}

	root := t.TempDir()
	cert, key, pin := hysteriaTestCertificate(t, root)
	targetPort, controlPort := freeHysteriaUDPPort(t), freeHysteriaUDPPort(t)
	vlessPort := freeTCPPort(t)
	echo := startLoopbackEcho(t)
	keep := map[string]any{"auth": "keep-hy2-auth", "email": "keep@example.test", "level": 2}
	remove := map[string]any{"auth": "remove-hy2-auth", "email": "remove@example.test", "level": 3}
	add := map[string]any{"auth": "add-hy2-auth", "email": "add@example.test", "level": 4}
	control := map[string]any{"auth": "control-hy2-auth", "email": "control@example.test", "level": 5}
	vlessID := "77777777-7777-4777-8777-777777777777"
	full := hysteriaServerConfig(targetPort, controlPort, vlessPort, cert, key, []any{keep, remove, add}, []any{control}, vlessID)
	old := hysteriaConfigWithTargetUsers(t, full, []any{keep, remove})
	filtered := hysteriaConfigWithTargetUsers(t, full, []any{keep, add})
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, old, 0o600); err != nil {
		t.Fatal(err)
	}
	core := ConfiguredCore{Binary: binary, ConfigPath: active}
	if result, err := TestConfig(binary, active); err != nil || result.ExitCode != 0 {
		t.Fatalf("official old config check: result=%#v error=%v", result, err)
	}
	if !hysteriaOnlyTargetUsersChanged(t, old, filtered) {
		t.Fatal("filtered config changed an unrequested field")
	}
	process := exec.Command(binary, "run", "-config", active)
	var serverLogs bytes.Buffer
	process.Stdout, process.Stderr = &serverLogs, &serverLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start official old Core: %v", err)
	}
	oldDone := make(chan struct{})
	var oldExit error
	go func() { oldExit = process.Wait(); close(oldDone) }()
	pidFile := filepath.Join(root, "service.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(process.Process.Pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pidBytes, err := os.ReadFile(pidFile)
		if err == nil {
			if pid, parseErr := strconv.Atoi(strings.TrimSpace(string(pidBytes))); parseErr == nil {
				_ = process.Process.Kill()
				_ = killHysteriaTestProcess(pid)
			}
		}
		select {
		case <-oldDone:
		case <-time.After(2 * time.Second):
			t.Error("old Core process did not exit")
		}
		if t.Failed() {
			t.Logf("official old Core exit: %v", oldExit)
			logs := serverLogs.String()
			for _, user := range []map[string]any{keep, remove, add, control} {
				logs = strings.ReplaceAll(logs, user["auth"].(string), "[redacted]")
			}
			if len(logs) > 1000 {
				logs = logs[:1000]
			}
			t.Logf("official Core startup output (redacted): %s", logs)
		}
	})
	serviceCommands := controlledHysteriaService(t, root, binary, active, pidFile)
	vlessEndpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort))
	readyDeadline := time.Now().Add(10 * time.Second)
	for ready := false; !ready; {
		connection, dialErr := net.DialTimeout("tcp", vlessEndpoint, 200*time.Millisecond)
		if dialErr == nil {
			_ = connection.Close()
			ready = true
			break
		}
		select {
		case <-oldDone:
			t.Fatalf("official Core exited before readiness: %v", oldExit)
		default:
		}
		if time.Now().After(readyDeadline) {
			t.Fatal("official Core did not open VLESS listener")
		}
		time.Sleep(50 * time.Millisecond)
	}
	payload := []byte("n04-f09-official-hysteria-roundtrip")
	assertHysteriaRoundTrip(t, binary, targetPort, keep["auth"].(string), pin, echo, payload, true)
	assertHysteriaRoundTrip(t, binary, targetPort, remove["auth"].(string), pin, echo, payload, true)
	assertHysteriaRoundTrip(t, binary, targetPort, add["auth"].(string), pin, echo, payload, false)
	assertHysteriaRoundTrip(t, binary, controlPort, control["auth"].(string), pin, echo, payload, true)
	assertVLESSRoundTrip(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort)), vlessID, echo, payload)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result, err := NewRuntimeStatusProvider().ReplaceHysteriaUsers(ctx, core, filtered)
	if err != nil || !result.ConfigReplaced || result.RuntimeStatus.PID <= 0 {
		t.Fatalf("official replacement result=%#v error=%v", result, err)
	}
	if countLines(t, serviceCommands) != 2 {
		t.Fatalf("controlled systemctl calls = %d, want restart and show once", countLines(t, serviceCommands))
	}
	assertControlledHysteriaFiles(t, active, filtered, 0o600, filepath.Join(root, "unused-check-log"), serviceCommands, 0, 2)
	waitForTCP(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort)), make(chan struct{}))
	assertHysteriaRoundTrip(t, binary, targetPort, keep["auth"].(string), pin, echo, payload, true)
	assertHysteriaRoundTrip(t, binary, targetPort, remove["auth"].(string), pin, echo, payload, false)
	assertHysteriaRoundTrip(t, binary, targetPort, add["auth"].(string), pin, echo, payload, true)
	assertHysteriaRoundTrip(t, binary, controlPort, control["auth"].(string), pin, echo, payload, true)
	assertVLESSRoundTrip(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(vlessPort)), vlessID, echo, payload)

	invalid := []byte(`{"inbounds":[{"protocol":"hysteria","settings":{"version":1}}]}`)
	previous, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	statusBefore := result.RuntimeStatus.PID
	failed, err := NewRuntimeStatusProvider().ReplaceHysteriaUsers(ctx, core, invalid)
	if !errors.Is(err, ErrConfigInvalid) || !strings.Contains(err.Error(), "phase=check") || failed.ConfigReplaced || failed.RuntimeStatus != (RuntimeStatus{}) {
		t.Fatalf("official rejected check result=%#v error=%v", failed, err)
	}
	after, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(after, previous) || countLines(t, serviceCommands) != 2 {
		t.Fatal("official check rejection changed active file or restarted Core")
	}
	statusAfter, err := NewRuntimeStatusProvider().GetRuntimeStatus(ctx)
	if err != nil || statusAfter.PID != statusBefore {
		t.Fatalf("old effective Core not preserved after rejected check: status=%#v error=%v", statusAfter, err)
	}
	assertHysteriaRoundTrip(t, binary, targetPort, keep["auth"].(string), pin, echo, payload, true)
	assertHysteriaRoundTrip(t, binary, targetPort, add["auth"].(string), pin, echo, payload, true)
}

func hysteriaServerConfig(targetPort, controlPort, vlessPort int, cert, key string, target, control []any, vlessID string) map[string]any {
	hy2 := func(tag string, port int, users []any) map[string]any {
		return map[string]any{
			"tag": tag, "listen": "127.0.0.1", "port": port, "protocol": "hysteria",
			"settings": map[string]any{"version": 2, "clients": users},
			"streamSettings": map[string]any{
				"network": "hysteria", "security": "tls",
				"hysteriaSettings": map[string]any{"version": 2},
				"tlsSettings":      map[string]any{"certificates": []any{map[string]any{"certificateFile": cert, "keyFile": key}}},
			},
		}
	}
	return map[string]any{
		"log": map[string]any{"loglevel": "warning"},
		"inbounds": []any{
			hy2("target", targetPort, target),
			hy2("unrequested", controlPort, control),
			map[string]any{"tag": "vless-control", "listen": "127.0.0.1", "port": vlessPort, "protocol": "vless", "settings": map[string]any{"decryption": "none", "clients": []any{map[string]any{"id": vlessID, "email": "vless-control@example.test"}}}, "streamSettings": map[string]any{"network": "tcp"}},
		},
		"outbounds": []any{
			map[string]any{
				"tag": "direct", "protocol": "freedom",
				"settings": map[string]any{
					"finalRules": []any{map[string]any{
						"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"},
					}},
				},
			},
		},
	}
}

func hysteriaConfigWithTargetUsers(t *testing.T, full map[string]any, users []any) []byte {
	t.Helper()
	copyJSON, err := json.Marshal(full)
	if err != nil {
		t.Fatal(err)
	}
	var copyConfig map[string]any
	if err := json.Unmarshal(copyJSON, &copyConfig); err != nil {
		t.Fatal(err)
	}
	copyConfig["inbounds"].([]any)[0].(map[string]any)["settings"].(map[string]any)["clients"] = users
	result, err := json.Marshal(copyConfig)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func hysteriaOnlyTargetUsersChanged(t *testing.T, old, filtered []byte) bool {
	t.Helper()
	var a, b map[string]any
	if err := json.Unmarshal(old, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(filtered, &b); err != nil {
		t.Fatal(err)
	}
	a["inbounds"].([]any)[0].(map[string]any)["settings"].(map[string]any)["clients"] = nil
	b["inbounds"].([]any)[0].(map[string]any)["settings"].(map[string]any)["clients"] = nil
	return reflect.DeepEqual(a, b)
}

func hysteriaTestCertificate(t *testing.T, root string) (string, string, string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	cert, key := filepath.Join(root, "cert.pem"), filepath.Join(root, "key.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(key, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(der)
	return cert, key, hex.EncodeToString(hash[:])
}

func freeHysteriaUDPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.LocalAddr().(*net.UDPAddr).Port
	_ = listener.Close()
	return port
}

func controlledHysteriaService(t *testing.T, root, binary, active, pidFile string) string {
	t.Helper()
	commands := filepath.Join(root, "systemctl.commands")
	service := filepath.Join(root, "systemctl")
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
	if err := os.WriteFile(service, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XUI_SERVICE_COMMANDS", commands)
	t.Setenv("XUI_SERVICE_PID", pidFile)
	t.Setenv("XUI_SERVICE_BINARY", binary)
	t.Setenv("XUI_SERVICE_CONFIG", active)
	return commands
}

func assertHysteriaRoundTrip(t *testing.T, binary string, serverPort int, auth, pin string, echo *loopbackEcho, payload []byte, wantSuccess bool) {
	t.Helper()
	localPort := freeTCPPort(t)
	clientConfig := map[string]any{
		"log":      map[string]any{"loglevel": "error"},
		"inbounds": []any{map[string]any{"listen": "127.0.0.1", "port": localPort, "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": false}}},
		"outbounds": []any{map[string]any{
			"protocol": "hysteria", "settings": map[string]any{"version": 2, "address": "127.0.0.1", "port": serverPort},
			"streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": auth}, "tlsSettings": map[string]any{"serverName": "localhost", "pinnedPeerCertSha256": pin}},
		}},
	}
	contents, err := json.Marshal(clientConfig)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "client.json")
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	client := exec.Command(binary, "run", "-c", path)
	var clientLogs bytes.Buffer
	client.Stdout, client.Stderr = &clientLogs, &clientLogs
	if err := client.Start(); err != nil {
		t.Fatalf("start official Hysteria client: %v", err)
	}
	done := make(chan struct{})
	var clientExit error
	go func() { clientExit = client.Wait(); close(done) }()
	defer func() {
		_ = client.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("Hysteria client did not exit")
		}
	}()
	proxy := net.JoinHostPort("127.0.0.1", strconv.Itoa(localPort))
	deadline := time.Now().Add(5 * time.Second)
	for {
		connection, dialErr := net.DialTimeout("tcp", proxy, 100*time.Millisecond)
		if dialErr == nil {
			_ = connection.Close()
			break
		}
		select {
		case <-done:
			t.Fatalf("official Hysteria client exited: %v; output=%s", clientExit, strings.ReplaceAll(clientLogs.String(), auth, "[redacted]"))
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("official Hysteria client did not open SOCKS listener")
		}
		time.Sleep(20 * time.Millisecond)
	}
	got, err := hysteriaSOCKSRoundTrip(proxy, echo.endpoint, payload)
	if wantSuccess {
		if err != nil || !bytes.Equal(got, payload) || !echo.waitForConnection(time.Second) {
			t.Fatalf("official Hysteria authentication/payload failed: error=%v", err)
		}
	} else {
		if err == nil || echo.waitForConnection(200*time.Millisecond) {
			t.Fatal("rejected Hysteria auth reached the loopback destination")
		}
	}
}

func hysteriaSOCKSRoundTrip(proxy, destination string, payload []byte) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", proxy, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		return nil, err
	}
	method := make([]byte, 2)
	if _, err := io.ReadFull(conn, method); err != nil {
		return nil, err
	}
	if !bytes.Equal(method, []byte{5, 0}) {
		return nil, fmt.Errorf("SOCKS method rejected: %v", method)
	}
	host, portText, err := net.SplitHostPort(destination)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return nil, err
	}
	request := append([]byte{5, 1, 0, 1}, net.ParseIP(host).To4()...)
	request = append(request, byte(port>>8), byte(port))
	if _, err := conn.Write(request); err != nil {
		return nil, err
	}
	reply := make([]byte, 4)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return nil, err
	}
	if reply[1] != 0 {
		return nil, fmt.Errorf("SOCKS connect rejected: %d", reply[1])
	}
	addressLength := 0
	switch reply[3] {
	case 1:
		addressLength = 4
	case 4:
		addressLength = 16
	case 3:
		length := []byte{0}
		if _, err := io.ReadFull(conn, length); err != nil {
			return nil, err
		}
		addressLength = int(length[0])
	default:
		return nil, fmt.Errorf("SOCKS reply address type %d", reply[3])
	}
	if _, err := io.ReadFull(conn, make([]byte, addressLength+2)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(payload); err != nil {
		return nil, err
	}
	response := make([]byte, len(payload))
	if _, err := io.ReadFull(conn, response); err != nil {
		return nil, err
	}
	return response, nil
}

func killHysteriaTestProcess(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return process.Kill()
}
