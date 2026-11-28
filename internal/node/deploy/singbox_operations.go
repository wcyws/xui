package deploy

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/state/counters"
)

// TickSingBox runs the existing A cycle processor under the same write lock as
// Apply, eligibility and live accounting.
func (s *SingBoxApplyService) TickSingBox(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.singBoxRuntime
	if d == nil || d.current == nil {
		return nil
	}
	actual, err := singbox.Observe(ctx, d.apiAddress)
	if err != nil {
		return err
	}
	if actual.ConfigSHA256 != d.current.runtime.ConfigSHA256 || actual.Version != d.current.runtime.Version {
		d.forwarding.stop()
		return errors.New("sing-box effective configuration changed outside Apply")
	}
	if actual.BootID != d.current.runtime.BootID {
		d.current.runtime = actual
	}
	policy, err := d.eligibility.CurrentTrafficPolicy(ctx)
	if err != nil {
		d.forwarding.stop()
		return err
	}
	d.forwarding.mu.Lock()
	defer d.forwarding.mu.Unlock()
	committed, err := quota.ProcessScheduledResets(ctx, d.db, d.nodeID, time.Now())
	if err != nil {
		return err
	}
	if committed == nil && reflect.DeepEqual(d.current.policy, policy) && d.forwarding.cycle < *policy.NodeQuotaBytes {
		return nil
	}
	receipt, err := d.reconcileMeter(ctx, policy, actual)
	if committed != nil {
		execution, phase := "complete", ""
		if err != nil || !receipt.Complete {
			execution, phase = "unavailable", "reconcile"
		}
		err = errors.Join(err, quota.SaveScheduledExecution(ctx, d.db, *committed, execution, phase))
	}
	return err
}

func (s *SingBoxApplyService) ResetNodeCycle(ctx context.Context, request traffic.NodeResetRequest) (traffic.NodeResetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.singBoxRuntime
	falseValue := false
	result := traffic.NodeResetResponse{NodeID: request.NodeID, ResetCommitted: &falseValue, Execution: "not_started", FailurePhase: "target"}
	if d == nil || request.NodeID != d.nodeID {
		return result, errors.New("sing-box Node reset target mismatch")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	d.forwarding.mu.Lock()
	defer d.forwarding.mu.Unlock()
	epoch := time.Now().UTC()
	result.ResetCommitted, result.Execution, result.FailurePhase = nil, "error", "reset"
	count, err := d.counter.ResetCycle(counters.TrafficScope{Type: "node", ID: d.nodeID}, epoch)
	if err != nil {
		return result, err
	}
	trueValue := true
	result.ResetCommitted, result.ResetEpoch, result.NodeCycleUsage = &trueValue, &epoch, &count.CycleUsage
	result.Execution, result.FailurePhase = "unavailable", "owner"
	if d.current == nil {
		return result, errors.New("sing-box has no applied traffic source")
	}
	actual, err := singbox.Observe(ctx, d.apiAddress)
	if err != nil || actual != d.current.runtime {
		return result, errors.Join(err, errors.New("sing-box runtime is not confirmed"))
	}
	policy, err := d.eligibility.CurrentTrafficPolicy(ctx)
	if err != nil {
		return result, err
	}
	report, err := d.reconcileMeter(ctx, policy, actual)
	if err != nil {
		return result, err
	}
	result.Execution, result.FailurePhase = "complete", ""
	result.Enforcement = &trafficpolicy.EligibilityEnforcement{
		NodeID: report.NodeID, RevisionID: report.RevisionID, CoreType: singbox.Type, CoreBootID: report.CoreBootID,
		Complete: report.Complete, Recorded: make([]trafficpolicy.EligibilityRecord, 0, len(report.Recorded)), Actions: []trafficpolicy.EligibilityAction{},
	}
	for _, row := range report.Recorded {
		result.Enforcement.Recorded = append(result.Enforcement.Recorded, trafficpolicy.EligibilityRecord{
			Scope: trafficpolicy.EligibilityScope{Type: row.Scope.Type, ID: row.Scope.ID}, Allowed: row.Allowed, Reason: row.Reason,
		})
	}
	return result, nil
}

func (s *SingBoxApplyService) CollectNodeACycle(ctx context.Context) (trafficpolicy.NodeACycleObservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.singBoxRuntime
	if d == nil {
		return trafficpolicy.NodeACycleObservation{}, errors.New("sing-box accounting is unavailable")
	}
	return d.eligibility.NodeACycleObservation(ctx, d.nodeID, time.Now())
}

func (s *SingBoxApplyService) ConfirmSingBoxRuntime(ctx context.Context) (metrics.RuntimeConfirmation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.singBoxRuntime
	now := time.Now().UTC()
	if d == nil {
		return metrics.RuntimeConfirmation{}, errors.New("sing-box accounting is unavailable")
	}
	unknown := metrics.RuntimeConfirmation{NodeID: d.nodeID, ObservedAt: now, Reason: "no_live_window"}
	if d.current == nil {
		return unknown, nil
	}
	x := d.current
	actual, err := singbox.Observe(ctx, d.apiAddress)
	if err != nil || actual != x.runtime {
		unknown.Reason = "window_invalid"
		return unknown, err
	}
	d.forwarding.mu.Lock()
	defer d.forwarding.mu.Unlock()
	if !d.forwarding.accepting || d.forwarding.listenerErr != nil || d.forwarding.failed != nil {
		unknown.Reason = "limits_unconfirmed"
		return unknown, nil
	}
	count, err := d.nodeCounter()
	if err != nil || count.CycleUsage != d.forwarding.cycle {
		unknown.Reason = "limits_unconfirmed"
		return unknown, err
	}
	policy, err := d.eligibility.CurrentTrafficPolicy(ctx)
	if err != nil || !reflect.DeepEqual(policy, d.forwarding.policy) {
		unknown.Reason = "limits_unconfirmed"
		return unknown, err
	}
	observed := time.Now().UTC()
	plan, err := quota.EvaluateAllPolicies(ctx, d.nodeID, matchedBundlePolicyReader{policy: policy}, d.counter, observed)
	if err != nil {
		unknown.Reason = "limits_unconfirmed"
		return unknown, err
	}
	limits := &metrics.RuntimeLimits{NodeUsageMode: policy.NodeUsageMode, NodeQuotaBytes: *policy.NodeQuotaBytes, NodeCycleUsage: count.CycleUsage,
		ClientEligibilities: make([]metrics.RuntimeEligibility, 0, len(policy.ClientEligibilities)), Decisions: make([]metrics.RuntimeDecision, 0)}
	for _, entry := range policy.ClientEligibilities {
		var expiresAt *time.Time
		if entry.ExpiresAt != nil {
			utc := entry.ExpiresAt.UTC()
			expiresAt = &utc
		}
		limits.ClientEligibilities = append(limits.ClientEligibilities, metrics.RuntimeEligibility{ClientID: entry.ClientID, Eligible: entry.Eligible, Reason: entry.Reason, ExpiresAt: expiresAt})
	}
	for _, row := range d.report(x.state.RunningRevisionID, actual, plan, false).Recorded {
		limits.Decisions = append(limits.Decisions, metrics.RuntimeDecision{Scope: metrics.RuntimeScope{Type: row.Scope.Type, ID: row.Scope.ID}, Allowed: row.Allowed, Reason: row.Reason})
	}
	return metrics.RuntimeConfirmation{NodeID: d.nodeID, RevisionID: x.state.RunningRevisionID, CoreType: singbox.Type, CoreVersion: actual.Version,
		CoreBootID: actual.BootID, ObservedAt: observed, Confirmed: true, Limits: limits}, nil
}
