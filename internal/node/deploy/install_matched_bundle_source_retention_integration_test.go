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
func TestInstallMatchedBundleWithSourceRetentionProductionBundleAndCore(t *testing.T) {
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
	// A previously confirmed source is fixture state; this test does not wire a
	// production RunningConfigRepo.Upsert or claim complete Apply/ready.
	previousObserved := stateslots.RunningConfigState{
		RequestedRevisionID: previousManifest.RevisionID, RunningRevisionID: previousManifest.RevisionID,
		CoreType: previousManifest.CoreType, CoreVersion: previousManifest.CoreVersion,
		BinaryPath: binary, ConfigPath: active, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	if err := RetainAppliedBundle(previous, dbPath, previousObserved, configured); err != nil {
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
	input := MatchedBundleSourceRetentionInput{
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
	noDB := input
	noDB.StateDBPath = ""
	preflight, err := InstallMatchedBundleWithSourceRetention(ctx, noDB)
	if err == nil || preflight.FailurePhase != "input" || preflight.SourceRetained || runtime.stops != 0 {
		t.Fatalf("source dependency preflight = %#v, %v; stops=%d", preflight, err, runtime.stops)
	}

	invalidConfig := bytes.Replace(complete, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, complete) {
		t.Fatal("test did not corrupt outbound protocol")
	}
	invalid := matchedInstallTestVariant(t, root, "invalid.json", built.Manifest(), built, invalidConfig, nil)
	bad := input
	bad.PolicyCommit.Enforcement.Install.ReceivedPath = invalid
	failedInstall, err := InstallMatchedBundleWithSourceRetention(ctx, bad)
	if err == nil || failedInstall.FailurePhase != "install" || failedInstall.SourceRetained ||
		!errors.Is(err, xray.ErrConfigInvalid) || failedInstall.PolicyCommit.Matched.Install.Check.TestResult.ExitCode != 23 ||
		failedInstall.PolicyCommit.Matched.Install.ConfigReplaced || failedInstall.PolicyCommit.Policy.Applied || runtime.stops != 0 {
		t.Fatalf("official install rejection = %#v, %v; stops=%d", failedInstall, err, runtime.stops)
	}
	t.Logf("official config rejection: exit=%d, cause=%v", failedInstall.PolicyCommit.Matched.Install.Check.TestResult.ExitCode, err)
	if _, err := os.Stat(currentBundlePath(dbPath, revisionID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("front-stage failure retained new source: %v", err)
	}
	if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, oldPolicy) {
		t.Fatalf("front-stage failure changed old policy: %#v, %v", got, err)
	}
	assertPreviousAndCounter()

	applied, err := InstallMatchedBundleWithSourceRetention(ctx, input)
	if err != nil || applied.FailurePhase != "" || !applied.SourceRetained ||
		!applied.PolicyCommit.Policy.Applied || !applied.PolicyCommit.Matched.Install.ConfigReplaced ||
		applied.PolicyCommit.Matched.Install.RebuiltStatus.PID <= 0 ||
		!applied.PolicyCommit.Enforcement.Complete || !applied.PolicyCommit.Enforcement.CoreRebuilt ||
		applied.PolicyCommit.Enforcement.RevisionID != revisionID ||
		len(applied.PolicyCommit.Enforcement.Recorded) != 7 {
		t.Fatalf("same Bundle install, F05, policy and source = %#v, %v", applied, err)
	}
	source, err := os.ReadFile(currentBundlePath(dbPath, revisionID))
	if err != nil || !bytes.Equal(source, wire) {
		t.Fatalf("retained source is not received wire: %v", err)
	}
	effective, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(effective, applied.PolicyCommit.Matched.Install.EffectiveConfig) ||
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
	if boot, err := input.PolicyCommit.Enforcement.EnforcementRuntime.GetXrayBootID(ctx); err != nil ||
		boot != applied.PolicyCommit.Enforcement.CoreBootID || boot == "" {
		t.Fatalf("current Core boot differs from F05: %q, %v", boot, err)
	}
	rows, err := reports.List()
	if err != nil || len(rows) != len(applied.PolicyCommit.Enforcement.Recorded) {
		t.Fatalf("persisted F05 reports = %#v, %v", rows, err)
	}
	byScope := make(map[counters.TrafficScope]enforcement.EnforcementState, len(rows))
	for _, row := range rows {
		byScope[row.Scope] = row
	}
	for _, recorded := range applied.PolicyCommit.Enforcement.Recorded {
		if byScope[recorded.Scope] != recorded {
			t.Fatalf("F05 report differs from persisted row: %#v", recorded)
		}
	}
	gotPolicy, err := policy.CurrentTrafficPolicy(ctx)
	if err != nil || !reflect.DeepEqual(gotPolicy, candidate) {
		t.Fatalf("same seven-field policy = %#v, %v", gotPolicy, err)
	}
	assertPreviousAndCounter()

	conflicting := filepath.Join(root, "conflicting.json")
	if err := os.WriteFile(conflicting, append(bytes.Clone(wire), '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	conflictInput := input
	conflictInput.PolicyCommit.Enforcement.Install.ReceivedPath = conflicting
	failedSource, err := InstallMatchedBundleWithSourceRetention(ctx, conflictInput)
	if err == nil || failedSource.FailurePhase != "source" || failedSource.SourceRetained ||
		!errors.Is(err, ErrCurrentBundleSourceMismatch) ||
		!strings.Contains(err.Error(), "conflicting wire bytes") ||
		!failedSource.PolicyCommit.Policy.Applied || !failedSource.PolicyCommit.Enforcement.Complete ||
		failedSource.PolicyCommit.Enforcement.CoreBootID == "" ||
		len(failedSource.PolicyCommit.Enforcement.Recorded) != 7 ||
		failedSource.PolicyCommit.Matched.ReceivedPath != conflicting ||
		failedSource.PolicyCommit.Matched.Install.RebuiltStatus.PID <= 0 {
		t.Fatalf("real immutable source conflict = %#v, %v", failedSource, err)
	}
	t.Logf("immutable source conflict: cause=%v", err)
	if sourceAfter, err := os.ReadFile(currentBundlePath(dbPath, revisionID)); err != nil || !bytes.Equal(sourceAfter, wire) {
		t.Fatalf("source failure changed retained wire: %v", err)
	}
	assertPreviousAndCounter()
}
