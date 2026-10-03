//go:build linux

package agent

import (
	"context"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contract "github.com/wcyws/xui/internal/contracts/traffic"
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
	"github.com/wcyws/xui/internal/node/state/counters"
)

type nodeResetCall struct {
	ctx     context.Context
	request contract.NodeResetRequest
	result  chan nodeResetCallResult
}
type nodeResetCallResult struct {
	result contract.NodeResetResponse
	err    error
}

func nodeResetNotStarted(r contract.NodeResetRequest, phase string) contract.NodeResetResponse {
	no := false
	return contract.NodeResetResponse{NodeID: r.NodeID, ResetCommitted: &no, Execution: "not_started", FailurePhase: phase}
}

func (o *trafficRuntime) ResetNodeCycle(ctx context.Context, r contract.NodeResetRequest) (contract.NodeResetResponse, error) {
	if err := ctx.Err(); err != nil {
		return nodeResetNotStarted(r, "cancelled"), err
	}
	call := nodeResetCall{ctx: ctx, request: r, result: make(chan nodeResetCallResult, 1)}
	select {
	case o.nodeResetCalls <- call:
	case <-ctx.Done():
		return nodeResetNotStarted(r, "cancelled"), ctx.Err()
	case <-o.done:
		return nodeResetNotStarted(r, "owner"), context.Canceled
	}
	result := <-call.result
	return result.result, result.err
}

func (o *trafficRuntime) receiveNodeReset(ctx context.Context, r contract.NodeResetRequest, window **trafficWindow, blocked *bool) (contract.NodeResetResponse, error) {
	result := nodeResetNotStarted(r, "target")
	if r.NodeID != o.nodeID {
		return result, derrors.Invalid("Node reset target mismatch", "agent.ResetNodeCycle")
	}
	if err := ctx.Err(); err != nil {
		result.FailurePhase = "cancelled"
		return result, err
	}
	scope := counters.TrafficScope{Type: "node", ID: o.nodeID}
	if _, err := o.counter.Get(scope); err != nil {
		result.FailurePhase = "counter"
		return result, err
	}
	if err := ctx.Err(); err != nil {
		result.FailurePhase = "cancelled"
		return result, err
	}
	epoch := time.Now().UTC()
	// Once transaction execution begins, only a nil error proves its commit.
	result.ResetCommitted = nil
	result.Execution = "error"
	result.FailurePhase = "reset"
	counter, err := o.counter.ResetCycle(scope, epoch)
	if err != nil {
		return result, err
	}
	yes := true
	result.ResetCommitted = &yes
	result.ResetEpoch = &epoch
	result.NodeCycleUsage = &counter.CycleUsage
	result.Execution = "unavailable"
	result.FailurePhase = "owner"
	if *blocked {
		return result, errors.New("traffic owner blocked until successful independent Push")
	}
	reconciled := o.reconcile(ctx, window, blocked, false)
	coreType := string(o.cfg.Core.Type)
	result.Enforcement = resetEnforcement(&reconciled.Enforcement, coreType)
	if recovery := reconciled.Recovery; recovery != nil {
		result.Recovery = &trafficpolicy.EligibilityRecovery{Restored: recovery.Restored, Enforcement: resetEnforcement(&recovery.Enforcement, recovery.CoreType), FailurePhase: recovery.FailurePhase}
	}
	result.FailurePhase = reconciled.Phase
	if reconciled.err != nil {
		if result.Enforcement != nil || result.Recovery != nil {
			result.Execution = "error"
			if eligibilityPartial(reconciled.Enforcement) || reconciled.Recovery != nil && eligibilityPartial(reconciled.Recovery.Enforcement) {
				result.Execution = "partial"
			}
		}
		return result, reconciled.err
	}
	if result.Enforcement == nil || !result.Enforcement.Complete {
		return result, errors.New("Node reset has no complete enforcement receipt")
	}
	result.Execution = "complete"
	result.FailurePhase = ""
	return result, nil
}

func resetEnforcement(r *quota.ApplyReport, coreType string) *trafficpolicy.EligibilityEnforcement {
	if r == nil || r.RevisionID == "" {
		return nil
	}
	out := &trafficpolicy.EligibilityEnforcement{NodeID: r.NodeID, RevisionID: r.RevisionID, CoreType: coreType, CoreBootID: r.CoreBootID, Complete: r.Complete, CoreRebuilt: r.CoreRebuilt, ConfigReplaced: r.ConfigReplaced, Actions: []trafficpolicy.EligibilityAction{}, Recorded: []trafficpolicy.EligibilityRecord{}}
	for _, a := range r.Actions {
		out.Actions = append(out.Actions, trafficpolicy.EligibilityAction{Kind: a.Kind, InboundID: a.InboundID, ClientID: a.ClientID})
	}
	for _, s := range r.Recorded {
		out.Recorded = append(out.Recorded, trafficpolicy.EligibilityRecord{Scope: trafficpolicy.EligibilityScope{Type: s.Scope.Type, ID: s.Scope.ID}, Allowed: s.Allowed, Reason: s.Reason})
	}
	return out
}
