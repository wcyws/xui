// Package export evaluates selected static connections without applying state.
package export

import (
	"github.com/wcyws/xui/internal/controller/traffic"
	"time"
)

type ExportRequest struct {
	ClientID       string      `json:"client_id"`
	Source         string      `json:"source"`
	Format         string      `json:"format"`
	LocalSOCKSPort *int        `json:"local_socks_port,omitempty"`
	Selection      []Selection `json:"selection"`
}
type Selection struct {
	NodeID         string     `json:"node_id"`
	InboundID      string     `json:"inbound_id"`
	EndpointSource string     `json:"endpoint_source,omitempty"`
	Advertised     Advertised `json:"advertised"`
	TLS            TLSInput   `json:"tls"`
}
type Advertised struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}
type TLSInput struct {
	ServerName     string  `json:"server_name"`
	RealityShortID *string `json:"reality_short_id,omitempty"`
	PinSHA256      string  `json:"pin_sha256,omitempty"`
}
type Reason = traffic.UnavailabilityReason
type Source struct {
	Kind         string    `json:"kind"`
	RevisionID   *string   `json:"revision_id"`
	DraftVersion int64     `json:"draft_version"`
	RecordedAt   time.Time `json:"recorded_at"`
	ReadAt       time.Time `json:"read_at"`
	Unapplied    bool      `json:"unapplied"`
}
type Endpoint struct {
	AdvertisedHost string  `json:"advertised_host"`
	AdvertisedPort int     `json:"advertised_port"`
	Listen         *string `json:"listen"`
	ListenPort     *int    `json:"listen_port"`
}
type Identity struct {
	ChangedSinceSource *bool     `json:"changed_since_source"`
	ReadAt             time.Time `json:"read_at"`
}
type Binding struct {
	Present  bool      `json:"present"`
	Enabled  bool      `json:"enabled"`
	Selected bool      `json:"selected"`
	ReadAt   time.Time `json:"read_at"`
}
type CenterB struct {
	Eligible  *bool      `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
	ReadAt    time.Time  `json:"read_at"`
}
type CenterA struct {
	QuotaBytes int64     `json:"quota_bytes"`
	UsageMode  string    `json:"usage_mode"`
	ReadAt     time.Time `json:"read_at"`
}
type RuntimeA struct {
	QuotaBytes int64  `json:"quota_bytes"`
	UsageMode  string `json:"usage_mode"`
	CycleUsage int64  `json:"cycle_usage"`
	Allowed    bool   `json:"allowed"`
}
type RuntimeB struct {
	Eligible  bool       `json:"eligible"`
	Reason    string     `json:"reason"`
	ExpiresAt *time.Time `json:"expires_at"`
}
type RuntimeDecision struct {
	InboundAllowed bool   `json:"inbound_allowed"`
	ClientAllowed  bool   `json:"client_allowed"`
	Reason         string `json:"reason"`
}
type Runtime struct {
	State       string           `json:"state"`
	RevisionID  *string          `json:"revision_id"`
	CoreType    *string          `json:"core_type"`
	CoreVersion *string          `json:"core_version"`
	ObservedAt  *time.Time       `json:"observed_at"`
	ReadAt      time.Time        `json:"read_at"`
	NodeA       *RuntimeA        `json:"node_a"`
	ClientB     *RuntimeB        `json:"client_b"`
	Decision    *RuntimeDecision `json:"decision"`
}
type Row struct {
	NodeID    string   `json:"node_id"`
	InboundID string   `json:"inbound_id"`
	Protocol  string   `json:"protocol"`
	Label     string   `json:"label"`
	Source    *Source  `json:"source"`
	Endpoint  Endpoint `json:"endpoint"`
	Identity  Identity `json:"identity"`
	Binding   Binding  `json:"binding"`
	CenterB   CenterB  `json:"center_b"`
	CenterA   *CenterA `json:"center_a"`
	Runtime   Runtime  `json:"runtime"`
	Status    string   `json:"status"`
	Reasons   []Reason `json:"reasons"`
	URI       *string  `json:"uri"`
}
type Artifact struct {
	Filename  string `json:"filename"`
	MediaType string `json:"media_type"`
	Content   string `json:"content"`
}
type ExportResult struct {
	Rows     []Row     `json:"rows"`
	Artifact *Artifact `json:"artifact"`
}

type ExportAllClientsRequest struct {
	Clients []ExportRequest `json:"clients"`
}
type ClientExport struct {
	ClientID  string       `json:"client_id"`
	EntryName *string      `json:"entry_name"`
	Result    ExportResult `json:"result"`
}
type ZIPArtifact struct {
	Filename  string `json:"filename"`
	MediaType string `json:"media_type"`
	Encoding  string `json:"encoding"`
	Content   string `json:"content"`
}
type ExportAllClientsResult struct {
	Clients  []ClientExport `json:"clients"`
	Artifact *ZIPArtifact   `json:"artifact"`
}

// PreparedEndpoint retains selected source authentication privately until render.
type PreparedEndpoint struct {
	Row       Row
	Selection Selection
	Final     map[string]any
	Member    map[string]any
	Path      string
	coreType  string
}
