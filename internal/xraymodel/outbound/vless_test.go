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

const validVLESSServiceUUID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

func TestBuildVLESSOutboundIRMapsTypedClientAndSeams(t *testing.T) {
	input := newVLESSOutbound()

	got, err := BuildVLESSOutboundIR(input)
	if err != nil {
		t.Fatalf("BuildVLESSOutboundIR() error = %v", err)
	}
	if got.ID != input.ID || got.Tag != input.Tag || got.Protocol != input.Protocol ||
		got.SendThrough != input.SendThrough || got.DependencyOutboundID != input.DependencyOutboundID {
		t.Fatalf("neutral identity = %#v", got)
	}
	if got.VLESS == nil || !reflect.DeepEqual(*got.VLESS, input.VLESS) {
		t.Fatalf("VLESS = %#v, want %#v", got.VLESS, input.VLESS)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	jsonText := string(encoded)
	for _, field := range []string{`"vless"`, `"address"`, `"port"`, `"service_uuid"`, `"transport"`, `"security"`, `"final_mask"`} {
		if !strings.Contains(jsonText, field) {
			t.Fatalf("JSON = %s, missing neutral field %s", jsonText, field)
		}
	}
	for _, forbidden := range []string{"global_client", "client_ref", "email"} {
		if strings.Contains(jsonText, forbidden) {
			t.Fatalf("JSON = %s, contains forbidden identity field %q", jsonText, forbidden)
		}
	}
}

func TestBuildVLESSOutboundIRStopsOnValidatorFailure(t *testing.T) {
	input := newVLESSOutbound()
	input.VLESS.Address = " relay-address-secret "
	input.VLESS.ServiceUUID = "relay-service-uuid-secret"
	input.VLESS.Transport = transport.Config{Kind: transport.KindWS}
	input.VLESS.Security = security.SecurityConfig{Kind: security.KindReality}

	got, err := BuildVLESSOutboundIR(input)
	assertVLESSBuildError(t, got, err, "transport.kind", CodeIncompatibleTransportSecurity, input.VLESS.Address, input.VLESS.ServiceUUID)
}

func TestBuildVLESSOutboundIRRejectsProtocolMismatch(t *testing.T) {
	input := newVLESSOutbound()
	input.Protocol = ir.ProtocolFreedom
	input.VLESS.Transport = transport.Config{}
	input.VLESS.Security = security.SecurityConfig{Kind: security.KindNone}
	input.VLESS.FinalMask = advanced.FinalMaskConfig{}

	got, err := BuildVLESSOutboundIR(input)
	assertVLESSBuildError(t, got, err, "protocol", "outbound.protocol_mismatch")
}

func TestBuildVLESSOutboundIRRestrictsP0ToRawReality(t *testing.T) {
	tests := []struct {
		name           string
		transport      transport.Config
		security       security.SecurityConfig
		path           string
		validationCode string
	}{
		{
			name:           "non raw transport",
			transport:      transport.Config{Kind: transport.KindXHTTP},
			security:       security.SecurityConfig{Kind: security.KindReality},
			path:           "vless.transport.kind",
			validationCode: codeVLESSTransportInvalid,
		},
		{
			name:           "non reality security",
			transport:      transport.Config{Kind: transport.KindRaw},
			security:       security.SecurityConfig{Kind: security.KindTLS},
			path:           "vless.security.kind",
			validationCode: codeVLESSSecurityInvalid,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newVLESSOutbound()
			input.VLESS.Transport = tc.transport
			input.VLESS.Security = tc.security

			got, err := BuildVLESSOutboundIR(input)
			assertVLESSBuildError(t, got, err, tc.path, tc.validationCode)
		})
	}
}

func TestBuildVLESSOutboundIRAcceptsEndpointPortBoundaries(t *testing.T) {
	for _, port := range []int{1, 65535} {
		t.Run("port_"+strconv.Itoa(port), func(t *testing.T) {
			input := newVLESSOutbound()
			input.VLESS.Port = port

			got, err := BuildVLESSOutboundIR(input)
			if err != nil {
				t.Fatalf("BuildVLESSOutboundIR() error = %v", err)
			}
			if got.VLESS == nil || got.VLESS.Port != port {
				t.Fatalf("VLESS = %#v, want port %d", got.VLESS, port)
			}
		})
	}
}

