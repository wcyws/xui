package export_test

import (
	"encoding/json"
	ex "github.com/wcyws/xui/internal/controller/export"
	"reflect"
	"strings"
	"testing"
)

func sudokuEndpoint(settings any) ex.PreparedEndpoint {
	e := geckoEndpoint(768)
	mask := e.Final["streamSettings"].(map[string]any)["finalmask"].(map[string]any)
	mask["udp"] = []any{map[string]any{"type": "sudoku", "settings": settings}}
	return e
}

func TestSudokuNativeCompleteValuesDefaultsAndURIBoundary(t *testing.T) {
	for _, settings := range []any{
		nil, map[string]any{},
		map[string]any{"password": "短", "ascii": " EntROPY ", "customTable": "ignored", "custom_table": "ignored alias", "customTables": []any{" X X P P V V V V ", "", " X X P P V V V V "}, "custom_tables": []any{"ignored alias"}, "paddingMin": json.Number("0"), "paddingMax": json.Number("3"), "padding_min": json.Number("4294967295"), "padding_max": json.Number("200")},
		map[string]any{"password": "", "ascii": " PrEFer_AsCII ", "customTable": "ignored", "custom_tables": []any{"also ignored"}},
		map[string]any{"password": nil, "ascii": nil, "customTable": nil, "customTables": []any{}, "custom_tables": []any{nil, "  "}, "paddingMin": nil},
		map[string]any{"customTable": "", "custom_table": "ppvvxxvv", "customTables": nil, "custom_tables": nil},
	} {
		e := sudokuEndpoint(settings)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
		if err != nil || got.Artifact == nil || got.Rows[0].Status != "exportable" || got.Rows[0].URI != nil {
			t.Fatal(got, err)
		}
		if got.Rows[0].Reasons[1].Code != "standard_uri_unavailable" || got.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0].type" {
			t.Fatal(got.Rows)
		}
		literal := map[string]any{
			"inbounds":  []any{map[string]any{"tag": "socks", "listen": "127.0.0.1", "port": 33425, "protocol": "socks", "settings": map[string]any{"auth": "noauth", "udp": true}}},
			"outbounds": []any{map[string]any{"tag": "proxy", "protocol": "hysteria", "settings": map[string]any{"version": 2, "address": "edge.test", "port": 33111}, "streamSettings": map[string]any{"network": "hysteria", "security": "tls", "hysteriaSettings": map[string]any{"version": 2, "auth": " auth:%41:@/?#+ 雪 "}, "tlsSettings": map[string]any{"serverName": "sni.test", "alpn": []string{"h3"}}, "finalmask": map[string]any{"udp": []any{map[string]any{"type": "sudoku", "settings": settings}}}}}},
		}
		b, _ := json.Marshal(literal)
		var actual, expected any
		json.Unmarshal([]byte(got.Artifact.Content), &actual)
		json.Unmarshal(b, &expected)
		if !reflect.DeepEqual(actual, expected) || !strings.HasSuffix(got.Artifact.Content, "\n") || strings.HasSuffix(got.Artifact.Content, "\n\n") || got.Artifact.Filename != "xui-xray-client.json" || got.Artifact.MediaType != "application/json" {
			t.Fatal(got.Artifact)
		}
		for _, render := range []func([]ex.PreparedEndpoint) (ex.ExportResult, error){ex.ExportRawLinks, ex.ExportBase64} {
			r, err := render([]ex.PreparedEndpoint{e})
			if err != nil || r.Artifact != nil || r.Rows[0].Status != "unsupported" || r.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0].type" {
				t.Fatal(r, err)
			}
		}
	}
}

func TestSudokuNativeConsumedErrorsAndBlocked(t *testing.T) {
	for _, tc := range []struct {
		settings any
		path     string
	}{
		{false, ""}, {[]any{}, ""},
		{map[string]any{"password": 3}, ".password"},
		{map[string]any{"ascii": "invalid"}, ".ascii"},
		{map[string]any{"customTable": "xppvvvvv"}, ".customTable"},
		{map[string]any{"customTable": "", "custom_table": "bad"}, ".custom_table"},
		{map[string]any{"customTables": []any{"", "bad"}}, ".customTables[1]"},
		{map[string]any{"customTables": []any{}, "custom_tables": []any{"bad"}}, ".custom_tables[0]"},
		{map[string]any{"ascii": "ascii", "custom_tables": []any{false}}, ".custom_tables[0]"},
		{map[string]any{"customTables": "bad"}, ".customTables"},
		{map[string]any{"paddingMin": json.Number("4294967296")}, ".paddingMin"},
		{map[string]any{"paddingMax": -1}, ".paddingMax"},
		{map[string]any{"padding_min": json.Number("1e0")}, ".padding_min"},
		{map[string]any{"padding_max": "1"}, ".padding_max"},
		{map[string]any{"unknown": nil}, ".unknown"},
	} {
		e := sudokuEndpoint(tc.settings)
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
		if err != nil || got.Artifact != nil || got.Rows[0].Status != "unsupported" || got.Rows[0].Reasons[1].Path != e.Path+".streamSettings.finalmask.udp[0].settings"+tc.path {
			t.Fatal(tc, got, err)
		}
	}
	for _, status := range []string{"blocked", "unsupported"} {
		e := sudokuEndpoint(nil)
		e.Row.Status = status
		e.Row.Reasons = append(e.Row.Reasons, ex.Reason{Code: "binding_disabled"})
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
		if err != nil || got.Artifact != nil || !reflect.DeepEqual(got.Rows[0], e.Row) {
			t.Fatal(got, err)
		}
	}
	for _, field := range []string{"tcp", "quicParams", "udp", "alpn"} {
		e := sudokuEndpoint(nil)
		stream := e.Final["streamSettings"].(map[string]any)
		mask := stream["finalmask"].(map[string]any)
		switch field {
		case "tcp":
			mask[field] = []any{map[string]any{"type": "fragment"}}
		case "quicParams":
			mask[field] = map[string]any{"debug": true}
		case "udp":
			mask[field] = append(mask[field].([]any), map[string]any{"type": "noise"})
		case "alpn":
			stream["tlsSettings"] = map[string]any{"alpn": []any{"h2"}}
		}
		got, err := ex.ExportXrayClientJSON([]ex.PreparedEndpoint{e}, 33425)
		if err != nil || got.Artifact != nil || got.Rows[0].Status != "unsupported" {
			t.Fatal(field, got, err)
		}
	}
}
