package export_test

import (
	"encoding/json"
	ex "github.com/wcyws/xui/internal/controller/export"
	"reflect"
	"strings"
	"testing"
)

func TestGeckoNativePreservesFieldsAndURIBoundary(t *testing.T) {
	for _, size := range []any{json.Number("768"), "640-1152", "1536-960", "2048"} {
		e := geckoEndpoint(size)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33112)
		if err != nil || got.Artifact == nil || got.Rows[0].URI != nil || got.Rows[0].Status != "exportable" {
			t.Fatal(got, err)
		}
		if got.Rows[0].Reasons[0].Code != "runtime_unknown" || got.Rows[0].Reasons[1].Code != "standard_uri_unavailable" {
			t.Fatal(got.Rows)
		}
		var value map[string]any
		d := json.NewDecoder(strings.NewReader(got.Artifact.Content))
		d.UseNumber()
		if err := d.Decode(&value); err != nil {
			t.Fatal(err)
		}
		expected := map[string]any{
			"inbounds":  []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": json.Number("33112"), "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}},
			"outbounds": []any{map[string]any{"tag": "proxy", "protocol": "hysteria", "settings": map[string]any{"version": json.Number("2"), "address": "edge.test", "port": json.Number("33111")}, "streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": json.Number("2"), "auth": " auth:%41:@/?#+ 雪 "}, "tlsSettings": map[string]any{"serverName": "sni.test", "alpn": []any{"h3"}}, "finalmask": map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": " psk:%41+ 雪 ", "packetSize": size}}}}}}},
		}
		if !reflect.DeepEqual(value, expected) {
			t.Fatalf("native mismatch: %s", got.Artifact.Content)
		}
		for _, renderer := range []func([]ex.PreparedEndpoint) (ex.ExportResult, error){ex.ExportRawLinks, ex.ExportBase64} {
			raw, err := renderer([]ex.PreparedEndpoint{e})
			if err != nil || raw.Artifact != nil || raw.Rows[0].Status != "unsupported" || raw.Rows[0].Reasons[1].Path != "compiled.inbounds[2].streamSettings.finalmask.udp[0].settings.packetSize" {
				t.Fatal(raw, err)
			}
		}
	}
}

func TestGeckoNativeKeepsBlockedAndRejectsUnsupported(t *testing.T) {
	for _, size := range []any{0, -1, "0", "-1", "1-2049", "2049-1", "0-768", "1-2-3", 1.5, nil} {
		e := geckoEndpoint(size)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33112)
		// Numeric zero is the existing standard Salamander branch.
		if size == 0 {
			if err != nil || got.Artifact == nil || got.Rows[0].URI == nil {
				t.Fatal(got, err)
			}
			continue
		}
		if err != nil || got.Artifact != nil || got.Rows[0].Status != "unsupported" {
			t.Fatal(size, got, err)
		}
	}
	for _, status := range []string{"blocked", "unsupported"} {
		e := geckoEndpoint(768)
		e.Row.Status = status
		e.Row.Reasons = append(e.Row.Reasons, ex.Reason{Code: "binding_disabled"})
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33112)
		if err != nil || got.Artifact != nil || got.Rows[0].Status != status || !reflect.DeepEqual(got.Rows[0], e.Row) {
			t.Fatal(got, err)
		}
	}
	for _, field := range []string{"quicParams", "tcp", "alpn", "setting", "udp"} {
		e := geckoEndpoint(768)
		s := e.Final["streamSettings"].(map[string]any)
		m := s["finalmask"].(map[string]any)
		switch field {
		case "tcp":
			m[field] = []any{map[string]any{"type": "fragment"}}
		case "quicParams":
			m[field] = map[string]any{"udpHop": map[string]any{"ports": "443-445"}}
		case "alpn":
			s["tlsSettings"] = map[string]any{"alpn": []any{"h2"}}
		case "setting":
			m["udp"].([]any)[0].(map[string]any)["settings"].(map[string]any)["other"] = 1
		case "udp":
			m["udp"] = append(m["udp"].([]any), map[string]any{"type": "salamander"})
		}
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33112)
		if err != nil || got.Artifact != nil || got.Rows[0].Status != "unsupported" {
			t.Fatal(field, got, err)
		}
	}
}
func geckoEndpoint(size any) ex.PreparedEndpoint {
	return ex.PreparedEndpoint{Row: ex.Row{Protocol: "hysteria", Status: "exportable", Reasons: []ex.Reason{{Code: "runtime_unknown"}}}, Selection: ex.Selection{Advertised: ex.Advertised{Host: "edge.test", Port: 33111}, TLS: ex.TLSInput{ServerName: "sni.test"}}, Path: "compiled.inbounds[2]", Member: map[string]any{"auth": " auth:%41:@/?#+ 雪 "}, Final: map[string]any{"settings": map[string]any{"version": 2}, "streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": "wrong transport auth", "masquerade": "server only"}, "finalmask": map[string]any{"udp": []any{map[string]any{"type": "salamander", "settings": map[string]any{"password": " psk:%41+ 雪 ", "packetSize": size}}}}}}}
}
