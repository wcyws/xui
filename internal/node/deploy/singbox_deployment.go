package deploy

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/xray"
)

type singBoxDeployment struct {
	nodeID, dbPath, apiAddress, loopback string
	db                                   *sql.DB
	policies                             *statepolicy.Repository
	eligibility                          *statepolicy.EligibilityStore
	counter                              *counters.CounterRepo
	running                              *stateslots.RunningConfigRepo
	reports                              *enforcement.EnforcementRepo
	forwarding                           *singBoxForwarding
	key                                  []byte
	current                              *singBoxApplied
}

type singBoxApplied struct {
	state   stateslots.RunningConfigState
	config  singBoxAccountingConfig
	runtime singbox.Runtime
	policy  trafficpolicy.TrafficPolicyDocument
	plan    quota.EnforcementPlan
}

func (s *SingBoxApplyService) configureRuntime(ctx context.Context, nodeID, dbPath string, db *sql.DB, listener net.Listener, store *statepolicy.EligibilityStore, policies *statepolicy.Repository) *singBoxDeployment {
	counter := counters.NewCounterRepo(db)
	d := &singBoxDeployment{
		nodeID: nodeID, dbPath: dbPath, apiAddress: s.singBoxAddress, loopback: listener.Addr().String(), db: db,
		policies: policies, eligibility: store, counter: counter,
		running: stateslots.NewRunningConfigRepo(db), reports: enforcement.NewEnforcementRepo(db),
		forwarding: newSingBoxForwarding(ctx, nodeID, counter), key: make([]byte, 32),
	}
	rand.Read(d.key)
	s.singBoxRuntime = d
	return d
}

