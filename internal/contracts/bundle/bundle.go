package bundle

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ---------------------------------------------------------------------------
// Schema version
// ---------------------------------------------------------------------------

// SchemaVersionV2 is the only supported Bundle Manifest schema version.
const SchemaVersionV2 = "bundle.xui/v2"

// ---------------------------------------------------------------------------
// Component kinds and media types
// ---------------------------------------------------------------------------

// Kind identifies the type of a component inside a Bundle. The two well-known
// kinds produced by PM07 and consumed by PM08 are defined as constants below;
// callers may also use their own Kind values for forward compatibility.
type Kind string

const (
	// KindCoreConfig is the final target Core JSON config artifact. It is
	// carried as opaque JSON; this package does not parse Core semantics.
	KindCoreConfig Kind = "core-config"
	// KindTrafficPolicy is an independent TrafficPolicyDocument. It is applied
	// verbatim by the Node and does NOT rewrite any Traffic Draft.
	KindTrafficPolicy Kind = "traffic-policy"
)

// Default media types for the well-known kinds. Callers are free to override
// ComponentDescriptor.MediaType when constructing a component.
const (
	// MediaTypeCoreConfig is the default media type for KindCoreConfig.
	MediaTypeCoreConfig = "application/vnd.xui.core-config.v1+json"
	// MediaTypeTrafficPolicy is the default media type for KindTrafficPolicy.
	MediaTypeTrafficPolicy = "application/vnd.xui.traffic-policy.v1+json"
)

// ---------------------------------------------------------------------------
// Manifest
// ---------------------------------------------------------------------------

// Manifest is the declarative description of what a Bundle targets and what it
// contains. It is the part of a Bundle that PM08 inspects to plan the apply
// pipeline before opening any component payload.
type Manifest struct {
	// SchemaVersion is the bundle schema version. Always SchemaVersionV2 for
	// bundles produced by the current code.
	SchemaVersion string `json:"schemaVersion"`
	// NodeID is the target Node identifier for this Bundle.
	NodeID string `json:"nodeId"`
	// RevisionID identifies the center configuration revision represented by the
	// Bundle.
	RevisionID string `json:"revisionId"`
	// CoreType identifies the target Core. P0 uses "xray"; future adapters can
	// reuse the envelope without changing the Bundle shape.
	CoreType string `json:"core_type"`
	// CoreVersion is the explicit target Core version.
	CoreVersion string `json:"core_version"`
	// Components lists the components carried by the Bundle. The Manifest is
	// descriptive; the payload bytes live inside the Bundle itself.
	Components []ComponentDescriptor `json:"components"`
}

// ---------------------------------------------------------------------------
// ComponentDescriptor
// ---------------------------------------------------------------------------

// ComponentDescriptor describes one named artifact inside a Bundle. The
// payload itself is opaque JSON ([json.RawMessage]); this package does not
// interpret its contents.
type ComponentDescriptor struct {
	// Name is a short human-readable name for the component, e.g.
	// "core-config" or "traffic-policy".
	Name string `json:"name"`
	// Kind classifies the component. Use the Kind* constants for the two
	// well-known kinds; other values are allowed for forward compatibility.
	Kind Kind `json:"kind"`
	// MediaType is an optional content-type hint for the payload.
	MediaType string `json:"mediaType,omitempty"`
	// Digest is an OPTIONAL descriptive digest in "algo:hex" form (e.g.
	// "sha256:abcd..."). It is informational only; this package and the Node
	// apply pipeline do not perform cryptographic verification in this contract.
	Digest string `json:"digest,omitempty"`
	// JSON is the opaque component payload. It is valid JSON carried verbatim.
	JSON json.RawMessage `json:"json"`
}

// ---------------------------------------------------------------------------
// Bundle (opaque container)
// ---------------------------------------------------------------------------

// wireBundle is the stable on-the-wire shape for a Bundle. It is unexported so
// the public Bundle type stays opaque; JSON (un)marshaling translates between
// the two. Keeping this shape separate lets the public API evolve without
// changing what PM08 sees on the wire.
type wireBundle struct {
	Manifest   Manifest              `json:"manifest"`
	Components []ComponentDescriptor `json:"components"`
}

