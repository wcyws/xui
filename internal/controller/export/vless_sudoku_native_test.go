package export_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	ex "github.com/wcyws/xui/internal/controller/export"
)

func vlessSudokuEndpoint(settings any) ex.PreparedEndpoint {
	return ex.PreparedEndpoint{
		Row:       ex.Row{Protocol: "vless", Status: "exportable", Reasons: []ex.Reason{{Code: "runtime_unknown"}}},
		Selection: ex.Selection{Advertised: ex.Advertised{Host: "::1", Port: 34512}, TLS: ex.TLSInput{ServerName: "maple.test"}},
		Final:     map[string]any{"settings": map[string]any{"decryption": "none"}, "streamSettings": map[string]any{"network": "raw", "security": "tls", "finalmask": map[string]any{"tcp": []any{map[string]any{"type": "sudoku", "settings": settings}}}}},
		Member:    map[string]any{"id": "d8152215-6719-4a12-8b70-1e573391af01"}, Path: "compiled.inbounds[2]",
	}
}

func TestVLESSSudokuPreservesWholeSettingsAndOriginalURIBoundary(t *testing.T) {
	for _, settings := range []any{
		nil, map[string]any{},
		map[string]any{"password": " %41+ 枫 ", "ascii": " EntROPY ", "customTable": "ignored", "custom_table": "ignored", "customTables": []any{" X X P P V V V V ", "", "XXPPVVVV"}, "custom_tables": []any{"ignored"}, "paddingMin": json.Number("0"), "paddingMax": json.Number("97"), "padding_min": json.Number("4294967295"), "padding_max": json.Number("31")},
		map[string]any{"password": nil, "ascii": nil, "customTable": nil, "custom_table": "ppvvxxvv", "customTables": []any{}, "custom_tables": []any{nil, "VVXXPPVV"}, "paddingMin": nil, "paddingMax": json.Number("4294967295")},
		map[string]any{"ascii": " PrEFer_AsCII ", "customTables": []any{"ignored pattern"}},
	} {
		e := vlessSudokuEndpoint(settings)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 34513)
		if err != nil || got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil || !hasReason(got.Rows[0], "standard_uri_unavailable") {
			t.Fatal(got, err)
		}
		var actual map[string]any
		d := json.NewDecoder(strings.NewReader(got.Artifact.Content))
		d.UseNumber()
		if err := d.Decode(&actual); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{
			"inbounds":  []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": json.Number("34513"), "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}},
			"outbounds": []any{map[string]any{"tag": "proxy", "protocol": "vless", "settings": map[string]any{"address": "::1", "port": json.Number("34512"), "id": e.Member["id"], "encryption": "none"}, "streamSettings": map[string]any{"network": "raw", "security": "tls", "tlsSettings": map[string]any{"serverName": "maple.test", "fingerprint": "chrome"}, "finalmask": map[string]any{"tcp": []any{map[string]any{"type": "sudoku", "settings": settings}}}}}},
		}
		if !reflect.DeepEqual(actual, want) || !strings.HasSuffix(got.Artifact.Content, "\n") || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" {
			t.Fatal(actual, want)
		}
		for _, render := range []func([]ex.PreparedEndpoint) (ex.ExportResult, error){ex.ExportRawLinks, ex.ExportBase64} {
			raw, err := render([]ex.PreparedEndpoint{e})
			if err != nil || raw.Artifact != nil || raw.Rows[0].URI != nil || raw.Rows[0].Status != "unsupported" || raw.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask" {
				t.Fatal(raw, err)
			}
		}
	}
	// Absence and explicit null have the same Core defaults but distinct wire.
	e := vlessSudokuEndpoint(nil)
	delete(e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)["tcp"].([]any)[0].(map[string]any), "settings")
	got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 34513)
	if err != nil || got.Artifact == nil || strings.Contains(got.Artifact.Content, `"settings": null`) {
		t.Fatal(got, err)
	}
}

func TestVLESSSudokuUsesOriginalTransportSecurityFlowProjection(t *testing.T) {
	for _, network := range []string{"raw", "tcp", "ws", "websocket", "grpc", "xhttp", "splithttp"} {
		for _, security := range []string{"none", "tls", "reality"} {
			e := vlessSudokuEndpoint(nil)
			stream := e.Final["streamSettings"].(map[string]any)
			stream["network"], stream["security"] = network, security
			if security == "none" {
				e.Selection.TLS.ServerName = ""
			}
			if security == "reality" {
				stream["realitySettings"] = map[string]any{"privateKey": "CQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "serverNames": []any{"maple.test"}, "shortIds": []any{""}}
			}
			got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 34513)
			if err != nil || (got.Artifact == nil) != (security == "reality" && (network == "ws" || network == "websocket")) {
				t.Fatal(network, security, got, err)
			}
		}
	}
	for _, flow := range []string{"", "xtls-rprx-vision", "other"} {
		e := vlessSudokuEndpoint(nil)
		e.Member["flow"] = flow
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 34513)
		if err != nil || (got.Artifact == nil) != (flow == "other") {
			t.Fatal(flow, got, err)
		}
	}
}

func TestVLESSSudokuPreciseExclusionsAndNoStatusPromotion(t *testing.T) {
	for _, tc := range []struct {
		path   string
		change func(ex.PreparedEndpoint)
	}{
		{".finalmask.tcp[1].type", func(e ex.PreparedEndpoint) {
			m := e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)
			m["tcp"] = append(m["tcp"].([]any), map[string]any{"type": "fragment"})
		}},
		{".finalmask.udp", func(e ex.PreparedEndpoint) {
			e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)["udp"] = []any{map[string]any{"type": "sudoku"}}
		}},
		{".finalmask.quicParams", func(e ex.PreparedEndpoint) {
			e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)["quicParams"] = map[string]any{"debug": true}
		}},
		{".tlsSettings.alpn", func(e ex.PreparedEndpoint) {
			s := e.Final["streamSettings"].(map[string]any)
			s["network"] = "xhttp"
			s["tlsSettings"] = map[string]any{"alpn": []any{"h3"}}
		}},
		{".rawSettings.header", func(e ex.PreparedEndpoint) {
			e.Final["streamSettings"].(map[string]any)["rawSettings"] = map[string]any{"header": map[string]any{"type": "http"}}
		}},
		{".testseed", func(e ex.PreparedEndpoint) { e.Final["streamSettings"].(map[string]any)["testseed"] = []any{1} }},
		{".finalmask.tcp[0].settings.padding_min", func(e ex.PreparedEndpoint) {
			e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)["tcp"].([]any)[0].(map[string]any)["settings"] = map[string]any{"padding_min": json.Number("4294967296")}
		}},
		{".finalmask.tcp[0].settings.custom_table", func(e ex.PreparedEndpoint) {
			e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)["tcp"].([]any)[0].(map[string]any)["settings"] = map[string]any{"custom_table": "bad"}
		}},
	} {
		e := vlessSudokuEndpoint(nil)
		tc.change(e)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 34513)
		if err != nil || got.Artifact != nil || got.Rows[0].Status != "unsupported" || got.Rows[0].Reasons[1].Path != e.Path+".streamSettings"+tc.path {
			t.Fatal(tc.path, got, err)
		}
	}
	for _, status := range []string{"blocked", "unsupported"} {
		e := vlessSudokuEndpoint(nil)
		e.Row.Status = status
		e.Row.Reasons = append(e.Row.Reasons, ex.Reason{Code: "binding_disabled"})
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 34513)
		if err != nil || got.Artifact != nil || !reflect.DeepEqual(got.Rows[0], e.Row) {
			t.Fatal(got, err)
		}
	}
}