func (d *singBoxDeployment) apply(ctx context.Context, received bundle.Bundle, path string) (MatchedBundleApplyResult, error) {
	m := received.Manifest()
	result := MatchedBundleApplyResult{
		Apply:   bundle.ApplyResult{NodeID: m.NodeID, RevisionID: m.RevisionID, CoreType: m.CoreType, Status: bundle.StatusFailed, RuntimeState: bundle.RuntimeStateUnknown},
		Outcome: MatchedBundleFailureOutcomeResult{RuntimeState: bundle.RuntimeStateUnknown},
	}
	fail := func(phase string, err error) (MatchedBundleApplyResult, error) {
		result.Outcome.RunningRecord.FailurePhase = phase
		return result, fmt.Errorf("sing-box Apply %s: %w", phase, err)
	}
	stage := func(name bundle.StageName, status bundle.Status, fields map[string]string) {
		fields["revision_id"] = m.RevisionID
		result.Apply.Stages = append(result.Apply.Stages, bundle.StageResult{Name: name, Status: status, Detail: fields})
	}
	if m.CoreType != singbox.Type || m.NodeID != d.nodeID || !coreversions.IsSingBoxDeploymentCandidateVersion(m.CoreVersion) {
		return fail("input", ErrBundleCoreUnsupported)
	}
	policy, err := trafficpolicy.DecodeSingBoxMatchedPolicy(received.TrafficPolicy())
	if err != nil {
		return fail("policy", err)
	}
	policy, err = d.eligibility.ResolveEligibility(ctx, policy)
	if err != nil {
		return fail("policy", err)
	}
	stage(bundle.StageValidate, bundle.StatusSucceeded, map[string]string{})
	before, err := singbox.Observe(ctx, d.apiAddress)
	if err != nil {
		return fail("binding", err)
	}
	oldBytes, err := os.ReadFile(singbox.ConfigPath)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(oldBytes)) != before.ConfigSHA256 {
		return fail("binding", errors.Join(err, errors.New("prior managed config has changed")))
	}
	oldState, err := d.running.Get()
	if err != nil {
		return fail("binding", err)
	}
	old := d.current
	if oldState != nil && oldState.RunningRevisionID != "" {
		if old == nil || oldState.RunningRevisionID != old.state.RunningRevisionID || before != old.runtime {
			return fail("binding", errors.New("prior running revision is not confirmed"))
		}
		result.Apply.RunningRevisionID, result.Outcome.RunningRevisionID = oldState.RunningRevisionID, oldState.RunningRevisionID
		result.Apply.RuntimeState, result.Outcome.RuntimeState = bundle.RuntimeStateUnchanged, bundle.RuntimeStateUnchanged
	}
	binary, digest, err := singbox.ReadInstalledCore(ctx, m.CoreVersion)
	if err != nil {
		return fail("core", err)
	}
	preview, _, _, err := d.prepare(ctx, received.CoreConfig(), policy)
	if err != nil {
		return fail("prepare", err)
	}
	checkFields := map[string]string{"binary_path": binary, "binary_sha256": digest, "core_version": m.CoreVersion}
	if err := checkSingBoxEffective(ctx, binary, preview.file, checkFields); err != nil {
		stage(bundle.StageCheckConfig, bundle.StatusFailed, checkFields)
		return fail("check", err)
	}
	afterCheck, err := singbox.Observe(ctx, d.apiAddress)
	if err != nil || afterCheck != before {
		return fail("binding", errors.Join(err, errors.New("sing-box active binding changed during candidate check")))
	}

	// Park the data plane before evaluating the latest A counter and local time.
	d.forwarding.stop()
	resume := func() {
		if old == nil {
			return
		}
		counter, readErr := d.nodeCounter()
		if readErr == nil {
			if resumeErr := d.forwarding.start(old.config, old.policy, counter.CycleUsage); resumeErr != nil {
				slog.Warn("SING_BOX_FORWARDING_RESUME", "cause", resumeErr)
			}
		}
	}
	count, err := d.nodeCounter()
	if err != nil {
		resume()
		return fail("prepare", err)
	}
	plan, err := quota.EvaluateAllPolicies(ctx, d.nodeID, matchedBundlePolicyReader{policy: policy}, d.counter, time.Now())
	if err != nil {
		resume()
		return fail("evaluate", err)
	}
	config := preview
	stage(bundle.StageCheckConfig, bundle.StatusSucceeded, checkFields)
	applyFields := map[string]string{"binary_path": binary, "binary_sha256": digest, "core_version": m.CoreVersion}
	state := stateslots.RunningConfigState{
		RequestedRevisionID: m.RevisionID, RunningRevisionID: m.RevisionID, CoreType: m.CoreType, CoreVersion: m.CoreVersion,
		BinaryPath: binary, ConfigPath: singbox.ConfigPath, RuntimeState: bundle.RuntimeStateApplied, Status: bundle.StatusSucceeded,
	}
	current := xray.ConfiguredCore{Binary: binary, ConfigPath: singbox.ConfigPath}

	recoverFrom := func(phase string, err error) (MatchedBundleApplyResult, error) {
		result.Apply.RuntimeState, result.Outcome.RuntimeState = bundle.RuntimeStateUnknown, bundle.RuntimeStateUnknown
		result.Apply.RunningRevisionID, result.Outcome.RunningRevisionID = "", ""
		d.forwarding.stop()
		recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
		defer cancel()
		previousBinary := singbox.BinaryPath("", before.Version)
		restored, restoreErr := d.replaceCore(recoveryCtx, previousBinary, before.Version, oldBytes, digestBytes(oldBytes))
		if restoreErr == nil && old != nil {
			counter, readErr := d.nodeCounter()
			if readErr == nil {
				old.plan, readErr = quota.EvaluateAllPolicies(recoveryCtx, d.nodeID, matchedBundlePolicyReader{policy: old.policy}, d.counter, time.Now())
				if readErr == nil {
					readErr = d.forwarding.start(old.config, old.policy, counter.CycleUsage)
				}
			}
			restoreErr = readErr
			if restoreErr == nil {
				old.runtime = restored
				old.state.RequestedRevisionID, old.state.RuntimeState, old.state.Status = m.RevisionID, bundle.RuntimeStateRestored, bundle.StatusFailed
				restoreErr = d.running.Upsert(old.state)
				result.Apply.RunningRevisionID = old.state.RunningRevisionID
				result.Outcome.RunningRevisionID = old.state.RunningRevisionID
				result.Outcome.Recovery = &ConfirmedConfigRecoveryResult{
					RevisionID: old.state.RunningRevisionID, CoreType: singbox.Type, CoreVersion: before.Version,
					Core:        xray.ConfiguredCore{Binary: previousBinary, ConfigPath: singbox.ConfigPath},
					Enforcement: d.report(old.state.RunningRevisionID, restored, old.plan, true), Restored: restoreErr == nil,
				}
			}
		}
		if restoreErr == nil {
			result.Apply.RuntimeState, result.Outcome.RuntimeState = bundle.RuntimeStateRestored, bundle.RuntimeStateRestored
			stage(bundle.StageRestore, bundle.StatusSucceeded, map[string]string{"running_revision_id": result.Apply.RunningRevisionID})
		} else {
			d.current = nil
			d.forwarding.stop()
			stage(bundle.StageRestore, bundle.StatusFailed, map[string]string{})
		}
		return fail(phase, errors.Join(err, restoreErr))
	}
	bound, err := d.replaceCore(ctx, binary, m.CoreVersion, config.file, digestBytes(config.file))
	if err != nil {
		stage(bundle.StageApplyConfig, bundle.StatusFailed, applyFields)
		return recoverFrom("install", err)
	}
	applyFields["config_replaced"], applyFields["rebuilt_pid"] = "true", strconv.Itoa(bound.PID)
	stage(bundle.StageApplyConfig, bundle.StatusSucceeded, applyFields)
	if err := RetainAppliedBundle(path, d.dbPath, state, current); err != nil {
		return recoverFrom("source", err)
	}
	report := d.report(m.RevisionID, bound, plan, true)
	f := d.forwarding
	f.mu.Lock()
	if err = f.listenerErr; err == nil {
		err = core.WithStateTx(d.db, func(tx *sql.Tx) error {
			if err := d.policies.ReplaceCurrentTrafficPolicyTx(ctx, tx, policy); err != nil {
				return err
			}
			for _, row := range report.Recorded {
				if err := d.reports.UpsertTx(tx, row); err != nil {
					return err
				}
			}
			return d.running.UpsertTx(tx, state)
		})
		if err == nil {
			f.activate(config, policy, count.CycleUsage)
		}
	}
	f.mu.Unlock()
	if err != nil {
		return recoverFrom("record", err)
	}
	d.current = &singBoxApplied{state: state, config: config, runtime: bound, policy: policy, plan: plan}
	stage(bundle.StageReconcileLimits, bundle.StatusSucceeded, map[string]string{"complete": "true", "core_boot_id": bound.BootID})
	stage(bundle.StageApplyPolicy, bundle.StatusSucceeded, map[string]string{"applied": "true"})
	stage(bundle.StageRecord, bundle.StatusSucceeded, map[string]string{"recorded": "true", "running_revision_id": m.RevisionID, "runtime_state": "applied"})
	result.Apply.Status, result.Apply.RuntimeState, result.Apply.RunningRevisionID = bundle.StatusSucceeded, bundle.RuntimeStateApplied, m.RevisionID
	result.Outcome.RuntimeState, result.Outcome.RunningRevisionID = bundle.RuntimeStateApplied, m.RevisionID
	result.Outcome.RunningRecord.Recorded = &state
	result.Outcome.RunningRecord.SourceRetention.PolicyCommit.Enforcement = report
	return result, nil
}

