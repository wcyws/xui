// Package clients owns the PM04 global client persistence entity.
package clients

import "time"

// GlobalClient is the caller-owned global client identity persisted by the
// Controller. Protocol credentials and the Xray statistics identity are
// intentionally separate from the display fields and stable client ID.
type GlobalClient struct {
	ID                   string
	Name                 string
	Email                string
	VLESSUUID            string
	HY2Auth              string
	XrayUserStatIdentity string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// NodeClientBinding is the caller-owned relationship between one Controller
// node and one stable global client. It intentionally contains no credential,
// traffic-policy, quota, expiry, reset, or compiler state.
type NodeClientBinding struct {
	NodeID     string
	ClientID   string
	InboundIDs []string
	Enabled    bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NodeClientBindingPatch carries only explicitly supplied relationship fields.
type NodeClientBindingPatch struct {
	InboundIDs *[]string
	Enabled    *bool
}

// ClientFilter is the empty all-client list input; it has no business filters.
type ClientFilter struct{}

// ClientPatch carries only explicitly supplied mutable identity fields.
type ClientPatch struct {
	Name      *string
	Email     *string
	VLESSUUID *string
	HY2Auth   *string
}

// ClientUpdate is committed central identity and its actual binding scope.
type ClientUpdate struct {
	Client          GlobalClient
	AffectedNodeIDs []string
}

// DeleteReport describes a committed deletion and the affected Binding nodes.
// Global deletion includes all prior nodes; unassign includes only its target.
type DeleteReport struct {
	ClientID        string
	AffectedNodeIDs []string
}
