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

func TestCreateOutboundOrdinaryVLESSPresenceAndMatching(t *testing.T) {
	id, level := "", uint32(0)
	for _, tr := range []transport.Config{
		{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{}},
		{Kind: transport.KindWS, WS: &transport.WSSettings{}},
		{Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{}},
	} {
		for _, sec := range []security.SecurityConfig{{Kind: security.KindNone}, {Kind: security.KindTLS, TLS: &security.TLSSettings{}}, {Kind: security.KindReality, Reality: &security.RealitySettings{}}} {
			for _, present := range []bool{false, true} {
				source := outbound.OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: ir.ProtocolVLESS}, VLESS: outbound.VLESSConfig{Transport: tr, Security: sec}}
				if present {
					source.VLESS.ID, source.VLESS.Level = &id, &level
				}
				got, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: source, ID: "copy", Tag: "copy"})
				if err != nil {
					t.Fatal(err)
				}
				want := source
				want.ID, want.Tag = "copy", "copy"
				if !reflect.DeepEqual(got, want) {
					t.Fatal("empty matching or unfinished presence lost")
				}
				if present && (got.VLESS.ID == source.VLESS.ID || got.VLESS.Level == source.VLESS.Level) {
					t.Fatal("ordinary pointers alias")
				}
			}
		}
	}
	for _, v := range []outbound.VLESSConfig{
		{ServiceUUID: "internal", Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}},
		{ServiceUUID: "internal", ID: &id, Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}},
		{Transport: transport.Config{Kind: transport.KindRaw}, Security: security.SecurityConfig{Kind: security.KindNone}},
		{Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindTLS}},
	} {
		got, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: outbound.OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: ir.ProtocolVLESS}, VLESS: v}, ID: "copy", Tag: "copy"})
		if err == nil || !reflect.DeepEqual(got, outbound.OutboundConfig{}) {
			t.Fatal("internal/conflicting/bad matching accepted")
		}
	}
}

func TestCreateOutboundOrdinaryPointersAndDownloadBidirectional(t *testing.T) {
	id, level, max := "worker-auth", uint32(4294967295), int64(9223372036854775807)
	headers := map[string]string{"saved": "value"}
	source := outbound.OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: ir.ProtocolVLESS, UIOnlyFields: map[string]string{"note": "source"}}, VLESS: outbound.VLESSConfig{ID: &id, Level: &level,
		Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: &max}}, Security: security.SecurityConfig{Kind: security.KindNone},
		DownloadSettings: &outbound.XHTTPDownloadSettings{Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Headers: &headers}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: []string{"h2", "h2"}}}, Sockopt: &advanced.SockoptConfig{DialerProxy: "saved-download", TCPFastOpen: map[string]any{"nested": []any{"saved"}}}},
	}}
	before, _ := json.Marshal(source)
	tag := "target-download"
	got, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: source, ID: "copy", Tag: "copy", DownloadDialerProxy: &tag})
	if err != nil {
		t.Fatal(err)
	}
	if got.VLESS.DownloadSettings.Sockopt.DialerProxy != tag {
		t.Fatal("download override lost")
	}
	*got.VLESS.ID = "changed"
	*got.VLESS.Level = 0
	*got.VLESS.Transport.XHTTP.ScMaxBufferedPosts = 2
	(*got.VLESS.DownloadSettings.Transport.XHTTP.Headers)["saved"] = "changed"
	got.VLESS.DownloadSettings.Security.TLS.ALPN[0] = "changed"
	got.VLESS.DownloadSettings.Sockopt.TCPFastOpen.(map[string]any)["nested"].([]any)[0] = "changed"
	after, _ := json.Marshal(source)
	if string(before) != string(after) {
		t.Fatal("copy changed source")
	}
	copyBefore, _ := json.Marshal(got)
	*source.VLESS.ID = "source-edit"
	*source.VLESS.Level = 17
	*source.VLESS.Transport.XHTTP.ScMaxBufferedPosts = 3
	(*source.VLESS.DownloadSettings.Transport.XHTTP.Headers)["saved"] = "source-edit"
	source.VLESS.DownloadSettings.Security.TLS.ALPN[0] = "source-edit"
	source.VLESS.DownloadSettings.Sockopt.TCPFastOpen.(map[string]any)["nested"].([]any)[0] = "source-edit"
	copyAfter, _ := json.Marshal(got)
	if string(copyBefore) != string(copyAfter) {
		t.Fatal("source changed copy")
	}
	// The old template caller omits download override and keeps its inactive saved value.
	source.Protocol = ir.ProtocolFreedom
	legacy, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: source, ID: "legacy", Tag: "legacy"})
	if err != nil || legacy.VLESS.DownloadSettings.Sockopt.DialerProxy != "saved-download" {
		t.Fatal("legacy download changed")
	}
	source.VLESS.DownloadSettings = nil
	noObject, err := outbound.CreateOutbound("target", outbound.CreateInput{Source: source, ID: "empty", Tag: "empty", DownloadDialerProxy: &tag})
	if err != nil || noObject.VLESS.DownloadSettings != nil {
		t.Fatal("created absent download")
	}
}