func digestBytes(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func (d *singBoxDeployment) nodeCounter() (counters.TrafficCounter, error) {
	return d.counter.Get(counters.TrafficScope{Type: "node", ID: d.nodeID})
}

func (d *singBoxDeployment) prepare(ctx context.Context, original []byte, policy trafficpolicy.TrafficPolicyDocument) (singBoxAccountingConfig, quota.EnforcementPlan, counters.TrafficCounter, error) {
	count, err := d.nodeCounter()
	if err != nil {
		return singBoxAccountingConfig{}, quota.EnforcementPlan{}, count, err
	}
	plan, err := quota.EvaluateAllPolicies(ctx, d.nodeID, matchedBundlePolicyReader{policy: policy}, d.counter, time.Now())
	if err != nil {
		return singBoxAccountingConfig{}, plan, count, err
	}
	// The relay holds current A/B/expiry. The native file retains all frozen
	// credentials, so changes to A/B do not require a Core restart.
	static := plan
	static.Node, static.Inbounds = quota.Decision{Allowed: true}, append([]quota.InboundPlan{}, plan.Inbounds...)
	for i := range static.Inbounds {
		in := &static.Inbounds[i]
		in.Decision = static.Node
		in.Members = append([]quota.MemberPlan{}, in.Members...)
		for j := range in.Members {
			in.Members[j].Decision = static.Node
		}
	}
	filtered, err := prepareSingBoxEffectiveConfig(original, d.apiAddress, policy, static)
	if err != nil {
		return singBoxAccountingConfig{}, plan, count, err
	}
	prepared, err := prepareSingBoxAccountingConfig(filtered, d.loopback, d.key, policy, static)
	return prepared, plan, count, err
}

func checkSingBoxEffective(ctx context.Context, binary string, config []byte, detail map[string]string) error {
	path, err := stageSingBoxEffective(config)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	started, status, err := singbox.CheckConfigProcess(ctx, binary, path)
	detail["started"] = strconv.FormatBool(started)
	if started {
		detail["exit_code"] = strconv.Itoa(status)
	}
	detail["candidate_config_sha256"] = digestBytes(config)
	return err
}

func stageSingBoxEffective(config []byte) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(singbox.ConfigPath), ".xui-effective-*.json")
	if err != nil {
		return "", err
	}
	_, writeErr := file.Write(config)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		_ = os.Remove(file.Name())
		return "", err
	}
	return file.Name(), nil
}