func TestBuildVLESSOutboundIRRejectsInvalidEndpointsAndUUID(t *testing.T) {
	tests := []struct {
		name           string
		address        string
		port           int
		serviceUUID    string
		path           string
		validationCode string
		forbidden      []string
	}{
		{name: "empty address", address: "", port: 443, serviceUUID: validVLESSServiceUUID, path: "vless.address", validationCode: codeVLESSAddressInvalid},
		{name: "leading whitespace", address: " relay-address-secret", port: 443, serviceUUID: validVLESSServiceUUID, path: "vless.address", validationCode: codeVLESSAddressInvalid, forbidden: []string{"relay-address-secret"}},
		{name: "trailing whitespace", address: "relay-address-secret ", port: 443, serviceUUID: validVLESSServiceUUID, path: "vless.address", validationCode: codeVLESSAddressInvalid, forbidden: []string{"relay-address-secret"}},
		{name: "zero port", address: "relay.example", port: 0, serviceUUID: validVLESSServiceUUID, path: "vless.port", validationCode: codeVLESSPortInvalid},
		{name: "negative port", address: "relay.example", port: -1, serviceUUID: validVLESSServiceUUID, path: "vless.port", validationCode: codeVLESSPortInvalid},
		{name: "port too large", address: "relay.example", port: 65536, serviceUUID: validVLESSServiceUUID, path: "vless.port", validationCode: codeVLESSPortInvalid},
		{name: "empty service UUID", address: "relay.example", port: 443, serviceUUID: "", path: "vless.service_uuid", validationCode: codeVLESSServiceUUIDInvalid},
		{name: "invalid service UUID", address: "relay.example", port: 443, serviceUUID: "relay-service-uuid-secret", path: "vless.service_uuid", validationCode: codeVLESSServiceUUIDInvalid, forbidden: []string{"relay-service-uuid-secret"}},
		{name: "noncanonical service UUID", address: "relay.example", port: 443, serviceUUID: strings.ToUpper(validVLESSServiceUUID), path: "vless.service_uuid", validationCode: codeVLESSServiceUUIDInvalid, forbidden: []string{strings.ToUpper(validVLESSServiceUUID)}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := newVLESSOutbound()
			input.VLESS.Address = tc.address
			input.VLESS.Port = tc.port
			input.VLESS.ServiceUUID = tc.serviceUUID

			got, err := BuildVLESSOutboundIR(input)
			assertVLESSBuildError(t, got, err, tc.path, tc.validationCode, tc.forbidden...)
		})
	}
}

func TestBuildVLESSOutboundIRIsDeterministicAndDoesNotMutateOrAliasInput(t *testing.T) {
	input := newVLESSOutbound()
	wantInput := input

	first, firstErr := BuildVLESSOutboundIR(input)
	second, secondErr := BuildVLESSOutboundIR(input)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("BuildVLESSOutboundIR() errors = %v, %v", firstErr, secondErr)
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
	if first.VLESS == nil ||
		first.VLESS.Security.Reality == input.VLESS.Security.Reality ||
		&first.VLESS.FinalMask.TCP[0] == &input.VLESS.FinalMask.TCP[0] ||
		first.VLESS.FinalMask.TCP[0].Settings == input.VLESS.FinalMask.TCP[0].Settings ||
		first.VLESS.FinalMask.QuicParams == input.VLESS.FinalMask.QuicParams ||
		&first.VLESS.FinalMask.QuicParams.UdpHop.PortList.Range[0] == &input.VLESS.FinalMask.QuicParams.UdpHop.PortList.Range[0] {
		t.Fatal("BuildVLESSOutboundIR() aliased a nested typed seam")
	}

	first.VLESS.Address = "changed.example"
	first.VLESS.Transport.Raw = nil
	first.VLESS.Security.Reality.ServerNames[0] = "changed.example"
	first.VLESS.FinalMask.TCP[0].Type = "changed"
	(*first.VLESS.FinalMask.TCP[0].Settings)[0] = 'x'
	first.VLESS.FinalMask.UDP[0].Type = "changed"
	first.VLESS.FinalMask.QuicParams.UdpHop.PortList.Range[0].From = 9999
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatal("mutating the result changed the input")
	}
}

