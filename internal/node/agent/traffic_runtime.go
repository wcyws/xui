//go:build linux

package agent

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/wcyws/xui/internal/contracts/bundle"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/deploy/xrayconfig"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/counters"
	statepolicy "github.com/wcyws/xui/internal/node/state/trafficpolicy"
	"github.com/wcyws/xui/internal/node/traffic"
	"github.com/wcyws/xui/internal/node/xray"
)

type trafficApplyCall struct {
	ctx    context.Context
	path   string
	result chan trafficApplyResult
}

type trafficApplyResult struct {
	result deploy.MatchedBundleApplyResult
	err    error
}

// trafficRuntime is the single caller of all production configuration/limit
// mutations in this Agent. Only run's local window holds a successful receipt;
// independent Apply requests cannot retrieve or inherit it.
type trafficRuntime struct {
	stateCalls           chan stateCall
	stateFrozen          bool
	certificateCalls     chan certificateCall
	certificateInstaller *cert.CertificateInstaller
	db                   *sql.DB
	nodeCycleCalls       chan nodeCycleCall
	nodeID               string
	cfg                  AgentConfig
	input                deploy.MatchedBundleFailureOutcomeInput
	runtime              *xray.RuntimeStatusProvider
	apply                *deploy.ApplyService
	counter              *counters.CounterRepo
	calls                chan trafficApplyCall
	eligibility          *statepolicy.EligibilityStore
	eligibilityCalls     chan eligibilityCall
	nodeQuotaCalls       chan nodeQuotaCall
	nodeResetCalls       chan nodeResetCall
	onlineCalls          chan onlineCall
	onlineGeneration     *onlineGeneration
	confirmationCalls    chan confirmationCall
	done                 chan struct{}
}

var errTrafficWindowInvalid = errors.New("continuous runtime window invalid")

type trafficWindow struct {
	confirmable bool // successful complete Apply lineage, revoked on runtime errors
	source      deploy.CurrentBundleConfig
	receipt     quota.ApplyReport
	plan        quota.EnforcementPlan
	file        []byte
}

type trafficCycleResult struct {
	Collection  traffic.TrafficCollectReport
	Enforcement quota.ApplyReport
	Recovery    *deploy.ConfirmedConfigRecoveryResult
	Phase       string
	err         error
}

func newTrafficRuntime(nodeID string, cfg AgentConfig, input deploy.MatchedBundleFailureOutcomeInput, runtime *xray.RuntimeStatusProvider, counter *counters.CounterRepo) *trafficRuntime {
	return &trafficRuntime{stateCalls: make(chan stateCall), certificateCalls: make(chan certificateCall), nodeID: nodeID, cfg: cfg, input: input, runtime: runtime,
		apply: deploy.NewApplyService(input, runtime), counter: counter, calls: make(chan trafficApplyCall), done: make(chan struct{}), eligibilityCalls: make(chan eligibilityCall), nodeQuotaCalls: make(chan nodeQuotaCall), onlineCalls: make(chan onlineCall), confirmationCalls: make(chan confirmationCall), nodeResetCalls: make(chan nodeResetCall), nodeCycleCalls: make(chan nodeCycleCall)}
}

func (o *trafficRuntime) Apply(ctx context.Context, path string) (deploy.MatchedBundleApplyResult, error) {
	if err := ctx.Err(); err != nil {
		return stoppedTrafficApply(err)
	}
	call := trafficApplyCall{ctx: ctx, path: path, result: make(chan trafficApplyResult, 1)}
	select {
	case o.calls <- call:
	case <-ctx.Done():
		return stoppedTrafficApply(ctx.Err())
	case <-o.done:
		return stoppedTrafficApply(context.Canceled)
	}
	// An accepted call finishes before its handler drains, even on cancellation.
	result := <-call.result
	return result.result, result.err
}