func (d *singBoxDeployment) replaceCore(ctx context.Context, binary, version string, file []byte, expected string) (singbox.Runtime, error) {
	path, err := stageSingBoxEffective(file)
	if err != nil {
		return singbox.Runtime{}, err
	}
	defer os.Remove(path)
	if err := exec.CommandContext(ctx, "systemctl", "stop", singbox.Unit).Run(); err != nil {
		return singbox.Runtime{}, err
	}
	if err := os.Rename(path, singbox.ConfigPath); err != nil {
		return singbox.Runtime{}, err
	}
	if err := install.NewUnitInstaller().BindSingBoxService(binary, singbox.ConfigPath); err != nil {
		return singbox.Runtime{}, err
	}
	if err := exec.CommandContext(ctx, "systemctl", "start", singbox.Unit).Run(); err != nil {
		return singbox.Runtime{}, err
	}
	deadline, stop := context.WithTimeout(ctx, 5*time.Second)
	defer stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		actual, err := singbox.Observe(deadline, d.apiAddress)
		if err == nil {
			if actual.Version != version || actual.ConfigSHA256 != expected {
				return singbox.Runtime{}, errors.New("sing-box runtime does not match installed candidate")
			}
			return actual, nil
		}
		select {
		case <-deadline.Done():
			return singbox.Runtime{}, errors.Join(deadline.Err(), err)
		case <-ticker.C:
		}
	}
}

func (d *singBoxDeployment) report(revision string, actual singbox.Runtime, plan quota.EnforcementPlan, rebuilt bool) quota.ApplyReport {
	manager := quota.ApplyReport{NodeID: d.nodeID, RevisionID: revision,
		Core:       xray.ConfiguredCore{Binary: singbox.BinaryPath("", actual.Version), ConfigPath: singbox.ConfigPath},
		APIAddress: d.apiAddress, CoreBootID: actual.BootID, CoreRebuilt: rebuilt, ConfigReplaced: rebuilt,
		Complete: true, Actions: []quota.ApplyAction{}, Recorded: []enforcement.EnforcementState{}}
	add := func(kind, id string, decision quota.Decision) {
		manager.Recorded = append(manager.Recorded, enforcement.EnforcementState{Scope: counters.TrafficScope{Type: kind, ID: id}, Allowed: decision.Allowed, Reason: decision.Reason})
	}
	add("node", plan.NodeID, plan.Node)
	for _, inbound := range plan.Inbounds {
		add("inbound", inbound.InboundID, inbound.Decision)
		for _, member := range inbound.Members {
			add("client", member.ClientID, member.Decision)
		}
	}
	return manager
}

