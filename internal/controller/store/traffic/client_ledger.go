package traffic

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	controllertraffic "github.com/wcyws/xui/internal/controller/traffic"
)

const (
	// CodeClientLedgerGetFailed identifies database, scan, and timestamp
	// parsing failures while reading one persisted Client B ledger.
	CodeClientLedgerGetFailed derrors.Code = "traffic.client_ledger_get_failed"
	operationClientLedgerGet               = "storetraffic.ContributionRepository.GetClientLedger"
)

const getClientLedgerSQL = `
WITH ledger_clients AS (
    SELECT client_id
    FROM client_traffic_usage
    WHERE client_id = ?
    UNION
    SELECT client_id
    FROM client_contribution_watermarks
    WHERE client_id = ?
)
SELECT
    u.lifetime_uplink,
    u.lifetime_downlink,
    u.cycle_uplink,
    u.cycle_downlink,
    u.received_at,
    w.node_id,
    w.uplink_high_watermark,
    w.downlink_high_watermark,
    w.source,
    w.source_updated_at,
    w.received_at
FROM ledger_clients
LEFT JOIN client_traffic_usage AS u ON u.client_id = ledger_clients.client_id
LEFT JOIN client_contribution_watermarks AS w ON w.client_id = ledger_clients.client_id
ORDER BY w.node_id`

// GetClientLedger reads the committed usage and watermark rows for one
// Client. It owns neither the database lifecycle nor a transaction; SQLite
// evaluates this single query against one committed view.
func (r *ContributionRepository) GetClientLedger(ctx context.Context, clientID string) (controllertraffic.ClientLedger, error) {
	if ctx == nil {
		return controllertraffic.ClientLedger{}, invalidClientLedgerError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, "context", err)
	}
	if clientID == "" || strings.TrimSpace(clientID) != clientID {
		return controllertraffic.ClientLedger{}, invalidClientLedgerError(clientID, "entity")
	}
	if r == nil || r.db == nil {
		return controllertraffic.ClientLedger{}, unavailableClientLedgerError(clientID)
	}

	rows, err := r.db.QueryContext(ctx, getClientLedgerSQL, clientID, clientID)
	if err != nil {
		return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, clientLedgerQueryFailurePhase(err), err)
	}
	defer rows.Close()

	ledger := controllertraffic.ClientLedger{
		ClientID:   clientID,
		Watermarks: make([]controllertraffic.ClientLedgerWatermark, 0),
	}
	usageFound := false
	for rows.Next() {
		var (
			lifetimeUplink   sql.NullInt64
			lifetimeDownlink sql.NullInt64
			cycleUplink      sql.NullInt64
			cycleDownlink    sql.NullInt64
			usageReceivedAt  sql.NullString
			nodeID           sql.NullString
			uplinkHigh       sql.NullInt64
			downlinkHigh     sql.NullInt64
			source           sql.NullString
			sourceUpdatedAt  sql.NullString
			receivedAt       sql.NullString
		)
		if err := rows.Scan(
			&lifetimeUplink,
			&lifetimeDownlink,
			&cycleUplink,
			&cycleDownlink,
			&usageReceivedAt,
			&nodeID,
			&uplinkHigh,
			&downlinkHigh,
			&source,
			&sourceUpdatedAt,
			&receivedAt,
		); err != nil {
			return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, "scan", err)
		}

		if usageReceivedAt.Valid {
			if !lifetimeUplink.Valid || !lifetimeDownlink.Valid || !cycleUplink.Valid || !cycleDownlink.Valid {
				return controllertraffic.ClientLedger{}, failedClientLedgerError(
					clientID,
					"scan",
					errors.New("client traffic usage row is incomplete"),
				)
			}
			if !usageFound {
				parsedReceivedAt, err := parseClientLedgerTime(usageReceivedAt.String)
				if err != nil {
					return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, "parse_usage_received_at", err)
				}
				ledger.Usage = &controllertraffic.ClientLedgerUsage{
					LifetimeUplink:   lifetimeUplink.Int64,
					LifetimeDownlink: lifetimeDownlink.Int64,
					CycleUplink:      cycleUplink.Int64,
					CycleDownlink:    cycleDownlink.Int64,
					ReceivedAt:       parsedReceivedAt,
				}
				usageFound = true
			}
		}

		if !nodeID.Valid {
			continue
		}
		if !uplinkHigh.Valid || !downlinkHigh.Valid || !source.Valid || !sourceUpdatedAt.Valid || !receivedAt.Valid {
			return controllertraffic.ClientLedger{}, failedClientLedgerError(
				clientID,
				"scan",
				errors.New("client contribution watermark row is incomplete"),
			)
		}
		sourceUpdatedAtValue, err := parseClientLedgerTime(sourceUpdatedAt.String)
		if err != nil {
			return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, "parse_watermark_source_updated_at", err)
		}
		receivedAtValue, err := parseClientLedgerTime(receivedAt.String)
		if err != nil {
			return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, "parse_watermark_received_at", err)
		}
		ledger.Watermarks = append(ledger.Watermarks, controllertraffic.ClientLedgerWatermark{
			NodeID:                nodeID.String,
			UplinkHighWatermark:   uplinkHigh.Int64,
			DownlinkHighWatermark: downlinkHigh.Int64,
			Source:                source.String,
			SourceUpdatedAt:       sourceUpdatedAtValue,
			ReceivedAt:            receivedAtValue,
		})
	}
	if err := rows.Err(); err != nil {
		return controllertraffic.ClientLedger{}, failedClientLedgerError(clientID, clientLedgerQueryFailurePhase(err), err)
	}
	return ledger, nil
}

func parseClientLedgerTime(raw string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func clientLedgerQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func invalidClientLedgerError(clientID, phase string) error {
	return derrors.New(derrors.CodeInvalid, "client ledger input is invalid").
		WithOp(operationClientLedgerGet).
		WithContext("phase", phase, "client_id", clientID)
}

func unavailableClientLedgerError(clientID string) error {
	return derrors.New(derrors.CodeUnavailable, "client ledger repository is unavailable").
		WithOp(operationClientLedgerGet).
		WithContext("phase", "dependencies", "client_id", clientID)
}

func failedClientLedgerError(clientID, phase string, cause error) error {
	return derrors.New(CodeClientLedgerGetFailed, "client ledger get failed").
		WithOp(operationClientLedgerGet).
		WithContext("phase", phase, "client_id", clientID).
		WithWrap(cause)
}
