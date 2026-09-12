package compiler_test

import (
	"bytes"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestCompilePolicyStatsRendersRequiredCounters(t *testing.T) {
	tree := compiler.CompilePolicyStats(ir.NodeIR{})

	got, err := compiler.RenderCanonicalJSON(tree)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(CompilePolicyStats()) error = %v", err)
	}

	want := []byte(`{"policy":{"levels":{"0":{"statsUserDownlink":true,"statsUserUplink":true}},"system":{"statsInboundDownlink":true,"statsInboundUplink":true,"statsOutboundDownlink":true,"statsOutboundUplink":true}},"stats":{}}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("RenderCanonicalJSON(CompilePolicyStats()) = %s, want %s", got, want)
	}
}
