package result

import (
	"errors"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

// TestOk verifies Ok builds a success carrying the value.
func TestOk(t *testing.T) {
	r := Ok(42)
	if !r.IsOk() {
		t.Fatal("Ok(42).IsOk() = false, want true")
	}
	if r.IsErr() {
		t.Fatal("Ok(42).IsErr() = true, want false")
	}
	if v := r.Value(); v != 42 {
		t.Errorf("Value() = %d, want 42", v)
	}
	if err := r.Err(); err != nil {
		t.Errorf("Ok(42).Err() = %v, want nil", err)
	}
	if v, ok := r.Get(); !ok || v != 42 {
		t.Errorf("Get() = (%d,%v), want (42,true)", v, ok)
	}
	if v, err := r.Into(); err != nil || v != 42 {
		t.Errorf("Into() = (%d,%v), want (42,nil)", v, err)
	}
}

// TestSuccessAlias verifies Success is an alias for Ok.
func TestSuccessAlias(t *testing.T) {
	if !Success("x").IsOk() {
		t.Error("Success is not an alias for Ok")
	}
}

// TestErr verifies Err builds a failure carrying the error.
func TestErr(t *testing.T) {
	cause := derr.NotFound("node missing", "node.Get")
	r := Err[int](cause)
	if r.IsOk() {
		t.Fatal("Err(cause).IsOk() = true, want false")
	}
	if !r.IsErr() {
		t.Fatal("Err(cause).IsErr() = false, want true")
	}
	if err := r.Err(); !errors.Is(err, cause) {
		t.Errorf("Err() = %v, want %v", err, cause)
	}
	if v, ok := r.Get(); ok {
		t.Errorf("Get() = (%d,%v), want (0,false)", v, ok)
	}
	if v := r.Value(); v != 0 {
		t.Errorf("Value() on failure = %d, want zero (0)", v)
	}
}

// TestFailureAlias verifies Failure is an alias for Err.
func TestFailureAlias(t *testing.T) {
	if !Failure[int](derr.Invalid("x", "")).IsErr() {
		t.Error("Failure is not an alias for Err")
	}
}

// TestFrom verifies From bridges (value, error) into Result.
func TestFrom(t *testing.T) {
	// success path
	r := From("ok", nil)
	if !r.IsOk() || r.Value() != "ok" {
		t.Errorf("From success = %+v", r)
	}
	// failure path: value ignored even when non-zero
	r2 := From("ignored", errors.New("boom"))
	if r2.IsOk() {
		t.Error("From(err) IsOk = true, want false")
	}
	if r2.Value() != "" {
		t.Errorf("From(err).Value() = %q, want zero value %q", r2.Value(), "")
	}
	if err := r2.Err(); err == nil || err.Error() != "boom" {
		t.Errorf("From(err).Err() = %v, want boom", err)
	}
}

// TestZeroValueIsFailure verifies the zero value Result is a failure (not
// success-like) and that Err() returns a synthesized, non-nil error so callers
// branching on err != nil after a failure are safe.
func TestZeroValueIsFailure(t *testing.T) {
	var r Result[int]
	if r.IsOk() {
		t.Fatal("zero Result.IsOk() = true, want false")
	}
	if err := r.Err(); err == nil {
		t.Fatal("zero Result.Err() = nil, want synthesized error")
	} else {
		// The synthesized error should be a *DomainError with CodeInternal.
		var de *derr.DomainError
		if !errors.As(err, &de) {
			t.Errorf("zero Result.Err() = %T, want *DomainError", err)
		}
		if de.Code != derr.CodeInternal {
			t.Errorf("synthesized Code = %q, want %q", de.Code, derr.CodeInternal)
		}
	}
}

// TestErrNilIsFailure verifies Err(nil) is a failure with a synthesized error.
func TestErrNilIsFailure(t *testing.T) {
	r := Err[int](nil)
	if r.IsOk() {
		t.Fatal("Err(nil).IsOk() = true, want false")
	}
	if err := r.Err(); err == nil {
		t.Fatal("Err(nil).Err() = nil, want synthesized error")
	}
}

// TestMustGetSuccess verifies MustGet returns the value on success.
func TestMustGetSuccess(t *testing.T) {
	if v := Ok(7).MustGet(); v != 7 {
		t.Errorf("MustGet() = %d, want 7", v)
	}
}

// TestMustGetPanics verifies MustGet panics on failure with the error message.
func TestMustGetPanics(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("MustGet on failure did not panic")
		}
		msg, _ := r.(string)
		if !contains(msg, "MustGet on failure") {
			t.Errorf("panic message = %q, want substring %q", msg, "MustGet on failure")
		}
	}()
	Err[int](derr.NotFound("x", "")).MustGet()
}

