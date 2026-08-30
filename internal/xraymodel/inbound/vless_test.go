package inbound

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	vlessUUIDOne = "11111111-1111-4111-8111-111111111111"
	vlessUUIDTwo = "22222222-2222-4222-8222-222222222222"
)

func TestBuildVLESSInboundIRMapsTypedFieldsAndClients(t *testing.T) {
	inbound := newVLESSInbound(
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{}},
		json.RawMessage(`{"decryption":"none","flow":"xtls-rprx-vision"}`),
	)
	clients := []ir.GlobalClient{
		{ID: "client-two", Name: "name-must-not-be-used", Identity: json.RawMessage(`{"uuid":"` + vlessUUIDTwo + `"}`)},
		{ID: "client-one", Identity: json.RawMessage(`{"uuid":"` + vlessUUIDOne + `"}`)},
	}
	inbound.ClientRefs = []ir.ClientRef{
		{ClientID: "client-one", Email: "one@example.test"},
		{ClientID: "client-two", Email: "two@example.test"},
	}

	got, err := BuildVLESSInboundIR(inbound, clients)
	if err != nil {
		t.Fatalf("BuildVLESSInboundIR() error = %v", err)
	}
	if got.ID != "inbound-1" || got.Tag != "vless-in" || got.Listen != "127.0.0.1" || got.Port != 443 {
		t.Fatalf("inbound identity = %#v", got)
	}
	if got.Protocol != ir.ProtocolVLESS || got.DefaultOutboundID != "outbound-1" || got.ResolvedOutboundID != "outbound-1" {
		t.Fatalf("inbound references = %#v", got)
	}
	if got.TrafficPolicyRef != "policy-1" {
		t.Fatalf("TrafficPolicyRef = %q, want policy-1", got.TrafficPolicyRef)
	}
	if got.Transport.Kind != transport.KindRaw || got.Transport.Raw == nil {
		t.Fatalf("Transport = %#v, want typed raw config", got.Transport)
	}
	if got.Security.Kind != security.KindReality || got.Security.Reality == nil {
		t.Fatalf("Security = %#v, want typed reality config", got.Security)
	}
	if got.Decryption != "none" || len(got.Clients) != 2 {
		t.Fatalf("decryption/clients = %q/%#v", got.Decryption, got.Clients)
	}
	if got.Clients[0] != (ClientIR{ID: "client-two", UUID: vlessUUIDTwo, Email: "two@example.test", Flow: "xtls-rprx-vision"}) {
		t.Fatalf("first client = %#v", got.Clients[0])
	}
	if got.Clients[1] != (ClientIR{ID: "client-one", UUID: vlessUUIDOne, Email: "one@example.test", Flow: "xtls-rprx-vision"}) {
		t.Fatalf("second client = %#v", got.Clients[1])
	}
}

