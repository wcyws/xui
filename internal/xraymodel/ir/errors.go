package ir

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
)

// This file declares PM05's OWN stable, namespaced error codes for the Neutral
// IR pipeline. They are values of the shared [derr.Code] type (PM00), so they
// interoperate with errors.Is / errors.As / derr.CodeOf without modifying the
// shared kernel. Domain packages declare their own codes simply by adding
// [derr.Code] constants; this is the documented PM05 vocabulary.
//
// All codes are namespaced under "xray.ir." to avoid collisions with other
// domains. See the function-level errors in normalize.go / resolve.go /
// validate.go / fingerprint.go for how they are attached to a *DomainError with
// diagnostic Context (object_id / object_type / path / ...).

const (
	// CodeValidationRefMissing is returned by [ResolveReferences] (C11-F02) when
	// a draft references a client, profile, or tag that is not present in the
	// supplied catalogs. It is the machine code for the catalog-mandated
	// VALIDATION_REF_MISSING contract. The error Context carries object_id,
	// object_type, ref and path.
	CodeValidationRefMissing derr.Code = "xray.ir.validation_ref_missing"

	// CodeValidationGraph is returned for graph-level structural problems found
	// by [ValidateGraph] (C11-F03) that are surfaced as a hard error rather than
	// a non-fatal [Validation] entry (e.g. a graph that cannot be reasoned about
	// at all). Most graph problems are reported inside the [ValidationReport];
	// this code is reserved for the rare hard failure.
	CodeValidationGraph derr.Code = "xray.ir.validation_graph"

	// CodeValidationNormalize is returned by [NormalizeDraft] (C11-F01) only when
	// the input is structurally unreadable by the normalizer (not merely
	// sub-optimal, which is reported as warnings instead).
	CodeValidationNormalize derr.Code = "xray.ir.validation_normalize"
)

// Sentinel errors matching each code, so callers can use errors.Is without
// comparing strings. They are canonical *derr.DomainError instances; any
// DomainError sharing the same code compares equal to them via Is().
var (
	// ErrValidationRefMissing matches any DomainError with
	// CodeValidationRefMissing.
	ErrValidationRefMissing = derr.New(CodeValidationRefMissing, "neutral ir: referenced object is missing")

	// ErrValidationGraph matches any DomainError with CodeValidationGraph.
	ErrValidationGraph = derr.New(CodeValidationGraph, "neutral ir: graph validation failed")

	// ErrValidationNormalize matches any DomainError with
	// CodeValidationNormalize.
	ErrValidationNormalize = derr.New(CodeValidationNormalize, "neutral ir: draft cannot be normalized")
)
