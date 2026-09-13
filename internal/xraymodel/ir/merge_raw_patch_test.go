package ir

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMergeRawPatchRFC7396(t *testing.T) {
	tests := []struct {
		name     string
		rendered any
		patch    any
		want     string
	}{
		{name: "replace member", rendered: rawJSON(`{"a":"b"}`), patch: rawJSON(`{"a":"c"}`), want: `{"a":"c"}`},
		{name: "add member", rendered: rawJSON(`{"a":"b"}`), patch: rawJSON(`{"b":"c"}`), want: `{"a":"b","b":"c"}`},
		{name: "delete null member", rendered: rawJSON(`{"a":"b","b":"c"}`), patch: rawJSON(`{"a":null}`), want: `{"b":"c"}`},
		{name: "nested object merge", rendered: rawJSON(`{"a":{"b":"c"}}`), patch: rawJSON(`{"a":{"b":"d","c":null}}`), want: `{"a":{"b":"d"}}`},
		{name: "array member replacement", rendered: rawJSON(`{"a":[{"b":"c"}]}`), patch: rawJSON(`{"a":[1]}`), want: `{"a":[1]}`},
		{name: "target scalar becomes object", rendered: rawJSON(`"c"`), patch: rawJSON(`{"a":"b"}`), want: `{"a":"b"}`},
		{name: "target nil becomes object", rendered: nil, patch: rawJSON(`{"a":"b"}`), want: `{"a":"b"}`},
		{name: "top-level array replacement", rendered: rawJSON(`{"a":"b"}`), patch: rawJSON(`["c","d"]`), want: `["c","d"]`},
		{name: "top-level scalar replacement", rendered: rawJSON(`{"a":"b"}`), patch: rawJSON(`"c"`), want: `"c"`},
		{name: "top-level null replacement", rendered: rawJSON(`{"a":"b"}`), patch: nil, want: `null`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := MergeRawPatch(test.rendered, test.patch)
			if err != nil {
				t.Fatalf("MergeRawPatch() error = %v", err)
			}
			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("json.Marshal(result) error = %v", err)
			}
			if string(encoded) != test.want {
				t.Fatalf("MergeRawPatch() = %s, want %s", encoded, test.want)
			}
		})
	}
}

func TestMergeRawPatchPreservesInputsAndResultIsIndependent(t *testing.T) {
	rendered := map[string]any{
		"nested": map[string]any{"keep": "rendered"},
		"list":   []any{map[string]any{"value": "rendered"}},
	}
	patch := map[string]any{
		"nested": map[string]any{"add": "patch"},
		"list":   []any{map[string]any{"value": "patch"}},
	}
	renderedBefore := mustMarshalJSON(t, rendered)
	patchBefore := mustMarshalJSON(t, patch)

	got, err := MergeRawPatch(rendered, patch)
	if err != nil {
		t.Fatalf("MergeRawPatch() error = %v", err)
	}
	result := got.(map[string]any)
	result["nested"].(map[string]any)["keep"] = "changed"
	result["list"].([]any)[0].(map[string]any)["value"] = "changed"

	if encoded := mustMarshalJSON(t, rendered); !reflect.DeepEqual(encoded, renderedBefore) {
		t.Fatalf("rendered input changed: got=%s want=%s", encoded, renderedBefore)
	}
	if encoded := mustMarshalJSON(t, patch); !reflect.DeepEqual(encoded, patchBefore) {
		t.Fatalf("patch input changed: got=%s want=%s", encoded, patchBefore)
	}
}

func TestMergeRawPatchPreservesJSONNumberTokens(t *testing.T) {
	const wantNumber = "90071992547409931234567890"

	got, err := MergeRawPatch(
		json.RawMessage(`{"number":90071992547409931234567890}`),
		json.RawMessage(`{"keep":true}`),
	)
	if err != nil {
		t.Fatalf("MergeRawPatch() error = %v", err)
	}
	number, ok := got.(map[string]any)["number"].(json.Number)
	if !ok {
		t.Fatalf("result number type = %T, want json.Number", got.(map[string]any)["number"])
	}
	if number.String() != wantNumber {
		t.Fatalf("result number = %s, want %s", number, wantNumber)
	}
}

func TestMergeRawPatchReturnsNilOnJSONEncodingError(t *testing.T) {
	tests := []struct {
		name     string
		rendered any
		patch    any
	}{
		{name: "rendered encoding error", rendered: func() {}, patch: nil},
		{name: "patch encoding error", rendered: nil, patch: json.RawMessage(`{"incomplete"`)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := MergeRawPatch(test.rendered, test.patch)
			if err == nil {
				t.Fatal("MergeRawPatch() error = nil, want failure")
			}
			if got != nil {
				t.Fatalf("MergeRawPatch() result = %#v, want nil on error", got)
			}
		})
	}
}

func rawJSON(value string) json.RawMessage {
	return json.RawMessage(value)
}

func mustMarshalJSON(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	return encoded
}
