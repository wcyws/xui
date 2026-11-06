package export_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	ex "github.com/wcyws/xui/internal/controller/export"
)

func udpHeaderEndpoint(t *testing.T, settings string) ex.PreparedEndpoint {
	t.Helper()
	var value any
	d := json.NewDecoder(strings.NewReader(settings))
	d.UseNumber()
	if err := d.Decode(&value); err != nil {
		t.Fatal(err)
	}
	e := geckoEndpoint(1)
	e.Final["streamSettings"].(map[string]any)["finalmask"] = map[string]any{"udp": []any{map[string]any{"type": "header-custom", "settings": value}}}
	return e
}

func TestHY2UDPHeaderCustomCompleteNative(t *testing.T) {
	const settings = `{"mode":"prefix","client":[{"type":"STR","packet":"雪%41+ ","capture":"lead"},{"rand":4,"randRange":"231-17","capture":"nonce"},{"reuse":"nonce"},{"transform":{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":18446744073709551614},{"u64":1}]}}]}},{"packet":null,"capture":null,"rand":0,"type":null},null],"server":[{"reuse":"nonce"},{"type":"hex","packet":"aB00"},{"transform":{"op":"concat","args":[{"reuse":"lead"},{"type":"base64","bytes":"AP8=","metadata":null}]}}]}`
	e := udpHeaderEndpoint(t, settings)
	got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33713)
	if err != nil || got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil {
		t.Fatal(got, err)
	}
	const expected = `{"inbounds":[{"tag":"socks","listen":"127.0.0.1","port":33713,"protocol":"socks","settings":{"auth":"noauth","udp":true}}],"outbounds":[{"tag":"proxy","protocol":"hysteria","settings":{"version":2,"address":"edge.test","port":33111},"streamSettings":{"network":"hysteria","security":"tls","hysteriaSettings":{"version":2,"auth":" auth:%41:@/?#+ 雪 "},"tlsSettings":{"serverName":"sni.test","alpn":["h3"]},"finalmask":{"udp":[{"type":"header-custom","settings":` + settings + `}]}}}]}`
	decode := func(raw string) any {
		t.Helper()
		var v any
		d := json.NewDecoder(strings.NewReader(raw))
		d.UseNumber()
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if !reflect.DeepEqual(decode(got.Artifact.Content), decode(expected)) {
		t.Fatal(got.Artifact.Content)
	}
	if got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" || !strings.HasSuffix(got.Artifact.Content, "\n") || strings.HasSuffix(got.Artifact.Content, "\n\n") {
		t.Fatal(got.Artifact)
	}
	if !hasReason(got.Rows[0], "runtime_unknown") || got.Rows[0].Reasons[1].Code != "standard_uri_unavailable" || got.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0].type" {
		t.Fatal(got.Rows)
	}
}

