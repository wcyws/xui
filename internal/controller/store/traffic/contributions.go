package traffic

import (
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	trafficcontract "github.com/wcyws/xui/internal/contracts/traffic"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

const (
	// CodeContributionIngestFailed identifies a failed contribution-ledger
	// transaction while retaining its underlying database cause.
	CodeContributionIngestFailed derrors.Code = "traffic.contribution_ingest_failed"
	operationContributionIngest               = "storetraffic.ContributionRepository.IngestClientContributions"
)

const (
	getContributionWatermarkSQL = `
SELECT
    uplink_high_watermark,
    downlink_high_watermark
FROM client_contribution_watermarks
WHERE node_id = ? AND client_id = ?`
	insertContributionWatermarkSQL = `
INSERT INTO client_contribution_watermarks (
    node_id,
    client_id,
    uplink_high_watermark,
    downlink_high_watermark,
    source,
    source_updated_at,
    received_at
)
VALUES (?, ?, ?, ?, ?, ?, ?)`
	updateContributionWatermarkSQL = `
UPDATE client_contribution_watermarks
SET uplink_high_watermark = ?,
    downlink_high_watermark = ?,
    source = ?,
    source_updated_at = ?,
    received_at = ?
WHERE node_id = ? AND client_id = ?`
	getClientTrafficUsageSQL = `
SELECT
    lifetime_uplink,
    lifetime_downlink,
    cycle_uplink,
    cycle_downlink
FROM client_traffic_usage
WHERE client_id = ?`
	insertClientTrafficUsageSQL = `
INSERT INTO client_traffic_usage (
    client_id,
    lifetime_uplink,
    lifetime_downlink,
    cycle_uplink,
    cycle_downlink,
    received_at
)
VALUES (?, ?, ?, ?, ?, ?)`
	updateClientTrafficUsageSQL = `
UPDATE client_traffic_usage
SET lifetime_uplink = ?,
    lifetime_downlink = ?,
    cycle_uplink = ?,
    cycle_downlink = ?,
    received_at = ?
WHERE client_id = ?`
)

// ContributionRepository binds the caller-owned Controller database for the
// contribution-ledger persistence slice. It does not open, migrate, or close
// the database.
type ContributionRepository struct {
	db *sql.DB
	tx *storecore.Transactor
}

// NewContributionRepository binds db and uses the real Controller
// transaction seam for each contribution ingest.
func NewContributionRepository(db *sql.DB) *ContributionRepository {
	return &ContributionRepository{
		db: db,
		tx: storecore.NewTransactor(db),
	}
}

// IngestClientContributions applies only the Clients rows of snapshot. Each
// node/client pair advances directional lifetime high-water marks; positive
// deltas are added to global lifetime and the current B-cycle totals in the
// same transaction. Other snapshot scopes are intentionally observations for
// other owners and are not written here.
func (r *ContributionRepository) IngestClientContributions(
	ctx context.Context,
	snapshot trafficcontract.TrafficContributionSnapshot,
) (controllertraffic.ContributionIngestResult, error) {
	if ctx == nil {
		return controllertraffic.ContributionIngestResult{}, derrors.Invalid(
			"client contribution input is invalid",
			operationContributionIngest,
			"phase", "context",
		)
	}
	if err := ctx.Err(); err != nil {
		return controllertraffic.ContributionIngestResult{}, derrors.New(
			CodeContributionIngestFailed,
			"client contribution ingest failed",
		).
			WithOp(operationContributionIngest).
			WithContext("phase", "context").
			WithWrap(err)
	}
	if snapshot.NodeID == "" || snapshot.Source == "" {
		return controllertraffic.ContributionIngestResult{}, derrors.Invalid(
			"client contribution input is invalid",
			operationContributionIngest,
			"phase", "snapshot",
		)
	}
	for _, client := range snapshot.Clients {
		if client.ScopeID == "" {
			return controllertraffic.ContributionIngestResult{}, derrors.Invalid(
				"client contribution input is invalid",
				operationContributionIngest,
				"phase", "client",
			)
		}
	}
	if r == nil || r.db == nil || r.tx == nil {
		return controllertraffic.ContributionIngestResult{}, derrors.Unavailable(
			"client contribution repository is unavailable",
			operationContributionIngest,
			"phase", "dependencies",
		)
	}

	receivedAt := time.Now().UTC()
	result := controllertraffic.ContributionIngestResult{
		NodeID:     snapshot.NodeID,
		ReceivedAt: receivedAt,
		Updates:    make([]controllertraffic.ClientContributionUpdate, 0),
	}
	if len(snapshot.Clients) == 0 {
		return result, nil
	}

	receivedAtRaw := receivedAt.Format(time.RFC3339Nano)
	phase := "transaction"
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		for _, client := range snapshot.Clients {
			phase = "recovery_basis"
			uplink, downlink, err := trafficcontract.ContributionCoordinates(snapshot, client)
			if err != nil {
				return err
			}
			phase = "watermark_read"
			watermark, found, err := readContributionWatermark(ctx, tx, snapshot.NodeID, client.ScopeID)
			if err != nil {
				return err
			}

			uplinkHighWatermark := uplink
			if found && watermark.UplinkHighWatermark > uplinkHighWatermark {
				uplinkHighWatermark = watermark.UplinkHighWatermark
			}
			downlinkHighWatermark := downlink
			if found && watermark.DownlinkHighWatermark > downlinkHighWatermark {
				downlinkHighWatermark = watermark.DownlinkHighWatermark
			}
			var uplinkDelta, downlinkDelta int64
			if !found || uplink > watermark.UplinkHighWatermark {
				uplinkDelta = uplink - watermark.UplinkHighWatermark
			}
			if !found || downlink > watermark.DownlinkHighWatermark {
				downlinkDelta = downlink - watermark.DownlinkHighWatermark
			}
			progressed := !found || uplinkDelta > 0 || downlinkDelta > 0
			if progressed {
				phase = "watermark_write"
				if err := writeContributionWatermark(
					ctx,
					tx,
					snapshot.NodeID,
					client.ScopeID,
					uplinkHighWatermark,
					downlinkHighWatermark,
					snapshot.Source,
					client.UpdatedAt.Format(time.RFC3339Nano),
					receivedAtRaw,
					found,
				); err != nil {
					return err
				}
			}
			if uplinkDelta == 0 && downlinkDelta == 0 {
				continue
			}

			phase = "usage_read"
			usage, usageFound, err := readClientTrafficUsage(ctx, tx, client.ScopeID)
			if err != nil {
				return err
			}
			usage.LifetimeUplink += uplinkDelta
			usage.LifetimeDownlink += downlinkDelta
			usage.CycleUplink += uplinkDelta
			usage.CycleDownlink += downlinkDelta

			phase = "usage_write"
			if err := writeClientTrafficUsage(ctx, tx, client.ScopeID, usage, receivedAtRaw, usageFound); err != nil {
				return err
			}
			phase = "history_write"
			if _, err := tx.ExecContext(ctx, `INSERT INTO client_contribution_history
                (node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at)
                VALUES(?,?,?,?,?,?,?)`, snapshot.NodeID, client.ScopeID, uplinkDelta, downlinkDelta, snapshot.Source,
				client.UpdatedAt.UTC().Format(controllertraffic.ClientContributionHistoryTimeLayout),
				receivedAt.Format(controllertraffic.ClientContributionHistoryTimeLayout)); err != nil {
				return err
			}
			result.Updates = append(result.Updates, controllertraffic.ClientContributionUpdate{
				ClientID:         client.ScopeID,
				UplinkDelta:      uplinkDelta,
				DownlinkDelta:    downlinkDelta,
				LifetimeUplink:   usage.LifetimeUplink,
				LifetimeDownlink: usage.LifetimeDownlink,
				CycleUplink:      usage.CycleUplink,
				CycleDownlink:    usage.CycleDownlink,
			})
		}
		return nil
	})
	if err != nil {
		return controllertraffic.ContributionIngestResult{}, derrors.New(
			CodeContributionIngestFailed,
			"client contribution ingest failed",
		).
			WithOp(operationContributionIngest).
			WithContext("phase", phase, "node_id", snapshot.NodeID).
			WithWrap(err)
	}
	return result, nil
}

