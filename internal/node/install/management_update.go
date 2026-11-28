package install

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/singbox"
)

type ManagementUpdateIdentity struct {
	NodeID        string `json:"node_id"`
	OperationID   string `json:"operation_id"`
	PlanID        string `json:"plan_id"`
	SourceRelease string `json:"source_release"`
	NodeRelease   string `json:"node_release"`
}

type ManagementUpdateInput struct {
	ManagementUpdateIdentity
	SourceCLISHA256   string `json:"source_cli_sha256"`
	SourceAgentSHA256 string `json:"source_agent_sha256"`
	CLISHA256         string `json:"cli_sha256"`
	AgentSHA256       string `json:"agent_sha256"`
}

type ManagementBinary struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	SHA256  string `json:"sha256"`
}

type ManagementAgentProcess struct {
	ManagementBinary
	PID              int    `json:"pid"`
	Inode            uint64 `json:"inode"`
	Device           uint64 `json:"device"`
	MatchesInstalled bool   `json:"matches_installed"`
}

type ManagementState struct {
	CLI               *ManagementBinary       `json:"cli,omitempty"`
	Agent             *ManagementBinary       `json:"agent,omitempty"`
	Loaded            *ManagementAgentProcess `json:"loaded_agent,omitempty"`
	Core              *singbox.Runtime        `json:"core,omitempty"`
	Health            *ManagementUpdateHealth `json:"health,omitempty"`
	SnapshotID        string                  `json:"snapshot_request_id,omitempty"`
	AgentConfigSHA256 string                  `json:"agent_config_sha256,omitempty"`
}

type ManagementUpdateHealth struct {
	NodeID     string              `json:"node_id"`
	ObservedAt time.Time           `json:"observed_at"`
	Health     command.AgentHealth `json:"health"`
}

type ManagementUpdateReceipt struct {
	ManagementUpdateIdentity
	Arch             string           `json:"arch,omitempty"`
	Phase            string           `json:"phase"`
	Outcome          string           `json:"outcome"`
	ErrorCode        string           `json:"error_code,omitempty"`
	AgentReplaced    bool             `json:"agent_replaced"`
	RestartRequested bool             `json:"restart_requested"`
	CLIReplaced      bool             `json:"cli_replaced"`
	Before           *ManagementState `json:"before,omitempty"`
	After            *ManagementState `json:"after,omitempty"`
	ObservedAt       time.Time        `json:"observed_at"`
}

func HealthyManagementNode(h *ManagementUpdateHealth, nodeID string) bool {
	return h != nil && h.NodeID == nodeID && !h.ObservedAt.IsZero() && h.Health.DBHealthy && h.Health.CoreHealthy && h.Health.CoreType == singbox.Type
}

// StageManagementBinary prepares verified bytes in the live file's directory.
// The caller owns the staged name until its atomic rename or cleanup.
func StageManagementBinary(source, target, digest string) (string, error) {
	staged, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+"-upgrade-")
	if err != nil {
		return "", err
	}
	fs := OSFilesystem{}
	name := staged.Name()
	if err := staged.Close(); err != nil {
		return "", withStagingCleanup(err, fs, name)
	}
	if err := stageUpgradeFile(fs, "management-update", source, name); err != nil {
		return "", withStagingCleanup(err, fs, name)
	}
	got, err := FileSHA256(name)
	if err != nil || got != digest {
		return "", withStagingCleanup(errors.Join(errors.New("staged management binary digest mismatch"), err), fs, name)
	}
	return name, nil
}
