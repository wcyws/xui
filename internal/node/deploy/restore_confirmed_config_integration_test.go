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

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

// The controlled Start harness isolates the host unit. Revision, Bundle,
// Node DB, current F01/F05, and the pinned Xray process are production paths.
func TestRestoreConfirmedConfigProductionSourceAndCurrentRestrictions(t *testing.T) {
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
	const nodeID, revisionID = "recovery-node", "confirmed-revision"
	now := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	complete := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	complete = bytes.Replace(complete, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test"`),
		[]byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`), 1)
	if !bytes.Contains(complete, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`)) {
		t.Fatal("old source lacks full Hysteria authentication")
	}
	built := matchedInstallTestBundle(t, ctx, root, nodeID, revisionID, complete, now)
	oldReceived := matchedInstallTestWire(t, root, "old-received.json", built)
	oldWire, err := os.ReadFile(oldReceived)
	if err != nil {
		t.Fatal(err)
	}
	var oldBundlePolicy contractpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(built.TrafficPolicy(), &oldBundlePolicy); err != nil || oldBundlePolicy.ValidateFull() != nil {
		t.Fatalf("old production Bundle policy: %v", err)
	}
	if !oldBundlePolicy.ClientEligibilities[0].Eligible {
		t.Fatal("old Bundle should allow keep client")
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
	if err := core.NewMetaRepository(db).SetMeta(core.NodeIDMetaKey, nodeID); err != nil {
		t.Fatal(err)
	}
	policy := statepolicy.NewRepository(db)
	currentPolicy := effectiveTestPolicy()
	currentPolicy.ClientEligibilities[0] = contractpolicy.ClientEligibility{ClientID: "keep", Reason: "quota_exhausted"}
	if err := policy.ReplaceCurrentTrafficPolicy(ctx, currentPolicy); err != nil {
		t.Fatal(err)
	}
	counter := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: nodeID}
	if _, err := counter.AddDelta(scope, counters.TrafficDelta{Uplink: 500, Downlink: 500}, 8, 400, 400, "old-boot"); err != nil {
		t.Fatal(err)
	}
	beforeCounter, err := counter.Get(scope)
	if err != nil || beforeCounter.CycleUsage != 8 {
		t.Fatalf("production counter cycle: %v", err)
	}
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, complete, 0o640); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	oldRunning := stateslots.RunningConfigState{
		RequestedRevisionID: revisionID, RunningRevisionID: revisionID,
		CoreType: built.Manifest().CoreType, CoreVersion: built.Manifest().CoreVersion,
		BinaryPath: binary, ConfigPath: active, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	if err := RetainAppliedBundle(oldReceived, dbPath, oldRunning, configured); err != nil {
		t.Fatal(err)
	}
	running := stateslots.NewRunningConfigRepo(db)
	if err := running.Upsert(oldRunning); err != nil {
		t.Fatal(err)
	}
	runtime := newEffectiveTestRuntime(t, root)
	if status, err := runtime.StartConfiguredCore(ctx, configured); err != nil || status.PID <= 0 {
		t.Fatalf("start confirmed official Core: %v", err)
	}
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 2)
	initialBoot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil || initialBoot == "" {
		t.Fatalf("initial Core boot: %v", err)
	}

	input := ConfirmedConfigRecoveryInput{
		StateDBPath: dbPath, Running: running, Core: configured, NodeID: nodeID,
		PolicyReader: policy, Counter: counter, Now: now, Runtime: runtime,
		EnforcementRuntime: xray.NewRuntimeStatusProvider(), Reports: enforcement.NewEnforcementRepo(db), APIAddress: apiAddress,
	}
	currentPlan, err := quota.EvaluateAllPolicies(ctx, nodeID, policy, counter, now)
	if err != nil || currentPlan.Inbounds[0].Members[0].Decision.Allowed {
		t.Fatalf("current F01 should deny old-allowed client: %v", err)
	}
	invalid := bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalid, complete) {
		t.Fatal("candidate was not made invalid")
	}
	failedCandidate, err := InstallEffectiveConfig(ctx, runtime, EffectiveInstallInput{
		RevisionID: "failed-candidate", Core: configured, CompleteConfig: invalid, Plan: currentPlan,
	})
	if err == nil || !errors.Is(err, xray.ErrConfigInvalid) || failedCandidate.Check.TestResult.ExitCode != 23 ||
		failedCandidate.ConfigReplaced || runtime.stops != 0 {
		t.Fatalf("official candidate rejection or current Core changed: %v", err)
	}
	if status, err := runtime.StopActive(ctx); err != nil || status.PID != 0 {
		t.Fatalf("stop before recovery: %v", err)
	}

	restored, err := RestoreConfirmedConfig(ctx, input)
	if err != nil || !restored.Restored || restored.FailurePhase != "" ||
		restored.RevisionID != revisionID || restored.CoreType != oldRunning.CoreType ||
		restored.CoreVersion != oldRunning.CoreVersion || restored.Core != configured ||
		!reflect.DeepEqual(restored.Plan, currentPlan) || !restored.Install.ConfigReplaced ||
		restored.Install.Check.TestResult.ExitCode != 0 || restored.Install.RebuiltStatus.PID <= 0 ||
		!restored.Enforcement.Complete || restored.Enforcement.CoreBootID == initialBoot ||
		len(restored.Enforcement.Recorded) != 7 {
		t.Fatalf("confirmed source recovery and current F05: %v", err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 0)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	if boot, err := input.EnforcementRuntime.GetXrayBootID(ctx); err != nil || boot != restored.Enforcement.CoreBootID {
		t.Fatalf("restored Core boot differs from F05: %v", err)
	}
	effective, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(effective, restored.Install.EffectiveConfig) ||
		bytes.Contains(effective, []byte("hy-drop-auth")) || bytes.Contains(effective, []byte(`"email":"keep@example.test"`)) {
		t.Fatalf("current effective file did not filter old-allowed clients: %v", err)
	}
	if source, err := os.ReadFile(currentBundlePath(dbPath, revisionID)); err != nil || !bytes.Equal(source, oldWire) {
		t.Fatalf("immutable original Bundle changed: %v", err)
	}
	if selected, err := ReadCurrentBundle(dbPath, running, configured); err != nil ||
		selected.RevisionID != revisionID || !bytes.Equal(selected.CompleteConfig, complete) {
		t.Fatalf("confirmed revision no longer selects complete original auth: %v", err)
	}
	if rows, err := input.Reports.List(); err != nil || len(rows) != len(restored.Enforcement.Recorded) {
		t.Fatalf("successful F05 reports not persisted: %v", err)
	}
	if current, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(current, currentPolicy) {
		t.Fatalf("current policy changed: %v", err)
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("cycle, cumulative, or raw counter changed: %v", err)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &oldRunning) {
		t.Fatalf("recovery advanced outer running record: %v", err)
	}

	currentPolicy.ClientEligibilities[3] = contractpolicy.ClientEligibility{ClientID: "hy-drop", Eligible: true}
	if err := policy.ReplaceCurrentTrafficPolicy(ctx, currentPolicy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_inbound_report BEFORE UPDATE ON enforcement_states
WHEN NEW.scope_type = 'inbound' BEGIN SELECT RAISE(FAIL, 'recovery inbound report rejected'); END`); err != nil {
		t.Fatal(err)
	}
	partial, err := RestoreConfirmedConfig(ctx, input)
	var domainErr *derrors.DomainError
	if err == nil || partial.FailurePhase != "enforcement" || partial.Restored ||
		partial.RevisionID != revisionID || !partial.Install.ConfigReplaced || partial.Install.RebuiltStatus.PID <= 0 ||
		partial.Enforcement.Complete || len(partial.Enforcement.Recorded) != 4 ||
		!errors.As(err, &domainErr) || domainErr.Err == nil || !errors.Is(err, domainErr.Err) ||
		!strings.Contains(domainErr.Err.Error(), "recovery inbound report rejected") {
		t.Fatalf("partial F05 write failure, stage, facts, and cause: %v", err)
	}
	if partial.Enforcement.CoreBootID == restored.Enforcement.CoreBootID || partial.Enforcement.CoreBootID == "" {
		t.Fatal("partial F05 lacks the new real Core boot")
	}
	if row, err := input.Reports.Get(counters.TrafficScope{Type: "client", ID: "hy-drop"}); err != nil || !row.Allowed {
		t.Fatalf("newly allowed client report was not committed before inbound failure: %v", err)
	}
	if current, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(current, currentPolicy) {
		t.Fatalf("partial failure changed current policy: %v", err)
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("partial failure changed counter: %v", err)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &oldRunning) {
		t.Fatalf("partial failure advanced running record: %v", err)
	}
}
