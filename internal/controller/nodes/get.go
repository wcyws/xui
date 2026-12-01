package nodes

import (
	"context"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/cert"
)

// ObservationSection exposes fixed safe values and a safe failure indicator.
type ObservationSection[T any] struct {
	Value      T       `json:"value"`
	DurationNS string  `json:"duration_ns"`
	Error      *string `json:"error"`
}
type ObservedCPU struct {
	UsagePercent     float64 `json:"usage_percent"`
	SampleIntervalMS int     `json:"sample_interval_ms"`
}
type ObservedLoad struct {
	Load1  float64 `json:"load1"`
	Load5  float64 `json:"load5"`
	Load15 float64 `json:"load15"`
}
type ObservedMemory struct {
	TotalBytes     string `json:"total_bytes"`
	AvailableBytes string `json:"available_bytes"`
	UsedBytes      string `json:"used_bytes"`
}
type ObservedSwap struct {
	TotalBytes string `json:"total_bytes"`
	FreeBytes  string `json:"free_bytes"`
	UsedBytes  string `json:"used_bytes"`
}
type ObservedDisk struct {
	Path       string `json:"path"`
	TotalBytes string `json:"total_bytes"`
	FreeBytes  string `json:"free_bytes"`
	UsedBytes  string `json:"used_bytes"`
}
type ObservedNetwork struct {
	Name          string `json:"name"`
	ReceivedBytes string `json:"received_bytes"`
	SentBytes     string `json:"sent_bytes"`
}
type ObservedUptime struct {
	Seconds string `json:"seconds"`
}
type ObservedKernel struct {
	Release string `json:"release"`
}
type ObservedSystem struct {
	CPU         *ObservedCPU       `json:"cpu"`
	Load        *ObservedLoad      `json:"load"`
	Memory      *ObservedMemory    `json:"memory"`
	Swap        *ObservedSwap      `json:"swap"`
	Disk        *ObservedDisk      `json:"disk"`
	Network     *[]ObservedNetwork `json:"network"`
	Uptime      *ObservedUptime    `json:"uptime"`
	Kernel      *ObservedKernel    `json:"kernel"`
	Unavailable map[string]string  `json:"unavailable"`
}
type ObservedRuntime struct {
	PID        int       `json:"pid"`
	RSSBytes   string    `json:"rss_bytes"`
	StartedAt  time.Time `json:"started_at"`
	ExitStatus int       `json:"exit_status"`
}
type ObservedListener struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	Port     uint16 `json:"port"`
}
type ObservedXray struct {
	Runtime               *ObservedRuntime    `json:"runtime"`
	Version               *string             `json:"version"`
	AutomaticRestartCount *string             `json:"automatic_restart_count"`
	Listeners             *[]ObservedListener `json:"listeners"`
	Unavailable           map[string]string   `json:"unavailable"`
}
type ObservedRunningConfig struct {
	SourceRevisionID    string `json:"source_revision_id"`
	RequestedRevisionID string `json:"requested_revision_id"`
	RunningRevisionID   string `json:"running_revision_id"`
	CoreType            string `json:"core_type"`
	CoreVersion         string `json:"core_version"`
	RuntimeState        string `json:"runtime_state"`
	Status              string `json:"status"`
}
type ObservedNodeTraffic struct {
	InboundTotal  string    `json:"inbound_total"`
	OutboundTotal string    `json:"outbound_total"`
	CycleUsage    string    `json:"cycle_usage"`
	UpdatedAt     time.Time `json:"updated_at"`
}
type ObservedDirectionalTraffic struct {
	ScopeID       string    `json:"scope_id"`
	UplinkTotal   string    `json:"uplink_total"`
	DownlinkTotal string    `json:"downlink_total"`
	CycleUsage    string    `json:"cycle_usage"`
	UpdatedAt     time.Time `json:"updated_at"`
}
type ObservedTraffic struct {
	NodeID    string                       `json:"node_id"`
	Source    string                       `json:"source"`
	Node      *ObservedNodeTraffic         `json:"node"`
	Clients   []ObservedDirectionalTraffic `json:"clients"`
	Inbounds  []ObservedDirectionalTraffic `json:"inbounds"`
	Outbounds []ObservedDirectionalTraffic `json:"outbounds"`
}
type ObservedInstallation struct {
	Stage       string    `json:"stage"`
	Outcome     string    `json:"outcome"`
	Time        time.Time `json:"time"`
	FailureStep string    `json:"failure_step"`
}
type ObservedCertificate struct {
	ProfileID  string               `json:"profile_id"`
	DNSNames   []string             `json:"dns_names"`
	NotAfter   time.Time            `json:"not_after"`
	LastResult ObservedInstallation `json:"last_result"`
}
type ObservedEligibility struct {
	ClientID  string     `json:"client_id"`
	Eligible  bool       `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type ObservedScope struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
type ObservedDecision struct {
	Scope   ObservedScope `json:"scope"`
	Allowed bool          `json:"allowed"`
	Reason  string        `json:"reason"`
}
type ObservedLimits struct {
	NodeUsageMode       string                `json:"node_usage_mode"`
	NodeQuotaBytes      string                `json:"node_quota_bytes"`
	NodeCycleUsage      string                `json:"node_cycle_usage"`
	ClientEligibilities []ObservedEligibility `json:"client_eligibilities"`
	Decisions           []ObservedDecision    `json:"decisions"`
}
type ObservedConfirmation struct {
	NodeID      string          `json:"node_id"`
	RevisionID  string          `json:"revision_id"`
	CoreType    string          `json:"core_type"`
	CoreVersion string          `json:"core_version"`
	ObservedAt  time.Time       `json:"observed_at"`
	Confirmed   bool            `json:"confirmed"`
	Reason      string          `json:"reason"`
	Limits      *ObservedLimits `json:"limits"`
}

type ObservedFixedReset struct {
	Kind            string    `json:"kind"`
	FirstResetAt    time.Time `json:"first_reset_at"`
	IntervalSeconds string    `json:"interval_seconds,omitempty"`
}
type ObservedNodeACycle struct {
	NodeID          string              `json:"node_id"`
	ResetPolicy     *ObservedFixedReset `json:"reset_policy"`
	PlanID          *string             `json:"plan_id"`
	NextResetAt     *time.Time          `json:"next_reset_at"`
	LastResetAt     *time.Time          `json:"last_reset_at"`
	LastCommittedAt *time.Time          `json:"last_committed_at"`
	Execution       *string             `json:"execution"`
	FailurePhase    *string             `json:"failure_phase"`
	ObservedAt      time.Time           `json:"observed_at"`
}

type ObservedXrayOnline struct {
	NodeID      string    `json:"node_id"`
	Source      string    `json:"source"`
	RevisionID  string    `json:"revision_id"`
	CoreType    string    `json:"core_type"`
	CoreVersion string    `json:"core_version"`
	ObservedAt  time.Time `json:"observed_at"`
	ClientIDs   []string  `json:"client_ids"`
}

type ObservedSingBoxInstanceTraffic struct {
	NodeID        string    `json:"node_id"`
	Source        string    `json:"source"`
	CoreVersion   string    `json:"core_version"`
	ObservedAt    time.Time `json:"observed_at"`
	UploadBytes   string    `json:"upload_bytes"`
	DownloadBytes string    `json:"download_bytes"`
}

type ObservedSingBoxRuntime struct {
	NodeID      string `json:"node_id"`
	Source      string `json:"source"`
	CoreVersion string `json:"core_version"`
}

// SavedObservationView is an explicit allowlist, independent of internal raw
// material, current readiness and currently applied configuration.
type SavedObservationView struct {
	CertificateAutonomy *ObservationSection[*cert.AutonomyObservation] `json:"certificate_autonomy"`
	XrayOnline          *ObservationSection[*ObservedXrayOnline]       `json:"xray_online"`
	NodeID              string                                         `json:"node_id"`
	ReceivedAt          time.Time                                      `json:"received_at"`
	SchemaVersion       string                                         `json:"schema_version"`
	RequestID           string                                         `json:"request_id"`
	System              ObservationSection[ObservedSystem]             `json:"system"`
	Xray                ObservationSection[ObservedXray]               `json:"xray"`
	RunningConfig       ObservationSection[*ObservedRunningConfig]     `json:"running_config"`
	Traffic             ObservationSection[ObservedTraffic]            `json:"traffic"`
	Certificates        ObservationSection[[]ObservedCertificate]      `json:"certificates"`
	NodeACycle          *ObservationSection[*ObservedNodeACycle]       `json:"node_a_cycle"`
	RuntimeConfirmation *ObservationSection[*ObservedConfirmation]     `json:"runtime_confirmation"`

	// Explicit null marks an older sing-box observation. Other Cores omit the field.
	SingBoxInstanceTraffic **ObservationSection[*ObservedSingBoxInstanceTraffic] `json:"sing_box_instance_traffic,omitempty"`
	SingBoxRuntime         *ObservationSection[*ObservedSingBoxRuntime]          `json:"sing_box_runtime,omitempty"`
}
type DetailNode struct {
	ID           string    `json:"id"`
	Alias        string    `json:"alias"`
	Host         string    `json:"host"`
	SSHPort      int       `json:"ssh_port"`
	CredentialID string    `json:"credential_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type SavedNodeDetail struct {
	Node        DetailNode            `json:"node"`
	Observation *SavedObservationView `json:"observation"`
	ReadAt      time.Time             `json:"read_at"`
}
type DetailNodeReader interface {
	Get(context.Context, string) (Node, error)
}
type NodeDetailReader struct {
	nodes       DetailNodeReader
	observation func(context.Context, string) (*SavedObservationView, error)
}

func NewNodeDetailReader(nodes DetailNodeReader, observation func(context.Context, string) (*SavedObservationView, error)) *NodeDetailReader {
	return &NodeDetailReader{nodes: nodes, observation: observation}
}
func (r *NodeDetailReader) GetNodeDetail(ctx context.Context, id string) (SavedNodeDetail, error) {
	if r == nil || r.nodes == nil || r.observation == nil {
		return SavedNodeDetail{}, derrors.Unavailable("node detail reader is unavailable", "nodes.GetNodeDetail")
	}
	n, err := r.nodes.Get(ctx, id)
	if err != nil {
		return SavedNodeDetail{}, err
	}
	o, err := r.observation(ctx, id)
	if err != nil {
		return SavedNodeDetail{}, err
	}
	return SavedNodeDetail{Node: DetailNode{ID: n.ID, Alias: n.Alias, Host: n.Host, SSHPort: n.SSHPort, CredentialID: n.CredentialID, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt}, Observation: o, ReadAt: time.Now().UTC()}, nil
}
