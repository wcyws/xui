package cert

import (
	"time"

	"github.com/wcyws/xui/internal/node/quota"
)

// CommitResult describes only actions observed during this file submission.
// A historical successful result is not evidence of the current live runtime.
type CommitResult struct {
	InstallAttempted bool                 `json:"install_attempted"`
	Installed        bool                 `json:"installed"`
	Recovery         InstallationRecovery `json:"file_recovery"`
	FilesRestored    *bool                `json:"files_restored"`
	LoadRequested    bool                 `json:"load_requested"`
	Loaded           bool                 `json:"loaded"`
	RevisionID       string               `json:"revision_id,omitempty"`
	CoreBootID       string               `json:"core_boot_id,omitempty"`
	Enforcement      *quota.ApplyReport   `json:"enforcement"`
	RuntimeRecovery  *RuntimeRecovery     `json:"runtime_recovery"`
	FailurePhase     string               `json:"failure_phase,omitempty"`
}

type RuntimeRecovery struct {
	Restored     bool              `json:"restored"`
	RevisionID   string            `json:"revision_id,omitempty"`
	CoreBootID   string            `json:"core_boot_id,omitempty"`
	Enforcement  quota.ApplyReport `json:"enforcement"`
	FailurePhase string            `json:"failure_phase,omitempty"`
}

type OperationResult struct {
	ProfileID        string        `json:"profile_id"`
	NodeID           string        `json:"node_id"`
	PolicyReceivedAt time.Time     `json:"policy_received_at"`
	Operation        string        `json:"operation"`
	Trigger          string        `json:"trigger"`
	StartedAt        time.Time     `json:"started_at"`
	EndedAt          *time.Time    `json:"ended_at"`
	Outcome          string        `json:"outcome"`
	FailurePhase     string        `json:"failure_phase,omitempty"`
	FailureCode      string        `json:"failure_code,omitempty"`
	ACMEExitCode     *int          `json:"acme_exit_code"`
	SkipReason       string        `json:"skip_reason,omitempty"`
	Commit           *CommitResult `json:"commit"`
}
