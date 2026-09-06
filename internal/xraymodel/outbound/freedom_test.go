package outbound

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestBuildFreedomOutboundIRMapsMinimalFreedom(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-1",
				Tag:                  "freedom-out",
				Protocol:             ir.ProtocolFreedom,
				SendThrough:          "192.0.2.10",
				DependencyOutboundID: "outbound-parent",
			},
		},
		Freedom: FreedomConfig{
			DomainStrategy: "AsIs",
			Redirect:       "127.0.0.1:3366",
			UserLevel:      1,
		},
	}

	got, err := BuildFreedomOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildFreedomOutboundIR() error = %v", err)
	}
	if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != ir.ProtocolFreedom || got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
		t.Fatalf("neutral identity = %#v", got)
	}
	if !reflect.DeepEqual(got.Freedom, input.Freedom) {
		t.Fatalf("freedom = %#v, want %#v", got.Freedom, input.Freedom)
	}
}

func TestBuildFreedomOutboundIRMapsFullFreedomSurfaceAndUsesNeutralJSONNames(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-full",
				Tag:      "freedom-full",
				Protocol: ir.ProtocolFreedom,
			},
		},
		Freedom: FreedomConfig{
			DomainStrategy: "UseIPv4",
			Redirect:       "[2001:db8::1]:443",
			UserLevel:      7,
			Fragment: &FreedomFragment{
				Packets:  "tlshello",
				Length:   &FreedomRange{From: 1, To: 2},
				Interval: &FreedomRange{From: 3, To: 4},
				MaxSplit: &FreedomRange{From: 5, To: 6},
			},
			Noises: []FreedomNoise{
				{Type: "str", Packet: "hello", Delay: &FreedomRange{From: 7, To: 8}, ApplyTo: "ipv4"},
				{Type: "hex", Packet: "ff00", ApplyTo: "ipv6"},
			},
			ProxyProtocol: 2,
			FinalRules: []FreedomFinalRule{
				{
					Action:     "block",
					Network:    []string{"tcp", "udp"},
					Port:       []FreedomPortRange{{From: 53, To: 53}, {From: 443, To: 443}},
					IP:         []string{"10.0.0.0/8", "2001:db8::/32"},
					BlockDelay: &FreedomRange{From: 30, To: 60},
				},
				{Action: "allow", Network: []string{"udp"}},
			},
		},
	}

	got, err := BuildFreedomOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildFreedomOutboundIR() error = %v", err)
	}
	if !reflect.DeepEqual(got.Freedom, input.Freedom) {
		t.Fatalf("full freedom = %#v, want %#v", got.Freedom, input.Freedom)
	}

	first, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	second, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("second json.Marshal() error = %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("JSON is not deterministic: first=%s second=%s", first, second)
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(first, &document); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	freedomJSON := string(document["freedom"])
	for _, field := range []string{"domain_strategy", "proxy_protocol", "apply_to", "max_split", "block_delay", "final_rules"} {
		if !strings.Contains(freedomJSON, `"`+field+`"`) {
			t.Fatalf("freedom JSON = %s, missing neutral field %q", freedomJSON, field)
		}
	}
	for _, alias := range []string{"domainStrategy", "proxyProtocol", "maxSplit", "blockDelay", "targetStrategy", "ipsBlocked"} {
		if strings.Contains(freedomJSON, `"`+alias+`"`) {
			t.Fatalf("freedom JSON = %s, contains forbidden Xray alias %q", freedomJSON, alias)
		}
	}
}

func TestBuildFreedomOutboundIRIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-stable",
				Tag:      "freedom-stable",
				Protocol: ir.ProtocolFreedom,
			},
		},
		Freedom: FreedomConfig{
			Noises: []FreedomNoise{{Type: "str", Packet: "payload", ApplyTo: "ip"}},
			FinalRules: []FreedomFinalRule{{
				Action:  "allow",
				Network: []string{"tcp"},
			}},
		},
	}
	wantInput := input

	first, err := BuildFreedomOutboundIR(input)
	if err != nil {
		t.Fatalf("first BuildFreedomOutboundIR() error = %v", err)
	}
	second, err := BuildFreedomOutboundIR(input)
	if err != nil {
		t.Fatalf("second BuildFreedomOutboundIR() error = %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated result differs: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input mutated: got=%#v want=%#v", input, wantInput)
	}
}

func TestBuildFreedomOutboundIRRejectsNonFreedomProtocolWithZeroOutput(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-invalid",
				Protocol: ir.ProtocolVLESS,
			},
		},
	}

	got, err := BuildFreedomOutboundIR(input)
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildFreedomOutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildFreedomOutboundIR) = false; err=%v", err)
	}
	code, ok := derr.CodeOf(err)
	if !ok || code != CodeBuildFreedomOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildFreedomOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id=outbound-invalid") || !strings.Contains(err.Error(), "path=protocol") {
		t.Fatalf("error = %v, want stable outbound_id and path", err)
	}
}
