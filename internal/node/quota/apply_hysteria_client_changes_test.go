package quota

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/node/xray"
)

type hysteriaChangesProvider struct {
	calls  int
	core   xray.ConfiguredCore
	config []byte
	result xray.ReplaceHysteriaUsersResult
	err    error
}

func (p *hysteriaChangesProvider) ReplaceHysteriaUsers(_ context.Context, core xray.ConfiguredCore, config []byte) (xray.ReplaceHysteriaUsersResult, error) {
	p.calls++
	p.core = core
	p.config = append([]byte(nil), config...)
	return p.result, p.err
}

func TestApplyHysteriaClientChangesFiltersAllHysteriaInboundsAndPreservesObjects(t *testing.T) {
	complete := []byte(`{
  "log":{"loglevel":"warning"},
  "inbounds":[
    {"tag":"hy-a","protocol":"hysteria","settings":{"version":2,"clients":[{"auth":"a-keep","email":"keep@example.test","level":2,"extra":{"x":1}},{"auth":"a-drop","email":"drop@example.test","level":3}]}},
    {"tag":"vless","protocol":"vless","settings":{"clients":[{"id":"uuid","email":"vless@example.test"}]}},
    {"tag":"hy-b","protocol":"hysteria","settings":{"version":2,"clients":[{"auth":"b-drop","email":"other@example.test"},{"auth":"b-keep","email":"keep-b@example.test","extra":"preserve"}]}}
  ],
  "outbounds":[{"protocol":"freedom","settings":{"domainStrategy":"UseIPv4"}}]
}`)
	provider := &hysteriaChangesProvider{result: xray.ReplaceHysteriaUsersResult{ConfigReplaced: true, RuntimeStatus: xray.RuntimeStatus{PID: 42}}}
	core := xray.ConfiguredCore{Binary: "/xray", ConfigPath: "/xray.json"}
	changes := HysteriaClientChanges{
		Core:           core,
		CompleteConfig: complete,
		Plan: EnforcementPlan{Inbounds: []InboundPlan{
			{XrayTag: "hy-a", Protocol: "hysteria", Members: []MemberPlan{
				{XrayUserStatIdentity: "drop@example.test", Decision: Decision{Allowed: false, Reason: "quota_exhausted"}},
				{XrayUserStatIdentity: "keep@example.test", Decision: Decision{Allowed: true}},
			}},
			{XrayTag: "hy-b", Protocol: "hysteria", Members: []MemberPlan{
				{XrayUserStatIdentity: "keep-b@example.test", Decision: Decision{Allowed: true}},
			}},
		}},
	}

	got, err := ApplyHysteriaClientChanges(context.Background(), provider, changes)
	if err != nil {
		t.Fatalf("ApplyHysteriaClientChanges() error = %v", err)
	}
	if !reflect.DeepEqual(got, provider.result) || provider.calls != 1 || !reflect.DeepEqual(provider.core, core) {
		t.Fatalf("provider result/call/core = %#v/%d/%#v, want %#v/1/%#v", got, provider.calls, provider.core, provider.result, core)
	}
	if !bytesEqual(complete, changes.CompleteConfig) {
		t.Fatal("ApplyHysteriaClientChanges mutated the complete config input")
	}

	var gotConfig, wantConfig map[string]any
	decodeJSON(t, provider.config, &gotConfig)
	decodeJSON(t, complete, &wantConfig)
	gotInbounds := gotConfig["inbounds"].([]any)
	wantInbounds := wantConfig["inbounds"].([]any)
	hyAClients := gotInbounds[0].(map[string]any)["settings"].(map[string]any)["clients"].([]any)
	if len(hyAClients) != 1 {
		t.Fatalf("hy-a clients = %#v, want one client", hyAClients)
	}
	if !reflect.DeepEqual(hyAClients[0], map[string]any{"auth": "a-keep", "email": "keep@example.test", "level": float64(2), "extra": map[string]any{"x": float64(1)}}) {
		t.Fatalf("hy-a retained client = %#v, want original object", hyAClients[0])
	}
	if gotInbounds[2].(map[string]any)["settings"].(map[string]any)["clients"].([]any)[0].(map[string]any)["email"] != "keep-b@example.test" {
		t.Fatalf("hy-b clients = %#v", gotInbounds[2].(map[string]any)["settings"].(map[string]any)["clients"])
	}
	if !reflect.DeepEqual(gotInbounds[1], wantInbounds[1]) || !reflect.DeepEqual(gotConfig["outbounds"], wantConfig["outbounds"]) {
		t.Fatal("non-Hysteria configuration changed")
	}
}

func TestApplyHysteriaClientChangesAllowsEmptySet(t *testing.T) {
	provider := &hysteriaChangesProvider{}
	config := []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria","settings":{"clients":[{"auth":"secret","email":"user@example.test"}]}}]}`)
	_, err := ApplyHysteriaClientChanges(context.Background(), provider, HysteriaClientChanges{
		CompleteConfig: config,
		Plan:           EnforcementPlan{Inbounds: []InboundPlan{{XrayTag: "hy", Protocol: "hysteria"}}},
	})
	if err != nil {
		t.Fatalf("ApplyHysteriaClientChanges() error = %v", err)
	}
	if provider.calls != 1 || !strings.Contains(string(provider.config), `"clients":[]`) {
		t.Fatalf("provider calls/config = %d/%s, want one call and empty clients", provider.calls, provider.config)
	}
}

