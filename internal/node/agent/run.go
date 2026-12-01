//go:build linux

package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	contractsystemops "github.com/wcyws/xui/internal/contracts/systemops"
	contracttraffic "github.com/wcyws/xui/internal/contracts/traffic"
	contractpolicy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/deploy"
	ipccertificates "github.com/wcyws/xui/internal/node/ipc/certificates"
	"github.com/wcyws/xui/internal/node/ipc/common"
	"github.com/wcyws/xui/internal/node/ipc/deployment"
	ipcsystemops "github.com/wcyws/xui/internal/node/ipc/systemops"
	"github.com/wcyws/xui/internal/node/ipc/telemetry"
	ipctraffic "github.com/wcyws/xui/internal/node/ipc/traffic"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
	nodeslots "github.com/wcyws/xui/internal/node/slots"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
	"github.com/wcyws/xui/internal/node/state/enforcement"
	stateslots "github.com/wcyws/xui/internal/node/state/slots"
	"github.com/wcyws/xui/internal/node/state/trafficpolicy"
	nodesystemops "github.com/wcyws/xui/internal/node/systemops"
	nodetraffic "github.com/wcyws/xui/internal/node/traffic"
	"github.com/wcyws/xui/internal/node/xray"
)

// RunAgent serves snapshot and deployment from the same configured Node state.
// The configuration has already been loaded and validated by LoadAgentConfig.
func RunAgent(ctx context.Context, cfg AgentConfig) error {
	runtimeCtx, stopRuntime := context.WithCancel(ctx)
	defer stopRuntime()
	startedAt := time.Now()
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
	if cfg.Core.Type == singbox.Type {
		return serveSingBoxManagement(ctx, cfg, db, startedAt, meta, nodeID)
	}

	runningRepo := stateslots.NewRunningConfigRepo(db)
	counterRepo := counters.NewCounterRepo(db)
	running := metrics.NewRunningConfigSnapshotCollector(
		nodeslots.NewRunningConfigService(runningRepo),
	)
	traffic := metrics.NewTrafficSnapshotCollector(
		nodetraffic.NewTrafficSnapshotter(nodeID, counterRepo).WithRecovery(trafficpolicy.NewRecoveryStore(meta)),
	)
	certificates := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
	registry := common.NewCommandRegistry()
	health := NewHealthService(db, startedAt, cfg.Core.Type, NewXrayManagementProbe(cfg.Core.APIAddress))
	if err := registry.RegisterCommand("agent.health", common.NewAgentHealthHandler(health.AgentHealth)); err != nil {
		return fmt.Errorf("register health command: %w", err)
	}
	runtime := xray.NewRuntimeStatusProvider()
	policy := trafficpolicy.NewRepository(db)
	eligibility := trafficpolicy.NewEligibilityStore(meta, policy)
	owner := newTrafficRuntime(nodeID, cfg, deploy.MatchedBundleFailureOutcomeInput{
		RunningRecord: deploy.MatchedBundleRunningRecordInput{
			SourceRetention: deploy.MatchedBundleSourceRetentionInput{
				PolicyCommit: deploy.MatchedBundlePolicyCommitInput{
					Enforcement: deploy.MatchedBundleEnforcementInput{
						Install: deploy.MatchedBundleInstallInput{
							Target: deploy.NewBundleTargetValidator(meta), Counter: counterRepo, Runtime: runtime, Eligibility: eligibility,
						},
						EnforcementRuntime: runtime, Reports: enforcement.NewEnforcementRepo(db), APIAddress: cfg.Core.APIAddress,
					},
					PolicyStore: policy,
				},
				StateDBPath: cfg.StateDBPath,
			},
			Running: runningRepo,
		},
		CurrentPolicy: eligibility,
	}, runtime, counterRepo)
	owner.eligibility = eligibility
	owner.db = db
	owner.certificateInstaller = cert.NewCertificateInstaller(meta)
	certificateService := cert.NewService(runtimeCtx, cfg.StateDBPath, nodeID, owner.certificateInstaller, owner)
	if err := certificateService.RecoverInterrupted(ctx); err != nil {
		slog.Warn("NODE_CERTIFICATE_UNAVAILABLE", "phase", "recover")
	}
	stateService := &runtimeStateService{owner: owner, certificates: certificateService}
	for name, prepare := range map[string]bool{command.StateExportCommand: false, command.StateImportCommand: true} {
		if err := registry.RegisterCommand(name, telemetry.NewStateHandler(stateService, prepare)); err != nil {
			return err
		}
	}
	if err := ipccertificates.Register(registry, certificateService); err != nil {
		return fmt.Errorf("register certificate commands: %w", err)
	}
	snapshot := metrics.NewNodeSnapshotService(metrics.NodeSnapshotCollectors{
		CertificateAutonomy: certificateService.CollectCertificateAutonomy,
		XrayOnline:          owner.CollectXrayOnline,
		ManagementHealth:    metrics.ManagementHealthCollector(nodeID, health.AgentHealth),
		RuntimeConfirmation: owner.CollectRuntimeConfirmation,
		NodeACycle:          owner.CollectNodeACycle,
		System:              metrics.CollectSystemMetrics,
		Xray:                metrics.NewXrayMetricsCollector().CollectXrayMetrics,
		RunningConfig:       running.CollectRunningConfigSnapshot,
		Traffic:             traffic.CollectTrafficSnapshot,
		Certificates:        certificates.CollectCertificateSnapshot,
	})
	if err := registry.RegisterCommand(telemetry.CommandSnapshot, telemetry.NewSnapshotHandler(snapshot)); err != nil {
		return fmt.Errorf("register snapshot command: %w", err)
	}
	if err := registry.RegisterCommand(command.RuntimeConfirmationCommand, telemetry.NewRuntimeConfirmationHandler(owner.CollectRuntimeConfirmation)); err != nil {
		return fmt.Errorf("register runtime confirmation command: %w", err)
	}
	if err := registry.RegisterCommand(contracttraffic.NodeResetCommand, ipctraffic.NewNodeResetHandler(owner)); err != nil {
		return fmt.Errorf("register Node traffic reset command: %w", err)
	}
	if err := registry.RegisterCommand(contractpolicy.NodeQuotaCommand, ipctraffic.NewNodeQuotaHandler(owner)); err != nil {
		return fmt.Errorf("register Node quota command: %w", err)
	}
	if err := registry.RegisterCommand(contractpolicy.EligibilityCommand, ipctraffic.NewEligibilityHandler(owner)); err != nil {
		return fmt.Errorf("register eligibility command: %w", err)
	}
	if err := registry.RegisterCommand(deployment.CommandDeployApply, deployment.NewApplyHandler(owner)); err != nil {
		return fmt.Errorf("register deploy.apply command: %w", err)
	}

	if err := registry.RegisterCommand(deployment.CommandCoreInstall, deployment.NewCoreInstallHandler(nodeID)); err != nil {
		return fmt.Errorf("register core.install: %w", err)
	}
	if err := registry.RegisterCommand(contractsystemops.Command, ipcsystemops.NewCustomCommandHandler(nodeID, nodesystemops.NewCommandService(nodeID))); err != nil {
		return fmt.Errorf("register system.command: %w", err)
	}
	listener, err := common.ListenUnixSocket(cfg.IPCSocketPath)
	if err != nil {
		return fmt.Errorf("listen on Agent IPC socket: %w", err)
	}
	defer listener.Close()
	go owner.run(runtimeCtx)
	certificatesDone := make(chan struct{})
	go func() { defer close(certificatesDone); certificateService.RunDaily(runtimeCtx) }()
	defer func() {
		stopRuntime()
		certificateService.Drain()
		<-certificatesDone
		<-owner.done
	}()
	if err := common.ServeCommands(ctx, listener, registry); err != nil {
		return fmt.Errorf("serve Agent commands: %w", err)
	}
	return nil
}
