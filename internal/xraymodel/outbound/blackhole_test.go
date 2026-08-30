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

func TestBuildBlackholeOutboundIRMapsSupportedResponses(t *testing.T) {
	for _, responseType := range []BlackholeResponseType{BlackholeResponseNone, BlackholeResponseHTTP} {
		t.Run(string(responseType), func(t *testing.T) {
			input := ResolvedOutbound{
				ResolvedOutbound: ir.ResolvedOutbound{
					OutboundConfig: ir.OutboundConfig{
						ID:                   "outbound-1",
						Tag:                  "blackhole-out",
						Protocol:             ir.ProtocolBlackhole,
						SendThrough:          "192.0.2.10",
						DependencyOutboundID: "outbound-parent",
					},
				},
				Blackhole: BlackholeConfig{Response: BlackholeResponse{Type: responseType}},
			}

			got, err := BuildBlackholeOutboundIR(input)
			if err != nil {
				t.Fatalf("BuildBlackholeOutboundIR() error = %v", err)
			}
			if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != ir.ProtocolBlackhole || got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
				t.Fatalf("neutral identity = %#v", got)
			}
			if got.Blackhole == nil || !reflect.DeepEqual(*got.Blackhole, input.Blackhole) {
				t.Fatalf("blackhole = %#v, want %#v", got.Blackhole, input.Blackhole)
			}
		})
	}
}

func TestBuildBlackholeOutboundIRUsesNeutralJSONNamesAndIsDeterministic(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-stable",
				Tag:      "blackhole-stable",
				Protocol: ir.ProtocolBlackhole,
			},
		},
		Blackhole: BlackholeConfig{Response: BlackholeResponse{Type: BlackholeResponseHTTP}},
	}

	first, err := BuildBlackholeOutboundIR(input)
	if err != nil {
		t.Fatalf("first BuildBlackholeOutboundIR() error = %v", err)
	}
	second, err := BuildBlackholeOutboundIR(input)
	if err != nil {
		t.Fatalf("second BuildBlackholeOutboundIR() error = %v", err)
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
	jsonText := string(firstJSON)
	for _, field := range []string{`"blackhole"`, `"response"`, `"type"`} {
		if !strings.Contains(jsonText, field) {
			t.Fatalf("JSON = %s, missing neutral field %s", jsonText, field)
		}
	}
}

func TestBuildBlackholeOutboundIRRejectsEmptyAndUnknownResponses(t *testing.T) {
	for _, responseType := range []BlackholeResponseType{"", "redirect", "HTTP"} {
		t.Run(string(responseType), func(t *testing.T) {
			input := ResolvedOutbound{
				ResolvedOutbound: ir.ResolvedOutbound{
					OutboundConfig: ir.OutboundConfig{
						ID:       "outbound-invalid-response",
						Protocol: ir.ProtocolBlackhole,
					},
				},
				Blackhole: BlackholeConfig{Response: BlackholeResponse{Type: responseType}},
			}

			got, err := BuildBlackholeOutboundIR(input)
			if !reflect.DeepEqual(got, OutboundIR{}) {
				t.Fatalf("output = %#v, want zero OutboundIR", got)
			}
			assertBlackholeError(t, err, input.ID, "blackhole.response.type", responseType)
		})
	}
}

func TestBuildBlackholeOutboundIRRejectsProtocolMismatch(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:       "outbound-invalid-protocol",
				Protocol: ir.ProtocolFreedom,
			},
		},
		Blackhole: BlackholeConfig{Response: BlackholeResponse{Type: BlackholeResponseNone}},
	}

	got, err := BuildBlackholeOutboundIR(input)
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	assertBlackholeError(t, err, input.ID, "protocol", "")
}

func TestBuildBlackholeOutboundIRDoesNotMutateInput(t *testing.T) {
	input := ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-input",
				Tag:                  "blackhole-input",
				Protocol:             ir.ProtocolBlackhole,
				SendThrough:          "198.51.100.4",
				DependencyOutboundID: "parent",
			},
		},
		Blackhole: BlackholeConfig{Response: BlackholeResponse{Type: BlackholeResponseNone}},
	}
	wantInput := input

	if _, err := BuildBlackholeOutboundIR(input); err != nil {
		t.Fatalf("BuildBlackholeOutboundIR() error = %v", err)
	}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input mutated: got=%#v want=%#v", input, wantInput)
	}
}

func assertBlackholeError(t *testing.T, err error, outboundID, path string, responseType BlackholeResponseType) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildBlackholeOutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildBlackholeOutboundIR) = false; err=%v", err)
	}
	code, ok := derr.CodeOf(err)
	if !ok || code != CodeBuildBlackholeOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildBlackholeOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id="+outboundID) || !strings.Contains(err.Error(), "path="+path) {
		t.Fatalf("error = %v, want stable outbound_id and path", err)
	}
	if responseType != "" && !strings.Contains(err.Error(), "response_type="+string(responseType)) {
		t.Fatalf("error = %v, want response type context", err)
	}
}
