package traffic

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	domain "github.com/wcyws/xui/internal/controller/traffic"
)

func (r *Repository) ListClientCycleCandidates(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT p.client_id FROM client_quota_policies p JOIN clients c ON c.id=p.client_id WHERE p.reset_policy IS NOT NULL ORDER BY p.client_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (r *Repository) GetClientCycleProgressTx(ctx context.Context, tx *sql.Tx, id string) (domain.ClientCycleProgress, error) {
	var p domain.ClientCycleProgress
	var next string
	var last, committed sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT progress_plan_id,next_reset_at,last_reset_at,last_committed_at FROM client_cycle_state WHERE client_id=?`, id).Scan(&p.PlanID, &next, &last, &committed)
	if err != nil {
		return p, err
	}
	p.NextResetAt, err = time.Parse(time.RFC3339Nano, next)
	if err != nil {
		return p, err
	}
	p.LastResetAt, err = cycleTime(last)
	if err != nil {
		return p, err
	}
	p.LastCommittedAt, err = cycleTime(committed)
	return p, err
}
func cycleTime(raw sql.NullString) (*time.Time, error) {
	if !raw.Valid {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, raw.String)
	if err != nil {
		return nil, err
	}
	if t.IsZero() {
		return nil, errors.New("client cycle time must be an occurred UTC fact")
	}
	_, offset := t.Zone()
	if offset != 0 {
		return nil, errors.New("client cycle time must be UTC")
	}
	t = t.UTC()
	return &t, nil
}
func (r *Repository) CommitClientCycleTx(ctx context.Context, tx *sql.Tx, c *domain.ClientCycle, next time.Time) error {
	res, err := tx.ExecContext(ctx, `UPDATE client_traffic_usage SET cycle_uplink=0,cycle_downlink=0 WHERE client_id=?`, c.ClientID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	c.UsagePresent = n > 0
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE client_cycle_state SET next_reset_at=?,last_reset_at=?,last_committed_at=?,last_cycle=?,last_failure=NULL WHERE client_id=? AND progress_plan_id=?`, next.Format(time.RFC3339Nano), c.ResetAt.Format(time.RFC3339Nano), c.CommittedAt.Format(time.RFC3339Nano), string(raw), c.ClientID, c.PlanID)
	return err
}
func (r *Repository) RecordClientCycleReceipt(ctx context.Context, c domain.ClientCycle) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE client_cycle_state SET last_cycle=? WHERE client_id=? AND json_extract(last_cycle,'$.plan_id')=? AND json_extract(last_cycle,'$.reset_at')=?`, string(raw), c.ClientID, c.PlanID, c.ResetAt.Format(time.RFC3339Nano))
	return err
}
func (r *Repository) RecordClientCycleFailure(ctx context.Context, f domain.ClientCycleFailure) error {
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	// A late completion cannot replace a newer cycle or a different plan's failure.
	_, err = r.db.ExecContext(ctx, `UPDATE client_cycle_state SET last_failure=? WHERE client_id=? AND progress_plan_id=? AND (last_reset_at IS NULL OR julianday(last_reset_at)<=julianday(?))`, string(raw), f.ClientID, f.PlanID, f.ResetAt.Format(time.RFC3339Nano))
	return err
}
func (r *Repository) GetClientCycle(ctx context.Context, id string) (domain.ClientCycleView, error) {
	var out domain.ClientCycleView
	var active, recent, plan, next, last, committed, cycle, failure sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT c.id,p.reset_policy,p.recent_reset_policy,s.progress_plan_id,s.next_reset_at,s.last_reset_at,s.last_committed_at,s.last_cycle,s.last_failure FROM clients c LEFT JOIN client_quota_policies p ON p.client_id=c.id LEFT JOIN client_cycle_state s ON s.client_id=c.id WHERE c.id=?`, id).Scan(&out.ClientID, &active, &recent, &plan, &next, &last, &committed, &cycle, &failure)
	if errors.Is(err, sql.ErrNoRows) {
		return out, derrors.NotFound("client was not found", "GetClientCycle").WithWrap(err)
	}
	if err != nil {
		return out, err
	}
	if recent.Valid {
		var p policy.FixedResetPolicy
		if err = json.Unmarshal([]byte(recent.String), &p); err != nil {
			return domain.ClientCycleView{}, err
		}
		if next.Valid {
			n, err := cycleTime(next)
			if err != nil {
				return domain.ClientCycleView{}, err
			}
			due, ok := p.LatestDue(*n)
			if !ok || !due.Equal(*n) {
				return domain.ClientCycleView{}, errors.New("client cycle next boundary association mismatch")
			}
		}
		if last.Valid {
			l, err := cycleTime(last)
			if err != nil {
				return domain.ClientCycleView{}, err
			}
			due, ok := p.LatestDue(*l)
			if !ok || !due.Equal(*l) {
				return domain.ClientCycleView{}, errors.New("client cycle last boundary association mismatch")
			}
		}
		v := p.ID()
		out.RecentPlanID = &v
		if !plan.Valid || plan.String != v {
			return domain.ClientCycleView{}, errors.New("client cycle progress association mismatch")
		}
	}
	if active.Valid {
		var p policy.FixedResetPolicy
		if err = json.Unmarshal([]byte(active.String), &p); err != nil {
			return domain.ClientCycleView{}, err
		}
		out.ResetPolicy = &p
		v := p.ID()
		out.PlanID = &v
		if out.RecentPlanID == nil || v != *out.RecentPlanID {
			return domain.ClientCycleView{}, errors.New("client cycle active association mismatch")
		}
		out.NextResetAt, err = cycleTime(next)
		if err != nil {
			return domain.ClientCycleView{}, err
		}
	}
	out.LastResetAt, err = cycleTime(last)
	if err != nil {
		return domain.ClientCycleView{}, err
	}
	out.LastCommittedAt, err = cycleTime(committed)
	if err != nil {
		return domain.ClientCycleView{}, err
	}
	if cycle.Valid {
		var c domain.ClientCycle
		if err = decodeClientCycle([]byte(cycle.String), &c, id); err != nil {
			return domain.ClientCycleView{}, err
		}

		out.LastCycle = &c
	}
	if failure.Valid {
		var f domain.ClientCycleFailure
		if err = decodeClientCycleFailure([]byte(failure.String), &f, id); err != nil {
			return domain.ClientCycleView{}, err
		}

		out.LastFailure = &f
	}
	if recent.Valid != plan.Valid || recent.Valid != next.Valid || (out.LastResetAt == nil) != (out.LastCommittedAt == nil) {
		return domain.ClientCycleView{}, errors.New("incomplete client cycle progress")
	}
	if out.LastResetAt != nil && (out.LastResetAt.IsZero() || out.LastCommittedAt.IsZero() || out.LastCommittedAt.Before(*out.LastResetAt) || out.LastCycle == nil || out.LastCycle.PlanID != plan.String || !out.LastCycle.ResetAt.Equal(*out.LastResetAt) || !out.LastCycle.CommittedAt.Equal(*out.LastCommittedAt)) {
		return domain.ClientCycleView{}, errors.New("client cycle committed progress association mismatch")
	}
	if out.NextResetAt != nil && out.NextResetAt.IsZero() {
		return domain.ClientCycleView{}, errors.New("client cycle next boundary required")
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}

