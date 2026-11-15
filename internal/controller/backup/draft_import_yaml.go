package backup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strings"

	"github.com/wcyws/xui/internal/controller/drafts"
	"gopkg.in/yaml.v3"
)

// ReadDraftYAML reads one complete Draft, then uses the original JSON typed
// decoder. go-yaml v3.0.1 owns containers, duplicate keys and merge semantics;
// numeric Node.Value text never passes through a floating-point YAML value.
func ReadDraftYAML(reader io.Reader) (drafts.Draft, error) {
	// Keep the original reader's error as a cause; yaml's parser reports I/O
	// failures as parser text. The HTTP caller applies the original body limit.
	body, err := io.ReadAll(reader)
	if err != nil {
		return drafts.Draft{}, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(body))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		return drafts.Draft{}, err
	}
	if len(document.Content) == 0 || (document.Content[0].Tag == "!!null" && document.Content[0].Value == "") {
		return drafts.Draft{}, fmt.Errorf("empty YAML document")
	}
	var tail yaml.Node
	if err := decoder.Decode(&tail); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("expected a single YAML document")
		}
		return drafts.Draft{}, err
	}
	value, err := draftYAMLJSONValue(document.Content[0], make(map[*yaml.Node]bool))
	if err != nil {
		return drafts.Draft{}, err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return drafts.Draft{}, err
	}
	var draft drafts.Draft
	if err := json.Unmarshal(encoded, &draft); err != nil {
		return drafts.Draft{}, err
	}
	return draft, nil
}

func draftYAMLJSONValue(node *yaml.Node, aliases map[*yaml.Node]bool) (any, error) {
	switch node.Kind {
	case yaml.AliasNode:
		if aliases[node.Alias] {
			return nil, fmt.Errorf("cyclic YAML alias")
		}
		aliases[node.Alias] = true
		value, err := draftYAMLJSONValue(node.Alias, aliases)
		delete(aliases, node.Alias)
		return value, err
	case yaml.MappingNode:
		var nodes map[string]yaml.Node
		if err := node.Decode(&nodes); err != nil {
			return nil, err
		}
		values := make(map[string]any, len(nodes))
		for key, child := range nodes {
			value, err := draftYAMLJSONValue(&child, aliases)
			if err != nil {
				return nil, err
			}
			values[key] = value
		}
		return values, nil
	case yaml.SequenceNode:
		var nodes []yaml.Node
		if err := node.Decode(&nodes); err != nil {
			return nil, err
		}
		values := make([]any, len(nodes))
		for i := range nodes {
			value, err := draftYAMLJSONValue(&nodes[i], aliases)
			if err != nil {
				return nil, err
			}
			values[i] = value
		}
		return values, nil
	case yaml.ScalarNode:
		switch node.Tag {
		case "!!str", "!!timestamp":
			return node.Value, nil
		case "!!int", "!!float":
			return draftYAMLNumber(node.Value, node.Tag)
		default:
			var value any
			err := node.Decode(&value)
			return value, err
		}
	default:
		return nil, fmt.Errorf("unsupported YAML node kind %d", node.Kind)
	}
}

func draftYAMLNumber(text, tag string) (json.Number, error) {
	if text == "" {
		return "", fmt.Errorf("empty YAML number")
	}
	if _, err := json.Marshal(json.Number(text)); err == nil {
		return json.Number(text), nil
	}
	text = strings.TrimPrefix(strings.ReplaceAll(text, "_", ""), "+")
	if tag == "!!int" {
		if number, ok := new(big.Int).SetString(text, 0); ok {
			return json.Number(number.String()), nil
		}
	} else {
		// Normalize YAML decimal spelling as text, retaining fraction/exponent
		// digits even outside Go numeric ranges (for example 1e4000).
		mantissa, exponent := text, ""
		if i := strings.IndexAny(text, "eE"); i >= 0 {
			mantissa, exponent = text[:i], text[i:]
		}
		sign := ""
		if strings.HasPrefix(mantissa, "-") {
			sign, mantissa = "-", mantissa[1:]
		}
		integer, fraction, decimal := strings.Cut(mantissa, ".")
		integer = strings.TrimLeft(integer, "0")
		if integer == "" {
			integer = "0"
		}
		text = sign + integer
		if decimal {
			if fraction == "" {
				fraction = "0"
			}
			text += "." + fraction
		}
		text += exponent
	}
	number := json.Number(text)
	if _, err := json.Marshal(number); err != nil {
		return "", err
	}
	return number, nil
}
