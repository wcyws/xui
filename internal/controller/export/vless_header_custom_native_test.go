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
