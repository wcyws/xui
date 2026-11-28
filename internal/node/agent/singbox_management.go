//go:build linux

package agent

import (
	"context"
	"database/sql"
	"errors"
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
)

func serveSingBoxManagement(ctx context.Context, cfg AgentConfig, db *sql.DB, startedAt time.Time, meta *core.MetaRepository, nodeID string) error {
	health := NewHealthService(db, startedAt, cfg.Core.Type, CoreHealthProbeFunc(func(ctx context.Context) error {
		return singbox.Probe(ctx, cfg.Core.APIAddress)
	}))
	running := metrics.NewRunningConfigSnapshotCollector(slots.NewRunningConfigService(stateslots.NewRunningConfigRepo(db)))
	certificates := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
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
			return trafficcontract.TrafficContributionSnapshot{}, errors.New("sing_box.traffic_unavailable")
		},
		ManagementHealth: metrics.ManagementHealthCollector(nodeID, health.AgentHealth),
		Certificates:     certificates.CollectCertificateSnapshot,
	})
	registry := common.NewCommandRegistry()
	eligibility := trafficpolicy.NewEligibilityStore(meta, trafficpolicy.NewRepository(db))
	apply := deploy.NewSingBoxApplyService(deploy.MatchedBundleFailureOutcomeInput{
		RunningRecord: deploy.MatchedBundleRunningRecordInput{SourceRetention: deploy.MatchedBundleSourceRetentionInput{
			StateDBPath: cfg.StateDBPath,
			PolicyCommit: deploy.MatchedBundlePolicyCommitInput{Enforcement: deploy.MatchedBundleEnforcementInput{
				Install: deploy.MatchedBundleInstallInput{
					Target: deploy.NewBundleTargetValidator(meta), Counter: counters.NewCounterRepo(db),
					Eligibility: eligibility,
				},
			}},
		}},
	}, cfg.Core.APIAddress, eligibility)
	handlers := map[string]command.Handler{
		"agent.health":                    common.NewAgentHealthHandler(health.AgentHealth),
		telemetry.CommandSnapshot:         telemetry.NewSnapshotHandler(snapshot),
		deployment.CommandDeployApply:     deployment.NewApplyHandler(apply),
		deployment.CommandCoreInstall:     deployment.NewCoreInstallHandler(nodeID),
		policycontract.NodeQuotaCommand:   ipctraffic.NewNodeQuotaHandler(apply),
		policycontract.EligibilityCommand: ipctraffic.NewEligibilityHandler(apply),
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