// Bundle is the opaque container shipped from Controller (PM07) to Node (PM08).
//
// A Bundle carries exactly one Manifest plus its component payloads. Two
// well-known components are surfaced through typed accessors:
//
//   - CoreConfig: the final target Core config artifact (KindCoreConfig).
//   - TrafficPolicy: an independent TrafficPolicyDocument (KindTrafficPolicy).
//
// The TrafficPolicyDocument is INDEPENDENT: it is applied verbatim and does
// NOT rewrite any Traffic Draft on either side.
//
// Bundle's exported methods are the supported API. Its fields are unexported
// so that callers cannot construct an invalid Bundle by hand; use NewBundle.
type Bundle struct {
	manifest   Manifest
	components []ComponentDescriptor
}

// NewBundle constructs a Bundle from a Manifest. The Manifest.Components field
// is descriptive only; use Bundle.AddComponent to attach the actual payloads
// (the descriptor is mirrored into the Manifest on add).
func NewBundle(m Manifest) *Bundle {
	m.Components = nil // manifest keeps a description; payloads attached via AddComponent
	return &Bundle{manifest: m}
}

// Manifest returns the Bundle's Manifest. The returned Manifest.Components
// slice reflects the components that were added via AddComponent.
func (b *Bundle) Manifest() Manifest {
	out := b.manifest
	out.Components = make([]ComponentDescriptor, len(b.components))
	copy(out.Components, b.components)
	return out
}

// AddComponent attaches a component payload to the Bundle and records its
// descriptor in the Manifest. Adding a second component with the same Kind as
// a well-known kind (KindCoreConfig / KindTrafficPolicy) replaces the
// previous one of that kind.
func (b *Bundle) AddComponent(d ComponentDescriptor) error {
	if d.JSON == nil {
		return errors.New("bundle: component JSON payload is nil")
	}
	if d.Kind == "" {
		return errors.New("bundle: component Kind is empty")
	}
	if !json.Valid(d.JSON) {
		return fmt.Errorf("bundle: component %q JSON payload is not valid JSON", d.Name)
	}
	// Replace an existing component of the same kind to keep invariants tight.
	next := make([]ComponentDescriptor, 0, len(b.components)+1)
	replaced := false
	for _, existing := range b.components {
		if existing.Kind == d.Kind {
			replaced = true
			continue
		}
		next = append(next, existing)
	}
	_ = replaced
	next = append(next, d)
	b.components = next
	b.manifest.Components = append([]ComponentDescriptor(nil), next...)
	return nil
}

// Components returns the component descriptors the Bundle carries, in
// insertion order. The returned slice is a defensive copy.
func (b *Bundle) Components() []ComponentDescriptor {
	out := make([]ComponentDescriptor, len(b.components))
	copy(out, b.components)
	return out
}

// CoreConfig returns the final target Core JSON config artifact
// (KindCoreConfig) as opaque JSON. It returns nil if no such component is
// present.
func (b *Bundle) CoreConfig() json.RawMessage {
	if c := b.find(KindCoreConfig); c != nil {
		return c.JSON
	}
	return nil
}

// TrafficPolicy returns the independent TrafficPolicyDocument
// (KindTrafficPolicy) as opaque JSON. It returns nil if no such component is
// present. The document is applied verbatim and does NOT rewrite any Draft.
func (b *Bundle) TrafficPolicy() json.RawMessage {
	if c := b.find(KindTrafficPolicy); c != nil {
		return c.JSON
	}
	return nil
}

// find returns the first component of the given Kind, or nil if none.
func (b *Bundle) find(k Kind) *ComponentDescriptor {
	for i := range b.components {
		if b.components[i].Kind == k {
			return &b.components[i]
		}
	}
	return nil
}

// MarshalJSON encodes the Bundle to its stable wire shape
// {"manifest": {...}, "components": [...]}.
func (b *Bundle) MarshalJSON() ([]byte, error) {
	w := wireBundle{
		Manifest:   b.manifest,
		Components: b.components,
	}
	if w.Components == nil {
		w.Components = []ComponentDescriptor{}
	}
	return json.Marshal(w)
}

// UnmarshalJSON decodes a Bundle from its wire shape. It does not parse the
// Core or Traffic payloads; they remain opaque [json.RawMessage].
func (b *Bundle) UnmarshalJSON(data []byte) error {
	var w wireBundle
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	b.manifest = w.Manifest
	b.components = w.Components
	if b.components == nil {
		b.components = nil // keep nil semantics consistent
	}
	return nil
}

// ---------------------------------------------------------------------------
// Apply result (Node -> Controller)
// ---------------------------------------------------------------------------

// StageName names one stage of the Node apply pipeline. The well-known stages
// executed by PM08 are defined as constants below.
type StageName string

