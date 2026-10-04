package transport

import (
	"encoding/json"
	"reflect"
	"testing"
)

const fullXHTTPAuthored = `{"Host":"xhttp.example.test","Path":"authored/path?keep=yes","Mode":"packet-up","Headers":{"X-Authored":"kept"},"XPaddingBytes":"128-64","XPaddingObfsMode":true,"XPaddingKey":"padding1859","XPaddingHeader":"X-Padding1859","XPaddingPlacement":"header","XPaddingMethod":"tokenish","SessionIDPlacement":"cookie","SessionIDKey":"session1859","SessionIDTable":"Base62","SessionIDLength":"8-7","SeqPlacement":"query","SeqKey":"seq1859","UplinkDataPlacement":"header","UplinkDataKey":"X-Data1859","UplinkHTTPMethod":"gEt","UplinkChunkSize":2048,"NoGRPCHeader":false,"NoSSEHeader":true,"ScMaxEachPostBytes":1000000,"ScMinPostsIntervalMs":"+007","ScMaxBufferedPosts":30,"ScStreamUpServerSecs":"20-10","ServerMaxHeaderBytes":8192}`
const fullXHTTPWire = `{"host":"xhttp.example.test","path":"authored/path?keep=yes","mode":"packet-up","headers":{"X-Authored":"kept"},"xPaddingBytes":"128-64","xPaddingObfsMode":true,"xPaddingKey":"padding1859","xPaddingHeader":"X-Padding1859","xPaddingPlacement":"header","xPaddingMethod":"tokenish","sessionIDPlacement":"cookie","sessionIDKey":"session1859","sessionIDTable":"Base62","sessionIDLength":"8-7","seqPlacement":"query","seqKey":"seq1859","uplinkDataPlacement":"header","uplinkDataKey":"X-Data1859","uplinkHTTPMethod":"gEt","uplinkChunkSize":2048,"noGRPCHeader":false,"noSSEHeader":true,"scMaxEachPostBytes":1000000,"scMinPostsIntervalMs":"+007","scMaxBufferedPosts":30,"scStreamUpServerSecs":"20-10","serverMaxHeaderBytes":8192}`

func TestXHTTPFieldsBothSidesPreserveEveryAuthoredValue(t *testing.T) {
	var settings XHTTPSettings
	if err := json.Unmarshal([]byte(fullXHTTPAuthored), &settings); err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	json.Unmarshal([]byte(fullXHTTPWire), &want)
	before, _ := json.Marshal(settings)
	for _, side := range []Side{SideInbound, SideOutbound} {
		rendered, err := RenderXHTTPSettings(Config{Kind: KindXHTTP, XHTTP: &settings}, side)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(rendered)
		var got map[string]any
		json.Unmarshal(raw, &got)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s output = %s", side, raw)
		}
		mappedRaw, _ := json.Marshal(rendered.Map())
		var mapped map[string]any
		json.Unmarshal(mappedRaw, &mapped)
		if !reflect.DeepEqual(mapped, got) {
			t.Fatal("Map and typed output differ")
		}
		*rendered.Host = "changed"
		*rendered.NoSSEHeader = false
		*rendered.UplinkChunkSize = XHTTPRangeText("1")
		(*rendered.Headers)["X-Authored"] = "changed"
		after, _ := json.Marshal(settings)
		if string(before) != string(after) {
			t.Fatal("rendered output aliases input")
		}
	}
}

func TestXHTTPFieldsPresenceKeepsExplicitZeroAndEmpty(t *testing.T) {
	for _, raw := range []string{`{"Mode":""}`, `{"Mode":"","Host":null,"Headers":null,"XPaddingBytes":null,"NoGRPCHeader":null}`} {
		var s XHTTPSettings
		json.Unmarshal([]byte(raw), &s)
		out, err := RenderXHTTPSettings(Config{Kind: KindXHTTP, XHTTP: &s}, SideInbound)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(out)
		if string(b) != `{"mode":"auto"}` {
			t.Fatal(string(b))
		}
	}
	var s XHTTPSettings
	json.Unmarshal([]byte(`{"Host":"","Path":"","Headers":{},"XPaddingBytes":"","XPaddingObfsMode":false,"NoGRPCHeader":false,"NoSSEHeader":false,"ScMaxBufferedPosts":0,"ServerMaxHeaderBytes":0}`), &s)
	out, err := RenderXHTTPSettings(Config{Kind: KindXHTTP, XHTTP: &s}, SideInbound)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(out)
	var got map[string]any
	json.Unmarshal(raw, &got)
	for _, key := range []string{"host", "path", "headers", "xPaddingBytes", "xPaddingObfsMode", "noGRPCHeader", "noSSEHeader", "scMaxBufferedPosts", "serverMaxHeaderBytes"} {
		if _, ok := got[key]; !ok {
			t.Fatal("lost presence", key, string(raw))
		}
	}
	if len(got) != 10 {
		t.Fatal("added defaults", string(raw))
	}
}

