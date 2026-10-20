package quota

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	statecore "github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	"github.com/wcyws/xui/internal/node/xray"
)

// This public F05 regression uses an explicit runtime boundary. It proves
// matching and persisted decisions, not a real Core or Agent installation.
type managementOnlyRuntime struct{}

func (managementOnlyRuntime) GetXrayBootID(context.Context) (string, error) {
	return "123:456", nil
}
func (managementOnlyRuntime) RestartActive(context.Context) (xray.RuntimeStatus, error) {
	return xray.RuntimeStatus{}, fmt.Errorf("management-only plan must not restart Core")
}
func (managementOnlyRuntime) ReplaceHysteriaUsers(context.Context, xray.ConfiguredCore, []byte) (xray.ReplaceHysteriaUsersResult, error) {
	return xray.ReplaceHysteriaUsersResult{}, fmt.Errorf("management-only plan must not replace business users")
}

func TestApplyEnforcementPlanAfterLastRelayRemoval(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	db, err := statecore.OpenStateDB(filepath.Join(root, "node.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	reports := enforcement.NewEnforcementRepo(db)
	config := []byte(`{"inbounds":[{"tag":"xui-api","protocol":"dokodemo-door","listen":"127.0.0.1","port":10085,"settings":{"address":"127.0.0.1","network":"tcp"}}]}`)
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, config, 0o600); err != nil {
		t.Fatal(err)
	}
	request := ApplyEnforcementRequest{
		Plan:       EnforcementPlan{NodeID: "landing", Node: Decision{Allowed: true}, Inbounds: []InboundPlan{}},
		RevisionID: "after-delete", CoreType: "xray",
		Core:           xray.ConfiguredCore{Binary: "/fixture/xray", ConfigPath: active},
		CompleteConfig: config, EffectiveConfig: config, APIAddress: "127.0.0.1:10085",
		RebuiltStatus: &xray.RuntimeStatus{PID: 123},
	}
	for _, decision := range []Decision{{Allowed: true}, {Reason: "node_quota"}, {Allowed: true}} {
		request.Plan.Node = decision
		report, err := ApplyEnforcementPlan(ctx, managementOnlyRuntime{}, reports, request)
		if err != nil || !report.Complete || len(report.Actions) != 0 || report.CoreBootID != "123:456" {
			t.Fatalf("management-only current decision %+v: report=%+v err=%v", decision, report, err)
		}
		rows, err := reports.List()
		if err != nil || len(rows) != 1 || rows[0].Scope.Type != "node" || rows[0].Scope.ID != "landing" ||
			rows[0].Allowed != decision.Allowed || rows[0].Reason != decision.Reason {
			t.Fatalf("node decision not persisted exactly: %+v, %v", rows, err)
		}
		request.Previous = &report
		request.RebuiltStatus = nil
	}
	valid := request
	for _, invalid := range []string{
		`{}`,
		`{"inbounds":[]}`,
		`{"inbounds":[{"tag":"business","protocol":"vless","settings":{"clients":[]}}]}`,
		`{"inbounds":[{"tag":"unowned","protocol":"socks"}]}`,
		`{"inbounds":[{"tag":"xui-api","protocol":"dokodemo-door"},{"tag":"extra","protocol":"socks"}]}`,
	} {
		request.Previous = nil
		request.RebuiltStatus = &xray.RuntimeStatus{PID: 123}
		request.CompleteConfig = []byte(invalid)
		request.EffectiveConfig = []byte(invalid)
		report, err := ApplyEnforcementPlan(ctx, managementOnlyRuntime{}, reports, request)
		if err == nil || report.Complete || report.CoreBootID != "" || len(report.Recorded) != 0 {
			t.Fatalf("unmatched empty plan accepted: %s, %+v, %v", invalid, report, err)
		}
	}
	for _, candidate := range []string{
		`{"inbounds":[]}`,
		`{"inbounds":[{"tag":"xui-api","protocol":"dokodemo-door"},{"tag":"extra","protocol":"socks"}]}`,
		strings.ReplaceAll(string(config), "10085", "10086"),
		strings.ReplaceAll(string(config), "127.0.0.1", "0.0.0.0"),
		`{"api":{"tag":"changed"},"inbounds":[{"tag":"xui-api","protocol":"dokodemo-door","listen":"127.0.0.1","port":10085,"settings":{"address":"127.0.0.1","network":"tcp"}}]}`,
	} {
		request = valid
		request.EffectiveConfig = []byte(candidate)
		report, err := ApplyEnforcementPlan(ctx, managementOnlyRuntime{}, reports, request)
		if err == nil || report.Complete || report.CoreBootID != "" || len(report.Recorded) != 0 {
			t.Fatalf("changed management candidate accepted: %s, %+v, %v", candidate, report, err)
		}
	}
	for _, test := range []struct {
		name   string
		mutate func(*ApplyEnforcementRequest)
	}{
		{"no current receipt or rebuild", func(r *ApplyEnforcementRequest) { r.Previous = nil }},
		{"another boot", func(r *ApplyEnforcementRequest) { r.Previous.CoreBootID = "123:455" }},
		{"partial receipt", func(r *ApplyEnforcementRequest) { r.Previous.Complete = false }},
		{"another API binding", func(r *ApplyEnforcementRequest) { r.APIAddress = "127.0.0.1:10086" }},
		{"wrong rebuilt PID", func(r *ApplyEnforcementRequest) {
			r.Previous = nil
			r.RebuiltStatus = &xray.RuntimeStatus{PID: 124}
		}},
		{"actual file mismatch", func(r *ApplyEnforcementRequest) {
			if err := os.WriteFile(active, []byte(`{"inbounds":[]}`), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			request = valid
			previous := *valid.Previous
			request.Previous = &previous
			before, err := reports.List()
			if err != nil {
				t.Fatal(err)
			}
			test.mutate(&request)
			report, err := ApplyEnforcementPlan(ctx, managementOnlyRuntime{}, reports, request)
			if err == nil || report.Complete || len(report.Recorded) != 0 || len(report.Actions) != 0 {
				t.Fatalf("invalid current runtime accepted: %+v, %v", report, err)
			}
			after, err := reports.List()
			if err != nil || !reflect.DeepEqual(before, after) {
				t.Fatalf("rejected runtime changed reports: %+v, %v", after, err)
			}
		})
	}
}