func newVLESSOutbound() ResolvedOutbound {
	tcpSettings := json.RawMessage(`{"packet":"syn"}`)
	return ResolvedOutbound{
		ResolvedOutbound: ir.ResolvedOutbound{
			OutboundConfig: ir.OutboundConfig{
				ID:                   "outbound-vless",
				Tag:                  "vless-out",
				Protocol:             ir.ProtocolVLESS,
				SendThrough:          "192.0.2.10",
				DependencyOutboundID: "outbound-parent",
			},
		},
		VLESS: VLESSConfig{
			Address:     "relay.example",
			Port:        443,
			ServiceUUID: validVLESSServiceUUID,
			Encryption:  "none",
			Transport: transport.Config{
				Kind: transport.KindRaw,
				Raw:  &transport.RawSettings{},
			},
			Security: security.SecurityConfig{
				Kind: security.KindReality,
				Reality: &security.RealitySettings{
					ServerNames: []string{"relay.example"},
					ShortIDs:    []string{"01234567"},
					PublicKey:   "relay-public-key",
				},
			},
			FinalMask: advanced.FinalMaskConfig{
				TCP: []advanced.TCPMask{{Type: "header-custom", Settings: &tcpSettings}},
				UDP: []advanced.UDPMask{{Type: "salamander"}},
				QuicParams: &advanced.QuicParamsConfig{
					UdpHop: advanced.UdpHop{
						PortList: advanced.PortList{
							Range: []advanced.PortRange{{From: 1000, To: 2000}},
						},
					},
				},
			},
		},
	}
}

func assertVLESSBuildError(t *testing.T, got OutboundIR, err error, path, validationCode string, forbidden ...string) {
	t.Helper()
	if !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatalf("output = %#v, want zero OutboundIR", got)
	}
	if err == nil {
		t.Fatal("error = nil, want typed error")
	}
	if !errors.Is(err, ErrBuildVLESSOutboundIR) {
		t.Fatalf("errors.Is(err, ErrBuildVLESSOutboundIR) = false; err=%v", err)
	}
	if code, ok := derr.CodeOf(err); !ok || code != CodeBuildVLESSOutbound {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", code, ok, CodeBuildVLESSOutbound)
	}
	if !strings.Contains(err.Error(), "outbound_id=outbound-vless") ||
		!strings.Contains(err.Error(), "path="+path) ||
		(validationCode != "" && !strings.Contains(err.Error(), "validation_code="+validationCode)) {
		t.Fatalf("error = %v, want stable path/code context", err)
	}
	for _, value := range forbidden {
		if value != "" && strings.Contains(err.Error(), value) {
			t.Fatalf("error leaks forbidden value %q: %v", value, err)
		}
	}
}

func TestVLESSXHTTPCloneDetachesNewFieldsWithoutWideningBuilder(t *testing.T) {
	var settings transport.XHTTPSettings
	if err := json.Unmarshal([]byte(`{"Mode":"packet-up","Host":"keep","Headers":{"X-Keep":"original"},"NoSSEHeader":true,"XPaddingBytes":"64-128"}`), &settings); err != nil {
		t.Fatal(err)
	}
	config := transport.Config{Kind: transport.KindXHTTP, XHTTP: &settings}
	before, _ := json.Marshal(config)
	cloned := cloneVLESSTransport(config)
	*cloned.XHTTP.Host = "changed"
	(*cloned.XHTTP.Headers)["X-Keep"] = "changed"
	*cloned.XHTTP.NoSSEHeader = false
	*cloned.XHTTP.XPaddingBytes = transport.XHTTPRangeNumber(1)
	after, _ := json.Marshal(config)
	if string(before) != string(after) {
		t.Fatal("new clone aliases input")
	}
	input := newVLESSOutbound()
	input.VLESS.Transport = config
	got, err := BuildVLESSOutboundIR(input)
	if err == nil || !reflect.DeepEqual(got, OutboundIR{}) {
		t.Fatal("XHTTP widened production VLESS builder")
	}
}

