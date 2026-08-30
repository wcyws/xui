package advanced

import (
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestValidateXMUX(t *testing.T) {
	tests := []struct {
		name         string
		config       XMUXConfig
		wantValid    bool
		wantFindings []ir.Validation
	}{
		{
			name:         "empty",
			config:       XMUXConfig{},
			wantValid:    true,
			wantFindings: []ir.Validation{},
		},
		{
			name: "only maxConcurrency",
			config: XMUXConfig{
				MaxConcurrency:   "9-2",
				CMaxReuseTimes:   "7-3",
				HMaxRequestTimes: "11-12",
				HMaxReusableSecs: "-4--1",
				HKeepAlivePeriod: 23,
			},
			wantValid:    true,
			wantFindings: []ir.Validation{},
		},
		{
			name: "only maxConnections",
			config: XMUXConfig{
				MaxConnections: "8-4",
			},
			wantValid:    true,
			wantFindings: []ir.Validation{},
		},
		{
			name: "both positive upper bounds",
			config: XMUXConfig{
				MaxConcurrency: "0-3",
				MaxConnections: "6-2",
			},
			wantValid: false,
			wantFindings: []ir.Validation{
				{
					Severity: ir.SeverityError,
					Code:     CodeXMUXConcurrencyConflict,
					Message:  "maxConnections cannot be specified together with maxConcurrency",
					Path:     "config.xmux",
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := tc.config
			first := ValidateXMUX(tc.config)
			second := ValidateXMUX(tc.config)

			if first.Valid != tc.wantValid {
				t.Fatalf("ValidateXMUX().Valid = %v, want %v", first.Valid, tc.wantValid)
			}
			if !reflect.DeepEqual(first.Findings, tc.wantFindings) {
				t.Fatalf("ValidateXMUX().Findings = %#v, want %#v", first.Findings, tc.wantFindings)
			}
			if !reflect.DeepEqual(first, second) {
				t.Fatalf("repeated reports differ: first=%#v second=%#v", first, second)
			}
			if !reflect.DeepEqual(tc.config, before) {
				t.Fatalf("ValidateXMUX() mutated input: got=%#v want=%#v", tc.config, before)
			}
		})
	}
}
