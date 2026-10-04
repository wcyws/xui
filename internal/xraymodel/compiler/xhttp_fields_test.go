package compiler_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompilerXHTTPKeepsCompleteRendererAndUniqueXMUX(t *testing.T) {
	var s transport.XHTTPSettings
	const authored = `{"Mode":"packet-up","Host":"keep","Path":"/1859","Headers":{"X-Keep":"original"},"XPaddingBytes":"128-64","XPaddingObfsMode":true,"XPaddingKey":"pad","XPaddingHeader":"X-Pad","XPaddingPlacement":"cookie","XPaddingMethod":"tokenish","SessionIDPlacement":"header","SessionIDKey":"X-Session","SessionIDTable":"hex","SessionIDLength":8,"SeqPlacement":"query","SeqKey":"seq","UplinkDataPlacement":"header","UplinkDataKey":"X-Data","UplinkHTTPMethod":"gEt","UplinkChunkSize":2048,"NoGRPCHeader":false,"NoSSEHeader":true,"ScMaxEachPostBytes":1000000,"ScMinPostsIntervalMs":"+007","ScMaxBufferedPosts":0,"ScStreamUpServerSecs":"20-10","ServerMaxHeaderBytes":0}`
	if err := json.Unmarshal([]byte(authored), &s); err != nil {
		t.Fatal(err)
	}
	config := transport.Config{Kind: transport.KindXHTTP, XHTTP: &s}
	input := vlessInbound(config, security.SecurityConfig{Kind: security.KindNone})
	input.Decryption = "none"
	input.Clients = nil
	input.XMUX = advanced.XMUXConfig{MaxConnections: "3-5", HKeepAlivePeriod: 10}
	rendered, err := transport.RenderXHTTPSettings(config, transport.SideInbound)
	if err != nil {
		t.Fatal(err)
	}
	want := rendered.Map()
	xmux, err := advanced.RenderXMUX(input.XMUX)
	if err != nil {
		t.Fatal(err)
	}
	want["xmux"] = xmux
	before, _ := json.Marshal(config)
	compiled, err := compiler.CompileInbounds([]inbound.InboundIR{input}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := compiled.JSON[0]["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)
	if !reflect.DeepEqual(got, want) || len(got) != 28 {
		t.Fatal("inbound truncated renderer", got)
	}
	got["headers"].(map[string]string)["X-Keep"] = "changed"
	got["host"] = "changed"
	after, _ := json.Marshal(config)
	if string(before) != string(after) {
		t.Fatal("compiler aliases source")
	}
	// Shared outbound compiler accepts an explicit typed IR; this is not the
	// production VLESS builder, whose RAW+REALITY boundary stays in place.
	out := minimalOutbound(ir.ProtocolVLESS)
	out.ID = "xhttp-out"
	out.Tag = "xhttp-out"
	out.VLESS.Transport = config
	out.VLESS.Security = security.SecurityConfig{Kind: security.KindNone}
	out.XMUX = input.XMUX
	values, err := compiler.CompileOutbounds([]outbound.OutboundIR{out})
	if err != nil {
		t.Fatal(err)
	}
	got = values[0]["streamSettings"].(map[string]any)["xhttpSettings"].(map[string]any)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("outbound truncated renderer", got)
	}
	conflict := input
	conflict.XMUX.MaxConcurrency = "16-32"
	zero, err := compiler.CompileInbounds([]inbound.InboundIR{input, func() inbound.InboundIR { conflict.ID = "second"; conflict.Tag = "second"; return conflict }()}, nil)
	if err == nil || !errors.Is(err, advanced.ErrRenderXMUX) || !reflect.DeepEqual(zero, compiler.CompiledInbounds{}) {
		t.Fatal("lost XMUX error/zero output", zero, err)
	}
	bad := transport.CloneXHTTPSettings(s)
	bad.Mode = "stream-up"
	config.XHTTP = &bad
	input.Transport = config
	zero, err = compiler.CompileInbounds([]inbound.InboundIR{input}, nil)
	if err == nil || !reflect.DeepEqual(zero, compiler.CompiledInbounds{}) {
		t.Fatal("invalid new field combination produced output", err)
	}
}
