package outbound

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRAWCarrierBuilderAndInactiveCopyIsolation(t *testing.T) {
	for _, ordinary := range []bool{false, true} {
		t.Run(map[bool]string{false: "internal", true: "ordinary"}[ordinary], func(t *testing.T) {
			source := newVLESSOutbound()
			raw := rawCarrierFixture(t)
			source.VLESS.Transport.Raw = raw
			if ordinary {
				id := "ordinary-remote"
				source.VLESS.ID = &id
				source.VLESS.ServiceUUID = ""
			}
			assertRawDetached(t, raw, func() *transport.RawSettings {
				got, err := BuildVLESSOutboundIR(source)
				if err != nil {
					t.Fatal(err)
				}
				return got.VLESS.Transport.Raw
			})
		})
	}
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolFreedom, ir.ProtocolBlackhole, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolHysteria2, ir.ProtocolWireGuard} {
		t.Run(string(protocol), func(t *testing.T) {
			raw := rawCarrierFixture(t)
			source := OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: protocol}, VLESS: VLESSConfig{Transport: transport.Config{Kind: transport.KindRaw, Raw: raw}}}
			assertRawDetached(t, raw, func() *transport.RawSettings {
				got, err := CreateOutbound("node", CreateInput{Source: source, ID: "copy", Tag: "copy"})
				if err != nil {
					t.Fatal(err)
				}
				return got.VLESS.Transport.Raw
			})
		})
	}
	source := OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: ir.ProtocolVLESS}}
	if _, err := CreateOutbound("node", CreateInput{Source: source, ID: "copy", Tag: "copy"}); err == nil {
		t.Fatal("RAW clone must not open VLESS Copy protocol")
	}
}

func rawCarrierFixture(t *testing.T) *transport.RawSettings {
	t.Helper()
	var r transport.RawSettings
	if err := json.Unmarshal([]byte(`{"AcceptProxyProtocol":false,"Header":{"Type":"http","Request":{"Version":"1.1","Method":"GET","Path":["/b","/a"],"Headers":{"A":["a","b"],"Empty":[]}},"Response":{"Version":"1.0","Status":"201","Reason":"Stored","Headers":{"B":["c","d"]}}}}`), &r); err != nil {
		t.Fatal(err)
	}
	return &r
}
func mutateRawCarrier(r *transport.RawSettings) {
	*r.AcceptProxyProtocol = true
	*r.Header.Type = "none"
	*r.Header.Request.Version = "2"
	*r.Header.Request.Method = "POST"
	(*r.Header.Request.Path)[0] = "/changed"
	(*r.Header.Request.Headers)["A"][0] = "changed"
	(*r.Header.Request.Headers)["New"] = []string{"new"}
	*r.Header.Response.Version = "2"
	*r.Header.Response.Status = "500"
	*r.Header.Response.Reason = "Changed"
	(*r.Header.Response.Headers)["B"][0] = "changed"
}
func assertRawDetached(t *testing.T, source *transport.RawSettings, produce func() *transport.RawSettings) {
	t.Helper()
	before, _ := json.Marshal(source)
	first, second := produce(), produce()
	mutateRawCarrier(first)
	after, _ := json.Marshal(source)
	other, _ := json.Marshal(second)
	if string(before) != string(after) || string(before) != string(other) {
		t.Fatal("RAW carrier source/outputs alias")
	}
	mutateRawCarrier(source)
	other, _ = json.Marshal(second)
	if string(before) != string(other) {
		t.Fatal("source aliases output")
	}
}
