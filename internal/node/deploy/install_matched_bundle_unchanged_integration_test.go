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

	"modernc.org/sqlite"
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
	runningsvc "github.com/wcyws/xui/internal/node/slots"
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
func TestInstallMatchedBundleWithFailureOutcomeProductionUnchanged(t *testing.T) {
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
	const nodeID, oldID, newID = "unchanged-node", "old-revision", "new-revision"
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
	invalidConfig := bytes.Replace(newConfig, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(invalidConfig, newConfig) {
		t.Fatal("candidate protocol did not change")
	}
	newBundle := build(newID, invalidConfig)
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
	if bytes.Equal(oldWire, newWire) || bytes.Equal(oldBundle.CoreConfig(), newBundle.CoreConfig()) {
		t.Fatal("production revisions must have different JSON and wire")
	}
	input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = newReceived
	beforeActive, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	beforeReports, err := reports.List()
	if err != nil || len(beforeReports) != 7 {
		t.Fatalf("real F05 reports: %v", err)
	}
	oldBoot := old.RunningRecord.SourceRetention.PolicyCommit.Enforcement.CoreBootID
	if boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx); err != nil || boot != oldBoot {
		t.Fatalf("real successful receipt boot: %v", err)
	}
	beforeStops, beforeStarts := runtime.stops, runtime.starts
	commands := filepath.Join(root, "systemctl.commands")
	clearCommands := func() {
		t.Helper()
		if err := os.WriteFile(commands, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	assertCommands := func(want string) {
		t.Helper()
		got, err := os.ReadFile(commands)
		if err != nil || string(got) != want {
			t.Fatalf("runtime commands=%q want=%q err=%v", got, want, err)
		}
	}
	assertRejected := func(got MatchedBundleFailureOutcomeResult, err error, state bundle.RuntimeState, id string) {
		t.Helper()
		var exit *exec.ExitError
		var checkErr *xray.TestConfigError
		check := got.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check
		if !errors.Is(err, xray.ErrConfigInvalid) || !errors.As(err, &exit) || exit.ExitCode() != 23 ||
			!errors.As(err, &checkErr) || checkErr.Result != check.TestResult ||
			!check.TestResult.Started || check.TestResult.ExitCode != 23 || check.RevisionID != newID ||
			got.RuntimeState != state || got.RunningRevisionID != id || got.Recovery != nil ||
			got.RunningRecord.Recorded != nil || got.RunningRecord.FailurePhase != "install" ||
			got.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.ConfigReplaced ||
			runtime.stops != beforeStops || runtime.starts != beforeStarts {
			t.Fatalf("candidate rejection facts: state=%s id=%s phase=%s err=%v", got.RuntimeState, got.RunningRevisionID, got.RunningRecord.FailurePhase, err)
		}
	}
	assertPreserved := func(want stateslots.RunningConfigState) {
		t.Helper()
		if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &want) {
			t.Fatalf("running row: %#v, %v", got, err)
		}
		if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, beforeActive) {
			t.Fatalf("active config changed: %v", err)
		}
		if got, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, oldBundlePolicy) {
			t.Fatalf("current complete policy changed: %v", err)
		}
		if got, err := counter.Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
			t.Fatalf("cycle/lifetime/raw counter changed: %v", err)
		}
		if got, err := reports.List(); err != nil || !reflect.DeepEqual(got, beforeReports) {
			t.Fatalf("completed F05 reports changed: %v", err)
		}
		if got, err := os.ReadFile(currentBundlePath(dbPath, oldID)); err != nil || !bytes.Equal(got, oldWire) {
			t.Fatalf("old source changed: %v", err)
		}
		if _, err := os.Stat(currentBundlePath(dbPath, newID)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("rejected new source retained: %v", err)
		}
	}

	// A positive real PID and the old durable row are insufficient alone.
	clearCommands()
	missing, missingErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	assertRejected(missing, missingErr, bundle.RuntimeStateUnknown, "")
	if missing.FailureRecorded != nil {
		t.Fatal("missing receipt wrote failure")
	}
	assertCommands("")
	assertPreserved(oldRunning)

	// The original successful result, same binding and same production boot
	// permit exactly one unchanged/failed write for this rejected request.
	input.Previous = &old.RunningRecord
	if _, err := db.Exec(`CREATE TABLE unchanged_writes (count INTEGER NOT NULL);
INSERT INTO unchanged_writes VALUES (0);
CREATE TRIGGER count_unchanged_writes AFTER UPDATE ON running_config
WHEN NEW.runtime_state = 'unchanged'
BEGIN UPDATE unchanged_writes SET count = count + 1; END`); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	unchanged, rejectErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	assertRejected(unchanged, rejectErr, bundle.RuntimeStateUnchanged, oldID)
	wantFailure := oldRunning
	wantFailure.RequestedRevisionID = newID
	wantFailure.RuntimeState = bundle.RuntimeStateUnchanged
	wantFailure.Status = bundle.StatusFailed
	if !reflect.DeepEqual(unchanged.FailureRecorded, &wantFailure) {
		t.Fatalf("failure write: %#v", unchanged.FailureRecorded)
	}
	var writes int
	if err := db.QueryRow("SELECT count FROM unchanged_writes").Scan(&writes); err != nil || writes != 1 {
		t.Fatalf("unchanged writes=%d, %v", writes, err)
	}
	assertCommands("show\n")
	assertPreserved(wantFailure)
	if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil || source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatalf("failure row still selects original source: %v", err)
	}

	// A real SQLite writer failure retains the observed identity, the old row
	// and both the rejection and transaction causes.
	if _, err := db.Exec(`CREATE TRIGGER reject_unchanged_write BEFORE UPDATE ON running_config
WHEN NEW.runtime_state = 'unchanged'
BEGIN SELECT RAISE(ABORT, 'unchanged record write failure'); END`); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	writeFailed, writeErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	assertRejected(writeFailed, writeErr, bundle.RuntimeStateUnchanged, oldID)
	joined, ok := writeErr.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 2 {
		t.Fatalf("writer causes: %v", writeErr)
	}
	var sqliteCause *sqlite.Error
	if writeFailed.FailureRecorded != nil || !errors.As(joined.Unwrap()[1], &sqliteCause) ||
		!strings.Contains(sqliteCause.Error(), "unchanged record write failure") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "phase=unchanged-record") ||
		!errors.Is(writeErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) {
		t.Fatalf("writer cause/facts lost: %v", writeErr)
	}
	assertCommands("show\n")
	assertPreserved(wantFailure)
	if err := db.QueryRow("SELECT count FROM unchanged_writes").Scan(&writes); err != nil || writes != 1 {
		t.Fatalf("failed transaction changed write count=%d: %v", writes, err)
	}

	// A closed reader handle to this same migrated Node DB fails in the real
	// Running.Get, while target/counter providers remain available.
	readDB, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	readInput := input
	readInput.RunningRecord.Running = stateslots.NewRunningConfigRepo(readDB)
	if err := readDB.Close(); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	readFailed, readErr := InstallMatchedBundleWithFailureOutcome(ctx, readInput)
	assertRejected(readFailed, readErr, bundle.RuntimeStateUnknown, "")
	joined, ok = readErr.(interface{ Unwrap() []error })
	var readCause *derrors.DomainError
	if !ok || len(joined.Unwrap()) != 2 || readFailed.FailureRecorded != nil ||
		!errors.As(joined.Unwrap()[1], &readCause) || !strings.Contains(readCause.Err.Error(), "database is closed") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "phase=unchanged-observe") ||
		!errors.Is(readErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigGetFailed}) {
		t.Fatalf("real read causes lost: %v", readErr)
	}
	assertCommands("")
	assertPreserved(wantFailure)

	// The production boot provider must also preserve a real command failure.
	originalSystemctl, err := os.ReadFile(filepath.Join(root, "systemctl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "systemctl-real"), originalSystemctl, 0o700); err != nil {
		t.Fatal(err)
	}
	wrapper := `#!/bin/sh
if [ "$1" = "show" ]; then
  printf '%s\n' show >> "$XUI_SERVICE_COMMANDS"
  exit 17
fi
exec "$(dirname "$0")/systemctl-real" "$@"
`
	if err := os.WriteFile(filepath.Join(root, "systemctl"), []byte(wrapper), 0o700); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	bootFailed, bootErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	assertRejected(bootFailed, bootErr, bundle.RuntimeStateUnknown, "")
	joined, ok = bootErr.(interface{ Unwrap() []error })
	var bootCause *exec.ExitError
	if !ok || len(joined.Unwrap()) != 2 || bootFailed.FailureRecorded != nil ||
		!errors.As(joined.Unwrap()[1], &bootCause) || bootCause.ExitCode() != 17 ||
		!strings.Contains(joined.Unwrap()[1].Error(), "phase=unchanged-observe") {
		t.Fatalf("production boot read causes: %v", bootErr)
	}
	assertCommands("show\n")
	assertPreserved(wantFailure)
	if err := os.WriteFile(filepath.Join(root, "systemctl"), originalSystemctl, 0o700); err != nil {
		t.Fatal(err)
	}

	// A real restart invalidates the old receipt even though revision metadata,
	// raw source and the effective file still match the old installed version.
	if _, err := runtime.StopActive(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := runtime.StartConfiguredCore(ctx, configured); err != nil {
		t.Fatal(err)
	}
	boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx)
	if err != nil || boot == oldBoot {
		t.Fatalf("real changed boot: %v", err)
	}
	beforeStops, beforeStarts = runtime.stops, runtime.starts
	clearCommands()
	changed, changedErr := InstallMatchedBundleWithFailureOutcome(ctx, input)
	assertRejected(changed, changedErr, bundle.RuntimeStateUnknown, "")
	if changed.FailureRecorded != nil {
		t.Fatal("changed boot wrote failure")
	}
	assertCommands("show\n")
	assertPreserved(wantFailure)

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	reopenedRunning := stateslots.NewRunningConfigRepo(reopened)
	if got, err := runningsvc.NewRunningConfigService(reopenedRunning).GetRunningConfig(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatalf("reopened service running row: %#v, %v", got, err)
	}
	if got, err := statepolicy.NewRepository(reopened).CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, oldBundlePolicy) {
		t.Fatalf("reopened full policy: %v", err)
	}
	if got, err := counters.NewCounterRepo(reopened).Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatalf("reopened cycle/lifetime/raw: %v", err)
	}
	if got, err := enforcement.NewEnforcementRepo(reopened).List(); err != nil || !reflect.DeepEqual(got, beforeReports) {
		t.Fatalf("reopened F05 reports: %v", err)
	}
	if source, err := ReadCurrentBundle(dbPath, reopenedRunning, configured); err != nil || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatalf("reopened original source: %v", err)
	}
}
