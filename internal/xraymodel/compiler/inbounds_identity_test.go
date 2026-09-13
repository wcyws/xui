package compiler_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompileInboundsJoinsStableIdentitiesAndBindsActualMembers(t *testing.T) {
	first := vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	first.ID, first.Tag = "inbound-a", "vless-a"
	first.Clients = []inbound.ClientIR{
		{ID: "client-target", UUID: compilerTestUUID, Email: "display-target"},
		{ID: "client-control", UUID: "22222222-2222-4222-8222-222222222222", Email: "display-control"},
	}
	second := vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	second.ID, second.Tag = "inbound-b", "vless-b"
	second.Clients = []inbound.ClientIR{
		{ID: "client-target", UUID: compilerTestUUID, Email: "different-display-label"},
	}
	inputs := []inbound.InboundIR{first, second}
	identities := []compiler.ClientStatIdentity{
		{ClientID: "client-target", XrayUserStatIdentity: "Stable@Target"},
		{ClientID: "client-control", XrayUserStatIdentity: "stable-control"},
		{ClientID: "client-target", XrayUserStatIdentity: "Stable@Target"},
	}

	before, err := json.Marshal(inputs)
	if err != nil {
		t.Fatalf("json.Marshal(inputs) error = %v", err)
	}

	got, err := compiler.CompileInbounds(inputs, identities)
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}

	wantIdentities := []compiler.ClientIdentity{
		{ClientID: "client-target", CoreEmail: "Stable@Target"},
		{ClientID: "client-control", CoreEmail: "stable-control"},
	}
	if !reflect.DeepEqual(got.ClientIdentities, wantIdentities) {
		t.Fatalf("ClientIdentities = %#v, want %#v", got.ClientIdentities, wantIdentities)
	}
	wantBindings := []compiler.InboundBinding{
		{InboundID: "inbound-a", Tag: "vless-a", Protocol: "vless", ClientIDs: []string{"client-target", "client-control"}},
		{InboundID: "inbound-b", Tag: "vless-b", Protocol: "vless", ClientIDs: []string{"client-target"}},
	}
	if !reflect.DeepEqual(got.InboundBindings, wantBindings) {
		t.Fatalf("InboundBindings = %#v, want %#v", got.InboundBindings, wantBindings)
	}
	if len(got.JSON) != 2 {
		t.Fatalf("len(JSON) = %d, want 2", len(got.JSON))
	}
	for i, wantTag := range []string{"vless-a", "vless-b"} {
		if got.JSON[i]["tag"] != wantTag || got.JSON[i]["protocol"] != "vless" {
			t.Fatalf("JSON[%d] identity = %#v, want tag=%q protocol=vless", i, got.JSON[i], wantTag)
		}
		settings := got.JSON[i]["settings"].(map[string]any)
		clients := settings["clients"].([]map[string]any)
		if clients[0]["email"] != "Stable@Target" {
			t.Fatalf("JSON[%d] target email = %#v, want persisted spelling", i, clients[0]["email"])
		}
		if i == 0 && clients[1]["email"] != "stable-control" {
			t.Fatalf("JSON[%d] control email = %#v, want persisted spelling", i, clients[1]["email"])
		}
		if strings.Contains(string(mustJSON(t, got.JSON[i])), "display-") {
			t.Fatalf("JSON[%d] used display label as Core identity: %#v", i, got.JSON[i])
		}
	}

	after, err := json.Marshal(inputs)
	if err != nil {
		t.Fatalf("json.Marshal(inputs after) error = %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("CompileInbounds() mutated inputs: before=%s after=%s", before, after)
	}
}

func TestCompileInboundsUsesStableIdentityForHysteria2Email(t *testing.T) {
	input := hysteria2Inbound()
	input.Clients = []inbound.ClientIR{{
		ID:            "hy2-client",
		Hysteria2Auth: "hy2-auth",
		Email:         "hy2-display-label",
	}}

	got, err := compiler.CompileInbounds([]inbound.InboundIR{input}, []compiler.ClientStatIdentity{
		{ClientID: "hy2-client", XrayUserStatIdentity: "hy2-stable@example.test"},
	})
	if err != nil {
		t.Fatalf("CompileInbounds() error = %v", err)
	}
	if got.JSON[0]["protocol"] != "hysteria" {
		t.Fatalf("JSON protocol = %#v, want hysteria", got.JSON[0]["protocol"])
	}
	settings := got.JSON[0]["settings"].(map[string]any)
	clients := settings["clients"].([]map[string]any)
	if clients[0]["auth"] != "hy2-auth" || clients[0]["email"] != "hy2-stable@example.test" {
		t.Fatalf("HY2 client = %#v, want auth preserved and stable email", clients[0])
	}
	if !reflect.DeepEqual(got.InboundBindings, []compiler.InboundBinding{{
		InboundID: "hysteria2-1",
		Tag:       "hysteria2-in",
		Protocol:  "hysteria",
		ClientIDs: []string{"hy2-client"},
	}}) {
		t.Fatalf("HY2 InboundBindings = %#v", got.InboundBindings)
	}
}

