package ir

import (
	"encoding/json"
)

// This file defines the minimal Neutral IR input/output types required by the
// NEUTRAL-IR-FOUNDATION milestone (C11-F01..F03, F05). The shapes are PM05's
// own neutral view; see doc.go for the data boundary (no PM17/PM04/PM10/DTO
// aliasing).
//
// Design notes:
//
//   - Unordered collections are modelled as Go slices on the public surface
//     (callers hand us slices), but the IR's canonical/fingerprinted form
//     never depends on their order. Canonicalization happens inside
//     Normalize/Validate/Fingerprint, so a caller cannot accidentally leak
//     map-iteration order into a fingerprint.
//   - Protocol-specific payloads (VLESS / Hysteria2 today; future protocols
//     later) are carried as [json.RawMessage] in [InboundConfig.ProtocolConfig]
//     and [OutboundConfig.ProtocolConfig]. This keeps the v1 surface stable
//     while leaving neutral extension points the builders can populate. The IR
//     does NOT interpret these bytes; that is the C12/C13 builders' job.
//   - All numeric/string fields have explicit defaults applied by Normalize.

// SchemaVersionV1 is the Neutral IR schema version carried by [NodeDraft] and
// [NormalizedDraft]. New schema versions must introduce a new constant; the
// neutral layer's [UpgradeIRSchema] (C11-F06, not in this milestone) handles
// old->new migration.
const SchemaVersionV1 = "xray-ir.xui/v1"

// ProtocolKind names a neutral inbound/outbound protocol. P0 inbound scope is
// VLESS and Hysteria2; outbound kinds remain broader. Additional kinds are
// reserved as extension points and are not interpreted by this milestone.
type ProtocolKind string

const (
	// ProtocolVLESS is the VLESS protocol (inbound or outbound). P0.
	ProtocolVLESS ProtocolKind = "vless"
	// ProtocolHysteria2 is the Hysteria2 protocol (inbound or outbound). P0.
	ProtocolHysteria2 ProtocolKind = "hysteria2"
	// ProtocolFreedom is the freedom/direct outbound.
	ProtocolFreedom ProtocolKind = "freedom"
	// ProtocolBlackhole is the blackhole/block outbound.
	ProtocolBlackhole ProtocolKind = "blackhole"
	// ProtocolWireGuard is the WireGuard/WARP outbound.
	ProtocolWireGuard ProtocolKind = "wireguard"
	// ProtocolSocks is the SOCKS5 upstream outbound.
	ProtocolSocks ProtocolKind = "socks"
	// ProtocolHTTP is the HTTP upstream outbound.
	ProtocolHTTP ProtocolKind = "http"
)

// ClientRef is a neutral reference to a global client, by its stable ID. The IR
// resolves it against the supplied [GlobalClient] catalog in [ResolveReferences].
// It carries no quota and no binding state.
type ClientRef struct {
	// ClientID is the stable global client identifier.
	ClientID string `json:"client_id"`
	// Email is an optional human-readable label carried alongside ClientID. It
	// is informational only; identity is the ID.
	Email string `json:"email,omitempty"`
}

// ProfileRef is a neutral reference to a profile (e.g. a saved protocol
// profile) by its stable ID. Resolved against the [Profile] catalog.
type ProfileRef struct {
	// ProfileID is the stable profile identifier.
	ProfileID string `json:"profile_id"`
}

// GlobalClient is the neutral, read-only view of a global client needed only to
// resolve references. It carries the client's identity material (UUID for
// VLESS, password/auth for Hysteria2) and a display name; it does NOT carry
// traffic quota, binding state, or any PM10 lifecycle.
type GlobalClient struct {
	// ID is the stable global client identifier; it is what [ClientRef.ClientID]
	// must match.
	ID string `json:"id"`
	// Name is an optional human-readable name.
	Name string `json:"name,omitempty"`
	// Identity carries protocol-neutral identity material (e.g. VLESS UUID,
	// Hysteria2 password). It is opaque JSON to the IR; the C12/C13 builders
	// interpret it.
	Identity json.RawMessage `json:"identity,omitempty"`
}

// Profile is the neutral, read-only view of a profile needed only to resolve
// references. It is a named, reusable configuration fragment referenced by
// [ProfileRef]. Carried as opaque JSON; the IR does not interpret it.
type Profile struct {
	// ID is the stable profile identifier; what [ProfileRef.ProfileID] matches.
	ID string `json:"id"`
	// Name is an optional human-readable name.
	Name string `json:"name,omitempty"`
	// Config is the profile payload, opaque JSON to the IR.
	Config json.RawMessage `json:"config,omitempty"`
}

