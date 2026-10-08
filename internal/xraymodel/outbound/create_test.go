package outbound_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCreateOutboundIndependentCompleteValue(t *testing.T) {
	source := outbound.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "source", Tag: "saved", Protocol: ir.ProtocolHysteria2, DependencyOutboundID: "source-dep", ProtocolConfig: json.RawMessage(`{"n":18446744073709551615}`), UIOnlyFields: map[string]string{"note": "saved"}},
		Sockopt:   advanced.SockoptConfig{DialerProxy: "source-dialer", TCPFastOpen: map[string]any{"nested": []any{"saved"}}, HappyEyeballs: &advanced.HappyEyeballsConfig{TryDelayMs: 18446744073709551615}, CustomSockopt: []advanced.CustomSockoptConfig{{Value: "saved"}}},
		Freedom:   outbound.FreedomConfig{Fragment: &outbound.FreedomFragment{Length: &outbound.FreedomRange{From: 10, To: 20}}, FinalRules: []outbound.FreedomFinalRule{{IP: []string{"192.0.2.0/24"}}}},
		Hysteria2: outbound.Hysteria2Config{Transport: transport.Config{Hysteria: &transport.HysteriaSettings{Auth: "public-auth"}}, Security: security.SecurityConfig{TLS: &security.TLSSettings{ALPN: []string{"h3", "h2", "h3"}, Certificates: []security.TLSCertificate{{CertificateFile: "/fixture/a.pem", OCSPStapling: 18446744073709551615}}}}},
		VLESS:     outbound.VLESSConfig{ServiceUUID: "inactive-carrier", Security: security.SecurityConfig{Reality: &security.RealitySettings{ShortIDs: []string{"a", "b"}}}},
		WireGuard: outbound.WireGuardConfig{Peers: []outbound.WireGuardPeerConfig{{Endpoint: "b:1"}, {Endpoint: "a:2"}}, Addresses: []string{"10.0.0.2/32"}, Reserved: []byte{1, 2, 3}},
	}
	before, _ := json.Marshal(source)
	copied, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: source, ID: "outbound-1", Tag: "copied", DependencyOutboundID: "target-dep", DialerProxy: "target-dialer"})
	if err != nil {
		t.Fatal(err)
	}
	if copied.ID != "outbound-1" || copied.Tag != "copied" || copied.DependencyOutboundID != "target-dep" || copied.Sockopt.DialerProxy != "target-dialer" {
		t.Fatal("explicit overrides differ")
	}
	value := copied
	value.ID = source.ID
	value.Tag = source.Tag
	value.DependencyOutboundID = source.DependencyOutboundID
	value.Sockopt.DialerProxy = source.Sockopt.DialerProxy
	if !reflect.DeepEqual(value, source) {
		t.Fatal("complete carrier lost fields")
	}
	copied.ProtocolConfig[2] = 'x'
	copied.UIOnlyFields["note"] = "edited"
	copied.Sockopt.TCPFastOpen.(map[string]any)["nested"].([]any)[0] = "edited"
	copied.Sockopt.HappyEyeballs.TryDelayMs = 1
	copied.Sockopt.CustomSockopt[0].Value = "edited"
	copied.Freedom.Fragment.Length.From = 1
	copied.Freedom.FinalRules[0].IP[0] = "edited"
	copied.Hysteria2.Transport.Hysteria.Auth = "edited"
	copied.Hysteria2.Security.TLS.ALPN[0] = "edited"
	copied.Hysteria2.Security.TLS.Certificates[0].CertificateFile = "edited"
	copied.VLESS.Security.Reality.ShortIDs[0] = "edited"
	copied.WireGuard.Peers[0].Endpoint = "edited"
	copied.WireGuard.Reserved[0] = 9
	copied.WireGuard.Addresses[0] = "edited"
	after, _ := json.Marshal(source)
	if string(before) != string(after) {
		t.Fatal("editing copy changed saved source")
	}
	source.Protocol = ir.ProtocolVLESS
	rejected, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: source, ID: "outbound-1", Tag: "copied"})
	if err == nil || !reflect.DeepEqual(rejected, outbound.OutboundConfig{}) {
		t.Fatal("actual VLESS source accepted")
	}
}