// TestMap verifies Map transforms a success and skips on failure.
func TestMap(t *testing.T) {
	r := Ok(3)
	doubled := Map(r, func(v int) int { return v * 2 })
	if v, ok := doubled.Get(); !ok || v != 6 {
		t.Errorf("Map(Ok) = (%d,%v), want (6,true)", v, ok)
	}
	// failure propagates without calling f
	called := false
	fail := Map(Err[int](derr.Invalid("x", "")), func(v int) int { called = true; return v })
	if called {
		t.Error("Map called f on a failure result")
	}
	if fail.IsOk() {
		t.Error("Map(failure).IsOk() = true, want false")
	}
}

// TestMapErr verifies MapErr transforms a failure error and skips on success.
func TestMapErr(t *testing.T) {
	// success passes through
	r := MapErr(Ok(1), func(error) error { return errors.New("should not be used") })
	if v, ok := r.Get(); !ok || v != 1 {
		t.Errorf("MapErr(Ok) = (%d,%v), want (1,true)", v, ok)
	}
	// failure error is transformed
	mapped := MapErr(Err[int](errors.New("raw")), func(e error) error {
		return derr.Wrap(e, derr.CodeInvalid, "wrapped")
	})
	if mapped.IsOk() {
		t.Fatal("MapErr(failure).IsOk() = true, want false")
	}
	if !errors.Is(mapped.Err(), derr.ErrInvalid) {
		t.Errorf("MapErr Err() code mismatch: %v", mapped.Err())
	}
}

// TestAndThen verifies AndThen chains on success and propagates on failure.
func TestAndThen(t *testing.T) {
	parse := func(s string) Result[int] {
		if s == "" {
			return Err[int](derr.Invalid("empty input", "parse"))
		}
		// pretend parse returns length
		return Ok(len(s))
	}
	// success chain
	out := AndThen(Ok("hello"), parse)
	if v, ok := out.Get(); !ok || v != 5 {
		t.Errorf("AndThen(Ok) = (%d,%v), want (5,true)", v, ok)
	}
	// success -> inner failure
	out2 := AndThen(Ok(""), parse)
	if out2.IsOk() {
		t.Error("AndThen(Ok -> inner Err).IsOk() = true, want false")
	}
	if !errors.Is(out2.Err(), derr.ErrInvalid) {
		t.Errorf("inner failure code mismatch: %v", out2.Err())
	}
	// outer failure short-circuits, parse is never called
	called := false
	out3 := AndThen(Err[string](derr.NotFound("src", "")), func(s string) Result[int] { called = true; return parse(s) })
	if called {
		t.Error("AndThen called f on outer failure")
	}
	if out3.IsOk() {
		t.Error("AndThen(Err).IsOk() = true, want false")
	}
}

// TestDomainErrorConsumption verifies a Result carrying a *DomainError can be
// inspected with errors.Is / errors.As, which is what downstream PM01/PM05 and
// the future C02-F04 MapDomainError rely on.
func TestDomainErrorConsumption(t *testing.T) {
	r := Err[*struct{}](derr.NotFound("node 7", "node.Get").WithContext("node", "n7"))
	if r.IsOk() {
		t.Fatal("expected failure")
	}
	err := r.Err()
	// errors.Is matches by code against the sentinel.
	if !errors.Is(err, derr.ErrNotFound) {
		t.Error("errors.Is(err, ErrNotFound) = false, want true")
	}
	// errors.As reaches the typed error and its context.
	var de *derr.DomainError
	if !errors.As(err, &de) {
		t.Fatal("errors.As(err, &de) = false")
	}
	if len(de.Context) != 1 || de.Context[0].Key != "node" || de.Context[0].Value != "n7" {
		t.Errorf("context mismatch: %+v", de.Context)
	}
	// CodeOf agrees.
	if c, ok := derr.CodeOf(err); !ok || c != derr.CodeNotFound {
		t.Errorf("CodeOf = (%q,%v)", c, ok)
	}
}

// TestEndToEndPipeline exercises a small Result pipeline: parse -> double ->
// stringify, showing how From, Map and AndThen compose while carrying a domain
// error all the way to the end.
func TestEndToEndPipeline(t *testing.T) {
	parseLen := func(s string) Result[int] { return From(len(s), nil) }
	double := func(n int) Result[int] { return Ok(n * 2) }
	str := func(n int) Result[string] { return Ok("n=" + itoa(n)) }

	// success path: parseLen -> double -> stringify, all via combinators.
	got := AndThen(AndThen(parseLen("abcd"), double), str)
	if v, ok := got.Get(); !ok || v != "n=8" {
		t.Errorf("pipeline output = (%q,%v), want (n=8,true)", v, ok)
	}

	// failure path: start from an error, ensure it propagates without invoking
	// later steps.
	called := false
	fail := AndThen(Err[int](derr.Unavailable("db down", "store")), func(n int) Result[int] {
		called = true
		return double(n)
	})
	if called {
		t.Error("pipeline called a step after a failure")
	}
	if !errors.Is(fail.Err(), derr.ErrUnavailable) {
		t.Errorf("propagated code mismatch: %v", fail.Err())
	}
}

// contains is a tiny substring helper used by the panic-message assertion.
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

// itoa is a tiny non-negative int formatter used by the pipeline test so it can
// stay free of strconv/fmt imports.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
