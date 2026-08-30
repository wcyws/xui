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

func TestBuildHysteria2InboundIRMapsTypedFieldsAndClients(t *testing.T) {
	inbound := newHysteria2Inbound(
		transport.Config{
			Kind:     transport.KindHysteria,
			Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
		},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"version":2}`),
	)
	inbound.ClientRefs = []ir.ClientRef{
		{ClientID: "client-one", Email: "one@example.test"},
		{ClientID: "client-two", Email: "two@example.test"},
	}
	clients := []ir.GlobalClient{
		{ID: "client-two", Name: "name-must-not-be-used", Identity: json.RawMessage(`{"hy2_auth":"auth-two"}`)},
		{ID: "client-one", Identity: json.RawMessage(`{"hy2_auth":"auth-one"}`)},
	}

	got, err := BuildHysteria2InboundIR(inbound, clients)
	if err != nil {
		t.Fatalf("BuildHysteria2InboundIR() error = %v", err)
	}
	if got.ID != "inbound-1" || got.Tag != "hysteria2-in" || got.Listen != "127.0.0.1" || got.Port != 8443 {
		t.Fatalf("inbound identity = %#v", got)
	}
	if got.Protocol != ir.ProtocolHysteria2 || got.DefaultOutboundID != "outbound-1" || got.ResolvedOutboundID != "outbound-1" {
		t.Fatalf("inbound references = %#v", got)
	}
	if got.TrafficPolicyRef != "policy-1" || got.Hysteria2Version != 2 {
		t.Fatalf("inbound policy/version = %q/%d", got.TrafficPolicyRef, got.Hysteria2Version)
	}
	if got.Transport.Kind != transport.KindHysteria || got.Transport.Hysteria == nil {
		t.Fatalf("Transport = %#v, want typed hysteria config", got.Transport)
	}
	if got.Security.Kind != security.KindTLS || got.Security.TLS == nil {
		t.Fatalf("Security = %#v, want typed tls config", got.Security)
	}
	if got.Decryption != "" || len(got.Clients) != 2 {
		t.Fatalf("decryption/clients = %q/%#v", got.Decryption, got.Clients)
	}
	if got.Clients[0] != (ClientIR{ID: "client-two", Email: "two@example.test", Hysteria2Auth: "auth-two"}) {
		t.Fatalf("first client = %#v", got.Clients[0])
	}
	if got.Clients[1] != (ClientIR{ID: "client-one", Email: "one@example.test", Hysteria2Auth: "auth-one"}) {
		t.Fatalf("second client = %#v", got.Clients[1])
	}
}

func TestBuildHysteria2InboundIRStopsOnValidatorFailure(t *testing.T) {
	inbound := newHysteria2Inbound(
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"version":2}`),
	)
	clients := []ir.GlobalClient{{
		ID:       "client-1",
		Identity: json.RawMessage(`{"hy2_auth":"validator-secret"}`),
	}}

	got, err := BuildHysteria2InboundIR(inbound, clients)
	assertHysteria2BuildError(t, got, err, "transport.kind", "validator-secret")
}

