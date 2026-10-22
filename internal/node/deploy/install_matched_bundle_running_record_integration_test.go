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
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

// The controlled Start harness protects the host unit. Bundle construction,
// Node DB, F01, F05 and the pinned Core use production implementations.
func TestInstallMatchedBundleWithRunningRecordProductionBundleAndCore(t *testing.T) {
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
	const nodeID, revisionID = "retain-node", "retain-revision"
	now := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	complete := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	withLevel := bytes.Replace(complete, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test"`), []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`), 1)
	if bytes.Equal(withLevel, complete) {
		t.Fatal("test did not add the dropped user's level")
	}
	complete = withLevel
	built := matchedInstallTestBundle(t, ctx, root, nodeID, revisionID, complete, now)
	received := matchedInstallTestWire(t, root, "received.json", built)
	wire, err := os.ReadFile(received)
	if err != nil {
		t.Fatal(err)
	}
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
	oldQuota := int64(5)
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

	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, complete, 0o640); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	previousManifest := built.Manifest()
	previousManifest.RevisionID = "previous-revision"
	previous := matchedInstallTestVariant(t, root, "previous.json", previousManifest, built, nil, nil)
	previousWire, err := os.ReadFile(previous)
	if err != nil {
		t.Fatal(err)
	}
	previousObserved := stateslots.RunningConfigState{
		RequestedRevisionID: previousManifest.RevisionID, RunningRevisionID: previousManifest.RevisionID,
		CoreType: previousManifest.CoreType, CoreVersion: previousManifest.CoreVersion,
		BinaryPath: binary, ConfigPath: active, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	if err := RetainAppliedBundle(previous, dbPath, previousObserved, configured); err != nil {
		t.Fatal(err)
	}
	running := stateslots.NewRunningConfigRepo(db)
	if err := running.Upsert(previousObserved); err != nil {
		t.Fatal(err)
	}
	assertPreviousAndCounter := func() {
		t.Helper()
		oldSource, err := os.ReadFile(currentBundlePath(dbPath, previousManifest.RevisionID))
		if err != nil || !bytes.Equal(oldSource, previousWire) {
			t.Fatalf("previous source changed: %v", err)
		}
		got, err := counter.Get(scope)
		if err != nil || !reflect.DeepEqual(got, beforeCounter) {
			t.Fatalf("counter changed: %#v, %v", got, err)
		}
	}
	runtime := newEffectiveTestRuntime(t, root)
	if started, err := runtime.StartConfiguredCore(ctx, configured); err != nil || started.PID <= 0 {
		t.Fatalf("old official Core: %#v, %v", started, err)
	}
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 2)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 2)
	reports := enforcement.NewEnforcementRepo(db)
	sourceInput := MatchedBundleSourceRetentionInput{
		PolicyCommit: MatchedBundlePolicyCommitInput{
			Enforcement: MatchedBundleEnforcementInput{
				Install: MatchedBundleInstallInput{
					Eligibility:  statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db)),
					ReceivedPath: received, Target: NewBundleTargetValidator(meta), Counter: counter,
					Runtime: runtime, Core: configured, Now: now,
				},
				EnforcementRuntime: xray.NewRuntimeStatusProvider(), Reports: reports, APIAddress: apiAddress,
			},
			PolicyStore: policy,
		},
		StateDBPath: dbPath,
	}
	input := MatchedBundleRunningRecordInput{SourceRetention: sourceInput, Running: running}
	noRunning := input
	noRunning.Running = nil
	preflight, err := InstallMatchedBundleWithRunningRecord(ctx, noRunning)
	if err == nil || preflight.FailurePhase != "input" || preflight.Recorded != nil || runtime.stops != 0 {
		t.Fatalf("running dependency preflight = %#v, %v; stops=%d", preflight, err, runtime.stops)
	}

	invalidConfig := bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, complete) {
		t.Fatal("test did not corrupt outbound protocol")
	}
	invalid := matchedInstallTestVariant(t, root, "invalid.json", built.Manifest(), built, invalidConfig, nil)
	bad := input
	bad.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = invalid
	failedInstall, err := InstallMatchedBundleWithRunningRecord(ctx, bad)
	if err == nil || failedInstall.FailurePhase != "install" || failedInstall.Recorded != nil ||
		failedInstall.SourceRetention.SourceRetained || !errors.Is(err, xray.ErrConfigInvalid) ||
		failedInstall.SourceRetention.PolicyCommit.Matched.Install.Check.TestResult.ExitCode != 23 ||
		failedInstall.SourceRetention.PolicyCommit.Matched.Install.ConfigReplaced ||
		failedInstall.SourceRetention.PolicyCommit.Policy.Applied || runtime.stops != 0 {
		t.Fatalf("official install rejection = %#v, %v; stops=%d", failedInstall, err, runtime.stops)
	}
	t.Logf("official config rejection: exit=%d, cause=%v", failedInstall.SourceRetention.PolicyCommit.Matched.Install.Check.TestResult.ExitCode, err)
	if _, err := os.Stat(currentBundlePath(dbPath, revisionID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("front-stage failure retained new source: %v", err)
	}
	if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, oldPolicy) {
		t.Fatalf("front-stage failure changed old policy: %#v, %v", got, err)
	}
	assertPreviousAndCounter()
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &previousObserved) {
		t.Fatalf("front-stage rejection advanced running: %#v, %v", got, err)
	}

	applied, err := InstallMatchedBundleWithRunningRecord(ctx, input)
	if err != nil || applied.FailurePhase != "" || applied.Recorded == nil ||
		!applied.SourceRetention.SourceRetained ||
		!applied.SourceRetention.PolicyCommit.Policy.Applied ||
		!applied.SourceRetention.PolicyCommit.Matched.Install.ConfigReplaced ||
		applied.SourceRetention.PolicyCommit.Matched.Install.RebuiltStatus.PID <= 0 ||
		!applied.SourceRetention.PolicyCommit.Enforcement.Complete ||
		!applied.SourceRetention.PolicyCommit.Enforcement.CoreRebuilt ||
		applied.SourceRetention.PolicyCommit.Enforcement.RevisionID != revisionID ||
		len(applied.SourceRetention.PolicyCommit.Enforcement.Recorded) != 7 {
		t.Fatalf("same Bundle install, F05, policy and source = %#v, %v", applied, err)
	}
	source, err := os.ReadFile(currentBundlePath(dbPath, revisionID))
	if err != nil || !bytes.Equal(source, wire) {
		t.Fatalf("retained source is not received wire: %v", err)
	}
	effective, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(effective, applied.SourceRetention.PolicyCommit.Matched.Install.EffectiveConfig) ||
		bytes.Contains(effective, []byte("hy-drop-auth")) || bytes.Contains(effective, []byte("hy-drop@example.test")) {
		t.Fatalf("effective file did not filter disabled user: %v", err)
	}
	retained, err := decodeCurrentBundle(source)
	if err != nil || !bytes.Contains(retained.CoreConfig(), []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`)) ||
		!bytes.Equal(retained.CoreConfig(), complete) {
		t.Fatal("original source lost disabled user's auth/email/level")
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 1)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	if boot, err := input.SourceRetention.PolicyCommit.Enforcement.EnforcementRuntime.GetXrayBootID(ctx); err != nil ||
		boot != applied.SourceRetention.PolicyCommit.Enforcement.CoreBootID || boot == "" {
		t.Fatalf("current Core boot differs from F05: %q, %v", boot, err)
	}
	rows, err := reports.List()
	if err != nil || len(rows) != len(applied.SourceRetention.PolicyCommit.Enforcement.Recorded) {
		t.Fatalf("persisted F05 reports = %#v, %v", rows, err)
	}
	byScope := make(map[counters.TrafficScope]enforcement.EnforcementState, len(rows))
	for _, row := range rows {
		byScope[row.Scope] = row
	}
	for _, recorded := range applied.SourceRetention.PolicyCommit.Enforcement.Recorded {
		if byScope[recorded.Scope] != recorded {
			t.Fatalf("F05 report differs from persisted row: %#v", recorded)
		}
	}
	gotPolicy, err := policy.CurrentTrafficPolicy(ctx)
	if err != nil || !reflect.DeepEqual(gotPolicy, candidate) {
		t.Fatalf("same seven-field policy = %#v, %v", gotPolicy, err)
	}
	assertPreviousAndCounter()
	wantRunning := &stateslots.RunningConfigState{
		RequestedRevisionID: revisionID, RunningRevisionID: revisionID,
		CoreType: built.Manifest().CoreType, CoreVersion: built.Manifest().CoreVersion,
		BinaryPath: binary, ConfigPath: active,
		RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	if !reflect.DeepEqual(applied.Recorded, wantRunning) {
		t.Fatalf("recorded running state = %#v, want %#v", applied.Recorded, wantRunning)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, wantRunning) {
		t.Fatalf("same DB running state = %#v, %v", got, err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	reopenedRunning := stateslots.NewRunningConfigRepo(reopened)
	if got, err := reopenedRunning.Get(); err != nil || !reflect.DeepEqual(got, wantRunning) {
		t.Fatalf("reopened running state = %#v, %v", got, err)
	}
	selected, err := ReadCurrentBundle(dbPath, reopenedRunning, configured)
	if err != nil || selected.RevisionID != revisionID || selected.CoreType != wantRunning.CoreType ||
		selected.CoreVersion != wantRunning.CoreVersion || selected.Core != configured ||
		!bytes.Equal(selected.CompleteConfig, complete) ||
		!bytes.Contains(selected.CompleteConfig, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`)) {
		t.Fatalf("reopened current Bundle = %#v, %v", selected, err)
	}
	if got, err := counters.NewCounterRepo(reopened).Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("reopened counter changed: %#v, %v", got, err)
	}

	const nextRevisionID = "next-revision"
	nextBuilt := matchedInstallTestBundle(t, ctx, root, nodeID, nextRevisionID, complete, now)
	nextReceived := matchedInstallTestWire(t, root, "next-received.json", nextBuilt)
	nextWire, err := os.ReadFile(nextReceived)
	if err != nil {
		t.Fatal(err)
	}
	nextInput := input
	nextInput.Running = reopenedRunning
	nextInput.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = nextReceived
	nextInput.SourceRetention.PolicyCommit.Enforcement.Install.Target = NewBundleTargetValidator(core.NewMetaRepository(reopened))
	nextInput.SourceRetention.PolicyCommit.Enforcement.Install.Counter = counters.NewCounterRepo(reopened)
	nextInput.SourceRetention.PolicyCommit.Enforcement.Install.Eligibility = statepolicy.NewEligibilityStore(core.NewMetaRepository(reopened), statepolicy.NewRepository(reopened))
	nextInput.SourceRetention.PolicyCommit.Enforcement.Reports = enforcement.NewEnforcementRepo(reopened)
	nextInput.SourceRetention.PolicyCommit.PolicyStore = statepolicy.NewRepository(reopened)
	if _, err := reopened.Exec(`CREATE TRIGGER reject_running_config_update
BEFORE UPDATE ON running_config
BEGIN
    SELECT RAISE(ABORT, 'running config write failure');
END`); err != nil {
		t.Fatal(err)
	}
	failedRecord, err := InstallMatchedBundleWithRunningRecord(ctx, nextInput)
	var domainErr *derrors.DomainError
	if err == nil || failedRecord.FailurePhase != "record" || failedRecord.Recorded != nil ||
		!errors.As(err, &domainErr) || domainErr.Err == nil ||
		!strings.Contains(domainErr.Err.Error(), "running config write failure") ||
		!failedRecord.SourceRetention.SourceRetained ||
		!failedRecord.SourceRetention.PolicyCommit.Policy.Applied ||
		!failedRecord.SourceRetention.PolicyCommit.Enforcement.Complete ||
		failedRecord.SourceRetention.PolicyCommit.Enforcement.RevisionID != nextRevisionID ||
		failedRecord.SourceRetention.PolicyCommit.Enforcement.CoreBootID == "" ||
		len(failedRecord.SourceRetention.PolicyCommit.Enforcement.Recorded) != 7 ||
		failedRecord.SourceRetention.PolicyCommit.Matched.Manifest.RevisionID != nextRevisionID ||
		failedRecord.SourceRetention.PolicyCommit.Matched.Install.RebuiltStatus.PID <= 0 {
		t.Fatalf("different-revision SQLite running write failure = %#v, %v", failedRecord, err)
	}
	if retainedNext, err := os.ReadFile(currentBundlePath(dbPath, nextRevisionID)); err != nil || !bytes.Equal(retainedNext, nextWire) {
		t.Fatalf("second revision source not retained before record failure: %v", err)
	}
	if got, err := reopenedRunning.Get(); err != nil || !reflect.DeepEqual(got, wantRunning) {
		t.Fatalf("record failure advanced prior running row: %#v, %v", got, err)
	}
	if got, err := counters.NewCounterRepo(reopened).Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("record failure changed counter: %#v, %v", got, err)
	}
}
