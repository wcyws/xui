package export_test

import (
	"encoding/json"
	ex "github.com/wcyws/xui/internal/controller/export"
	"reflect"
	"strings"
	"testing"
)

func TestMkcpLegacySingleNativeOriginalValues(t *testing.T) {
	e := geckoEndpoint(768)
	e.Final["protocol"] = "hysteria"
	udp := []any{map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": nil, "value": "霜"}}}
	e.Final["streamSettings"].(map[string]any)["finalmask"] = map[string]any{"udp": udp}
	got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
	if err != nil || got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil {
		t.Fatal(got, err)
	}
	const literal = `{"inbounds":[{"tag":"socks","listen":"127.0.0.1","port":33425,"protocol":"socks","settings":{"auth":"noauth","udp":true}}],"outbounds":[{"tag":"proxy","protocol":"hysteria","settings":{"version":2,"address":"edge.test","port":33111},"streamSettings":{"network":"hysteria","security":"tls","hysteriaSettings":{"version":2,"auth":" auth:%41:@/?#+ 雪 "},"tlsSettings":{"serverName":"sni.test","alpn":["h3"]},"finalmask":{"udp":[{"type":"mkcp-legacy","settings":{"header":null,"value":"霜"}}]}}}]}`
	var actual, expected any
	if err = json.Unmarshal([]byte(got.Artifact.Content), &actual); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal([]byte(literal), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" || !strings.HasSuffix(got.Artifact.Content, "\n") || strings.HasSuffix(got.Artifact.Content, "\n\n") {
		t.Fatal(got.Artifact)
	}
}

func TestMkcpLegacyPinnedHeaderDNSQualification(t *testing.T) {
	name254 := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 62)
	for _, tc := range []struct {
		name   string
		member map[string]any
		bad    string
	}{
		{"absent", map[string]any{"type": "mkcp-legacy"}, ""},
		{"null", map[string]any{"type": "mkcp-legacy", "settings": nil}, ""},
		{"empty", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{}}, ""},
		{"original", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "", "value": ""}}, ""},
		{"AES whitespace", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"value": " "}}, ""},
		{"DNS default", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "DnS", "value": nil}}, ""},
		{"DNS 63 label", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": strings.Repeat("a", 63)}}, ""},
		{"DNS 64 label", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": strings.Repeat("a", 64)}}, ".settings.value"},
		{"DNS 254 name", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": name254}}, ""},
		{"DNS 255 offset panic", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": name254 + "d"}}, ".settings.value"},
		{"Unicode 63 bytes", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": strings.Repeat("雪", 21)}}, ""},
		{"Unicode 66 bytes", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": strings.Repeat("雪", 22)}}, ".settings.value"},
		{"escaped dot", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": `leaf\.雪..example`}}, ""},
		{"escaped slash", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": `leaf\\.example`}}, ""},
		{"trailing slash", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": `leaf\`}}, ""},
		{"empty labels", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dns", "value": "..a.."}}, ""},
		{"spaced header", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": " dns"}}, ".settings.header"},
		{"unknown header", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "none"}}, ".settings.header"},
		{"boolean settings", map[string]any{"type": "mkcp-legacy", "settings": false}, ".settings"},
		{"array settings", map[string]any{"type": "mkcp-legacy", "settings": []any{}}, ".settings"},
		{"header type", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": 1}}, ".settings.header"},
		{"value type", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "dtls", "value": false}}, ".settings.value"},
		{"unknown settings", map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"unknown": nil}}, ".settings.unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := geckoEndpoint(768)
			e.Final["protocol"] = "hysteria"
			udp := []any{tc.member}
			e.Final["streamSettings"].(map[string]any)["finalmask"] = map[string]any{"udp": udp}
			before, err := json.Marshal(e.Final)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
			if err != nil {
				t.Fatal(err)
			}
			if tc.bad != "" {
				if got.Artifact != nil || got.Rows[0].URI != nil || got.Rows[0].Status != "unsupported" || got.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0]"+tc.bad {
					t.Fatal(got)
				}
			} else {
				if got.Artifact == nil || got.Rows[0].URI != nil || got.Rows[0].Status != "exportable" {
					t.Fatal(got)
				}
				var config map[string]any
				if err = json.Unmarshal([]byte(got.Artifact.Content), &config); err != nil {
					t.Fatal(err)
				}
				actual := config["outbounds"].([]any)[0].(map[string]any)["streamSettings"].(map[string]any)["finalmask"]
				var wanted any
				b, _ := json.Marshal(map[string]any{"udp": udp})
				if err = json.Unmarshal(b, &wanted); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(actual, wanted) {
					t.Fatal(actual, wanted)
				}
			}
			after, err := json.Marshal(e.Final)
			if err != nil || string(before) != string(after) {
				t.Fatal("source mutated", err)
			}
		})
	}
	for _, header := range []string{"DtLs", "sRtP", "UtP", "WeChAt", "WiReGuArD"} {
		e := geckoEndpoint(768)
		e.Final["protocol"] = "hysteria"
		e.Final["streamSettings"].(map[string]any)["finalmask"] = map[string]any{"udp": []any{map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": header, "value": " ignored but preserved 雪 "}}}}
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
		if err != nil || got.Artifact == nil || !strings.Contains(got.Artifact.Content, header) || !strings.Contains(got.Artifact.Content, " ignored but preserved 雪 ") {
			t.Fatal(header, got, err)
		}
	}
}
