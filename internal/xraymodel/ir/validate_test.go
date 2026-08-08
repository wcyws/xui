package ir

import (
	"testing"
)

// TestValidateGraph_table is the table-driven coverage required by the catalog
// ("正常、边界、无效组合"): duplicate IDs, duplicate tags, port conflict,
// dangling ref, unset port, unreachable outbound, and a clean graph.
func TestValidateGraph_table(t *testing.T) {
	cases := []struct {
		name      string
		ir        ResolvedIR
		wantOK    bool
		wantCodes []string // codes that must be present (severity-agnostic)
	}{
		{
			name: "clean graph",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443}, ResolvedOutboundID: "ob-1"},
				},
				Outbounds: []ResolvedOutbound{
					{OutboundConfig: OutboundConfig{ID: "ob-1", Tag: "freedom", Protocol: ProtocolFreedom}},
				},
			},
			wantOK: true,
		},
		{
			name: "duplicate inbound id",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "dup", Tag: "t1", Protocol: ProtocolVLESS, Port: 1}},
					{InboundConfig: InboundConfig{ID: "dup", Tag: "t2", Protocol: ProtocolVLESS, Port: 2}},
				},
			},
			wantOK:    false,
			wantCodes: []string{"validation.duplicate_id"},
		},
		{
			name: "duplicate inbound tag",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "a", Tag: "same", Protocol: ProtocolVLESS, Port: 1}},
					{InboundConfig: InboundConfig{ID: "b", Tag: "same", Protocol: ProtocolVLESS, Port: 2}},
				},
			},
			wantOK:    false,
			wantCodes: []string{"validation.duplicate_tag"},
		},
		{
			name: "duplicate outbound id",
			ir: ResolvedIR{
				Outbounds: []ResolvedOutbound{
					{OutboundConfig: OutboundConfig{ID: "dup", Tag: "t1", Protocol: ProtocolFreedom}},
					{OutboundConfig: OutboundConfig{ID: "dup", Tag: "t2", Protocol: ProtocolBlackhole}},
				},
			},
			wantOK:    false,
			wantCodes: []string{"validation.duplicate_id"},
		},
		{
			name: "port conflict between inbounds",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "a", Tag: "t1", Protocol: ProtocolVLESS, Port: 443}},
					{InboundConfig: InboundConfig{ID: "b", Tag: "t2", Protocol: ProtocolVLESS, Port: 443}},
				},
			},
			wantOK:    false,
			wantCodes: []string{"validation.port_conflict"},
		},
		{
			name: "unset port",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "a", Tag: "t1", Protocol: ProtocolVLESS, Port: 0}},
				},
			},
			wantOK:    false,
			wantCodes: []string{"validation.unset_port"},
		},
		{
			name: "dangling default outbound",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "a", Tag: "t1", Protocol: ProtocolVLESS, Port: 1}, ResolvedOutboundID: "ghost"},
				},
			},
			wantOK:    false,
			wantCodes: []string{"validation.dangling_ref"},
		},
		{
			name: "unreachable outbound warns but is valid",
			ir: ResolvedIR{
				Inbounds: []ResolvedInbound{
					{InboundConfig: InboundConfig{ID: "a", Tag: "t1", Protocol: ProtocolVLESS, Port: 1}, ResolvedOutboundID: "ob-used"},
				},
				Outbounds: []ResolvedOutbound{
					{OutboundConfig: OutboundConfig{ID: "ob-used", Tag: "used", Protocol: ProtocolVLESS}},
					{OutboundConfig: OutboundConfig{ID: "ob-lonely", Tag: "lonely", Protocol: ProtocolSocks}},
					// freedom is implicit-default -> no warning
					{OutboundConfig: OutboundConfig{ID: "ob-free", Tag: "free", Protocol: ProtocolFreedom}},
				},
			},
			wantOK:    true,
			wantCodes: []string{"validation.unreachable_outbound"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := ValidateGraph(tc.ir)
			if report.Valid != tc.wantOK {
				t.Errorf("Valid = %v, want %v (findings: %+v)", report.Valid, tc.wantOK, report.Findings)
			}
			got := map[string]bool{}
			for _, f := range report.Findings {
				got[f.Code] = true
			}
			for _, c := range tc.wantCodes {
				if !got[c] {
					t.Errorf("missing finding code %q; got %+v", c, report.Findings)
				}
			}
			// Findings never nil (always a usable slice).
			if report.Findings == nil {
				t.Error("Findings is nil; want non-nil")
			}
		})
	}
}

func TestValidateGraph_inboundProtocolBoundary(t *testing.T) {
	protocols := []ProtocolKind{
		ProtocolFreedom,
		ProtocolBlackhole,
		ProtocolWireGuard,
		ProtocolSocks,
		ProtocolHTTP,
		ProtocolKind("unknown"),
	}
	for _, protocol := range protocols {
		t.Run(string(protocol), func(t *testing.T) {
			report := ValidateGraph(ResolvedIR{
				Inbounds: []ResolvedInbound{{InboundConfig: InboundConfig{
					ID: "ib-1", Tag: "in", Protocol: protocol, Port: 443,
				}}},
			})
			if report.Valid {
				t.Fatalf("protocol %q accepted as inbound; findings=%+v", protocol, report.Findings)
			}
			if !hasFindingCode(report.Findings, "validation.inbound_protocol_unsupported") {
				t.Fatalf("missing inbound protocol finding: %+v", report.Findings)
			}
		})
	}
}

