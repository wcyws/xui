package command

import (
	traffic "github.com/wcyws/xui/internal/contracts/traffic"
	policy "github.com/wcyws/xui/internal/contracts/trafficpolicy"
	"time"
)

const StateExportCommand = "state.export"
const StateImportCommand = "state.import"

type StateRequest struct {
	RestoreID   string `json:"restore_id"`
	PackagePath string `json:"package_path"`
}

type StateExportResult struct {
	Path                   string    `json:"path"`
	CreatedAt              time.Time `json:"created_at"`
	CutAt                  time.Time `json:"cut_at"`
	CoreStoppedAt          time.Time `json:"core_stopped_at"`
	CertificateJobsDrained bool      `json:"certificate_jobs_drained"`
}

// StatePreparation is safe execution evidence, with real persisted values.
// It contains no Bundle, credentials, PEM, key or ACME account content.
type StatePreparation struct {
	RestoreID              string                               `json:"restore_id"`
	NodeID                 string                               `json:"node_id"`
	PackageSHA256          string                               `json:"package_sha256"`
	CurrentReadable        bool                                 `json:"current_readable"`
	CutAt                  *time.Time                           `json:"cut_at"`
	CoreStoppedAt          *time.Time                           `json:"core_stopped_at"`
	CertificateJobsDrained bool                                 `json:"certificate_jobs_drained"`
	Current                *traffic.TrafficContributionSnapshot `json:"current"`
	Package                traffic.TrafficContributionSnapshot  `json:"package"`
	Start                  traffic.TrafficContributionSnapshot  `json:"start"`
	OriginalDirectory      string                               `json:"original_directory"`
}

type StateImportPlan struct {
	RestoreID     string                       `json:"restore_id"`
	NodeID        string                       `json:"node_id"`
	PackageSHA256 string                       `json:"package_sha256"`
	Basis         traffic.NodeRecoveryBasis    `json:"basis"`
	Eligibilities []policy.ReceivedEligibility `json:"eligibilities"`
}

type StateRestoreResult struct {
	RestoreID           string    `json:"restore_id"`
	NodeID              string    `json:"node_id"`
	PackageSHA256       string    `json:"package_sha256"`
	Outcome             string    `json:"outcome"`
	Phase               string    `json:"phase"`
	DatabaseInstalled   bool      `json:"database_installed"`
	AlignmentInstalled  bool      `json:"alignment_installed"`
	AgentStopped        bool      `json:"agent_stopped"`
	HandlersDrained     bool      `json:"handlers_drained"`
	OwnerDrained        bool      `json:"owner_drained"`
	DatabaseClosed      bool      `json:"database_closed"`
	AgentPIDBefore      int       `json:"agent_pid_before"`
	AgentPIDAfter       int       `json:"agent_pid_after"`
	RevisionID          string    `json:"revision_id"`
	CoreBootID          string    `json:"core_boot_id"`
	EnforcementComplete bool      `json:"enforcement_complete"`
	CurrentPreserved    bool      `json:"current_preserved"`
	GapAfter            time.Time `json:"gap_after"`
	OriginalDirectory   string    `json:"original_directory"`
	ErrorCode           string    `json:"error_code,omitempty"`
}
