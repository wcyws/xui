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

func TestBuildWireGuardOutboundIRMapsCompleteNeutralSurface(t *testing.T) {
	input := newWireGuardOutbound()

	got, err := BuildWireGuardOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildWireGuardOutboundIR() error = %v", err)
	}
	if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != input.Protocol ||
		got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
		t.Fatalf("neutral identity = %#v", got)
	}
	if got.WireGuard == nil || !reflect.DeepEqual(*got.WireGuard, input.WireGuard) {
		t.Fatalf("wireguard = %#v, want %#v", got.WireGuard, input.WireGuard)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	jsonText := string(encoded)
	for _, field := range []string{
		`"wireguard"`, `"private_key"`, `"addresses"`, `"peers"`, `"endpoint"`,
		`"public_key"`, `"pre_shared_key"`, `"reserved"`, `"interface"`, `"mtu"`, `"workers"`,
	} {
		if !strings.Contains(jsonText, field) {
			t.Fatalf("JSON = %s, missing neutral field %s", jsonText, field)
		}
	}
	for _, alias := range []string{`"secretKey"`, `"address"`, `"noKernelTun"`, `"num_workers"`} {
		if strings.Contains(jsonText, alias) {
			t.Fatalf("JSON = %s, contains rejected Xray alias %s", jsonText, alias)
		}
	}
}

func TestBuildWireGuardOutboundIRUsesValidatorBeforeProtocolMismatch(t *testing.T) {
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
			input := newWireGuardOutbound()
			input.Protocol = tc.protocol
			got, err := BuildWireGuardOutboundIR(input)
			assertWireGuardBuildError(t, got, err, tc.path, tc.validationCode, input.WireGuard.PrivateKey, input.WireGuard.Addresses[0], input.WireGuard.Peers[0].Endpoint, input.WireGuard.Peers[0].PublicKey)
		})
	}
}

func TestBuildWireGuardOutboundIRRejectsInvalidFieldsWithoutLeakingValues(t *testing.T) {
	tests := []struct {
		name           string
		mutate         func(*ResolvedOutbound)
		path           string
		validationCode string
		forbidden      string
	}{
		{name: "empty private key", mutate: func(input *ResolvedOutbound) { input.WireGuard.PrivateKey = "" }, path: "wireguard.private_key", validationCode: codeWireGuardPrivateKeyInvalid},
		{name: "blank private key", mutate: func(input *ResolvedOutbound) { input.WireGuard.PrivateKey = "   " }, path: "wireguard.private_key", validationCode: codeWireGuardPrivateKeyInvalid},
		{name: "empty addresses", mutate: func(input *ResolvedOutbound) { input.WireGuard.Addresses = nil }, path: "wireguard.addresses", validationCode: codeWireGuardAddressesInvalid},
		{name: "blank address", mutate: func(input *ResolvedOutbound) { input.WireGuard.Addresses[0] = " " }, path: "wireguard.addresses[0]", validationCode: codeWireGuardAddressesInvalid},
		{name: "address edge whitespace", mutate: func(input *ResolvedOutbound) { input.WireGuard.Addresses[0] = " 10.0.0.2/32" }, path: "wireguard.addresses[0]", validationCode: codeWireGuardAddressesInvalid, forbidden: "10.0.0.2/32"},
		{name: "empty peers", mutate: func(input *ResolvedOutbound) { input.WireGuard.Peers = nil }, path: "wireguard.peers", validationCode: codeWireGuardPeersInvalid},
		{name: "empty endpoint", mutate: func(input *ResolvedOutbound) { input.WireGuard.Peers[0].Endpoint = "" }, path: "wireguard.peers[0].endpoint", validationCode: codeWireGuardEndpointInvalid},
		{name: "endpoint edge whitespace", mutate: func(input *ResolvedOutbound) { input.WireGuard.Peers[0].Endpoint = " peer.example:51820" }, path: "wireguard.peers[0].endpoint", validationCode: codeWireGuardEndpointInvalid, forbidden: "peer.example:51820"},
		{name: "empty public key", mutate: func(input *ResolvedOutbound) { input.WireGuard.Peers[0].PublicKey = "" }, path: "wireguard.peers[0].public_key", validationCode: codeWireGuardPublicKeyInvalid},
		{name: "public key edge whitespace", mutate: func(input *ResolvedOutbound) { input.WireGuard.Peers[0].PublicKey = "peer-public " }, path: "wireguard.peers[0].public_key", validationCode: codeWireGuardPublicKeyInvalid, forbidden: "peer-public"},
		{name: "blank pre-shared key", mutate: func(input *ResolvedOutbound) { input.WireGuard.Peers[0].PreSharedKey = "\t" }, path: "wireguard.peers[0].pre_shared_key", validationCode: codeWireGuardPreSharedKeyInvalid, forbidden: "peer-preshared"},
		{name: "reserved length", mutate: func(input *ResolvedOutbound) { input.WireGuard.Reserved = []byte{1, 2} }, path: "wireguard.reserved", validationCode: codeWireGuardReservedInvalid},
		{name: "negative mtu", mutate: func(input *ResolvedOutbound) { input.WireGuard.MTU = -1 }, path: "wireguard.mtu", validationCode: codeWireGuardMTUInvalid},
		{name: "negative workers", mutate: func(input *ResolvedOutbound) { input.WireGuard.Workers = -1 }, path: "wireguard.workers", validationCode: codeWireGuardWorkersInvalid},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newWireGuardOutbound()
			tc.mutate(&input)
			got, err := BuildWireGuardOutboundIR(input)
			forbidden := tc.forbidden
			if forbidden == "" {
				forbidden = input.WireGuard.PrivateKey
			}
			assertWireGuardBuildError(t, got, err, tc.path, tc.validationCode, forbidden)
		})
	}
}

