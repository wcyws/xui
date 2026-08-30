package advanced

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderXMUXRendersAllFieldsAndJSON(t *testing.T) {
	config := XMUXConfig{
		MaxConcurrency:   "9-2",
		MaxConnections:   "0",
		CMaxReuseTimes:   "7-3",
		HMaxRequestTimes: "11-12",
		HMaxReusableSecs: "-4--1",
		HKeepAlivePeriod: 23,
	}

	got, err := RenderXMUX(config)
	if err != nil {
		t.Fatalf("RenderXMUX() error = %v", err)
	}

	want := XMUXJSON{
		MaxConcurrency:   "9-2",
		MaxConnections:   "0",
		CMaxReuseTimes:   "7-3",
		HMaxRequestTimes: "11-12",
		HMaxReusableSecs: "-4--1",
		HKeepAlivePeriod: 23,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RenderXMUX() = %#v, want %#v", got, want)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	wantJSON := `{"maxConcurrency":"9-2","maxConnections":"0","cMaxReuseTimes":"7-3","hMaxRequestTimes":"11-12","hMaxReusableSecs":"-4--1","hKeepAlivePeriod":23}`
	if string(encoded) != wantJSON {
		t.Fatalf("JSON = %s, want %s", encoded, wantJSON)
	}
}

func TestRenderXMUXRejectsConflictingPositiveLimitsWithZeroOutput(t *testing.T) {
	got, err := RenderXMUX(XMUXConfig{
		MaxConcurrency: "0-3",
		MaxConnections: "6-2",
	})
	if !reflect.DeepEqual(got, XMUXJSON{}) {
		t.Fatalf("RenderXMUX() output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("RenderXMUX() error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderXMUX) {
		t.Fatalf("errors.Is(err, ErrRenderXMUX) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderXMUX {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderXMUX)
	}
	if !strings.Contains(err.Error(), "advanced.RenderXMUX:") ||
		!strings.Contains(err.Error(), "path=config.xmux") ||
		!strings.Contains(err.Error(), "validation_code="+CodeXMUXConcurrencyConflict) {
		t.Fatalf("error = %v, want stable operation and validation context", err)
	}
}

func TestRenderXMUXIsDeterministicAndInputPreserving(t *testing.T) {
	config := XMUXConfig{
		MaxConcurrency:   "5",
		CMaxReuseTimes:   "7-3",
		HMaxRequestTimes: "11-12",
		HMaxReusableSecs: "-4--1",
		HKeepAlivePeriod: 23,
	}
	wantConfig := config

	first, firstErr := RenderXMUX(config)
	second, secondErr := RenderXMUX(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderXMUX() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("RenderXMUX() mutated input: got=%#v want=%#v", config, wantConfig)
	}
}
