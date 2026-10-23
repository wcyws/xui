package traffic

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domain "github.com/wcyws/xui/internal/controller/traffic"
)

func (r *Repository) BeginClientSync(ctx context.Context, id string, a domain.ClientSyncAttempt) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	// Successful SQLite statement completion defines registration order. There is
	// no transaction or lock held over the original Node command loop.
	_, err = r.db.ExecContext(ctx, `INSERT INTO client_sync_state(client_id,attempt_id,attempt) VALUES (?,?,?) ON CONFLICT(client_id) DO UPDATE SET attempt_id=excluded.attempt_id,attempt=excluded.attempt`, id, a.AttemptID, string(raw))
	return err
}
func (r *Repository) FinishClientSync(ctx context.Context, id string, a domain.ClientSyncAttempt) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	// Zero matched rows is a superseded attempt, not a storage failure.
	_, err = r.db.ExecContext(ctx, `UPDATE client_sync_state SET attempt=? WHERE client_id=? AND attempt_id=?`, string(raw), id, a.AttemptID)
	return err
}
func (r *Repository) GetClientSyncAttempt(ctx context.Context, id string) (*domain.ClientSyncAttempt, error) {
	var token, raw string
	err := r.db.QueryRowContext(ctx, `SELECT attempt_id,attempt FROM client_sync_state WHERE client_id=?`, id).Scan(&token, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var a domain.ClientSyncAttempt
	if err = decodeClientSyncAttempt([]byte(raw), &a, id, token); err != nil {
		return nil, err
	}
	return &a, nil
}
func decodeClientSyncAttempt(raw []byte, a *domain.ClientSyncAttempt, id, token string) error {
	fields, err := policy.StrictObject(raw, "attempt_id", "attempted_at", "eligibility", "target_node_ids", "sync", "sync_recorded_at", "sync_error")
	if err != nil {
		return err
	}
	if len(fields) != 7 {
		return errors.New("incomplete client synchronization attempt")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(a); err != nil {
		return err
	}
	if a.AttemptID == "" || a.AttemptID != token {
		return errors.New("client synchronization attempt association mismatch")
	}
	at, err := cycleTime(sql.NullString{String: a.AttemptedAt.Format(time.RFC3339Nano), Valid: true})
	if err != nil {
		return err
	}
	a.AttemptedAt = *at
	if a.Eligibility != nil {
		e, err := policy.DecodeReceivedEligibility(fields["eligibility"])
		if err != nil {
			return err
		}
		if e.ClientID != id {
			return errors.New("client synchronization eligibility target mismatch")
		}
		a.Eligibility = &e
	}
	targets := map[string]bool{}
	for _, node := range a.TargetNodeIDs {
		if node == "" || targets[node] {
			return errors.New("invalid client synchronization targets")
		}
		targets[node] = true
	}
	if a.Eligibility == nil && a.TargetNodeIDs != nil {
		return errors.New("known targets without synchronization eligibility")
	}
	if a.Sync == nil {
		if a.SyncRecordedAt != nil || a.SyncError != nil {
			return errors.New("client synchronization facts without result")
		}
		return nil
	}
	if a.SyncRecordedAt == nil || a.SyncRecordedAt.Before(a.AttemptedAt) {
		return errors.New("client synchronization record time required")
	}
	if _, err = cycleTime(sql.NullString{String: a.SyncRecordedAt.Format(time.RFC3339Nano), Valid: true}); err != nil {
		return err
	}
	if a.SyncError != nil && (a.SyncError.Code != "traffic.policy_sync_failed" || a.SyncError.Message != "policy synchronization failed") {
		return errors.New("invalid client synchronization error")
	}
	if err = decodeClientSyncResult(fields["sync"], a.Sync, id); err != nil {
		return err
	}
	if a.Eligibility == nil {
		if a.Sync.PolicyID != "" || a.Sync.FailurePhase != "eligibility" || a.TargetNodeIDs != nil || len(a.Sync.Nodes) != 0 {
			return errors.New("unknown synchronization input association mismatch")
		}
	} else {
		if a.Sync.PolicyID != a.Eligibility.PolicyID {
			return errors.New("synchronization eligibility content mismatch")
		}
		if a.TargetNodeIDs == nil {
			if a.Sync.FailurePhase != "bindings" || len(a.Sync.Nodes) != 0 {
				return errors.New("unknown synchronization targets association mismatch")
			}
		} else {
			if a.Sync.FailurePhase != "" && a.Sync.FailurePhase != "synchronize" {
				return errors.New("synchronization target phase mismatch")
			}
			if len(a.Sync.Nodes) != len(targets) {
				return errors.New("incomplete synchronization target results")
			}
			seen := map[string]bool{}
			for _, n := range a.Sync.Nodes {
				if !targets[n.NodeID] || seen[n.NodeID] {
					return errors.New("synchronization target result mismatch")
				}
				seen[n.NodeID] = true
			}
		}
	}
	return nil
}
