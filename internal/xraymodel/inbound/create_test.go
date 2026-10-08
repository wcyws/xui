package inbound_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCreateInboundPreservesConfigurationAndDetachesMutableValues(t *testing.T) {
	raw := json.RawMessage(`{"max":18446744073709551615,"decimal":1.20e+30,"ordered":[2,1,2]}`)
	src := inbound.InboundConfig{ID: "source", Tag: "original", Protocol: ir.ProtocolVLESS, Listen: "::1", Port: 443, ProfileRefs: []ir.ProfileRef{{ProfileID: "profile"}}, TrafficPolicyRef: "policy", DefaultOutboundID: "source-out", ProtocolConfig: raw, UIOnlyFields: map[string]string{"note": "original"}, Transport: transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{Headers: map[string]string{"h": "original"}}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: []string{"h2", "http/1.1", "h2"}, Certificates: []security.TLSCertificate{{OCSPStapling: ^uint64(0)}}}}, Sockopt: advanced.SockoptConfig{TrustedXForwardedFor: []string{"::1"}, HappyEyeballs: &advanced.HappyEyeballsConfig{}}, FinalMask: advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{Type: "header-custom", Settings: &raw}}}}
	before, _ := json.Marshal(src)
	copy, err := inbound.CreateInbound("target", inbound.CreateInput{Source: src, ID: "inbound-3", Tag: "copy", Port: 15443, DefaultOutboundID: "target-out"})
	if err != nil {
		t.Fatal(err)
	}
	expected := src
	expected.ID = "inbound-3"
	expected.Tag = "copy"
	expected.Port = 15443
	expected.DefaultOutboundID = "target-out"
	if !reflect.DeepEqual(copy, expected) {
		t.Fatal("non-overridden typed values changed")
	}
	copy.ProfileRefs[0].ProfileID = "changed"
	copy.ProtocolConfig[0] = ' '
	copy.UIOnlyFields["note"] = "changed"
	copy.Transport.WS.Headers["h"] = "changed"
	copy.Security.TLS.ALPN[0] = "changed"
	copy.Security.TLS.Certificates[0].OCSPStapling = 0
	copy.Sockopt.TrustedXForwardedFor[0] = "changed"
	(*copy.FinalMask.TCP[0].Settings)[0] = ' '
	after, _ := json.Marshal(src)
	if string(before) != string(after) {
		t.Fatal("copy mutated its source")
	}
	stable, err := inbound.CreateInbound("target", inbound.CreateInput{Source: src, ID: "inbound-4", Port: 15444})
	if err != nil || stable.Tag != "inbound-4" {
		t.Fatal("explicit ID did not supply stable default tag")
	}
}