func TestXHTTPFieldsOfficialConstraints(t *testing.T) {
	for _, tc := range []struct{ raw, path string }{
		{`{"Headers":{"hOsT":"bad"}}`, "headers"},
		{`{"XPaddingPlacement":"body"}`, "xPaddingPlacement"},
		{`{"XPaddingMethod":"invalid"}`, "xPaddingMethod"},
		{`{"SessionIDPlacement":"body"}`, "sessionIDPlacement"},
		{`{"SeqPlacement":"body"}`, "seqPlacement"},
		{`{"UplinkDataPlacement":"query"}`, "uplinkDataPlacement"},
		{`{"Mode":"stream-up","UplinkDataPlacement":"cookie"}`, "uplinkDataPlacement"},
		{`{"UplinkDataPlacement":"header"}`, "uplinkDataPlacement"},
		{`{"Mode":"stream-one","UplinkHTTPMethod":"gEt"}`, "uplinkHTTPMethod"},
		{`{"XPaddingBytes":"-1-100"}`, "xPaddingBytes"},
		{`{"XPaddingBytes":"0-1"}`, "xPaddingBytes"},
		{`{"ServerMaxHeaderBytes":-1}`, "serverMaxHeaderBytes"},
		{`{"SessionIDTable":"hex","SessionIDLength":7}`, "sessionIDTable"},
		{`{"SessionIDTable":"Base62","SessionIDLength":0}`, "sessionIDLength"},
		{`{"SessionIDTable":"中文","SessionIDLength":100}`, "sessionIDTable"},
	} {
		var s XHTTPSettings
		if err := json.Unmarshal([]byte(tc.raw), &s); err != nil {
			t.Fatal(err)
		}
		out, err := RenderXHTTPSettings(Config{Kind: KindXHTTP, XHTTP: &s}, SideInbound)
		if err == nil || out != (XHTTPSettingsJSON{}) {
			t.Fatal("accepted invalid", tc.raw)
		}
		report := ValidateTransport(KindXHTTP, Config{Kind: KindXHTTP, XHTTP: &s})
		if report.Valid || report.Findings[0].Path != "config.xhttp."+tc.path {
			t.Fatal(tc.raw, report)
		}
	}
	for _, raw := range []string{`{"XPaddingBytes":0}`, `{"XPaddingBytes":"0-0"}`, `{"Mode":"auto","UplinkHTTPMethod":"PATCH"}`, `{"SessionIDTable":"hex","SessionIDLength":8}`, `{"SessionIDTable":"ab","SessionIDLength":"2147483647-31"}`, `{"SessionIDLength":-1,"ScMaxEachPostBytes":"-2--1","ScMaxBufferedPosts":-1}`} {
		var s XHTTPSettings
		json.Unmarshal([]byte(raw), &s)
		if r := ValidateTransport(KindXHTTP, Config{Kind: KindXHTTP, XHTTP: &s}); !r.Valid {
			t.Fatal(raw, r)
		}
	}
	for _, name := range []string{"ALPHABET", "Alphabet", "BASE36", "Base62", "HEX", "alphabet", "base36", "hex", "number"} {
		r := XHTTPRangeNumber(10)
		s := XHTTPSettings{SessionIDTable: &name, SessionIDLength: &r}
		if report := ValidateTransport(KindXHTTP, Config{Kind: KindXHTTP, XHTTP: &s}); !report.Valid {
			t.Fatal(name, report)
		}
	}
}

func TestXHTTPFieldsAllExplicitEmptyValuesRemainPresent(t *testing.T) {
	var settings XHTTPSettings
	if err := json.Unmarshal([]byte(`{"Host":"","Path":"","Mode":"","Headers":{},"XPaddingBytes":"","XPaddingObfsMode":false,"XPaddingKey":"","XPaddingHeader":"","XPaddingPlacement":"","XPaddingMethod":"","SessionIDPlacement":"","SessionIDKey":"","SessionIDTable":"","SessionIDLength":"","SeqPlacement":"","SeqKey":"","UplinkDataPlacement":"","UplinkDataKey":"","UplinkHTTPMethod":"","UplinkChunkSize":0,"NoGRPCHeader":false,"NoSSEHeader":false,"ScMaxEachPostBytes":0,"ScMinPostsIntervalMs":"","ScMaxBufferedPosts":0,"ScStreamUpServerSecs":"","ServerMaxHeaderBytes":0}`), &settings); err != nil {
		t.Fatal(err)
	}
	var want map[string]any
	json.Unmarshal([]byte(`{"host":"","path":"","mode":"auto","headers":{},"xPaddingBytes":"","xPaddingObfsMode":false,"xPaddingKey":"","xPaddingHeader":"","xPaddingPlacement":"","xPaddingMethod":"","sessionIDPlacement":"","sessionIDKey":"","sessionIDTable":"","sessionIDLength":"","seqPlacement":"","seqKey":"","uplinkDataPlacement":"","uplinkDataKey":"","uplinkHTTPMethod":"","uplinkChunkSize":0,"noGRPCHeader":false,"noSSEHeader":false,"scMaxEachPostBytes":0,"scMinPostsIntervalMs":"","scMaxBufferedPosts":0,"scStreamUpServerSecs":"","serverMaxHeaderBytes":0}`), &want)
	for _, side := range []Side{SideInbound, SideOutbound} {
		got, err := RenderXHTTPSettings(Config{Kind: KindXHTTP, XHTTP: &settings}, side)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(got)
		var value map[string]any
		json.Unmarshal(raw, &value)
		if !reflect.DeepEqual(value, want) {
			t.Fatal("lost explicit empty fields", string(raw))
		}
	}
}
