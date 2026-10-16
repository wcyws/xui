package snapshots

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"reflect"
	"time"
)

func (r *Repository) ListProbeSelections(ctx context.Context, nodeID string) ([]telemetry.ProbeRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT version,selection,next_due,attempt_at,result FROM node_proxy_probes WHERE (? = '' OR node_id = ?) ORDER BY node_id,inbound_id`, nodeID, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return readProbeRows(rows)
}
func readProbeRows(rows *sql.Rows) ([]telemetry.ProbeRecord, error) {
	out := []telemetry.ProbeRecord{}
	for rows.Next() {
		var p telemetry.ProbeRecord
		var selection, result []byte
		var due string
		var attempt sql.NullString
		if err := rows.Scan(&p.Version, &selection, &due, &attempt, &result); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(selection, &p.Selection); err != nil {
			return nil, err
		}
		var err error
		p.NextDue, err = time.Parse(time.RFC3339Nano, due)
		if err != nil {
			return nil, err
		}
		if attempt.Valid {
			v, e := time.Parse(time.RFC3339Nano, attempt.String)
			if e != nil {
				return nil, e
			}
			p.AttemptAt = &v
		}
		if len(result) > 0 {
			if err := json.Unmarshal(result, &p.Result); err != nil {
				return nil, err
			}
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
func (r *Repository) ReplaceProbeSelections(ctx context.Context, nodeID string, selections []telemetry.ProbeSelection, now time.Time) ([]telemetry.ProbeRecord, error) {
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT version,selection,next_due,attempt_at,result FROM node_proxy_probes WHERE node_id=?`, nodeID)
		if err != nil {
			return err
		}
		old, err := readProbeRows(rows)
		rows.Close()
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM node_proxy_probes WHERE node_id=?`, nodeID); err != nil {
			return err
		}
		for i, sel := range selections {
			p := telemetry.ProbeRecord{Selection: sel, Version: uuid.NewString(), NextDue: now.Add(time.Duration(i) * telemetry.ProxyProbeSpacing)}
			for _, prev := range old {
				if reflect.DeepEqual(prev.Selection, sel) {
					p = prev
					break
				}
			}
			raw, err := json.Marshal(sel)
			if err != nil {
				return err
			}
			var result []byte
			var attempt any
			if p.Result != nil {
				result, err = json.Marshal(p.Result)
				if err != nil {
					return err
				}
			}
			if p.AttemptAt != nil {
				attempt = p.AttemptAt.UTC().Format(time.RFC3339Nano)
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO node_proxy_probes(node_id,inbound_id,version,selection,next_due,attempt_at,result) VALUES(?,?,?,?,?,?,?)`, nodeID, sel.InboundID, p.Version, raw, p.NextDue.UTC().Format(time.RFC3339Nano), attempt, result); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.ListProbeSelections(ctx, nodeID)
}
func (r *Repository) ClaimProbe(ctx context.Context, p telemetry.ProbeRecord, now time.Time, manual bool) (bool, error) {
	// Compare the exact read next_due rather than lexically comparing RFC3339 fractions.
	if !manual && p.NextDue.After(now) {
		return false, nil
	}
	result, err := r.db.ExecContext(ctx, `UPDATE node_proxy_probes SET attempt_at=?,next_due=?,result=NULL WHERE node_id=? AND inbound_id=? AND version=? AND next_due=?`, now.UTC().Format(time.RFC3339Nano), now.Add(telemetry.ProxyProbeInterval).UTC().Format(time.RFC3339Nano), p.Selection.NodeID, p.Selection.InboundID, p.Version, p.NextDue.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}
func (r *Repository) SaveProbeResult(ctx context.Context, result telemetry.ProbeResult) error {
	raw, err := json.Marshal(result)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE node_proxy_probes SET result=? WHERE node_id=? AND inbound_id=? AND version=? AND attempt_at=?`, raw, result.NodeID, result.InboundID, result.SelectionVersion, result.AttemptAt.UTC().Format(time.RFC3339Nano))
	return err
}