func stoppedTrafficApply(cause error) (deploy.MatchedBundleApplyResult, error) {
	return deploy.MatchedBundleApplyResult{
		Apply: bundle.ApplyResult{Status: bundle.StatusFailed, RuntimeState: bundle.RuntimeStateUnknown},
		Outcome: deploy.MatchedBundleFailureOutcomeResult{RuntimeState: bundle.RuntimeStateUnknown,
			RunningRecord: deploy.MatchedBundleRunningRecordResult{FailurePhase: "read"}},
	}, fmt.Errorf("Agent runtime stopped: %w", cause)
}

func (o *trafficRuntime) run(ctx context.Context) {
	defer close(o.done)
	var ticks <-chan time.Time
	// Direct old Go callers omitted interval; the canonical reader supplies a
	// positive value. Keep their snapshot/Apply without a runtime default.
	if o.cfg.TrafficInterval > 0 {
		ticker := time.NewTicker(o.cfg.TrafficInterval)
		defer ticker.Stop()
		ticks = ticker.C
	}
	var window *trafficWindow
	blocked := false
	lastUnavailable := ""
	if o.db != nil && o.cfg.TrafficInterval > 0 {
		result := o.scheduledTick(ctx, &window, &blocked)
		o.recordStateRestoreStartup(result)
		if result.err != nil && window != nil {
			window.confirmable = false
		}
		if result.err != nil {
			slog.Warn("NODE_TRAFFIC_CYCLE", "phase", result.Phase, "error", result.err)
		}
	}
	for {
		// Existing mutation results may advance the installed generation/file.
		// Keep this evidence independent of confirmation and quota success.
		if window != nil && window.receipt.CoreBootID != "" {
			o.onlineGeneration = &onlineGeneration{source: window.source, boot: window.receipt.CoreBootID, file: append([]byte(nil), window.file...)}
		}
		if ctx.Err() != nil {
			return
		}
		if o.stateFrozen {
			<-ctx.Done()
			return
		}
		select {
		case call := <-o.stateCalls:
			value, err := o.receiveState(call.ctx, call, &window, &blocked)
			call.result <- stateCallResult{pack: value, err: err}
		case <-ctx.Done():
			return
		case call := <-o.calls:
			if ctx.Err() != nil {
				result, err := stoppedTrafficApply(ctx.Err())
				call.result <- trafficApplyResult{result: result, err: err}
				return
			}
			window = nil
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			result, err := o.apply.Apply(callCtx, call.path)
			// Capture the real installation even if a later quota/report stage failed.
			if source, _, pairErr := o.pairedSource(ctx); pairErr == nil {
				o.rememberOnlineInstall(ctx, source, result.Outcome.RunningRecord.SourceRetention.PolicyCommit.Matched.Install)
				if r := result.Outcome.Recovery; r != nil {
					o.rememberOnlineInstall(ctx, source, r.Install)
				}
			}
			stop()
			cancel()
			if err == nil {
				blocked = false
			} else if result.Outcome.Recovery != nil {
				blocked = !result.Outcome.Recovery.Restored
			}
			if err == nil {
				source, _, pairErr := o.pairedSource(ctx)
				if pairErr == nil {
					success := result.Outcome.RunningRecord.SourceRetention.PolicyCommit
					installed := success.Matched.Install
					window = &trafficWindow{confirmable: true, source: source, receipt: success.Enforcement,
						plan: success.Matched.Plan, file: installed.EffectiveConfig}
				} else {
					slog.Warn("NODE_TRAFFIC_UNAVAILABLE", "error", pairErr)
				}
			}
			lastUnavailable = ""
			call.result <- trafficApplyResult{result: result, err: err}
		case call := <-o.certificateCalls:
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			value, err := o.installCertificate(callCtx, call.input, &window, &blocked)
			stop()
			cancel()
			call.result <- certificateCommit{value: value, err: err}
		case call := <-o.eligibilityCalls:
			if ctx.Err() != nil {
				call.result <- eligibilityCallResult{result: eligibilityUnavailable(call.request), err: ctx.Err()}
				return
			}
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			result, err := o.receiveEligibility(callCtx, call.request, &window, &blocked)
			if err != nil && result.Saved && window != nil {
				window.confirmable = false
			}
			stop()
			cancel()
			call.result <- eligibilityCallResult{result: result, err: err}
		case call := <-o.nodeQuotaCalls:
			if ctx.Err() != nil {
				call.result <- nodeQuotaCallResult{result: nodeQuotaUnavailable(call.request), err: ctx.Err()}
				return
			}
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			result, err := o.receiveNodeQuota(callCtx, call.request, &window, &blocked)
			if err != nil && result.Saved && window != nil {
				window.confirmable = false
			}
			stop()
			cancel()
			call.result <- nodeQuotaCallResult{result: result, err: err}
		case call := <-o.nodeResetCalls:
			if ctx.Err() != nil {
				call.result <- nodeResetCallResult{result: nodeResetNotStarted(call.request, "owner"), err: ctx.Err()}
				return
			}
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			result, err := o.receiveNodeReset(callCtx, call.request, &window, &blocked)
			if err != nil && result.ResetCommitted != nil && *result.ResetCommitted && window != nil {
				window.confirmable = false
			}
			stop()
			cancel()
			call.result <- nodeResetCallResult{result: result, err: err}
		case call := <-o.onlineCalls:
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			value, err := o.observeOnline(callCtx)
			stop()
			cancel()
			call.result <- onlineResult{value: value, err: err}
		case call := <-o.confirmationCalls:
			if ctx.Err() != nil {
				call.result <- confirmationResult{value: o.confirmationUnknown("no_live_window"), err: confirmationError("owner_stopped", ctx.Err())}
				return
			}
			callCtx, cancel := context.WithCancel(ctx)
			stop := context.AfterFunc(call.ctx, cancel)
			if call.ctx.Err() != nil {
				cancel()
			}
			value, err := o.observeRuntime(callCtx, window)
			stop()
			cancel()
			call.result <- confirmationResult{value: value, err: err}
		case call := <-o.nodeCycleCalls:
			value, err := o.eligibility.NodeACycleObservation(call.ctx, o.nodeID, time.Now())
			call.result <- nodeCycleReadResult{value: value, err: err}
		case <-ticks:
			if ctx.Err() != nil {
				return
			}
			result := o.scheduledTick(ctx, &window, &blocked)
			if result.err != nil && window != nil {
				window.confirmable = false
			}
			if result.Phase == "unavailable" && result.err != nil {
				if result.err.Error() != lastUnavailable {
					slog.Warn("NODE_TRAFFIC_UNAVAILABLE", "error", result.err)
					lastUnavailable = result.err.Error()
				}
				continue
			}
			lastUnavailable = ""
			attrs := []any{"phase", result.Phase, "collection", result.Collection, "enforcement", result.Enforcement}
			if result.Recovery != nil {
				attrs = append(attrs, "recovery_restored", result.Recovery.Restored, "recovery_phase", result.Recovery.FailurePhase,
					"recovery_enforcement", result.Recovery.Enforcement, "rebuilt_pid", result.Recovery.Install.RebuiltStatus.PID)
			}
			if result.err != nil {
				attrs = append(attrs, "error", result.err)
				slog.Error("NODE_TRAFFIC_CYCLE", attrs...)
			} else {
				slog.Info("NODE_TRAFFIC_CYCLE", attrs...)
			}
		}
	}
}

