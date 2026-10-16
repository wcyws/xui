package compiler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestApplyRawPatchAcceptsAdvancedFieldsAndPreservesCompiledFragments(t *testing.T) {
	config := applyRawPatchTestConfig(t)
	before, err := json.Marshal(config.JSON)
	if err != nil {
		t.Fatalf("json.Marshal(config.JSON) error = %v", err)
	}

	got, err := compiler.ApplyRawPatch(config, map[string]any{
		"log":     map[string]any{"loglevel": "debug"},
		"routing": map[string]any{"domainStrategy": "AsIs"},
		"policy": map[string]any{"levels": map[string]any{
			"0": map[string]any{"connIdle": 60},
		}},
	})
	if err != nil {
		t.Fatalf("ApplyRawPatch() error = %v", err)
	}

	logConfig, ok := got["log"].(map[string]any)
	if !ok || logConfig["loglevel"] != "debug" {
		t.Fatalf("patched log = %#v, want debug", got["log"])
	}
	if got["routing"].(map[string]any)["domainStrategy"] != "AsIs" {
		t.Fatalf("patched business routing = %#v, want AsIs", got["routing"])
	}
	inbounds, ok := got["inbounds"].([]any)
	if !ok || len(inbounds) != 2 {
		t.Fatalf("patched inbounds = %#v, want API and one business inbound", got["inbounds"])
	}
	if _, ok := inbounds[0].(map[string]any)["port"].(json.Number); !ok {
		t.Fatalf("API port type = %T, want json.Number", inbounds[0].(map[string]any)["port"])
	}
	firstRule := got["routing"].(map[string]any)["rules"].([]any)[0].(map[string]any)
	if firstRule["inboundTag"].([]any)[0] != "xui-api" || firstRule["outboundTag"] != "xui-api" {
		t.Fatalf("first routing rule = %#v, want reserved API route", firstRule)
	}
	businessSettings := inbounds[1].(map[string]any)["settings"].(map[string]any)
	businessClients := businessSettings["clients"].([]any)
	if businessClients[0].(map[string]any)["email"] != "stable-client@example.test" {
		t.Fatalf("managed client email = %#v, want stable identity", businessClients[0].(map[string]any)["email"])
	}
	stream := inbounds[1].(map[string]any)["streamSettings"].(map[string]any)
	if stream["network"] != "tcp" {
		t.Fatalf("business connection network = %#v, want tcp", stream["network"])
	}
	rules := got["routing"].(map[string]any)["rules"].([]any)
	if len(rules) != 2 || rules[1].(map[string]any)["outboundTag"] != "apply-raw-patch-direct" {
		t.Fatalf("business routing rules = %#v, want preserved second rule", rules)
	}
	policy := got["policy"].(map[string]any)
	levelZero := policy["levels"].(map[string]any)["0"].(map[string]any)
	if levelZero["statsUserUplink"] != true || levelZero["statsUserDownlink"] != true || levelZero["connIdle"] != json.Number("60") {
		t.Fatalf("policy level zero = %#v, want required stats and connIdle", levelZero)
	}

	got["log"].(map[string]any)["loglevel"] = "info"
	businessClients[0].(map[string]any)["email"] = "changed@example.test"
	after, err := json.Marshal(config.JSON)
	if err != nil {
		t.Fatalf("json.Marshal(config.JSON after) error = %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("ApplyRawPatch() mutated input: before=%s after=%s", before, after)
	}
}

func TestApplyRawPatchRejectsProtectedConflictsWithNilResult(t *testing.T) {
	tests := []struct {
		name  string
		patch any
		path  string
	}{
		{
			name:  "nil patch is JSON null",
			patch: nil,
			path:  "/",
		},
		{
			name: "required API service removed",
			patch: map[string]any{
				"api": map[string]any{"services": []any{"HandlerService"}},
			},
			path: "/api/services",
		},
		{
			name: "required API service duplicated case-insensitively",
			patch: map[string]any{
				"api": map[string]any{"services": []any{"StatsService", "statsservice", "HandlerService"}},
			},
			path: "/api/services/1",
		},
		{
			name: "API route gains balancer",
			patch: map[string]any{
				"routing": map[string]any{"rules": []any{
					map[string]any{
						"type":        "field",
						"inboundTag":  []any{"xui-api"},
						"outboundTag": "xui-api",
						"balancerTag": "xui-api",
					},
				}},
			},
			path: "/routing/rules/0/balancerTag",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := applyRawPatchTestConfig(t)
			got, err := compiler.ApplyRawPatch(config, test.patch)
			if err == nil {
				t.Fatal("ApplyRawPatch() error = nil, want protected conflict")
			}
			if got != nil {
				t.Fatalf("ApplyRawPatch() result = %#v, want nil", got)
			}
			if !errors.Is(err, compiler.ErrApplyRawPatch) {
				t.Fatalf("errors.Is(err, ErrApplyRawPatch) = false: %v", err)
			}
			var domainErr *derr.DomainError
			if !errors.As(err, &domainErr) || domainErr.Op != "compiler.ApplyRawPatch" {
				t.Fatalf("ApplyRawPatch() error = %#v, want DomainError with operation", err)
			}
			if !strings.Contains(err.Error(), test.path) {
				t.Fatalf("ApplyRawPatch() error = %q, want path %q", err, test.path)
			}
		})
	}
}

