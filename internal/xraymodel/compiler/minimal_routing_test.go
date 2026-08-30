package compiler_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestCompileMinimalRoutingCallerShaped(t *testing.T) {
	node := ir.NodeIR{
		Inbounds: []ir.ResolvedInbound{{
			InboundConfig:      ir.InboundConfig{ID: "ib-1", Tag: "vless-in", Port: 443},
			ResolvedOutboundID: "ob-1",
		}},
		Outbounds: []ir.ResolvedOutbound{{
			OutboundConfig: ir.OutboundConfig{ID: "ob-1", Tag: "direct"},
		}},
	}

	tree, err := compiler.CompileMinimalRouting(node)
	if err != nil {
		t.Fatalf("CompileMinimalRouting() error = %v", err)
	}

	got, err := compiler.RenderCanonicalJSON(tree)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	want := []byte(`{"rules":[{"inboundTag":["vless-in"],"outboundTag":"direct","type":"field"}]}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("RenderCanonicalJSON(CompileMinimalRouting()) = %s, want %s", got, want)
	}
}

func TestCompileMinimalRoutingStableOrderAndInputUnchanged(t *testing.T) {
	node := ir.NodeIR{
		Inbounds: []ir.ResolvedInbound{
			{InboundConfig: ir.InboundConfig{ID: "ib-2", Tag: "z-in", Port: 2}, ResolvedOutboundID: "ob-z"},
			{InboundConfig: ir.InboundConfig{ID: "ib-3", Tag: "a-in", Port: 3}, ResolvedOutboundID: "ob-a"},
			{InboundConfig: ir.InboundConfig{ID: "ib-1", Tag: "a-in", Port: 1}, ResolvedOutboundID: "ob-a"},
		},
		Outbounds: []ir.ResolvedOutbound{
			{OutboundConfig: ir.OutboundConfig{ID: "ob-z", Tag: "z-out"}},
			{OutboundConfig: ir.OutboundConfig{ID: "ob-a", Tag: "a-out"}},
		},
	}
	originalInbounds := append([]ir.ResolvedInbound(nil), node.Inbounds...)
	originalOutbounds := append([]ir.ResolvedOutbound(nil), node.Outbounds...)

	tree, err := compiler.CompileMinimalRouting(node)
	if err != nil {
		t.Fatalf("CompileMinimalRouting() error = %v", err)
	}
	if !reflect.DeepEqual(node.Inbounds, originalInbounds) || !reflect.DeepEqual(node.Outbounds, originalOutbounds) {
		t.Fatal("CompileMinimalRouting() mutated its input")
	}

	got, err := compiler.RenderCanonicalJSON(tree)
	if err != nil {
		t.Fatalf("RenderCanonicalJSON() error = %v", err)
	}
	want := []byte(`{"rules":[{"inboundTag":["a-in"],"outboundTag":"a-out","type":"field"},{"inboundTag":["a-in"],"outboundTag":"a-out","type":"field"},{"inboundTag":["z-in"],"outboundTag":"z-out","type":"field"}]}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("stable routing JSON = %s, want %s", got, want)
	}
}

func TestCompileMinimalRoutingNoMappingsReturnsEmptyRules(t *testing.T) {
	tree, err := compiler.CompileMinimalRouting(ir.NodeIR{
		Inbounds: []ir.ResolvedInbound{{InboundConfig: ir.InboundConfig{ID: "ib-1"}}},
	})
	if err != nil {
		t.Fatalf("CompileMinimalRouting() error = %v", err)
	}
	if tree == nil {
		t.Fatal("CompileMinimalRouting() tree = nil, want non-nil tree")
	}
	rules, ok := tree["rules"].([]any)
	if !ok {
		t.Fatalf("tree[\"rules\"] type = %T, want []any", tree["rules"])
	}
	if rules == nil {
		t.Fatal("tree[\"rules\"] = nil, want non-nil empty slice")
	}
	if len(rules) != 0 {
		t.Fatalf("len(tree[\"rules\"]) = %d, want 0", len(rules))
	}
}

func TestCompileMinimalRoutingRejectsInvalidExplicitMappings(t *testing.T) {
	tests := []struct {
		name      string
		inbound   ir.ResolvedInbound
		outbounds []ir.ResolvedOutbound
		wantError string
	}{
		{
			name: "dangling outbound",
			inbound: ir.ResolvedInbound{
				InboundConfig:      ir.InboundConfig{ID: "ib-ghost", Tag: "in"},
				ResolvedOutboundID: "ob-ghost",
			},
			wantError: "outbound id",
		},
		{
			name: "empty inbound tag",
			inbound: ir.ResolvedInbound{
				InboundConfig:      ir.InboundConfig{ID: "ib-empty-in", Tag: ""},
				ResolvedOutboundID: "ob-1",
			},
			outbounds: []ir.ResolvedOutbound{{OutboundConfig: ir.OutboundConfig{ID: "ob-1", Tag: "out"}}},
			wantError: "inbound tag",
		},
		{
			name: "empty outbound tag",
			inbound: ir.ResolvedInbound{
				InboundConfig:      ir.InboundConfig{ID: "ib-empty-out", Tag: "in"},
				ResolvedOutboundID: "ob-1",
			},
			outbounds: []ir.ResolvedOutbound{{OutboundConfig: ir.OutboundConfig{ID: "ob-1", Tag: ""}}},
			wantError: "outbound tag",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tree, err := compiler.CompileMinimalRouting(ir.NodeIR{
				Inbounds:  []ir.ResolvedInbound{test.inbound},
				Outbounds: test.outbounds,
			})
			if tree != nil {
				t.Fatalf("CompileMinimalRouting() tree = %#v, want nil", tree)
			}
			if err == nil {
				t.Fatal("CompileMinimalRouting() error = nil, want error")
			}
			if !strings.Contains(err.Error(), "inbound_id="+test.inbound.ID) {
				t.Fatalf("error = %q, want stable inbound_id=%s", err, test.inbound.ID)
			}
			if !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %q, want %q", err, test.wantError)
			}
		})
	}
}