func TestApplyHysteriaClientChangesUsesWholeEffectiveCandidate(t *testing.T) {
	complete := []byte(`{"inbounds":[{"tag":"vless","protocol":"vless","settings":{"clients":[{"id":"keep","email":"keep@example.test"},{"id":"drop","email":"drop@example.test"}]}},{"tag":"hy","protocol":"hysteria","settings":{"clients":[{"auth":"keep-auth","email":"keep@example.test"},{"auth":"drop-auth","email":"drop@example.test"}]}}]}`)
	effective := []byte(`{"inbounds":[{"tag":"vless","protocol":"vless","settings":{"clients":[{"id":"keep","email":"keep@example.test"}]}},{"tag":"hy","protocol":"hysteria","settings":{"clients":[{"auth":"keep-auth","email":"keep@example.test"}]}}]}`)
	plan := EnforcementPlan{Inbounds: []InboundPlan{{XrayTag: "hy", Protocol: "hysteria", Members: []MemberPlan{{XrayUserStatIdentity: "keep@example.test", Decision: Decision{Allowed: true}}, {XrayUserStatIdentity: "drop@example.test", Decision: Decision{Reason: "quota_exhausted"}}}}}}
	provider := &hysteriaChangesProvider{}
	_, err := ApplyHysteriaClientChanges(context.Background(), provider, HysteriaClientChanges{Plan: plan, CompleteConfig: complete, EffectiveConfig: effective})
	if err != nil || provider.calls != 1 {
		t.Fatalf("effective candidate was not supplied once: calls=%d error=%v", provider.calls, err)
	}
	var root struct {
		Inbounds []struct {
			Settings struct {
				Clients []json.RawMessage `json:"clients"`
			} `json:"settings"`
		} `json:"inbounds"`
	}
	if err := json.Unmarshal(provider.config, &root); err != nil || len(root.Inbounds) != 2 ||
		len(root.Inbounds[0].Settings.Clients) != 1 || len(root.Inbounds[1].Settings.Clients) != 1 {
		t.Fatalf("whole candidate reintroduced denied users: %s, %v", provider.config, err)
	}
	if !bytesEqual(complete, []byte(`{"inbounds":[{"tag":"vless","protocol":"vless","settings":{"clients":[{"id":"keep","email":"keep@example.test"},{"id":"drop","email":"drop@example.test"}]}},{"tag":"hy","protocol":"hysteria","settings":{"clients":[{"auth":"keep-auth","email":"keep@example.test"},{"auth":"drop-auth","email":"drop@example.test"}]}}]}`)) {
		t.Fatal("original authentication source was changed")
	}
}

func TestApplyHysteriaClientChangesRejectsInvalidInputWithoutProvider(t *testing.T) {
	cause := errors.New("provider must not be called")
	for _, test := range []struct {
		name    string
		config  []byte
		plan    EnforcementPlan
		wantErr string
	}{
		{name: "invalid json", config: []byte(`{`), wantErr: "invalid JSON"},
		{name: "missing inbound plan", config: []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria","settings":{"clients":[]}}]}`), wantErr: "no unique hysteria plan"},
		{name: "duplicate email", config: []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria","settings":{"clients":[{"email":"same@example.test"},{"email":"same@example.test"}]}}]}`), plan: EnforcementPlan{Inbounds: []InboundPlan{{XrayTag: "hy", Protocol: "hysteria"}}}, wantErr: "duplicate client email"},
		{name: "allowed identity absent", config: []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria","settings":{"clients":[{"auth":"secret","email":"other@example.test"}]}}]}`), plan: EnforcementPlan{Inbounds: []InboundPlan{{XrayTag: "hy", Protocol: "hysteria", Members: []MemberPlan{{XrayUserStatIdentity: "missing@example.test", Decision: Decision{Allowed: true}}}}}}, wantErr: "must be present"},
		{name: "duplicate plan", config: []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria","settings":{"clients":[]}}]}`), plan: EnforcementPlan{Inbounds: []InboundPlan{{XrayTag: "hy", Protocol: "hysteria"}, {XrayTag: "hy", Protocol: "hysteria"}}}, wantErr: "duplicate hysteria inbound tag"},
	} {
		t.Run(test.name, func(t *testing.T) {
			provider := &hysteriaChangesProvider{err: cause}
			_, err := ApplyHysteriaClientChanges(context.Background(), provider, HysteriaClientChanges{CompleteConfig: test.config, Plan: test.plan})
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("error = %v, want substring %q", err, test.wantErr)
			}
			if provider.calls != 0 {
				t.Fatalf("provider calls = %d, want zero", provider.calls)
			}
		})
	}
}

func TestApplyHysteriaClientChangesReturnsProviderResultAndCause(t *testing.T) {
	cause := errors.New("replace failed")
	want := xray.ReplaceHysteriaUsersResult{ConfigReplaced: true, RuntimeStatus: xray.RuntimeStatus{PID: 7}}
	provider := &hysteriaChangesProvider{result: want, err: cause}
	got, err := ApplyHysteriaClientChanges(context.Background(), provider, HysteriaClientChanges{
		Core:           xray.ConfiguredCore{Binary: "binary", ConfigPath: "config"},
		CompleteConfig: []byte(`{"inbounds":[{"tag":"hy","protocol":"hysteria","settings":{"clients":[]}}]}`),
		Plan:           EnforcementPlan{Inbounds: []InboundPlan{{XrayTag: "hy", Protocol: "hysteria"}}},
	})
	if !reflect.DeepEqual(got, want) || !errors.Is(err, cause) || provider.calls != 1 {
		t.Fatalf("result/error/calls = %#v/%v/%d, want %#v/cause/1", got, err, provider.calls, want)
	}
}

func decodeJSON(t *testing.T, data []byte, target any) {
	t.Helper()
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
