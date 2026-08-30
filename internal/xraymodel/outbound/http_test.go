package outbound

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestBuildHTTPOutboundIRMapsNoAuthAndAuth(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		level    uint32
	}{
		{name: "no auth", level: 0},
		{name: "username and password", username: "proxy-user", password: "proxy-password", level: 7},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newHTTPOutbound()
			input.HTTP.Username = tc.username
			input.HTTP.Password = tc.password
			input.HTTP.UserLevel = tc.level

			got, err := BuildHTTPOutboundIR(input)
			if err != nil {
				t.Fatalf("BuildHTTPOutboundIR() error = %v", err)
			}
			if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != input.Protocol ||
				got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
				t.Fatalf("neutral identity = %#v", got)
			}
			if got.HTTP == nil || !reflect.DeepEqual(*got.HTTP, input.HTTP) {
				t.Fatalf("http = %#v, want %#v", got.HTTP, input.HTTP)
			}
		})
	}
}

func TestBuildHTTPOutboundIRUsesNeutralJSONNames(t *testing.T) {
	input := newHTTPOutbound()

	got, err := BuildHTTPOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildHTTPOutboundIR() error = %v", err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	jsonText := string(encoded)
	for _, field := range []string{`"http"`, `"address"`, `"port"`, `"username"`, `"password"`, `"user_level"`} {
		if !strings.Contains(jsonText, field) {
			t.Fatalf("JSON = %s, missing neutral field %s", jsonText, field)
		}
	}
	for _, alias := range []string{`"user"`, `"pass"`, `"level"`, `"servers"`, `"headers"`} {
		if strings.Contains(jsonText, alias) {
			t.Fatalf("JSON = %s, contains rejected Xray alias %s", jsonText, alias)
		}
	}
}

func TestBuildHTTPOutboundIRUsesValidatorBeforeProtocolMismatch(t *testing.T) {
	tests := []struct {
		name           string
		protocol       ir.ProtocolKind
		validationCode string
		path           string
	}{
		{name: "validator failure", protocol: ir.ProtocolKind("trojan"), validationCode: CodeUnsupportedProtocol, path: "protocol"},
		{name: "protocol mismatch after valid standalone combination", protocol: ir.ProtocolFreedom, validationCode: "outbound.protocol_mismatch", path: "protocol"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newHTTPOutbound()
			input.Protocol = tc.protocol
			got, err := BuildHTTPOutboundIR(input)
			assertHTTPBuildError(t, got, err, input.ID, tc.path, tc.validationCode, input.HTTP.Address, input.HTTP.Username, input.HTTP.Password)
		})
	}
}

func TestBuildHTTPOutboundIRAcceptsEndpointAndUserLevelBoundaries(t *testing.T) {
	for _, port := range []int{1, 65535} {
		for _, level := range []uint32{0, ^uint32(0)} {
			t.Run("port_"+strconv.Itoa(port)+"_level_"+strconv.FormatUint(uint64(level), 10), func(t *testing.T) {
				input := newHTTPOutbound()
				input.HTTP.Username = ""
				input.HTTP.Password = ""
				input.HTTP.Port = port
				input.HTTP.UserLevel = level

				got, err := BuildHTTPOutboundIR(input)
				if err != nil {
					t.Fatalf("BuildHTTPOutboundIR() error = %v", err)
				}
				if got.HTTP == nil || got.HTTP.Port != port || got.HTTP.UserLevel != level {
					t.Fatalf("http = %#v, want port=%d level=%d", got.HTTP, port, level)
				}
			})
		}
	}
}

func TestBuildHTTPOutboundIRRejectsInvalidFieldsWithoutLeakingValues(t *testing.T) {
	tests := []struct {
		name           string
		mutate         func(*ResolvedOutbound)
		path           string
		validationCode string
		forbidden      string
	}{
		{name: "empty address", mutate: func(input *ResolvedOutbound) { input.HTTP.Address = "" }, path: "http.address", validationCode: codeHTTPAddressInvalid},
		{name: "leading address whitespace", mutate: func(input *ResolvedOutbound) { input.HTTP.Address = " proxy.example" }, path: "http.address", validationCode: codeHTTPAddressInvalid, forbidden: "proxy.example"},
		{name: "trailing address whitespace", mutate: func(input *ResolvedOutbound) { input.HTTP.Address = "proxy.example " }, path: "http.address", validationCode: codeHTTPAddressInvalid, forbidden: "proxy.example"},
		{name: "zero port", mutate: func(input *ResolvedOutbound) { input.HTTP.Port = 0 }, path: "http.port", validationCode: codeHTTPPortInvalid},
		{name: "negative port", mutate: func(input *ResolvedOutbound) { input.HTTP.Port = -1 }, path: "http.port", validationCode: codeHTTPPortInvalid},
		{name: "port too large", mutate: func(input *ResolvedOutbound) { input.HTTP.Port = 65536 }, path: "http.port", validationCode: codeHTTPPortInvalid},
		{name: "username without password", mutate: func(input *ResolvedOutbound) { input.HTTP.Password = "" }, path: "http.authentication", validationCode: codeHTTPAuthenticationInvalid, forbidden: "proxy-password"},
		{name: "password without username", mutate: func(input *ResolvedOutbound) { input.HTTP.Username = "" }, path: "http.authentication", validationCode: codeHTTPAuthenticationInvalid, forbidden: "proxy-user"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newHTTPOutbound()
			tc.mutate(&input)
			forbidden := tc.forbidden
			if forbidden == "" {
				forbidden = input.HTTP.Address
			}
			got, err := BuildHTTPOutboundIR(input)
			assertHTTPBuildError(t, got, err, input.ID, tc.path, tc.validationCode, forbidden)
		})
	}
}

func TestBuildHTTPOutboundIRIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	input := newHTTPOutbound()
	wantInput := input

	first, firstErr := BuildHTTPOutboundIR(input)
	second, secondErr := BuildHTTPOutboundIR(input)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("BuildHTTPOutboundIR() errors = %v, %v", firstErr, secondErr)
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

func newHTTPOutbound() ResolvedOutbound {
	return ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-http",
				Tag:                  "http-out",
				Protocol:             ir.ProtocolHTTP,
				SendThrough:          "192.0.2.10",
				DependencyOutboundID: "outbound-parent",
			},
		},
		HTTP: HTTPConfig{
			Address:   "proxy.example",
			Port:      8080,
			Username:  "proxy-user",
			Password:  "proxy-password",
			UserLevel: 1,
		},
	}
}

func assertHTTPBuildError(t *testing.T, got OutboundIR, err error, outboundID, path, validationCode string, forbidden ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildHTTPOutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildHTTPOutboundIR) = false; err=%v", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != CodeBuildHTTPOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildHTTPOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id="+outboundID) ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+validationCode) {
		t.Fatalf("error = %v, want stable id/path/code context", err)
	}
	for _, value := range forbidden {
		if strings.TrimSpace(value) != "" && strings.Contains(err.Error(), value) {
			t.Fatalf("error leaks forbidden value %q: %v", value, err)
		}
	}
}
