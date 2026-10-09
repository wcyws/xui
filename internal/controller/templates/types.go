package templates

import (
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"time"
)

// Template retains the original opaque persistence entity and SQL identity.
type Template struct {
	ID, Name             string
	Payload              []byte
	CreatedAt, UpdatedAt time.Time
}
type TemplateFilter struct{}

const OutboundTemplateSchema = "xui-outbound-template/v1"

type TemplateSource struct {
	NodeID       string    `json:"node_id"`
	OutboundID   string    `json:"outbound_id"`
	DraftVersion int64     `json:"draft_version"`
	SavedAt      time.Time `json:"saved_at"`
}
type OutboundSnapshot struct {
	SchemaVersion string                `json:"schema_version"`
	Type          string                `json:"type"`
	Version       int64                 `json:"version"`
	Source        TemplateSource        `json:"source"`
	Outbound      drafts.OutboundConfig `json:"outbound"`
}
type TemplateReferences struct {
	DependencyRequired  bool `json:"dependency_required"`
	DialerProxyRequired bool `json:"dialer_proxy_required"`
}
type EnvironmentValue struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// TemplateView deliberately contains no configuration or authentication carrier.
type TemplateView struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Type          string             `json:"type"`
	SchemaVersion string             `json:"schema_version"`
	Version       int64              `json:"version"`
	Protocol      ir.ProtocolKind    `json:"protocol"`
	Source        TemplateSource     `json:"source"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
	References    TemplateReferences `json:"references"`
	Environment   []EnvironmentValue `json:"environment"`
}
type TemplateInput struct{ Type, Name, SourceNodeID, SourceOutboundID string }
type DeleteReport struct {
	TemplateID string `json:"template_id"`
}
type InstantiateInput struct{ TargetNodeID, Tag, DependencyOutboundID, DialerProxyOutboundID string }
type InstantiateResult struct {
	TemplateID      string       `json:"template_id"`
	TemplateVersion int64        `json:"template_version"`
	OutboundID      string       `json:"outbound_id"`
	Draft           drafts.Draft `json:"draft"`
}
