package quota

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
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/xray"
)

// TestApplyHysteriaClientChangesAgainstPinnedXray checks that the complete
// filtered config accepted by the provider seam is accepted by the pinned
// official Xray binary. It does not start a service or claim runtime readiness.
func TestApplyHysteriaClientChangesAgainstPinnedXrayConfig(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned official Xray integration test")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !strings.Contains(string(version), "26.7.28") || !strings.Contains(string(version), "5ca6f4b") {
		t.Fatalf("official Xray version does not match v26.7.28/5ca6f4b: error=%v version=%q", err, version)
	}

	provider := &pinnedHysteriaConfigProvider{binary: binary}
	config := []byte(`{"log":{"loglevel":"warning"},"inbounds":[{"tag":"hy-a","listen":"127.0.0.1","port":24401,"protocol":"hysteria","settings":{"version":2,"clients":[{"auth":"keep-secret","email":"keep@example.test","level":2},{"auth":"drop-secret","email":"drop@example.test"}]},"streamSettings":{"network":"hysteria","hysteriaSettings":{"version":2}}},{"tag":"hy-b","listen":"127.0.0.1","port":24402,"protocol":"hysteria","settings":{"version":2,"clients":[{"auth":"empty-secret","email":"empty@example.test"}]},"streamSettings":{"network":"hysteria","hysteriaSettings":{"version":2}}},{"tag":"vless","listen":"127.0.0.1","port":24403,"protocol":"vless","settings":{"decryption":"none","clients":[]}}],"outbounds":[{"protocol":"freedom"}]}`)
	changes := HysteriaClientChanges{
		CompleteConfig: config,
		Plan: EnforcementPlan{Inbounds: []InboundPlan{
			{XrayTag: "hy-a", Protocol: "hysteria", Members: []MemberPlan{{XrayUserStatIdentity: "keep@example.test", Decision: Decision{Allowed: true}}, {XrayUserStatIdentity: "drop@example.test", Decision: Decision{Allowed: false}}}},
			{XrayTag: "hy-b", Protocol: "hysteria"},
		}},
	}

	result, err := ApplyHysteriaClientChanges(context.Background(), provider, changes)
	if err != nil {
		t.Fatalf("ApplyHysteriaClientChanges() against pinned Xray: %v", err)
	}
	if provider.calls != 1 || !result.ConfigReplaced {
		t.Fatalf("provider calls/result = %d/%#v, want one call and replacement", provider.calls, result)
	}
	var filtered map[string]any
	if err := json.Unmarshal(provider.config, &filtered); err != nil {
		t.Fatalf("filtered config JSON: %v", err)
	}
	inbounds := filtered["inbounds"].([]any)
	if clients := inbounds[0].(map[string]any)["settings"].(map[string]any)["clients"].([]any); len(clients) != 1 || clients[0].(map[string]any)["email"] != "keep@example.test" {
		t.Fatalf("hy-a filtered clients = %#v", clients)
	}
	if clients := inbounds[1].(map[string]any)["settings"].(map[string]any)["clients"].([]any); len(clients) != 0 {
		t.Fatalf("hy-b filtered clients = %#v, want empty", clients)
	}
}