func TestHY2UDPHeaderCustomModesKindsAndExactFailures(t *testing.T) {
	for _, raw := range []string{
		`null`, `{}`, `{"mode":null,"client":null,"server":[]}`, `{"mode":"","client":[null,{}]}`,
		`{"mode":"standalone","client":[{"packet":"AP8=","capture":"x"}],"server":[{"reuse":"x"}]}`,
		`{"client":[{"transform":{"op":"be16","args":[{"u64":2,"metadata":""}]}}]}`,
		`{"client":[{"transform":{"op":"be32","args":[{"transform":{"op":"xor32","args":[{"u64":4294967295},{"u64":1}]}}]}}]}`,
		`{"client":[{"type":"base64","packet":"AQI=","capture":"x"},{"transform":{"op":"slice","args":[{"reuse":"x"},{"u64":0},{"u64":1}]}}]}`,
	} {
		e := udpHeaderEndpoint(t, raw)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33713)
		if err != nil || got.Artifact == nil || got.Rows[0].URI != nil {
			t.Fatalf("%s: %+v %v", raw, got, err)
		}
		var config struct {
			Outbounds []struct {
				Stream struct {
					Mask struct {
						UDP []struct{ Settings json.RawMessage }
					} `json:"finalmask"`
				} `json:"streamSettings"`
			}
		}
		if err := json.Unmarshal([]byte(got.Artifact.Content), &config); err != nil {
			t.Fatal(err)
		}
		var want, actual any
		decode := func(s string, p *any) {
			d := json.NewDecoder(strings.NewReader(s))
			d.UseNumber()
			if err := d.Decode(p); err != nil {
				t.Fatal(err)
			}
		}
		decode(raw, &want)
		decode(string(config.Outbounds[0].Stream.Mask.UDP[0].Settings), &actual)
		if !reflect.DeepEqual(actual, want) {
			t.Fatal(actual, want)
		}
		for _, render := range []func([]ex.PreparedEndpoint) (ex.ExportResult, error){ex.ExportRawLinks, ex.ExportBase64} {
			r, err := render([]ex.PreparedEndpoint{e})
			if err != nil || r.Artifact != nil || r.Rows[0].Status != "unsupported" || r.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0].type" {
				t.Fatal(r, err)
			}
		}
	}
	for _, tc := range []struct{ settings, path string }{
		{`[]`, ``}, {`{"mode":"PREFIX"}`, `.mode`}, {`{"mode":1}`, `.mode`},
		{`{"clients":[]}`, `.clients`}, {`{"errors":[]}`, `.errors`}, {`{"client":{}}`, `.client`},
		{`{"client":[[]]}`, `.client[0]`}, {`{"client":[{"delay":null}]}`, `.client[0].delay`},
		{`{"client":[{"unknown":null}]}`, `.client[0].unknown`}, {`{"client":[{"rand":2147483648}]}`, `.client[0].rand`},
		{`{"client":[{"rand":1,"randRange":"0-256"}]}`, `.client[0].randRange`},
		{`{"client":[{"rand":1,"type":"HEX","packet":"gg"}]}`, `.client[0].packet`},
		{`{"client":[{"rand":1,"packet":null}]}`, `.client[0]`},
		{`{"client":[{"capture":"x"}]}`, `.client[0]`},
		{`{"client":[{"reuse":"later"}],"server":[{"packet":[1],"capture":"later"}]}`, `.client[0].reuse`},
		{`{"client":[{"type":"array","packet":[256]}]}`, `.client[0].packet`},
		{`{"client":[{"type":"wat","packet":null}]}`, `.client[0].type`},
		{`{"client":[{"transform":{"op":"be16","args":[{"metadata":"remote_port"}]}}]}`, `.client[0].transform.args[0].metadata`},
		{`{"server":[{"transform":{"op":"be16","args":[{"transform":{"op":"add","args":[{"u64":0},{"metadata":"local_port"}]}}]}}]}`, `.server[0].transform.args[0].transform.args[1].metadata`},
		{`{"client":[{"transform":{"op":"be16","args":[{"metadata":"unknown"}]}}]}`, `.client[0].transform.args[0].metadata`},
		{`{"client":[{"transform":{"op":"be16","args":[{"metadata":1,"u64":1}]}}]}`, `.client[0].transform.args[0].metadata`},
		{`{"client":[{"transform":{"op":"be16","args":[{"metadata":"remote_port","u64":1}]}}]}`, `.client[0].transform.args[0]`},
		{`{"client":[{"transform":{"op":"le64","args":[{"transform":{"op":"add","args":[{"u64":18446744073709551615},{"u64":1}]}}]}}]}`, `.client[0].transform.args[0].transform`},
		{`{"client":[{"transform":{"op":"be16","args":[{"u64":65536}]}}]}`, `.client[0].transform.args[0]`},
		{`{"client":[{"transform":{"op":"be16","args":[{"u64":null}]}}]}`, `.client[0].transform.args[0]`},
		{`{"client":[{"transform":{"op":"slice","args":[{"bytes":[1]},{"u64":0},{"transform":{"op":"add","args":[{"u64":0},{"u64":1}]}}]}}]}`, `.client[0].transform.args[2]`},
		{`{"client":[{"transform":{"op":"add","args":[{"u64":0},{"u64":1}]}}]}`, `.client[0].transform`},
	} {
		t.Run(tc.settings, func(t *testing.T) {
			e := udpHeaderEndpoint(t, tc.settings)
			r, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33713)
			if err != nil || r.Artifact != nil || r.Rows[0].Status != "unsupported" || r.Rows[0].Reasons[1].Code != "unsupported_parameter" || r.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0].settings"+tc.path {
				t.Fatal(r, err)
			}
		})
	}
	for _, status := range []string{"blocked", "unsupported"} {
		e := udpHeaderEndpoint(t, `{}`)
		e.Row.Status = status
		e.Row.Reasons = append(e.Row.Reasons, ex.Reason{Code: "binding_disabled"})
		r, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33713)
		if err != nil || r.Artifact != nil || !reflect.DeepEqual(r.Rows[0], e.Row) {
			t.Fatal(r, err)
		}
	}
}
