package export_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	ex "github.com/wcyws/xui/internal/controller/export"
)

func TestVLESSHeaderCustomNativePreservesCompleteSource(t *testing.T) {
	decode := func(raw string) map[string]any {
		t.Helper()
		var v map[string]any
		d := json.NewDecoder(strings.NewReader(raw))
		d.UseNumber()
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	settings := decode(`{"clients":[[{"type":"str","packet":"W15-C1","capture":"lead","delay":"2-1"},{"rand":3,"randRange":"128-127","capture":"nonce"}],[{"reuse":"reply"}]],"servers":[[{"reuse":"nonce"},{"transform":{"op":"concat","args":[{"reuse":"lead"},{"transform":{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":18446744073709551614},{"u64":1}]}}]}}]},"capture":"reply"}]],"errors":[[{"type":"hex","packet":"eF"},{"transform":{"op":"be16","args":[{"metadata":"local_port"}]}}]]}`)
	e := ex.PreparedEndpoint{
		Row:       ex.Row{Protocol: "vless", Status: "exportable", Reasons: []ex.Reason{{Code: "runtime_unknown"}}},
		Selection: ex.Selection{Advertised: ex.Advertised{Host: "127.0.0.1", Port: 38612}, TLS: ex.TLSInput{ServerName: "cedar-w15.xui.test"}},
		Final:     map[string]any{"settings": map[string]any{"decryption": "none"}, "streamSettings": map[string]any{"network": "raw", "security": "tls", "finalmask": map[string]any{"tcp": []any{map[string]any{"type": "header-custom", "settings": settings}}}}},
		Member:    map[string]any{"id": "9d1afc10-caa8-4f60-b4d7-cfe52d295c22"}, Path: "compiled.inbounds[2]",
	}
	got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 38613)
	if err != nil || got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil || !hasReason(got.Rows[0], "standard_uri_unavailable") {
		t.Fatalf("complete native file unavailable: %#v, %v", got, err)
	}
	want := decode(`{
	  "inbounds":[{"tag":"socks","listen":"127.0.0.1","port":38613,"protocol":"socks","settings":{"auth":"noauth","udp":true}}],
	  "outbounds":[{"tag":"proxy","protocol":"vless","settings":{"address":"127.0.0.1","port":38612,"id":"9d1afc10-caa8-4f60-b4d7-cfe52d295c22","encryption":"none"},"streamSettings":{"network":"raw","security":"tls","tlsSettings":{"serverName":"cedar-w15.xui.test","fingerprint":"chrome"},"finalmask":{"tcp":[{"type":"header-custom","settings":{"clients":[[{"type":"str","packet":"W15-C1","capture":"lead","delay":"2-1"},{"rand":3,"randRange":"128-127","capture":"nonce"}],[{"reuse":"reply"}]],"servers":[[{"reuse":"nonce"},{"transform":{"op":"concat","args":[{"reuse":"lead"},{"transform":{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":18446744073709551614},{"u64":1}]}}]}}]},"capture":"reply"}]],"errors":[[{"type":"hex","packet":"eF"},{"transform":{"op":"be16","args":[{"metadata":"local_port"}]}}]]}}]}}}]
	}`)
	if !reflect.DeepEqual(decode(got.Artifact.Content), want) || !strings.HasSuffix(got.Artifact.Content, "\n") || strings.HasSuffix(got.Artifact.Content, "\n\n") || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" {
		t.Fatalf("native content differs: %s", got.Artifact.Content)
	}
	for _, render := range []func([]ex.PreparedEndpoint) (ex.ExportResult, error){ex.ExportRawLinks, ex.ExportBase64} {
		raw, err := render([]ex.PreparedEndpoint{e})
		if err != nil || raw.Artifact != nil || raw.Rows[0].Status != "unsupported" || raw.Rows[0].URI != nil {
			t.Fatalf("standard URI boundary changed: %#v, %v", raw, err)
		}
	}
}