const (
	// StageValidate validates the Bundle against the target Node.
	StageValidate StageName = "validate"
	// StageExtract extracts component payloads from the Bundle.
	StageExtract StageName = "extract"
	// StageApplyPolicy applies the TrafficPolicyDocument.
	StageApplyPolicy StageName = "apply-policy"
	// StageCheckConfig checks the extracted Core configuration.
	StageCheckConfig StageName = "check-config"
	// StageApplyConfig applies the extracted Core configuration.
	StageApplyConfig StageName = "apply-config"
	// StageReconcileLimits reconciles the known limits for the running config.
	StageReconcileLimits StageName = "reconcile-limits"
	// StageRestore restores the previous running configuration after failure.
	StageRestore StageName = "restore"
	// StageRecord records the deployment outcome.
	StageRecord StageName = "record"
)

// Status is the lifecycle status of a stage or overall apply.
type Status string

const (
	// StatusPending: stage has not started.
	StatusPending Status = "pending"
	// StatusRunning: stage is in progress.
	StatusRunning Status = "running"
	// StatusSucceeded: stage completed successfully.
	StatusSucceeded Status = "succeeded"
	// StatusFailed: stage failed (see StageResult.Error).
	StatusFailed Status = "failed"
	// StatusSkipped: stage was skipped because it was not required.
	StatusSkipped Status = "skipped"
)

// StageResult is the outcome of a single apply stage, reported by the Node.
type StageResult struct {
	// Name is the stage name; use one of the Stage* constants.
	Name StageName `json:"name"`
	// Status is the stage status; use one of the Status* constants.
	Status Status `json:"status"`
	// Error is a human-readable error message, populated when Status is Failed.
	Error string `json:"error,omitempty"`
	// Detail is an optional set of stage-specific summary key/value pairs.
	Detail map[string]string `json:"detail,omitempty"`
}

// ApplyResult is the structured result the Node returns to the Controller
// after applying a Bundle. It aggregates per-stage results plus an overall
// status.
type ApplyResult struct {
	// NodeID is the Node that produced this result.
	NodeID string `json:"nodeId"`
	// RevisionID identifies the requested configuration revision.
	RevisionID string `json:"revisionId"`
	// RunningRevisionID identifies the configuration revision known to be
	// running after the request. It is empty when the running revision is
	// unavailable or unknown.
	RunningRevisionID string `json:"runningRevisionId"`
	// CoreType identifies the target Core.
	CoreType string `json:"core_type"`
	// RuntimeState reports the observed running-state outcome. RuntimeStateUnknown
	// means the center does not know the receipt or runtime result; it does not
	// mean that the Node succeeded or recovered.
	RuntimeState RuntimeState `json:"runtimeState"`
	// Status is the overall apply status; StatusSucceeded is valid only after
	// the requested configuration is confirmed running and its matching policy
	// and known limits are confirmed. Policy persistence alone is insufficient.
	Status Status `json:"status"`
	// Stages is the ordered list of stage results.
	Stages []StageResult `json:"stages"`
}

// RuntimeState is the shared vocabulary for observed runtime results and
// center observation of the Node's running state.
type RuntimeState string

const (
	// RuntimeStateApplied means the requested configuration is confirmed running.
	RuntimeStateApplied RuntimeState = "applied"
	// RuntimeStateUnchanged means the previous configuration remained running
	// after a failed request.
	RuntimeStateUnchanged RuntimeState = "unchanged"
	// RuntimeStateRestored means the previous configuration was restored after a
	// failed request.
	RuntimeStateRestored RuntimeState = "restored"
	// RuntimeStateUnavailable means no running service is available.
	RuntimeStateUnavailable RuntimeState = "unavailable"
	// RuntimeStateUnknown means the center cannot observe the receipt or runtime
	// result; it does not express Node success or recovery.
	RuntimeStateUnknown RuntimeState = "unknown"
)

// AddStage appends a StageResult to ApplyResult.Stages. It is a convenience
// helper that returns the ApplyResult so calls can chain.
func (r *ApplyResult) AddStage(s StageResult) *ApplyResult {
	if r == nil {
		return r
	}
	r.Stages = append(r.Stages, s)
	return r
}

// ---------------------------------------------------------------------------
// Compile-time interface checks
// ---------------------------------------------------------------------------

var (
	_ json.Marshaler   = (*Bundle)(nil)
	_ json.Unmarshaler = (*Bundle)(nil)
)
