package deploy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"modernc.org/sqlite"
)

// Start is isolated from the host unit; the Bundle, Node DB, Core and F05
// providers are production implementations. This does not prove Agent binding.
func TestInstallMatchedBundleWithPolicyCommitProductionBundleAndCore(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatalf("pinned official Xray: %v, %s", err, version)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	root := t.TempDir()
	const nodeID, revisionID = "commit-node", "commit-revision"
	now := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	complete := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	built := matchedInstallTestBundle(t, ctx, root, nodeID, revisionID, complete, now)
	received := matchedInstallTestWire(t, root, "received.json", built)
	var candidate contractpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(built.TrafficPolicy(), &candidate); err != nil || candidate.ValidateFull() != nil {
		t.Fatalf("production seven-field Bundle policy: %v", err)
	}

	dbPath := filepath.Join(root, "node.db")
	db, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	meta := core.NewMetaRepository(db)
	if err := meta.SetMeta(core.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	policy := statepolicy.NewRepository(db)
	oldPolicy := effectiveTestPolicy()
	oldQuota := int64(5) // The candidate permits CycleUsage=8; this stored policy does not.
	oldPolicy.NodeQuotaBytes = &oldQuota
	if err := policy.ReplaceCurrentTrafficPolicy(ctx, oldPolicy); err != nil {
		t.Fatal(err)
	}
	counter := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: nodeID}
	if _, err := counter.AddDelta(scope, counters.TrafficDelta{Uplink: 500, Downlink: 500}, 8, 400, 400, "old-boot"); err != nil {
		t.Fatal(err)
	}
	beforeCounter, err := counter.Get(scope)
	if err != nil || beforeCounter.CycleUsage != 8 {
		t.Fatalf("exact production cycle counter: %#v, %v", beforeCounter, err)
	}
	assertPolicy := func(want contractpolicy.TrafficPolicyDocument) {
		t.Helper()
		got, err := policy.CurrentTrafficPolicy(ctx)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("current full policy = %#v, %v; want %#v", got, err, want)
		}
	}
	assertCounter := func() {
		t.Helper()
		got, err := counter.Get(scope)
		if err != nil || !reflect.DeepEqual(got, beforeCounter) {
			t.Fatalf("counter changed from %#v to %#v: %v", beforeCounter, got, err)
		}
	}

	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, complete, 0o640); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	runtime := newEffectiveTestRuntime(t, root)
	if started, err := runtime.StartConfiguredCore(ctx, configured); err != nil || started.PID <= 0 {
		t.Fatalf("old official Core: %#v, %v", started, err)
	}
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 2)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 2)
	reports := enforcement.NewEnforcementRepo(db)
	input := MatchedBundlePolicyCommitInput{
		Enforcement: MatchedBundleEnforcementInput{
			Install: MatchedBundleInstallInput{
				Eligibility:  statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db)),
				ReceivedPath: received, Target: NewBundleTargetValidator(meta), Counter: counter,
				Runtime: runtime, Core: configured, Now: now,
			},
			EnforcementRuntime: xray.NewRuntimeStatusProvider(), Reports: reports, APIAddress: apiAddress,
		},
		PolicyStore: policy,
	}
	missing := input
	missing.PolicyStore = nil
	preflight, err := InstallMatchedBundleWithPolicyCommit(ctx, missing)
	if err == nil || preflight.FailurePhase != "input" || preflight.Policy.Applied ||
		preflight.Matched.ReceivedPath != "" || runtime.stops != 0 {
		t.Fatalf("policy dependency preflight = %#v, %v; stops=%d", preflight, err, runtime.stops)
	}
	assertPolicy(oldPolicy)

	invalidConfig := bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, complete) {
		t.Fatal("test did not corrupt outbound protocol")
	}
	invalid := matchedInstallTestVariant(t, root, "invalid.json", built.Manifest(), built, invalidConfig, nil)
	bad := input
	bad.Enforcement.Install.ReceivedPath = invalid
	failedInstall, err := InstallMatchedBundleWithPolicyCommit(ctx, bad)
	if err == nil || failedInstall.FailurePhase != "install" || failedInstall.Matched.FailurePhase != "install" ||
		!errors.Is(err, xray.ErrConfigInvalid) || failedInstall.Matched.Install.Check.TestResult.ExitCode != 23 ||
		failedInstall.Matched.Install.ConfigReplaced || failedInstall.Matched.Plan.NodeID != nodeID ||
		failedInstall.Enforcement.CoreBootID != "" || failedInstall.Policy.Applied || runtime.stops != 0 {
		t.Fatalf("official install rejection = %#v, %v; stops=%d", failedInstall, err, runtime.stops)
	}
	if rows, err := reports.List(); err != nil || len(rows) != 0 {
		t.Fatalf("install rejection entered F05: %#v, %v", rows, err)
	}
	assertPolicy(oldPolicy)
	assertCounter()

	applied, err := InstallMatchedBundleWithPolicyCommit(ctx, input)
	if err != nil || applied.FailurePhase != "" || !applied.Policy.Applied ||
		applied.Matched.ReceivedPath != received || applied.Matched.Manifest.RevisionID != revisionID ||
		!bytes.Equal(applied.Matched.CompleteConfig, complete) ||
		!bytes.Equal(applied.Matched.TrafficPolicyJSON, built.TrafficPolicy()) ||
		!reflect.DeepEqual(applied.Matched.TrafficPolicy, candidate) ||
		!applied.Matched.Install.ConfigReplaced || applied.Matched.Install.RebuiltStatus.PID <= 0 ||
		!applied.Enforcement.Complete || applied.Enforcement.RevisionID != revisionID ||
		len(applied.Enforcement.Recorded) != 7 || applied.Enforcement.CoreBootID == "" || runtime.stops != 1 {
		t.Fatalf("same Bundle Install to F05 to policy = %#v, %v; stops=%d", applied, err, runtime.stops)
	}
	if !bytes.Contains(applied.Matched.CompleteConfig, []byte("hy-drop-auth")) ||
		!bytes.Contains(applied.Matched.CompleteConfig, []byte("22222222-2222-4222-8222-222222222222")) ||
		bytes.Contains(applied.Matched.Install.EffectiveConfig, []byte("hy-drop-auth")) {
		t.Fatal("original authentication or effective restriction differs")
	}
	if actual, err := os.ReadFile(active); err != nil || !bytes.Equal(actual, applied.Matched.Install.EffectiveConfig) {
		t.Fatalf("actual effective file: %v", err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 1)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	if boot, err := input.Enforcement.EnforcementRuntime.GetXrayBootID(ctx); err != nil ||
		boot != applied.Enforcement.CoreBootID ||
		!strings.HasPrefix(boot, strconv.Itoa(applied.Matched.Install.RebuiltStatus.PID)+":") {
		t.Fatalf("actual Core boot differs from F05: %q, %v", boot, err)
	}
	rows, err := reports.List()
	if err != nil || len(rows) != 7 {
		t.Fatalf("F05 persisted reports = %#v, %v", rows, err)
	}
	byScope := make(map[counters.TrafficScope]enforcement.EnforcementState, len(rows))
	for _, row := range rows {
		byScope[row.Scope] = row
	}
	for _, recorded := range applied.Enforcement.Recorded {
		if byScope[recorded.Scope] != recorded {
			t.Fatalf("F05 persisted row differs from same-Plan receipt: %#v", recorded)
		}
	}
	for _, client := range []struct {
		id      string
		allowed bool
	}{{"keep", true}, {"drop", false}, {"hy-keep", true}, {"hy-drop", false}} {
		if byScope[counters.TrafficScope{Type: "client", ID: client.id}].Allowed != client.allowed {
			t.Fatalf("F05 client decision differs for %s", client.id)
		}
	}
	if !byScope[scope].Allowed {
		t.Fatal("F05 node decision differs from this Bundle Plan")
	}
	assertPolicy(candidate)
	reopened, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	fromDisk, err := statepolicy.NewRepository(reopened).CurrentTrafficPolicy(ctx)
	reopened.Close()
	if err != nil || !reflect.DeepEqual(fromDisk, candidate) {
		t.Fatalf("reopened same seven-field policy = %#v, %v", fromDisk, err)
	}
	assertCounter()

	if err := policy.ReplaceCurrentTrafficPolicy(ctx, oldPolicy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_node_report BEFORE UPDATE ON enforcement_states
		WHEN NEW.scope_type = 'node' AND NEW.scope_id = 'commit-node'
		BEGIN SELECT RAISE(FAIL, 'node report rejected'); END`); err != nil {
		t.Fatal(err)
	}
	partial, err := InstallMatchedBundleWithPolicyCommit(ctx, input)
	var sqliteErr *sqlite.Error
	if err == nil || partial.FailurePhase != "enforcement" || !errors.As(err, &sqliteErr) ||
		!strings.Contains(err.Error(), "node report rejected") || partial.Policy.Applied ||
		!partial.Matched.Install.ConfigReplaced || partial.Matched.Install.RebuiltStatus.PID <= 0 ||
		partial.Enforcement.Complete || len(partial.Enforcement.Recorded) != 6 ||
		partial.Enforcement.CoreBootID == "" || runtime.stops != 2 {
		t.Fatalf("real F05 report failure = %#v, %v; stops=%d", partial, err, runtime.stops)
	}
	assertPolicy(oldPolicy)
	assertCounter()
	if _, err := db.Exec(`DROP TRIGGER reject_node_report`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_policy_update BEFORE UPDATE ON current_traffic_policy
		BEGIN SELECT RAISE(ABORT, 'policy store rejected'); END`); err != nil {
		t.Fatal(err)
	}
	failedPolicy, err := InstallMatchedBundleWithPolicyCommit(ctx, input)
	if err == nil || failedPolicy.FailurePhase != "policy" || !errors.As(err, &sqliteErr) ||
		!strings.Contains(err.Error(), "policy store rejected") || failedPolicy.Policy.Applied ||
		!failedPolicy.Matched.Install.ConfigReplaced || failedPolicy.Matched.Install.RebuiltStatus.PID <= 0 ||
		!failedPolicy.Enforcement.Complete || len(failedPolicy.Enforcement.Recorded) != 7 ||
		failedPolicy.Enforcement.CoreBootID == "" || runtime.stops != 3 {
		t.Fatalf("real policy SQLite failure = %#v, %v; stops=%d", failedPolicy, err, runtime.stops)
	}
	assertPolicy(oldPolicy)
	assertCounter()
}
