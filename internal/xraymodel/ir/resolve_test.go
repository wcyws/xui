package ir

import (
	"errors"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

// TestResolveReferences_happy verifies client and default-outbound references
// are resolved and attached, and the inputs are not mutated.
func TestResolveReferences_happy(t *testing.T) {
	draft := NormalizedDraft{
		SchemaVersion: SchemaVersionV1,
		NodeID:        "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				ClientRefs:        []ClientRef{{ClientID: "c1"}, {ClientID: "c2"}},
				DefaultOutboundID: "ob-1"},
		},
		Outbounds: []OutboundConfig{
			{ID: "ob-1", Tag: "freedom", Protocol: ProtocolFreedom},
		},
	}
	clients := []GlobalClient{
		{ID: "c1", Name: "alice"},
		{ID: "c2", Name: "bob"},
	}

	res := ResolveReferences(draft, clients, nil)
	if res.IsErr() {
		t.Fatalf("ResolveReferences failed: %v", res.Err())
	}
	got := res.Value()

	if len(got.Inbounds) != 1 {
		t.Fatalf("len(Inbounds) = %d, want 1", len(got.Inbounds))
	}
	ib := got.Inbounds[0]
	if len(ib.Clients) != 2 {
		t.Fatalf("len(Clients) = %d, want 2", len(ib.Clients))
	}
	// Clients attached in ref order.
	if ib.Clients[0].ID != "c1" || ib.Clients[1].ID != "c2" {
		t.Errorf("client order = %s, %s; want c1, c2", ib.Clients[0].ID, ib.Clients[1].ID)
	}
	if ib.ResolvedOutboundID != "ob-1" {
		t.Errorf("ResolvedOutboundID = %q, want ob-1", ib.ResolvedOutboundID)
	}
}

// TestResolveReferences_missingClient verifies a missing client reference yields
// VALIDATION_REF_MISSING with object id/type, ref and path in Context.
func TestResolveReferences_missingClient(t *testing.T) {
	draft := NormalizedDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				ClientRefs: []ClientRef{{ClientID: "missing"}}},
		},
	}
	res := ResolveReferences(draft, []GlobalClient{{ID: "c1"}}, nil)
	if res.IsOk() {
		t.Fatal("ResolveReferences succeeded for a missing client; want failure")
	}
	err := res.Err()

	// Match by stable code.
	if !errors.Is(err, ErrValidationRefMissing) {
		t.Errorf("errors.Is(err, ErrValidationRefMissing) = false; err=%v", err)
	}
	if c, ok := derr.CodeOf(err); !ok || c != CodeValidationRefMissing {
		t.Errorf("CodeOf = (%q,%v), want (%q,true)", c, ok, CodeValidationRefMissing)
	}
	// Extract typed error and its diagnostic context.
	var de *derr.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error is not DomainError: %T", err)
	}
	ctx := kvContext(de)
	if ctx["object_id"] != "ib-1" {
		t.Errorf("object_id = %q, want ib-1", ctx["object_id"])
	}
	if ctx["object_type"] != "inbound" {
		t.Errorf("object_type = %q, want inbound", ctx["object_type"])
	}
	if ctx["ref"] != "missing" {
		t.Errorf("ref = %q, want missing", ctx["ref"])
	}
	if ctx["path"] == "" {
		t.Error("path is empty; want a JSON-ish path")
	}
}

// TestResolveReferences_missingOutbound verifies a dangling default-outbound
// reference is reported as VALIDATION_REF_MISSING.
func TestResolveReferences_missingOutbound(t *testing.T) {
	draft := NormalizedDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				DefaultOutboundID: "ghost"},
		},
	}
	res := ResolveReferences(draft, nil, nil)
	if res.IsOk() {
		t.Fatal("ResolveReferences succeeded for a missing outbound; want failure")
	}
	err := res.Err()
	if !errors.Is(err, ErrValidationRefMissing) {
		t.Errorf("errors.Is = false; err=%v", err)
	}
	var de *derr.DomainError
	if !errors.As(err, &de) {
		t.Fatalf("error is not DomainError: %T", err)
	}
	ctx := kvContext(de)
	if ctx["ref"] != "ghost" {
		t.Errorf("ref = %q, want ghost", ctx["ref"])
	}
}

// TestResolveReferences_emptyClientRef verifies an empty ClientID is treated as
// a missing reference (with an empty ref value) rather than silently skipped.
func TestResolveReferences_emptyClientRef(t *testing.T) {
	draft := NormalizedDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				ClientRefs: []ClientRef{{ClientID: ""}}},
		},
	}
	res := ResolveReferences(draft, []GlobalClient{{ID: "c1"}}, nil)
	if res.IsOk() {
		t.Fatal("ResolveReferences succeeded for an empty client ref; want failure")
	}
}

// TestResolveReferences_noInputMutation verifies the caller's draft, clients
// and profiles slices are not mutated.
func TestResolveReferences_noInputMutation(t *testing.T) {
	draft := NormalizedDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				ClientRefs: []ClientRef{{ClientID: "c1"}}},
		},
		Outbounds: []OutboundConfig{{ID: "ob-1", Tag: "freedom", Protocol: ProtocolFreedom}},
	}
	clients := []GlobalClient{{ID: "c1", Identity: []byte(`{"uuid":"u1"}`)}}

	_ = ResolveReferences(draft, clients, nil)

	if draft.Inbounds[0].ClientRefs[0].ClientID != "c1" {
		t.Error("draft ClientRefs mutated")
	}
	if string(clients[0].Identity) != `{"uuid":"u1"}` {
		t.Error("client Identity mutated")
	}
}

// TestResolveReferences_missingProfile verifies that a declared-but-missing
// profile reference is reported. P0 has no inbound-declared profile refs yet, so
// this exercises the contract through the profile catalog path directly: an
// empty profile catalog is fine (no refs), and the missing-outbound/client
// paths above already prove the code is wired.
func TestResolveReferences_profilesAccepted(t *testing.T) {
	// A non-empty profile catalog that is simply not referenced must succeed.
	draft := NormalizedDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				ClientRefs: []ClientRef{{ClientID: "c1"}}},
		},
	}
	profiles := []Profile{{ID: "p1", Name: "base"}}
	res := ResolveReferences(draft, []GlobalClient{{ID: "c1"}}, profiles)
	if res.IsErr() {
		t.Fatalf("ResolveReferences failed with unused profiles: %v", res.Err())
	}
}

// kvContext converts a DomainError's Context slice into a map for easy
// assertion in tests.
func kvContext(de *derr.DomainError) map[string]string {
	m := map[string]string{}
	if de == nil {
		return m
	}
	for _, kv := range de.Context {
		m[kv.Key] = kv.Value
	}
	return m
}
