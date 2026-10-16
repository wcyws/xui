package app

import (
	"database/sql"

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
	sync := traffic.NewEligibilitySynchronizer(eligibility, bindings, controller.connectionManager)
	store := telemetry.NewNodeSnapshotStore(traffic.NewContributionCoordinator(ledger, sync))
	poller := telemetry.NewCompleteNodeSnapshotPoller(controller.connectionManager, store, storesnapshots.NewRepository(db, storecore.NewTransactor(db))).WithManagementHealth(storesnapshots.NewRepository(db, storecore.NewTransactor(db))).WithTrafficHistory(storesnapshots.NewRepository(db, storecore.NewTransactor(db)))
	return telemetry.NewNodePollingScheduler(controller.nodeRepository, poller)
}
