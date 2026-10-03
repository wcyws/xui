// Package agent contains the Node agent services.
package agent

import (
	"context"
	"database/sql"
	"errors"

	"github.com/wcyws/xui/internal/node/xray"
	"os/exec"
	"runtime"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// CodeAgentHealthUnhealthy identifies a failed Node agent health probe.
	CodeAgentHealthUnhealthy derrors.Code = "node.agent_health_unhealthy"
	// AgentHealthOperation is the stable operation name for health failures.
	AgentHealthOperation = "agent.HealthService.AgentHealth"

	agentHealthXrayUnit = "xray.service"
)

// CoreHealthProbe is the narrow dependency used to determine whether the
// active Core is healthy. It is deliberately smaller than a Core lifecycle or
// management interface so health checks cannot mutate Core state.
type CoreHealthProbe interface {
	Probe(context.Context) error
}

// CoreHealthProbeFunc adapts a function into a CoreHealthProbe for tests and
// other callers that already have a deterministic probe function.
type CoreHealthProbeFunc func(context.Context) error

// Probe implements CoreHealthProbe.
func (f CoreHealthProbeFunc) Probe(ctx context.Context) error {
	return f(ctx)
}

// systemdCommandRunner is the minimal command boundary used by the concrete
// systemd Xray probe. The production implementation runs the real command;
// tests replace only this narrow boundary.
type systemdCommandRunner interface {
	Run(context.Context, string, ...string) error
}

type execSystemdCommandRunner struct{}

func (execSystemdCommandRunner) Run(ctx context.Context, name string, args ...string) error {
	return exec.CommandContext(ctx, name, args...).Run()
}

// SystemdXrayProbe is the P0 concrete Core adapter. It checks the active state
// of the installed xray.service unit, performs no lifecycle operation, and
// returns the command's original error.
type SystemdXrayProbe struct {
	runner systemdCommandRunner
}

// NewSystemdXrayProbe returns the production Xray health probe backed by
// systemctl.
func NewSystemdXrayProbe() *SystemdXrayProbe {
	return &SystemdXrayProbe{runner: execSystemdCommandRunner{}}
}

// Probe implements CoreHealthProbe by checking whether xray.service is active.
func (p *SystemdXrayProbe) Probe(ctx context.Context) error {
	return p.runner.Run(ctx, "systemctl", "is-active", "--quiet", agentHealthXrayUnit)
}

// ErrCoreUnhealthy means a completed probe observed an inactive component.
// Execution, cancellation and protocol failures retain their original error.
var ErrCoreUnhealthy = errors.New("Core is unhealthy")

// NewXrayManagementProbe pairs the installed service with the canonical API.
func NewXrayManagementProbe(apiAddress string) CoreHealthProbe {
	return CoreHealthProbeFunc(func(ctx context.Context) error {
		err := NewSystemdXrayProbe().Probe(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var exit *exec.ExitError
			if errors.As(err, &exit) && exit.ExitCode() == 3 {
				return ErrCoreUnhealthy
			}
			return err
		}
		probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		_, err = xray.NewStatsProvider(apiAddress).QueryStats(probeCtx, "", false)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil && errors.Is(probeCtx.Err(), context.DeadlineExceeded) {
			return ErrCoreUnhealthy
		}
		return err
	})
}

// HealthService provides the read-only Node agent health view. The database is
// caller-owned: AgentHealth only pings it and never closes or replaces it.
type HealthService struct {
	db        *sql.DB
	startedAt time.Time
	coreType  string
	core      CoreHealthProbe
}

// NewHealthService constructs a health service over an already-open caller-
// owned state database, the active Core type, and an injected Core health
// probe.
func NewHealthService(db *sql.DB, startedAt time.Time, coreType string, core CoreHealthProbe) *HealthService {
	return &HealthService{db: db, startedAt: startedAt, coreType: coreType, core: core}
}

// AgentHealth returns the current derived health view. Probes run in the
// stable order DB then Core; a failed probe returns the partial view and one
// structured error retaining the original cause.
func (s HealthService) AgentHealth(ctx context.Context) (command.AgentHealth, error) {
	health := command.AgentHealth{
		UptimeSeconds:  uptimeSeconds(s.startedAt),
		GoroutineCount: runtime.NumGoroutine(),
		CoreType:       s.coreType,
	}

	if err := s.db.PingContext(ctx); err != nil {
		return health, agentHealthUnhealthy("db", err)
	}
	health.DBHealthy = true

	if err := s.core.Probe(ctx); err != nil {
		if errors.Is(err, ErrCoreUnhealthy) {
			return health, nil
		}
		return health, agentHealthUnhealthy("core", err)
	}
	health.CoreHealthy = true
	return health, nil
}

func uptimeSeconds(startedAt time.Time) int64 {
	elapsed := time.Since(startedAt)
	if elapsed < 0 {
		return 0
	}
	return int64(elapsed / time.Second)
}

func agentHealthUnhealthy(component string, cause error) *derrors.DomainError {
	return derrors.New(CodeAgentHealthUnhealthy, "agent health check failed").
		WithOp(AgentHealthOperation).
		WithContext("component", component).
		WithWrap(cause)
}
