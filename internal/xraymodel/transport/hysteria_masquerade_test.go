package transport

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestHysteriaMasqueradePresenceAndWireJSON(t *testing.T) {
	tests := []struct{ name, authored, persisted, wire string }{
		{"absent", `{"Version":2,"UDPIdleTimeout":0}`, `{"Version":2,"UDPIdleTimeout":0}`, `{"version":2,"udpIdleTimeout":60}`},
		{"null", `{"Version":2,"UDPIdleTimeout":0,"Masquerade":null}`, `{"Version":2,"UDPIdleTimeout":0}`, `{"version":2,"udpIdleTimeout":60}`},
		{"empty object", `{"Version":2,"UDPIdleTimeout":0,"Masquerade":{}}`, `{"Version":2,"UDPIdleTimeout":0,"Masquerade":{}}`, `{"version":2,"udpIdleTimeout":60,"masquerade":{}}`},
		{"null fields", `{"Version":2,"UDPIdleTimeout":0,"Masquerade":{"Type":null,"Dir":null,"URL":null,"RewriteHost":null,"Insecure":null,"Content":null,"Headers":null,"StatusCode":null}}`, `{"Version":2,"UDPIdleTimeout":0,"Masquerade":{}}`, `{"version":2,"udpIdleTimeout":60,"masquerade":{}}`},
		{"explicit zero values", `{"Version":2,"UDPIdleTimeout":0,"Masquerade":{"Type":"","Dir":"","URL":"","RewriteHost":false,"Insecure":false,"Content":"","Headers":{},"StatusCode":0}}`, `{"Version":2,"UDPIdleTimeout":0,"Masquerade":{"Type":"","Dir":"","URL":"","RewriteHost":false,"Insecure":false,"Content":"","Headers":{},"StatusCode":0}}`, `{"version":2,"udpIdleTimeout":60,"masquerade":{"type":"","dir":"","url":"","rewriteHost":false,"insecure":false,"content":"","headers":{},"statusCode":0}}`},
		{"all fields", `{"Version":2,"UDPIdleTimeout":2,"Masquerade":{"Type":"StRiNg","Dir":"relative/site","URL":"https://example.test/keep","RewriteHost":true,"Insecure":false,"Content":" hello\n","Headers":{"X-Authored":"keep"},"StatusCode":703}}`, `{"Version":2,"UDPIdleTimeout":2,"Masquerade":{"Type":"StRiNg","Dir":"relative/site","URL":"https://example.test/keep","RewriteHost":true,"Insecure":false,"Content":" hello\n","Headers":{"X-Authored":"keep"},"StatusCode":703}}`, `{"version":2,"udpIdleTimeout":2,"masquerade":{"type":"StRiNg","dir":"relative/site","url":"https://example.test/keep","rewriteHost":true,"insecure":false,"content":" hello\n","headers":{"X-Authored":"keep"},"statusCode":703}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var settings HysteriaSettings
			if err := json.Unmarshal([]byte(tc.authored), &settings); err != nil {
				t.Fatal(err)
			}
			before, err := json.Marshal(settings)
			if err != nil || string(before) != tc.persisted {
				t.Fatalf("persisted JSON = %s, %v", before, err)
			}
			got, err := RenderHysteriaSettings(Config{Kind: KindHysteria, Hysteria: &settings}, SideInbound)
			if err != nil {
				t.Fatal(err)
			}
			wire, err := json.Marshal(got)
			if err != nil || string(wire) != tc.wire {
				t.Fatalf("wire JSON = %s, %v", wire, err)
			}
			after, _ := json.Marshal(settings)
			if string(after) != string(before) {
				t.Fatal("renderer changed authored input")
			}
		})
	}
	for _, value := range []string{"1.5", "2147483648"} {
		var settings HysteriaSettings
		if err := json.Unmarshal([]byte(`{"Masquerade":{"StatusCode":`+value+`}}`), &settings); err == nil {
			t.Fatalf("int32 accepted %s", value)
		}
	}
}

func TestHysteriaMasqueradeCloneAndRepeatedRendererIsolation(t *testing.T) {
	var settings HysteriaSettings
	if err := json.Unmarshal([]byte(`{"Version":2,"Masquerade":{"Type":"string","Dir":"dir","URL":"url","RewriteHost":false,"Insecure":false,"Content":"body","Headers":{"X-Keep":"original"},"StatusCode":200}}`), &settings); err != nil {
		t.Fatal(err)
	}
	clone := CloneHysteriaSettings(settings)
	first, err := RenderHysteriaSettings(Config{Kind: KindHysteria, Hysteria: &settings}, SideInbound)
	if err != nil {
		t.Fatal(err)
	}
	second, err := RenderHysteriaSettings(Config{Kind: KindHysteria, Hysteria: &settings}, SideInbound)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("repeated renderer differs", err)
	}
	before, _ := json.Marshal(settings)
	m := first.Masquerade
	*m.Type, *m.Dir, *m.URL, *m.Content = "404", "changed", "changed", "changed"
	*m.RewriteHost, *m.Insecure, *m.StatusCode = true, true, 999
	(*m.Headers)["X-Keep"] = "changed"
	after, _ := json.Marshal(settings)
	if string(before) != string(after) || !reflect.DeepEqual(second.Masquerade, renderHysteriaMasquerade(clone.Masquerade)) {
		t.Fatal("renderer aliases source or another render")
	}
	*clone.Masquerade.Content = "clone changed"
	(*clone.Masquerade.Headers)["X-Keep"] = "clone changed"
	after, _ = json.Marshal(settings)
	if string(before) != string(after) {
		t.Fatal("clone aliases input")
	}
	for _, headers := range []map[string]string{nil, {}} {
		original := HysteriaSettings{Masquerade: &HysteriaMasqueradeSettings{Headers: &headers}}
		copy := CloneHysteriaSettings(original)
		if !reflect.DeepEqual(copy, original) || copy.Masquerade == original.Masquerade || copy.Masquerade.Headers == original.Masquerade.Headers {
			t.Fatal("clone lost nil/empty map presence or aliases pointers")
		}
	}
}

func TestHysteriaMasqueradeValidationAndSide(t *testing.T) {
	tests := []struct{ authored, code, path string }{
		{`{"Type":"unsupported-private-input"}`, CodeUnsupportedHysteriaMasqueradeType, "type"},
		{`{"Type":"file"}`, CodeMissingHysteriaMasqueradeDir, "dir"},
		{`{"Type":"proxy","URL":"https://private-input/%zz"}`, CodeInvalidHysteriaMasqueradeURL, "url"},
		{`{"Type":"proxy","URL":"relative/private-input"}`, CodeInvalidHysteriaMasqueradeURL, "url"},
		{`{"Type":"string","Content":"private-input","StatusCode":99}`, CodeInvalidHysteriaMasqueradeStatus, "statusCode"},
	}
	for _, tc := range tests {
		var m HysteriaMasqueradeSettings
		if err := json.Unmarshal([]byte(tc.authored), &m); err != nil {
			t.Fatal(err)
		}
		got, err := RenderHysteriaSettings(Config{Kind: KindHysteria, Hysteria: &HysteriaSettings{Version: 2, Masquerade: &m}}, SideInbound)
		assertHysteriaSettingsError(t, got, err, SideInbound, "config.hysteria.masquerade."+tc.path, tc.code)
		if strings.Contains(err.Error(), "private-input") {
			t.Fatal("error leaked input")
		}
	}
	for _, authored := range []string{`{}`, `{"Type":"404","StatusCode":-1}`, `{"Type":"FiLe","Dir":"relative/dir"}`, `{"Type":"PrOxY","URL":"https://example.test"}`, `{"Type":"string"}`, `{"Type":"string","StatusCode":0}`, `{"Type":"string","StatusCode":100}`, `{"Type":"string","StatusCode":204}`, `{"Type":"string","StatusCode":304}`, `{"Type":"string","StatusCode":999}`} {
		var m HysteriaMasqueradeSettings
		if err := json.Unmarshal([]byte(authored), &m); err != nil {
			t.Fatal(err)
		}
		if _, err := RenderHysteriaSettings(Config{Kind: KindHysteria, Hysteria: &HysteriaSettings{Version: 2, Masquerade: &m}}, SideInbound); err != nil {
			t.Fatalf("valid authored input rejected: %s: %v", authored, err)
		}
	}
	config := Config{Kind: KindHysteria, Hysteria: &HysteriaSettings{Version: 2, Masquerade: &HysteriaMasqueradeSettings{}}}
	got, err := RenderHysteriaSettings(config, SideOutbound)
	assertHysteriaSettingsError(t, got, err, SideOutbound, "config.hysteria.masquerade", CodeUnsupportedHysteriaMasqueradeSide)
	got, err = RenderHysteriaSettings(config, Side("bad"))
	assertHysteriaSettingsError(t, got, err, Side("bad"), "side", CodeUnsupportedHysteriaSide)
	config.Hysteria.Version = 1
	got, err = RenderHysteriaSettings(config, SideOutbound)
	assertHysteriaSettingsError(t, got, err, SideOutbound, "config.hysteria.version", CodeUnsupportedHysteriaVersion)
}
