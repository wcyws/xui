package quota

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/xray"
)

// TestApplyHysteriaClientChangesAgainstPinnedXray checks that the complete
// filtered config accepted by the provider seam is accepted by the pinned
// official Xray binary. It does not start a service or claim runtime readiness.
func TestApplyHysteriaClientChangesAgainstPinnedXray(t *testing.T) {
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
