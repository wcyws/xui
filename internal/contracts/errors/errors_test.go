package errors

import (
	"errors"
	"fmt"
	"testing"
)

// TestNewDefaults verifies New defaults CodeInternal and a message derived
// from the code when arguments are empty.
func TestNewDefaults(t *testing.T) {
	e := New("", "")
	if e.Code != CodeInternal {
		t.Errorf("New(\"\").Code = %q, want %q", e.Code, CodeInternal)
	}
	if e.Message != CodeInternal.String() {
		t.Errorf("New(\"\").Message = %q, want %q", e.Message, CodeInternal)
	}
	if e.Err != nil {
		t.Errorf("New(\"\").Err = %v, want nil", e.Err)
	}
}

// TestNewExplicit verifies New keeps an explicit code and message.
func TestNewExplicit(t *testing.T) {
	e := New(CodeNotFound, "node missing")
	if e.Code != CodeNotFound || e.Message != "node missing" {
		t.Errorf("New explicit = %+v", e)
	}
}

// TestErrorf verifies Errorf produces a CodeInternal error with a formatted
// message.
func TestErrorf(t *testing.T) {
	e := Errorf("port %d invalid: %s", 443, "reserved")
	if e.Code != CodeInternal {
		t.Errorf("Code = %q, want %q", e.Code, CodeInternal)
	}
	want := "port 443 invalid: reserved"
	if e.Message != want {
		t.Errorf("Message = %q, want %q", e.Message, want)
	}
}

// TestTypedHelpers verifies the four generic typed helpers set the right code.
func TestTypedHelpers(t *testing.T) {
	cases := []struct {
		name string
		got  *DomainError
		code Code
	}{
		{"not_found", NotFound("x", "op"), CodeNotFound},
		{"invalid", Invalid("x", "op"), CodeInvalid},
		{"conflict", Conflict("x", "op"), CodeConflict},
		{"unavailable", Unavailable("x", "op"), CodeUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got.Code != tc.code {
				t.Errorf("Code = %q, want %q", tc.got.Code, tc.code)
			}
			if tc.got.Op != "op" {
				t.Errorf("Op = %q, want %q", tc.got.Op, "op")
			}
		})
	}
}

// TestTypedHelpersDefaults verifies the typed helpers fall back to a code-based
// message when none is given.
func TestTypedHelpersDefaults(t *testing.T) {
	if got := NotFound("", "").Message; got != CodeNotFound.String() {
		t.Errorf("NotFound(\"\") message = %q, want %q", got, CodeNotFound)
	}
}

// TestTypedHelpersContext verifies context pairs are attached.
func TestTypedHelpersContext(t *testing.T) {
	e := Invalid("bad input", "inbound.parse", "node", "n1", "port", "443")
	if len(e.Context) != 2 {
		t.Fatalf("len(Context) = %d, want 2", len(e.Context))
	}
	if e.Context[0] != (KeyValue{Key: "node", Value: "n1"}) {
		t.Errorf("Context[0] = %+v", e.Context[0])
	}
	if e.Context[1] != (KeyValue{Key: "port", Value: "443"}) {
		t.Errorf("Context[1] = %+v", e.Context[1])
	}
}

// TestErrorString verifies Error() includes op, code, message, context and
// wrapped cause, in a stable order.
func TestErrorString(t *testing.T) {
	base := errors.New("disk full")
	e := Wrap(base, CodeInternal, "persist failed").WithOp("store.Save").WithContext("node", "n1", "slot", "A")
	got := e.Error()
	for _, want := range []string{"store.Save:", "internal", "persist failed", "node=n1", "slot=A", "disk full"} {
		if !contains(got, want) {
			t.Errorf("Error() = %q, missing substring %q", got, want)
		}
	}
}

// TestNilReceiverError verifies Error and Unwrap never panic on a nil
// *DomainError and return safe zero values.
func TestNilReceiverError(t *testing.T) {
	var e *DomainError
	if got := e.Error(); got != "<nil>" {
		t.Errorf("nil.Error() = %q, want %q", got, "<nil>")
	}
	if err := e.Unwrap(); err != nil {
		t.Errorf("nil.Unwrap() = %v, want nil", err)
	}
	if e.WithOp("x") != nil {
		t.Error("nil.WithOp() = non-nil, want nil")
	}
	if e.WithContext("k", "v") != nil {
		t.Error("nil.WithContext() = non-nil, want nil")
	}
	if e.WithWrap(nil) != nil {
		t.Error("nil.WithWrap() = non-nil, want nil")
	}
}

