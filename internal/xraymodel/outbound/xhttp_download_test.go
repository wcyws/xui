package outbound

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func downloadParent() VLESSConfig {
	id := "ordinary-account"
	return VLESSConfig{ID: &id, Address: "upstream", Port: 80, Encryption: "none", Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "packet-up"}}, Security: security.SecurityConfig{Kind: security.KindNone}, DownloadSettings: &XHTTPDownloadSettings{Address: "download", Port: 443, Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "stream-one"}}, Security: security.SecurityConfig{Kind: security.KindNone}}}
}
func TestDownloadAggregateValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*VLESSConfig)
		valid  bool
	}{
		{"lower stream-one", func(*VLESSConfig) {}, true},
		{"parent stream-one", func(p *VLESSConfig) { p.Transport.XHTTP.Mode = "stream-one" }, false},
		{"parent raw", func(p *VLESSConfig) {
			p.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
		}, false},
		{"missing address", func(p *VLESSConfig) { p.DownloadSettings.Address = "" }, false},
		{"whitespace", func(p *VLESSConfig) { p.DownloadSettings.Address = " download" }, false},
		{"port zero", func(p *VLESSConfig) { p.DownloadSettings.Port = 0 }, false},
		{"port high", func(p *VLESSConfig) { p.DownloadSettings.Port = 65536 }, false},
		{"lower raw", func(p *VLESSConfig) {
			p.DownloadSettings.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
		}, false},
		{"matching missing", func(p *VLESSConfig) { p.DownloadSettings.Transport.XHTTP = nil }, false},
		{"extra arm", func(p *VLESSConfig) { p.DownloadSettings.Transport.Raw = &transport.RawSettings{} }, false},
		{"security matching", func(p *VLESSConfig) { p.DownloadSettings.Security.Kind = security.KindTLS }, false},
		{"internal", func(p *VLESSConfig) { p.ID = nil; p.ServiceUUID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" }, false},
		{"leaf mode", func(p *VLESSConfig) { p.DownloadSettings.Transport.XHTTP.Mode = "invalid" }, false},
		{"xmux conflict", func(p *VLESSConfig) {
			p.DownloadSettings.XMUX = &advanced.XMUXConfig{MaxConcurrency: "1", MaxConnections: "2"}
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := downloadParent()
			tc.change(&p)
			r := ValidateXHTTPDownload(p)
			if r.Valid != tc.valid {
				t.Fatal(r)
			}
			if !r.Valid && (len(r.Findings) == 0 || !strings.HasPrefix(r.Findings[0].Path, "vless.download_settings")) {
				t.Fatal("missing path")
			}
		})
	}
	for _, alpn := range [][]string{{"h3"}, {"h3", "h2"}, {"H3"}, {"http/1.1"}} {
		p := downloadParent()
		d := p.DownloadSettings
		d.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: alpn}}
		d.FinalMask = &advanced.FinalMaskConfig{QuicParams: &advanced.QuicParamsConfig{Congestion: "BrUtAl"}}
		if ValidateXHTTPDownload(p).Valid == (len(alpn) == 1 && alpn[0] == "h3") {
			t.Fatal(alpn)
		}
		d.FinalMask.QuicParams.Congestion = "force-brutal"
		d.FinalMask.QuicParams.BrutalUp = "1mbps"
		if !ValidateXHTTPDownload(p).Valid {
			t.Fatal("force-brutal rejected")
		}
	}
}
func TestDownloadCloneBothCarriers(t *testing.T) {
	p := downloadParent()
	d := p.DownloadSettings
	s := "path"
	b := false
	headers := map[string]string{"X-Test": "value"}
	r := transport.XHTTPRange{}
	d.Transport.XHTTP.Path = &s
	d.Transport.XHTTP.NoSSEHeader = &b
	d.Transport.XHTTP.Headers = &headers
	d.Transport.XHTTP.XPaddingBytes = &r
	d.Security = security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ALPN: []string{"h2"}, CurvePreferences: []string{"X25519"}, Certificates: []security.TLSCertificate{{CertificateFile: "cert"}}}, Reality: &security.RealitySettings{ServerNames: []string{"name"}, ShortIDs: []string{"short"}}}
	d.Sockopt = &advanced.SockoptConfig{TCPFastOpen: map[string]any{"list": []any{json.RawMessage(`{"a":1}`)}}, HappyEyeballs: &advanced.HappyEyeballsConfig{}, TrustedXForwardedFor: []string{"xff"}, CustomSockopt: []advanced.CustomSockoptConfig{{Value: "value"}}}
	raw := json.RawMessage(`{"a":1}`)
	d.FinalMask = &advanced.FinalMaskConfig{TCP: []advanced.TCPMask{{Type: "header-custom", Settings: &raw}}, UDP: []advanced.UDPMask{{Type: "noise", Settings: &raw}}, QuicParams: &advanced.QuicParamsConfig{UdpHop: advanced.UdpHop{PortList: advanced.PortList{Range: []advanced.PortRange{{From: 1, To: 2}}}}}}
	d.XMUX = &advanced.XMUXConfig{MaxConnections: "2"}
	// inactive copy arm must preserve every mutable value even if active validation rejects it.
	c, err := CreateOutbound("node", CreateInput{Source: OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: ir.ProtocolFreedom}, VLESS: p}, ID: "copy", Tag: "copy"})
	if err != nil {
		t.Fatal(err)
	}
	original, _ := json.Marshal(p)
	mutate := func(c *XHTTPDownloadSettings) {
		*c.Transport.XHTTP.Path = "changed"
		*c.Transport.XHTTP.NoSSEHeader = true
		(*c.Transport.XHTTP.Headers)["X-Test"] = "changed"
		*c.Transport.XHTTP.XPaddingBytes = transport.XHTTPRangeNumber(2)
		c.Security.TLS.ALPN[0] = "changed"
		c.Security.TLS.CurvePreferences[0] = "changed"
		c.Security.TLS.Certificates[0].CertificateFile = "changed"
		c.Security.Reality.ServerNames[0] = "changed"
		c.Security.Reality.ShortIDs[0] = "changed"
		c.Sockopt.TCPFastOpen.(map[string]any)["list"].([]any)[0].(json.RawMessage)[0] = ' '
		c.Sockopt.TrustedXForwardedFor[0] = "changed"
		c.Sockopt.CustomSockopt[0].Value = "changed"
		c.Sockopt.HappyEyeballs.Interleave = 8
		(*c.FinalMask.TCP[0].Settings)[0] = ' '
		(*c.FinalMask.UDP[0].Settings)[0] = ' '
		c.FinalMask.QuicParams.UdpHop.PortList.Range[0].From = 9
		c.XMUX.MaxConnections = "9"
	}
	mutate(c.VLESS.DownloadSettings)
	after, _ := json.Marshal(p)
	if string(after) != string(original) {
		t.Fatal("copy aliases input")
	}
	d.Security.Reality = nil
	d.Sockopt.TCPFastOpen = false
	built, err := BuildVLESSOutboundIR(ResolvedOutbound{ResolvedOutbound: ir.ResolvedOutbound{OutboundConfig: ir.OutboundConfig{ID: "ordinary", Tag: "ordinary", Protocol: ir.ProtocolVLESS}}, VLESS: p})
	if err != nil {
		t.Fatal(err)
	}
	original, _ = json.Marshal(p)
	built.VLESS.DownloadSettings.Security.Reality = &security.RealitySettings{ServerNames: []string{"name"}, ShortIDs: []string{"short"}}
	built.VLESS.DownloadSettings.Sockopt.TCPFastOpen = map[string]any{"list": []any{json.RawMessage(`{}`)}}
	mutate(built.VLESS.DownloadSettings)
	after, _ = json.Marshal(p)
	if string(after) != string(original) {
		t.Fatal("builder aliases input")
	}
	for _, literal := range []string{`{}`, `{"download_settings":null}`, `{"download_settings":{"sockopt":{},"final_mask":{"tcp":[],"udp":[]},"xmux":{}}}`} {
		var v VLESSConfig
		if err = json.Unmarshal([]byte(literal), &v); err != nil {
			t.Fatal(err)
		}
		cloned := cloneVLESSConfig(v)
		if !reflect.DeepEqual(v, cloned) {
			t.Fatal("presence clone changed")
		}
	}
}