func TestBuildVLESSInboundIRAcceptsAnotherLegalCombination(t *testing.T) {
	inbound := newVLESSInbound(
		transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "auto"}},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"flow":""}`),
	)

	got, err := BuildVLESSInboundIR(inbound, nil)
	if err != nil {
		t.Fatalf("BuildVLESSInboundIR() error = %v", err)
	}
	if got.Transport.Kind != transport.KindXHTTP || got.Security.Kind != security.KindTLS {
		t.Fatalf("typed combination = %#v/%#v", got.Transport, got.Security)
	}
	if got.Clients == nil || len(got.Clients) != 0 {
		t.Fatalf("Clients = %#v, want non-nil empty slice", got.Clients)
	}
}

func TestBuildVLESSInboundIRStopsOnValidatorFailure(t *testing.T) {
	tests := []struct {
		name      string
		protocol  ir.ProtocolKind
		transport transport.Config
		security  security.SecurityConfig
		path      string
	}{
		{
			name:      "websocket reality",
			protocol:  ir.ProtocolVLESS,
			transport: transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{}},
			security:  security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{}},
			path:      "transport.kind",
		},
		{
			name:      "non vless",
			protocol:  ir.ProtocolHysteria2,
			transport: transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60}},
			security:  security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
			path:      "protocol",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inbound := newVLESSInbound(tc.transport, tc.security, json.RawMessage(`[]`))
			inbound.Protocol = tc.protocol
			got, err := BuildVLESSInboundIR(inbound, []ir.GlobalClient{{
				ID:       "client-1",
				Identity: json.RawMessage(`{"uuid":"not-a-uuid-secret"}`),
			}})
			assertBuildError(t, got, err, tc.path, "not-a-uuid-secret")
		})
	}
}

func TestBuildVLESSInboundIRRejectsInvalidPayloadsWithZeroOutput(t *testing.T) {
	tests := []struct {
		name      string
		identity  json.RawMessage
		payload   json.RawMessage
		path      string
		forbidden string
	}{
		{
			name:      "missing uuid",
			identity:  json.RawMessage(`{"name":"alice"}`),
			payload:   json.RawMessage(`{"decryption":"none"}`),
			path:      "clients[0].identity.uuid",
			forbidden: "alice",
		},
		{
			name:      "invalid uuid",
			identity:  json.RawMessage(`{"uuid":"vless-secret-not-a-uuid"}`),
			payload:   json.RawMessage(`{"decryption":"none"}`),
			path:      "clients[0].identity.uuid",
			forbidden: "vless-secret-not-a-uuid",
		},
		{
			name:      "malformed identity shape",
			identity:  json.RawMessage(`{"uuid":"` + vlessUUIDOne + `","email":"secret@example.test"}`),
			payload:   json.RawMessage(`{"decryption":"none"}`),
			path:      "clients[0].identity.uuid",
			forbidden: "secret@example.test",
		},
		{
			name:      "malformed protocol payload",
			identity:  json.RawMessage(`{"uuid":"` + vlessUUIDOne + `"}`),
			payload:   json.RawMessage(`{"clients":[{"email":"secret@example.test"}]}`),
			path:      "protocol_config",
			forbidden: "secret@example.test",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inbound := newVLESSInbound(
				transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
				security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
				tc.payload,
			)
			got, err := BuildVLESSInboundIR(inbound, []ir.GlobalClient{{ID: "client-1", Identity: tc.identity}})
			assertBuildError(t, got, err, tc.path, tc.forbidden)
			if tc.path == "clients[0].identity.uuid" && !strings.Contains(err.Error(), "client_id=client-1") {
				t.Fatalf("error = %v, want stable client_id", err)
			}
		})
	}
}

func TestBuildVLESSInboundIRIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	inbound := newVLESSInbound(
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		security.SecurityConfig{Kind: security.KindReality, Reality: &security.RealitySettings{}},
		json.RawMessage(`{"decryption":"none","flow":"xtls-rprx-vision"}`),
	)
	inbound.ClientRefs = []ir.ClientRef{{ClientID: "client-1", Email: "one@example.test"}}
	clients := []ir.GlobalClient{{ID: "client-1", Identity: json.RawMessage(`{"uuid":"` + vlessUUIDOne + `"}`)}}
	wantInbound := inbound
	wantClients := append([]ir.GlobalClient(nil), clients...)

	first, err := BuildVLESSInboundIR(inbound, clients)
	if err != nil {
		t.Fatalf("first BuildVLESSInboundIR() error = %v", err)
	}
	second, err := BuildVLESSInboundIR(inbound, clients)
	if err != nil {
		t.Fatalf("second BuildVLESSInboundIR() error = %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated result differs: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(inbound, wantInbound) {
		t.Fatalf("inbound mutated: got=%#v want=%#v", inbound, wantInbound)
	}
	if !reflect.DeepEqual(clients, wantClients) {
		t.Fatalf("clients mutated: got=%#v want=%#v", clients, wantClients)
	}
}

func newVLESSInbound(transportConfig transport.Config, securityConfig security.SecurityConfig, protocolConfig json.RawMessage) ResolvedInbound {
	return ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:                "inbound-1",
				Tag:               "vless-in",
				Protocol:          ir.ProtocolVLESS,
				Listen:            "127.0.0.1",
				Port:              443,
				DefaultOutboundID: "outbound-1",
				TrafficPolicyRef:  "policy-1",
				ProtocolConfig:    protocolConfig,
			},
			ResolvedOutboundID: "outbound-1",
		},
		Transport: transportConfig,
		Security:  securityConfig,
	}
}

func assertBuildError(t *testing.T, got InboundIR, err error, path, forbidden string) {
	t.Helper()
	if !reflect.DeepEqual(got, InboundIR{}) {
		t.Fatalf("output = %#v, want zero InboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildVLESSInboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildVLESSInboundIR) = false; err=%v", err)
	}
	code, ok := derr.CodeOf(err)
	if !ok || code != CodeBuildVLESSInbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildVLESSInbound)
	}
	if !strings.Contains(err.Error(), "inbound_id=inbound-1") || !strings.Contains(err.Error(), "path="+path) {
		t.Fatalf("error = %v, want stable inbound_id and path", err)
	}
	if forbidden != "" && strings.Contains(err.Error(), forbidden) {
		t.Fatalf("error leaks forbidden credential/payload value %q: %v", forbidden, err)
	}
}
