// Package compiler contains the final Xray configuration rendering seams.
package compiler

import (
	"bytes"
	"encoding/json"
)

// RenderCanonicalJSON renders a caller-owned JSON value as deterministic JSON
// bytes. Object keys are sorted recursively by encoding/json; decoding first
// also canonicalizes embedded json.RawMessage values without losing number
// tokens to float64 conversion.
func RenderCanonicalJSON(config any) ([]byte, error) {
	raw, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var tree any
	if err := decoder.Decode(&tree); err != nil {
		return nil, err
	}

	canonical, err := json.Marshal(tree)
	if err != nil {
		return nil, err
	}
	return canonical, nil
}
