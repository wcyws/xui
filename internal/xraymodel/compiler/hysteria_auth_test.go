package compiler_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCompilerHysteriaAuthSideAndIdentity(t *testing.T) {
	in := hysteria2Inbound()
	in.Clients = []inbound.ClientIR{{ID: "auth-client", Hysteria2Auth: "managed-client-auth"}}
	in.Transport.Hysteria.Auth = "upstream-only"
	identities := []compiler.ClientStatIdentity{{ClientID: in.Clients[0].ID, XrayUserStatIdentity: "stable-stat@example.test"}}
	base := in
	copySettings := *in.Transport.Hysteria
	copySettings.Auth = ""
	base.Transport.Hysteria = &copySettings
	before, err := compiler.CompileInbounds([]inbound.InboundIR{base}, identities)
	if err != nil {
		t.Fatal(err)
	}
	got, err := compiler.CompileInbounds([]inbound.InboundIR{in}, identities)
	if err != nil || !reflect.DeepEqual(got, before) {
		t.Fatal("shared transport Auth changed inbound clients/maps", err)
	}
	out := minimalOutbound(ir.ProtocolHysteria2)
	out.ID, out.Tag = "auth-out", "auth-out"
	out.Hysteria2.Transport.Hysteria.Auth = " raw upstream "
	values, err := compiler.CompileOutbounds([]outbound.OutboundIR{out})
	if err != nil {
		t.Fatal(err)
	}
	wire := values[0]["streamSettings"].(map[string]any)["hysteriaSettings"].(transport.HysteriaSettingsJSON)
	if wire.Auth != " raw upstream " {
		t.Fatal("outbound compiler lost Auth")
	}
	data, _ := json.Marshal(values)
	if !json.Valid(data) {
		t.Fatal("invalid wire")
	}
	out.Hysteria2.Transport.Hysteria.Masquerade = &transport.HysteriaMasqueradeSettings{}
	values, err = compiler.CompileOutbounds([]outbound.OutboundIR{out})
	if err == nil || values != nil {
		t.Fatal("Auth bypassed original outbound masquerade rejection")
	}
}
