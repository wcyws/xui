//go:build linux

package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/telemetry"
	"github.com/wcyws/xui/internal/node/metrics"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
)

// RunAgent serves the snapshot command from the caller's configured Node state.
// The configuration has already been loaded and validated by LoadAgentConfig.
func RunAgent(ctx context.Context, cfg AgentConfig) error {
	db, err := core.OpenStateDB(cfg.StateDBPath)
	if err != nil {
		return fmt.Errorf("open Node state DB: %w", err)
	}
	defer db.Close()

	if _, err := core.MigrateStateDB(db); err != nil {
		return fmt.Errorf("migrate Node state DB: %w", err)
	}
	meta := core.NewMetaRepository(db)
	nodeID, err := meta.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		return fmt.Errorf("read Node identity: %w", err)
	}
	if strings.TrimSpace(nodeID) == "" {
		return errors.New("Node identity metadata is blank")
	}

	running := metrics.NewRunningConfigSnapshotCollector(
		nodeslots.NewRunningConfigService(stateslots.NewRunningConfigRepo(db)),
	)
	traffic := metrics.NewTrafficSnapshotCollector(
		nodetraffic.NewTrafficSnapshotter(nodeID, counters.NewCounterRepo(db)),
	)
	certificates := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
	snapshot := metrics.NewNodeSnapshotService(metrics.NodeSnapshotCollectors{
		System:        metrics.CollectSystemMetrics,
		Xray:          metrics.NewXrayMetricsCollector().CollectXrayMetrics,
		RunningConfig: running.CollectRunningConfigSnapshot,
		Traffic:       traffic.CollectTrafficSnapshot,
		Certificates:  certificates.CollectCertificateSnapshot,
	})
	registry := common.NewCommandRegistry()
	if err := registry.RegisterCommand(telemetry.CommandSnapshot, telemetry.NewSnapshotHandler(snapshot)); err != nil {
		return fmt.Errorf("register snapshot command: %w", err)
	}

	listener, err := common.ListenUnixSocket(cfg.IPCSocketPath)
	if err != nil {
		return fmt.Errorf("listen on Agent IPC socket: %w", err)
	}
	defer listener.Close()
	if err := common.ServeCommands(ctx, listener, registry); err != nil {
		return fmt.Errorf("serve Agent commands: %w", err)
	}
	return nil
}