func TestBuildVLESSOrdinarySourcePresenceAndTLSIsolation(t *testing.T) {
	id := "Case.Sensitive.Upstream"
	zero, max := uint32(0), ^uint32(0)
	for _, kind := range []transport.Kind{transport.KindRaw, transport.KindXHTTP, transport.KindWS, transport.KindGRPC} {
		for _, level := range []*uint32{nil, &zero, &max} {
			input := newVLESSOutbound()
			input.VLESS.ID, input.VLESS.Level, input.VLESS.ServiceUUID = &id, level, ""
			input.VLESS.Transport = transport.Config{Kind: kind}
			input.VLESS.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{
				ALPN: []string{"h2"}, CurvePreferences: []string{"X25519"},
				Certificates: []security.TLSCertificate{{CertificateFile: "original.pem"}},
			}}
			before, _ := json.Marshal(input)
			got, err := BuildVLESSOutboundIR(input)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(*got.VLESS, input.VLESS) {
				t.Fatal("ordinary fields changed")
			}
			*got.VLESS.ID = "changed"
			if got.VLESS.Level != nil {
				*got.VLESS.Level = 7
			}
			got.VLESS.Security.TLS.ALPN[0] = "changed"
			got.VLESS.Security.TLS.CurvePreferences[0] = "changed"
			got.VLESS.Security.TLS.Certificates[0].CertificateFile = "changed"
			after, _ := json.Marshal(input)
			if string(before) != string(after) {
				t.Fatal("builder aliases ordinary input")
			}
		}
	}
	for _, tc := range []struct {
		name, id, service string
		level             *uint32
		path, code        string
	}{
		{"empty", "", "", nil, "vless.id", codeVLESSIDInvalid},
		{"whitespace", " upstream ", "", nil, "vless.id", codeVLESSIDInvalid},
		{"both", id, validVLESSServiceUUID, nil, "vless.id", codeVLESSSourceConflict},
		{"empty both", "", validVLESSServiceUUID, nil, "vless.id", codeVLESSSourceConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := newVLESSOutbound()
			input.VLESS.ID = &tc.id
			input.VLESS.ServiceUUID = tc.service
			got, err := BuildVLESSOutboundIR(input)
			assertVLESSBuildError(t, got, err, tc.path, tc.code)
		})
	}
	input := newVLESSOutbound()
	input.VLESS.Level = &zero
	got, err := BuildVLESSOutboundIR(input)
	assertVLESSBuildError(t, got, err, "vless.level", codeVLESSLevelInvalid)
	input = newVLESSOutbound()
	input.VLESS.ID = &id
	input.VLESS.ServiceUUID = ""
	input.VLESS.Transport.Kind = transport.KindWS
	got, err = BuildVLESSOutboundIR(input)
	assertVLESSBuildError(t, got, err, "transport.kind", CodeIncompatibleTransportSecurity)
}

func TestVLESSJSONPresenceAndUint32(t *testing.T) {
	for _, text := range []string{`{}`, `{"id":null,"level":null}`, `{"id":"upstream","level":0}`, `{"id":"upstream","level":4294967295}`} {
		var c VLESSConfig
		if err := json.Unmarshal([]byte(text), &c); err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(c)
		if strings.Contains(text, `"upstream"`) {
			if c.ID == nil || c.Level == nil || !strings.Contains(string(encoded), `"level":`) {
				t.Fatal("explicit presence lost")
			}
		} else if c.ID != nil || c.Level != nil || strings.Contains(string(encoded), `"level":`) || strings.Contains(string(encoded), `"id":`) {
			t.Fatal("null/absent must be unset")
		}
	}
	for _, value := range []string{"-1", "4294967296", "1.5"} {
		var c VLESSConfig
		if json.Unmarshal([]byte(`{"level":`+value+`}`), &c) == nil {
			t.Fatal("accepted non-uint32 level")
		}
	}
}
