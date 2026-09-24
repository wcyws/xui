package app

import (
	"database/sql"

	storetraffic "github.com/wcyws/xui/internal/controller/store/traffic"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

// NewProductionNodePollingScheduler composes polling over the Controller's
// existing Node repository and SSH manager and the caller-owned database.
func NewProductionNodePollingScheduler(controller *Controller, db *sql.DB) NodePollingScheduler {
	store := telemetry.NewNodeSnapshotStore(storetraffic.NewContributionRepository(db))
	poller := telemetry.NewNodeSnapshotPoller(controller.connectionManager, store)
	return telemetry.NewNodePollingScheduler(controller.nodeRepository, poller)
}
