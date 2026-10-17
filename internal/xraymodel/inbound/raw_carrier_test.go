package inbound

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRAWCarrierBuilderAndCopyIsolation(t *testing.T) {
	t.Run("builder", func(t *testing.T) {
		raw := rawCarrierFixture(t)
		source := newVLESSInbound(transport.Config{Kind: transport.KindRaw, Raw: raw}, security.SecurityConfig{Kind: security.KindNone}, json.RawMessage(`{"decryption":"none"}`))
		assertRawDetached(t, raw, func() *transport.RawSettings {
			got, err := BuildVLESSInboundIR(source, nil)
			if err != nil {
				t.Fatal(err)
			}
			return got.Transport.Raw
		})
	})
	for _, protocol := range []ir.ProtocolKind{ir.ProtocolVLESS, ir.ProtocolHysteria2} {
		t.Run(string(protocol), func(t *testing.T) {
			raw := rawCarrierFixture(t)
			source := InboundConfig{Protocol: protocol, Transport: transport.Config{Kind: transport.KindRaw, Raw: raw}}
			assertRawDetached(t, raw, func() *transport.RawSettings {
				got, err := CreateInbound("node", CreateInput{Source: source, ID: "copy", Port: 443})
				if err != nil {
					t.Fatal(err)
				}
				return got.Transport.Raw
			})
		})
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