func TestApplyRawPatchChecksEffectiveUsersAndActualLevels(t *testing.T) {
	config := applyRawPatchTestConfig(t)
	root := cloneApplyRawPatchJSON(t, config.JSON).(map[string]any)
	inbounds := root["inbounds"].([]any)
	business := inbounds[1].(map[string]any)
	settings := business["settings"].(map[string]any)
	clients := settings["clients"].([]any)
	client := clients[0].(map[string]any)
	client["level"] = json.Number("7")
	settings["users"] = []any{map[string]any{
		"id":    "wrong-ignored-user",
		"email": "wrong-ignored@example.test",
	}}
	levels := root["policy"].(map[string]any)["levels"].(map[string]any)
	levels["7"] = map[string]any{
		"statsUserUplink":   true,
		"statsUserDownlink": true,
		"statsUserOnline":   true,
	}

	got, err := compiler.ApplyRawPatch(config, map[string]any{
		"inbounds": root["inbounds"],
		"policy":   root["policy"],
	})
	if err != nil {
		t.Fatalf("ApplyRawPatch() with effective level and ignored users error = %v", err)
	}
	finalClient := got["inbounds"].([]any)[1].(map[string]any)["settings"].(map[string]any)["clients"].([]any)[0].(map[string]any)
	if finalClient["level"] != json.Number("7") {
		t.Fatalf("effective client level = %#v, want 7", finalClient["level"])
	}

	delete(levels["7"].(map[string]any), "statsUserOnline")
	got, err = compiler.ApplyRawPatch(config, map[string]any{"inbounds": root["inbounds"], "policy": root["policy"]})
	if got != nil || err == nil || !strings.Contains(err.Error(), "/policy/levels/7/statsUserOnline") {
		t.Fatalf("actual user level lost online capability: %v %v", got, err)
	}
	root = cloneApplyRawPatchJSON(t, config.JSON).(map[string]any)
	inbounds = root["inbounds"].([]any)
	settings = inbounds[1].(map[string]any)["settings"].(map[string]any)
	clients = settings["clients"].([]any)
	clients[0].(map[string]any)["level"] = json.Number("7")
	got, err = compiler.ApplyRawPatch(config, map[string]any{"inbounds": inbounds})
	if err == nil || got != nil || !strings.Contains(err.Error(), "/policy/levels/7") {
		t.Fatalf("missing level policy result = %#v, error = %v; want nil and level path", got, err)
	}

	root = cloneApplyRawPatchJSON(t, config.JSON).(map[string]any)
	inbounds = root["inbounds"].([]any)
	settings = inbounds[1].(map[string]any)["settings"].(map[string]any)
	settings["users"] = settings["clients"]
	delete(settings, "clients")
	got, err = compiler.ApplyRawPatch(config, map[string]any{"inbounds": inbounds})
	if err != nil {
		t.Fatalf("ApplyRawPatch() with users alias error = %v", err)
	}
}