// cyclePolicy is the actual single read paired for this iteration. Collection,
// evaluation and recovery consume those same persisted restrictions and maps.
type cyclePolicy struct {
	trafficpolicy.TrafficPolicyDocument
}

func (p cyclePolicy) CurrentTrafficPolicy(context.Context) (trafficpolicy.TrafficPolicyDocument, error) {
	return p.TrafficPolicyDocument, nil
}
func (p cyclePolicy) CurrentTrafficCollectionPolicy(context.Context) (trafficpolicy.TrafficCollectionPolicy, error) {
	return p.TrafficPolicyDocument, nil
}

func (o *trafficRuntime) pairedSource(ctx context.Context) (deploy.CurrentBundleConfig, cyclePolicy, error) {
	if o.cfg.Core.Type != CoreTypeXray {
		return deploy.CurrentBundleConfig{}, cyclePolicy{}, errors.New("traffic runtime requires configured Xray")
	}
	configured, err := o.runtime.GetLoadedCore(ctx)
	if err != nil {
		return deploy.CurrentBundleConfig{}, cyclePolicy{}, err
	}
	policy, err := o.input.CurrentPolicy.CurrentTrafficPolicy(ctx)
	if err != nil {
		return deploy.CurrentBundleConfig{}, cyclePolicy{}, err
	}
	source, err := deploy.ReadTrafficRuntimeBundle(o.cfg.StateDBPath, o.input.RunningRecord.Running, configured, o.nodeID, policy, o.cfg.Core.APIAddress)
	return source, cyclePolicy{policy}, err
}

