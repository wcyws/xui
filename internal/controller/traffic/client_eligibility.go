package traffic

import (
	"context"
	"time"
)

type ClientEligibilityReason string

const (
	ClientEligibilityReasonDisabled       ClientEligibilityReason = "disabled"
	ClientEligibilityReasonExpired        ClientEligibilityReason = "expired"
	ClientEligibilityReasonQuotaExhausted ClientEligibilityReason = "quota_exhausted"
)

// ClientEligibility is the center's global Client B decision. It does not
// describe whether any Node has received or enforced that decision.
type ClientEligibility struct {
	ClientID  string
	Eligible  bool
	Reason    ClientEligibilityReason
	ExpiresAt *time.Time
}

type ClientPolicyReader interface {
	GetClientPolicy(context.Context, string) (GlobalClientPolicy, error)
}

// ClientEligibilityService reads the caller-owned policy and ledger providers.
// Their separate reads do not form an atomic snapshot.
type ClientEligibilityService struct {
	policy ClientPolicyReader
	ledger ClientLedgerReader
}

func NewClientEligibilityService(policy ClientPolicyReader, ledger ClientLedgerReader) *ClientEligibilityService {
	return &ClientEligibilityService{policy: policy, ledger: ledger}
}

func (s *ClientEligibilityService) GetClientEligibility(ctx context.Context, clientID string, now time.Time) (ClientEligibility, error) {
	policy, err := s.policy.GetClientPolicy(ctx, clientID)
	if err != nil {
		return ClientEligibility{}, err
	}
	ledger, err := s.ledger.GetClientLedger(ctx, clientID)
	if err != nil {
		return ClientEligibility{}, err
	}

	var cycleUplink, cycleDownlink int64
	if ledger.Usage != nil {
		cycleUplink = ledger.Usage.CycleUplink
		cycleDownlink = ledger.Usage.CycleDownlink
	}
	result := ClientEligibility{ClientID: clientID, Eligible: true, ExpiresAt: policy.ExpiresAt}
	switch {
	case !policy.Enabled:
		result.Eligible = false
		result.Reason = ClientEligibilityReasonDisabled
	case policy.ExpiresAt != nil && !now.Before(*policy.ExpiresAt):
		result.Eligible = false
		result.Reason = ClientEligibilityReasonExpired
	case cycleUplink >= policy.QuotaBytes || cycleDownlink >= policy.QuotaBytes-cycleUplink:
		result.Eligible = false
		result.Reason = ClientEligibilityReasonQuotaExhausted
	}
	return result, nil
}
