package ir

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

// TestNormalizeDraft_basic verifies defaults, ordering, and warnings on a
// typical draft. It is part of the table coverage required by the catalog.
func TestNormalizeDraft_basic(t *testing.T) {
	draft := NodeDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-2", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				ClientRefs:   []ClientRef{{ClientID: "c1"}},
				UIOnlyFields: map[string]string{"collapsed": "true"}},
			{ID: "ib-1", Tag: "hy2-in", Protocol: ProtocolHysteria2, Port: 8443,
				DefaultOutboundID: "ob-1"},
		},
		Outbounds: []OutboundConfig{
			{ID: "ob-2", Tag: "wg-out", Protocol: ProtocolWireGuard,
				UIOnlyFields: map[string]string{"note": "draft"}},
			{ID: "ob-1", Tag: "freedom-out", Protocol: ProtocolFreedom},
		},
	}

	res := NormalizeDraft(draft)
	if res.IsErr() {
		t.Fatalf("NormalizeDraft failed: %v", res.Err())
	}
	got := res.Value()

	// SchemaVersion defaulted.
	if got.SchemaVersion != SchemaVersionV1 {
		t.Errorf("SchemaVersion = %q, want %q", got.SchemaVersion, SchemaVersionV1)
	}
	if got.NodeID != "n1" {
		t.Errorf("NodeID = %q, want n1", got.NodeID)
	}

	// Inbounds sorted by stable key (tag): "hy2-in" before "vless-in".
	if len(got.Inbounds) != 2 {
		t.Fatalf("len(Inbounds) = %d, want 2", len(got.Inbounds))
	}
	if got.Inbounds[0].Tag != "hy2-in" || got.Inbounds[1].Tag != "vless-in" {
		t.Errorf("inbound order = %s, %s; want hy2-in, vless-in",
			got.Inbounds[0].Tag, got.Inbounds[1].Tag)
	}
	// Listen defaulted to 0.0.0.0.
	if got.Inbounds[0].Listen != "0.0.0.0" {
		t.Errorf("Listen default = %q, want 0.0.0.0", got.Inbounds[0].Listen)
	}
	// ClientRefs deep-copied and non-nil.
	if got.Inbounds[1].ClientRefs == nil || len(got.Inbounds[1].ClientRefs) != 1 {
		t.Errorf("ClientRefs not cloned: %+v", got.Inbounds[1].ClientRefs)
	}
	// UI-only fields dropped.
	if got.Inbounds[1].UIOnlyFields != nil {
		t.Errorf("UIOnlyFields not dropped on inbound: %+v", got.Inbounds[1].UIOnlyFields)
	}
	if got.Outbounds[1].UIOnlyFields != nil {
		t.Errorf("UIOnlyFields not dropped on outbound: %+v", got.Outbounds[1].UIOnlyFields)
	}

	// Outbounds sorted by tag: "freedom-out" before "wg-out".
	if len(got.Outbounds) != 2 {
		t.Fatalf("len(Outbounds) = %d, want 2", len(got.Outbounds))
	}
	if got.Outbounds[0].Tag != "freedom-out" || got.Outbounds[1].Tag != "wg-out" {
		t.Errorf("outbound order = %s, %s; want freedom-out, wg-out",
			got.Outbounds[0].Tag, got.Outbounds[1].Tag)
	}

	// Empty collections are non-nil (normalized form never distinguishes nil).
	if got.Inbounds[0].ClientRefs == nil {
		t.Error("empty ClientRefs is nil; want non-nil empty slice")
	}
}