func TestValidateGraph_outboundDependencyDangling(t *testing.T) {
	report := ValidateGraph(ResolvedIR{
		Inbounds: []ResolvedInbound{{InboundConfig: InboundConfig{
			ID: "ib-1", Tag: "in", Protocol: ProtocolVLESS, Port: 443,
		}, ResolvedOutboundID: "ob-a"}},
		Outbounds: []ResolvedOutbound{{OutboundConfig: OutboundConfig{
			ID: "ob-a", Tag: "a", Protocol: ProtocolSocks, DependencyOutboundID: "ghost",
		}}},
	})
	if report.Valid {
		t.Fatalf("dangling dependency accepted: %+v", report.Findings)
	}
	if !hasFindingCode(report.Findings, "validation.dangling_dependency") {
		t.Fatalf("missing dangling dependency finding: %+v", report.Findings)
	}
}

func TestValidateGraph_outboundDependencyCycle(t *testing.T) {
	report := ValidateGraph(ResolvedIR{
		Inbounds: []ResolvedInbound{{InboundConfig: InboundConfig{
			ID: "ib-1", Tag: "in", Protocol: ProtocolVLESS, Port: 443,
		}, ResolvedOutboundID: "ob-a"}},
		Outbounds: []ResolvedOutbound{
			{OutboundConfig: OutboundConfig{ID: "ob-a", Tag: "a", Protocol: ProtocolSocks, DependencyOutboundID: "ob-b"}},
			{OutboundConfig: OutboundConfig{ID: "ob-b", Tag: "b", Protocol: ProtocolHTTP, DependencyOutboundID: "ob-a"}},
		},
	})
	if report.Valid {
		t.Fatalf("dependency cycle accepted: %+v", report.Findings)
	}
	if !hasFindingCode(report.Findings, "validation.dependency_cycle") {
		t.Fatalf("missing dependency cycle finding: %+v", report.Findings)
	}
}

func hasFindingCode(findings []Validation, want string) bool {
	for _, finding := range findings {
		if finding.Code == want {
			return true
		}
	}
	return false
}

// TestValidateGraph_findingsCarryObjectIDPath verifies the catalog requirement
// that errors carry object_id and path.
func TestValidateGraph_findingsCarryObjectIDPath(t *testing.T) {
	irNode := ResolvedIR{
		Inbounds: []ResolvedInbound{
			{InboundConfig: InboundConfig{ID: "ib-1", Tag: "dup", Protocol: ProtocolVLESS, Port: 1}},
			{InboundConfig: InboundConfig{ID: "ib-2", Tag: "dup", Protocol: ProtocolVLESS, Port: 2}},
		},
	}
	report := ValidateGraph(irNode)
	if report.Valid {
		t.Fatal("expected invalid report")
	}
	for _, f := range report.Findings {
		if f.Code != "validation.duplicate_tag" {
			continue
		}
		if f.ObjectID == "" || f.Path == "" || f.ObjectType == "" {
			t.Errorf("finding missing object id/type/path: %+v", f)
		}
	}
}

// TestValidateGraph_stableOrder verifies findings are sorted deterministically
// regardless of input slice order, so the report is golden-testable.
func TestValidateGraph_stableOrder(t *testing.T) {
	mk := func(order ...string) ResolvedIR {
		irNode := ResolvedIR{}
		for _, id := range order {
			irNode.Outbounds = append(irNode.Outbounds, ResolvedOutbound{
				OutboundConfig: OutboundConfig{ID: id, Tag: "dup-tag", Protocol: ProtocolSocks},
			})
		}
		return irNode
	}
	r1 := ValidateGraph(mk("z", "a", "m"))
	r2 := ValidateGraph(mk("m", "a", "z"))
	if len(r1.Findings) != len(r2.Findings) {
		t.Fatalf("finding counts differ: %d vs %d", len(r1.Findings), len(r2.Findings))
	}
	for i := range r1.Findings {
		if r1.Findings[i] != r2.Findings[i] {
			t.Errorf("finding %d differs:\n  r1=%+v\n  r2=%+v", i, r1.Findings[i], r2.Findings[i])
		}
	}
}

// TestValidateGraph_doesNotMutateInput verifies the graph check is read-only.
func TestValidateGraph_doesNotMutateInput(t *testing.T) {
	irNode := ResolvedIR{
		Inbounds: []ResolvedInbound{
			{InboundConfig: InboundConfig{ID: "a", Tag: "t1", Protocol: ProtocolVLESS, Port: 1}},
		},
	}
	snapshot := irNode.Inbounds[0].ID
	_ = ValidateGraph(irNode)
	if irNode.Inbounds[0].ID != snapshot {
		t.Error("ValidateGraph mutated input")
	}
}
