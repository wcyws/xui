package counters

import (
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/state/core"
)

// NodeCycleEpochKey records only the last committed manual Node A reset.
const NodeCycleEpochKey = "traffic.node_cycle_epoch"

// ResetCycle changes the existing exact Node cycle and its manual epoch in one
// transaction. Lifetime counters and raw sampling baselines remain untouched.
func (r *CounterRepo) ResetCycle(scope TrafficScope, epoch time.Time) (TrafficCounter, error) {
	if scope.Type != "node" || scope.ID == "" {
		return TrafficCounter{}, derrors.Invalid("exact Node scope required", "counters.CounterRepo.ResetCycle")
	}
	var counter TrafficCounter
	stamp := epoch.UTC().Format(time.RFC3339Nano)
	err := core.WithStateTx(r.db, func(tx *sql.Tx) error {
		var updated string
		err := tx.QueryRow(`UPDATE traffic_counters SET cycle_usage = 0, updated_at = ?
WHERE scope_type = ? AND scope_id = ?
RETURNING scope_type, scope_id, uplink_total, downlink_total, cycle_usage,
last_raw_uplink, last_raw_downlink, xray_boot_id, updated_at`, stamp, scope.Type, scope.ID).Scan(
			&counter.Scope.Type, &counter.Scope.ID, &counter.UplinkTotal, &counter.DownlinkTotal,
			&counter.CycleUsage, &counter.LastRawUplink, &counter.LastRawDownlink, &counter.XrayBootID, &updated)
		if errors.Is(err, sql.ErrNoRows) {
			return derrors.NotFound("traffic counter not found", "counters.CounterRepo.ResetCycle").WithWrap(err)
		}
		if err != nil {
			return err
		}
		counter.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO node_meta (key, value, updated_at) VALUES (?, ?, ?)
ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, NodeCycleEpochKey, stamp, stamp)
		return err
	})
	if err != nil {
		return TrafficCounter{}, err
	}
	return counter, nil
}
