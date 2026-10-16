package snapshots

import (
	"context"
	"fmt"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/telemetry"
)

// InsertTrafficSample appends one real reception without deduplication or
// modifying latest, readiness or the contribution ledger.
func (r *Repository) InsertTrafficSample(ctx context.Context, sample telemetry.SavedNodeObservation) error {
	if r == nil || r.db == nil {
		return derrors.Unavailable("traffic history unavailable", "snapshots.InsertTrafficSample")
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO node_traffic_history(node_id,received_at,raw) VALUES(?,?,?)`, sample.NodeID, sample.ReceivedAt.UTC().Format(telemetry.TrafficHistoryTimeLayout), sample.Raw)
	if err != nil {
		return fmt.Errorf("append node traffic history: %w", err)
	}
	return nil
}

// QueryTraffic fixes an initial sample-ID ceiling, then reads a stable keyset.
// Later receptions, including backdated inserts, cannot enter its continuation.
func (r *Repository) QueryTraffic(ctx context.Context, nodeID string, q telemetry.TrafficRange) (telemetry.TrafficPage, error) {
	if r == nil || r.db == nil {
		return telemetry.TrafficPage{}, derrors.Unavailable("traffic history unavailable", "snapshots.QueryTraffic")
	}
	from, to := q.From.UTC().Format(telemetry.TrafficHistoryTimeLayout), q.To.UTC().Format(telemetry.TrafficHistoryTimeLayout)
	var upper int64
	if q.UpperID == nil {
		if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(sample_id),0) FROM node_traffic_history WHERE node_id=? AND received_at>=? AND received_at<?`, nodeID, from, to).Scan(&upper); err != nil {
			return telemetry.TrafficPage{}, fmt.Errorf("read traffic history ceiling: %w", err)
		}
	} else {
		upper = *q.UpperID
	}
	sql := `SELECT sample_id,received_at,raw FROM node_traffic_history WHERE node_id=? AND received_at>=? AND received_at<? AND sample_id<=?`
	args := []any{nodeID, from, to, upper}
	if q.After != nil {
		sql += ` AND (received_at>? OR (received_at=? AND sample_id>?))`
		at := q.After.ReceivedAt.UTC().Format(telemetry.TrafficHistoryTimeLayout)
		args = append(args, at, at, q.After.SampleID)
	}
	sql += ` ORDER BY received_at,sample_id LIMIT ?`
	args = append(args, q.Limit+1)
	rows, err := r.db.QueryContext(ctx, sql, args...)
	if err != nil {
		return telemetry.TrafficPage{}, fmt.Errorf("query node traffic history: %w", err)
	}
	defer rows.Close()
	page := telemetry.TrafficPage{Samples: []telemetry.TrafficSample{}, UpperID: upper}
	for rows.Next() {
		sample := telemetry.TrafficSample{SavedNodeObservation: telemetry.SavedNodeObservation{NodeID: nodeID}}
		var at string
		if err := rows.Scan(&sample.SampleID, &at, &sample.Raw); err != nil {
			return telemetry.TrafficPage{}, err
		}
		sample.ReceivedAt, err = time.Parse(telemetry.TrafficHistoryTimeLayout, at)
		if err != nil {
			return telemetry.TrafficPage{}, fmt.Errorf("read traffic history time: %w", err)
		}
		page.Samples = append(page.Samples, sample)
	}
	if err := rows.Err(); err != nil {
		return telemetry.TrafficPage{}, err
	}
	if len(page.Samples) > q.Limit {
		page.Samples = page.Samples[:q.Limit]
		last := page.Samples[len(page.Samples)-1]
		page.Next = &telemetry.TrafficPosition{ReceivedAt: last.ReceivedAt, SampleID: last.SampleID}
	}
	return page, nil
}
