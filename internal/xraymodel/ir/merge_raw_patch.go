package ir

import (
	"bytes"
	"encoding/json"
)

// MergeRawPatch applies an RFC 7396 JSON Merge Patch to a JSON value.
//
// Both inputs are first encoded and decoded into independent JSON value trees.
// This preserves JSON number tokens and keeps the returned tree detached from
// caller-owned values, including embedded json.RawMessage values.
func MergeRawPatch(rendered, patch any) (any, error) {
	target, err := decodeJSONValue(rendered)
	if err != nil {
		return nil, err
	}
	patchValue, err := decodeJSONValue(patch)
	if err != nil {
		return nil, err
	}
	return mergeJSONValue(target, patchValue), nil
}

func decodeJSONValue(value any) (any, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var tree any
	if err := decoder.Decode(&tree); err != nil {
		return nil, err
	}
	return tree, nil
}

func mergeJSONValue(target, patch any) any {
	patchObject, ok := patch.(map[string]any)
	if !ok {
		return patch
	}

	targetObject, ok := target.(map[string]any)
	if !ok {
		targetObject = make(map[string]any)
	}

	for key, patchMember := range patchObject {
		if patchMember == nil {
			delete(targetObject, key)
			continue
		}
		targetObject[key] = mergeJSONValue(targetObject[key], patchMember)
	}
	return targetObject
}
