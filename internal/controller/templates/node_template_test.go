package templates

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestNodeSnapshotPreservesWholeTypedDocumentAndInactiveArms(t *testing.T) {
	for _, raw := range []drafts.RawPatch{{}, {Value: json.RawMessage("null")}, {Present: true, Value: json.RawMessage("null")}, {Present: true, Value: json.RawMessage(`{"max":18446744073709551615,"order":[2,1]}`)}} {
		max := int64(9223372036854775807)
		zero := false
		d := drafts.EmptyDocument()
		d.RawPatch = raw
		d.Inbounds = []drafts.InboundConfig{{ID: "in", Tag: "tag", Protocol: ir.ProtocolVLESS, ProfileRefs: []ir.ProfileRef{{}}, UIOnlyFields: map[string]string{"witness": "secret"}, ProtocolConfig: json.RawMessage(`{"max":18446744073709551615,"null":null}`), Transport: transport.Config{XHTTP: &transport.XHTTPSettings{ScMaxBufferedPosts: &max, NoSSEHeader: &zero}}, Sockopt: advanced.SockoptConfig{DialerProxy: "out-tag"}}}
		d.Outbounds = []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "out", Tag: "out-tag", Protocol: ir.ProtocolFreedom, DependencyOutboundID: "dependency"}}}
		d.Outbounds[0].VLESS.ServiceUUID = "inactive-secret"
		payload, err := nodeSnapshotFrom(drafts.Draft{NodeID: "source", Version: 7, Document: d}, 1)
		if err != nil {
			t.Fatal(err)
		}
		snap, err := readNodeSnapshot(Template{Payload: payload})
		if err != nil {
			t.Fatal(err)
		}
		canonical, _ := json.Marshal(d)
		var expected drafts.Document
		json.Unmarshal(canonical, &expected)
		if !reflect.DeepEqual(snap.Document, expected) {
			t.Fatal("whole typed document lost values")
		}
		view, err := nodeTemplateView(Template{ID: "template", Name: "n", Payload: payload})
		if err != nil {
			t.Fatal(err)
		}
		wire, _ := json.Marshal(view)
		var fields map[string]json.RawMessage
		json.Unmarshal(wire, &fields)
		if len(fields) != 10 || strings.Contains(string(wire), "inactive-secret") || strings.Contains(string(wire), "witness") || strings.Contains(string(wire), "protocol\"") {
			t.Fatal("unsafe node view", string(wire))
		}
		d.Outbounds[0].Protocol = ir.ProtocolVLESS
		if _, err = nodeSnapshotFrom(drafts.Draft{Document: d}, 1); err == nil {
			t.Fatal("internal VLESS accepted")
		}
	}
	for _, payload := range []string{`{"schema_version":"xui-node-template/v1","type":"node","version":1,"document":null}`, `{"schema_version":"bad","type":"node","version":1}`, `{`} {
		if _, err := readNodeSnapshot(Template{Payload: []byte(payload)}); err == nil {
			t.Fatal("bad snapshot accepted")
		}
	}
}
