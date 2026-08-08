package ir

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

// ResolveReferences (C11-F02) expands the neutral references carried by a
// normalized draft against the supplied client/profile catalogs, returning a
// [ResolvedIR].
//
// It resolves:
//
//   - Inbound ClientRefs -> [GlobalClient] entries from the clients catalog,
//     attached to each [ResolvedInbound.Clients].
//   - Inbound ProfileRefs -> [Profile] entries from the profiles catalog,
//     attached to each [ResolvedInbound.ResolvedProfiles]. Profile Config is
//     copied as opaque JSON and is not interpreted here.
//   - Inbound DefaultOutboundID -> a node-scoped outbound, recorded as
//     [ResolvedInbound.ResolvedOutboundID] when present.
//
// Missing references yield a failure [result.Result] whose error is a
// [ErrValidationRefMissing] ([CodeValidationRefMissing]) DomainError. Per the
// catalog contract "缺失引用返回 VALIDATION_REF_MISSING" and the spec "always
// include request/task/node/module/function context when available", the error
// carries diagnostic Context with the object ID/type, the unresolved reference,
// and a JSON-ish path. Callers can match with errors.Is(err, ErrValidationRefMissing)
// or extract the typed error with errors.As to read its Context.
//
// ResolveReferences does NOT mutate its inputs: the normalized draft, the
// clients slice, and the profiles slice are read only. The returned ResolvedIR
// owns copies of the resolved identity/config bytes.
func ResolveReferences(
	draft NormalizedDraft,
	clients []GlobalClient,
	profiles []Profile,
) result.Result[ResolvedIR] {
	clientIndex := indexClients(clients)
	profileIndex := indexProfiles(profiles)

	out := ResolvedIR{
		SchemaVersion: draft.SchemaVersion,
		NodeID:        draft.NodeID,
		Inbounds:      make([]ResolvedInbound, 0, len(draft.Inbounds)),
		Outbounds:     make([]ResolvedOutbound, 0, len(draft.Outbounds)),
	}

	// Outbounds: carry through (already normalized). Build an ID index so we can
	// resolve inbound DefaultOutboundID references.
	outboundIDs := make(map[string]int, len(draft.Outbounds))
	for i := range draft.Outbounds {
		ob := &draft.Outbounds[i]
		if ob.ID != "" {
			// Only the first occurrence wins; duplicates are a graph concern and
			// are reported by ValidateGraph, not here.
			if _, dup := outboundIDs[ob.ID]; !dup {
				outboundIDs[ob.ID] = i
			}
		}
		out.Outbounds = append(out.Outbounds, ResolvedOutbound{OutboundConfig: cloneOutboundConfig(ob)})
	}

	// Inbounds: resolve client refs, default-outbound ref, and profile refs.
	for i := range draft.Inbounds {
		ib := &draft.Inbounds[i]

		// Resolve client references.
		resolvedClients := make([]GlobalClient, 0, len(ib.ClientRefs))
		for j := range ib.ClientRefs {
			ref := ib.ClientRefs[j]
			if ref.ClientID == "" {
				return result.Err[ResolvedIR](refMissingError(
					"client reference is empty",
					ib.ID, "inbound", ref.ClientID,
					pathf("inbounds[%d].client_refs[%d].client_id", i, j),
				))
			}
			gc, ok := clientIndex[ref.ClientID]
			if !ok {
				return result.Err[ResolvedIR](refMissingError(
					"referenced client is missing",
					ib.ID, "inbound", ref.ClientID,
					pathf("inbounds[%d].client_refs[%d].client_id", i, j),
				))
			}
			resolvedClients = append(resolvedClients, cloneGlobalClient(&gc))
		}

		// Resolve default outbound reference (optional). An empty
		// DefaultOutboundID is allowed (no default); a non-empty one that does
		// not resolve is a missing reference.
		resolvedOutboundID := ""
		if ib.DefaultOutboundID != "" {
			if _, ok := outboundIDs[ib.DefaultOutboundID]; !ok {
				return result.Err[ResolvedIR](refMissingError(
					"referenced default outbound is missing",
					ib.ID, "inbound", ib.DefaultOutboundID,
					pathf("inbounds[%d].default_outbound_id", i),
				))
			}
			resolvedOutboundID = ib.DefaultOutboundID
		}

		// Resolve explicitly declared profile references. The profile payload stays
		// opaque to this layer; only identity and catalog presence are handled.
		resolvedProfiles := make([]Profile, 0, len(ib.ProfileRefs))
		for j := range ib.ProfileRefs {
			pref := ib.ProfileRefs[j]
			if pref.ProfileID == "" {
				return result.Err[ResolvedIR](refMissingError(
					"profile reference is empty",
					ib.ID, "inbound", pref.ProfileID,
					pathf("inbounds[%d].profile_refs[%d].profile_id", i, j),
				))
			}
			profile, ok := profileIndex[pref.ProfileID]
			if !ok {
				return result.Err[ResolvedIR](refMissingError(
					"referenced profile is missing",
					ib.ID, "inbound", pref.ProfileID,
					pathf("inbounds[%d].profile_refs[%d].profile_id", i, j),
				))
			}
			resolvedProfiles = append(resolvedProfiles, cloneProfile(&profile))
		}

		out.Inbounds = append(out.Inbounds, ResolvedInbound{
			InboundConfig:      cloneInboundConfig(ib),
			Clients:            resolvedClients,
			ResolvedProfiles:   resolvedProfiles,
			ResolvedOutboundID: resolvedOutboundID,
		})
	}

	return result.Ok(out)
}

// refMissingError builds the canonical VALIDATION_REF_MISSING DomainError with
// the diagnostic context the catalog requires.
func refMissingError(message, objectID, objectType, ref, path string) *derr.DomainError {
	return derr.New(CodeValidationRefMissing, message).
		WithOp("ir.ResolveReferences").
		WithContext(
			"object_id", objectID,
			"object_type", objectType,
			"ref", ref,
			"path", path,
		)
}

// pathf formats a JSON-ish path. It is a tiny wrapper so the call sites stay
// readable; we avoid fmt to keep the package dependency-light, but path indexing
// needs integers, so a minimal formatter is inlined here.
func pathf(format string, args ...any) string {
	return sprintf(format, args...)
}

// indexClients builds an ID -> GlobalClient index from the slice catalog.
func indexClients(clients []GlobalClient) map[string]GlobalClient {
	m := make(map[string]GlobalClient, len(clients))
	for i := range clients {
		c := &clients[i]
		if c.ID == "" {
			continue
		}
		if _, dup := m[c.ID]; !dup {
			m[c.ID] = *c
		}
	}
	return m
}

// indexProfiles builds an ID -> Profile index from the slice catalog.
func indexProfiles(profiles []Profile) map[string]Profile {
	m := make(map[string]Profile, len(profiles))
	for i := range profiles {
		p := &profiles[i]
		if p.ID == "" {
			continue
		}
		if _, dup := m[p.ID]; !dup {
			m[p.ID] = *p
		}
	}
	return m
}
