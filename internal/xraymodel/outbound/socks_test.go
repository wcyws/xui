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

func TestBuildSocksOutboundIRMapsNoAuthAndAuth(t *testing.T) {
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
			input := newSocksOutbound()
			input.Socks.Username = tc.username
			input.Socks.Password = tc.password
			input.Socks.UserLevel = tc.level

			got, err := BuildSocksOutboundIR(input)
			if err != nil {
				t.Fatalf("BuildSocksOutboundIR() error = %v", err)
			}
			if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != input.Protocol ||
				got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
				t.Fatalf("neutral identity = %#v", got)
			}
			if got.Socks == nil || !reflect.DeepEqual(*got.Socks, input.Socks) {
				t.Fatalf("socks = %#v, want %#v", got.Socks, input.Socks)
			}
		})
	}
}

func TestBuildSocksOutboundIRUsesNeutralJSONNames(t *testing.T) {
	input := newSocksOutbound()

	got, err := BuildSocksOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildSocksOutboundIR() error = %v", err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	jsonText := string(encoded)
	for _, field := range []string{`"socks"`, `"address"`, `"port"`, `"username"`, `"password"`, `"user_level"`} {
		if !strings.Contains(jsonText, field) {
			t.Fatalf("JSON = %s, missing neutral field %s", jsonText, field)
		}
	}
	for _, alias := range []string{`"user"`, `"pass"`, `"level"`, `"udp"`, `"servers"`} {
		if strings.Contains(jsonText, alias) {
			t.Fatalf("JSON = %s, contains rejected Xray alias %s", jsonText, alias)
		}
	}
}

func TestBuildSocksOutboundIRUsesValidatorBeforeProtocolMismatch(t *testing.T) {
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
			input := newSocksOutbound()
			input.Protocol = tc.protocol
			got, err := BuildSocksOutboundIR(input)
			assertSocksBuildError(t, got, err, tc.path, tc.validationCode, input.Socks.Address, input.Socks.Username, input.Socks.Password)
		})
	}
}

func TestBuildSocksOutboundIRAcceptsEndpointAndUserLevelBoundaries(t *testing.T) {
	for _, port := range []int{1, 65535} {
		for _, level := range []uint32{0, ^uint32(0)} {
			t.Run("port_"+strconv.Itoa(port)+"_level_"+strconv.FormatUint(uint64(level), 10), func(t *testing.T) {
				input := newSocksOutbound()
				input.Socks.Username = ""
				input.Socks.Password = ""
				input.Socks.Port = port
				input.Socks.UserLevel = level

				got, err := BuildSocksOutboundIR(input)
				if err != nil {
					t.Fatalf("BuildSocksOutboundIR() error = %v", err)
				}
				if got.Socks == nil || got.Socks.Port != port || got.Socks.UserLevel != level {
					t.Fatalf("socks = %#v, want port=%d level=%d", got.Socks, port, level)
				}
			})
		}
	}
}

func TestBuildSocksOutboundIRRejectsInvalidFieldsWithoutLeakingValues(t *testing.T) {
	tests := []struct {
		name           string
		mutate         func(*ResolvedOutbound)
		path           string
		validationCode string
		forbidden      string
	}{
		{name: "empty address", mutate: func(input *ResolvedOutbound) { input.Socks.Address = "" }, path: "socks.address", validationCode: codeSocksAddressInvalid},
		{name: "leading address whitespace", mutate: func(input *ResolvedOutbound) { input.Socks.Address = " proxy.example" }, path: "socks.address", validationCode: codeSocksAddressInvalid, forbidden: "proxy.example"},
		{name: "trailing address whitespace", mutate: func(input *ResolvedOutbound) { input.Socks.Address = "proxy.example " }, path: "socks.address", validationCode: codeSocksAddressInvalid, forbidden: "proxy.example"},
		{name: "zero port", mutate: func(input *ResolvedOutbound) { input.Socks.Port = 0 }, path: "socks.port", validationCode: codeSocksPortInvalid},
		{name: "negative port", mutate: func(input *ResolvedOutbound) { input.Socks.Port = -1 }, path: "socks.port", validationCode: codeSocksPortInvalid},
		{name: "port too large", mutate: func(input *ResolvedOutbound) { input.Socks.Port = 65536 }, path: "socks.port", validationCode: codeSocksPortInvalid},
		{name: "username without password", mutate: func(input *ResolvedOutbound) { input.Socks.Password = "" }, path: "socks.authentication", validationCode: codeSocksAuthenticationInvalid, forbidden: "proxy-password"},
		{name: "password without username", mutate: func(input *ResolvedOutbound) { input.Socks.Username = "" }, path: "socks.authentication", validationCode: codeSocksAuthenticationInvalid, forbidden: "proxy-user"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newSocksOutbound()
			tc.mutate(&input)
			forbidden := tc.forbidden
			if forbidden == "" {
				forbidden = input.Socks.Address
			}
			got, err := BuildSocksOutboundIR(input)
			assertSocksBuildError(t, got, err, tc.path, tc.validationCode, forbidden)
		})
	}
}

func TestBuildSocksOutboundIRIsDeterministicAndDoesNotMutateInput(t *testing.T) {
	input := newSocksOutbound()
	wantInput := input

	first, firstErr := BuildSocksOutboundIR(input)
	second, secondErr := BuildSocksOutboundIR(input)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("BuildSocksOutboundIR() errors = %v, %v", firstErr, secondErr)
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

func newSocksOutbound() ResolvedOutbound {
	return ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-socks",
				Tag:                  "socks-out",
				Protocol:             ir.ProtocolSocks,
				SendThrough:          "192.0.2.10",
				DependencyOutboundID: "outbound-parent",
			},
		},
		Socks: SocksConfig{
			Address:   "proxy.example",
			Port:      1080,
			Username:  "proxy-user",
			Password:  "proxy-password",
			UserLevel: 1,
		},
	}
}

func assertSocksBuildError(t *testing.T, got OutboundIR, err error, path, validationCode string, forbidden ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildSocksOutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildSocksOutboundIR) = false; err=%v", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != CodeBuildSocksOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildSocksOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id=outbound-socks") ||
		!strings.Contains(err.Error(), "path="+path) ||
		!strings.Contains(err.Error(), "validation_code="+validationCode) {
		t.Fatalf("error = %v, want stable path/code context", err)
	}
	for _, value := range forbidden {
		if strings.TrimSpace(value) != "" && strings.Contains(err.Error(), value) {
			t.Fatalf("error leaks forbidden value %q: %v", value, err)
		}
	}
}