func TestApplyRawPatchRejectsEndpointIdentityAndOutboundMutations(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(root map[string]any)
		path   string
	}{
		{
			name: "API listen mode",
			mutate: func(root map[string]any) {
				root["api"].(map[string]any)["listen"] = "127.0.0.1:10085"
			},
			path: "/api/listen",
		},
		{
			name: "managed email",
			mutate: func(root map[string]any) {
				root["inbounds"].([]any)[1].(map[string]any)["settings"].(map[string]any)["clients"].([]any)[0].(map[string]any)["email"] = "changed@example.test"
			},
			path: "/inbounds/1/settings/clients/0/email",
		},
		{
			name: "reserved outbound",
			mutate: func(root map[string]any) {
				outbounds := root["outbounds"].([]any)
				root["outbounds"] = append(outbounds, map[string]any{"tag": "xui-api", "protocol": "freedom"})
			},
			path: "/outbounds/1/tag",
		},
		{
			name: "system uplink statistics",
			mutate: func(root map[string]any) {
				root["policy"].(map[string]any)["system"].(map[string]any)["statsInboundUplink"] = false
			},
			path: "/policy/system/statsInboundUplink",
		},
		{
			name: "member deletion",
			mutate: func(root map[string]any) {
				root["inbounds"].([]any)[1].(map[string]any)["settings"].(map[string]any)["clients"] = []any{}
			},
			path: "/inbounds/1/settings",
		},
		{
			name: "case-folded protected statistics field",
			mutate: func(root map[string]any) {
				root["policy"].(map[string]any)["levels"].(map[string]any)["0"].(map[string]any)["statsuserUplink"] = false
			},
			path: "/policy/levels/0/statsuserUplink",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := applyRawPatchTestConfig(t)
			root := cloneApplyRawPatchJSON(t, config.JSON).(map[string]any)
			test.mutate(root)
			got, err := compiler.ApplyRawPatch(config, root)
			if err == nil || got != nil || !strings.Contains(err.Error(), test.path) {
				t.Fatalf("ApplyRawPatch() result = %#v, error = %v; want nil and path %q", got, err, test.path)
			}
		})
	}
}

func TestApplyRawPatchProtectsCompiledHysteriaAuth(t *testing.T) {
	config := applyRawPatchHysteriaTestConfig(t)
	root := cloneApplyRawPatchJSON(t, config.JSON).(map[string]any)
	root["inbounds"].([]any)[1].(map[string]any)["settings"].(map[string]any)["clients"].([]any)[0].(map[string]any)["auth"] = "changed-hy2-auth"

	got, err := compiler.ApplyRawPatch(config, map[string]any{"inbounds": root["inbounds"]})
	if err == nil || got != nil || !strings.Contains(err.Error(), "/inbounds/1/settings/clients/0/auth") {
		t.Fatalf("HY2 auth mutation result = %#v, error = %v; want nil and auth path", got, err)
	}
}

func applyRawPatchHysteriaTestConfig(t *testing.T) compiler.RawPatchConfig {
	t.Helper()
	base := applyRawPatchTestConfig(t)
	input := hysteria2Inbound()
	input.ID = "apply-raw-patch-hysteria"
	input.Tag = "apply-raw-patch-hysteria"
	input.Clients = []inbound.ClientIR{{ID: "hy2-client", Hysteria2Auth: "stable-hy2-auth"}}
	compiled, err := compiler.CompileInbounds([]inbound.InboundIR{input}, []compiler.ClientStatIdentity{{
		ClientID:             "hy2-client",
		XrayUserStatIdentity: "stable-hy2@example.test",
	}})
	if err != nil {
		t.Fatalf("CompileInbounds(HY2) error = %v", err)
	}

	root := cloneApplyRawPatchJSON(t, base.JSON).(map[string]any)
	inbounds := root["inbounds"].([]any)
	inbounds[1] = compiled.JSON[0]
	rules := root["routing"].(map[string]any)["rules"].([]any)
	rules[1] = map[string]any{
		"type":        "field",
		"inboundTag":  []any{"apply-raw-patch-hysteria"},
		"outboundTag": "apply-raw-patch-direct",
	}
	root["routing"].(map[string]any)["rules"] = rules
	return compiler.RawPatchConfig{
		JSON:       root,
		APIAddress: base.APIAddress,
		Inbounds:   compiled,
	}
}

func cloneApplyRawPatchJSON(t *testing.T, value any) any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var clone any
	if err := decoder.Decode(&clone); err != nil {
		t.Fatalf("json.Decoder.Decode() error = %v", err)
	}
	return clone
}

func applyRawPatchTestConfig(t *testing.T) compiler.RawPatchConfig {
	t.Helper()
	return applyRawPatchTestConfigAt(t, "127.0.0.1:10085", 19081)
}

