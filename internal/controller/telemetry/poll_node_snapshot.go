//go:build linux

package telemetry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/wcyws/xui/internal/controller/sshtransport"
)

// NodeSnapshotRunner executes the snapshot command against the persisted Node target.
type NodeSnapshotRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}

// NodeSnapshotPoller pulls one Node observation and books its traffic section.
type NodeSnapshotPoller struct {
	pollMu       sync.Mutex
	runner       NodeSnapshotRunner
	store        *NodeSnapshotStore
	observations ObservationWriter
	management   ManagementHealthWriter
	history      TrafficHistoryWriter
}

func NewNodeSnapshotPoller(runner NodeSnapshotRunner, store *NodeSnapshotStore) *NodeSnapshotPoller {
	return &NodeSnapshotPoller{runner: runner, store: store}
}

// NewCompleteNodeSnapshotPoller adds the independent saved-observation stage
// to the existing traffic/coordinator polling chain.
func NewCompleteNodeSnapshotPoller(runner NodeSnapshotRunner, store *NodeSnapshotStore, observations ObservationWriter) *NodeSnapshotPoller {
	return &NodeSnapshotPoller{runner: runner, store: store, observations: observations}
}

func (p *NodeSnapshotPoller) PollNode(ctx context.Context, nodeID string) (observationResult NodeObservation, resultErr error) {
	// Manual and scheduled polls share this instance; keep older failures from
	// invalidating a newer successful observation.
	p.pollMu.Lock()
	defer p.pollMu.Unlock()
	if err := ctx.Err(); err != nil {
		return NodeObservation{}, err
	}
	parsed := false
	defer func() {
		if !parsed && p.management != nil {
			resultErr = errors.Join(resultErr, p.management.InvalidateManagementHealth(ctx, nodeID))
		}
	}()
	observation, err := ReadNodeSnapshot(ctx, p.runner, nodeID)
	if err != nil {
		return NodeObservation{}, err
	}
	parsed = true
	managementErr := p.saveManagement(ctx, nodeID, observation)
	receivedAt := time.Now().UTC()
	trafficErr := p.store.StoreNodeSnapshot(ctx, nodeID, observation)
	var savedErr error
	if p.observations != nil {
		savedErr = observationTargetMatches(nodeID, observation)
		if savedErr == nil {
			savedErr = p.observations.UpsertObservation(ctx, SavedNodeObservation{NodeID: nodeID, ReceivedAt: receivedAt, Raw: observation.Raw})
		}
		slog.InfoContext(ctx, "CONTROLLER_OBSERVATION_SAVE", "node_id", nodeID, "received_at", receivedAt, "saved", savedErr == nil)
		if savedErr != nil {
			savedErr = fmt.Errorf("complete observation save stage: %w", savedErr)
		}
	}
	var historyErr error
	if p.history != nil {
		historyErr = observationTargetMatches(nodeID, observation)
		if historyErr == nil {
			historyErr = p.history.InsertTrafficSample(ctx, SavedNodeObservation{NodeID: nodeID, ReceivedAt: receivedAt, Raw: observation.Raw})
		}
		slog.InfoContext(ctx, "CONTROLLER_TRAFFIC_HISTORY_SAVE", "node_id", nodeID, "received_at", receivedAt, "saved", historyErr == nil)
		if historyErr != nil {
			historyErr = fmt.Errorf("traffic history save stage: %w", historyErr)
		}
	}
	if err := errors.Join(trafficErr, savedErr, managementErr, historyErr); err != nil {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: %w", nodeID, err)
	}
	return observation, nil
}

// ReadNodeSnapshot shares the real SSH/CLI/parser stage with recovery. It
// performs no storage or synchronization, so recovery can book a full round
// through the original pure repository before any F12 is allowed to run.
func ReadNodeSnapshot(ctx context.Context, runner NodeSnapshotRunner, nodeID string) (NodeObservation, error) {
	result, err := runner.Run(ctx, nodeID, "xnode snapshot --json", nil)
	if err != nil {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: %w", nodeID, err)
	}
	if result.ExitCode != 0 {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: remote command exited with code %d", nodeID, result.ExitCode)
	}
	observation, err := ParseNodeSnapshot(result.Stdout)
	if err != nil {
		return NodeObservation{}, fmt.Errorf("poll node %q snapshot: %w", nodeID, err)
	}
	return observation, nil
}

// WithRecovery drains/excludes the original complete Read -> F11 -> F12
// sequence. The recovery callback uses the same authenticated SSH and pure
// ledger; it never calls PollNode while holding this original mutex.
func (p *NodeSnapshotPoller) WithRecovery(ctx context.Context, fn func() error) error {
	p.pollMu.Lock()
	defer p.pollMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn()
}