func (d *singBoxDeployment) recoverAtStartup(ctx context.Context) error {
	state, err := d.running.Get()
	if err != nil || state == nil || state.RunningRevisionID == "" || state.CoreType != singbox.Type {
		return err
	}
	current, err := ReadCurrentBundle(d.dbPath, d.running, xray.ConfiguredCore{Binary: state.BinaryPath, ConfigPath: state.ConfigPath})
	if err != nil || current.NodeID != d.nodeID {
		return errors.Join(err, errors.New("sing-box restart has no matching retained source"))
	}
	policy, err := d.eligibility.CurrentTrafficPolicy(ctx)
	if err != nil {
		return err
	}
	config, plan, count, err := d.prepare(ctx, current.CompleteConfig, policy)
	if err != nil {
		return err
	}
	binary, _, err := singbox.ReadInstalledCore(ctx, state.CoreVersion)
	if err != nil || binary != state.BinaryPath {
		return errors.Join(err, errors.New("sing-box restart binary binding mismatch"))
	}
	if err := checkSingBoxEffective(ctx, binary, config.file, make(map[string]string)); err != nil {
		return err
	}
	actual, err := d.replaceCore(ctx, binary, state.CoreVersion, config.file, digestBytes(config.file))
	if err != nil {
		return err
	}
	if err := d.forwarding.start(config, policy, count.CycleUsage); err != nil {
		return err
	}
	d.current = &singBoxApplied{state: *state, config: config, runtime: actual, policy: policy, plan: plan}
	return nil
}

func (d *singBoxDeployment) reconcile(ctx context.Context) (quota.ApplyReport, error) {
	if d.current == nil {
		return quota.ApplyReport{}, derrors.Unavailable("sing-box has no applied traffic source", "sing-box limits")
	}
	policy, err := d.eligibility.CurrentTrafficPolicy(ctx)
	if err != nil {
		d.forwarding.stop()
		return quota.ApplyReport{}, err
	}
	actual, err := singbox.Observe(ctx, d.apiAddress)
	if err != nil || actual.BootID != d.current.runtime.BootID || actual.ConfigSHA256 != d.current.runtime.ConfigSHA256 {
		d.forwarding.stop()
		return quota.ApplyReport{}, errors.Join(err, errors.New("sing-box application generation changed"))
	}
	d.forwarding.mu.Lock()
	defer d.forwarding.mu.Unlock()
	return d.reconcileMeter(ctx, policy, actual)
}

func (d *singBoxDeployment) reconcileMeter(ctx context.Context, policy trafficpolicy.TrafficPolicyDocument, actual singbox.Runtime) (quota.ApplyReport, error) {
	count, err := d.nodeCounter()
	if err != nil {
		return quota.ApplyReport{}, err
	}
	plan, err := quota.EvaluateAllPolicies(ctx, d.nodeID, matchedBundlePolicyReader{policy: policy}, d.counter, time.Now())
	if err != nil {
		return quota.ApplyReport{}, err
	}
	if !d.forwarding.accepting || d.forwarding.failed != nil || d.forwarding.listenerErr != nil {
		return quota.ApplyReport{}, errors.New("sing-box forwarding is unavailable")
	}
	d.forwarding.setPolicy(policy, count.CycleUsage)
	d.current.policy, d.current.plan = policy, plan
	report := d.report(d.current.state.RunningRevisionID, actual, plan, false)
	if err := core.WithStateTx(d.db, func(tx *sql.Tx) error {
		for _, row := range report.Recorded {
			if err := d.reports.UpsertTx(tx, row); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		report.Complete = false
		return report, err
	}
	return report, nil
}
