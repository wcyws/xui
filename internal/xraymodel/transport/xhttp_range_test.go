package transport

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestXHTTPRangePreservesTypeTextAndOrderedBounds(t *testing.T) {
	for _, tc := range []struct {
		raw      string
		from, to int32
	}{
		{`0`, 0, 0}, {`-2147483648`, -2147483648, -2147483648}, {`2147483647`, 2147483647, 2147483647},
		{`""`, 0, 0}, {`"+001"`, 1, 1}, {`"32-16"`, 16, 32}, {`"-114-514"`, -114, 514}, {`"-1919--810"`, -1919, -810},
	} {
		var r XHTTPRange
		if err := json.Unmarshal([]byte(tc.raw), &r); err != nil {
			t.Fatal(tc.raw, err)
		}
		from, to, err := r.bounds()
		if err != nil || from != tc.from || to != tc.to {
			t.Fatalf("%s bounds = %d %d %v", tc.raw, from, to, err)
		}
		got, err := json.Marshal(r)
		if err != nil || string(got) != tc.raw {
			t.Fatalf("%s roundtrip = %s %v", tc.raw, got, err)
		}
	}
	for _, raw := range []string{`{}`, `[]`, `true`, `1.5`, `2147483648`, `"2147483648"`, `"-2147483649--1"`, `"1-2147483648"`} {
		var r XHTTPRange
		if err := json.Unmarshal([]byte(raw), &r); err == nil {
			t.Fatal("accepted invalid structure/overflow", raw)
		}
	}
	var settings XHTTPSettings
	if err := json.Unmarshal([]byte(`{"ScMaxEachPostBytes":"secret-invalid-text"}`), &settings); err != nil {
		t.Fatal(err)
	}
	report := ValidateTransport(KindXHTTP, Config{Kind: KindXHTTP, XHTTP: &settings})
	if report.Valid || len(report.Findings) != 1 || report.Findings[0].Path != "config.xhttp.scMaxEachPostBytes" || strings.Contains(report.Findings[0].Code, "secret") {
		t.Fatal(report)
	}
}
