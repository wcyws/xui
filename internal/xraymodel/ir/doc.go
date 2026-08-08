// Package ir defines the XUI Neutral IR: the protocol- and version-stable
// intermediate representation that sits between the UI/Draft objects and the
// final Xray JSON compiled by PM06.
//
// The Neutral IR isolates the UI from concrete Xray version fields. P0 inbound
// protocol scope is VLESS and Hysteria2; outbound kinds remain broader. The
// types here expose neutral extension points ([ProtocolKind],
// [InboundConfig.ProtocolConfig]) so later Workers
// (C12/C13 builders, C11-F04 BuildNodeIR) can attach protocol-specific models
// without changing this layer's v1 surface.
//
// # Functions in this milestone (NEUTRAL-IR-FOUNDATION)
//
// This package implements the mechanical foundation of the Neutral IR pipeline:
//
//   - [NormalizeDraft] (C11-F01): fill defaults, sort deterministically, clean
//     UI-only fields, emit warnings; never mutates the caller's input.
//   - [ResolveReferences] (C11-F02): expand ClientRef / ProfileRef / tag
//     references against the supplied clients/profiles. A missing reference
//     yields a [ErrValidationRefMissing] error whose Context carries the
//     object ID/type, the unresolved reference, and the JSON-ish path.
//   - [ValidateGraph] (C11-F03): check duplicate IDs/tags, dangling
//     references, port conflicts, and inbound->outbound dependency
//     cycles/reachability at the Neutral IR layer. Returns a structured
//     [ValidationReport]; it does NOT emit Xray JSON.
//   - [ComputeIRFingerprint] (C11-F05): a stable SHA-256 over the
//     semantically-meaningful fields. Map order, slice order of unordered
//     sets, and incidental formatting differences do not change the result;
//     a genuine semantic change does.
//
// C11-F04 BuildNodeIR is intentionally NOT implemented here (it depends on the
// Inbound/Outbound builders); the example test shows the Normalize ->
// Resolve -> Validate -> Fingerprint pipeline only and does not impersonate
// BuildNodeIR.
//
// # Data boundary
//
// The types in this package are PM05's OWN minimal Neutral IR view. They do NOT
// copy or alias:
//
//   - PM17 Draft repository/persistence state (NodeDraft here is a neutral
//     in-memory view, not a persisted entity).
//   - PM04 GlobalClient repository/binding state.
//   - PM10 Traffic Policy state. Traffic Policy appears at most as an
//     independent reference ID/metadata ([InboundConfig.TrafficPolicyRef]); the
//     IR carries no quota and mutates no Draft.
//   - UI DTOs.
//
// # Ownership and dependency direction
//
//   - SOLE OWNER: PM05. The exported v1 field set is intended to be stable;
//     new optional fields may be added; existing ones will not be removed or
//     renamed without coordination.
//   - DEPENDENCIES: this package imports ONLY the standard library plus the
//     shared kernel:
//   - github.com/wcyws/xui/internal/contracts/errors  (DomainError/Code)
//   - github.com/wcyws/xui/internal/contracts/result  (Result[T])
//
// It MUST NOT import any business package, in particular nothing under
// internal/controller/**, internal/node/**, internal/xraymodel/inbound/**,
// internal/xraymodel/outbound/**, or the (not yet existing) compiler. The
// dependency direction is strictly contracts <- ir <- (future) builders; there
// is no cycle back into contracts beyond reading their exported types.
//
// This package contains NO business logic beyond the Neutral IR mechanical
// transforms themselves. It does not connect SSH/DB, does not persist Drafts,
// does not know HTTP, SQLite, Node runtime, logging or audit.
package ir