// Stored public facts must retain their required fields and the exact targets
// of that synchronization. Decoder errors are returned intact to the HTTP writer.
func decodeClientCycle(raw []byte, c *domain.ClientCycle, id string) error {
	fields, err := policy.StrictObject(raw, "client_id", "plan_id", "reset_at", "committed_at", "usage_present", "sync", "sync_recorded_at", "sync_error")
	if err != nil {
		return err
	}
	if len(fields) != 8 {
		return errors.New("incomplete client cycle result")
	}
	for _, key := range []string{"client_id", "plan_id", "reset_at", "committed_at", "usage_present"} {
		if bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) {
			return errors.New("null client cycle fact")
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(c); err != nil {
		return err
	}
	if c.ClientID != id || !cyclePlanID(c.PlanID) || c.ResetAt.IsZero() || c.CommittedAt.IsZero() || c.CommittedAt.Before(c.ResetAt) {
		return errors.New("client cycle identity/boundary association mismatch")
	}
	if c.Sync == nil {
		if c.SyncRecordedAt != nil || c.SyncError != nil {
			return errors.New("receipt facts without synchronization")
		}
		return nil
	}
	if c.SyncRecordedAt == nil || c.SyncRecordedAt.IsZero() || c.SyncRecordedAt.Before(c.CommittedAt) {
		return errors.New("synchronization recording time required")
	}
	if c.SyncError != nil && (c.SyncError.Code != "traffic.client_cycle_sync_failed" || c.SyncError.Message != "client cycle synchronization failed") {
		return errors.New("invalid cycle synchronization error")
	}
	return decodeClientSyncResult(fields["sync"], c.Sync, id)
}

// decodeClientSyncResult shares the original safe receipt decoder and exact
// Node/Client/content association with ordinary synchronization readback.
func decodeClientSyncResult(raw []byte, sync *domain.ClientEligibilitySyncResult, id string) error {
	sf, err := policy.StrictObject(raw, "client_id", "policy_id", "nodes", "failure_phase")
	if err != nil {
		return err
	}
	if len(sf) < 3 || sf["client_id"] == nil || sf["policy_id"] == nil || sf["nodes"] == nil || sync.ClientID != id || sync.Nodes == nil {
		return errors.New("incomplete client cycle synchronization")
	}
	switch sync.FailurePhase {
	case "", "eligibility", "bindings", "synchronize":
	default:
		return errors.New("invalid cycle synchronization phase")
	}
	if sync.FailurePhase != "eligibility" && !cyclePlanID(sync.PolicyID) {
		return errors.New("synchronization content ID required")
	}
	var nodes []json.RawMessage
	if err = json.Unmarshal(sf["nodes"], &nodes); err != nil {
		return err
	}
	for i, n := range sync.Nodes {
		nf, err := policy.StrictObject(nodes[i], "node_id", "received", "transport_error")
		if err != nil {
			return err
		}
		if nf["node_id"] == nil || nf["received"] == nil || n.NodeID == "" || n.TransportError != "" && n.TransportError != "eligibility.protocol_failed" && n.TransportError != "eligibility.transport_failed" {
			return errors.New("invalid synchronization Node fact")
		}
		if n.Received == nil {
			if n.TransportError == "" {
				return errors.New("missing synchronization Node receipt")
			}
			continue
		}
		r := n.Received
		switch r.FailurePhase {
		case "", "owner", "save", "source", "unavailable", "collection", "pairing", "evaluate", "enforcement", "recovery":
		default:
			return errors.New("invalid synchronization receipt phase")
		}
		rf, err := policy.StrictObject(nf["received"], "node_id", "client_id", "policy_id", "saved", "applicability", "execution", "enforcement", "recovery", "failure_phase")
		if err != nil {
			return err
		}
		if len(rf) != 9 {
			return errors.New("incomplete synchronization receipt")
		}
		for _, key := range []string{"node_id", "client_id", "policy_id", "saved", "applicability", "execution", "failure_phase"} {
			if bytes.Equal(bytes.TrimSpace(rf[key]), []byte("null")) {
				return errors.New("null synchronization receipt fact")
			}
		}
		if r.Enforcement != nil {
			if err = checkCycleEnforcementShape(rf["enforcement"]); err != nil {
				return err
			}
		}
		if r.Recovery != nil {
			switch r.Recovery.FailurePhase {
			case "", "input", "source", "evaluate", "install", "enforcement":
			default:
				return errors.New("invalid synchronization recovery phase")
			}
			re, err := policy.StrictObject(rf["recovery"], "restored", "enforcement", "failure_phase")
			if err != nil {
				return err
			}
			if bytes.Equal(bytes.TrimSpace(re["restored"]), []byte("null")) || bytes.Equal(bytes.TrimSpace(re["failure_phase"]), []byte("null")) {
				return errors.New("null synchronization recovery fact")
			}
			if len(re) != 3 {
				return errors.New("incomplete synchronization recovery")
			}
			if r.Recovery.Enforcement != nil {
				if err = checkCycleEnforcementShape(re["enforcement"]); err != nil {
					return err
				}
			}
		}

		if r.NodeID != n.NodeID || r.ClientID != id || r.PolicyID != sync.PolicyID {
			return errors.New("synchronization receipt target/content mismatch")
		}
		switch r.Applicability {
		case "applicable", "not_applicable", "unknown":
		default:
			return errors.New("invalid receipt applicability")
		}
		switch r.Execution {
		case "complete", "not_applicable", "unavailable", "partial", "error":
		default:
			return errors.New("invalid receipt execution")
		}
		if err = checkCycleEnforcement(r.Enforcement, n.NodeID, id); err != nil {
			return err
		}
		if r.Recovery != nil {
			if err = checkCycleEnforcement(r.Recovery.Enforcement, n.NodeID, id); err != nil {
				return err
			}
		}
		if r.Execution == "complete" && (!r.Saved || r.Applicability != "applicable" || r.FailurePhase != "" || r.Enforcement == nil || !r.Enforcement.Complete || r.Enforcement.CoreBootID == "") {
			return errors.New("incomplete successful synchronization receipt")
		}
		if r.Execution == "not_applicable" && (!r.Saved || r.Applicability != "not_applicable" || r.Enforcement != nil || r.FailurePhase != "") {
			return errors.New("invalid not-applicable synchronization receipt")
		}
	}
	return nil
}
func checkCycleEnforcement(e *policy.EligibilityEnforcement, node, id string) error {
	if e == nil {
		return nil
	}
	if e.NodeID != node || e.RevisionID == "" || e.CoreType != coreversions.Xray && e.CoreType != coreversions.SingBox || e.Actions == nil || e.Recorded == nil {
		return errors.New("synchronization enforcement association mismatch")
	}
	for _, a := range e.Actions {
		switch a.Kind {
		case "add_vless_user", "remove_vless_user":
			if a.InboundID == "" || a.ClientID == "" {
				return errors.New("incomplete synchronization user action")
			}
		case "remove_inbound":
			if a.InboundID == "" {
				return errors.New("incomplete synchronization inbound action")
			}
		case "replace_hysteria_users", "restart_active":
		default:
			return errors.New("invalid synchronization action")
		}
	}
	for _, r := range e.Recorded {
		switch r.Reason {
		case "", "disabled", "expired", "quota_exhausted", "node_quota", "parent_disabled", "no_members":
		default:
			return errors.New("invalid synchronization record reason")
		}
		switch r.Scope.Type {
		case "node":
			if r.Scope.ID != node {
				return errors.New("synchronization Node record mismatch")
			}
		case "client", "inbound":
			if r.Scope.ID == "" {
				return errors.New("incomplete synchronization scope")
			}
		default:
			return errors.New("invalid synchronization scope")
		}
	}
	return nil
}
func cyclePlanID(id string) bool {
	raw, err := hex.DecodeString(id)
	return err == nil && len(raw) == 32 && id == hex.EncodeToString(raw)
}
func decodeClientCycleFailure(raw []byte, f *domain.ClientCycleFailure, id string) error {
	fields, err := policy.StrictObject(raw, "client_id", "plan_id", "reset_at", "attempted_at", "reset_committed", "phase", "code")
	if err != nil {
		return err
	}
	if len(fields) != 7 {
		return errors.New("incomplete client cycle failure")
	}
	if err = json.Unmarshal(raw, f); err != nil {
		return err
	}
	if f.ClientID != id || !cyclePlanID(f.PlanID) || f.ResetAt.IsZero() || f.AttemptedAt.IsZero() || f.AttemptedAt.Before(f.ResetAt) {
		return errors.New("client cycle failure identity/boundary mismatch")
	}
	switch f.Phase {
	case "reset", "sync", "receipt":
	default:
		return errors.New("invalid client cycle failure phase")
	}
	if f.Code != "traffic.client_cycle_"+f.Phase+"_failed" || f.Phase != "reset" && (f.ResetCommitted == nil || !*f.ResetCommitted) {
		return errors.New("invalid client cycle failure commit/code")
	}
	return nil
}

func checkCycleEnforcementShape(raw []byte) error {
	fields, err := policy.StrictObject(raw, "node_id", "revision_id", "core_type", "core_boot_id", "complete", "core_rebuilt", "config_replaced", "actions", "recorded")
	if err != nil {
		return err
	}
	if len(fields) != 9 {
		return errors.New("incomplete synchronization enforcement")
	}
	for _, v := range fields {
		if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return errors.New("null synchronization enforcement fact")
		}
	}
	return nil
}
