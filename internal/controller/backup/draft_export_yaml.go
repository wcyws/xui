package backup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// ExportNodeDraftYAML converts the original complete F05 JSON after its one
// read transaction succeeds. Standard JSON tokens preserve string semantics;
// Node emission retains number text outside Go numeric ranges.
// Uses go-yaml/yaml v3.0.1 (f6f7691b), Apache-2.0/MIT libyaml dependency.
func (s *DraftExportService) ExportNodeDraftYAML(ctx context.Context, nodeID string) ([]byte, error) {
	body, err := s.ExportNodeDraft(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	root, err := draftYAMLJSONNode(decoder)
	if err != nil {
		return nil, err
	}
	document := yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{root}}
	draftYAMLNode(&document)
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(2)
	if err := encoder.Encode(&document); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

// Token supplies decoded strings and literal numbers in original member/list
// order. Container Content keeps mapping keys and values paired without a map.
func draftYAMLJSONNode(decoder *json.Decoder) (*yaml.Node, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	node := &yaml.Node{Kind: yaml.ScalarNode}
	switch value := token.(type) {
	case json.Delim:
		switch value {
		case '{':
			node.Kind, node.Tag = yaml.MappingNode, "!!map"
		case '[':
			node.Kind, node.Tag = yaml.SequenceNode, "!!seq"
		default:
			return nil, fmt.Errorf("unexpected JSON delimiter %q", value)
		}
		for decoder.More() {
			child, err := draftYAMLJSONNode(decoder)
			if err != nil {
				return nil, err
			}
			node.Content = append(node.Content, child)
		}
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
	case string:
		node.Tag, node.Style, node.Value = "!!str", yaml.DoubleQuotedStyle, value
	case json.Number:
		node.Value = value.String()
	case bool:
		node.Tag, node.Value = "!!bool", "false"
		if value {
			node.Value = "true"
		}
	case nil:
		node.Tag, node.Value = "!!null", "null"
	default:
		return nil, fmt.Errorf("unexpected JSON token %T", token)
	}
	return node, nil
}

func draftYAMLNode(node *yaml.Node) {
	if node.Kind == yaml.MappingNode {
		// Match the raw JSON value consumer: the last decoded key replaces the
		// entire value. Keep each key's first position and leave lists intact.
		slots := make(map[string]int, len(node.Content)/2)
		content := node.Content[:0]
		for i := 0; i < len(node.Content); i += 2 {
			key, value := node.Content[i], node.Content[i+1]
			if slot, exists := slots[key.Value]; exists {
				content[slot] = value
			} else {
				slots[key.Value] = len(content) + 1
				content = append(content, key, value)
			}
		}
		node.Content = content
	}
	if node.Kind == yaml.MappingNode || node.Kind == yaml.SequenceNode {
		node.Style &^= yaml.FlowStyle
	}
	// All unquoted scalars starting with a digit or minus in this JSON input
	// are numbers. Override resolver tags for oversized integer/exponent text.
	if node.Kind == yaml.ScalarNode && node.Style == 0 && len(node.Value) > 0 &&
		(node.Value[0] == '-' || node.Value[0] >= '0' && node.Value[0] <= '9') {
		node.Tag = "!!int"
		if strings.ContainsAny(node.Value, ".eE") {
			node.Tag = "!!float"
		}
	}
	for _, child := range node.Content {
		draftYAMLNode(child)
	}
}