// InboundConfig is one neutral inbound in a [NodeDraft]. It is a protocol- and
// version-stable view; the concrete protocol settings live in ProtocolConfig
// (opaque JSON, interpreted by the C12 builders, not by this milestone).
type InboundConfig struct {
	// ID is the stable, node-scoped inbound identifier. It must be unique within
	// a node's draft; [ValidateGraph] reports duplicates.
	ID string `json:"id"`
	// Tag is the Xray-facing tag. It must be unique within a node;
	// [ValidateGraph] reports duplicates and dangling tag references.
	Tag string `json:"tag"`
	// Protocol is the neutral protocol kind (VLESS / Hysteria2 in P0).
	Protocol ProtocolKind `json:"protocol"`
	// Listen is the bind address; Normalize defaults it to "0.0.0.0" when empty.
	Listen string `json:"listen,omitempty"`
	// Port is the listen port. Normalize leaves 0 untouched (0 = unset); port
	// conflicts are checked by [ValidateGraph].
	Port int `json:"port"`
	// ClientRefs are the global clients bound to this inbound.
	ClientRefs []ClientRef `json:"client_refs,omitempty"`
	// ProfileRefs are the neutral profile references explicitly attached to this
	// inbound. ResolveReferences expands them against the supplied profile
	// catalog without interpreting their opaque Config payloads.
	ProfileRefs []ProfileRef `json:"profile_refs,omitempty"`
	// DefaultOutboundID is the neutral reference to the default outbound for
	// this inbound (an outbound ID). Resolved + graph-checked by
	// [ResolveReferences] / [ValidateGraph].
	DefaultOutboundID string `json:"default_outbound_id,omitempty"`
	// TrafficPolicyRef is an OPTIONAL independent reference ID to a Traffic
	// Policy maintained elsewhere (PM10). The IR carries the ID/metadata only:
	// it holds no quota and mutates no Draft. Empty means "no policy attached".
	TrafficPolicyRef string `json:"traffic_policy_ref,omitempty"`
	// ProtocolConfig is the opaque, protocol-specific payload (VLESS / HY2).
	// The IR does not interpret these bytes.
	ProtocolConfig json.RawMessage `json:"protocol_config,omitempty"`
	// UIOnlyFields carries incidental UI-only metadata that Normalize cleans.
	// It is never part of the fingerprint.
	UIOnlyFields map[string]string `json:"ui_only_fields,omitempty"`
}

// OutboundConfig is one neutral outbound in a [NodeDraft]. Same neutrality
// contract as [InboundConfig]; concrete settings live in ProtocolConfig.
type OutboundConfig struct {
	// ID is the stable, node-scoped outbound identifier; unique within a draft.
	ID string `json:"id"`
	// Tag is the Xray-facing tag; unique within a node.
	Tag string `json:"tag"`
	// Protocol is the neutral protocol kind.
	Protocol ProtocolKind `json:"protocol"`
	// SendThrough is an optional source IP/interface hint.
	SendThrough string `json:"send_through,omitempty"`
	// DependencyOutboundID is the minimal Neutral IR graph edge from this
	// outbound to another outbound. It is only for graph validation and
	// fingerprinting; it does not build relay, route, or outbound behavior.
	DependencyOutboundID string `json:"dependency_outbound_id,omitempty"`
	// ProtocolConfig is the opaque, protocol-specific payload. The IR does not
	// interpret these bytes.
	ProtocolConfig json.RawMessage `json:"protocol_config,omitempty"`
	// UIOnlyFields carries incidental UI-only metadata that Normalize cleans.
	// It is never part of the fingerprint.
	UIOnlyFields map[string]string `json:"ui_only_fields,omitempty"`
}

// NodeDraft is the neutral, in-memory view of a single node's editable draft,
// consumed by [NormalizeDraft]. It is NOT the PM17 persisted entity; it is the
// minimal slice of draft state the Neutral IR pipeline needs.
type NodeDraft struct {
	// NodeID is the owning node identifier.
	NodeID string `json:"node_id"`
	// SchemaVersion is the IR schema version; should be [SchemaVersionV1].
	SchemaVersion string `json:"schema_version"`
	// Inbounds are the node's neutral inbounds.
	Inbounds []InboundConfig `json:"inbounds"`
	// Outbounds are the node's neutral outbounds.
	Outbounds []OutboundConfig `json:"outbounds"`
}

// NormalizedDraft is the result of [NormalizeDraft]: a stable-ordered,
// default-filled, UI-cleaned copy plus the warnings produced along the way. The
// caller's input is never mutated.
type NormalizedDraft struct {
	// SchemaVersion is the IR schema version (echoed / defaulted).
	SchemaVersion string `json:"schema_version"`
	// NodeID is the owning node identifier (echoed).
	NodeID string `json:"node_id"`
	// Inbounds are the normalized inbounds, sorted by stable key.
	Inbounds []InboundConfig `json:"inbounds"`
	// Outbounds are the normalized outbounds, sorted by stable key.
	Outbounds []OutboundConfig `json:"outbounds"`
	// Warnings are non-fatal observations emitted during normalization.
	Warnings []Warning `json:"warnings,omitempty"`
}