func (o *trafficRuntime) rebuild(ctx context.Context, source deploy.CurrentBundleConfig, policy cyclePolicy) (deploy.ConfirmedConfigRecoveryResult, error) {
	enforce := o.input.RunningRecord.SourceRetention.PolicyCommit.Enforcement
	result, err := deploy.RestoreConfirmedConfig(ctx, deploy.ConfirmedConfigRecoveryInput{
		StateDBPath: o.cfg.StateDBPath, Running: o.input.RunningRecord.Running, Core: source.Core, NodeID: o.nodeID,
		PolicyReader: policy, Counter: enforce.Install.Counter, Now: time.Now(), Runtime: o.runtime,
		EnforcementRuntime: o.runtime, Reports: enforce.Reports, APIAddress: o.cfg.Core.APIAddress,
	})
	o.rememberOnlineInstall(ctx, source, result.Install)
	return result, err
}

func recoveryWindow(source deploy.CurrentBundleConfig, recovery deploy.ConfirmedConfigRecoveryResult) *trafficWindow {
	return &trafficWindow{source: source, receipt: recovery.Enforcement, plan: recovery.Plan, file: recovery.Install.EffectiveConfig}
}

func (o *trafficRuntime) checkWindow(ctx context.Context, w *trafficWindow, source deploy.CurrentBundleConfig) error {
	if !w.receipt.Complete || w.receipt.NodeID != o.nodeID || w.receipt.RevisionID != source.RevisionID ||
		w.receipt.Core != source.Core || w.receipt.APIAddress != o.cfg.Core.APIAddress ||
		w.source.Core != source.Core || w.source.RevisionID != source.RevisionID ||
		!bytes.Equal(w.source.CompleteConfig, source.CompleteConfig) || !bytes.Equal(w.source.TrafficPolicyJSON, source.TrafficPolicyJSON) {
		return fmt.Errorf("continuous runtime source changed: %w", errTrafficWindowInvalid)
	}
	if _, err := (windowBoot{o.runtime, w.receipt.CoreBootID}).GetXrayBootID(ctx); err != nil {
		return err
	}
	active, err := os.ReadFile(source.Core.ConfigPath)
	if err != nil {
		return err
	}
	if !bytes.Equal(active, w.file) {
		return fmt.Errorf("continuous runtime active file changed: %w", errTrafficWindowInvalid)
	}
	if w.plan.Node.Allowed {
		users := xray.NewUserProvider(o.cfg.Core.APIAddress)
		for _, inbound := range w.plan.Inbounds {
			actual, err := users.GetInboundUserEmails(ctx, inbound.XrayTag)
			if err != nil {
				return err
			}
			expected := map[string]bool{}
			for _, member := range inbound.Members {
				if member.Decision.Allowed {
					expected[member.XrayUserStatIdentity] = true
				}
			}
			if len(actual) != len(expected) {
				return fmt.Errorf("continuous runtime user set changed: %w", errTrafficWindowInvalid)
			}
			for _, email := range actual {
				if !expected[email] {
					return fmt.Errorf("continuous runtime user set changed: %w", errTrafficWindowInvalid)
				}
				delete(expected, email)
			}
		}
	}
	return nil
}

