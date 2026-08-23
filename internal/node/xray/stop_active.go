package xray

import (
	"context"
	"fmt"
)

// StopActive stops the fixed P0 Xray service and returns its observable
// runtime status after systemd accepts the stop request. An already inactive
// service follows systemd's normal successful stop semantics.
func (p *RuntimeStatusProvider) StopActive(ctx context.Context) (RuntimeStatus, error) {
	if _, err := p.runner.Output(ctx, "systemctl", "stop", runtimeStatusUnit); err != nil {
		return RuntimeStatus{}, runtimeStopActiveError("stop", err)
	}

	return p.GetRuntimeStatus(ctx)
}

func runtimeStopActiveError(phase string, cause error) error {
	return fmt.Errorf(
		"xray runtime control: module=xray function=StopActive unit=%q phase=%s: %w",
		runtimeStatusUnit,
		phase,
		cause,
	)
}
