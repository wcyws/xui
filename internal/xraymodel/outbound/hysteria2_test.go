package outbound

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestBuildHysteria2OutboundIRMapsTypedClientAndSeams(t *testing.T) {
	input := newHysteria2Outbound()

	got, err := BuildHysteria2OutboundIR(input)
	if err != nil {
		t.Fatalf("BuildHysteria2OutboundIR() error = %v", err)
	}
	if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != input.Protocol ||
		got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
		t.Fatalf("neutral identity = %#v", got)
	}
	if got.Hysteria2 == nil || !reflect.DeepEqual(*got.Hysteria2, input.Hysteria2) {
		t.Fatalf("hysteria2 = %#v, want %#v", got.Hysteria2, input.Hysteria2)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	jsonText := string(encoded)
	for _, field := range []string{`"hysteria2"`, `"version"`, `"address"`, `"port"`, `"transport"`, `"security"`, `"final_mask"`} {
		if !strings.Contains(jsonText, field) {
			t.Fatalf("JSON = %s, missing neutral field %s", jsonText, field)
		}
	}
}

func TestBuildHysteria2OutboundIRStopsOnValidatorFailure(t *testing.T) {
	input := newHysteria2Outbound()
	input.Hysteria2.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}

	got, err := BuildHysteria2OutboundIR(input)
	assertHysteria2BuildError(t, got, err, "transport.kind", CodeUnsupportedTransport, input.Hysteria2.Address)
}

func TestBuildHysteria2OutboundIRRejectsProtocolMismatch(t *testing.T) {
	input := newHysteria2Outbound()
	input.Protocol = ir.ProtocolFreedom
	input.Hysteria2.Transport = transport.Config{}
	input.Hysteria2.Security = security.SecurityConfig{Kind: security.KindNone}
	input.Hysteria2.FinalMask = advanced.FinalMaskConfig{}

	got, err := BuildHysteria2OutboundIR(input)
	assertHysteria2BuildError(t, got, err, "protocol", "outbound.protocol_mismatch", input.Hysteria2.Address)
}

func TestBuildHysteria2OutboundIRRejectsInvalidVersion(t *testing.T) {
	input := newHysteria2Outbound()
	input.Hysteria2.Version = 1

	got, err := BuildHysteria2OutboundIR(input)
	assertHysteria2BuildError(t, got, err, "hysteria2.version", codeHysteria2VersionInvalid, input.Hysteria2.Address)
}

func TestBuildHysteria2OutboundIRAcceptsEndpointPortBoundaries(t *testing.T) {
	for _, port := range []int{1, 65535} {
		t.Run("port_"+strconv.Itoa(port), func(t *testing.T) {
			input := newHysteria2Outbound()
			input.Hysteria2.Port = port

			got, err := BuildHysteria2OutboundIR(input)
			if err != nil {
				t.Fatalf("BuildHysteria2OutboundIR() error = %v", err)
			}
			if got.Hysteria2 == nil || got.Hysteria2.Port != port {
				t.Fatalf("hysteria2 = %#v, want port %d", got.Hysteria2, port)
			}
		})
	}
}

func TestBuildHysteria2OutboundIRRejectsInvalidEndpoints(t *testing.T) {
	tests := []struct {
		name           string
		address        string
		port           int
		path           string
		validationCode string
	}{
		{name: "empty address", address: "", port: 443, path: "hysteria2.address", validationCode: codeHysteria2AddressInvalid},
		{name: "leading whitespace", address: " example.com", port: 443, path: "hysteria2.address", validationCode: codeHysteria2AddressInvalid},
		{name: "trailing whitespace", address: "example.com ", port: 443, path: "hysteria2.address", validationCode: codeHysteria2AddressInvalid},
		{name: "zero port", address: "example.com", port: 0, path: "hysteria2.port", validationCode: codeHysteria2PortInvalid},
		{name: "negative port", address: "example.com", port: -1, path: "hysteria2.port", validationCode: codeHysteria2PortInvalid},
		{name: "port too large", address: "example.com", port: 65536, path: "hysteria2.port", validationCode: codeHysteria2PortInvalid},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newHysteria2Outbound()
			input.Hysteria2.Address = tc.address
			input.Hysteria2.Port = tc.port

			got, err := BuildHysteria2OutboundIR(input)
			assertHysteria2BuildError(t, got, err, tc.path, tc.validationCode, tc.address)
		})
	}
}

func TestBuildHysteria2OutboundIRIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	input := newHysteria2Outbound()
	wantInput := input

	first, firstErr := BuildHysteria2OutboundIR(input)
	second, secondErr := BuildHysteria2OutboundIR(input)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("BuildHysteria2OutboundIR() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated result differs: first=%#v second=%#v", first, second)
	}
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("second json.Marshal() error = %v", err)
	}
	if !reflect.DeepEqual(firstJSON, secondJSON) {
		t.Fatalf("JSON is not deterministic: first=%s second=%s", firstJSON, secondJSON)
	}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input mutated: got=%#v want=%#v", input, wantInput)
	}
}

func newHysteria2Outbound() ResolvedOutbound {
	return ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-hysteria2",
				Tag:                  "hysteria2-out",
				Protocol:             ir.ProtocolHysteria2,
				SendThrough:          "192.0.2.10",
				DependencyOutboundID: "outbound-parent",
			},
		},
		Hysteria2: Hysteria2Config{
			Version: 2,
			Address: "example.com",
			Port:    443,
			Transport: transport.Config{
				Kind:     transport.KindHysteria,
				Hysteria: &transport.HysteriaSettings{Version: 2, UDPIdleTimeout: 60},
			},
			Security: security.SecurityConfig{
				Kind: security.KindTLS,
				TLS:  &security.TLSSettings{},
			},
			FinalMask: advanced.FinalMaskConfig{
				TCP:        []advanced.TCPMask{{Type: "header-custom"}},
				UDP:        []advanced.UDPMask{{Type: "salamander"}},
				QuicParams: &advanced.QuicParamsConfig{},
			},
		},
	}
}

func assertHysteria2BuildError(t *testing.T, got OutboundIR, err error, path, validationCode, forbidden string) {
	t.Helper()
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildHysteria2OutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildHysteria2OutboundIR) = false; err=%v", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != CodeBuildHysteria2Outbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildHysteria2Outbound)
	}
	if !strings.Contains(err.Error(), "outbound_id=outbound-hysteria2") ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+validationCode) {
		t.Fatalf("error = %v, want stable path/code context", err)
	}
	if forbidden != "" && strings.Contains(err.Error(), forbidden) {
		t.Fatalf("error leaks endpoint value %q: %v", forbidden, err)
	}
}
