package compiler_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

func TestRenderCanonicalJSONCallerShaped(t *testing.T) {
	type callerConfig map[string]any

	config := callerConfig{
		"outbounds": []any{
			map[string]any{"tag": "direct", "protocol": "freedom"},
		},
		"inbounds": json.RawMessage(`{ "b": 2, "a": 1 }`),
		"enabled":  true,
	}

	want := []byte(`{"enabled":true,"inbounds":{"a":1,"b":2},"outbounds":[{"protocol":"freedom","tag":"direct"}]}`)
	got, err := compiler.RenderCanonicalJSON(config)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("RenderCanonicalJSON() = %s, want %s", got, want)
	}

	repeated, err := compiler.RenderCanonicalJSON(config)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() repeated error = %v", err)
	}
	if !bytes.Equal(repeated, got) {
		t.Fatalf("repeated RenderCanonicalJSON() = %s, want %s", repeated, got)
	}
}

func TestRenderCanonicalJSONEquivalentObjectOrder(t *testing.T) {
	first := map[string]any{
		"b": map[string]any{"d": 4, "c": 3},
		"a": []any{"x", false, nil},
	}
	second := map[string]any{
		"a": []any{"x", false, nil},
		"b": map[string]any{"c": 3, "d": 4},
	}

	firstBytes, err := compiler.RenderCanonicalJSON(first)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(first) error = %v", err)
	}
	secondBytes, err := compiler.RenderCanonicalJSON(second)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(second) error = %v", err)
	}
	if !bytes.Equal(firstBytes, secondBytes) {
		t.Fatalf("equivalent objects differ: first=%s second=%s", firstBytes, secondBytes)
	}
}

func TestRenderCanonicalJSONRejectsInvalidAndUnsupportedValues(t *testing.T) {
	tests := map[string]any{
		"invalid JSON":      json.RawMessage(`{"incomplete"`),
		"unsupported value": func() {},
	}

	for name, value := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := compiler.RenderCanonicalJSON(value)
			if err == nil {
				t.Fatal("RenderCanonicalJSON() error = nil, want failure")
			}
			if got != nil {
				t.Fatalf("RenderCanonicalJSON() bytes = %q, want nil on error", got)
			}
		})
	}
}
