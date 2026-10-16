package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

// ProxyProber serializes automatic and manual requests through one executor.
type ProxyProber struct {
	Repository ProbeRepository
	Source     ProbeSource
	mu         sync.Mutex
	nextStart  time.Time
}

func (p *ProxyProber) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if err := p.Check(ctx, "", false); err != nil {
			slog.WarnContext(ctx, "PROXY_PROBE", "reason", "check_unavailable")
		}
	}
}
func (p *ProxyProber) Check(ctx context.Context, nodeID string, manual bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	records, err := p.Repository.ListProbeSelections(ctx, nodeID)
	if err != nil {
		return err
	}
	// Reconstruct spacing after restart from persisted attempts across all Nodes.
	all, err := p.Repository.ListProbeSelections(ctx, "")
	if err != nil {
		return err
	}
	for _, previous := range all {
		if previous.AttemptAt != nil && previous.AttemptAt.Add(ProxyProbeSpacing).After(p.nextStart) {
			p.nextStart = previous.AttemptAt.Add(ProxyProbeSpacing)
		}
	}
	var failures []error
	for _, record := range records {
		if !manual && record.NextDue.After(time.Now()) {
			continue
		}
		if delay := time.Until(p.nextStart); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		now := time.Now().UTC()
		claimed, err := p.Repository.ClaimProbe(ctx, record, now, manual)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		p.nextStart = now.Add(ProxyProbeSpacing)
		input := ExecuteProxyProbe(ctx, p.Source, record.Selection)
		result := ProbeResult{SelectionVersion: record.Version, NodeID: record.Selection.NodeID, InboundID: record.Selection.InboundID, ClientID: record.Selection.ClientID, Advertised: record.Selection.Advertised, RevisionID: input.RevisionID, Vantage: "controller", AttemptAt: now, ObservedAt: time.Now().UTC(), State: input.State, Reason: input.Reason}
		persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		err = p.Repository.SaveProbeResult(persistCtx, result)
		cancel()
		if err != nil {
			failures = append(failures, err)
		}
		if input.State != "success" {
			failures = append(failures, errors.New("proxy check did not succeed"))
		}
		if ctx.Err() != nil {
			return errors.Join(ctx.Err(), errors.Join(failures...))
		}
	}
	return errors.Join(failures...)
}
