package templates

import (
	"encoding/json"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
	"reflect"
	"testing"
)

func TestOrdinaryTemplateSnapshotShapeAndPresence(t *testing.T) {
	for _, tr := range []transport.Config{{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, {Kind: transport.KindXHTTP, XHTTP: &transport.XHTTPSettings{}}, {Kind: transport.KindWS, WS: &transport.WSSettings{}}, {Kind: transport.KindGRPC, GRPC: &transport.GRPCSettings{}}} {
		for _, se := range []security.SecurityConfig{{Kind: security.KindNone}, {Kind: security.KindTLS, TLS: &security.TLSSettings{}}, {Kind: security.KindReality, Reality: &security.RealitySettings{}}} {
			empty, zero := "", uint32(0)
			for _, id := range []*string{nil, &empty} {
				for _, level := range []*uint32{nil, &zero} {
					c := drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: "saved", Protocol: ir.ProtocolVLESS, ProtocolConfig: json.RawMessage(`{"big":18446744073709551615,"order":[2,1]}`)}, VLESS: outbound.VLESSConfig{ID: id, Level: level, Transport: tr, Security: se}}
					d := drafts.Draft{NodeID: "source", Version: 7, Document: drafts.Document{Outbounds: []drafts.OutboundConfig{c}}}
					payload, err := snapshotFrom(d, "saved", 1)
					if err != nil {
						t.Fatal(err)
					}
					got, err := readSnapshot(Template{Payload: payload})
					if err != nil || !reflect.DeepEqual(got.Outbound, c) {
						t.Fatal("typed presence changed", err)
					}
					if supported(ir.ProtocolVLESS) || nodeProtocols(d.Document) != nil {
						t.Fatal("ordinary shared node shape rejected or protocol-only gate opened")
					}
				}
			}
		}
	}
	for _, v := range []outbound.VLESSConfig{{ServiceUUID: "internal", Transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}}, Security: security.SecurityConfig{Kind: security.KindNone}}, {Transport: transport.Config{Kind: transport.KindRaw}, Security: security.SecurityConfig{Kind: security.KindNone}}, {Transport: transport.Config{Kind: transport.KindWS, WS: &transport.WSSettings{}}, Security: security.SecurityConfig{Kind: security.KindTLS}}} {
		if supportedSnapshot(drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{Protocol: ir.ProtocolVLESS}, VLESS: v}) {
			t.Fatal("unsupported shape opened")
		}
	}
	var c drafts.OutboundConfig
	if json.Unmarshal([]byte(`{"protocol":"vless","vless":{"service_uuid":42}}`), &c) == nil {
		t.Fatal("nonstring credential source accepted")
	}
}
func TestOutboundViewRequiredFalseAndLegacyShapes(t *testing.T) {
	id := "saved"
	payload, _ := json.Marshal(OutboundSnapshot{SchemaVersion: OutboundTemplateSchema, Type: "outbound", Version: 1, Outbound: drafts.OutboundConfig{OutboundConfig: ir.OutboundConfig{ID: id, Protocol: ir.ProtocolFreedom}}})
	view, err := templateView(Template{Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(view)
	var wire map[string]any
	json.Unmarshal(b, &wire)
	refs := wire["references"].(map[string]any)
	if len(refs) != 3 || refs["download_dialer_proxy_required"] != false {
		t.Fatal("required false omitted")
	}
	b, _ = json.Marshal(TemplateReferences{DialerProxyRequired: false})
	wire = map[string]any{}
	json.Unmarshal(b, &wire)
	if len(wire) != 1 || wire["dialer_proxy_required"] != false {
		t.Fatal("inbound shape changed")
	}
}
