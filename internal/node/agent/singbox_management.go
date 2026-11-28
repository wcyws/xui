//go:build linux

package agent

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	policycontract "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/deployment"
	"github.com/wcyws/xui/internal/node/ipc/telemetry"
	ipctraffic "github.com/wcyws/xui/internal/node/ipc/traffic"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
	"github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/state/trafficpolicy"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
)

func serveSingBoxManagement(ctx context.Context, cfg AgentConfig, db *sql.DB, startedAt time.Time, meta *core.MetaRepository, nodeID string) error {
	health := NewHealthService(db, startedAt, cfg.Core.Type, CoreHealthProbeFunc(func(ctx context.Context) error {
		return singbox.Probe(ctx, cfg.Core.APIAddress)
	}))
	running := metrics.NewRunningConfigSnapshotCollector(slots.NewRunningConfigService(stateslots.NewRunningConfigRepo(db)))
	certificates := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
	counter := counters.NewCounterRepo(db)
	traffic := nodetraffic.NewTrafficSnapshotter(nodeID, counter).WithRecovery(trafficpolicy.NewRecoveryStore(meta))
	policyRepo := trafficpolicy.NewSingBoxRepository(db)
	eligibility := trafficpolicy.NewEligibilityStore(meta, policyRepo)
	apply := deploy.NewSingBoxApplyService(deploy.MatchedBundleFailureOutcomeInput{
		RunningRecord: deploy.MatchedBundleRunningRecordInput{SourceRetention: deploy.MatchedBundleSourceRetentionInput{
			StateDBPath: cfg.StateDBPath,
			PolicyCommit: deploy.MatchedBundlePolicyCommitInput{Enforcement: deploy.MatchedBundleEnforcementInput{
				Install: deploy.MatchedBundleInstallInput{
					Target: deploy.NewBundleTargetValidator(meta), Counter: counter,
					Eligibility: eligibility,
				},
			}},
		}},
	}, cfg.Core.APIAddress, eligibility)
	closeAccounting, accountingErr := apply.StartSingBoxAccounting(ctx, nodeID, cfg.StateDBPath, db, eligibility, policyRepo)
	if accountingErr != nil {
		slog.Warn("SING_BOX_ACCOUNTING_UNAVAILABLE", "error", accountingErr)
	} else {
		defer closeAccounting()
	}
	if accountingErr == nil && cfg.TrafficInterval > 0 {
		tickCtx, cancelTick := context.WithCancel(ctx)
		tickDone := make(chan struct{})
		go func() {
			defer close(tickDone)
			ticker := time.NewTicker(cfg.TrafficInterval)
			defer ticker.Stop()
			for {
				select {
				case <-tickCtx.Done():
					return
				case <-ticker.C:
					if err := apply.TickSingBox(tickCtx); err != nil && tickCtx.Err() == nil {
						slog.Warn("SING_BOX_TRAFFIC_TICK", "error", err)
					}
				}
			}
		}()
		defer func() { cancelTick(); <-tickDone }()
	}
	readHealth := func(ctx context.Context) (command.AgentHealth, error) {
		value, err := health.AgentHealth(ctx)
		value.PersistentTraffic = accountingErr == nil && apply.SingBoxAccountingReady()
		return value, err
	}
	snapshot := metrics.NewNodeSnapshotService(metrics.NodeSnapshotCollectors{
		System: metrics.CollectSystemMetrics,
		SingBox: func(ctx context.Context) (singbox.Runtime, error) {
			return singbox.Observe(ctx, cfg.Core.APIAddress)
		},
		SingBoxInstanceTraffic: func(ctx context.Context, runtime singbox.Runtime) (*singbox.InstanceTraffic, error) {
			return singbox.CollectInstanceTraffic(ctx, nodeID, runtime)
		},
		Xray: func(context.Context) metrics.XrayMetrics {
			return metrics.XrayMetrics{Unavailable: map[string]string{"runtime": "xray is not the configured Core"}}
		},
		RunningConfig: running.CollectRunningConfigSnapshot,
		Traffic: func() (trafficcontract.TrafficContributionSnapshot, error) {
			if accountingErr != nil || !apply.SingBoxAccountingApplied() {
				return trafficcontract.TrafficContributionSnapshot{}, errors.New("sing_box.traffic_unavailable")
			}
			return traffic.SnapshotTraffic()
		},
		ManagementHealth:    metrics.ManagementHealthCollector(nodeID, readHealth),
		Certificates:        certificates.CollectCertificateSnapshot,
		RuntimeConfirmation: apply.ConfirmSingBoxRuntime,
		NodeACycle:          apply.CollectNodeACycle,
	})
	registry := common.NewCommandRegistry()
	handlers := map[string]command.Handler{
		"agent.health":                     common.NewAgentHealthHandler(readHealth),
		telemetry.CommandSnapshot:          telemetry.NewSnapshotHandler(snapshot),
		deployment.CommandDeployApply:      deployment.NewApplyHandler(apply),
		deployment.CommandCoreInstall:      deployment.NewCoreInstallHandler(nodeID),
		policycontract.NodeQuotaCommand:    ipctraffic.NewNodeQuotaHandler(apply),
		policycontract.EligibilityCommand:  ipctraffic.NewEligibilityHandler(apply),
		trafficcontract.NodeResetCommand:   ipctraffic.NewNodeResetHandler(apply),
		command.RuntimeConfirmationCommand: telemetry.NewRuntimeConfirmationHandler(apply.ConfirmSingBoxRuntime),
	}
	for name, handler := range handlers {
		if err := registry.RegisterCommand(name, handler); err != nil {
			return err
		}
	}
	listener, err := common.ListenUnixSocket(cfg.IPCSocketPath)
	if err != nil {
		return err
	}
	defer listener.Close()
	return common.ServeCommands(ctx, listener, registry)
}
