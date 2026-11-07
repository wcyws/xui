package backup

import (
	"bytes"
	"context"
	"strings"

	"gopkg.in/yaml.v3"
)

// ExportNodeDraftYAML converts the original complete F05 JSON after its one
// read transaction succeeds. Node parse/emit retains scalar.Value, including
// raw numbers outside Go numeric ranges; no generic numeric value is encoded.
// Uses go-yaml/yaml v3.0.1 (f6f7691b), Apache-2.0/MIT libyaml dependency.
func (s *DraftExportService) ExportNodeDraftYAML(ctx context.Context, nodeID string) ([]byte, error) {
	body, err := s.ExportNodeDraft(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	var document yaml.Node
	if err := yaml.Unmarshal(body, &document); err != nil {
		return nil, err
	}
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

func draftYAMLNode(node *yaml.Node) {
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
