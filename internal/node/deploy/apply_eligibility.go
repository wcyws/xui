package deploy

import (
	"github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"github.com/wcyws/xui/internal/node/quota"
)

// EligibilityApplyResult retains the real Node-only receipts and their binding.
// The IPC adapter exposes only the explicitly safe shared DTO.
type EligibilityApplyResult struct {
	Request       trafficpolicy.EligibilityRequest
	Saved         bool
	Applicability string
	Execution     string
	CoreType      string
	Enforcement   *quota.ApplyReport
	Recovery      *ConfirmedConfigRecoveryResult
	FailurePhase  string
}