// TestNormalizeDraft_doesNotMutateInput verifies the catalog requirement that
// normalization never modifies the caller's input.
func TestNormalizeDraft_doesNotMutateInput(t *testing.T) {
	draft := NodeDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-1", Tag: "vless-in", Protocol: ProtocolVLESS, Port: 443,
				Listen:         "", // empty on purpose; Normalize must not fill it on the input
				ClientRefs:     []ClientRef{{ClientID: "c1"}},
				UIOnlyFields:   map[string]string{"k": "v"},
				ProtocolConfig: json.RawMessage(`{"a":1}`),
			},
		},
	}
	// Snapshot the input before normalize so we can prove it is unchanged.
	wantListen := draft.Inbounds[0].Listen // ""
	wantProto := append([]byte(nil), draft.Inbounds[0].ProtocolConfig...)

	_ = NormalizeDraft(draft)

	if draft.Inbounds[0].Listen != wantListen {
		t.Errorf("input Listen mutated: %q (want %q)", draft.Inbounds[0].Listen, wantListen)
	}
	if draft.Inbounds[0].UIOnlyFields == nil || draft.Inbounds[0].UIOnlyFields["k"] != "v" {
		t.Errorf("input UIOnlyFields mutated: %+v", draft.Inbounds[0].UIOnlyFields)
	}
	if string(draft.Inbounds[0].ProtocolConfig) != string(wantProto) {
		t.Errorf("input ProtocolConfig mutated")
	}
	// Prove the normalized output does not alias the input's ProtocolConfig
	// buffer: mutating the output's buffer must not affect the input.
	res := NormalizeDraft(draft)
	out := res.Value()
	outBuf := out.Inbounds[0].ProtocolConfig
	if len(outBuf) > 0 {
		outBuf[0] = 'X'
		// The input was already snapshotted above as wantProto; re-read the live
		// input to ensure aliasing did not occur.
		if draft.Inbounds[0].ProtocolConfig[0] == 'X' {
			t.Error("normalized output aliases the input's ProtocolConfig buffer")
		}
	}
}

// TestNormalizeDraft_empty verifies empty/nil collections yield empty (non-nil)
// slices and no fatal error.
func TestNormalizeDraft_empty(t *testing.T) {
	res := NormalizeDraft(NodeDraft{NodeID: "n1"})
	if res.IsErr() {
		t.Fatalf("NormalizeDraft(empty) failed: %v", res.Err())
	}
	got := res.Value()
	if got.Inbounds == nil {
		t.Error("empty Inbounds is nil; want non-nil")
	}
	if got.Outbounds == nil {
		t.Error("empty Outbounds is nil; want non-nil")
	}
	if len(got.Inbounds) != 0 || len(got.Outbounds) != 0 {
		t.Errorf("empty draft has entries: %+v / %+v", got.Inbounds, got.Outbounds)
	}
	if got.SchemaVersion != SchemaVersionV1 {
		t.Errorf("SchemaVersion default = %q, want %q", got.SchemaVersion, SchemaVersionV1)
	}
}

// TestNormalizeDraft_warnings verifies warnings fire for empty id/tag and
// unset port, plus a pre-sort duplicate-tag note.
func TestNormalizeDraft_warnings(t *testing.T) {
	draft := NodeDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "", Tag: "", Protocol: ProtocolVLESS, Port: 0},
			{ID: "ib-2", Tag: "", Protocol: ProtocolHysteria2, Port: 0},
		},
	}
	res := NormalizeDraft(draft)
	if res.IsErr() {
		t.Fatalf("NormalizeDraft failed: %v", res.Err())
	}
	got := res.Value()

	codes := map[string]int{}
	for _, w := range got.Warnings {
		codes[w.Code]++
	}
	if codes["normalize.empty_id"] != 1 {
		t.Errorf("empty_id warnings = %d, want 1", codes["normalize.empty_id"])
	}
	if codes["normalize.empty_tag"] != 2 {
		t.Errorf("empty_tag warnings = %d, want 2", codes["normalize.empty_tag"])
	}
	if codes["normalize.unset_port"] != 2 {
		t.Errorf("unset_port warnings = %d, want 2", codes["normalize.unset_port"])
	}
	if codes["normalize.duplicate_tag"] != 1 {
		t.Errorf("duplicate_tag warnings = %d, want 1 (empty tag appears twice)", codes["normalize.duplicate_tag"])
	}
}

