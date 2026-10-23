package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/nodes"
	storeclients "github.com/wcyws/xui/internal/controller/store/clients"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storesnapshots "github.com/wcyws/xui/internal/controller/store/snapshots"
	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"github.com/wcyws/xui/internal/controller/traffic"
)

// NewProductionNodePollingScheduler composes polling over the Controller's
// existing Node repository and SSH manager and the caller-owned database.
func NewProductionNodePollingScheduler(controller *Controller, db *sql.DB) NodePollingScheduler {
	if controller.probePoller != nil {
		return telemetry.NewNodePollingScheduler(controller.nodeRepository, controller.probePoller)
	}
	ledger := storetraffic.NewContributionRepository(db)
	eligibility := traffic.NewClientEligibilityService(storetraffic.NewRepository(db), ledger)
	bindings := traffic.NewClientNodeReader(storeclients.NewRepository(db, storecore.NewTransactor(db)), ledger)
	sync := traffic.NewRecordedEligibilitySynchronizer(eligibility, bindings, controller.connectionManager, storetraffic.NewRepository(db))
	store := telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger, sync))
	poller := telemetry.NewCompleteNodeSnapshotPoller(controller.connectionManager, store, storesnapshots.NewRepository(db, storecore.NewTransactor(db))).WithManagementHealth(storesnapshots.NewRepository(db, storecore.NewTransactor(db))).WithTrafficHistory(storesnapshots.NewRepository(db, storecore.NewTransactor(db)))
	return telemetry.NewNodePollingScheduler(controller.nodeRepository, poller)
}

// ReconcileControllerRecovery runs on a newly built, not-yet-started
// generation. It deliberately calls the original pure ledger repository:
// the normal coordinator would F12 after each individual Node.
func (c *Controller) ReconcileControllerRecovery(ctx context.Context, db *sql.DB) (backup.Reconciliation, error) {
	result := backup.Reconciliation{Nodes: []backup.RecoveryNodeResult{}, Cycles: []traffic.ClientCycleView{}, Clients: []traffic.ClientEligibilitySyncResult{}}
	nodeList, err := c.nodeRepository.List(ctx, nodes.NodeFilter{})
	if err != nil {
		return result, err
	}
	ledger := storetraffic.NewContributionRepository(db)
	var failures []error
	for _, node := range nodeList {
		nodeResult := backup.RecoveryNodeResult{NodeID: node.ID, Outcome: "unknown"}
		observation, pullErr := telemetry.ReadNodeSnapshot(ctx, c.connectionManager, node.ID)
		if pullErr == nil && observation.Traffic.Error != nil {
			pullErr = errors.New("Node traffic section is unavailable")
		}
		if pullErr == nil && observation.Traffic.Value.NodeID != node.ID {
			pullErr = errors.New("Node traffic target does not match restored Node")
		}
		if pullErr == nil {
			contribution, ingestErr := ledger.IngestClientContributions(ctx, observation.Traffic.Value)
			pullErr = ingestErr
			if ingestErr == nil {
				nodeResult.Outcome = "complete"
				nodeResult.Contribution = &contribution
			}
		}
		if pullErr != nil {
			nodeResult.ErrorCode = "controller.restore_contribution_unknown"
			failures = append(failures, pullErr)
			slog.ErrorContext(ctx, "CONTROLLER_RECOVERY_CONTRIBUTION", "node_id", node.ID, "outcome", nodeResult.Outcome, "cause", pullErr)
		} else {
			slog.InfoContext(ctx, "CONTROLLER_RECOVERY_CONTRIBUTION", "node_id", node.ID, "outcome", "complete", "contribution", nodeResult.Contribution)
		}
		result.Nodes = append(result.Nodes, nodeResult)
	}
	if ctx.Err() != nil {
		return result, errors.Join(errors.Join(failures...), ctx.Err())
	}
	finished := time.Now().UTC()
	result.ContributionRoundFinishedAt = &finished
	slog.InfoContext(ctx, "CONTROLLER_RECOVERY_CONTRIBUTION_ROUND_DONE", "nodes", len(result.Nodes))
	if err := c.clientCycles.CheckClientCycles(ctx); err != nil {
		result.CycleCheckError = "controller.restore_cycle_check_failed"
		failures = append(failures, err)
	}
	clientRepo := storeclients.NewRepository(db, storecore.NewTransactor(db))
	clientList, err := clientRepo.List(ctx, clients.ClientFilter{})
	if err != nil {
		return result, errors.Join(errors.Join(failures...), err)
	}
	synchronizer := traffic.NewRecordedEligibilitySynchronizer(traffic.NewClientEligibilityService(storetraffic.NewRepository(db), ledger), traffic.NewClientNodeReader(clientRepo, ledger), c.connectionManager, storetraffic.NewRepository(db))
	for _, client := range clientList {
		cycle, err := c.clientCycles.GetClientCycle(ctx, client.ID)
		if err == nil {
			result.Cycles = append(result.Cycles, cycle)
		} else {
			failures = append(failures, err)
		}
		synced, err := synchronizer.SyncClientEligibility(ctx, client.ID)
		result.Clients = append(result.Clients, synced)
		if err != nil {
			failures = append(failures, fmt.Errorf("restore Client synchronization: %w", err))
		}
		slog.InfoContext(ctx, "CONTROLLER_RECOVERY_ELIGIBILITY", "client_id", client.ID, "result", synced)
	}
	return result, errors.Join(failures...)
}