func TestBuildHysteria2InboundIRRejectsLegalNonHysteria2(t *testing.T) {
	inbound := newHysteria2Inbound(
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"version":2}`),
	)
	inbound.Protocol = ir.ProtocolVLESS

	got, err := BuildHysteria2InboundIR(inbound, []ir.GlobalClient{{
		ID:       "client-1",
		Identity: json.RawMessage(`{"hy2_auth":"non-hysteria-secret"}`),
	}})
	assertHysteria2BuildError(t, got, err, "protocol", "non-hysteria-secret")
}

func TestBuildHysteria2InboundIRRejectsMalformedProtocolPayloads(t *testing.T) {
	tests := []struct {
		name    string
		payload json.RawMessage
		secret  string
	}{
		{name: "empty", payload: nil, secret: "empty-payload-secret"},
		{name: "array", payload: json.RawMessage(`[]`), secret: "array-payload-secret"},
		{name: "missing version", payload: json.RawMessage(`{}`), secret: "missing-version-secret"},
		{name: "wrong version", payload: json.RawMessage(`{"version":1}`), secret: "wrong-version-secret"},
		{name: "unknown field", payload: json.RawMessage(`{"version":2,"secret":"payload-secret"}`), secret: "payload-secret"},
		{name: "fractional version", payload: json.RawMessage(`{"version":2.0}`), secret: "fractional-version-secret"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inbound := newHysteria2Inbound(
				transport.Config{Kind: transport.KindHysteria},
				security.SecurityConfig{Kind: security.KindTLS},
				tc.payload,
			)
			got, err := BuildHysteria2InboundIR(inbound, []ir.GlobalClient{{
				ID:       "client-1",
				Identity: json.RawMessage(`{"hy2_auth":"valid-auth"}`),
			}})
			assertHysteria2BuildError(t, got, err, "protocol_config", tc.secret)
		})
	}
}

func TestBuildHysteria2InboundIRRejectsInvalidAuthIdentities(t *testing.T) {
	tests := []struct {
		name     string
		identity json.RawMessage
		forbid   string
	}{
		{name: "empty object", identity: json.RawMessage(`{}`)},
		{name: "unknown field", identity: json.RawMessage(`{"auth":"final-alias-secret"}`), forbid: "final-alias-secret"},
		{name: "extra field", identity: json.RawMessage(`{"hy2_auth":"auth-secret","email":"email-secret"}`), forbid: "email-secret"},
		{name: "empty auth", identity: json.RawMessage(`{"hy2_auth":""}`)},
		{name: "padded auth", identity: json.RawMessage(`{"hy2_auth":" auth-secret "}`), forbid: "auth-secret"},
		{name: "whitespace auth", identity: json.RawMessage(`{"hy2_auth":"  \t  "}`)},
		{name: "non-string auth", identity: json.RawMessage(`{"hy2_auth":123}`)},
		{name: "malformed json", identity: json.RawMessage(`{"hy2_auth":"auth-secret"`), forbid: "auth-secret"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inbound := newHysteria2Inbound(
				transport.Config{Kind: transport.KindHysteria},
				security.SecurityConfig{Kind: security.KindTLS},
				json.RawMessage(`{"version":2}`),
			)
			got, err := BuildHysteria2InboundIR(inbound, []ir.GlobalClient{{ID: "client-1", Identity: tc.identity}})
			assertHysteria2BuildError(t, got, err, "clients[0].identity.hy2_auth", tc.forbid)
			if err != nil && !strings.Contains(err.Error(), "client_id=client-1") {
				t.Fatalf("error = %v, want stable client_id", err)
			}
		})
	}
}

func TestBuildHysteria2InboundIRRejectsEmptyClientID(t *testing.T) {
	inbound := newHysteria2Inbound(
		transport.Config{Kind: transport.KindHysteria},
		security.SecurityConfig{Kind: security.KindTLS},
		json.RawMessage(`{"version":2}`),
	)

	got, err := BuildHysteria2InboundIR(inbound, []ir.GlobalClient{{
		Identity: json.RawMessage(`{"hy2_auth":"empty-id-secret"}`),
	}})
	assertHysteria2BuildError(t, got, err, "clients[0].id", "empty-id-secret")
}

func TestBuildHysteria2InboundIRIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	inbound := newHysteria2Inbound(
		transport.Config{
			Kind:     transport.KindHysteria,
			Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
		},
		security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{}},
		json.RawMessage(`{"version":2}`),
	)
	inbound.ClientRefs = []ir.ClientRef{{ClientID: "client-1", Email: "one@example.test"}}
	clients := []ir.GlobalClient{{ID: "client-1", Identity: json.RawMessage(`{"hy2_auth":"auth-one"}`)}}
	wantInbound := inbound
	wantClients := append([]ir.GlobalClient(nil), clients...)

	first, err := BuildHysteria2InboundIR(inbound, clients)
	if err != nil {
		t.Fatalf("first BuildHysteria2InboundIR() error = %v", err)
	}
	second, err := BuildHysteria2InboundIR(inbound, clients)
	if err != nil {
		t.Fatalf("second BuildHysteria2InboundIR() error = %v", err)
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

func newHysteria2Inbound(transportConfig transport.Config, securityConfig security.SecurityConfig, protocolConfig json.RawMessage) ResolvedInbound {
	return ResolvedInbound{
		ResolvedInbound: ir.ResolvedInbound{
			InboundConfig: ir.InboundConfig{
				ID:                "inbound-1",
				Tag:               "hysteria2-in",
				Protocol:          ir.ProtocolHysteria2,
				Listen:            "127.0.0.1",
				Port:              8443,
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

func assertHysteria2BuildError(t *testing.T, got InboundIR, err error, path, forbidden string) {
	t.Helper()
	if !reflect.DeepEqual(got, InboundIR{}) {
		t.Fatalf("output = %#v, want zero InboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildHysteria2InboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildHysteria2InboundIR) = false; err=%v", err)
	}
	code, ok := derr.CodeOf(err)
	if !ok || code != CodeBuildHysteria2Inbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildHysteria2Inbound)
	}
	if !strings.Contains(err.Error(), "inbound_id=inbound-1") || !strings.Contains(err.Error(), "path="+path) {
		t.Fatalf("error = %v, want stable inbound_id and path", err)
	}
	if forbidden != "" && strings.Contains(err.Error(), forbidden) {
		t.Fatalf("error leaks forbidden credential/payload value %q: %v", forbidden, err)
	}
}