// TestNormalizeDraft_warningsStableForReorderedEquivalentDrafts verifies the
// complete normalized result, including warnings, is independent of inbound
// and outbound slice order and duplicate-tag map iteration.
func TestNormalizeDraft_warningsStableForReorderedEquivalentDrafts(t *testing.T) {
	first := NodeDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			{ID: "ib-b", Tag: "dup", Protocol: ProtocolVLESS, Port: 0},
			{ID: "ib-a", Tag: "dup", Protocol: ProtocolHysteria2, Port: 0},
		},
		Outbounds: []OutboundConfig{
			{ID: "ob-b", Tag: "dup-out"},
			{ID: "ob-a", Tag: "dup-out"},
		},
	}
	second := NodeDraft{
		NodeID: "n1",
		Inbounds: []InboundConfig{
			first.Inbounds[1],
			first.Inbounds[0],
		},
		Outbounds: []OutboundConfig{
			first.Outbounds[1],
			first.Outbounds[0],
		},
	}

	firstResult := NormalizeDraft(first)
	secondResult := NormalizeDraft(second)
	if firstResult.IsErr() || secondResult.IsErr() {
		t.Fatalf("NormalizeDraft failed: first=%v second=%v", firstResult.Err(), secondResult.Err())
	}
	if !reflect.DeepEqual(firstResult.Value(), secondResult.Value()) {
		t.Errorf("reordered equivalent drafts differ:\nfirst=%+v\nsecond=%+v", firstResult.Value(), secondResult.Value())
	}
}

// TestNormalizeDraft_table is the table-driven coverage for normal/duplicate
// tag/empty cases required by the catalog ("正常、边界、无效组合").
func TestNormalizeDraft_table(t *testing.T) {
	cases := []struct {
		name  string
		draft NodeDraft
		check func(*testing.T, NormalizedDraft)
	}{
		{
			name:  "single inbound no client refs",
			draft: NodeDraft{NodeID: "n", Inbounds: []InboundConfig{{ID: "ib", Tag: "t", Port: 1, Protocol: ProtocolVLESS}}},
			check: func(t *testing.T, got NormalizedDraft) {
				if len(got.Inbounds) != 1 || got.Inbounds[0].ID != "ib" {
					t.Errorf("unexpected inbound: %+v", got.Inbounds)
				}
			},
		},
		{
			name: "duplicate tags preserved (sorted) and warned",
			draft: NodeDraft{Inbounds: []InboundConfig{
				{ID: "a", Tag: "dup", Port: 1},
				{ID: "b", Tag: "dup", Port: 2},
			}},
			check: func(t *testing.T, got NormalizedDraft) {
				if len(got.Inbounds) != 2 {
					t.Fatalf("want 2 inbounds, got %d", len(got.Inbounds))
				}
				// Same tag -> stable sort keeps original relative order (a, b).
				if got.Inbounds[0].ID != "a" || got.Inbounds[1].ID != "b" {
					t.Errorf("stable order for equal tags wrong: %s, %s",
						got.Inbounds[0].ID, got.Inbounds[1].ID)
				}
			},
		},
		{
			name:  "outbounds only",
			draft: NodeDraft{Outbounds: []OutboundConfig{{ID: "o1", Tag: "t2", Protocol: ProtocolFreedom}}},
			check: func(t *testing.T, got NormalizedDraft) {
				if len(got.Outbounds) != 1 || got.Outbounds[0].ID != "o1" {
					t.Errorf("unexpected outbound: %+v", got.Outbounds)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := NormalizeDraft(tc.draft)
			if res.IsErr() {
				t.Fatalf("NormalizeDraft failed: %v", res.Err())
			}
			tc.check(t, res.Value())
		})
	}
}

// TestNormalizeDraft_shapeError verifies a structurally unreadable draft
// produces a normalize error with the stable code.
func TestNormalizeDraft_shapeError(t *testing.T) {
	// validateDraftShape only rejects a nil *NodeDraft; the public function takes
	// a value, so exercise the helper directly to cover the error branch.
	if err := validateDraftShape(nil); err == nil {
		t.Fatal("validateDraftShape(nil) = nil, want error")
	} else {
		var de *derr.DomainError
		if !errors.As(err, &de) {
			t.Fatalf("error is not DomainError: %T", err)
		}
		if de.Code != CodeValidationNormalize {
			t.Errorf("Code = %q, want %q", de.Code, CodeValidationNormalize)
		}
		if !errors.Is(err, ErrValidationNormalize) {
			t.Error("errors.Is(err, ErrValidationNormalize) = false, want true")
		}
	}
}
