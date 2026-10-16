package compiler

import "github.com/wcyws/xui/internal/xraymodel/ir"

// CompilePolicyStats compiles the fixed P0 Xray policy statistics tree.
func CompilePolicyStats(_ ir.NodeIR) map[string]any {
	return map[string]any{
		"policy": map[string]any{
			"levels": map[string]any{
				"0": map[string]any{
					"statsUserUplink":   true,
					"statsUserDownlink": true,
					"statsUserOnline":   true,
				},
			},
			"system": map[string]any{
				"statsInboundUplink":    true,
				"statsInboundDownlink":  true,
				"statsOutboundUplink":   true,
				"statsOutboundDownlink": true,
			},
		},
		"stats": map[string]any{},
	}
}
