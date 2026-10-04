package drafts

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

func decodeDiffJSON(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("comparison JSON has multiple values")
	}
	return value, nil
}

func compareJSON(before, after []byte) ([]Change, error) {
	oldValue, err := decodeDiffJSON(before)
	if err != nil {
		return nil, err
	}
	newValue, err := decodeDiffJSON(after)
	if err != nil {
		return nil, err
	}
	changes := make([]Change, 0)
	compareValue("", oldValue, true, newValue, true, &changes)
	return changes, nil
}

func compareValue(path string, before any, hadBefore bool, after any, hasAfter bool, changes *[]Change) {
	if !hadBefore || !hasAfter {
		appendChange(path, before, hadBefore, after, hasAfter, changes)
		return
	}
	if oldObject, ok := before.(map[string]any); ok {
		if newObject, ok := after.(map[string]any); ok {
			for _, key := range sortedKeys(oldObject, newObject) {
				oldValue, oldPresent := oldObject[key]
				newValue, newPresent := newObject[key]
				compareValue(path+"/"+strings.NewReplacer("~", "~0", "/", "~1").Replace(key), oldValue, oldPresent, newValue, newPresent, changes)
			}
			return
		}
	}
	if oldArray, ok := before.([]any); ok {
		if newArray, ok := after.([]any); ok {
			for i := 0; i < max(len(oldArray), len(newArray)); i++ {
				var oldValue, newValue any
				if i < len(oldArray) {
					oldValue = oldArray[i]
				}
				if i < len(newArray) {
					newValue = newArray[i]
				}
				compareValue(path+"/"+strconv.Itoa(i), oldValue, i < len(oldArray), newValue, i < len(newArray), changes)
			}
			return
		}
	}
	if !reflect.DeepEqual(before, after) {
		appendChange(path, before, true, after, true, changes)
	}
}

func sortedKeys(before, after map[string]any) []string {
	keys := make([]string, 0, len(before)+len(after))
	for key := range before {
		keys = append(keys, key)
	}
	for key := range after {
		if _, exists := before[key]; !exists {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// All values here were decoded as JSON with UseNumber; marshalling cannot
// encounter unsupported Go values and retains the original number text.
func appendChange(path string, before any, hadBefore bool, after any, hasAfter bool, changes *[]Change) {
	change := Change{Operation: "replace", Path: path}
	if hadBefore {
		change.Before, _ = json.Marshal(before)
	} else {
		change.Operation = "add"
	}
	if hasAfter {
		change.After, _ = json.Marshal(after)
	} else {
		change.Operation = "remove"
	}
	*changes = append(*changes, change)
}
