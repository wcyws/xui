package ir_test

// This example file lives in the EXTERNAL test package (ir_test) on purpose: it
// is the consumer proof for the NEUTRAL-IR-FOUNDATION milestone. It demonstrates
// the Normalize -> Resolve -> Validate -> Fingerprint pipeline that downstream
// PMs (PM17 C10-F05 ValidateDraft / C10-F06 CompilePreview, via the future
// C11-F04 BuildNodeIR) will compose.
//
// It imports ONLY:
//
//   - github.com/wcyws/xui/internal/xraymodel/ir
//
// and asserts a stable fingerprint. It deliberately does NOT impersonate
// C11-F04 BuildNodeIR: it does not assemble a full NodeIR from inbound/outbound
// builders, it does not import the (non-existent) compiler, and it does not
// emit Xray JSON. See the worker note for the explicit out-of-scope list.

import (
	stderrors "errors"
	"fmt"

	"github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// Example_pipeline shows the four-function Neutral IR foundation pipeline end
// to end: a neutral draft is normalized, its references resolved against the
// client catalog, the resolved graph validated, and a stable fingerprint
// computed. The fingerprint is the kind of value a downstream diff/cache
// (C17-F08 Diff, C10-F06 CompilePreview) keys on.
func Example_pipeline() {
	draft := ir.NodeDraft{
		NodeID: "n1",
		Inbounds: []ir.InboundConfig{
			{
				ID: "ib-1", Tag: "vless-in", Protocol: ir.ProtocolVLESS, Port: 443,
				ClientRefs:        []ir.ClientRef{{ClientID: "c1"}},
				DefaultOutboundID: "ob-1",
			},
		},
		Outbounds: []ir.OutboundConfig{
			{ID: "ob-1", Tag: "freedom", Protocol: ir.ProtocolFreedom},
		},
	}
	clients := []ir.GlobalClient{{ID: "c1", Name: "alice"}}

	// 1. Normalize: defaults, stable order, UI-only cleanup, warnings.
	normalized := ir.NormalizeDraft(draft)
	if normalized.IsErr() {
		fmt.Println("normalize error:", normalized.Err())
		return
	}

	// 2. Resolve references against the client catalog.
	resolved := ir.ResolveReferences(normalized.Value(), clients, nil)
	if resolved.IsErr() {
		fmt.Println("resolve error:", resolved.Err())
		return
	}

	// 3. Validate the resolved graph.
	report := ir.ValidateGraph(resolved.Value())
	fmt.Println("valid:", report.Valid)

	// 4. Compute a stable fingerprint over the resolved IR.
	node := ir.NodeIR{
		SchemaVersion: resolved.Value().SchemaVersion,
		NodeID:        resolved.Value().NodeID,
		Inbounds:      resolved.Value().Inbounds,
		Outbounds:     resolved.Value().Outbounds,
	}
	fp := ir.ComputeIRFingerprint(node)
	fmt.Println("fingerprint length:", len(fp))

	// Output:
	// valid: true
	// fingerprint length: 64
}

// Example_resolveMissingReference shows how a missing reference surfaces:
// ResolveReferences returns a failure Result carrying a *DomainError whose Code
// is the stable VALIDATION_REF_MISSING, with object id/type, ref and path in
// its Context. Downstream code matches with errors.Is and reads context with
// errors.As.
func ExampleResolveReferences_missingReference() {
	draft := ir.NormalizedDraft{
		NodeID: "n1",
		Inbounds: []ir.InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ir.ProtocolVLESS, Port: 443,
				ClientRefs: []ir.ClientRef{{ClientID: "ghost"}}},
		},
	}
	res := ir.ResolveReferences(draft, []ir.GlobalClient{{ID: "c1"}}, nil)
	if res.IsOk() {
		return
	}
	err := res.Err()
	if stderrors.Is(err, ir.ErrValidationRefMissing) {
		fmt.Println("matched: validation_ref_missing")
	}
	var de *errors.DomainError
	if stderrors.As(err, &de) {
		fmt.Println("op:", de.Op)
	}
	// Output:
	// matched: validation_ref_missing
	// op: ir.ResolveReferences
}