func TestCompileInboundsRejectsIdentityAndTargetConflictsWithZeroOutput(t *testing.T) {
	base := vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	base.Clients = []inbound.ClientIR{{ID: "client-a", UUID: compilerTestUUID, Email: "display-a"}}

	conflictingInbound := base
	conflictingInbound.ID = "inbound-b"
	conflictingInbound.Tag = "vless-b"
	conflictingInbound.Clients = []inbound.ClientIR{{ID: "client-b", UUID: "22222222-2222-4222-8222-222222222222", Email: "display-b"}}

	tests := []struct {
		name       string
		inputs     []inbound.InboundIR
		identities []compiler.ClientStatIdentity
	}{
		{
			name:       "missing identity",
			inputs:     []inbound.InboundIR{base},
			identities: nil,
		},
		{
			name:   "missing tag",
			inputs: []inbound.InboundIR{func() inbound.InboundIR { input := base; input.Tag = ""; return input }()},
			identities: []compiler.ClientStatIdentity{{
				ClientID: "client-a", XrayUserStatIdentity: "stable-a",
			}},
		},
		{
			name:   "same client has contradictory identities",
			inputs: []inbound.InboundIR{base},
			identities: []compiler.ClientStatIdentity{
				{ClientID: "client-a", XrayUserStatIdentity: "stable-a"},
				{ClientID: "client-a", XrayUserStatIdentity: "stable-b"},
			},
		},
		{
			name:       "identity belongs to distinct compiled clients",
			inputs:     []inbound.InboundIR{base, conflictingInbound},
			identities: []compiler.ClientStatIdentity{{ClientID: "client-a", XrayUserStatIdentity: "same-stable"}, {ClientID: "client-b", XrayUserStatIdentity: "same-stable"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := compiler.CompileInbounds(test.inputs, test.identities)
			if err == nil {
				t.Fatal("CompileInbounds() error = nil, want conflict")
			}
			if !reflect.DeepEqual(got, compiler.CompiledInbounds{}) {
				t.Fatalf("CompileInbounds() output = %#v, want zero output", got)
			}
		})
	}
}

func TestCompileInboundsCaseFoldIsScopedToActualVLESSInbound(t *testing.T) {
	first := vlessInbound(transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, security.SecurityConfig{Kind: security.KindNone})
	first.Clients = []inbound.ClientIR{
		{ID: "client-a", UUID: compilerTestUUID},
		{ID: "client-b", UUID: "22222222-2222-4222-8222-222222222222"},
	}
	_, err := compiler.CompileInbounds([]inbound.InboundIR{first}, []compiler.ClientStatIdentity{
		{ClientID: "client-a", XrayUserStatIdentity: "CaseFold@example.test"},
		{ClientID: "client-b", XrayUserStatIdentity: "casefold@EXAMPLE.test"},
	})
	if err == nil {
		t.Fatal("same-inbound VLESS case-fold collision error = nil")
	}

	duplicateMember := first
	duplicateMember.Clients = []inbound.ClientIR{
		{ID: "client-a", UUID: compilerTestUUID},
		{ID: "client-a", UUID: compilerTestUUID},
	}
	if got, err := compiler.CompileInbounds([]inbound.InboundIR{duplicateMember}, []compiler.ClientStatIdentity{
		{ClientID: "client-a", XrayUserStatIdentity: "duplicate@example.test"},
	}); err == nil || !reflect.DeepEqual(got, compiler.CompiledInbounds{}) {
		t.Fatalf("same-inbound duplicate member = %#v, %v; want zero output and error", got, err)
	}

	second := first
	second.ID, second.Tag = "inbound-b", "vless-b"
	second.Clients = []inbound.ClientIR{{ID: "client-b", UUID: "22222222-2222-4222-8222-222222222222"}}
	first.Clients = first.Clients[:1]
	got, err := compiler.CompileInbounds([]inbound.InboundIR{first, second}, []compiler.ClientStatIdentity{
		{ClientID: "client-a", XrayUserStatIdentity: "CaseFold@example.test"},
		{ClientID: "client-b", XrayUserStatIdentity: "casefold@EXAMPLE.test"},
	})
	if err != nil {
		t.Fatalf("cross-inbound case-fold spelling error = %v, want success", err)
	}
	if len(got.JSON) != 2 {
		t.Fatalf("cross-inbound JSON length = %d, want 2", len(got.JSON))
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	return data
}
