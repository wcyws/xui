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

	"modernc.org/sqlite"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	runningsvc "github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

// Reuse the production revision/Bundle producer and controlled Start harness;
// this does not exercise production systemd binding or Agent/IPC composition.
func TestApplyMatchedBundleProductionSummary(t *testing.T) {
	binary := os.Getenv("XRAY_BINARY")
	if binary == "" {
		t.Skip("set XRAY_BINARY to the pinned official Xray binary")
	}
	version, err := exec.Command(binary, "version").Output()
	if err != nil || !bytes.Contains(version, []byte("26.7.28")) || !bytes.Contains(version, []byte("5ca6f4b")) {
		t.Fatal("pinned official Xray version unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	root := t.TempDir()
	// Keep the official bytes in a private executable used by the whole chain.
	// Only its execution permission will change while the old Core stays alive.
	officialBinary, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	binary = filepath.Join(root, "xray")
	if err := os.WriteFile(binary, officialBinary, 0o700); err != nil {
		t.Fatal(err)
	}
	const nodeID, oldID, rejectedID, nextID = "apply-result-node", "old-revision", "rejected-revision", "next-revision"
	now := time.Date(2026, 9, 30, 8, 0, 0, 0, time.UTC)
	apiPort, vlessPort, hysteriaPort := effectiveTestPort(t), effectiveTestPort(t), effectiveTestPort(t)
	oldConfig := effectiveTestConfig(t, root, apiPort, vlessPort, hysteriaPort)
	oldConfig = bytes.Replace(oldConfig, []byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test"`),
		[]byte(`"auth":"hy-drop-auth","email":"hy-drop@example.test","level":3`), 1)
	newConfig := bytes.Replace(oldConfig, []byte(`"api":`), []byte(`"log":{"loglevel":"warning"},"api":`), 1)
	invalidConfig := bytes.Replace(newConfig, []byte(`"protocol":"freedom"`), []byte(`"protocol":"not-a-protocol"`), 1)
	if bytes.Equal(oldConfig, newConfig) || bytes.Equal(newConfig, invalidConfig) ||
		!bytes.Contains(oldConfig, []byte(`"email":"hy-drop@example.test","level":3`)) {
		t.Fatal("distinct candidates and complete original identity are required")
	}
	oldBundle := matchedInstallTestBundle(t, ctx, root, nodeID, oldID, oldConfig, now)
	rejectedBundle := matchedInstallTestBundle(t, ctx, root, nodeID, rejectedID, invalidConfig, now)
	nextBundle := matchedInstallTestBundle(t, ctx, root, nodeID, nextID, newConfig, now)
	oldReceived := matchedInstallTestWire(t, root, "old.json", oldBundle)
	rejectedReceived := matchedInstallTestWire(t, root, "rejected.json", rejectedBundle)
	nextReceived := matchedInstallTestWire(t, root, "next.json", nextBundle)
	oldWire, err := os.ReadFile(oldReceived)
	if err != nil {
		t.Fatal(err)
	}
	var currentPolicy contractpolicy.TrafficPolicyDocument
	if err := json.Unmarshal(oldBundle.TrafficPolicy(), &currentPolicy); err != nil || currentPolicy.ValidateFull() != nil {
		t.Fatal("production Bundle full policy unavailable")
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
		t.Fatal("exact production CycleUsage=8 unavailable")
	}
	active := filepath.Join(root, "active.json")
	if err := os.WriteFile(active, oldConfig, 0o640); err != nil {
		t.Fatal(err)
	}
	configured := xray.ConfiguredCore{Binary: binary, ConfigPath: active}
	runtime := newEffectiveTestRuntime(t, root)
	running := stateslots.NewRunningConfigRepo(db)
	reports := enforcement.NewEnforcementRepo(db)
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
	assertValidateStage := func(got MatchedBundleApplyResult, revision string, status bundle.Status, message string) {
		t.Helper()
		want := bundle.StageResult{
			Name: bundle.StageValidate, Status: status, Error: message,
			Detail: map[string]string{"revision_id": revision},
		}
		count := 0
		for _, stage := range got.Apply.Stages {
			if stage.Name == bundle.StageValidate {
				count++
			}
		}
		if count != 1 || !reflect.DeepEqual(got.Apply.Stages[0], want) {
			t.Fatalf("validate stages=%+v want=%+v", got.Apply.Stages, want)
		}
	}
	assertSummary := func(got MatchedBundleApplyResult, err error, request, runningID string, state bundle.RuntimeState) {
		t.Helper()
		status := bundle.StatusFailed
		if err == nil {
			status = bundle.StatusSucceeded
		}
		want := bundle.ApplyResult{RevisionID: request, RunningRevisionID: runningID, RuntimeState: state, Status: status}
		if request != "" {
			want.NodeID, want.CoreType = nodeID, "xray"
		}
		header := got.Apply
		header.Stages = nil
		if !reflect.DeepEqual(header, want) || got.Outcome.RuntimeState != state || got.Outcome.RunningRevisionID != runningID {
			t.Fatalf("summary=%+v outcome state=%s id=%s", got.Apply, got.Outcome.RuntimeState, got.Outcome.RunningRevisionID)
		}
		if request != "" {
			assertValidateStage(got, request, bundle.StatusSucceeded, "")
		}
		if got.Outcome.Recovery == nil {
			for _, stage := range got.Apply.Stages {
				if stage.Name == bundle.StageRestore {
					t.Fatal("no recovery attempt must have no restore stage")
				}
			}
		}
		if state == bundle.RuntimeStateUnknown || state == bundle.RuntimeStateUnavailable {
			for _, stage := range got.Apply.Stages {
				if stage.Name == bundle.StageRecord {
					t.Fatal("requests that never reach a writer must have no record stage")
				}
			}
		}
	}
	assertCheckStage := func(got MatchedBundleApplyResult, revision string, status bundle.Status, started bool, exitCode int, message string) {
		t.Helper()
		detail := map[string]string{"revision_id": revision, "started": strconv.FormatBool(started)}
		if started {
			detail["exit_code"] = strconv.Itoa(exitCode)
		}
		want := []bundle.StageResult{{Name: bundle.StageCheckConfig, Status: status, Error: message, Detail: detail}}
		stages := got.Apply.Stages[1:]
		if got.Apply.RuntimeState == bundle.RuntimeStateUnchanged {
			if len(stages) != 2 || stages[1].Name != bundle.StageRecord {
				t.Fatalf("unchanged stages=%+v", stages)
			}
			stages = stages[:1]
		}
		if status == bundle.StatusSucceeded && len(stages) >= 2 {
			stages = stages[:1]
		}
		if !reflect.DeepEqual(stages, want) {
			t.Fatalf("check stages=%+v want=%+v", got.Apply.Stages, want)
		}
	}
	assertApplyStage := func(got MatchedBundleApplyResult, status bundle.Status, message string) {
		t.Helper()
		install := got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install
		detail := map[string]string{"revision_id": install.RevisionID, "config_replaced": strconv.FormatBool(install.ConfigReplaced)}
		if install.RebuiltStatus.PID > 0 {
			detail["rebuilt_pid"] = strconv.Itoa(install.RebuiltStatus.PID)
		}
		want := bundle.StageResult{Name: bundle.StageApplyConfig, Status: status, Error: message, Detail: detail}
		stageCount := 3
		if got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.RevisionID != "" {
			stageCount = 4
		}
		policyCommit := got.Outcome.RunningRecord.SourceRetention.PolicyCommit
		if policyCommit.Policy.Applied || policyCommit.FailurePhase == "policy" {
			stageCount = 5
		}
		if got.Outcome.Recovery != nil {
			stageCount++
		}
		if got.Outcome.RunningRecord.Recorded != nil || got.Outcome.RunningRecord.FailurePhase == "record" {
			stageCount++
		}
		if got.Apply.RuntimeState == bundle.RuntimeStateRestored {
			stageCount++
		}
		if len(got.Apply.Stages) != stageCount || got.Apply.Stages[1].Name != bundle.StageCheckConfig || !reflect.DeepEqual(got.Apply.Stages[2], want) {
			t.Fatalf("apply stages=%+v want=%+v", got.Apply.Stages, want)
		}
	}
	assertReconcileStage := func(got MatchedBundleApplyResult, revision string, status bundle.Status, message string, recordedCount int) {
		t.Helper()
		report := got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement
		detail := map[string]string{
			"revision_id": revision, "complete": strconv.FormatBool(status == bundle.StatusSucceeded),
			"action_count": "0", "recorded_count": strconv.Itoa(recordedCount),
		}
		if report.CoreBootID != "" {
			detail["core_boot_id"] = report.CoreBootID
		}
		want := bundle.StageResult{Name: bundle.StageReconcileLimits, Status: status, Error: message, Detail: detail}
		stageCount := 4
		policyCommit := got.Outcome.RunningRecord.SourceRetention.PolicyCommit
		if policyCommit.Policy.Applied || policyCommit.FailurePhase == "policy" {
			stageCount = 5
		}
		if got.Outcome.Recovery != nil {
			stageCount++
		}
		if got.Outcome.RunningRecord.Recorded != nil || got.Outcome.RunningRecord.FailurePhase == "record" {
			stageCount++
		}
		if got.Apply.RuntimeState == bundle.RuntimeStateRestored {
			stageCount++
		}
		if len(got.Apply.Stages) != stageCount || !reflect.DeepEqual(got.Apply.Stages[3], want) {
			t.Fatalf("reconcile stages=%+v want=%+v", got.Apply.Stages, want)
		}
	}
	assertPolicyStage := func(got MatchedBundleApplyResult, revision string, applied bool, message string) {
		t.Helper()
		status := bundle.StatusFailed
		if applied {
			status = bundle.StatusSucceeded
		}
		want := bundle.StageResult{
			Name: bundle.StageApplyPolicy, Status: status, Error: message,
			Detail: map[string]string{"revision_id": revision, "applied": strconv.FormatBool(applied)},
		}
		stageCount := 5
		if got.Outcome.Recovery != nil {
			stageCount++
		}
		if got.Outcome.RunningRecord.Recorded != nil || got.Outcome.RunningRecord.FailurePhase == "record" {
			stageCount++
		}
		if got.Apply.RuntimeState == bundle.RuntimeStateRestored {
			stageCount++
		}
		if len(got.Apply.Stages) != stageCount || !reflect.DeepEqual(got.Apply.Stages[4], want) {
			t.Fatalf("policy stages=%+v want=%+v", got.Apply.Stages, want)
		}
	}
	assertRestoreStage := func(got MatchedBundleApplyResult, revision string, restored bool, phase, message string) {
		t.Helper()
		status := bundle.StatusFailed
		if restored {
			status = bundle.StatusSucceeded
		}
		detail := map[string]string{"revision_id": revision, "restored": strconv.FormatBool(restored)}
		if phase != "" {
			detail["failure_phase"] = phase
		}
		want := bundle.StageResult{Name: bundle.StageRestore, Status: status, Error: message, Detail: detail}
		count := 0
		for _, stage := range got.Apply.Stages {
			if stage.Name == bundle.StageRestore {
				count++
			}
		}
		index := len(got.Apply.Stages) - 1
		if got.Apply.RuntimeState == bundle.RuntimeStateRestored {
			index--
		}
		if count != 1 || !reflect.DeepEqual(got.Apply.Stages[index], want) {
			t.Fatalf("restore stages=%+v want=%+v", got.Apply.Stages, want)
		}
	}
	assertRecordStage := func(got MatchedBundleApplyResult, index, count int, revision, runningID string, state bundle.RuntimeState, recorded bool, message string) {
		t.Helper()
		status := bundle.StatusFailed
		if recorded {
			status = bundle.StatusSucceeded
		}
		want := bundle.StageResult{
			Name: bundle.StageRecord, Status: status, Error: message,
			Detail: map[string]string{
				"revision_id": revision, "running_revision_id": runningID,
				"runtime_state": string(state), "recorded": strconv.FormatBool(recorded),
			},
		}
		actualCount := 0
		for _, stage := range got.Apply.Stages {
			if stage.Name == bundle.StageRecord {
				actualCount++
			}
		}
		if actualCount != count || len(got.Apply.Stages) <= index || !reflect.DeepEqual(got.Apply.Stages[index], want) {
			t.Fatalf("record stages=%+v index=%d count=%d want=%+v", got.Apply.Stages, index, count, want)
		}
	}
	old, err := ApplyMatchedBundle(ctx, input)
	assertSummary(old, err, oldID, oldID, bundle.RuntimeStateApplied)
	assertCheckStage(old, oldID, bundle.StatusSucceeded, true, 0, "")
	assertApplyStage(old, bundle.StatusSucceeded, "")
	assertReconcileStage(old, oldID, bundle.StatusSucceeded, "", 7)
	assertPolicyStage(old, oldID, true, "")
	assertRecordStage(old, 5, 1, oldID, oldID, bundle.RuntimeStateApplied, true, "")
	if err != nil || old.Outcome.RunningRecord.Recorded == nil || old.Outcome.Recovery != nil ||
		old.Outcome.FailureRecorded != nil || !old.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Complete ||
		runtime.stops != 1 || runtime.starts != 1 {
		t.Fatalf("successful production chain: phase=%s err=%v", old.Outcome.RunningRecord.FailurePhase, err)
	}
	oldRunning := *old.Outcome.RunningRecord.Recorded
	beforeActive, err := os.ReadFile(active)
	if err != nil {
		t.Fatal(err)
	}
	beforeReports, err := reports.List()
	if err != nil || len(beforeReports) != 7 {
		t.Fatal("seven real F05 reports unavailable")
	}
	if _, err := db.Exec(`CREATE TABLE apply_result_writes (count INTEGER NOT NULL);
INSERT INTO apply_result_writes VALUES (0);
CREATE TRIGGER count_apply_result_writes AFTER UPDATE ON running_config
BEGIN UPDATE apply_result_writes SET count = count + 1; END`); err != nil {
		t.Fatal(err)
	}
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
	applyBeforeCheck := func(request MatchedBundleFailureOutcomeInput, phase string, validateStatus bundle.Status) (MatchedBundleApplyResult, error) {
		t.Helper()
		beforeRunning, err := running.Get()
		if err != nil {
			t.Fatal(err)
		}
		var before, after int
		if err := db.QueryRow("SELECT total_changes()").Scan(&before); err != nil {
			t.Fatal(err)
		}
		clearCommands()
		got, applyErr := ApplyMatchedBundle(ctx, request)
		assertSummary(got, applyErr, "", "", bundle.RuntimeStateUnknown)
		matched := got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched
		if applyErr == nil || matched.FailurePhase != phase || !reflect.DeepEqual(matched.Manifest, bundle.Manifest{}) ||
			matched.Install.Check.RevisionID != "" || matched.Install.ConfigReplaced ||
			got.Outcome.Recovery != nil || got.Outcome.RunningRecord.Recorded != nil || got.Outcome.FailureRecorded != nil ||
			got.Outcome.RunningRecord.SourceRetention.SourceRetained ||
			got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Policy.Applied ||
			got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.RevisionID != "" ||
			runtime.stops != 1 || runtime.starts != 1 {
			t.Fatalf("before-check failure lost original facts: phase=%s err=%v", phase, applyErr)
		}
		if validateStatus == "" {
			if got.Apply.Stages != nil {
				t.Fatal("uncalled validation must have nil stages")
			}
		} else {
			message := ""
			if validateStatus == bundle.StatusFailed {
				message = applyErr.Error()
			}
			assertValidateStage(got, "", validateStatus, message)
			if len(got.Apply.Stages) != 1 {
				t.Fatal("before-check validation must be the only stage")
			}
		}
		assertCommands("")
		if err := db.QueryRow("SELECT total_changes()").Scan(&after); err != nil || after != before {
			t.Fatal("before-check failure wrote Node state")
		}
		if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, beforeRunning) {
			t.Fatal("before-check failure changed confirmed row")
		}
		if row, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(row, currentPolicy) {
			t.Fatal("before-check failure changed seven-field policy")
		}
		if row, err := counter.Get(scope); err != nil || !reflect.DeepEqual(row, beforeCounter) {
			t.Fatal("before-check failure changed cycle/lifetime/raw counter")
		}
		if rows, err := reports.List(); err != nil || !reflect.DeepEqual(rows, beforeReports) {
			t.Fatal("before-check failure changed F05 reports")
		}
		if wire, err := os.ReadFile(currentBundlePath(dbPath, oldID)); err != nil || !bytes.Equal(wire, oldWire) {
			t.Fatal("before-check failure changed confirmed original wire")
		}
		if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil || source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
			t.Fatal("before-check failure changed recovery selection")
		}
		if config, err := os.ReadFile(active); err != nil || !bytes.Equal(config, beforeActive) {
			t.Fatal("before-check failure changed effective config")
		}
		return got, applyErr
	}
	// A rejected target without a receipt must not borrow the old identity.
	wrongBundle := matchedInstallTestBundle(t, ctx, root, "other-node", "wrong-target-revision", newConfig, now)
	wrongInput := input
	wrongInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = matchedInstallTestWire(t, root, "wrong-target.json", wrongBundle)
	targetRejected, targetErr := applyBeforeCheck(wrongInput, "target", bundle.StatusFailed)
	var targetCause *derrors.DomainError
	if !errors.Is(targetErr, ErrBundleTargetMismatch) || !errors.As(targetErr, &targetCause) ||
		targetCause.Code != CodeBundleTargetMismatch ||
		targetCause.Context[3] != (derrors.KeyValue{Key: "node_id", Value: "other-node"}) ||
		targetCause.Context[4] != (derrors.KeyValue{Key: "revision_id", Value: "wrong-target-revision"}) {
		t.Fatal("target validation lost original mismatch cause")
	}
	wrongInput.Previous = &old.Outcome.RunningRecord
	wrongAPI := wrongInput
	wrongAPI.RunningRecord.SourceRetention.PolicyCommit.Enforcement.APIAddress = "127.0.0.1:1"
	applyBeforeCheck(wrongAPI, "target", bundle.StatusFailed)
	// Change only the received production policy's quota type. Target and
	// Core JSON remain valid, so validation succeeds before policy rejection.
	invalidPolicy := bytes.Replace(nextBundle.TrafficPolicy(), []byte(`"node_quota_bytes":15`), []byte(`"node_quota_bytes":"invalid-quota"`), 1)
	if bytes.Count(nextBundle.TrafficPolicy(), []byte(`"node_quota_bytes":15`)) != 1 ||
		!bytes.Equal(bytes.Replace(invalidPolicy, []byte(`"node_quota_bytes":"invalid-quota"`), []byte(`"node_quota_bytes":15`), 1), nextBundle.TrafficPolicy()) {
		t.Fatal("policy variant must change only node_quota_bytes")
	}
	policyInput := input
	policyInput.Previous = nil
	policyInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = matchedInstallTestVariant(t, root, "invalid-policy.json", nextBundle.Manifest(), nextBundle, nil, invalidPolicy)
	policyRejected, receivedPolicyErr := applyBeforeCheck(policyInput, "policy", bundle.StatusSucceeded)
	var receivedPolicyCause *json.UnmarshalTypeError
	if !errors.As(receivedPolicyErr, &receivedPolicyCause) || receivedPolicyCause.Value != "string" || receivedPolicyCause.Type != reflect.TypeOf(int64(0)) ||
		!strings.Contains(receivedPolicyErr.Error(), "deploy.InstallMatchedBundleConfig phase=policy: node_quota_bytes:") {
		t.Fatal("received policy rejection lost original type cause")
	}
	policyInput.Previous = &old.Outcome.RunningRecord
	wrongPolicyAPI := policyInput
	wrongPolicyAPI.RunningRecord.SourceRetention.PolicyCommit.Enforcement.APIAddress = "127.0.0.1:1"
	applyBeforeCheck(wrongPolicyAPI, "policy", bundle.StatusSucceeded)
	// A second production reader sees the exact same persisted counter. Close
	// only its handle to fail F01 after the legal candidate policy is validated.
	evaluateDB, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	evaluateCounter := counters.NewCounterRepo(evaluateDB)
	if row, err := evaluateCounter.Get(scope); err != nil || !reflect.DeepEqual(row, beforeCounter) {
		t.Fatal("evaluate reader must use the same Node DB and exact counter")
	}
	if err := evaluateDB.Close(); err != nil {
		t.Fatal(err)
	}
	evaluateInput := input
	evaluateInput.Previous = nil
	evaluateInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = nextReceived
	evaluateInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.Counter = evaluateCounter
	evaluateRejected, evaluateErr := applyBeforeCheck(evaluateInput, "evaluate", bundle.StatusSucceeded)
	var evaluateCause *derrors.DomainError
	if !errors.As(evaluateErr, &evaluateCause) || evaluateCause.Code != counters.CodeCounterRepoGetFailed ||
		evaluateCause.Op != "counters.CounterRepo.Get" || !reflect.DeepEqual(evaluateCause.Context, []derrors.KeyValue{
		{Key: "event", Value: counters.EventCounterRepoGet}, {Key: "phase", Value: "read"},
		{Key: "scope_type", Value: "node"}, {Key: "scope_id", Value: nodeID},
	}) || evaluateCause.Err == nil || evaluateCause.Err.Error() != "sql: database is closed" ||
		!errors.Is(evaluateErr, evaluateCause.Err) ||
		!strings.Contains(evaluateErr.Error(), "deploy.InstallMatchedBundleConfig phase=evaluate: quota: EvaluateAllPolicies: node counter:") ||
		!reflect.DeepEqual(evaluateRejected.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched, MatchedBundleInstallResult{FailurePhase: "evaluate"}) {
		t.Fatal("evaluate failure lost its complete counter cause or zero matched result")
	}
	evaluateInput.Previous = &old.Outcome.RunningRecord
	wrongEvaluateAPI := evaluateInput
	wrongEvaluateAPI.RunningRecord.SourceRetention.PolicyCommit.Enforcement.APIAddress = "127.0.0.1:1"
	applyBeforeCheck(wrongEvaluateAPI, "evaluate", bundle.StatusSucceeded)
	t.Log("evaluate without receipt or with mismatched API: unknown, empty identity, zero observation/write")
	// The original success receipt remains in this continuous exclusive window.
	zeroTimeInput := input
	zeroTimeInput.Previous = nil
	zeroTimeInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = nextReceived
	zeroTimeInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.Now = time.Time{}
	inputRejected, inputErr := applyBeforeCheck(zeroTimeInput, "input", bundle.StatusSucceeded)
	inputCause := errors.Unwrap(errors.Unwrap(errors.Unwrap(errors.Unwrap(errors.Unwrap(inputErr)))))
	if inputErr.Error() != "deploy.InstallMatchedBundleWithRunningRecord phase=install: deploy.InstallMatchedBundleWithSourceRetention phase=install: deploy.InstallMatchedBundleWithPolicyCommit phase=install: deploy.InstallMatchedBundleWithEnforcement phase=install: deploy.InstallMatchedBundleConfig phase=input: configured Core, counter reader, runtime, and evaluation time are required" ||
		inputCause == nil || inputCause.Error() != "configured Core, counter reader, runtime, and evaluation time are required" ||
		errors.Unwrap(inputCause) != nil || !errors.Is(inputErr, inputCause) ||
		!reflect.DeepEqual(inputRejected.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched, MatchedBundleInstallResult{FailurePhase: "input"}) {
		t.Fatal("post-validation input failure lost its complete cause or zero matched result")
	}
	zeroTimeInput.Previous = &old.Outcome.RunningRecord
	wrongInputAPI := zeroTimeInput
	wrongInputAPI.RunningRecord.SourceRetention.PolicyCommit.Enforcement.APIAddress = "127.0.0.1:1"
	applyBeforeCheck(wrongInputAPI, "input", bundle.StatusSucceeded)
	t.Log("input without receipt or with mismatched API: unknown, empty identity, zero observation/write")
	nilRunningInput := zeroTimeInput
	nilRunningInput.RunningRecord.Running = nil
	_, nilRunningErr := applyBeforeCheck(nilRunningInput, "", "")
	if !strings.Contains(nilRunningErr.Error(), "running configuration repository is required") {
		t.Fatal("outer input rejection lost original cause")
	}
	assertRejected := func(got MatchedBundleApplyResult, err error, state bundle.RuntimeState, id string) {
		t.Helper()
		assertSummary(got, err, rejectedID, id, state)
		var exit *exec.ExitError
		var checkErr *xray.TestConfigError
		check := got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check
		if !errors.Is(err, xray.ErrConfigInvalid) || !errors.As(err, &exit) || exit.ExitCode() != 23 ||
			!errors.As(err, &checkErr) || checkErr.Result != check.TestResult || !check.TestResult.Started ||
			check.RevisionID != rejectedID || check.TestResult.ExitCode != 23 || check.TestResult.Stdout+check.TestResult.Stderr == "" ||
			got.Outcome.RunningRecord.FailurePhase != "install" ||
			got.Outcome.Recovery != nil || got.Outcome.RunningRecord.Recorded != nil ||
			got.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.ConfigReplaced ||
			runtime.stops != 1 || runtime.starts != 1 {
			t.Fatal("original rejection cause or stage facts lost")
		}
		assertCheckStage(got, rejectedID, bundle.StatusFailed, true, 23, checkErr.Error())
	}
	// An actual checker invocation that cannot start has no process exit code.
	noStartInput := input
	noStartInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = nextReceived
	noStartInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.Core.Binary = filepath.Join(root, "missing-xray")
	clearCommands()
	noStart, noStartErr := ApplyMatchedBundle(ctx, noStartInput)
	assertSummary(noStart, noStartErr, nextID, "", bundle.RuntimeStateUnknown)
	var noStartCheckErr *xray.TestConfigError
	noStartCheck := noStart.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check
	if !errors.Is(noStartErr, xray.ErrBinaryNotFound) || !errors.Is(noStartErr, os.ErrNotExist) ||
		!errors.As(noStartErr, &noStartCheckErr) || noStartCheckErr.Result != noStartCheck.TestResult ||
		noStartCheck.RevisionID != nextID || noStartCheck.TestResult.Started || noStartCheck.TestResult.ExitCode != 0 ||
		noStart.Outcome.Recovery != nil || noStart.Outcome.FailureRecorded != nil ||
		noStart.Outcome.RunningRecord.Recorded != nil || noStart.Outcome.RunningRecord.FailurePhase != "install" ||
		noStart.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.ConfigReplaced ||
		runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("checker start failure lost original cause or changed config/runtime")
	}
	assertCheckStage(noStart, nextID, bundle.StatusFailed, false, 0, noStartCheckErr.Error())
	assertCommands("")

	input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = rejectedReceived
	clearCommands()
	missing, missingErr := ApplyMatchedBundle(ctx, input)
	assertRejected(missing, missingErr, bundle.RuntimeStateUnknown, "")
	if missing.Outcome.FailureRecorded != nil {
		t.Fatal("missing receipt wrote failure")
	}
	assertCommands("")

	// The unmodified success receipt stays within this continuous exclusive
	// window; no Core/config mutation occurs before the rejected requests.
	input.Previous = &old.Outcome.RunningRecord
	clearCommands()
	unchanged, rejectErr := ApplyMatchedBundle(ctx, input)
	assertRejected(unchanged, rejectErr, bundle.RuntimeStateUnchanged, oldID)
	wantFailure := oldRunning
	wantFailure.RequestedRevisionID, wantFailure.RuntimeState, wantFailure.Status = rejectedID, bundle.RuntimeStateUnchanged, bundle.StatusFailed
	if !reflect.DeepEqual(unchanged.Outcome.FailureRecorded, &wantFailure) {
		t.Fatal("original unchanged failure record lost")
	}
	assertRecordStage(unchanged, 2, 1, rejectedID, oldID, bundle.RuntimeStateUnchanged, true, "")
	assertCommands("show\n")
	var writes int
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 1 {
		t.Fatalf("failure writes=%d err=%v", writes, err)
	}
	// A real missing request file must not borrow metadata from Previous or DB.
	earlyInput := input
	earlyInput.Previous = nil
	earlyInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = filepath.Join(root, "missing.json")
	clearCommands()
	early, earlyErr := applyBeforeCheck(earlyInput, "read", "")
	assertSummary(early, earlyErr, "", "", bundle.RuntimeStateUnknown)
	if !errors.Is(earlyErr, os.ErrNotExist) || early.Outcome.RunningRecord.FailurePhase != "install" || early.Outcome.FailureRecorded != nil ||
		early.Apply.Stages != nil || early.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install.Check.RevisionID != "" {
		t.Fatal("early request failure lost original cause or facts")
	}
	assertCommands("")
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, beforeActive) {
		t.Fatal("rejected requests changed effective config")
	}
	mismatchedAPI := earlyInput
	mismatchedAPI.Previous = &old.Outcome.RunningRecord
	mismatchedAPI.RunningRecord.SourceRetention.PolicyCommit.Enforcement.APIAddress = "127.0.0.1:1"
	applyBeforeCheck(mismatchedAPI, "read", "")

	// The same original success receipt and boot confirm the old running
	// revision without supplying any identity for the unread request.
	earlyInput.Previous = &old.Outcome.RunningRecord
	var readChangesBefore, readChangesAfter int
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	readUnchanged, readErr := ApplyMatchedBundle(ctx, earlyInput)
	assertSummary(readUnchanged, readErr, "", oldID, bundle.RuntimeStateUnchanged)
	wantFailure.RequestedRevisionID = ""
	if readErr == nil || readErr.Error() != earlyErr.Error() ||
		!reflect.DeepEqual(readUnchanged.Outcome.RunningRecord, early.Outcome.RunningRecord) ||
		readUnchanged.Outcome.Recovery != nil || !reflect.DeepEqual(readUnchanged.Outcome.FailureRecorded, &wantFailure) ||
		len(readUnchanged.Apply.Stages) != 1 {
		t.Fatal("read failure lost original facts or borrowed request identity")
	}
	var readCause *os.PathError
	if !errors.As(readErr, &readCause) || readCause.Op != "open" ||
		readCause.Path != earlyInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath ||
		!errors.Is(readCause.Err, os.ErrNotExist) {
		t.Fatal("read failure lost original PathError")
	}
	assertRecordStage(readUnchanged, 0, 1, "", oldID, bundle.RuntimeStateUnchanged, true, "")
	assertCommands("show\n")
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("read failure did not persist empty requested revision")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 2 {
		t.Fatalf("read failure writes=%d err=%v", writes, err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter-readChangesBefore != 2 {
		t.Fatal("read failure must write only the running row and its counting trigger")
	}
	// Target validation precedes checking and mutation, retaining no manifest.
	// The same success receipt, confirmed row and boot still prove unchanged.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	targetUnchanged, targetUnchangedErr := ApplyMatchedBundle(ctx, wrongInput)
	assertSummary(targetUnchanged, targetUnchangedErr, "", oldID, bundle.RuntimeStateUnchanged)
	var unchangedTargetCause *derrors.DomainError
	if targetUnchangedErr == nil || targetUnchangedErr.Error() != targetErr.Error() ||
		!errors.Is(targetUnchangedErr, ErrBundleTargetMismatch) || !errors.As(targetUnchangedErr, &unchangedTargetCause) ||
		!reflect.DeepEqual(unchangedTargetCause, targetCause) ||
		!reflect.DeepEqual(targetUnchanged.Outcome.RunningRecord, targetRejected.Outcome.RunningRecord) ||
		targetUnchanged.Outcome.Recovery != nil || !reflect.DeepEqual(targetUnchanged.Outcome.FailureRecorded, &wantFailure) ||
		len(targetUnchanged.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("target failure lost original facts or borrowed request identity")
	}
	assertValidateStage(targetUnchanged, "", bundle.StatusFailed, targetErr.Error())
	assertRecordStage(targetUnchanged, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, true, "")
	assertCommands("show\n")
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("target failure did not persist empty requested revision")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 3 {
		t.Fatalf("target failure writes=%d err=%v", writes, err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter-readChangesBefore != 2 {
		t.Fatal("target failure must write only the running row and its counting trigger")
	}
	// The same success receipt, confirmed binding and boot prove unchanged
	// after received policy rejection, without filling the empty manifest.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	policyUnchanged, policyUnchangedErr := ApplyMatchedBundle(ctx, policyInput)
	assertSummary(policyUnchanged, policyUnchangedErr, "", oldID, bundle.RuntimeStateUnchanged)
	var unchangedPolicyCause *json.UnmarshalTypeError
	if policyUnchangedErr == nil || policyUnchangedErr.Error() != receivedPolicyErr.Error() ||
		!errors.As(policyUnchangedErr, &unchangedPolicyCause) || !reflect.DeepEqual(unchangedPolicyCause, receivedPolicyCause) ||
		!reflect.DeepEqual(policyUnchanged.Outcome.RunningRecord, policyRejected.Outcome.RunningRecord) ||
		policyUnchanged.Outcome.Recovery != nil || !reflect.DeepEqual(policyUnchanged.Outcome.FailureRecorded, &wantFailure) ||
		len(policyUnchanged.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("received policy failure lost original facts or borrowed request identity")
	}
	assertValidateStage(policyUnchanged, "", bundle.StatusSucceeded, "")
	assertRecordStage(policyUnchanged, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, true, "")
	assertCommands("show\n")
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("received policy failure did not persist empty requested revision")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 4 {
		t.Fatalf("received policy failure writes=%d err=%v", writes, err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter-readChangesBefore != 2 {
		t.Fatal("received policy failure must write only the running row and its counting trigger")
	}
	// Keep the original success receipt and same Core boot: evaluate has not
	// reached the checker, so record only unchanged with an empty request.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	evaluateUnchanged, evaluateUnchangedErr := ApplyMatchedBundle(ctx, evaluateInput)
	assertSummary(evaluateUnchanged, evaluateUnchangedErr, "", oldID, bundle.RuntimeStateUnchanged)
	var unchangedEvaluateCause *derrors.DomainError
	if evaluateUnchangedErr == nil || evaluateUnchangedErr.Error() != evaluateErr.Error() ||
		!errors.As(evaluateUnchangedErr, &unchangedEvaluateCause) || !reflect.DeepEqual(unchangedEvaluateCause, evaluateCause) ||
		!errors.Is(evaluateUnchangedErr, evaluateCause.Err) ||
		!reflect.DeepEqual(evaluateUnchanged.Outcome.RunningRecord, evaluateRejected.Outcome.RunningRecord) ||
		evaluateUnchanged.Outcome.Recovery != nil || !reflect.DeepEqual(evaluateUnchanged.Outcome.FailureRecorded, &wantFailure) ||
		len(evaluateUnchanged.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("evaluate unchanged lost original cause, facts or empty request")
	}
	assertValidateStage(evaluateUnchanged, "", bundle.StatusSucceeded, "")
	assertRecordStage(evaluateUnchanged, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, true, "")
	assertCommands("show\n")
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("evaluate unchanged did not persist the original Core with empty requested revision")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 5 {
		t.Fatalf("evaluate unchanged writes=%d err=%v", writes, err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter-readChangesBefore != 2 {
		t.Fatal("evaluate unchanged must write only the running row and its counting trigger")
	}
	t.Logf("evaluate same receipt/boot: unchanged, one show, empty request, one running UPDATE; cause=%v", evaluateUnchangedErr)
	// The target passed but the explicit time was rejected before the checker.
	// The same original success receipt and boot still prove unchanged.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	inputUnchanged, inputUnchangedErr := ApplyMatchedBundle(ctx, zeroTimeInput)
	assertSummary(inputUnchanged, inputUnchangedErr, "", oldID, bundle.RuntimeStateUnchanged)
	unchangedInputCause := errors.Unwrap(errors.Unwrap(errors.Unwrap(errors.Unwrap(errors.Unwrap(inputUnchangedErr)))))
	if inputUnchangedErr == nil || inputUnchangedErr.Error() != inputErr.Error() ||
		!reflect.DeepEqual(unchangedInputCause, inputCause) || !errors.Is(inputUnchangedErr, unchangedInputCause) ||
		!reflect.DeepEqual(inputUnchanged.Outcome.RunningRecord, inputRejected.Outcome.RunningRecord) ||
		inputUnchanged.Outcome.Recovery != nil || !reflect.DeepEqual(inputUnchanged.Outcome.FailureRecorded, &wantFailure) ||
		len(inputUnchanged.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("input unchanged lost original cause, facts or empty request")
	}
	assertValidateStage(inputUnchanged, "", bundle.StatusSucceeded, "")
	assertRecordStage(inputUnchanged, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, true, "")
	assertCommands("show\n")
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("input unchanged did not persist the original Core with empty requested revision")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 6 {
		t.Fatalf("input unchanged writes=%d err=%v", writes, err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter-readChangesBefore != 2 {
		t.Fatal("input unchanged must write only the running row and its counting trigger")
	}
	t.Logf("input same receipt/boot: unchanged, one show, empty request, one running UPDATE; cause=%v", inputUnchangedErr)
	// A legal candidate invokes the real checker on the same Core binding.
	// Removing exec permission leaves the running process and active file alone.
	if boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx); err != nil || boot != old.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.CoreBootID {
		t.Fatal("original successful Core boot unavailable before checker start failure")
	}
	if err := os.Chmod(binary, 0o600); err != nil {
		t.Fatal(err)
	}
	checkerInput := input
	checkerInput.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = nextReceived
	for _, proof := range []struct {
		previous *MatchedBundleRunningRecordResult
		state    bundle.RuntimeState
	}{
		{nil, bundle.RuntimeStateUnknown},
		{&old.Outcome.RunningRecord, bundle.RuntimeStateUnchanged},
	} {
		checkerInput.Previous = proof.previous
		if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
			t.Fatal(err)
		}
		clearCommands()
		checkerFailed, checkerErr := ApplyMatchedBundle(ctx, checkerInput)
		policyCommit := checkerFailed.Outcome.RunningRecord.SourceRetention.PolicyCommit
		matched := policyCommit.Matched
		install := matched.Install
		var checkCause *xray.TestConfigError
		var execCause *os.PathError
		if !errors.As(checkerErr, &checkCause) || !errors.As(checkerErr, &execCause) ||
			!errors.Is(checkerErr, os.ErrPermission) || execCause.Op != "fork/exec" || execCause.Path != binary ||
			checkCause.Binary != binary || checkCause.Result != install.Check.TestResult ||
			install.Check.RevisionID != nextID || install.Check.TestResult != (xray.TestResult{}) ||
			checkerFailed.Outcome.RunningRecord.FailurePhase != "install" || matched.FailurePhase != "install" ||
			!strings.Contains(checkerErr.Error(), "deploy.InstallMatchedBundleConfig phase=install: node deploy: InstallEffectiveConfig phase=check: "+checkCause.Error()) ||
			!reflect.DeepEqual(matched.Manifest, nextBundle.Manifest()) ||
			!bytes.Equal(matched.CompleteConfig, newConfig) || !bytes.Equal(matched.TrafficPolicyJSON, nextBundle.TrafficPolicy()) ||
			!reflect.DeepEqual(matched.TrafficPolicy, currentPolicy) ||
			!reflect.DeepEqual(matched.Plan, old.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Plan) ||
			install.Core != configured || install.ConfigReplaced || install.RebuiltStatus.PID != 0 ||
			checkerFailed.Outcome.Recovery != nil || checkerFailed.Outcome.RunningRecord.Recorded != nil ||
			checkerFailed.Outcome.RunningRecord.SourceRetention.SourceRetained || policyCommit.Policy.Applied ||
			policyCommit.Enforcement.RevisionID != "" || runtime.stops != 1 || runtime.starts != 1 {
			t.Fatalf("checker start failure lost original cause or same-call facts: %v", checkerErr)
		}
		var delta int
		if proof.previous == nil {
			assertSummary(checkerFailed, checkerErr, nextID, "", bundle.RuntimeStateUnknown)
			assertCommands("")
			if checkerFailed.Outcome.FailureRecorded != nil || len(checkerFailed.Apply.Stages) != 2 {
				t.Fatal("checker start failure without receipt borrowed identity or wrote failure")
			}
		} else {
			assertSummary(checkerFailed, checkerErr, nextID, oldID, bundle.RuntimeStateUnchanged)
			wantFailure.RequestedRevisionID = nextID
			if !reflect.DeepEqual(checkerFailed.Outcome.FailureRecorded, &wantFailure) || len(checkerFailed.Apply.Stages) != 3 {
				t.Fatal("same receipt/boot checker start failure lost its real unchanged record")
			}
			assertRecordStage(checkerFailed, 2, 1, nextID, oldID, bundle.RuntimeStateUnchanged, true, "")
			assertCommands("show\n")
			delta = 2 // One original running UPDATE plus its counting trigger.
		}
		assertCheckStage(checkerFailed, nextID, bundle.StatusFailed, false, 0, checkCause.Error())
		if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter-readChangesBefore != delta {
			t.Fatal("checker start failure wrote beyond its one proven running result")
		}
		if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
			t.Fatal("checker start failure changed confirmed identity or current request")
		}
		if row, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(row, currentPolicy) {
			t.Fatal("checker start failure changed seven-field policy")
		}
		if row, err := counter.Get(scope); err != nil || !reflect.DeepEqual(row, beforeCounter) {
			t.Fatal("checker start failure changed cycle/lifetime/raw counter")
		}
		if rows, err := reports.List(); err != nil || !reflect.DeepEqual(rows, beforeReports) {
			t.Fatal("checker start failure changed existing F05 reports")
		}
		if config, err := os.ReadFile(active); err != nil || !bytes.Equal(config, beforeActive) {
			t.Fatal("checker start failure changed effective config")
		}
		if wire, err := os.ReadFile(currentBundlePath(dbPath, oldID)); err != nil || !bytes.Equal(wire, oldWire) {
			t.Fatal("checker start failure changed confirmed original wire")
		}
		if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil || source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
			t.Fatal("checker start failure changed confirmed recovery selection")
		}
		if _, err := os.Stat(currentBundlePath(dbPath, nextID)); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("checker start failure retained a new source")
		}
		t.Logf("checker not started: %s, total_changes delta=%d, original typed cause=%v, exec cause=%v", proof.state, delta, checkerErr, execCause)
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 7 {
		t.Fatalf("checker start failure running writes=%d err=%v", writes, err)
	}
	if boot, err := xray.NewRuntimeStatusProvider().GetXrayBootID(ctx); err != nil || boot != old.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.CoreBootID {
		t.Fatal("checker start failure changed original successful Core boot")
	}
	if copied, err := os.ReadFile(binary); err != nil || !bytes.Equal(copied, officialBinary) {
		t.Fatal("checker start failure changed official binary bytes")
	}
	if err := os.Chmod(binary, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_apply_result_write BEFORE UPDATE ON running_config
WHEN NEW.runtime_state = 'unchanged'
BEGIN SELECT RAISE(ABORT, 'apply result writer failure'); END`); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	writeFailed, writeErr := ApplyMatchedBundle(ctx, input)
	assertRejected(writeFailed, writeErr, bundle.RuntimeStateUnchanged, oldID)
	joined, ok := writeErr.(interface{ Unwrap() []error })
	var sqliteCause *sqlite.Error
	if !ok || len(joined.Unwrap()) != 2 || writeFailed.Outcome.FailureRecorded != nil ||
		!errors.As(joined.Unwrap()[1], &sqliteCause) || !strings.Contains(sqliteCause.Error(), "apply result writer failure") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "phase=unchanged-record") ||
		!errors.Is(writeErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) {
		t.Fatal("writer failure lost original joined causes or observed identity")
	}
	assertRecordStage(writeFailed, 2, 1, rejectedID, oldID, bundle.RuntimeStateUnchanged, false, joined.Unwrap()[1].Error())
	assertCommands("show\n")

	// Reuse the same real SQLite rejection for the unread request's writer.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	readWriteFailed, readWriteErr := ApplyMatchedBundle(ctx, earlyInput)
	assertSummary(readWriteFailed, readWriteErr, "", oldID, bundle.RuntimeStateUnchanged)
	readJoined, ok := readWriteErr.(interface{ Unwrap() []error })
	if !ok || len(readJoined.Unwrap()) != 2 || readJoined.Unwrap()[0].Error() != earlyErr.Error() ||
		readJoined.Unwrap()[1].Error() != joined.Unwrap()[1].Error() ||
		!errors.As(readJoined.Unwrap()[0], &readCause) || !errors.Is(readWriteErr, os.ErrNotExist) ||
		!reflect.DeepEqual(readWriteFailed.Outcome.RunningRecord, early.Outcome.RunningRecord) ||
		readWriteFailed.Outcome.Recovery != nil || readWriteFailed.Outcome.FailureRecorded != nil ||
		!errors.As(readJoined.Unwrap()[1], &sqliteCause) || !strings.Contains(sqliteCause.Error(), "apply result writer failure") ||
		!strings.Contains(readJoined.Unwrap()[1].Error(), "phase=unchanged-record") ||
		!errors.Is(readJoined.Unwrap()[1], &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		len(readWriteFailed.Apply.Stages) != 1 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("read writer rejection lost original causes, facts or observed identity")
	}
	assertRecordStage(readWriteFailed, 0, 1, "", oldID, bundle.RuntimeStateUnchanged, false, readJoined.Unwrap()[1].Error())
	assertCommands("show\n")
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter != readChangesBefore {
		t.Fatal("read writer rejection changed Node state")
	}
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("read writer rejection changed confirmed row")
	}
	// Reuse the same SQLite rejection: validation keeps only the first cause,
	// and record keeps only the second cause while the overall request fails.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	targetWriteFailed, targetWriteErr := ApplyMatchedBundle(ctx, wrongInput)
	assertSummary(targetWriteFailed, targetWriteErr, "", oldID, bundle.RuntimeStateUnchanged)
	targetJoined, ok := targetWriteErr.(interface{ Unwrap() []error })
	var targetWriteCause, recordDomainCause *derrors.DomainError
	if !ok || len(targetJoined.Unwrap()) != 2 || targetJoined.Unwrap()[0].Error() != targetErr.Error() ||
		!errors.Is(targetJoined.Unwrap()[0], ErrBundleTargetMismatch) || !errors.Is(targetWriteErr, ErrBundleTargetMismatch) ||
		!errors.As(targetJoined.Unwrap()[0], &targetWriteCause) || !reflect.DeepEqual(targetWriteCause, targetCause) ||
		!errors.As(targetJoined.Unwrap()[1], &recordDomainCause) || recordDomainCause.Code != stateslots.CodeRunningConfigUpsertFailed ||
		!errors.Is(targetJoined.Unwrap()[1], &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.Is(targetWriteErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.As(targetJoined.Unwrap()[1], &sqliteCause) || !errors.Is(targetWriteErr, sqliteCause) ||
		!strings.Contains(sqliteCause.Error(), "apply result writer failure") ||
		targetJoined.Unwrap()[1].Error() != readJoined.Unwrap()[1].Error() ||
		!reflect.DeepEqual(targetWriteFailed.Outcome.RunningRecord, targetRejected.Outcome.RunningRecord) ||
		targetWriteFailed.Outcome.Recovery != nil || targetWriteFailed.Outcome.FailureRecorded != nil ||
		len(targetWriteFailed.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("target writer rejection lost original causes, facts or observed identity")
	}
	assertValidateStage(targetWriteFailed, "", bundle.StatusFailed, targetJoined.Unwrap()[0].Error())
	assertRecordStage(targetWriteFailed, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, false, targetJoined.Unwrap()[1].Error())
	assertCommands("show\n")
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter != readChangesBefore {
		t.Fatal("target writer rejection changed Node state")
	}
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("target writer rejection changed confirmed row")
	}
	// Reuse the original SQLite rejection: retain the policy type cause first
	// and the complete writer cause second, without changing validation.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	policyWriteFailed, policyWriteErr := ApplyMatchedBundle(ctx, policyInput)
	assertSummary(policyWriteFailed, policyWriteErr, "", oldID, bundle.RuntimeStateUnchanged)
	policyJoined, ok := policyWriteErr.(interface{ Unwrap() []error })
	var policyWriteCause *json.UnmarshalTypeError
	if !ok || len(policyJoined.Unwrap()) != 2 || policyJoined.Unwrap()[0].Error() != receivedPolicyErr.Error() ||
		!errors.As(policyJoined.Unwrap()[0], &policyWriteCause) || !reflect.DeepEqual(policyWriteCause, receivedPolicyCause) ||
		!errors.Is(policyWriteErr, policyWriteCause) ||
		!errors.As(policyJoined.Unwrap()[1], &recordDomainCause) || recordDomainCause.Code != stateslots.CodeRunningConfigUpsertFailed ||
		!errors.Is(policyJoined.Unwrap()[1], &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.Is(policyWriteErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.As(policyJoined.Unwrap()[1], &sqliteCause) || !errors.Is(policyWriteErr, sqliteCause) ||
		!strings.Contains(sqliteCause.Error(), "apply result writer failure") ||
		policyJoined.Unwrap()[1].Error() != targetJoined.Unwrap()[1].Error() ||
		!reflect.DeepEqual(policyWriteFailed.Outcome.RunningRecord, policyRejected.Outcome.RunningRecord) ||
		policyWriteFailed.Outcome.Recovery != nil || policyWriteFailed.Outcome.FailureRecorded != nil ||
		len(policyWriteFailed.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("received policy writer rejection lost original causes, facts or observed identity")
	}
	assertValidateStage(policyWriteFailed, "", bundle.StatusSucceeded, "")
	assertRecordStage(policyWriteFailed, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, false, policyJoined.Unwrap()[1].Error())
	assertCommands("show\n")
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter != readChangesBefore {
		t.Fatal("received policy writer rejection changed Node state")
	}
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("received policy writer rejection changed confirmed row")
	}
	// The same real SQLite trigger rejects the evaluate failure's one writer.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	evaluateWriteFailed, evaluateWriteErr := ApplyMatchedBundle(ctx, evaluateInput)
	assertSummary(evaluateWriteFailed, evaluateWriteErr, "", oldID, bundle.RuntimeStateUnchanged)
	evaluateJoined, ok := evaluateWriteErr.(interface{ Unwrap() []error })
	var evaluateWriteCause *derrors.DomainError
	if !ok || len(evaluateJoined.Unwrap()) != 2 || evaluateJoined.Unwrap()[0].Error() != evaluateErr.Error() ||
		!errors.As(evaluateJoined.Unwrap()[0], &evaluateWriteCause) || !reflect.DeepEqual(evaluateWriteCause, evaluateCause) ||
		!errors.Is(evaluateWriteErr, evaluateCause.Err) ||
		!errors.As(evaluateJoined.Unwrap()[1], &recordDomainCause) || recordDomainCause.Code != stateslots.CodeRunningConfigUpsertFailed ||
		!errors.Is(evaluateWriteErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.As(evaluateJoined.Unwrap()[1], &sqliteCause) || !errors.Is(evaluateWriteErr, sqliteCause) ||
		!strings.Contains(sqliteCause.Error(), "apply result writer failure") ||
		evaluateJoined.Unwrap()[1].Error() != policyJoined.Unwrap()[1].Error() ||
		!reflect.DeepEqual(evaluateWriteFailed.Outcome.RunningRecord, evaluateRejected.Outcome.RunningRecord) ||
		evaluateWriteFailed.Outcome.Recovery != nil || evaluateWriteFailed.Outcome.FailureRecorded != nil ||
		len(evaluateWriteFailed.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("evaluate writer rejection lost original causes, facts or observed identity")
	}
	assertValidateStage(evaluateWriteFailed, "", bundle.StatusSucceeded, "")
	assertRecordStage(evaluateWriteFailed, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, false, evaluateJoined.Unwrap()[1].Error())
	assertCommands("show\n")
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter != readChangesBefore {
		t.Fatal("evaluate writer rejection changed Node state")
	}
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("evaluate writer rejection changed the confirmed row")
	}
	t.Logf("evaluate writer rejected: unchanged, one show, zero committed writes, original result retained; causes=%v", evaluateWriteErr)
	// Reuse the real SQLite rejection for the input failure's one writer.
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	inputWriteFailed, inputWriteErr := ApplyMatchedBundle(ctx, zeroTimeInput)
	assertSummary(inputWriteFailed, inputWriteErr, "", oldID, bundle.RuntimeStateUnchanged)
	inputJoined, ok := inputWriteErr.(interface{ Unwrap() []error })
	var inputRecordCause *derrors.DomainError
	if !ok || len(inputJoined.Unwrap()) != 2 || inputJoined.Unwrap()[0].Error() != inputErr.Error() ||
		!reflect.DeepEqual(inputJoined.Unwrap()[0], inputErr) ||
		!errors.As(inputJoined.Unwrap()[1], &inputRecordCause) || !reflect.DeepEqual(inputRecordCause, recordDomainCause) ||
		!errors.Is(inputWriteErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.As(inputJoined.Unwrap()[1], &sqliteCause) || !errors.Is(inputWriteErr, sqliteCause) ||
		!strings.Contains(sqliteCause.Error(), "apply result writer failure") ||
		inputJoined.Unwrap()[1].Error() != evaluateJoined.Unwrap()[1].Error() ||
		!reflect.DeepEqual(inputWriteFailed.Outcome.RunningRecord, inputRejected.Outcome.RunningRecord) ||
		inputWriteFailed.Outcome.Recovery != nil || inputWriteFailed.Outcome.FailureRecorded != nil ||
		len(inputWriteFailed.Apply.Stages) != 2 || runtime.stops != 1 || runtime.starts != 1 {
		t.Fatal("input writer rejection lost original causes, facts or observed identity")
	}
	inputWriteCause := errors.Unwrap(errors.Unwrap(errors.Unwrap(errors.Unwrap(errors.Unwrap(inputJoined.Unwrap()[0])))))
	if !reflect.DeepEqual(inputWriteCause, inputCause) || !errors.Is(inputWriteErr, inputWriteCause) {
		t.Fatal("input writer rejection lost the underlying input cause")
	}
	assertValidateStage(inputWriteFailed, "", bundle.StatusSucceeded, "")
	assertRecordStage(inputWriteFailed, 1, 1, "", oldID, bundle.RuntimeStateUnchanged, false, inputJoined.Unwrap()[1].Error())
	assertCommands("show\n")
	if err := db.QueryRow("SELECT total_changes()").Scan(&readChangesAfter); err != nil || readChangesAfter != readChangesBefore {
		t.Fatal("input writer rejection changed Node state")
	}
	if row, err := running.Get(); err != nil || !reflect.DeepEqual(row, &wantFailure) {
		t.Fatal("input writer rejection changed the confirmed row")
	}
	t.Logf("input writer rejected: unchanged, one show, zero committed writes, original result retained; causes=%v", inputWriteErr)
	if row, err := policy.CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(row, currentPolicy) {
		t.Fatal("read failures changed seven-field policy")
	}
	if row, err := counter.Get(scope); err != nil || !reflect.DeepEqual(row, beforeCounter) {
		t.Fatal("read failures changed cycle/lifetime/raw counter")
	}
	if rows, err := reports.List(); err != nil || !reflect.DeepEqual(rows, beforeReports) {
		t.Fatal("read failures changed F05 reports")
	}
	if wire, err := os.ReadFile(currentBundlePath(dbPath, oldID)); err != nil || !bytes.Equal(wire, oldWire) {
		t.Fatal("read failures changed confirmed original wire")
	}
	if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil || source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatal("read failures changed recovery selection")
	}
	if config, err := os.ReadFile(active); err != nil || !bytes.Equal(config, beforeActive) {
		t.Fatal("read failures changed effective config")
	}

	input.Previous = nil
	input.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Install.ReceivedPath = nextReceived
	// Both the candidate and its one real recovery reach F16 after committing
	// four client rows. Reject the next inbound write without undoing those rows.
	if _, err := db.Exec(`CREATE TRIGGER reject_reconcile_inbound BEFORE UPDATE ON enforcement_states
WHEN NEW.scope_type = 'inbound'
BEGIN SELECT RAISE(ABORT, 'reconcile inbound writer failure'); END`); err != nil {
		t.Fatal(err)
	}
	var changesBefore, changesAfter int
	if err := db.QueryRow("SELECT total_changes()").Scan(&changesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	partial, partialErr := ApplyMatchedBundle(ctx, input)
	assertSummary(partial, partialErr, nextID, "", bundle.RuntimeStateUnknown)
	assertCheckStage(partial, nextID, bundle.StatusSucceeded, true, 0, "")
	assertApplyStage(partial, bundle.StatusSucceeded, "")
	joined, ok = partialErr.(interface{ Unwrap() []error })
	partialPolicy := partial.Outcome.RunningRecord.SourceRetention.PolicyCommit
	partialRecovery := partial.Outcome.Recovery
	var candidateCause, recoveryCause *sqlite.Error
	if !ok || len(joined.Unwrap()) != 2 || !errors.As(joined.Unwrap()[0], &candidateCause) ||
		!errors.As(joined.Unwrap()[1], &recoveryCause) || !strings.Contains(candidateCause.Error(), "reconcile inbound writer failure") ||
		!strings.Contains(recoveryCause.Error(), "reconcile inbound writer failure") ||
		!strings.Contains(joined.Unwrap()[0].Error(), "deploy.InstallMatchedBundleWithEnforcement phase=enforcement") ||
		!strings.Contains(joined.Unwrap()[0].Error(), "quota: ApplyEnforcementPlan: record inbound") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "deploy.RestoreConfirmedConfig phase=enforcement") ||
		!errors.Is(partialErr, &derrors.DomainError{Code: enforcement.CodeEnforcementRepoUpsertFailed}) ||
		partial.Outcome.RunningRecord.FailurePhase != "enforcement" || partialPolicy.FailurePhase != "enforcement" ||
		partialPolicy.Matched.FailurePhase != "" || partialPolicy.Policy.Applied || partial.Outcome.RunningRecord.SourceRetention.SourceRetained ||
		partial.Outcome.RunningRecord.Recorded != nil || partial.Outcome.FailureRecorded != nil ||
		partialPolicy.Enforcement.Complete || partialPolicy.Enforcement.RevisionID != nextID ||
		partialPolicy.Enforcement.CoreBootID == "" || len(partialPolicy.Enforcement.Actions) != 0 ||
		!reflect.DeepEqual(partialPolicy.Enforcement.Recorded, old.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Recorded[:4]) ||
		partialRecovery == nil || partialRecovery.Restored || partialRecovery.FailurePhase != "enforcement" ||
		partialRecovery.RevisionID != oldID || partialRecovery.Enforcement.RevisionID != oldID || partialRecovery.Enforcement.Complete ||
		partialRecovery.Enforcement.CoreBootID == "" || partialRecovery.Enforcement.CoreBootID == partialPolicy.Enforcement.CoreBootID ||
		len(partialRecovery.Enforcement.Actions) != 0 || !reflect.DeepEqual(partialRecovery.Enforcement.Recorded, partialPolicy.Enforcement.Recorded) ||
		runtime.stops != 3 || runtime.starts != 3 {
		t.Fatalf("real F05 partial failure lost candidate facts or causes: phase=%s err=%v", partial.Outcome.RunningRecord.FailurePhase, partialErr)
	}
	assertReconcileStage(partial, nextID, bundle.StatusFailed, joined.Unwrap()[0].Error(), 4)
	assertRestoreStage(partial, oldID, false, "enforcement", joined.Unwrap()[1].Error())
	if err := db.QueryRow("SELECT total_changes()").Scan(&changesAfter); err != nil || changesAfter-changesBefore != 8 {
		t.Fatalf("partial candidate/recovery committed writes=%d err=%v", changesAfter-changesBefore, err)
	}
	assertCommands("stop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nstop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\n")
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatal("partial F05 failure overwrote confirmed recovery source")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 7 {
		t.Fatalf("partial F05 wrote a running record: writes=%d err=%v", writes, err)
	}
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, beforeActive) {
		t.Fatal("partial F05 recovery lost old effective config")
	}
	if _, err := os.Stat(currentBundlePath(dbPath, nextID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("partial F05 retained an unconfirmed candidate source")
	}
	if _, err := db.Exec("DROP TRIGGER reject_reconcile_inbound"); err != nil {
		t.Fatal(err)
	}
	// Keep a distinguishable full current policy while the same candidate
	// reaches its real singleton UPDATE after successful Install and F05.
	oldPolicy := currentPolicy
	oldQuota := int64(16)
	oldPolicy.NodeQuotaBytes = &oldQuota
	if err := policy.ReplaceCurrentTrafficPolicy(ctx, oldPolicy); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER reject_apply_policy BEFORE UPDATE ON current_traffic_policy
BEGIN SELECT RAISE(ABORT, 'apply policy writer failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&changesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	policyFailed, policyErr := ApplyMatchedBundle(ctx, input)
	assertSummary(policyFailed, policyErr, nextID, oldID, bundle.RuntimeStateRestored)
	assertCheckStage(policyFailed, nextID, bundle.StatusSucceeded, true, 0, "")
	assertApplyStage(policyFailed, bundle.StatusSucceeded, "")
	assertReconcileStage(policyFailed, nextID, bundle.StatusSucceeded, "", 7)
	failedCommit := policyFailed.Outcome.RunningRecord.SourceRetention.PolicyCommit
	failedRecovery := policyFailed.Outcome.Recovery
	wantFailure.RequestedRevisionID, wantFailure.RuntimeState = nextID, bundle.RuntimeStateRestored
	var policyCause *sqlite.Error
	if !errors.As(policyErr, &policyCause) || !strings.Contains(policyCause.Error(), "apply policy writer failure") ||
		!errors.Is(policyErr, &derrors.DomainError{Code: statepolicy.CodeCurrentTrafficPolicyReplaceFailed}) ||
		!strings.Contains(policyErr.Error(), "deploy.ApplyPolicyDocument: replace current policy") ||
		policyFailed.Outcome.RunningRecord.FailurePhase != "policy" || failedCommit.FailurePhase != "policy" ||
		failedCommit.Policy.Applied || failedCommit.Matched.FailurePhase != "" ||
		!reflect.DeepEqual(failedCommit.Matched.TrafficPolicy, currentPolicy) ||
		!bytes.Equal(failedCommit.Matched.TrafficPolicyJSON, nextBundle.TrafficPolicy()) ||
		!failedCommit.Matched.Install.ConfigReplaced || failedCommit.Matched.Install.RebuiltStatus.PID <= 0 ||
		!failedCommit.Enforcement.Complete || len(failedCommit.Enforcement.Actions) != 0 ||
		!reflect.DeepEqual(failedCommit.Enforcement.Recorded, old.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement.Recorded) ||
		policyFailed.Outcome.RunningRecord.SourceRetention.SourceRetained || policyFailed.Outcome.RunningRecord.Recorded != nil ||
		failedRecovery == nil || !failedRecovery.Restored || failedRecovery.RevisionID != oldID ||
		!failedRecovery.Enforcement.Complete || len(failedRecovery.Enforcement.Actions) != 0 ||
		!reflect.DeepEqual(failedRecovery.Enforcement.Recorded, failedCommit.Enforcement.Recorded) ||
		failedRecovery.Enforcement.CoreBootID == "" || failedCommit.Enforcement.CoreBootID == "" ||
		failedRecovery.Enforcement.CoreBootID == failedCommit.Enforcement.CoreBootID ||
		!reflect.DeepEqual(policyFailed.Outcome.FailureRecorded, &wantFailure) || runtime.stops != 5 || runtime.starts != 5 {
		t.Fatalf("real policy failure lost same candidate facts or cause: phase=%s err=%v", failedCommit.FailurePhase, policyErr)
	}
	assertPolicyStage(policyFailed, nextID, false, policyErr.Error())
	assertRestoreStage(policyFailed, oldID, true, "", "")
	assertRecordStage(policyFailed, 6, 1, nextID, oldID, bundle.RuntimeStateRestored, true, "")
	if err := db.QueryRow("SELECT total_changes()").Scan(&changesAfter); err != nil || changesAfter-changesBefore != 16 {
		t.Fatalf("policy failure committed writes=%d err=%v", changesAfter-changesBefore, err)
	}
	assertCommands("stop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\nstop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\n")
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, beforeActive) {
		t.Fatal("policy failure did not restore old effective config")
	}
	if _, err := os.Stat(currentBundlePath(dbPath, nextID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed policy retained a candidate source")
	}
	policyReopened, err := core.OpenStateDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := statepolicy.NewRepository(policyReopened).CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, oldPolicy) {
		t.Fatal("policy failure changed reopened seven-field current policy")
	}
	if got, err := counters.NewCounterRepo(policyReopened).Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatal("policy failure changed cycle/lifetime/raw counter")
	}
	if source, err := ReadCurrentBundle(dbPath, stateslots.NewRunningConfigRepo(policyReopened), configured); err != nil ||
		source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatal("policy failure lost confirmed original recovery source")
	}
	if err := policyReopened.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 8 {
		t.Fatalf("policy failure running writes=%d err=%v", writes, err)
	}
	if _, err := db.Exec("DROP TRIGGER reject_apply_policy"); err != nil {
		t.Fatal(err)
	}
	// Reject only the real successful running write after Install/F05/policy/
	// source have completed. The unchanged receipt's uses have all ended.
	if _, err := db.Exec(`CREATE TRIGGER reject_applied_result_write BEFORE UPDATE ON running_config
WHEN NEW.runtime_state = 'applied'
BEGIN SELECT RAISE(ABORT, 'apply config later writer failure'); END`); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	restored, restoredErr := ApplyMatchedBundle(ctx, input)
	assertSummary(restored, restoredErr, nextID, oldID, bundle.RuntimeStateRestored)
	assertCheckStage(restored, nextID, bundle.StatusSucceeded, true, 0, "")
	assertApplyStage(restored, bundle.StatusSucceeded, "")
	assertReconcileStage(restored, nextID, bundle.StatusSucceeded, "", 7)
	assertPolicyStage(restored, nextID, true, "")
	assertRestoreStage(restored, oldID, true, "", "")
	assertRecordStage(restored, 5, 2, nextID, nextID, bundle.RuntimeStateApplied, false, restoredErr.Error())
	assertRecordStage(restored, 7, 2, nextID, oldID, bundle.RuntimeStateRestored, true, "")
	var recordCause *sqlite.Error
	policyCommit := restored.Outcome.RunningRecord.SourceRetention.PolicyCommit
	restoredRecovery := restored.Outcome.Recovery
	wantFailure.RequestedRevisionID, wantFailure.RuntimeState = nextID, bundle.RuntimeStateRestored
	if !errors.As(restoredErr, &recordCause) || !strings.Contains(recordCause.Error(), "apply config later writer failure") ||
		!errors.Is(restoredErr, &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!strings.Contains(restoredErr.Error(), "phase=record") || restored.Outcome.RunningRecord.FailurePhase != "record" ||
		policyCommit.Matched.FailurePhase != "" || !policyCommit.Matched.Install.ConfigReplaced || policyCommit.Matched.Install.RebuiltStatus.PID <= 0 ||
		!policyCommit.Enforcement.Complete || len(policyCommit.Enforcement.Recorded) != 7 || len(policyCommit.Enforcement.Actions) != 0 ||
		!policyCommit.Policy.Applied || !restored.Outcome.RunningRecord.SourceRetention.SourceRetained || restored.Outcome.RunningRecord.Recorded != nil ||
		restoredRecovery == nil || !restoredRecovery.Restored || restoredRecovery.RevisionID != oldID ||
		!restoredRecovery.Enforcement.Complete || len(restoredRecovery.Enforcement.Recorded) != 7 || len(restoredRecovery.Enforcement.Actions) != 0 ||
		restoredRecovery.Enforcement.CoreBootID == policyCommit.Enforcement.CoreBootID ||
		!reflect.DeepEqual(restored.Outcome.FailureRecorded, &wantFailure) || runtime.stops != 7 || runtime.starts != 7 {
		t.Fatalf("later writer failure changed install stage or lost real recovery: phase=%s err=%v", restored.Outcome.RunningRecord.FailurePhase, restoredErr)
	}
	assertCommands("stop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\nstop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\n")
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, beforeActive) || !bytes.Equal(got, restoredRecovery.Install.EffectiveConfig) {
		t.Fatal("later writer failure did not restore old effective config")
	}
	if got, err := os.ReadFile(currentBundlePath(dbPath, nextID)); err != nil {
		t.Fatal(err)
	} else if wire, err := os.ReadFile(nextReceived); err != nil || !bytes.Equal(got, wire) {
		t.Fatal("successful source stage lost complete candidate wire")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 9 {
		t.Fatalf("later failure writes=%d err=%v", writes, err)
	}
	// Reject the subsequent restored/failed writer too. The same real recovery
	// still completes; neither failed write changes the confirmed source row.
	if _, err := db.Exec(`CREATE TRIGGER reject_restored_result_write BEFORE UPDATE ON running_config
WHEN NEW.runtime_state = 'restored'
BEGIN SELECT RAISE(ABORT, 'restored result writer failure'); END`); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT total_changes()").Scan(&changesBefore); err != nil {
		t.Fatal(err)
	}
	clearCommands()
	restoreWriteFailed, restoreWriteErr := ApplyMatchedBundle(ctx, input)
	assertSummary(restoreWriteFailed, restoreWriteErr, nextID, oldID, bundle.RuntimeStateRestored)
	assertCheckStage(restoreWriteFailed, nextID, bundle.StatusSucceeded, true, 0, "")
	assertApplyStage(restoreWriteFailed, bundle.StatusSucceeded, "")
	assertReconcileStage(restoreWriteFailed, nextID, bundle.StatusSucceeded, "", 7)
	assertPolicyStage(restoreWriteFailed, nextID, true, "")
	assertRestoreStage(restoreWriteFailed, oldID, true, "", "")
	joined, ok = restoreWriteErr.(interface{ Unwrap() []error })
	var applicationWriteCause, restoredWriteCause *sqlite.Error
	writeCommit := restoreWriteFailed.Outcome.RunningRecord.SourceRetention.PolicyCommit
	writeRecovery := restoreWriteFailed.Outcome.Recovery
	if !ok || len(joined.Unwrap()) != 2 ||
		!errors.As(joined.Unwrap()[0], &applicationWriteCause) || !errors.As(joined.Unwrap()[1], &restoredWriteCause) ||
		!strings.Contains(applicationWriteCause.Error(), "apply config later writer failure") ||
		!strings.Contains(restoredWriteCause.Error(), "restored result writer failure") ||
		!strings.Contains(joined.Unwrap()[0].Error(), "InstallMatchedBundleWithRunningRecord phase=record") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "InstallMatchedBundleWithFailureOutcome phase=restored-record") ||
		!errors.Is(joined.Unwrap()[0], &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		!errors.Is(joined.Unwrap()[1], &derrors.DomainError{Code: stateslots.CodeRunningConfigUpsertFailed}) ||
		restoreWriteFailed.Outcome.RunningRecord.FailurePhase != "record" || restoreWriteFailed.Outcome.RunningRecord.Recorded != nil ||
		restoreWriteFailed.Outcome.FailureRecorded != nil || !restoreWriteFailed.Outcome.RunningRecord.SourceRetention.SourceRetained ||
		!writeCommit.Policy.Applied || !writeCommit.Enforcement.Complete || !writeCommit.Matched.Install.ConfigReplaced ||
		writeCommit.Matched.Install.RebuiltStatus.PID <= 0 || !reflect.DeepEqual(writeCommit.Enforcement.Recorded, policyCommit.Enforcement.Recorded) ||
		writeRecovery == nil || !writeRecovery.Restored || writeRecovery.FailurePhase != "" || writeRecovery.RevisionID != oldID ||
		!writeRecovery.Install.ConfigReplaced || writeRecovery.Install.RebuiltStatus.PID <= 0 || !writeRecovery.Enforcement.Complete ||
		!reflect.DeepEqual(writeRecovery.Enforcement.Recorded, restoredRecovery.Enforcement.Recorded) || len(writeRecovery.Enforcement.Actions) != 0 ||
		writeRecovery.Enforcement.CoreBootID == "" || writeRecovery.Enforcement.CoreBootID == writeCommit.Enforcement.CoreBootID ||
		!reflect.DeepEqual(writeRecovery.Plan, restoredRecovery.Plan) || runtime.stops != 9 || runtime.starts != 9 {
		t.Fatalf("restored writer failure lost recovery or original causes: err=%v", restoreWriteErr)
	}
	assertRecordStage(restoreWriteFailed, 5, 2, nextID, nextID, bundle.RuntimeStateApplied, false, joined.Unwrap()[0].Error())
	assertRecordStage(restoreWriteFailed, 7, 2, nextID, oldID, bundle.RuntimeStateRestored, false, joined.Unwrap()[1].Error())
	if err := db.QueryRow("SELECT total_changes()").Scan(&changesAfter); err != nil || changesAfter-changesBefore != 15 {
		t.Fatalf("restored writer failure committed writes=%d err=%v", changesAfter-changesBefore, err)
	}
	assertCommands("stop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\nstop\nshow\nstart\nshow\nshow\nshow\nshow\nshow\nshow\n")
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, beforeActive) || !bytes.Equal(got, writeRecovery.Install.EffectiveConfig) {
		t.Fatal("restored writer failure changed completed recovery config")
	}
	if got, err := running.Get(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatal("restored writer failure changed confirmed source row")
	}
	if source, err := ReadCurrentBundle(dbPath, running, configured); err != nil || source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatal("restored writer failure changed complete original recovery source")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 9 {
		t.Fatalf("restored writer failure changed running writes=%d err=%v", writes, err)
	}
	// Valid tests followed by two real Start failures give unavailable, while
	// the durable old row must remain available for selecting recovery source.
	var blockedAPI net.Listener
	runtime.afterStop = func() error {
		if blockedAPI != nil {
			return nil
		}
		var listenErr error
		blockedAPI, listenErr = net.Listen("tcp", apiAddress)
		return listenErr
	}
	defer func() {
		if blockedAPI != nil {
			blockedAPI.Close()
		}
	}()
	clearCommands()
	unavailable, unavailableErr := ApplyMatchedBundle(ctx, input)
	assertSummary(unavailable, unavailableErr, nextID, "", bundle.RuntimeStateUnavailable)
	assertCheckStage(unavailable, nextID, bundle.StatusSucceeded, true, 0, "")
	joined, ok = unavailableErr.(interface{ Unwrap() []error })
	recovery := unavailable.Outcome.Recovery
	install := unavailable.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install
	if !ok || len(joined.Unwrap()) != 2 || !strings.Contains(joined.Unwrap()[0].Error(), "phase=start") ||
		!strings.Contains(joined.Unwrap()[1].Error(), "phase=start") || recovery == nil || recovery.Restored ||
		recovery.RevisionID != oldID || recovery.FailurePhase != "install" || !recovery.Install.ConfigReplaced ||
		!install.ConfigReplaced || !install.Check.TestResult.Started || install.Check.TestResult.ExitCode != 0 ||
		!recovery.Install.Check.TestResult.Started || recovery.Install.Check.TestResult.ExitCode != 0 ||
		unavailable.Outcome.FailureRecorded != nil || unavailable.Outcome.RunningRecord.Recorded != nil ||
		install.RebuiltStatus.PID != 0 || recovery.Install.RebuiltStatus.PID != 0 ||
		runtime.stops != 11 || runtime.starts != 11 {
		t.Fatal("unavailable lost single recovery, causes or partial installation facts")
	}
	assertApplyStage(unavailable, bundle.StatusFailed, joined.Unwrap()[0].Error())
	assertRestoreStage(unavailable, oldID, false, "install", joined.Unwrap()[1].Error())
	assertCommands("stop\nshow\nstart\nshow\nstop\nshow\nstart\nshow\nshow\n")
	if status, err := xray.NewRuntimeStatusProvider().GetRuntimeStatus(ctx); err != nil || status.PID != 0 {
		t.Fatal("real service does not have zero PID")
	}
	if got, err := os.ReadFile(active); err != nil || !bytes.Equal(got, recovery.Install.EffectiveConfig) || !bytes.Equal(got, beforeActive) {
		t.Fatal("recovery partial effective-file fact lost")
	}
	if err := db.QueryRow("SELECT count FROM apply_result_writes").Scan(&writes); err != nil || writes != 9 {
		t.Fatalf("extra durable writes=%d err=%v", writes, err)
	}
	if _, err := os.Stat(currentBundlePath(dbPath, rejectedID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("rejected request retained a new source")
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
	if got, err := runningsvc.NewRunningConfigService(reopenedRunning).GetRunningConfig(); err != nil || !reflect.DeepEqual(got, &wantFailure) {
		t.Fatal("reopened service lost old durable source row")
	}
	if got, err := statepolicy.NewRepository(reopened).CurrentTrafficPolicy(ctx); err != nil || !reflect.DeepEqual(got, currentPolicy) {
		t.Fatal("reopened full current policy changed")
	}
	if got, err := counters.NewCounterRepo(reopened).Get(scope); err != nil || !reflect.DeepEqual(got, beforeCounter) {
		t.Fatal("reopened cycle/lifetime/raw counter changed")
	}
	if got, err := enforcement.NewEnforcementRepo(reopened).List(); err != nil || !reflect.DeepEqual(got, beforeReports) {
		t.Fatal("reopened original seven F05 reports changed")
	}
	if got, err := os.ReadFile(currentBundlePath(dbPath, oldID)); err != nil || !bytes.Equal(got, oldWire) {
		t.Fatal("original Bundle wire changed")
	}
	if source, err := ReadCurrentBundle(dbPath, reopenedRunning, configured); err != nil || source.RevisionID != oldID || !bytes.Equal(source.CompleteConfig, oldConfig) {
		t.Fatal("reopened recovery selection lost complete original identity source")
	}
}