// TestUnwrapTraverses verifies errors.Is/errors.As walk through a wrapped
// DomainError to a plain underlying error.
func TestUnwrapTraverses(t *testing.T) {
	sentinel := errors.New("connection reset")
	e := Wrap(sentinel, CodeUnavailable, "ssh dial failed")
	if !errors.Is(e, sentinel) {
		t.Error("errors.Is(e, sentinel) = false, want true")
	}
	var de *DomainError
	if !errors.As(e, &de) {
		t.Error("errors.As(e, &de) = false, want true")
	}
	if de.Code != CodeUnavailable {
		t.Errorf("As-extracted Code = %q, want %q", de.Code, CodeUnavailable)
	}
}

// TestIsByCode verifies errors.Is matches a DomainError against the package
// sentinels purely by code, even after wrapping a plain error.
func TestIsByCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"internal", New(CodeInternal, "boom"), ErrInternal},
		{"not_found", NotFound("x", ""), ErrNotFound},
		{"invalid", Invalid("x", ""), ErrInvalid},
		{"conflict", Conflict("x", ""), ErrConflict},
		{"unavailable", Unavailable("x", ""), ErrUnavailable},
		{"wrapped unavailable", Wrap(errors.New("io"), CodeUnavailable, "x"), ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !errors.Is(tc.err, tc.want) {
				t.Errorf("errors.Is(%v, %v) = false, want true", tc.err, tc.want)
			}
		})
	}
}

// TestIsDifferentCode verifies errors.Is is false when codes differ.
func TestIsDifferentCode(t *testing.T) {
	e := NotFound("x", "")
	if errors.Is(e, ErrInvalid) {
		t.Error("errors.Is(NotFound, ErrInvalid) = true, want false")
	}
}

// TestIsDomainToDomain verifies errors.Is matches two DomainErrors by code.
func TestIsDomainToDomain(t *testing.T) {
	a := Invalid("a", "")
	b := Invalid("b", "")
	if !errors.Is(a, b) {
		t.Error("errors.Is between two Invalid DomainErrors = false, want true")
	}
	c := Conflict("c", "")
	if errors.Is(a, c) {
		t.Error("errors.Is between Invalid and Conflict = true, want false")
	}
}

// TestWrapDoesNotDoubleWrap verifies Wrap returns the existing DomainError
// unchanged when the cause is already a DomainError, preserving its code.
func TestWrapDoesNotDoubleWrap(t *testing.T) {
	inner := NotFound("node 7 missing", "node.Get")
	outer := Wrap(inner, CodeInternal, "should be ignored")
	if outer != inner {
		t.Fatal("Wrap(domainError) returned a different pointer; existing code was not preserved")
	}
	if outer.Code != CodeNotFound {
		t.Errorf("Code = %q, want %q (preserved)", outer.Code, CodeNotFound)
	}
}

// TestWrapNil verifies Wrap(nil, ...) returns nil rather than a spurious error.
func TestWrapNil(t *testing.T) {
	if got := Wrap(nil, CodeInternal, "x"); got != nil {
		t.Errorf("Wrap(nil) = %v, want nil", got)
	}
}

// TestWrapDefaults verifies Wrap fills code/message defaults from the cause.
func TestWrapDefaults(t *testing.T) {
	cause := errors.New("timeout")
	e := Wrap(cause, "", "")
	if e.Code != CodeInternal {
		t.Errorf("Code = %q, want %q", e.Code, CodeInternal)
	}
	if e.Message != "timeout" {
		t.Errorf("Message = %q, want %q", e.Message, "timeout")
	}
}

// TestWithOpOverwrites verifies WithOp returns a copy and overwrites Op.
func TestWithOpOverwrites(t *testing.T) {
	src := Invalid("x", "old")
	out := src.WithOp("new")
	if src.Op != "old" {
		t.Errorf("source mutated: Op = %q, want %q", src.Op, "old")
	}
	if out.Op != "new" {
		t.Errorf("out.Op = %q, want %q", out.Op, "new")
	}
}

