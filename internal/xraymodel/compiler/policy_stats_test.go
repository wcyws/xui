package compiler_test

import (
	"bytes"
	"reflect"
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

	want := []byte(`{"policy":{"levels":{"0":{"statsUserDownlink":true,"statsUserOnline":true,"statsUserUplink":true}},"system":{"statsInboundDownlink":true,"statsInboundUplink":true,"statsOutboundDownlink":true,"statsOutboundUplink":true}},"stats":{}}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("RenderCanonicalJSON(CompilePolicyStats()) = %s, want %s", got, want)
	}
}

func TestCompilePolicyStatsReturnsDeterministicFreshTreeWithoutMutatingInput(t *testing.T) {
	node := ir.NodeIR{
		SchemaVersion: "v1",
		NodeID:        "node-1",
		Inbounds: []ir.ResolvedInbound{{
			InboundConfig: ir.InboundConfig{ID: "in-1", Tag: "in"},
		}},
		Outbounds: []ir.ResolvedOutbound{{
			OutboundConfig: ir.OutboundConfig{ID: "out-1", Tag: "out"},
		}},
	}
	original := ir.NodeIR{
		SchemaVersion: node.SchemaVersion,
		NodeID:        node.NodeID,
		Inbounds:      append([]ir.ResolvedInbound(nil), node.Inbounds...),
		Outbounds:     append([]ir.ResolvedOutbound(nil), node.Outbounds...),
	}

	first := compiler.CompilePolicyStats(node)
	second := compiler.CompilePolicyStats(node)

	firstBytes, err := compiler.RenderCanonicalJSON(first)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(first) error = %v", err)
	}
	secondBytes, err := compiler.RenderCanonicalJSON(second)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(second) error = %v", err)
	}
	if !bytes.Equal(firstBytes, secondBytes) {
		t.Fatalf("repeated CompilePolicyStats() differs: first=%s second=%s", firstBytes, secondBytes)
	}

	first["stats"].(map[string]any)["extra"] = true
	first["policy"].(map[string]any)["extra"] = true
	first["policy"].(map[string]any)["levels"].(map[string]any)["0"].(map[string]any)["statsUserUplink"] = false

	secondBytes, err = compiler.RenderCanonicalJSON(second)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON(second) after first mutation error = %v", err)
	}
	want := []byte(`{"policy":{"levels":{"0":{"statsUserDownlink":true,"statsUserOnline":true,"statsUserUplink":true}},"system":{"statsInboundDownlink":true,"statsInboundUplink":true,"statsOutboundDownlink":true,"statsOutboundUplink":true}},"stats":{}}`)
	if !bytes.Equal(secondBytes, want) {
		t.Fatalf("second CompilePolicyStats() changed after first mutation = %s, want %s", secondBytes, want)
	}
	if !reflect.DeepEqual(node, original) {
		t.Fatalf("CompilePolicyStats() mutated input: got=%#v want=%#v", node, original)
	}
}
