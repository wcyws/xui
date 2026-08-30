package compiler

import (
	"fmt"
	"sort"

	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// CompileMinimalRouting compiles the explicit inbound-to-outbound mappings in
// node into the smallest Xray routing tree.
func CompileMinimalRouting(node ir.NodeIR) (map[string]any, error) {
	outboundTags := make(map[string]string, len(node.Outbounds))
	for _, outbound := range node.Outbounds {
		outboundTags[outbound.ID] = outbound.Tag
	}

	inbounds := make([]ir.ResolvedInbound, len(node.Inbounds))
	copy(inbounds, node.Inbounds)
	sort.SliceStable(inbounds, func(i, j int) bool {
		left, right := &inbounds[i], &inbounds[j]
		if left.Tag != right.Tag {
			return left.Tag < right.Tag
		}
		if left.ID != right.ID {
			return left.ID < right.ID
		}
		return left.Port < right.Port
	})

	rules := make([]any, 0, len(inbounds))
	for _, inbound := range inbounds {
		if inbound.ResolvedOutboundID == "" {
			continue
		}
		if inbound.Tag == "" {
			return nil, fmt.Errorf("compile minimal routing: inbound_id=%s: inbound tag is empty", inbound.ID)
		}

		outboundTag, ok := outboundTags[inbound.ResolvedOutboundID]
		if !ok {
			return nil, fmt.Errorf("compile minimal routing: inbound_id=%s: outbound id %q not found", inbound.ID, inbound.ResolvedOutboundID)
		}
		if outboundTag == "" {
			return nil, fmt.Errorf("compile minimal routing: inbound_id=%s: outbound tag is empty", inbound.ID)
		}

		rules = append(rules, map[string]any{
			"type":        "field",
			"inboundTag":  []string{inbound.Tag},
			"outboundTag": outboundTag,
		})
	}

	return map[string]any{"rules": rules}, nil
}