// TestWithContextAppend verifies WithContext preserves existing pairs and
// appends new ones, returning a copy.
func TestWithContextAppend(t *testing.T) {
	src := Invalid("x", "").WithContext("a", "1")
	out := src.WithContext("b", "2", "c", "3")
	if len(src.Context) != 1 || src.Context[0].Key != "a" {
		t.Errorf("source mutated: %+v", src.Context)
	}
	if len(out.Context) != 3 {
		t.Fatalf("len(out.Context) = %d, want 3", len(out.Context))
	}
	want := []KeyValue{{"a", "1"}, {"b", "2"}, {"c", "3"}}
	for i, kv := range want {
		if out.Context[i] != kv {
			t.Errorf("out.Context[%d] = %+v, want %+v", i, out.Context[i], kv)
		}
	}
}

// TestWithContextSkipsEmptyKey verifies empty keys are skipped, and an odd
// trailing key becomes a <missing>-value pair.
func TestWithContextSkipsEmptyKey(t *testing.T) {
	out := New(CodeInternal, "x").WithContext("", "v", "k", "1", "lonely")
	if len(out.Context) != 2 {
		t.Fatalf("len(Context) = %d, want 2", len(out.Context))
	}
	if out.Context[0] != (KeyValue{Key: "k", Value: "1"}) {
		t.Errorf("Context[0] = %+v", out.Context[0])
	}
	if out.Context[1] != (KeyValue{Key: "lonely", Value: "<missing>"}) {
		t.Errorf("Context[1] = %+v (want sentinel for odd trailing key)", out.Context[1])
	}
}

// TestWithWrap verifies WithWrap attaches a cause traversable via Unwrap.
func TestWithWrap(t *testing.T) {
	cause := errors.New("root")
	e := New(CodeInternal, "boom").WithWrap(cause)
	if !errors.Is(e, cause) {
		t.Error("errors.Is(e, cause) = false after WithWrap, want true")
	}
}

// TestCodeOf verifies CodeOf extracts the code (and reports ok) for plain and
// wrapped domain errors, and returns ok=false for non-domain and nil errors.
func TestCodeOf(t *testing.T) {
	if _, ok := CodeOf(nil); ok {
		t.Error("CodeOf(nil) ok = true, want false")
	}
	if _, ok := CodeOf(errors.New("plain")); ok {
		t.Error("CodeOf(plain) ok = true, want false")
	}
	if c, ok := CodeOf(NotFound("x", "")); !ok || c != CodeNotFound {
		t.Errorf("CodeOf(NotFound) = (%q,%v), want (%q,true)", c, ok, CodeNotFound)
	}
	wrapped := Wrap(errors.New("io"), CodeConflict, "x")
	if c, ok := CodeOf(wrapped); !ok || c != CodeConflict {
		t.Errorf("CodeOf(Wrap) = (%q,%v), want (%q,true)", c, ok, CodeConflict)
	}
}

// TestImplementsError verifies *DomainError satisfies the error interface at
// compile time.
func TestImplementsError(t *testing.T) {
	var _ error = (*DomainError)(nil)
	var _ interface{ Unwrap() error } = (*DomainError)(nil)
	var _ interface{ Is(error) bool } = (*DomainError)(nil)
}

// TestEndToEndWrapChain exercises a realistic multi-level chain: a domain
// error wrapping a plain sentinel, asserted via errors.Is on both the sentinel
// and the domain code, and via errors.As for typed extraction.
func TestEndToEndWrapChain(t *testing.T) {
	sentinel := fmt.Errorf("lookup failed: %w", errors.New("no rows"))
	de := Wrap(sentinel, CodeNotFound, "node 7 not found").
		WithOp("node.Get").
		WithContext("node", "n7")

	// errors.Is reaches the plain sentinel through the chain.
	if !errors.Is(de, sentinel) {
		t.Error("errors.Is could not reach the wrapped sentinel")
	}
	// errors.Is matches the domain sentinel by code.
	if !errors.Is(de, ErrNotFound) {
		t.Error("errors.Is(de, ErrNotFound) = false, want true")
	}
	// errors.As extracts the typed DomainError.
	var got *DomainError
	if !errors.As(de, &got) {
		t.Fatal("errors.As(de, &de) = false")
	}
	if got.Code != CodeNotFound || got.Op != "node.Get" {
		t.Errorf("As-extracted = %+v", got)
	}
	// CodeOf agrees.
	if c, ok := CodeOf(de); !ok || c != CodeNotFound {
		t.Errorf("CodeOf = (%q,%v)", c, ok)
	}
}

// contains is a tiny substring helper used by the string assertions.
func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})())
}