type windowBoot struct {
	runtime  *xray.RuntimeStatusProvider
	expected string
}

func (b windowBoot) GetXrayBootID(ctx context.Context) (string, error) {
	boot, err := b.runtime.GetXrayBootID(ctx)
	if err != nil {
		return "", err
	}
	if boot != b.expected {
		return "", fmt.Errorf("continuous runtime Core boot changed: %w", errTrafficWindowInvalid)
	}
	return boot, nil
}

func (o *trafficRuntime) cycle(ctx context.Context, window **trafficWindow, blocked *bool) trafficCycleResult {
	return o.reconcile(ctx, window, blocked, true)
}

func (o *trafficRuntime) reconcile(ctx context.Context, window **trafficWindow, blocked *bool, collect bool) trafficCycleResult {
	result := trafficCycleResult{Phase: "unavailable"}
	source, policy, err := o.pairedSource(ctx)
	if err != nil {
		*window = nil
		result.err = err
		return result
	}
	if *window != nil && o.checkWindow(ctx, *window, source) != nil {
		*window = nil
	}
	if *window == nil {
		recovery, err := o.rebuild(ctx, source, policy)
		result.Recovery = &recovery
		if err != nil {
			*blocked = true
			result.Phase = "recovery"
			result.err = err
			return result
		}
		*window = recoveryWindow(source, recovery)
	}
	w := *window
	enforce := o.input.RunningRecord.SourceRetention.PolicyCommit.Enforcement
	collector := traffic.NewTrafficCollector(o.nodeID, policy, windowBoot{o.runtime, w.receipt.CoreBootID},
		xray.NewStatsProvider(o.cfg.Core.APIAddress), o.counter, traffic.NewCounterService(o.counter))
	if collect {
		result.Collection, err = collector.CollectTrafficOnce(ctx)
	}
	// A partial collection preserves its committed rows and cause. We may still
	// evaluate those rows and local time while this generation remains paired.
	collectionErr := err
	if err := o.checkWindow(ctx, w, source); err != nil {
		*window = nil
		result.Phase = "pairing"
		result.err = errors.Join(collectionErr, err)
		return result
	}
	plan, err := quota.EvaluateAllPolicies(ctx, o.nodeID, policy, enforce.Install.Counter, time.Now())
	if err != nil {
		result.Phase = "evaluate"
		result.err = errors.Join(collectionErr, err)
		return result
	}
	effective, err := xrayconfig.PrepareEffectiveConfig(source.CompleteConfig, plan)
	if err != nil {
		*window = nil
		result.err = errors.Join(collectionErr, err)
		return result
	}
	// Restoring removed handlers must install the current filtered candidate;
	// a stale file is never restarted just because Node A became allowed.
	if !w.plan.Node.Allowed && plan.Node.Allowed && !bytes.Equal(w.file, effective) {
		*window = nil
		recovery, err := o.rebuild(ctx, source, policy)
		result.Recovery = &recovery
		result.Phase = "recovery"
		result.err = errors.Join(collectionErr, err)
		if err != nil {
			*blocked = true
		} else {
			*window = recoveryWindow(source, recovery)
			(*window).confirmable = w.confirmable && collectionErr == nil
			result.Enforcement = recovery.Enforcement
		}
		return result
	}
	result.Enforcement, err = quota.ApplyEnforcementPlan(ctx, o.runtime, enforce.Reports, quota.ApplyEnforcementRequest{
		Plan: plan, RevisionID: source.RevisionID, CoreType: source.CoreType, Core: source.Core,
		CompleteConfig: source.CompleteConfig, EffectiveConfig: effective, APIAddress: o.cfg.Core.APIAddress, Previous: &w.receipt,
	})
	result.Phase = "complete"
	result.err = collectionErr
	if err == nil {
		w.receipt, w.plan = result.Enforcement, plan
		if result.Enforcement.ConfigReplaced {
			w.file = effective
		}
		if collectionErr != nil {
			result.Phase = "collection"
		}
		return result
	}
	*window = nil
	result.Phase = "enforcement"
	result.err = errors.Join(collectionErr, err)
	// One attempt with freshly paired current restrictions. Failure latches this
	// unknown window until a new independent Push; ticks cannot restart it.
	source, policy, pairErr := o.pairedSource(ctx)
	if pairErr != nil {
		*blocked = true
		result.err = errors.Join(result.err, pairErr)
		return result
	}
	recovery, recoveryErr := o.rebuild(ctx, source, policy)
	result.Recovery = &recovery
	result.err = errors.Join(result.err, recoveryErr)
	if recoveryErr != nil {
		*blocked = true
	} else {
		*window = recoveryWindow(source, recovery)
	}
	return result
}