// TestApplyHysteriaClientChangesAgainstPinnedXrayRuntime exercises the actual
// N04-F09 provider seam with the pinned Core. The systemctl command is a
// controlled test harness; the Xray server and client processes are official
// pinned binaries.
func TestApplyHysteriaClientChangesAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to run the pinned official Xray runtime integration test")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !strings.Contains(string(version), "26.7.28") || !strings.Contains(string(version), "5ca6f4b") {
		t.Fatalf("official Xray version does not match v26.7.28/5ca6f4b: error=%v version=%q", err, version)
	}

	root := t.TempDir()
	cert, key, pin := runtimeHysteriaTestCertificate(t, root)
	targetPort := runtimeFreeHysteriaUDPPort(t)
	controlPort := runtimeFreeHysteriaUDPPort(t)
	echo := runtimeStartLoopbackEcho(t)
	keep := map[string]any{"auth": "keep-runtime-auth", "email": "keep-runtime@example.test", "level": 2}
	drop := map[string]any{"auth": "drop-runtime-auth", "email": "drop-runtime@example.test", "level": 3}
	control := map[string]any{"auth": "control-runtime-auth", "email": "control-runtime@example.test", "level": 4}
	complete := runtimeHysteriaServerConfig(targetPort, controlPort, cert, key, []any{keep, drop}, []any{control})
	config, err := json.Marshal(complete)
	if err != nil {
		t.Fatal(err)
	}
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, config, 0o600); err != nil {
		t.Fatal(err)
	}
	core := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	if result, err := xray.TestConfig(binary, active); err != nil || result.ExitCode != 0 {
		t.Fatalf("official initial config check: result=%#v error=%v", result, err)
	}

	process := exec.Command(binary, "run", "-config", active)
	var serverLogs bytes.Buffer
	process.Stdout, process.Stderr = &serverLogs, &serverLogs
	if err := process.Start(); err != nil {
		t.Fatalf("start official Xray Core: %v", err)
	}
	done := make(chan struct{})
	var processErr error
	go func() { processErr = process.Wait(); close(done) }()
	pidFile := filepath.Join(root, "service.pid")
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(process.Process.Pid)), 0o600); err != nil {
		t.Fatal(err)
	}
	serviceCommands := runtimeControlledHysteriaService(t, root, binary, active, pidFile)
	t.Cleanup(func() {
		if pidBytes, readErr := os.ReadFile(pidFile); readErr == nil {
			if pid, parseErr := strconv.Atoi(strings.TrimSpace(string(pidBytes))); parseErr == nil {
				if running, findErr := os.FindProcess(pid); findErr == nil {
					_ = running.Kill()
				}
			}
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Errorf("official Xray Core did not exit; last error=%v", processErr)
		}
		if t.Failed() {
			logs := serverLogs.String()
			for _, user := range []map[string]any{keep, drop, control} {
				logs = strings.ReplaceAll(logs, user["auth"].(string), "[redacted]")
			}
			if len(logs) > 1000 {
				logs = logs[:1000]
			}
			t.Logf("official Core startup output (redacted): %s", logs)
		}
	})

	payload := []byte("n06-f08-quota-runtime-roundtrip")
	runtimeAssertHysteriaRoundTrip(t, binary, targetPort, keep["auth"].(string), pin, echo, payload, true)
	runtimeAssertHysteriaRoundTrip(t, binary, targetPort, drop["auth"].(string), pin, echo, payload, true)
	runtimeAssertHysteriaRoundTrip(t, binary, controlPort, control["auth"].(string), pin, echo, payload, true)

	changes := HysteriaClientChanges{
		Core:           core,
		CompleteConfig: config,
		Plan: EnforcementPlan{Inbounds: []InboundPlan{
			{XrayTag: "target", Protocol: "hysteria", Members: []MemberPlan{
				{XrayUserStatIdentity: keep["email"].(string), Decision: Decision{Allowed: true}},
				{XrayUserStatIdentity: drop["email"].(string), Decision: Decision{Allowed: false, Reason: "quota_exhausted"}},
			}},
			{XrayTag: "control", Protocol: "hysteria", Members: []MemberPlan{
				{XrayUserStatIdentity: control["email"].(string), Decision: Decision{Allowed: true}},
			}},
		}},
	}
	result, err := ApplyHysteriaClientChanges(context.Background(), xray.NewRuntimeStatusProvider(), changes)
	if err != nil || !result.ConfigReplaced || result.RuntimeStatus.PID <= 0 {
		t.Fatalf("quota→N04-F09 runtime result=%#v error=%v", result, err)
	}
	if got := runtimeCountLines(t, serviceCommands); got != 2 {
		t.Fatalf("controlled systemctl calls=%d, want one restart and one status read", got)
	}

	runtimeAssertHysteriaRoundTrip(t, binary, targetPort, keep["auth"].(string), pin, echo, payload, true)
	runtimeAssertHysteriaRoundTrip(t, binary, targetPort, drop["auth"].(string), pin, echo, payload, false)
	runtimeAssertHysteriaRoundTrip(t, binary, controlPort, control["auth"].(string), pin, echo, payload, true)

	recoveryChanges := HysteriaClientChanges{
		Core:           core,
		CompleteConfig: config,
		Plan: EnforcementPlan{Inbounds: []InboundPlan{
			{XrayTag: "target", Protocol: "hysteria", Members: []MemberPlan{
				{XrayUserStatIdentity: keep["email"].(string), Decision: Decision{Allowed: true}},
				{XrayUserStatIdentity: drop["email"].(string), Decision: Decision{Allowed: true}},
			}},
			{XrayTag: "control", Protocol: "hysteria", Members: []MemberPlan{
				{XrayUserStatIdentity: control["email"].(string), Decision: Decision{Allowed: true}},
			}},
		}},
	}
	recoveryResult, recoveryErr := ApplyHysteriaClientChanges(context.Background(), xray.NewRuntimeStatusProvider(), recoveryChanges)
	if recoveryErr != nil || !recoveryResult.ConfigReplaced || recoveryResult.RuntimeStatus.PID <= 0 {
		t.Fatalf("quota→N04-F09 recovery runtime result=%#v error=%v", recoveryResult, recoveryErr)
	}
	if got := runtimeCountLines(t, serviceCommands); got != 4 {
		t.Fatalf("controlled systemctl calls after recovery=%d, want two restarts and two status reads", got)
	}

	runtimeAssertHysteriaRoundTrip(t, binary, targetPort, keep["auth"].(string), pin, echo, payload, true)
	runtimeAssertHysteriaRoundTrip(t, binary, targetPort, drop["auth"].(string), pin, echo, payload, true)
	runtimeAssertHysteriaRoundTrip(t, binary, controlPort, control["auth"].(string), pin, echo, payload, true)
}

