package quota

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	"github.com/wcyws/xui/internal/node/xray"
)

func TestApplyEnforcementPlanRejectsUnmatchedAuthenticationBeforeRuntimeOrReport(t *testing.T) {
	complete := []byte(`{"inbounds":[{"tag":"business","protocol":"vless","settings":{"clients":[{"email":"mapped@example.test","id":"11111111-1111-4111-8111-111111111111"},{"email":"extra@example.test","id":"22222222-2222-4222-8222-222222222222"}]}},{"tag":"api","protocol":"dokodemo-door"}]}`)
	plan := EnforcementPlan{NodeID: "node-a", Node: Decision{Allowed: true}, Inbounds: []InboundPlan{{
		InboundID: "stable-inbound", XrayTag: "business", Protocol: "vless", Decision: Decision{Allowed: true},
		Members: []MemberPlan{{ClientID: "stable-client", XrayUserStatIdentity: "mapped@example.test", Decision: Decision{Allowed: true}}},
	}}}
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	repo := enforcement.NewEnforcementRepo(db)
	request := ApplyEnforcementRequest{Plan: plan, RevisionID: "revision-a", CoreType: "xray",
		Core:           xray.ConfiguredCore{Binary: "/actual/xray", ConfigPath: "/actual/config.json"},
		CompleteConfig: complete, APIAddress: "127.0.0.1:10085"}
	report, err := ApplyEnforcementPlan(context.Background(), xray.NewRuntimeStatusProvider(), repo, request)
	if err == nil || !strings.Contains(err.Error(), "member count differs") || report.Complete ||
		len(report.Actions) != 0 || len(report.Recorded) != 0 || report.CoreBootID != "" {
		t.Fatalf("unmatched authentication user was accepted: %#v, %v", report, err)
	}
	rows, err := repo.List()
	if err != nil || len(rows) != 0 {
		t.Fatalf("zero-side-effect preflight wrote reports: %#v, %v", rows, err)
	}
}

func TestApplyEnforcementPlanRejectsMismatchedEffectiveUsersBeforeRuntime(t *testing.T) {
	complete := []byte(`{"inbounds":[{"tag":"business","protocol":"vless","settings":{"clients":[{"email":"keep@example.test","id":"11111111-1111-4111-8111-111111111111"},{"email":"drop@example.test","id":"22222222-2222-4222-8222-222222222222"}]}}]}`)
	plan := EnforcementPlan{NodeID: "node-a", Node: Decision{Allowed: true}, Inbounds: []InboundPlan{{
		InboundID: "inbound-a", XrayTag: "business", Protocol: "vless", Decision: Decision{Allowed: true},
		Members: []MemberPlan{
			{ClientID: "keep", XrayUserStatIdentity: "keep@example.test", Decision: Decision{Allowed: true}},
			{ClientID: "drop", XrayUserStatIdentity: "drop@example.test", Decision: Decision{Reason: "quota_exhausted"}},
		},
	}}}
	db, err := statecore.OpenStateDB(filepath.Join(t.TempDir(), "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	repo := enforcement.NewEnforcementRepo(db)
	for _, test := range []struct {
		name      string
		effective string
	}{
		{"denied user retained", `{"inbounds":[{"tag":"business","protocol":"vless","settings":{"clients":[{"email":"keep@example.test","id":"11111111-1111-4111-8111-111111111111"},{"email":"drop@example.test","id":"22222222-2222-4222-8222-222222222222"}]}}]}`},
		{"authentication changed", `{"inbounds":[{"tag":"business","protocol":"vless","settings":{"clients":[{"email":"keep@example.test","id":"33333333-3333-4333-8333-333333333333"}]}}]}`},
		{"business tag missing", `{"inbounds":[]}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := ApplyEnforcementRequest{Plan: plan, RevisionID: "revision-a", CoreType: "xray",
				Core:           xray.ConfiguredCore{Binary: "/actual/xray", ConfigPath: "/actual/config.json"},
				CompleteConfig: complete, EffectiveConfig: []byte(test.effective), APIAddress: "127.0.0.1:10085"}
			report, err := ApplyEnforcementPlan(context.Background(), xray.NewRuntimeStatusProvider(), repo, request)
			if err == nil || !strings.Contains(err.Error(), "match effective config") || report.Complete || report.CoreBootID != "" {
				t.Fatalf("mismatched effective config was accepted before runtime: %#v, %v", report, err)
			}
		})
	}
}