type eligibilityCall struct {
	ctx     context.Context
	request trafficpolicy.EligibilityRequest
	result  chan eligibilityCallResult
}
type eligibilityCallResult struct {
	result deploy.EligibilityApplyResult
	err    error
}

func eligibilityUnavailable(r trafficpolicy.EligibilityRequest) deploy.EligibilityApplyResult {
	return deploy.EligibilityApplyResult{Request: r, Applicability: "unknown", Execution: "unavailable", FailurePhase: "owner"}
}
func (o *trafficRuntime) ApplyEligibility(ctx context.Context, r trafficpolicy.EligibilityRequest) (deploy.EligibilityApplyResult, error) {
	if err := ctx.Err(); err != nil {
		return eligibilityUnavailable(r), err
	}
	call := eligibilityCall{ctx: ctx, request: r, result: make(chan eligibilityCallResult, 1)}
	select {
	case o.eligibilityCalls <- call:
	case <-ctx.Done():
		return eligibilityUnavailable(r), ctx.Err()
	case <-o.done:
		return eligibilityUnavailable(r), context.Canceled
	}
	result := <-call.result
	return result.result, result.err
}
func (o *trafficRuntime) receiveEligibility(ctx context.Context, r trafficpolicy.EligibilityRequest, window **trafficWindow, blocked *bool) (deploy.EligibilityApplyResult, error) {
	result := eligibilityUnavailable(r)
	saved, err := deploy.ApplyClientEligibility(ctx, r, o.eligibility)
	if err != nil {
		result.Execution = "error"
		result.FailurePhase = "save"
		return result, err
	}
	result.Saved = saved.Saved
	if *blocked {
		return result, errors.New("traffic owner blocked until successful independent Push")
	}
	source, policy, err := o.pairedSource(ctx)
	if err != nil {
		result.FailurePhase = "source"
		return result, err
	}
	result.CoreType = source.CoreType
	present := false
	for _, e := range policy.ClientEligibilities {
		if e.ClientID == r.ClientID {
			present = true
			break
		}
	}
	if *window != nil && o.checkWindow(ctx, *window, source) != nil {
		*window = nil
	}
	if *window == nil {
		recovery, recoveryErr := o.rebuild(ctx, source, policy)
		result.Recovery = &recovery
		if recoveryErr != nil {
			*blocked = true
			result.FailurePhase = "recovery"
			if recovery.Enforcement.RevisionID != "" {
				if present {
					result.Applicability = "applicable"
				}
				result.Execution = "error"
				if eligibilityPartial(recovery.Enforcement) {
					result.Execution = "partial"
				}
			}
			return result, recoveryErr
		}
		*window = recoveryWindow(source, recovery)
	}
	if !present {
		result.Applicability = "not_applicable"
		result.Execution = "not_applicable"
		result.FailurePhase = ""
		return result, nil
	}
	reconciled := o.reconcile(ctx, window, blocked, false)
	if reconciled.Recovery != nil {
		result.Recovery = reconciled.Recovery
	}
	if reconciled.Enforcement.RevisionID != "" {
		result.Enforcement = &reconciled.Enforcement
	}
	result.FailurePhase = reconciled.Phase
	if reconciled.err != nil {
		if result.Enforcement != nil {
			result.Applicability = "applicable"
			result.Execution = "error"
			if eligibilityPartial(*result.Enforcement) {
				result.Execution = "partial"
			}
		}
		return result, reconciled.err
	}
	if result.Enforcement == nil || !result.Enforcement.Complete {
		return result, errors.New("eligibility has no complete enforcement receipt")
	}
	result.Applicability = "applicable"
	result.Execution = "complete"
	result.FailurePhase = ""
	return result, nil
}

