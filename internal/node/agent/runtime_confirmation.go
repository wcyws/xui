//go:build linux

package agent

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/xray"
)

type confirmationCall struct {
	ctx    context.Context
	result chan confirmationResult
}
type confirmationResult struct {
	value metrics.RuntimeConfirmation
	err   error
}

// CollectRuntimeConfirmation hands the observation to the same serial owner
// as Apply, A/B and ticks. Accepted calls drain before the handler returns.
func (o *trafficRuntime) CollectRuntimeConfirmation(ctx context.Context) (metrics.RuntimeConfirmation, error) {
	if err := ctx.Err(); err != nil {
		return o.confirmationUnknown("no_live_window"), confirmationError("owner_stopped", err)
	}
	call := confirmationCall{ctx: ctx, result: make(chan confirmationResult, 1)}
	select {
	case o.confirmationCalls <- call:
	case <-ctx.Done():
		return o.confirmationUnknown("no_live_window"), confirmationError("owner_stopped", ctx.Err())
	case <-o.done:
		return o.confirmationUnknown("no_live_window"), confirmationError("owner_stopped", context.Canceled)
	}
	result := <-call.result
	return result.value, result.err
}
func confirmationError(phase string, cause error) error {
	return &metrics.RuntimeConfirmationError{Phase: phase, Cause: cause}
}
func (o *trafficRuntime) confirmationUnknown(reason string) metrics.RuntimeConfirmation {
	return metrics.RuntimeConfirmation{NodeID: o.nodeID, ObservedAt: time.Now().UTC(), Reason: reason}
}

type confirmationCounter struct{ value counters.TrafficCounter }

func (r confirmationCounter) Get(scope counters.TrafficScope) (counters.TrafficCounter, error) {
	if r.value.Scope != scope {
		return counters.TrafficCounter{}, errors.New("confirmation counter scope mismatch")
	}
	return r.value, nil
}

// observeRuntime cannot mutate window or blocked. The only positive source is
// the owner's uninterrupted successful Apply lineage, never a recovered row.
func (o *trafficRuntime) observeRuntime(ctx context.Context, w *trafficWindow) (metrics.RuntimeConfirmation, error) {
	if w == nil {
		return o.confirmationUnknown("no_live_window"), nil
	}
	if !w.confirmable {
		return o.confirmationUnknown("window_invalid"), nil
	}
	source, policy, err := o.pairedSource(ctx)
	if err != nil {
		if errors.Is(err, deploy.ErrCurrentBundleSourceMismatch) {
			return o.confirmationUnknown("window_invalid"), nil
		}
		return o.confirmationUnknown("window_invalid"), confirmationError("source_failed", err)
	}
	if source.NodeID != o.nodeID || source.CoreType != w.source.CoreType || source.CoreVersion != w.source.CoreVersion {
		return o.confirmationUnknown("window_invalid"), nil
	}
	if err = o.checkWindow(ctx, w, source); err != nil {
		if errors.Is(err, errTrafficWindowInvalid) {
			return o.confirmationUnknown("window_invalid"), nil
		}
		return o.confirmationUnknown("window_invalid"), confirmationError("runtime_read_failed", err)
	}
	counter, err := o.counter.Get(counters.TrafficScope{Type: "node", ID: o.nodeID})
	if err != nil {
		return o.confirmationUnknown("limits_unconfirmed"), confirmationError("counter_failed", err)
	}
	plan, err := quota.EvaluateAllPolicies(ctx, o.nodeID, policy, confirmationCounter{counter}, time.Now())
	if err != nil {
		return o.confirmationUnknown("limits_unconfirmed"), confirmationError("source_failed", err)
	}
	if !reflect.DeepEqual(plan, w.plan) {
		return o.confirmationUnknown("limits_unconfirmed"), nil
	}
	tags, err := xray.NewUserProvider(o.cfg.Core.APIAddress).ListInboundTags(ctx)
	if err != nil {
		return o.confirmationUnknown("window_invalid"), confirmationError("runtime_read_failed", err)
	}
	// Source pairing has already verified the reserved management inbound.
	expected := map[string]bool{"xui-api": true}
	if plan.Node.Allowed {
		for _, inbound := range plan.Inbounds {
			expected[inbound.XrayTag] = true
		}
	}
	if len(tags) != len(expected) {
		return o.confirmationUnknown("window_invalid"), nil
	}
	for _, tag := range tags {
		if !expected[tag] {
			return o.confirmationUnknown("window_invalid"), nil
		}
		delete(expected, tag)
	}
	if _, err = (windowBoot{o.runtime, w.receipt.CoreBootID}).GetXrayBootID(ctx); err != nil {
		if errors.Is(err, errTrafficWindowInvalid) {
			return o.confirmationUnknown("window_invalid"), nil
		}
		return o.confirmationUnknown("window_invalid"), confirmationError("runtime_read_failed", err)
	}
	observedAt := time.Now().UTC()
	// An expiry reached during the read must not certify the previously executed
	// allow decision. Re-evaluate the same read inputs once, without waiting.
	plan, err = quota.EvaluateAllPolicies(ctx, o.nodeID, policy, confirmationCounter{counter}, observedAt)
	if err != nil {
		return o.confirmationUnknown("limits_unconfirmed"), confirmationError("source_failed", err)
	}
	if !reflect.DeepEqual(plan, w.plan) {
		return o.confirmationUnknown("limits_unconfirmed"), nil
	}
	if err = ctx.Err(); err != nil {
		return o.confirmationUnknown("window_invalid"), confirmationError("runtime_read_failed", err)
	}
	limits := &metrics.RuntimeLimits{NodeUsageMode: policy.NodeUsageMode, NodeQuotaBytes: *policy.NodeQuotaBytes, NodeCycleUsage: counter.CycleUsage,
		ClientEligibilities: make([]metrics.RuntimeEligibility, 0, len(policy.ClientEligibilities)), Decisions: make([]metrics.RuntimeDecision, 0)}
	for _, e := range policy.ClientEligibilities {
		var expiresAt *time.Time
		if e.ExpiresAt != nil {
			utc := e.ExpiresAt.UTC()
			expiresAt = &utc
		}
		limits.ClientEligibilities = append(limits.ClientEligibilities, metrics.RuntimeEligibility{ClientID: e.ClientID, Eligible: e.Eligible, Reason: e.Reason, ExpiresAt: expiresAt})
	}
	add := func(kind, id string, d quota.Decision) {
		limits.Decisions = append(limits.Decisions, metrics.RuntimeDecision{Scope: metrics.RuntimeScope{Type: kind, ID: id}, Allowed: d.Allowed, Reason: d.Reason})
	}
	add("node", plan.NodeID, plan.Node)
	for _, inbound := range plan.Inbounds {
		add("inbound", inbound.InboundID, inbound.Decision)
		for _, member := range inbound.Members {
			if member.ServiceID != "" {
				add("service", member.ServiceID, member.Decision)
			} else {
				add("client", member.ClientID, member.Decision)
			}
		}
	}
	return metrics.RuntimeConfirmation{NodeID: o.nodeID, RevisionID: source.RevisionID, CoreType: source.CoreType, CoreVersion: source.CoreVersion,
		CoreBootID: w.receipt.CoreBootID, ObservedAt: observedAt, Confirmed: true, Limits: limits}, nil
}
