package ir

import (
	"sort"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

// NormalizeDraft (C11-F01) returns a stable, default-filled, UI-cleaned copy of
// the input draft together with the warnings produced along the way.
//
// Contract:
//
//   - The caller's input is NEVER mutated. All normalization is performed on a
//     deep copy (slices, maps, and [RawMessage] bytes are cloned), so the
//     returned [NormalizedDraft] shares no writable storage with the input.
//   - Processing order is stable: inbounds first, then outbounds; within each,
//     the slice is sorted by a stable key (inbound: (tag, id, port);
//     outbound: (tag, id)), and per-object fields are normalized in a fixed
//     sequence. Empty collections become empty (non-nil) slices so downstream
//     code never has to distinguish nil from empty.
//   - Defaults: inbound Listen defaults to "0.0.0.0"; SchemaVersion defaults to
//     [SchemaVersionV1]. Port 0 is left as-is (it means "unset") so that
//     [ValidateGraph] can flag it; normalization is not the place to invent a
//     port.
//   - UI-only fields ([InboundConfig.UIOnlyFields], [OutboundConfig.UIOnlyFields])
//     are dropped from the normalized form; they are never part of the
//     fingerprint.
//   - Warnings are emitted for recoverable oddities (empty tag, empty ID, port
//     unset, duplicate tags pre-sort). They are non-fatal.
//
// NormalizeDraft returns a [result.Result] whose failure carries an
// [ErrValidationNormalize] error only when the input is structurally unreadable
// (e.g. a nil draft). Sub-optimal input is reported as warnings, not errors.
func NormalizeDraft(draft NodeDraft) result.Result[NormalizedDraft] {
	if err := validateDraftShape(&draft); err != nil {
		return result.Err[NormalizedDraft](err)
	}

	out := NormalizedDraft{
		SchemaVersion: draft.SchemaVersion,
		NodeID:        draft.NodeID,
	}
	if out.SchemaVersion == "" {
		out.SchemaVersion = SchemaVersionV1
	}

	var warnings []Warning
	tagCount := map[string]int{}

	// Inbounds first.
	out.Inbounds = make([]InboundConfig, 0, len(draft.Inbounds))
	for i := range draft.Inbounds {
		src := &draft.Inbounds[i]
		tagCount[src.Tag]++
		ib, w := normalizeInbound(src)
		out.Inbounds = append(out.Inbounds, ib)
		warnings = append(warnings, w...)
	}
	// Warn about duplicate tags observed pre-sort (the canonical order is the
	// post-sort slice; the duplicate-tag *error* is reported by ValidateGraph).
	for tag, n := range tagCount {
		if n > 1 {
			warnings = append(warnings, Warning{
				Code:     "normalize.duplicate_tag",
				Message:  "inbound tag appears more than once before canonical sort",
				ObjectID: tag,
			})
		}
	}
	sort.SliceStable(out.Inbounds, func(i, j int) bool {
		return inboundLess(&out.Inbounds[i], &out.Inbounds[j])
	})

	// Outbounds next.
	out.Outbounds = make([]OutboundConfig, 0, len(draft.Outbounds))
	outboundTagCount := map[string]int{}
	for i := range draft.Outbounds {
		src := &draft.Outbounds[i]
		outboundTagCount[src.Tag]++
		ob, w := normalizeOutbound(src)
		out.Outbounds = append(out.Outbounds, ob)
		warnings = append(warnings, w...)
	}
	for tag, n := range outboundTagCount {
		if n > 1 {
			warnings = append(warnings, Warning{
				Code:     "normalize.duplicate_tag",
				Message:  "outbound tag appears more than once before canonical sort",
				ObjectID: tag,
			})
		}
	}
	sort.SliceStable(out.Outbounds, func(i, j int) bool {
		return outboundLess(&out.Outbounds[i], &out.Outbounds[j])
	})

	// Warnings are part of the normalized result, so their complete order must
	// not depend on caller slice order or map iteration order.
	stableSortWarnings(warnings)
	out.Warnings = warnings
	return result.Ok(out)
}

// validateDraftShape returns an [ErrValidationNormalize] error when the draft is
// structurally unreadable. A nil pointer-equivalent (the zero NodeDraft) is
// allowed and yields an empty NormalizedDraft; only an explicit nil-into-draft
// is rejected.
func validateDraftShape(draft *NodeDraft) error {
	if draft == nil {
		return derr.New(CodeValidationNormalize, "neutral ir: draft is nil").
			WithOp("ir.NormalizeDraft")
	}
	return nil
}

// normalizeInbound returns a deep-copied, default-filled inbound plus warnings.
// The source is read only.
func normalizeInbound(src *InboundConfig) (InboundConfig, []Warning) {
	ib := InboundConfig{
		ID:                src.ID,
		Tag:               src.Tag,
		Protocol:          src.Protocol,
		Listen:            src.Listen,
		Port:              src.Port,
		ProfileRefs:       cloneProfileRefs(src.ProfileRefs),
		DefaultOutboundID: src.DefaultOutboundID,
		TrafficPolicyRef:  src.TrafficPolicyRef,
		ProtocolConfig:    cloneRawMessage(src.ProtocolConfig),
	}
	if ib.Listen == "" {
		ib.Listen = "0.0.0.0"
	}
	// Deep-copy and de-nil the ordered client refs.
	if len(src.ClientRefs) == 0 {
		ib.ClientRefs = []ClientRef{}
	} else {
		ib.ClientRefs = make([]ClientRef, len(src.ClientRefs))
		copy(ib.ClientRefs, src.ClientRefs)
	}
	// Drop UI-only fields entirely; they are never part of the IR/fingerprint.
	ib.UIOnlyFields = nil

	var warnings []Warning
	if ib.ID == "" {
		warnings = append(warnings, Warning{
			Code:     "normalize.empty_id",
			Message:  "inbound has an empty id",
			ObjectID: ib.Tag,
			Path:     "inbounds[].id",
		})
	}
	if ib.Tag == "" {
		warnings = append(warnings, Warning{
			Code:     "normalize.empty_tag",
			Message:  "inbound has an empty tag",
			ObjectID: ib.ID,
			Path:     "inbounds[].tag",
		})
	}
	if ib.Port == 0 {
		warnings = append(warnings, Warning{
			Code:     "normalize.unset_port",
			Message:  "inbound port is unset (0)",
			ObjectID: ib.ID,
			Path:     "inbounds[].port",
		})
	}
	return ib, warnings
}

// normalizeOutbound returns a deep-copied, default-filled outbound plus
// warnings. The source is read only.
func normalizeOutbound(src *OutboundConfig) (OutboundConfig, []Warning) {
	ob := OutboundConfig{
		ID:                   src.ID,
		Tag:                  src.Tag,
		Protocol:             src.Protocol,
		SendThrough:          src.SendThrough,
		DependencyOutboundID: src.DependencyOutboundID,
		ProtocolConfig:       cloneRawMessage(src.ProtocolConfig),
	}
	ob.UIOnlyFields = nil

	var warnings []Warning
	if ob.ID == "" {
		warnings = append(warnings, Warning{
			Code:     "normalize.empty_id",
			Message:  "outbound has an empty id",
			ObjectID: ob.Tag,
			Path:     "outbounds[].id",
		})
	}
	if ob.Tag == "" {
		warnings = append(warnings, Warning{
			Code:     "normalize.empty_tag",
			Message:  "outbound has an empty tag",
			ObjectID: ob.ID,
			Path:     "outbounds[].tag",
		})
	}
	return ob, warnings
}

// inboundLess is the stable canonical order for inbounds: (tag, id, port).
func inboundLess(a, b *InboundConfig) bool {
	if a.Tag != b.Tag {
		return a.Tag < b.Tag
	}
	if a.ID != b.ID {
		return a.ID < b.ID
	}
	return a.Port < b.Port
}

// outboundLess is the stable canonical order for outbounds: (tag, id).
func outboundLess(a, b *OutboundConfig) bool {
	if a.Tag != b.Tag {
		return a.Tag < b.Tag
	}
	return a.ID < b.ID
}

// stableSortWarnings imposes a total order on the complete warning value. It
// deliberately includes every field so equivalent drafts produce identical
// warning slices even when warning generation originally visited a map in a
// different order.
func stableSortWarnings(warnings []Warning) {
	sort.Slice(warnings, func(i, j int) bool {
		a, b := warnings[i], warnings[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.ObjectID != b.ObjectID {
			return a.ObjectID < b.ObjectID
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.Message < b.Message
	})
}

func cloneProfileRefs(refs []ProfileRef) []ProfileRef {
	if len(refs) == 0 {
		return []ProfileRef{}
	}
	cp := make([]ProfileRef, len(refs))
	copy(cp, refs)
	return cp
}

// cloneRawMessage returns a copy of m's bytes, or nil if m is empty/nil. This
// keeps the normalized IR from aliasing the caller's [RawMessage] buffers.
func cloneRawMessage(m []byte) []byte {
	if len(m) == 0 {
		return nil
	}
	cp := make([]byte, len(m))
	copy(cp, m)
	return cp
}
