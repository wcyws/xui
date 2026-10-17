package transport

import (
	"encoding/json"
	"reflect"
	"testing"
)

func rawFixture(t *testing.T) RawSettings {
	t.Helper()
	var raw RawSettings
	if err := json.Unmarshal([]byte(`{"AcceptProxyProtocol":false,"Header":{"Type":"http","Request":{"Version":"1.1","Method":" GET ","Path":["/second","","/second"],"Headers":{"Host":["a","b"],"":[]}},"Response":{"Version":"","Status":"0200","Reason":" OK ","Headers":{"X-Test":["one","","one"],"Empty":[]}}}}`), &raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

// Mutate all independently allocated pointers, objects and containers.
func mutateRaw(value reflect.Value) {
	switch value.Kind() {
	case reflect.Pointer:
		if !value.IsNil() {
			mutateRaw(value.Elem())
		}
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			mutateRaw(value.Field(i))
		}
	case reflect.String:
		value.SetString("mutated")
	case reflect.Bool:
		value.SetBool(!value.Bool())
	case reflect.Slice:
		for i := 0; i < value.Len(); i++ {
			mutateRaw(value.Index(i))
		}
	case reflect.Map:
		for _, key := range value.MapKeys() {
			v := value.MapIndex(key)
			if v.Kind() == reflect.Slice && v.Len() > 0 {
				v.Index(0).SetString("mutated")
			}
		}
		value.SetMapIndex(reflect.ValueOf("new"), reflect.ValueOf([]string{"new"}))
	}
}

func TestRAWCompleteWireAndIsolation(t *testing.T) {
	source := rawFixture(t)
	original, _ := json.Marshal(source)
	first, err := RenderRawSettings(Config{Kind: KindRaw, Raw: &source})
	if err != nil {
		t.Fatal(err)
	}
	second, err := RenderRawSettings(Config{Kind: KindRaw, Raw: &source})
	if err != nil {
		t.Fatal(err)
	}
	wire, _ := json.Marshal(first)
	want := `{"acceptProxyProtocol":false,"header":{"type":"http","request":{"version":"1.1","method":" GET ","path":["/second","","/second"],"headers":{"":[],"Host":["a","b"]}},"response":{"version":"","status":"0200","reason":" OK ","headers":{"Empty":[],"X-Test":["one","","one"]}}}}`
	if string(wire) != want {
		t.Fatalf("wire=%s", wire)
	}
	clone := CloneRawSettings(source)
	mutateRaw(reflect.ValueOf(&first).Elem())
	mutateRaw(reflect.ValueOf(&clone).Elem())
	after, _ := json.Marshal(source)
	secondWire, _ := json.Marshal(second)
	if string(after) != string(original) || string(secondWire) != want {
		t.Fatal("result aliases source or second result")
	}
	mutateRaw(reflect.ValueOf(&source).Elem())
	secondWire, _ = json.Marshal(second)
	if string(secondWire) != want {
		t.Fatal("source aliases result")
	}
}

func TestRAWPresenceAndMinimalValidation(t *testing.T) {
	for _, name := range []string{"none", "http"} {
		t.Run(name, func(t *testing.T) {
			raw := rawFixture(t)
			*raw.Header.Type = name
			*raw.Header.Request.Path = []string{}
			*raw.Header.Request.Headers = map[string][]string{}
			wire, err := RenderRawSettings(Config{Kind: KindRaw, Raw: &raw})
			if err != nil {
				t.Fatal(err)
			}
			if wire.Header.Request.Path == nil || *wire.Header.Request.Path == nil || len(*wire.Header.Request.Path) != 0 || wire.Header.Request.Headers == nil || *wire.Header.Request.Headers == nil {
				t.Fatal("explicit empty containers lost")
			}
			var nilPath []string
			var nilMap map[string][]string
			raw.Header.Request.Path = &nilPath
			raw.Header.Request.Headers = &nilMap
			clone := CloneRawSettings(raw)
			if clone.Header.Request.Path == nil || *clone.Header.Request.Path != nil || clone.Header.Request.Headers == nil || *clone.Header.Request.Headers != nil {
				t.Fatal("nil containers changed")
			}
			values := map[string][]string{"Nil": nil, "Empty": {}}
			raw.Header.Request.Headers = &values
			clone = CloneRawSettings(raw)
			if (*clone.Header.Request.Headers)["Nil"] != nil || (*clone.Header.Request.Headers)["Empty"] == nil {
				t.Fatal("nil versus empty header list lost")
			}
			output, err := RenderRawSettings(Config{Kind: KindRaw, Raw: &raw})
			if name == "http" {
				assertRawSettingsError(t, output, err, "config.raw.header.request.headers", CodeRawHeaderValue)
			} else if err != nil || output.Header.Request == nil || (*output.Header.Request.Headers)["Nil"] != nil {
				t.Fatal("none must keep ignored request", err)
			}
		})
	}
	for _, rawText := range []string{`{}`, `{"AcceptProxyProtocol":null,"Header":null}`} {
		var raw RawSettings
		if err := json.Unmarshal([]byte(rawText), &raw); err != nil {
			t.Fatal(err)
		}
		got, _ := RenderRawSettings(Config{Kind: KindRaw, Raw: &raw})
		wire, _ := json.Marshal(got)
		saved, _ := json.Marshal(raw)
		if string(wire) != "{}" || string(saved) != "{}" {
			t.Fatal("absent/null must remain unset")
		}
	}
	for _, typ := range []*string{nil, rawString(""), rawString("HTTP"), rawString("invalid")} {
		raw := RawSettings{Header: &RawHeader{Type: typ}}
		got, err := RenderRawSettings(Config{Kind: KindRaw, Raw: &raw})
		assertRawSettingsError(t, got, err, "config.raw.header.type", CodeRawHeaderType)
	}
	raw := rawFixture(t)
	request := map[string][]string{"bad": nil}
	response := map[string][]string{"bad": nil}
	raw.Header.Request.Headers = &request
	raw.Header.Response.Headers = &response
	report := ValidateTransport(KindRaw, Config{Kind: KindRaw, Raw: &raw})
	if len(report.Findings) != 2 || report.Findings[0].Path != "config.raw.header.request.headers" || report.Findings[1].Path != "config.raw.header.response.headers" {
		t.Fatal(report)
	}
}
func rawString(v string) *string { return &v }