func TestVLESSHeaderCustomScalarAndLengthBoundaries(t *testing.T) {
	const base = "compiled.inbounds[0].streamSettings.finalmask.tcp[0].settings.clients[0][0].transform"
	for _, tc := range []struct {
		name, expr, rejectedPath string
	}{
		{"add max", `{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":18446744073709551614},{"u64":1}]}}]}`, ""},
		{"add overflow", `{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":18446744073709551615},{"u64":1}]}}]}`, ".args[0].transform"},
		{"sub", `{"op":"be16","args":[{"transform":{"op":"sub","args":[{"u64":65536},{"u64":1}]}}]}`, ""},
		{"underflow", `{"op":"le64","args":[{"transform":{"op":"sub","args":[{"u64":0},{"u64":1}]}}]}`, ".args[0].transform"},
		{"and", `{"op":"be16","args":[{"transform":{"op":"and","args":[{"u64":18446744073709551615},{"u64":65535}]}}]}`, ""},
		{"or", `{"op":"le32","args":[{"transform":{"op":"or","args":[{"u64":2147483648},{"u64":2147483647}]}}]}`, ""},
		{"shl", `{"op":"le64","args":[{"transform":{"op":"shl","args":[{"u64":1},{"u64":63}]}}]}`, ""},
		{"shl overflow", `{"op":"le64","args":[{"transform":{"op":"shl","args":[{"u64":2},{"u64":63}]}}]}`, ".args[0].transform"},
		{"shift 64", `{"op":"le64","args":[{"transform":{"op":"shr","args":[{"u64":1},{"u64":64}]}}]}`, ".args[0].transform.args[1]"},
		{"shr", `{"op":"be16","args":[{"transform":{"op":"shr","args":[{"u64":18446744073709551615},{"u64":48}]}}]}`, ""},
		{"xor16 scalar", `{"op":"be16","args":[{"transform":{"op":"xor16","args":[{"u64":65535},{"u64":0}]}}]}`, ""},
		{"xor32 scalar", `{"op":"le32","args":[{"transform":{"op":"xor32","args":[{"u64":4294967295},{"u64":0}]}}]}`, ""},
		{"xor16 width", `{"op":"be16","args":[{"transform":{"op":"xor16","args":[{"u64":65536},{"u64":0}]}}]}`, ".args[0].transform.args[0]"},
		{"xor32 width", `{"op":"le32","args":[{"transform":{"op":"xor32","args":[{"u64":0},{"u64":4294967296}]}}]}`, ".args[0].transform.args[1]"},
		{"xor is not bytes", `{"op":"concat","args":[{"transform":{"op":"xor16","args":[{"u64":1},{"u64":2}]}}]}`, ".args[0]"},
		{"pack width", `{"op":"be16","args":[{"transform":{"op":"add","args":[{"u64":65535},{"u64":1}]}}]}`, ".args[0]"},
		{"scalar arity", `{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":1}]}}]}`, ".args[0].transform.args"},
		{"bytes not u64", `{"op":"le64","args":[{"bytes":[1]}]}`, ".args[0]"},
		{"u64 range", `{"op":"le64","args":[{"u64":18446744073709551616}]}`, ".args[0].u64"},
		{"slice literal", `{"op":"slice","args":[{"bytes":[1,2,3]},{"u64":1},{"u64":2}]}`, ""},
		{"slice folded length", `{"op":"slice","args":[{"bytes":[1,2,3]},{"u64":0},{"transform":{"op":"add","args":[{"u64":1},{"u64":1}]}}]}`, ".args[2]"},
		{"pad literal", `{"op":"pad","args":[{"bytes":[1]},{"u64":2},{"bytes":[0]}]}`, ""},
		{"pad folded length", `{"op":"pad","args":[{"bytes":[1]},{"transform":{"op":"add","args":[{"u64":1},{"u64":1}]}},{"bytes":[0]}]}`, ".args[1]"},
		{"truncate literal", `{"op":"truncate","args":[{"bytes":[1,2]},{"u64":1}]}`, ""},
		{"truncate folded length", `{"op":"truncate","args":[{"bytes":[1,2]},{"transform":{"op":"add","args":[{"u64":0},{"u64":1}]}}]}`, ".args[1]"},
		{"only outer expression is measured", `{"op":"slice","args":[{"transform":{"op":"pad","args":[{"bytes":[1]},{"transform":{"op":"add","args":[{"u64":1},{"u64":1}]}},{"bytes":[0]}]}},{"u64":0},{"u64":1}]}`, ""},
		{"huge slice no allocation", `{"op":"slice","args":[{"bytes":[1]},{"u64":0},{"u64":18446744073709551615}]}`, ".args[1]"},
		{"recursive handshake metadata", `{"op":"le64","args":[{"transform":{"op":"add","args":[{"metadata":"local_port"},{"u64":1}]}}]}`, ".args[0].transform.args[0].metadata"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := headerCustomEndpoint(t, `{"clients":[[{"transform":`+tc.expr+`}]]}`)
			got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 38613)
			if err != nil || len(got.Rows) != 1 {
				t.Fatalf("%#v, %v", got, err)
			}
			if tc.rejectedPath == "" {
				if got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil {
					t.Fatalf("valid fixed Core expression rejected: %#v", got)
				}
				return
			}
			want := base + tc.rejectedPath
			if got.Artifact != nil || got.Rows[0].URI != nil || got.Rows[0].Status != "unsupported" || !reflect.DeepEqual(got.Rows[0].Reasons, []ex.Reason{{Code: "unsupported_parameter", Path: want, Message: got.Rows[0].Reasons[0].Message}}) {
				t.Fatalf("want precise unsupported %s and no partial artifact: %#v", want, got)
			}
		})
	}
}

func headerCustomEndpoint(t *testing.T, settings string) ex.PreparedEndpoint {
	t.Helper()
	var value map[string]any
	d := json.NewDecoder(strings.NewReader(settings))
	d.UseNumber()
	if err := d.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return ex.PreparedEndpoint{
		Row:       ex.Row{Protocol: "vless", Status: "exportable"},
		Selection: ex.Selection{Advertised: ex.Advertised{Host: "127.0.0.1", Port: 38612}},
		Final:     map[string]any{"settings": map[string]any{"decryption": "none"}, "streamSettings": map[string]any{"network": "raw", "security": "none", "finalmask": map[string]any{"tcp": []any{map[string]any{"type": "header-custom", "settings": value}}}}},
		Member:    map[string]any{"id": "67e8199a-fb2a-491a-8f7b-5888e088d730"}, Path: "compiled.inbounds[0]",
	}
}
