package compiler

import (
	"encoding/json"
	"errors"
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func downloadIR() outbound.OutboundIR {
	id := "ordinary"
	host := "download.test"
	path := "/download"
	no := false
	return outbound.OutboundIR{ID: "ordinary", Tag: "ordinary", Protocol: ir.ProtocolVLESS, XMUX: advanced.XMUXConfig{MaxConnections: "2"}, VLESS: &outbound.VLESSConfig{ID: &id, Address: "upload.test", Port: 80, Encryption: "none", Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "packet-up"}}, Security: security.SecurityConfig{Kind: security.KindNone}, DownloadSettings: &outbound.XHTTPDownloadSettings{Address: "download.test", Port: 443, Transport: transport.Config{Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{Mode: "stream-one", Host: &host, Path: &path, NoSSEHeader: &no}}, Security: security.SecurityConfig{Kind: security.KindTLS, TLS: &security.TLSSettings{ServerName: host, ALPN: []string{"h2"}}}, Sockopt: &advanced.SockoptConfig{Mark: 7}, FinalMask: &advanced.FinalMaskConfig{}, XMUX: &advanced.XMUXConfig{MaxConnections: "3"}}}}
}
func TestDownloadWireAndAtomicFailure(t *testing.T) {
	input := downloadIR()
	before, _ := json.Marshal(input)
	result, err := CompileOutbounds([]outbound.OutboundIR{input})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(result)
	after, _ := json.Marshal(input)
	if string(before) != string(after) {
		t.Fatal("Compile mutated input")
	}
	var parsed []map[string]any
	json.Unmarshal(data, &parsed)
	s := parsed[0]["streamSettings"].(map[string]any)
	x := s["xhttpSettings"].(map[string]any)
	d := x["downloadSettings"].(map[string]any)
	if d["address"] != "download.test" || d["port"] != float64(443) || d["network"] != "splithttp" || d["security"] != "tls" {
		t.Fatal(d)
	}
	if d["xhttpSettings"].(map[string]any)["mode"] != "stream-one" || d["xhttpSettings"].(map[string]any)["noSSEHeader"] != false {
		t.Fatal(d)
	}
	if x["xmux"].(map[string]any)["maxConnections"] != "2" || d["xhttpSettings"].(map[string]any)["xmux"].(map[string]any)["maxConnections"] != "3" {
		t.Fatal("pools conflated")
	}
	for _, name := range []string{"id", "protocol", "level", "downloadSettings", "mux"} {
		if _, ok := d[name]; ok {
			t.Fatal("extra download member", name)
		}
	}
	dcfg := input.VLESS.DownloadSettings
	dcfg.Sockopt = nil
	dcfg.FinalMask = nil
	dcfg.XMUX = nil
	result, err = CompileOutbounds([]outbound.OutboundIR{input})
	if err != nil {
		t.Fatal(err)
	}
	data, _ = json.Marshal(result)
	json.Unmarshal(data, &parsed)
	d = parsed[0]["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)["downloadSettings"].(map[string]any)
	for _, name := range []string{"sockopt", "finalmask"} {
		if _, ok := d[name]; ok {
			t.Fatal("nil emitted", name)
		}
	}
	for _, change := range []func(*outbound.OutboundIR){
		func(i *outbound.OutboundIR) { i.VLESS.DownloadSettings.Address = "" },
		func(i *outbound.OutboundIR) {
			i.VLESS.Transport = transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}
		},
		func(i *outbound.OutboundIR) { i.VLESS.DownloadSettings.Security.TLS.AllowInsecure = true },
		func(i *outbound.OutboundIR) { i.VLESS.DownloadSettings.Transport.XHTTP.Mode = "invalid" },
	} {
		i := downloadIR()
		change(&i)
		got, err := CompileOutbounds([]outbound.OutboundIR{{ID: "valid", Tag: "valid", Protocol: ir.ProtocolFreedom}, i})
		if err == nil || got != nil || !strings.Contains(err.Error(), "download_settings") {
			t.Fatal("partial or missing download path", got, err)
		}
	}
}

func TestDownloadOriginalTLSErrorPath(t *testing.T) {
	input := downloadIR()
	input.VLESS.DownloadSettings.Security.TLS.AllowInsecure = true
	got, err := CompileOutbounds([]outbound.OutboundIR{input})
	var domain *derr.DomainError
	if got != nil || !errors.As(err, &domain) {
		t.Fatal(got, err)
	}
	if !strings.Contains(err.Error(), "vless.download_settings.security.tls.allowInsecure") || !strings.Contains(err.Error(), security.CodeUnsupportedTLSAllowInsecure) {
		t.Fatal(err)
	}
	// The original renderer may return an already-qualified path.
	cause := derr.New(CodeCompileOutbounds, "leaf").WithContext("path", "security.kind", "validation_code", security.CodeUnsupportedKind)
	err = downloadRenderError("security", cause)
	if strings.Contains(err.Error(), "security.security") || !strings.Contains(err.Error(), "vless.download_settings.security.kind") {
		t.Fatal(err)
	}
}
