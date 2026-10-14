//go:build linux

package agent

import (
	"context"
	"errors"
	"time"

	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

type nodeCycleCall struct {
	ctx    context.Context
	result chan nodeCycleReadResult
}
type nodeCycleReadResult struct {
	value trafficpolicy.NodeACycleObservation
	err   error
}

func (o *trafficRuntime) CollectNodeACycle(ctx context.Context) (trafficpolicy.NodeACycleObservation, error) {
	call := nodeCycleCall{ctx: ctx, result: make(chan nodeCycleReadResult, 1)}
	select {
	case o.nodeCycleCalls <- call:
	case <-ctx.Done():
		return trafficpolicy.NodeACycleObservation{}, ctx.Err()
	case <-o.done:
		return trafficpolicy.NodeACycleObservation{}, context.Canceled
	}
	result := <-call.result
	return result.value, result.err
}
func (o *trafficRuntime) scheduledTick(ctx context.Context, window **trafficWindow, blocked *bool) trafficCycleResult {
	var result trafficCycleResult
	// Old direct Go callers have no scheduled provider; RunAgent always binds
	// its caller-owned database and all production reads use that same database.
	if o.db == nil {
		if *blocked {
			return result
		}
		return o.cycle(ctx, window, blocked)
	}
	committed, err := quota.ProcessScheduledResets(ctx, o.db, o.nodeID, time.Now())
	if err != nil {
		return trafficCycleResult{Phase: "reset", err: err}
	}
	if *blocked {
		result = trafficCycleResult{Phase: "owner", err: errors.New("traffic owner blocked until successful independent Push")}
	} else {
		result = o.cycle(ctx, window, blocked)
	}
	if committed != nil {
		execution, phase := "complete", ""
		if result.err != nil || !result.Enforcement.Complete {
			execution = "unavailable"
			phase = result.Phase
			if phase == "unavailable" {
				phase = "source"
			}
			if phase == "" {
				phase = "enforcement"
			}
			if eligibilityPartial(result.Enforcement) {
				execution = "partial"
			}
			if result.Recovery != nil && eligibilityPartial(result.Recovery.Enforcement) {
				execution = "partial"
			}
		}
		saveErr := quota.SaveScheduledExecution(ctx, o.db, *committed, execution, phase)
		result.err = errors.Join(result.err, saveErr)
		if saveErr != nil {
			result.Phase = "reset_result"
		}
	}
	return result
}
