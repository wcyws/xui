package bootstrap

import (
	"encoding/json"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/wcyws/xui/internal/contracts/command"
	"github.com/wcyws/xui/internal/node/metrics"
	"github.com/wcyws/xui/internal/node/singbox"
)

// Receipt contains only safe, observed Bootstrap facts. It is domain payload,
// not an extension of the public Task or command envelope.
type Receipt struct {
	NodeID            string               `json:"node_id"`
	Arch              string               `json:"arch"`
	NodeRelease       string               `json:"node_release"`
	CoreType          string               `json:"core_type"`
	CoreVersion       string               `json:"core_version"`
	Phase             string               `json:"phase"`
	Outcome           string               `json:"outcome"`
	CompletedActions  []string             `json:"completed_actions"`
	AgentConfigSHA256 string               `json:"agent_config_sha256,omitempty"`
	CoreConfigSHA256  string               `json:"core_config_sha256,omitempty"`
	CoreBootID        string               `json:"core_boot_id,omitempty"`
	Health            *command.AgentHealth `json:"health,omitempty"`
	HealthRequestID   string               `json:"health_request_id,omitempty"`
	SnapshotRequestID string               `json:"snapshot_request_id,omitempty"`
	Snapshot          json.RawMessage      `json:"snapshot,omitempty"`
	ObservedAt        time.Time            `json:"observed_at"`
	ErrorCode         string               `json:"error_code,omitempty"`
}

func VerifyBootstrap(plan Plan, r Receipt) error {
	return verifyBootstrap(plan, r, []string{"verified-assets", "installed-cli", "installed-core", "init-state", "init-agent-config", "init-agent", "init-units", "core-checked", "core-started", "services-enabled", "agent-started", "fresh-health", "fresh-snapshot"})
}

func verifyBootstrap(plan Plan, r Receipt, required []string) error {
	invalid := errors.New("bootstrap receipt does not prove this management installation")
	if r.Outcome != "managed" || r.Phase != "completed" || r.NodeID != plan.NodeID || r.NodeRelease != plan.Release.Tag || r.CoreType != plan.Options.Core.Type || r.CoreVersion != plan.Options.Core.Version {
		return invalid
	}
	if r.Arch != "amd64" && r.Arch != "arm64" {
		return invalid
	}
	if r.AgentConfigSHA256 != digest(plan.AgentConfig) || r.CoreConfigSHA256 != digest(plan.CoreConfig) || r.CoreBootID == "" {
		return invalid
	}
	// Node and Controller clocks can differ; freshness is established by this
	// execution window and newly generated request IDs, not clock equality.
	if r.ObservedAt.IsZero() || r.HealthRequestID == "" || r.SnapshotRequestID == "" || r.HealthRequestID == r.SnapshotRequestID {
		return invalid
	}
	if r.Health == nil || !r.Health.DBHealthy || !r.Health.CoreHealthy || r.Health.CoreType != plan.Options.Core.Type {
		return invalid
	}
	for _, action := range required {
		found := false
		for _, actual := range r.CompletedActions {
			found = found || action == actual
		}
		if !found {
			return invalid
		}
	}
	var snapshot struct {
		Schema  string `json:"schema_version"`
		SingBox struct {
			Value singbox.Runtime `json:"value"`
			Error *string         `json:"error"`
		} `json:"sing_box"`
		ManagementHealth struct {
			Value metrics.ManagementHealth `json:"value"`
			Error *string                  `json:"error"`
		} `json:"management_health"`
		Xray struct {
			Value metrics.XrayMetrics `json:"value"`
			Error *string             `json:"error"`
		} `json:"xray"`
		Running struct {
			Value json.RawMessage `json:"value"`
			Error *string         `json:"error"`
		} `json:"running_config"`
		Traffic struct {
			Value struct {
				NodeID string `json:"node_id"`
				Source string `json:"source"`
				Node   *struct {
					Inbound  int64 `json:"inbound_total"`
					Outbound int64 `json:"outbound_total"`
					Cycle    int64 `json:"cycle_usage"`
				} `json:"node"`
			} `json:"value"`
			Error *string `json:"error"`
		} `json:"traffic"`
	}
	if err := json.Unmarshal(r.Snapshot, &snapshot); err != nil {
		return invalid
	}
	if snapshot.Schema != "snapshot.xui/v1" || string(snapshot.Running.Value) != "null" {
		return invalid
	}
	if plan.Options.Core.Type == singbox.Type {
		s := snapshot.SingBox.Value
		h := snapshot.ManagementHealth.Value
		asset, exists := singbox.OfficialAsset(plan.Options.Core.Version, r.Arch)
		if !exists || snapshot.Running.Error != nil || snapshot.SingBox.Error != nil || s.PID <= 0 || s.Version != r.CoreVersion ||
			s.BootID != r.CoreBootID || !strings.HasPrefix(s.BootID, strconv.Itoa(s.PID)+":") ||
			s.BinarySHA256 != asset.BinarySHA256 || s.ConfigSHA256 != r.CoreConfigSHA256 || s.APIAddress != plan.Options.Core.APIAddress ||
			snapshot.ManagementHealth.Error != nil || h.NodeID != plan.NodeID || h.ObservedAt.IsZero() ||
			!h.Health.DBHealthy || !h.Health.CoreHealthy || h.Health.CoreType != singbox.Type {
			return invalid
		}
		return nil
	}
	if snapshot.Traffic.Error != nil || snapshot.Traffic.Value.NodeID != plan.NodeID || snapshot.Traffic.Value.Source != "persisted_node_counters" || snapshot.Traffic.Value.Node == nil {
		return invalid
	}
	counter := snapshot.Traffic.Value.Node
	if counter.Inbound != 0 || counter.Outbound != 0 || counter.Cycle != 0 {
		return invalid
	}
	x := snapshot.Xray.Value
	if snapshot.Xray.Error != nil || x.Runtime == nil || x.Runtime.PID <= 0 || x.Version == nil || *x.Version != plan.Options.Core.Version || x.Listeners == nil {
		return invalid
	}
	if !strings.HasPrefix(r.CoreBootID, strconv.Itoa(x.Runtime.PID)+":") {
		return invalid
	}
	host, portText, _ := net.SplitHostPort(plan.Options.Core.APIAddress)
	port, _ := strconv.Atoi(portText)
	matched := false
	for _, listener := range *x.Listeners {
		ip := net.ParseIP(listener.Address)
		if ip == nil || !ip.IsLoopback() || int(listener.Port) != port {
			return invalid
		}
		if host == "localhost" || ip.Equal(net.ParseIP(host)) {
			matched = true
		}
	}
	if !matched {
		return invalid
	}
	return nil
}
