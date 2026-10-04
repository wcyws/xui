package compiler_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompilerHysteriaMasqueradeFullRendererAndOutboundBoundary(t *testing.T) {
	var settings transport.HysteriaSettings
	if err := json.Unmarshal([]byte(`{"Version":2,"UDPIdleTimeout":0,"Masquerade":{"Type":"string","Dir":"dir","URL":"url","RewriteHost":false,"Insecure":false,"Content":"body","Headers":{"X-Keep":"original"},"StatusCode":703}}`), &settings); err != nil {
		t.Fatal(err)
	}
	input := hysteria2Inbound()
	input.Clients = nil
	input.Transport = transport.Config{Kind: transport.KindHysteria, Hysteria: &settings}
	before, _ := json.Marshal(input)
	compiled, err := compiler.CompileInbounds([]inbound.InboundIR{input}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := compiled.JSON[0]["streamSettings"].(map[string]any)["hysteriaSettings"].(transport.HysteriaSettingsJSON)
	rendered, err := transport.RenderHysteriaSettings(input.Transport, transport.SideInbound)
	if err != nil || !reflect.DeepEqual(got, rendered) {
		t.Fatal("compiler truncated renderer", err)
	}
	*got.Masquerade.Content = "changed"
	(*got.Masquerade.Headers)["X-Keep"] = "changed"
	after, _ := json.Marshal(input)
	if string(before) != string(after) || *rendered.Masquerade.Content != "body" {
		t.Fatal("compiler aliases source or renderer")
	}
	bad := input
	bad.ID, bad.Tag = "bad-hy2", "bad-hy2"
	copy := transport.CloneHysteriaSettings(settings)
	*copy.Masquerade.Type = "unknown-private-input"
	bad.Transport.Hysteria = &copy
	zero, err := compiler.CompileInbounds([]inbound.InboundIR{input, bad}, nil)
	if err == nil || !errors.Is(err, transport.ErrRenderHysteriaSettings) || !reflect.DeepEqual(zero, compiler.CompiledInbounds{}) || !strings.Contains(err.Error(), "inbound_id=bad-hy2") {
		t.Fatal("lost renderer error or partial output", err)
	}
	if strings.Contains(err.Error(), "private-input") {
		t.Fatal("error leaked input")
	}
	out := minimalOutbound(ir.ProtocolHysteria2)
	out.ID, out.Tag = "original-out", "original-out"
	values, err := compiler.CompileOutbounds([]outbound.OutboundIR{out})
	if err != nil {
		t.Fatal("old unconfigured outbound changed", err)
	}
	old := values[0]["streamSettings"].(map[string]any)["hysteriaSettings"].(transport.HysteriaSettingsJSON)
	if old.Masquerade != nil {
		t.Fatal("unconfigured outbound acquired masquerade")
	}
	badOut := minimalOutbound(ir.ProtocolHysteria2)
	badOut.ID, badOut.Tag = "bad-out", "bad-out"
	badOut.Hysteria2.Transport.Hysteria.Masquerade = &transport.HysteriaMasqueradeSettings{}
	values, err = compiler.CompileOutbounds([]outbound.OutboundIR{out, badOut})
	if err == nil || values != nil || !errors.Is(err, transport.ErrRenderHysteriaSettings) || !strings.Contains(err.Error(), transport.CodeUnsupportedHysteriaMasqueradeSide) {
		t.Fatal("outbound silently consumed masquerade or returned partial", err)
	}
}
