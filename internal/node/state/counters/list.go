package counters

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// EventCounterRepoList identifies the read traffic counter list operation
	// in Node state diagnostics.
	EventCounterRepoList = "COUNTER_REPO_LIST"
	// CodeCounterRepoListFailed identifies query, scan, iteration, and
	// timestamp parse failures while reading traffic counters.
	CodeCounterRepoListFailed derrors.Code = "node.counter_repo_list_failed"
	operationListCounter                   = "counters.CounterRepo.List"
)

// CounterFilter contains the optional exact scope filters for List.
type CounterFilter struct {
	ScopeType string
	ScopeID   string
}

const selectCounterListSQL = `
SELECT
    scope_type,
    scope_id,
    uplink_total,
    downlink_total,
    cycle_usage,
    last_raw_uplink,
    last_raw_downlink,
    xray_boot_id,
    updated_at
FROM traffic_counters`

// List reads all persisted traffic counters matching filter from the
// caller-owned, already-open and migrated Node state database.
func (r *CounterRepo) List(filter CounterFilter) ([]TrafficCounter, error) {
	if r == nil {
		return nil, counterRepoListFailure(filter, "dependencies", errors.New("counter repository must not be nil"))
	}
	if r.db == nil {
		return nil, counterRepoListFailure(filter, "dependencies", errors.New("database must not be nil"))
	}

	query, args := buildCounterListQuery(filter)
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, counterRepoListFailure(filter, "query", err)
	}
	defer rows.Close()

	items := make([]TrafficCounter, 0)
	for rows.Next() {
		var (
			counter      TrafficCounter
			scopeType    string
			scopeID      string
			xrayBootID   string
			updatedAtRaw string
		)
		if err := rows.Scan(
			&scopeType,
			&scopeID,
			&counter.UplinkTotal,
			&counter.DownlinkTotal,
			&counter.CycleUsage,
			&counter.LastRawUplink,
			&counter.LastRawDownlink,
			&xrayBootID,
			&updatedAtRaw,
		); err != nil {
			_ = rows.Close()
			return nil, counterRepoListFailure(filter, "scan", err)
		}

		counter.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, counterRepoListFailure(filter, "parse_updated_at", err)
		}
		counter.Scope = TrafficScope{Type: scopeType, ID: scopeID}
		counter.XrayBootID = xrayBootID
		items = append(items, counter)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, counterRepoListFailure(filter, "rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, counterRepoListFailure(filter, "rows", err)
	}

	slog.Debug(
		EventCounterRepoList,
		"op", operationListCounter,
		"scope_type", filter.ScopeType,
		"scope_id", filter.ScopeID,
	)
	return items, nil
}

func buildCounterListQuery(filter CounterFilter) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if filter.ScopeType != "" {
		clauses = append(clauses, "scope_type = ?")
		args = append(args, filter.ScopeType)
	}
	if filter.ScopeID != "" {
		clauses = append(clauses, "scope_id = ?")
		args = append(args, filter.ScopeID)
	}

	query := selectCounterListSQL
	if len(clauses) > 0 {
		query += "\nWHERE " + strings.Join(clauses, " AND ")
	}
	query += "\nORDER BY scope_type ASC, scope_id ASC"
	return query, args
}

func counterRepoListFailure(filter CounterFilter, phase string, cause error) error {
	return derrors.New(CodeCounterRepoListFailed, "traffic counter list failed").
		WithOp(operationListCounter).
		WithContext(
			"event", EventCounterRepoList,
			"phase", phase,
			"scope_type", filter.ScopeType,
			"scope_id", filter.ScopeID,
		).
		WithWrap(cause)
}
