package telemetry

import (
	"context"
	"time"
)

const ProxyProbeInterval = 10 * time.Minute
const ProxyProbeFreshness = 12 * time.Minute
const ProxyProbeSpacing = 5 * time.Second

// ProbeSelection contains only user-selected connection metadata, never auth.
type ProbeSelection struct {
	NodeID     string          `json:"node_id"`
	InboundID  string          `json:"inbound_id"`
	ClientID   string          `json:"client_id"`
	Advertised ProbeAdvertised `json:"advertised"`
	TLS        ProbeTLS        `json:"tls"`
}
type ProbeAdvertised struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}
type ProbeTLS struct {
	ServerName     string  `json:"server_name"`
	RealityShortID *string `json:"reality_short_id,omitempty"`
	PinSHA256      string  `json:"pin_sha256,omitempty"`
}
type ProbeResult struct {
	SelectionVersion string          `json:"selection_version"`
	NodeID           string          `json:"node_id"`
	InboundID        string          `json:"inbound_id"`
	ClientID         string          `json:"client_id"`
	Advertised       ProbeAdvertised `json:"advertised"`
	RevisionID       string          `json:"revision_id"`
	Vantage          string          `json:"vantage"`
	AttemptAt        time.Time       `json:"attempt_at"`
	ObservedAt       time.Time       `json:"observed_at"`
	State            string          `json:"state"`
	Reason           string          `json:"reason"`
}
type ProbeRecord struct {
	Selection ProbeSelection `json:"selection"`
	Version   string         `json:"version"`
	NextDue   time.Time      `json:"next_due"`
	AttemptAt *time.Time     `json:"attempt_at"`
	Result    *ProbeResult   `json:"result"`
}
type ProbeRepository interface {
	ListProbeSelections(context.Context, string) ([]ProbeRecord, error)
	ReplaceProbeSelections(context.Context, string, []ProbeSelection, time.Time) ([]ProbeRecord, error)
	ClaimProbe(context.Context, ProbeRecord, time.Time, bool) (bool, error)
	SaveProbeResult(context.Context, ProbeResult) error
}

// ProbeInput is private execution material from the same applied export call.
type ProbeInput struct {
	Config     []byte
	RevisionID string
	State      string
	Reason     string
}
type ProbeSource func(context.Context, ProbeSelection, int) (ProbeInput, error)
type ProbeCandidate struct {
	InboundID string   `json:"inbound_id"`
	Label     string   `json:"label"`
	ClientIDs []string `json:"client_ids"`
}
type ProbeCandidateReader func(context.Context, string) ([]ProbeCandidate, error)