type contributionWatermark struct {
	UplinkHighWatermark   int64
	DownlinkHighWatermark int64
}

func readContributionWatermark(ctx context.Context, tx *sql.Tx, nodeID, clientID string) (contributionWatermark, bool, error) {
	var watermark contributionWatermark
	err := tx.QueryRowContext(ctx, getContributionWatermarkSQL, nodeID, clientID).Scan(
		&watermark.UplinkHighWatermark,
		&watermark.DownlinkHighWatermark,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return contributionWatermark{}, false, nil
	}
	if err != nil {
		return contributionWatermark{}, false, err
	}
	return watermark, true, nil
}

func writeContributionWatermark(
	ctx context.Context,
	tx *sql.Tx,
	nodeID, clientID string,
	uplinkHighWatermark, downlinkHighWatermark int64,
	source, sourceUpdatedAt, receivedAt string,
	found bool,
) error {
	if found {
		_, err := tx.ExecContext(
			ctx,
			updateContributionWatermarkSQL,
			uplinkHighWatermark,
			downlinkHighWatermark,
			source,
			sourceUpdatedAt,
			receivedAt,
			nodeID,
			clientID,
		)
		return err
	}
	_, err := tx.ExecContext(
		ctx,
		insertContributionWatermarkSQL,
		nodeID,
		clientID,
		uplinkHighWatermark,
		downlinkHighWatermark,
		source,
		sourceUpdatedAt,
		receivedAt,
	)
	return err
}

type clientTrafficUsage struct {
	LifetimeUplink   int64
	LifetimeDownlink int64
	CycleUplink      int64
	CycleDownlink    int64
}

func readClientTrafficUsage(ctx context.Context, tx *sql.Tx, clientID string) (clientTrafficUsage, bool, error) {
	var usage clientTrafficUsage
	err := tx.QueryRowContext(ctx, getClientTrafficUsageSQL, clientID).Scan(
		&usage.LifetimeUplink,
		&usage.LifetimeDownlink,
		&usage.CycleUplink,
		&usage.CycleDownlink,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return clientTrafficUsage{}, false, nil
	}
	if err != nil {
		return clientTrafficUsage{}, false, err
	}
	return usage, true, nil
}

func writeClientTrafficUsage(ctx context.Context, tx *sql.Tx, clientID string, usage clientTrafficUsage, receivedAt string, found bool) error {
	if found {
		_, err := tx.ExecContext(
			ctx,
			updateClientTrafficUsageSQL,
			usage.LifetimeUplink,
			usage.LifetimeDownlink,
			usage.CycleUplink,
			usage.CycleDownlink,
			receivedAt,
			clientID,
		)
		return err
	}
	_, err := tx.ExecContext(
		ctx,
		insertClientTrafficUsageSQL,
		clientID,
		usage.LifetimeUplink,
		usage.LifetimeDownlink,
		usage.CycleUplink,
		usage.CycleDownlink,
		receivedAt,
	)
	return err
}