func applyRawPatchTestConfigAt(t *testing.T, apiAddress string, businessPort int) compiler.RawPatchConfig {
	t.Helper()
	const (
		inboundID   = "apply-raw-patch-inbound"
		inboundTag  = "apply-raw-patch-vless"
		outboundID  = "apply-raw-patch-outbound"
		outboundTag = "apply-raw-patch-direct"
		clientID    = "apply-raw-patch-client"
		clientEmail = "stable-client@example.test"
	)

	resolvedInbound := inbound.ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:                inboundID,
				Tag:               inboundTag,
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              businessPort,
				ClientRefs:        []ir.ClientRef{{ClientID: clientID}},
				DefaultOutboundID: outboundID,
				ProtocolConfig:    json.RawMessage(`{"decryption":"none"}`),
			},
			ResolvedOutboundID: outboundID,
		},
		Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		Security:  security.SecurityConfig{Kind: security.KindNone},
	}
	businessInbound, err := inbound.BuildVLESSInboundIR(resolvedInbound, []ir.GlobalClient{{
		ID:       clientID,
		Identity: json.RawMessage(`{"uuid":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"}`),
	}})
	if err != nil {
		t.Fatalf("BuildVLESSInboundIR() error = %v", err)
	}
	compiledInbounds, err := compiler.CompileInbounds(
		[]inbound.InboundIR{businessInbound},
		[]compiler.ClientStatIdentity{{ClientID: clientID, XrayUserStatIdentity: clientEmail}},
	)
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}

	resolvedOutbound := outbound.ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: ir.OutboundConfig{
			ID:       outboundID,
			Tag:      outboundTag,
			Protocol: ir.ProtocolFreedom,
		}},
	}
	compiledOutbounds, err := compiler.CompileOutbounds([]outbound.OutboundIR{mustBuildFreedomOutbound(t, resolvedOutbound)})
	if err != nil {
		t.Fatalf("CompileOutbounds() error = %v", err)
	}
	node := ir.NodeIR{
		Inbounds:  []ir.ResolvedInbound{resolvedInbound.ResolvedInbound},
		Outbounds: []ir.ResolvedOutbound{resolvedOutbound.ResolvedOutbound},
	}
	businessRouting, err := compiler.CompileMinimalRouting(node)
	if err != nil {
		t.Fatalf("CompileMinimalRouting() error = %v", err)
	}
	localAPI, err := compiler.CompileLocalAPI(apiAddress)
	if err != nil {
		t.Fatalf("CompileLocalAPI() error = %v", err)
	}

	inbounds := []any{localAPI.Inbound}
	for _, value := range compiledInbounds.JSON {
		inbounds = append(inbounds, value)
	}
	businessRules := businessRouting["rules"].([]any)
	rules := append([]any{localAPI.Rule}, businessRules...)
	outbounds := make([]any, 0, len(compiledOutbounds))
	for _, value := range compiledOutbounds {
		outbounds = append(outbounds, value)
	}
	configJSON := map[string]any{
		"api":       localAPI.API,
		"inbounds":  inbounds,
		"outbounds": outbounds,
		"routing":   map[string]any{"rules": rules},
	}
	for key, value := range compiler.CompilePolicyStats(node) {
		configJSON[key] = value
	}
	return compiler.RawPatchConfig{
		JSON:       configJSON,
		APIAddress: apiAddress,
		Inbounds:   compiledInbounds,
	}
}

func mustBuildFreedomOutbound(t *testing.T, resolved outbound.ResolvedOutbound) outbound.OutboundIR {
	t.Helper()
	compiled, err := outbound.BuildFreedomOutboundIR(resolved)
	if err != nil {
		t.Fatalf("BuildFreedomOutboundIR() error = %v", err)
	}
	return compiled
}

func TestApplyRawPatchProtectsOnlineCapability(t *testing.T) {
	for _, value := range []any{false, nil} {
		got, err := compiler.ApplyRawPatch(applyRawPatchTestConfig(t), map[string]any{"policy": map[string]any{"levels": map[string]any{"0": map[string]any{"statsUserOnline": value}}}})
		if got != nil || err == nil || !strings.Contains(err.Error(), "/policy/levels/0/statsUserOnline") {
			t.Fatalf("online conflict: %v %v", got, err)
		}
	}
}
