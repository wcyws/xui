package traffic

import (
	"context"
	"fmt"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domain "github.com/wcyws/xui/internal/controller/traffic"
	migrations "github.com/wcyws/xui/migrations/controller/traffic"
)

// QueryClientContributionHistory reads only committed positive bookings and
// the existing migration metadata. It does not consult current identities.
func (r *ContributionRepository) QueryClientContributionHistory(ctx context.Context, q domain.ClientContributionHistoryRange) (domain.ClientContributionHistoryPage, error) {
	if !q.From.Before(q.To) || q.Limit < 1 || q.Limit > 500 {
		return domain.ClientContributionHistoryPage{}, derrors.New(derrors.CodeInvalid, "invalid client contribution history range")
	}
	if r == nil || r.db == nil {
		return domain.ClientContributionHistoryPage{}, derrors.Unavailable("client contribution history unavailable", "traffic.QueryClientContributionHistory")
	}
	fail := func(cause error) (domain.ClientContributionHistoryPage, error) {
		return domain.ClientContributionHistoryPage{}, fmt.Errorf("read client contribution history: %w", cause)
	}
	var migrationAt string
	if err := r.db.QueryRowContext(ctx, `SELECT applied_at FROM schema_migrations WHERE version=? AND name=?`, migrations.ClientContributionHistoryMigrationVersion, migrations.ClientContributionHistoryMigrationName).Scan(&migrationAt); err != nil {
		return fail(err)
	}
	migrated, err := time.Parse("2006-01-02 15:04:05", migrationAt)
	if err != nil {
		return fail(err)
	}
	from, to := q.From.UTC().Format(domain.ClientContributionHistoryTimeLayout), q.To.UTC().Format(domain.ClientContributionHistoryTimeLayout)
	var upper int64
	if q.UpperID == nil {
		if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(event_id),0) FROM client_contribution_history WHERE received_at>=? AND received_at<?`, from, to).Scan(&upper); err != nil {
			return fail(err)
		}
	} else {
		upper = *q.UpperID
	}
	query := `SELECT event_id,node_id,client_id,uplink_delta,downlink_delta,source,source_updated_at,received_at FROM client_contribution_history WHERE received_at>=? AND received_at<? AND event_id<=?`
	args := []any{from, to, upper}
	if q.After != nil {
		query += ` AND (received_at>? OR (received_at=? AND event_id>?))`
		at := q.After.ReceivedAt.UTC().Format(domain.ClientContributionHistoryTimeLayout)
		args = append(args, at, at, q.After.EventID)
	}
	query += ` ORDER BY received_at,event_id LIMIT ?`
	args = append(args, q.Limit+1)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return fail(err)
	}
	defer rows.Close()
	page := domain.ClientContributionHistoryPage{Events: []domain.ClientContributionEvent{}, UpperID: upper, HistoryMigrationAt: migrated}
	for rows.Next() {
		var event domain.ClientContributionEvent
		var sourceAt, receivedAt string
		if err := rows.Scan(&event.EventID, &event.NodeID, &event.ClientID, &event.UplinkDelta, &event.DownlinkDelta, &event.Source, &sourceAt, &receivedAt); err != nil {
			return fail(err)
		}
		event.SourceUpdatedAt, err = time.Parse(domain.ClientContributionHistoryTimeLayout, sourceAt)
		if err != nil {
			return fail(err)
		}
		event.ReceivedAt, err = time.Parse(domain.ClientContributionHistoryTimeLayout, receivedAt)
		if err != nil {
			return fail(err)
		}
		page.Events = append(page.Events, event)
	}
	if err := rows.Err(); err != nil {
		return fail(err)
	}
	if len(page.Events) > q.Limit {
		page.Events = page.Events[:q.Limit]
		last := page.Events[len(page.Events)-1]
		page.Next = &domain.ClientContributionHistoryPosition{ReceivedAt: last.ReceivedAt, EventID: last.EventID}
	}
	return page, nil
}
