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
	"github.com/wcyws/xui/internal/controller/app"
	controllerdeployment "github.com/wcyws/xui/internal/controller/deployment"
	controllerdrafts "github.com/wcyws/xui/internal/controller/drafts"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storedrafts "github.com/wcyws/xui/internal/controller/store/drafts"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
)

// The controlled Start harness isolates the host unit. Revisions, Bundles,
// Node DB, F01/F05 and the pinned Xray process use production implementations.
func TestInstallMatchedBundleWithFailureOutcomeProductionRecovery(t *testing.T) {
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
	const nodeID, oldID, newID = "outcome-node", "old-revision", "new-revision"
	now := time.Date(2026, 9, 29, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	oldConfig := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	oldConfig = bytes.Replace(oldConfig, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test"`),
		[]byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`), 1)
	if !bytes.Contains(oldConfig, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`)) {
		t.Fatal("old complete source lacks auth, email, or level")
	}
	newConfig := bytes.Replace(oldConfig, []byte(`"api":`), []byte(`"log":{"loglevel":"warning"},"api":`), 1)
	if bytes.Equal(newConfig, oldConfig) {
		t.Fatal("new revision Core JSON must differ")
	}

	controllerDB, err := app.OpenControllerDB(ctx, app.ControllerConfig{DatabasePath: filepath.Join(root, "controller.db"), DatabaseBusyTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer controllerDB.Close()
	if _, err := app.RunControllerMigrations(ctx, controllerDB); err != nil {
		t.Fatal(err)
	}
	revisions := storedrafts.NewRepository(controllerDB, storecore.NewTransactor(controllerDB))
	policies := storetraffic.NewRepository(controllerDB)
	for _, id := range []string{"keep", "drop", "hy-keep", "hy-drop"} {
		if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{
			ClientID: id, QuotaBytes: 100, Enabled: id == "keep" || id == "hy-keep",
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := policies.PutNodeQuota(ctx, controllertraffic.NodeQuotaPolicy{
		NodeID: nodeID, QuotaBytes: 15, Mode: contractpolicy.NodeUsageModeSumInOut,
	}); err != nil {
		t.Fatal(err)
	}
	quotaPolicy, err := policies.GetNodeQuota(ctx, nodeID)
	if err != nil {
		t.Fatal(err)
	}
	eligibility := controllertraffic.NewClientEligibilityService(policies, storetraffic.NewContributionRepository(controllerDB))
	build := func(id string, config []byte) *bundle.Bundle {
		t.Helper()
		compiled := compiler.CompiledNode{
			NodeID: nodeID, CoreType: "xray", TargetVersion: "26.7.28", JSON: config,
			ClientIdentities: []compiler.ClientIdentity{
				{ClientID: "keep", CoreEmail: "keep@example.test"}, {ClientID: "drop", CoreEmail: "drop@example.test"},
				{ClientID: "hy-keep", CoreEmail: "hy-keep@example.test"}, {ClientID: "hy-drop", CoreEmail: "hy-drop@example.test"},
			},
			InboundBindings: []compiler.InboundBinding{
				{InboundID: "vless-id", Tag: "vless-main", Protocol: "vless", ClientIDs: []string{"keep", "drop"}},
				{InboundID: "hy-id", Tag: "hy-main", Protocol: "hysteria", ClientIDs: []string{"hy-keep", "hy-drop"}},
			},
			OutboundIdentities: []compiler.OutboundIdentity{{OutboundID: "direct-id", Tag: "direct", Protocol: "freedom"}},
		}
		revision, err := revisions.CreateRevision(ctx, controllerdrafts.NodeRevision{
			RevisionID: id, Frozen: controllerdrafts.FrozenCompilation{
				Draft: controllerdrafts.Draft{NodeID: nodeID, Version: 1}, Compiled: compiled,
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		built, err := controllerdeployment.BuildMatchedPolicyBundle(ctx, revision, quotaPolicy, eligibility, now)
		if err != nil {
			t.Fatal(err)
		}
		return built
	}
	oldBundle := build(oldID, oldConfig)
	oldReceived := matchedInstallTestWire(t, root, "old-received.json", oldBundle)
	oldWire, err := os.ReadFile(oldReceived)
	if err != nil {
		t.Fatal(err)
	}
	var oldBundlePolicy contractpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(oldBundle.TrafficPolicy(), &oldBundlePolicy); err != nil || !oldBundlePolicy.ClientEligibilities[0].Eligible {
		t.Fatalf("old production Bundle should allow keep: %v", err)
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
	initialPolicy := effectiveTestPolicy()
	if err := policy.ReplaceCurrentTrafficPolicy(ctx, initialPolicy); err != nil {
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
	if err := os.WriteFile(active, oldConfig, 0o640); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	runtime := newEffectiveTestRuntime(t, root)
	reports := enforcement.NewEnforcementRepo(db)
	running := stateslots.NewRunningConfigRepo(db)
	apiAddress := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	input := MatchedBundleFailureOutcomeInput{
		RunningRecord: MatchedBundleRunningRecordInput{
			SourceRetention: MatchedBundleSourceRetentionInput{
				PolicyCommit: MatchedBundlePolicyCommitInput{
					Enforcement: MatchedBundleEnforcementInput{
						Install: MatchedBundleInstallInput{
							Eligibility:  statepolicy.NewEligibilityStore(meta, statepolicy.NewRepository(db)),
							ReceivedPath: oldReceived, Target: NewBundleTargetValidator(meta), Counter: counter,
							Runtime: runtime, Core: configured, Now: now,
						},
						EnforcementRuntime: xray.NewRuntimeStatusProvider(), Reports: reports, APIAddress: apiAddress,
					},
					PolicyStore: policy,
				},
				StateDBPath: dbPath,
			},
			Running: running,
		},
		CurrentPolicy: policy,
	}
	old, err := InstallMatchedBundleWithFailureOutcome(ctx, input)
	if err != nil || old.RuntimeState != bundle.RuntimeStateApplied || old.RunningRevisionID != oldID ||
		old.Recovery != nil || old.FailureRecorded != nil || old.RunningRecord.Recorded == nil ||
		!old.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Complete {
		t.Fatalf("old revision through new entry: state=%s id=%s phase=%s err=%v", old.RuntimeState, old.RunningRevisionID, old.RunningRecord.FailurePhase, err)
	}
	oldRunning := *old.RunningRecord.Recorded
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &oldRunning) {
		t.Fatalf("old running record: %#v, %v", got, err)
	}
	if source, err := os.ReadFile(currentBundlePath(dbPath, oldID)); err != nil || !bytes.Equal(source, oldWire) {
		t.Fatalf("old raw Bundle was not retained: %v", err)
	}

	if _, err := policies.PutClientPolicy(ctx, controllertraffic.GlobalClientPolicy{ClientID: "keep", QuotaBytes: 100, Enabled: false}); err != nil {
		t.Fatal(err)
	}
	newBundle := build(newID, newConfig)
	newReceived := matchedInstallTestWire(t, root, "new-received.json", newBundle)
	newWire, err := os.ReadFile(newReceived)
	if err != nil {
		t.Fatal(err)
	}
	var newPolicy contractpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(newBundle.TrafficPolicy(), &newPolicy); err != nil || newPolicy.ValidateFull() != nil ||
		reflect.DeepEqual(newPolicy, oldBundlePolicy) || newPolicy.ClientEligibilities[0].Eligible {
		t.Fatalf("new production policy must deny formerly allowed keep: %v", err)
	}
	invalidConfig := bytes.Replace(newConfig, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, newConfig) {
		t.Fatal("candidate protocol did not change")
	}
	invalid := matchedInstallTestVariant(t, root, "invalid.json", newBundle.Manifest(), newBundle, invalidConfig, nil)
	badInput := input
	badInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = invalid
	beforeStops := runtime.stops
	bad, badErr := InstallMatchedBundleWithFailureOutcome(ctx, badInput)
	if badErr == nil || !errors.Is(badErr, xray.ErrConfigInvalid) || bad.RuntimeState != bundle.RuntimeStateUnknown ||
		bad.RunningRevisionID != "" || bad.Recovery != nil || bad.FailureRecorded != nil || bad.RunningRecord.FailurePhase != "install" ||
		bad.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check.TestResult.ExitCode != 23 || runtime.stops != beforeStops {
		t.Fatalf("official pre-Stop rejection: state=%s phase=%s stops=%d err=%v", bad.RuntimeState, bad.RunningRecord.FailurePhase, runtime.stops, badErr)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &oldRunning) {
		t.Fatalf("pre-Stop rejection advanced running: %#v, %v", got, err)
	}
	if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, oldBundlePolicy) {
		t.Fatalf("pre-Stop rejection changed current policy: %#v, %v", got, err)
	}

	input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = newReceived
	conflictingSource := currentBundlePath(dbPath, newID)
	if err := os.WriteFile(conflictingSource, oldWire, 0o600); err != nil {
		t.Fatal(err)
	}
	failed, applyErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	if applyErr == nil || !errors.Is(applyErr, ErrCurrentBundleSourceMismatch) ||
		failed.RunningRecord.FailurePhase != "source" || failed.RunningRecord.Recorded != nil ||
		failed.RunningRecord.SourceRetention.SourceRetained ||
		!failed.RunningRecord.SourceRetention.PolicyCommit.Policy.Applied ||
		!failed.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Complete ||
		len(failed.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Recorded) != 7 ||
		failed.RunningRecord.SourceRetention.PolicyCommit.Matched.Manifest.RevisionID != newID ||
		failed.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check.TestResult.ExitCode != 0 ||
		!bytes.Contains(failed.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.EffectiveConfig, []byte(`"loglevel":"warning"`)) ||
		!failed.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.ConfigReplaced ||
		failed.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.RebuiltStatus.PID <= 0 {
		t.Fatalf("source retention failure lost prior facts or cause: phase=%s err=%v", failed.RunningRecord.FailurePhase, applyErr)
	}
	if failed.Recovery == nil || !failed.Recovery.Restored || failed.Recovery.FailurePhase != "" ||
		failed.Recovery.RevisionID != oldID || failed.RuntimeState != bundle.RuntimeStateRestored || failed.RunningRevisionID != oldID ||
		failed.Recovery.Install.Check.TestResult.ExitCode != 0 || !failed.Recovery.Install.ConfigReplaced ||
		failed.Recovery.Install.RebuiltStatus.PID <= 0 || !failed.Recovery.Enforcement.Complete ||
		len(failed.Recovery.Enforcement.Recorded) != 7 ||
		failed.Recovery.Enforcement.CoreBootID == failed.RunningRecord.SourceRetention.PolicyCommit.Enforcement.CoreBootID {
		t.Fatalf("old revision was not truly recovered: state=%s id=%s phase=%s", failed.RuntimeState, failed.RunningRevisionID, failed.Recovery.FailurePhase)
	}
	wantFailure := stateslots.RunningConfigState{
		RequestedRevisionID: newID, RunningRevisionID: oldID,
		CoreType: failed.Recovery.CoreType, CoreVersion: failed.Recovery.CoreVersion,
		BinaryPath: failed.Recovery.Core.Binary, ConfigPath: failed.Recovery.Core.ConfigPath,
		RuntimeState: bundle.RuntimeStateRestored, Status: bundle.StatusFailed,
	}
	if !reflect.DeepEqual(failed.FailureRecorded, &wantFailure) {
		t.Fatalf("restored failure was not reported as persisted: %#v", failed.FailureRecorded)
	}
	if source, err := os.ReadFile(conflictingSource); err != nil || !bytes.Equal(source, oldWire) {
		t.Fatalf("conflicting new source was silently overwritten: %v", err)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatalf("restored failure record did not retain old running identity: %#v, %v", got, err)
	}
	if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil ||
		source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) ||
		!bytes.Contains(source.CompleteConfig, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`)) {
		t.Fatalf("old persistent row did not select complete original source: %v", err)
	}
	if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, newPolicy) {
		t.Fatalf("new complete singleton was rolled back: %#v, %v", got, err)
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("cycle, cumulative, or raw counter changed: %#v, %v", got, err)
	}
	effective, err := os.ReadFile(active)
	if err != nil || !bytes.Equal(effective, failed.Recovery.Install.EffectiveConfig) ||
		bytes.Equal(effective, failed.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.EffectiveConfig) ||
		bytes.Contains(effective, []byte(`"email":"keep@example.test"`)) ||
		bytes.Contains(effective, []byte(`"loglevel":"warning"`)) {
		t.Fatalf("active old Core is not filtered by current new policy: %v", err)
	}
	effectiveWaitForUsers(t, ctx, apiAddress, "vless-main", 0)
	effectiveWaitForUsers(t, ctx, apiAddress, "hy-main", 1)
	if boot, err := input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.EnforcementRuntime.GetXrayBootID(ctx); err != nil ||
		boot != failed.Recovery.Enforcement.CoreBootID || boot == "" {
		t.Fatalf("restored Core boot differs from F05: %q, %v", boot, err)
	}
	if rows, err := reports.List(); err != nil || len(rows) != len(failed.Recovery.Enforcement.Recorded) {
		t.Fatalf("restored F05 reports were not persisted: %v", err)
	}
	for _, recorded := range failed.Recovery.Enforcement.Recorded {
		if row, err := reports.Get(recorded.Scope); err != nil || row != recorded {
			t.Fatalf("restored F05 report differs from persisted scope %#v: %v", recorded.Scope, err)
		}
	}
	if keep, err := reports.Get(counters.TrafficScope{Type: "client", ID: "keep"}); err != nil || keep.Allowed {
		t.Fatalf("restored F05 did not persist current denial of formerly allowed keep: %#v, %v", keep, err)
	}
	if err := os.Remove(conflictingSource); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_applied_running_update BEFORE UPDATE ON running_config
WHEN NEW.runtime_state = 'applied'
BEGIN SELECT RAISE(ABORT, 'running config write failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_restored_running_update BEFORE UPDATE ON running_config
WHEN NEW.runtime_state = 'restored'
BEGIN SELECT RAISE(ABORT, 'restored record write failure'); END`); err != nil {
		t.Fatal(err)
	}
	writeFailed, bothErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	joined, ok := bothErr.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 {
		t.Fatalf("application and restored-record causes were not joined: %v", bothErr)
	}
	causes := joined.Unwrap()
	var applyCause, recordCause *derrors.DomainError
	if !errors.As(causes[0], &applyCause) || !errors.As(causes[1], &recordCause) ||
		!strings.Contains(applyCause.Err.Error(), "running config write failure") ||
		!strings.Contains(recordCause.Err.Error(), "restored record write failure") ||
		!errors.Is(bothErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!strings.Contains(causes[1].Error(), "phase=restored-record") ||
		writeFailed.RunningRecord.FailurePhase != "record" || writeFailed.RunningRecord.Recorded != nil ||
		writeFailed.FailureRecorded != nil || writeFailed.Recovery == nil || !writeFailed.Recovery.Restored ||
		writeFailed.RuntimeState != bundle.RuntimeStateRestored || writeFailed.RunningRevisionID != oldID ||
		!writeFailed.Recovery.Enforcement.Complete || len(writeFailed.Recovery.Enforcement.Recorded) != 7 {
		t.Fatalf("restored record write failure lost causes or recovery facts: %#v, %v", writeFailed, bothErr)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatalf("restored record write failure changed previous singleton: %#v, %v", got, err)
	}
	if source, err := os.ReadFile(conflictingSource); err != nil || !bytes.Equal(source, newWire) {
		t.Fatalf("second attempt did not retain new original wire: %v", err)
	}

	var blockedAPI net.Listener
	runtime.afterStop = func() error {
		if blockedAPI != nil {
			return nil
		}
		var listenErr error
		blockedAPI, listenErr = net.Listen("tcp", apiAddress)
		return listenErr
	}
	beforeStops, beforeStarts := runtime.stops, runtime.starts
	commandsPath := filepath.Join(root, "systemctl.commands")
	beforeCommands, err := os.ReadFile(commandsPath)
	if err != nil {
		t.Fatal(err)
	}
	unavailable, unavailableErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	joined, ok = unavailableErr.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 ||
		!strings.Contains(joined.Unwrap()[0].Error(), "phase=start") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "phase=start") {
		t.Fatalf("failed application and recovery causes: %v", unavailableErr)
	}
	if unavailable.RuntimeState != bundle.RuntimeStateUnavailable || unavailable.RunningRevisionID != "" ||
		unavailable.FailureRecorded != nil || unavailable.RunningRecord.FailurePhase != "install" ||
		unavailable.Recovery == nil || unavailable.Recovery.Restored || unavailable.Recovery.FailurePhase != "install" ||
		unavailable.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check.TestResult.ExitCode != 0 ||
		unavailable.Recovery.Install.Check.TestResult.ExitCode != 0 ||
		unavailable.Recovery.RevisionID != oldID || unavailable.Recovery.Plan.NodeID != nodeID ||
		runtime.stops != beforeStops+2 || runtime.starts != beforeStarts+2 {
		t.Fatalf("zero PID after two real Start failures lost partial facts: %#v, %v", unavailable, unavailableErr)
	}
	if blockedAPI == nil {
		t.Fatal("controlled API listener was not installed after stopping the old Core")
	}
	commands, err := os.ReadFile(commandsPath)
	if err != nil || strings.Count(string(commands[len(beforeCommands):]), "show\n") != 5 {
		t.Fatalf("expected one final status observation after two Stop/Start attempts: %q, %v", commands[len(beforeCommands):], err)
	}
	if status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx); err != nil || status.PID != 0 {
		t.Fatalf("managed service should have zero MainPID after both failed Starts: %#v, %v", status, err)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatalf("unavailable observation replaced old source row: %#v, %v", got, err)
	}
	if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil ||
		source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatalf("unavailable observation lost the old original source: %v", err)
	}
	if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, newPolicy) {
		t.Fatalf("unavailable observation changed current policy: %#v, %v", got, err)
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("unavailable observation changed cycle, cumulative, or raw counter: %#v, %v", got, err)
	}
	if rows, err := reports.List(); err != nil || len(rows) != 7 {
		t.Fatalf("unavailable observation changed F05 reports: %v", err)
	}
	if err := blockedAPI.Close(); err != nil {
		t.Fatal(err)
	}
	runtime.afterStop = nil
	if status, err := runtime.StartConfiguredCore(ctx, configured); err != nil || status.PID <= 0 {
		t.Fatalf("restart controlled old Core for positive PID observation: %#v, %v", status, err)
	}
	activeBeforePositive, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("XUI_STOP_IGNORED", "1")
	beforeStops, beforeStarts = runtime.stops, runtime.starts
	positive, positiveErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	joined, ok = positiveErr.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 || positive.RuntimeState != bundle.RuntimeStateUnknown ||
		positive.RunningRevisionID != "" || positive.FailureRecorded != nil || positive.Recovery == nil ||
		positive.RunningRecord.FailurePhase != "install" || positive.Recovery.FailurePhase != "install" ||
		positive.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check.TestResult.ExitCode != 0 ||
		positive.Recovery.Install.Check.TestResult.ExitCode != 0 ||
		positive.Recovery.Install.StopStatus.PID <= 0 ||
		runtime.stops != beforeStops+2 || runtime.starts != beforeStarts {
		t.Fatalf("positive PID must remain unknown with both original causes: %#v, %v", positive, positiveErr)
	}
	if status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx); err != nil || status.PID <= 0 {
		t.Fatalf("controlled Stop left the managed Core running: %#v, %v", status, err)
	}
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, activeBeforePositive) {
		t.Fatalf("positive PID failure changed effective config: %v", err)
	}

	systemctlPath := filepath.Join(root, "systemctl")
	script, err := os.ReadFile(systemctlPath)
	if err != nil {
		t.Fatal(err)
	}
	showCount := filepath.Join(root, "observe-show-count")
	if err := os.WriteFile(showCount, []byte("0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XUI_OBSERVE_SHOW_COUNT", showCount)
	withReadError := strings.Replace(string(script), "show)\n  case", `show)
  count=$(cat "$XUI_OBSERVE_SHOW_COUNT")
  count=$((count + 1))
  echo "$count" > "$XUI_OBSERVE_SHOW_COUNT"
  if [ "$count" -eq 3 ]; then exit 37; fi
  case`, 1)
	if withReadError == string(script) {
		t.Fatal("controlled systemctl show branch was not found")
	}
	if err := os.WriteFile(systemctlPath, []byte(withReadError), 0o700); err != nil {
		t.Fatal(err)
	}
	unknown, observeErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	joined, ok = observeErr.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 3 || !strings.Contains(joined.Unwrap()[2].Error(), "phase=observe") ||
		unknown.RuntimeState != bundle.RuntimeStateUnknown || unknown.RunningRevisionID != "" ||
		unknown.FailureRecorded != nil || unknown.Recovery == nil || unknown.Recovery.Restored {
		t.Fatalf("status read failure must retain all three causes and partial facts: %#v, %v", unknown, observeErr)
	}
	var exitErr *exec.ExitError
	if !errors.As(joined.Unwrap()[2], &exitErr) || exitErr.ExitCode() != 37 {
		t.Fatalf("status read cause was not preserved: %v", joined.Unwrap()[2])
	}
	if count, err := os.ReadFile(showCount); err != nil || strings.TrimSpace(string(count)) != "3" {
		t.Fatalf("status read count: %q, %v", count, err)
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatalf("observation read failure changed old row: %#v, %v", got, err)
	}
	if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, newPolicy) {
		t.Fatalf("observation read failure changed current policy: %#v, %v", got, err)
	}
	if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("observation read failure changed counter: %#v, %v", got, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got, err := stateslots.NewRunningConfigRepo(reopened).Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatalf("reopened running row changed: %#v, %v", got, err)
	}
	if got, err := statepolicy.NewRepository(reopened).CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, newPolicy) {
		t.Fatalf("reopened current policy changed: %#v, %v", got, err)
	}
	if got, err := counters.NewCounterRepo(reopened).Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("reopened cycle, cumulative, or raw counter changed: %#v, %v", got, err)
	}
	if rows, err := enforcement.NewEnforcementRepo(reopened).List(); err != nil || len(rows) != 7 {
		t.Fatalf("reopened current F05 reports: %v", err)
	}
}