func eligibilityPartial(r quota.ApplyReport) bool {
	return len(r.Actions) > 0 || len(r.Recorded) > 0 || r.ConfigReplaced || r.CoreRebuilt
}

type nodeQuotaCall struct {
	ctx     context.Context
	request trafficpolicy.NodeQuotaRequest
	result  chan nodeQuotaCallResult
}
type nodeQuotaCallResult struct {
	result deploy.NodeQuotaApplyResult
	err    error
}

func nodeQuotaUnavailable(r trafficpolicy.NodeQuotaRequest) deploy.NodeQuotaApplyResult {
	return deploy.NodeQuotaApplyResult{Request: r, Applicability: "unknown", Execution: "unavailable", FailurePhase: "owner"}
}
func (o *trafficRuntime) ApplyNodeQuota(ctx context.Context, r trafficpolicy.NodeQuotaRequest) (deploy.NodeQuotaApplyResult, error) {
	if err := ctx.Err(); err != nil {
		return nodeQuotaUnavailable(r), err
	}
	call := nodeQuotaCall{ctx: ctx, request: r, result: make(chan nodeQuotaCallResult, 1)}
	select {
	case o.nodeQuotaCalls <- call:
	case <-ctx.Done():
		return nodeQuotaUnavailable(r), ctx.Err()
	case <-o.done:
		return nodeQuotaUnavailable(r), context.Canceled
	}
	result := <-call.result
	return result.result, result.err
}
func (o *trafficRuntime) receiveNodeQuota(ctx context.Context, r trafficpolicy.NodeQuotaRequest, window **trafficWindow, blocked *bool) (deploy.NodeQuotaApplyResult, error) {
	result := nodeQuotaUnavailable(r)
	saved, err := deploy.ApplyNodeQuota(ctx, r, o.eligibility)
	if err != nil {
		result.Execution = "error"
		result.FailurePhase = "save"
		return result, err
	}
	result.Saved = saved
	if *blocked {
		return result, errors.New("traffic owner blocked until successful independent Push")
	}
	source, policy, err := o.pairedSource(ctx)
	if err != nil {
		result.FailurePhase = "source"
		return result, err
	}
	result.CoreType = source.CoreType
	if *window != nil && o.checkWindow(ctx, *window, source) != nil {
		*window = nil
	}
	if *window == nil {
		recovery, recoveryErr := o.rebuild(ctx, source, policy)
		result.Recovery = &recovery
		if recoveryErr != nil {
			*blocked = true
			result.FailurePhase = "recovery"
			if recovery.Enforcement.RevisionID != "" {
				result.Applicability = "applicable"
				result.Execution = "error"
				if eligibilityPartial(recovery.Enforcement) {
					result.Execution = "partial"
				}
			}
			return result, recoveryErr
		}
		*window = recoveryWindow(source, recovery)
	}
	reconciled := o.reconcile(ctx, window, blocked, false)
	if reconciled.Recovery != nil {
		result.Recovery = reconciled.Recovery
	}
	if reconciled.Enforcement.RevisionID != "" {
		result.Enforcement = &reconciled.Enforcement
	}
	result.FailurePhase = reconciled.Phase
	if reconciled.err != nil {
		if result.Enforcement != nil {
			result.Applicability = "applicable"
			result.Execution = "error"
			if eligibilityPartial(*result.Enforcement) {
				result.Execution = "partial"
			}
		}
		return result, reconciled.err
	}
	if result.Enforcement == nil || !result.Enforcement.Complete {
		return result, errors.New("Node quota has no complete enforcement receipt")
	}
	result.Applicability = "applicable"
	result.Execution = "complete"
	result.FailurePhase = ""
	return result, nil
}