type pinnedHysteriaConfigProvider struct {
	binary string
	calls  int
	config []byte
}

func (p *pinnedHysteriaConfigProvider) ReplaceHysteriaUsers(_ context.Context, _ xray.ConfiguredCore, config []byte) (xray.ReplaceHysteriaUsersResult, error) {
	p.calls++
	p.config = append([]byte(nil), config...)
	path := filepath.Join(os.TempDir(), "xui-n06-f08-pinned-config.json")
	if err := os.WriteFile(path, config, 0o600); err != nil {
		return xray.ReplaceHysteriaUsersResult{}, err
	}
	defer os.Remove(path)
	if _, err := xray.TestConfig(p.binary, path); err != nil {
		return xray.ReplaceHysteriaUsersResult{}, err
	}
	return xray.ReplaceHysteriaUsersResult{ConfigReplaced: true}, nil
}

func runtimeHysteriaServerConfig(targetPort, controlPort int, cert, key string, target, control []any) map[string]any {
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
		"log":      map[string]any{"loglevel": "warning"},
		"inbounds": []any{hy2("target", targetPort, target), hy2("control", controlPort, control)},
		"outbounds": []any{map[string]any{
			"tag": "direct", "protocol": "freedom",
			"settings": map[string]any{"finalRules": []any{map[string]any{
				"action": "allow", "network": "tcp", "ip": []string{"127.0.0.0/8"},
			}}},
		}},
	}
}

func runtimeHysteriaTestCertificate(t *testing.T, root string) (string, string, string) {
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

func runtimeFreeHysteriaUDPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.LocalAddr().(*net.UDPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func runtimeControlledHysteriaService(t *testing.T, root, binary, active, pidFile string) string {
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

type runtimeLoopbackEcho struct {
	endpoint    string
	connections chan struct{}
}

func runtimeStartLoopbackEcho(t *testing.T) *runtimeLoopbackEcho {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen for loopback echo: %v", err)
	}
	echo := &runtimeLoopbackEcho{endpoint: listener.Addr().String(), connections: make(chan struct{}, 8)}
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
	t.Cleanup(func() { _ = listener.Close() })
	return echo
}

func (e *runtimeLoopbackEcho) waitForConnection(timeout time.Duration) bool {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-e.connections:
		return true
	case <-timer.C:
		return false
	}
}

func runtimeAssertHysteriaRoundTrip(t *testing.T, binary string, serverPort int, auth, pin string, echo *runtimeLoopbackEcho, payload []byte, wantSuccess bool) {
	t.Helper()
	localPort := runtimeFreeTCPPort(t)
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
	var clientErr error
	go func() { clientErr = client.Wait(); close(done) }()
	defer func() {
		_ = client.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("official Hysteria client did not exit")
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
			if wantSuccess {
				t.Fatalf("official Hysteria client exited: %v; output=%s", clientErr, strings.ReplaceAll(clientLogs.String(), auth, "[redacted]"))
			}
			return
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("official Hysteria client did not open SOCKS listener")
		}
		time.Sleep(20 * time.Millisecond)
	}
	got, err := runtimeHysteriaSOCKSRoundTrip(proxy, echo.endpoint, payload)
	if wantSuccess {
		if err != nil || !bytes.Equal(got, payload) || !echo.waitForConnection(time.Second) {
			t.Fatalf("official Hysteria authentication/payload failed: error=%v", err)
		}
	} else if err == nil || echo.waitForConnection(200*time.Millisecond) {
		t.Fatal("rejected Hysteria auth reached the loopback destination")
	}
}

func runtimeHysteriaSOCKSRoundTrip(proxy, destination string, payload []byte) ([]byte, error) {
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

func runtimeFreeTCPPort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

func runtimeCountLines(t *testing.T, path string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Count(data, []byte{'\n'})
}
