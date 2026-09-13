// Package bundle defines the minimal, stable shared contract for moving a
// compiled deployment between the Controller (PM07) and the Node (PM08).
//
// This package is the single owner of the on-the-wire shapes that cross the
// Controller/Node boundary for bundle delivery and apply-result reporting:
//
//   - Manifest: declarative description of what a Bundle targets
//     (schema/version, Node, revision, Core, components).
//   - ComponentDescriptor: one named artifact inside the Bundle, carried as
//     opaque JSON. Two well-known kinds are defined here as constants:
//     the final target Core JSON config artifact (KindCoreConfig) and an independent
//     TrafficPolicyDocument (KindTrafficPolicy).
//   - Bundle: the opaque container for a Manifest plus its components. It
//     carries BOTH the final target Core JSON artifact AND an independent
//     TrafficPolicyDocument as opaque [json.RawMessage] payloads. The
//     TrafficPolicyDocument is INDEPENDENT: it is applied verbatim by the
//     Node and never rewrites any Traffic Draft on either side.
//   - StageResult / ApplyResult: the structured per-stage outcome the Node
//     returns to the Controller after applying a Bundle.
//
// Ownership and dependency direction:
//
//   - SOLE OWNER: PM07. Field-level changes are gated on PM07 review.
//   - CONSUMER:   PM08 (Node apply pipeline). PM08 depends on these types
//     but does not modify them.
//   - DEPENDENCIES: this package imports only the standard library
//     (encoding/json, errors, fmt). It MUST NOT import any business package,
//     in particular nothing under internal/controller/** or internal/node/**.
//     The dependency direction is strictly contracts <- business code.
//
// This package contains NO business logic. It does not parse Core config
// semantics, Traffic semantics, or Draft structure. All payloads are opaque
// [json.RawMessage]; PM10 owns the Traffic domain's typed shape, which this
// contract deliberately does not freeze.
package bundle
