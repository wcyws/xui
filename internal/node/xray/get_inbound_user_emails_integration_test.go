package xray

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetInboundUserEmailsAgainstPinnedXray(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !strings.Contains(string(version), "26.7.28") || !strings.Contains(string(version), "5ca6f4b") {
		t.Fatalf("official Xray version does not match v26.7.28/5ca6f4b: error=%v version=%q", err, version)
	}
	t.Logf("pinned Xray: %s", strings.TrimSpace(string(version)))

	root := t.TempDir()
	cert, key, _ := hysteriaTestCertificate(t, root)
	apiPort, vlessTargetPort, vlessControlPort := freeTCPPort(t), freeTCPPort(t), freeTCPPort(t)
	hyTargetPort, hyControlPort := freeHysteriaUDPPort(t), freeHysteriaUDPPort(t)
	endpoint := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	provider := NewUserProvider(endpoint)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	vlessFirst := VLESSUser{UUID: "11111111-1111-4111-8111-111111111111", CoreEmail: "VLESS.First@example.test"}
	vlessSecond := VLESSUser{UUID: "22222222-2222-4222-8222-222222222222", CoreEmail: "vless.second@example.test"}
	hyFirst := map[string]any{"auth": "hy-first-auth", "email": "HY.First@example.test"}
	hySecond := map[string]any{"auth": "hy-second-auth", "email": "hy.second@example.test"}
	hyNew := map[string]any{"auth": "hy-new-auth", "email": "hy.new@example.test"}
	const vlessControlEmail = "vless.control@example.test"
	const hyControlEmail = "hy.control@example.test"
	control := map[string]any{"auth": "hy-control-auth", "email": hyControlEmail}
	writeConfig := func(vlessUsers, hyUsers []any) string {
		config := hysteriaServerConfig(hyTargetPort, hyControlPort, vlessControlPort, cert, key, hyUsers, []any{control}, "33333333-3333-4333-8333-333333333333")
		config["api"] = map[string]any{"tag": "api", "services": []string{"HandlerService"}}
		config["inbounds"] = append(config["inbounds"].([]any),
			map[string]any{"tag": "vless-target", "listen": "127.0.0.1", "port": vlessTargetPort, "protocol": "vless", "settings": map[string]any{"decryption": "none", "clients": vlessUsers}, "streamSettings": map[string]any{"network": "tcp"}},
			map[string]any{"tag": "api", "listen": "127.0.0.1", "port": apiPort, "protocol": "dokodemo-door", "settings": map[string]any{"address": "127.0.0.1"}},
		)
		config["inbounds"].([]any)[2].(map[string]any)["settings"].(map[string]any)["clients"] = []any{map[string]any{"id": "33333333-3333-4333-8333-333333333333", "email": vlessControlEmail}}
		config["routing"] = map[string]any{"rules": []any{map[string]any{"type": "field", "inboundTag": []string{"api"}, "outboundTag": "api"}}}
		contents, err := json.Marshal(config)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, contents, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	read := func(tag string, want ...string) {
		t.Helper()
		got, err := provider.GetInboundUserEmails(ctx, tag)
		if err != nil || got == nil {
			t.Fatalf("GetInboundUserEmails(%q) = %q, %v", tag, got, err)
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("GetInboundUserEmails(%q) = %q, want %q", tag, got, want)
		}
	}
	readControls := func() {
		t.Helper()
		read("vless-control", vlessControlEmail)
		read("unrequested", hyControlEmail)
	}

	stop := startPinnedInboundUsersCore(t, binary, writeConfig(
		[]any{map[string]any{"id": vlessFirst.UUID, "email": vlessFirst.CoreEmail}},
		[]any{hyFirst, hySecond},
	), endpoint)
	read("vless-target", vlessFirst.CoreEmail)
	read("target", hyFirst["email"].(string), hySecond["email"].(string))
	readControls()
	read("vless-target", vlessFirst.CoreEmail)
	read("target", hyFirst["email"].(string), hySecond["email"].(string))
	readControls()

	if err := provider.AddVLESSUser(ctx, "vless-target", vlessSecond); err != nil {
		t.Fatalf("add real VLESS user: %v", err)
	}
	read("vless-target", vlessFirst.CoreEmail, vlessSecond.CoreEmail)
	for _, email := range []string{vlessFirst.CoreEmail, vlessSecond.CoreEmail} {
		if err := provider.RemoveVLESSUser(ctx, "vless-target", email); err != nil {
			t.Fatalf("remove real VLESS user: %v", err)
		}
	}
	read("vless-target")
	read("target", hyFirst["email"].(string), hySecond["email"].(string))
	readControls()
	stop()

	stop = startPinnedInboundUsersCore(t, binary, writeConfig([]any{}, []any{hyNew}), endpoint)
	read("vless-target")
	read("target", hyNew["email"].(string))
	readControls()
	read("target", hyNew["email"].(string))
	readControls()
	stop()

	_ = startPinnedInboundUsersCore(t, binary, writeConfig([]any{}, []any{}), endpoint)
	read("vless-target")
	read("target")
	readControls()
	read("target")
	readControls()

	missing, err := provider.GetInboundUserEmails(ctx, "missing-inbound")
	if missing != nil || status.Code(err) != codes.Unknown || !strings.Contains(err.Error(), "handler not found: missing-inbound") {
		t.Fatalf("unknown tag result=%v error=%v, want official missing handler cause", missing, err)
	}
	t.Logf("official unknown handler cause: %v", errors.Unwrap(err))
	canceled, cancelRequest := context.WithCancel(context.Background())
	cancelRequest()
	if got, err := provider.GetInboundUserEmails(canceled, "target"); got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled read result=%v error=%v", got, err)
	}
}

func startPinnedInboundUsersCore(t *testing.T, binary, configPath, endpoint string) func() {
	t.Helper()
	process := exec.Command(binary, "run", "-c", configPath)
	var logs bytes.Buffer
	process.Stdout, process.Stderr = &logs, &logs
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = process.Wait(); close(done) }()
	var once sync.Once
	stop := func() {
		t.Helper()
		once.Do(func() {
			_ = process.Process.Kill()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				t.Error("pinned Xray did not exit")
			}
		})
	}
	t.Cleanup(func() {
		stop()
		if t.Failed() {
			t.Logf("pinned Xray logs: %s", logs.String())
		}
	})
	waitForTCP(t, endpoint, done)
	return stop
}
