package xray

import (
	"context"
	"fmt"
)

// RestartActive restarts the fixed P0 Xray service and returns its observable
// runtime status after systemd accepts the restart request.
func (p *RuntimeStatusProvider) RestartActive(ctx context.Context) (RuntimeStatus, error) {
	if _, err := p.runner.Output(ctx, "systemctl", "restart", runtimeStatusUnit); err != nil {
		return RuntimeStatus{}, runtimeRestartActiveError("restart", err)
	}

	return p.GetRuntimeStatus(ctx)
}

func runtimeRestartActiveError(phase string, cause error) error {
	return fmt.Errorf(
		"xray runtime control: module=xray function=RestartActive unit=%q phase=%s: %w",
		runtimeStatusUnit,
		phase,
		cause,
	)
}
