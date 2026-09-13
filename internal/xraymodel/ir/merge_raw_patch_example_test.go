package ir_test

import (
	"encoding/json"
	"fmt"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func ExampleMergeRawPatch() {
	rendered := map[string]any{
		"inbounds":  []any{map[string]any{"tag": "public"}},
		"outbounds": []any{map[string]any{"tag": "direct"}},
	}
	patch := json.RawMessage(`{"inbounds":null,"log":{"loglevel":"warning"}}`)

	merged, err := ir.MergeRawPatch(rendered, patch)
	if err != nil {
		panic(err)
	}
	canonical, err := compiler.RenderCanonicalJSON(merged)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(canonical))
	// Output: {"log":{"loglevel":"warning"},"outbounds":[{"tag":"direct"}]}
}
