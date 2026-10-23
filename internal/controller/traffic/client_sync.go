package traffic

import (
	"context"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
)

// ClientSyncAttempt is the last successfully registered attempt, not a policy
// version or a statement about current Node execution.
type ClientSyncAttempt struct {
	AttemptID      string                       `json:"attempt_id"`
	AttemptedAt    time.Time                    `json:"attempted_at"`
	Eligibility    *policy.ReceivedEligibility  `json:"eligibility"`
	TargetNodeIDs  []string                     `json:"target_node_ids"`
	Sync           *ClientEligibilitySyncResult `json:"sync"`
	SyncRecordedAt *time.Time                   `json:"sync_recorded_at"`
	SyncError      *PolicySyncError             `json:"sync_error"`
}
type ClientSyncRecorder interface {
	BeginClientSync(context.Context, string, ClientSyncAttempt) error
	FinishClientSync(context.Context, string, ClientSyncAttempt) error
}
type ClientSyncRepository interface {
	GetClientSyncAttempt(context.Context, string) (*ClientSyncAttempt, error)
}
type ClientSyncView struct {
	ClientID              string             `json:"client_id"`
	CenterB               CenterBObservation `json:"center_b"`
	CurrentTargetNodeIDs  []string           `json:"current_target_node_ids"`
	LastAttempt           *ClientSyncAttempt `json:"last_attempt"`
	EligibilityComparison string             `json:"eligibility_comparison"`
	TargetsComparison     string             `json:"targets_comparison"`
	ReadAt                time.Time          `json:"read_at"`
}
type ClientSyncReader struct {
	bindings    EligibilityNodeReader
	eligibility ClientEligibilityReader
	repository  ClientSyncRepository
}

func NewClientSyncReader(b EligibilityNodeReader, e ClientEligibilityReader, r ClientSyncRepository) *ClientSyncReader {
	return &ClientSyncReader{b, e, r}
}
func (r *ClientSyncReader) GetClientSync(ctx context.Context, id string) (ClientSyncView, error) {
	if id == "" {
		return ClientSyncView{}, derrors.Invalid("client id is required", "traffic.GetClientSync")
	}
	if r == nil || r.bindings == nil || r.eligibility == nil || r.repository == nil {
		return ClientSyncView{}, derrors.Unavailable("client synchronization reader is unavailable", "traffic.GetClientSync")
	}
	bindings, err := r.bindings.ListClientNodes(ctx, id)
	if err != nil {
		return ClientSyncView{}, err
	}
	now := time.Now().UTC()
	out := ClientSyncView{ClientID: id, CenterB: CenterBObservation{ReadAt: now}, CurrentTargetNodeIDs: clientSyncTargets(bindings), EligibilityComparison: "unknown", TargetsComparison: "unknown"}
	e, err := r.eligibility.GetClientEligibility(ctx, id, now)
	if err != nil {
		if !errors.Is(err, derrors.ErrNotFound) {
			return ClientSyncView{}, err
		}
		out.CenterB.UnknownReason = observationReason("client_policy_missing")
	} else {
		out.CenterB.Value = clientB(e.Eligible, string(e.Reason), e.ExpiresAt)
	}
	out.LastAttempt, err = r.repository.GetClientSyncAttempt(ctx, id)
	if err != nil {
		return ClientSyncView{}, err
	}
	if a := out.LastAttempt; a != nil {
		if a.Eligibility != nil && out.CenterB.Value != nil {
			out.EligibilityComparison = "different"
			if sameClientB(*clientB(a.Eligibility.Eligible, a.Eligibility.Reason, a.Eligibility.ExpiresAt), *out.CenterB.Value) {
				out.EligibilityComparison = "same"
			}
		}
		if a.TargetNodeIDs != nil {
			out.TargetsComparison = "different"
			if sameClientSyncTargets(a.TargetNodeIDs, out.CurrentTargetNodeIDs) {
				out.TargetsComparison = "same"
			}
		}
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}
func clientSyncTargets(bindings []ClientNodeView) []string {
	ids := make([]string, 0, len(bindings))
	seen := map[string]bool{}
	for _, b := range bindings {
		id := b.Binding.NodeID
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	return ids
}
func sameClientSyncTargets(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]bool{}
	for _, id := range a {
		seen[id] = true
	}
	for _, id := range b {
		if !seen[id] {
			return false
		}
	}
	return true
}