// Warning is a non-fatal diagnostic emitted by [NormalizeDraft] (and potentially
// other steps). Unlike a [Validation] it does not represent a graph error.
type Warning struct {
	// Code is a short stable machine code for the warning (e.g.
	// "normalize.empty_tag").
	Code string `json:"code"`
	// Message is a short human-readable description.
	Message string `json:"message"`
	// ObjectID is the ID of the object the warning concerns, when applicable.
	ObjectID string `json:"object_id,omitempty"`
	// Path is a JSON-ish pointer to the field, when applicable.
	Path string `json:"path,omitempty"`
}

// ResolvedInbound is an [InboundConfig] whose references have been resolved and
// frozen into the resolved view. Resolved client identities are attached so the
// graph validator and the fingerprint see the effective configuration.
type ResolvedInbound struct {
	// InboundConfig is the (normalized) inbound.
	InboundConfig `json:",inline"`
	// Clients are the resolved global clients bound to this inbound, in the
	// order of [InboundConfig.ClientRefs].
	Clients []GlobalClient `json:"clients,omitempty"`
	// ResolvedProfiles are the resolved profiles bound to this inbound, in the
	// order of [InboundConfig.ProfileRefs]. Profile Config remains opaque.
	ResolvedProfiles []Profile `json:"resolved_profiles,omitempty"`
	// ResolvedOutboundID echoes DefaultOutboundID after resolution; it is set
	// only when the referenced outbound exists.
	ResolvedOutboundID string `json:"resolved_outbound_id,omitempty"`
}

// ResolvedOutbound is an [OutboundConfig] referenced by at least one inbound
// (or present as a top-level node outbound), carried through to the resolved
// view so the graph validator can reason about reachability.
type ResolvedOutbound struct {
	// OutboundConfig is the (normalized) outbound.
	OutboundConfig `json:",inline"`
}

// ResolvedIR is the output of [ResolveReferences]: a draft whose ClientRef /
// ProfileRef / outbound references have all been expanded against the supplied
// catalogs. It is the input to [ValidateGraph] and the base of the [NodeIR]
// fingerprinted by [ComputeIRFingerprint].
type ResolvedIR struct {
	// SchemaVersion is the IR schema version (echoed).
	SchemaVersion string `json:"schema_version"`
	// NodeID is the owning node identifier (echoed).
	NodeID string `json:"node_id"`
	// Inbounds are the resolved inbounds.
	Inbounds []ResolvedInbound `json:"inbounds"`
	// Outbounds are the resolved outbounds.
	Outbounds []ResolvedOutbound `json:"outbounds"`
}

// NodeIR is the minimal node-level Neutral IR view. The full [NodeIR] (with
// transport/security/route sub-models) is assembled by C11-F04 BuildNodeIR,
// which is NOT in this milestone. This milestone defines only enough of NodeIR
// for [ComputeIRFingerprint] (C11-F05) to run over a resolved draft.
type NodeIR struct {
	// SchemaVersion is the IR schema version.
	SchemaVersion string `json:"schema_version"`
	// NodeID is the owning node identifier.
	NodeID string `json:"node_id"`
	// Inbounds are the resolved inbounds.
	Inbounds []ResolvedInbound `json:"inbounds"`
	// Outbounds are the resolved outbounds.
	Outbounds []ResolvedOutbound `json:"outbounds"`
}

// Severity is the severity of a single [Validation] finding.
type Severity string

const (
	// SeverityError is a blocking graph problem.
	SeverityError Severity = "error"
	// SeverityWarning is a non-blocking concern.
	SeverityWarning Severity = "warning"
)

// Validation is one structured finding inside a [ValidationReport]. It always
// carries a stable machine Code, a severity, and — per the catalog contract
// "错误带 object_id/path" — the object ID/type and a JSON-ish Path when
// applicable.
type Validation struct {
	// Severity is the finding severity.
	Severity Severity `json:"severity"`
	// Code is a stable machine code for the finding (e.g.
	// "validation.duplicate_tag", "validation.dangling_ref",
	// "validation.port_conflict").
	Code string `json:"code"`
	// Message is a short human-readable description.
	Message string `json:"message"`
	// ObjectID is the ID of the object the finding concerns, when applicable.
	ObjectID string `json:"object_id,omitempty"`
	// ObjectType is the kind of object (e.g. "inbound", "outbound").
	ObjectType string `json:"object_type,omitempty"`
	// Path is a JSON-ish pointer to the field/location, when applicable.
	Path string `json:"path,omitempty"`
}

// ValidationReport is the structured output of [ValidateGraph] (C11-F03). It is
// a list of [Validation] findings plus a convenience [ValidationReport.Valid]
// flag. It deliberately does NOT carry Xray JSON; producing that is PM06's job.
type ValidationReport struct {
	// Valid is true when there are no SeverityError findings.
	Valid bool `json:"valid"`
	// Findings are the individual validation findings, in a stable order.
	Findings []Validation `json:"findings"`
}

// resolveInput bundles the catalogs [ResolveReferences] needs. It is unexported
// because the public function takes the catalogs as direct arguments (matching
// the catalog signature ResolveReferences(draft, clients, profiles)).
type resolveInput struct {
	draft    NormalizedDraft
	clients  map[string]GlobalClient // by ID
	profiles map[string]Profile      // by ID
}