func TestBuildWireGuardOutboundIRIsDeterministicAndDoesNotAliasInput(t *testing.T) {
	input := newWireGuardOutbound()
	wantInput := input

	first, firstErr := BuildWireGuardOutboundIR(input)
	second, secondErr := BuildWireGuardOutboundIR(input)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("BuildWireGuardOutboundIR() errors = %v, %v", firstErr, secondErr)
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

	first.WireGuard.Addresses[0] = "changed-address"
	first.WireGuard.Peers[0].Endpoint = "changed-endpoint"
	first.WireGuard.Reserved[0] = 9
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("input changed through output aliases: got=%#v want=%#v", input, wantInput)
	}
}

func TestBuildWireGuardOutboundIRPreservesNilAndEmptyReservedSemantics(t *testing.T) {
	for _, reserved := range [][]byte{nil, {}} {
		input := newWireGuardOutbound()
		input.WireGuard.Reserved = reserved

		got, err := BuildWireGuardOutboundIR(input)
		if err != nil {
			t.Fatalf("BuildWireGuardOutboundIR() error = %v", err)
		}
		if (got.WireGuard.Reserved == nil) != (reserved == nil) {
			t.Fatalf("reserved nilness = %v, want %v", got.WireGuard.Reserved == nil, reserved == nil)
		}
		if len(got.WireGuard.Reserved) != len(reserved) {
			t.Fatalf("reserved length = %d, want %d", len(got.WireGuard.Reserved), len(reserved))
		}
	}
}

func newWireGuardOutbound() ResolvedOutbound {
	return ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-wireguard",
				Tag:                  "wireguard-out",
				Protocol:             ir.ProtocolWireGuard,
				SendThrough:          "192.0.2.10",
				DependencyOutboundID: "outbound-parent",
			},
		},
		WireGuard: WireGuardConfig{
			PrivateKey: "private-key-not-decoded",
			Addresses:  []string{"10.0.0.2/32", "fd00::2/128"},
			Peers: []WireGuardPeerConfig{{
				Endpoint:     "peer.example:51820",
				PublicKey:    "peer-public-not-decoded",
				PreSharedKey: "peer-preshared-not-decoded",
			}},
			Reserved:  []byte{1, 2, 3},
			Interface: "wg-warp",
			MTU:       1420,
			Workers:   4,
		},
	}
}

func assertWireGuardBuildError(t *testing.T, got OutboundIR, err error, path, validationCode string, forbidden ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildWireGuardOutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildWireGuardOutboundIR) = false; err=%v", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != CodeBuildWireGuardOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildWireGuardOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id=outbound-wireguard") ||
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
