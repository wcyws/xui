// Package drafts owns the persisted typed Node Draft document contract.
package drafts

import (
	"encoding/json"
	"time"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

// Draft is the persisted editable configuration document for one Node. It is
// not a compiled Core configuration, a resolved Client snapshot, or a
// revision history entry.
type Draft struct {
	LastAppliedRevision string    `json:"last_applied_revision"`
	NodeID              string    `json:"node_id"`
	Version             int64     `json:"draft_version"`
	Document            Document  `json:"document"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// InboundConfig is the typed persisted carrier for one neutral inbound. It
// intentionally omits ir.InboundConfig.ClientRefs: Client membership and
// identity are owned by PM04 and are projected by later consumers.
type InboundConfig struct {
	ID                string                   `json:"id"`
	Tag               string                   `json:"tag"`
	Protocol          ir.ProtocolKind          `json:"protocol"`
	Listen            string                   `json:"listen,omitempty"`
	Port              int                      `json:"port"`
	AdvertisedAddress string                   `json:"advertised_address,omitempty"`
	ProfileRefs       []ir.ProfileRef          `json:"profile_refs,omitempty"`
	DefaultOutboundID string                   `json:"default_outbound_id,omitempty"`
	TrafficPolicyRef  string                   `json:"traffic_policy_ref,omitempty"`
	ProtocolConfig    json.RawMessage          `json:"protocol_config,omitempty"`
	UIOnlyFields      map[string]string        `json:"ui_only_fields,omitempty"`
	Transport         transport.Config         `json:"transport"`
	Security          security.SecurityConfig  `json:"security"`
	Sockopt           advanced.SockoptConfig   `json:"sockopt"`
	FinalMask         advanced.FinalMaskConfig `json:"final_mask"`
	XMUX              advanced.XMUXConfig      `json:"xmux"`
}

// OutboundConfig is the typed persisted carrier for one neutral outbound and
// its protocol-specific arms. The embedded neutral configuration is flattened
// by encoding/json; no compiler or renderer state is persisted here.
type OutboundConfig struct {
	ir.OutboundConfig `json:",inline"`
	Sockopt           advanced.SockoptConfig   `json:"sockopt"`
	XMUX              advanced.XMUXConfig      `json:"xmux"`
	Mux               advanced.MuxConfig       `json:"mux"`
	Freedom           outbound.FreedomConfig   `json:"freedom"`
	VLESS             outbound.VLESSConfig     `json:"vless"`
	Hysteria2         outbound.Hysteria2Config `json:"hysteria2"`
	WireGuard         outbound.WireGuardConfig `json:"wireguard"`
	Socks             outbound.SocksConfig     `json:"socks"`
	HTTP              outbound.HTTPConfig      `json:"http"`
	Blackhole         outbound.BlackholeConfig `json:"blackhole"`
}

// CoreMetadata carries explicit target information for a later Core adapter.
// Empty values mean that the Draft has not been configured for a Core target.
type CoreMetadata struct {
	CoreType      string `json:"core_type"`
	TargetVersion string `json:"target_version"`
	APIAddress    string `json:"api_address"`
}

// RawPatch preserves both whether a patch was supplied and its exact JSON
// value. RawMessage intentionally retains number text and distinguishes null
// from an absent patch through Present.
type RawPatch struct {
	Present bool            `json:"present"`
	Value   json.RawMessage `json:"value"`
}
