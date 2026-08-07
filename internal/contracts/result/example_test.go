package result_test

// This file lives in the EXTERNAL test package (result_test, not result) on
// purpose: it is the consumer proof required by COMMON-RESULT-ERROR. It
// demonstrates that a downstream PM (PM01 Node platform, PM05 Xray domain, or
// the future PM00 HTTP adapter) can consume the shared Result + DomainError
// contracts by importing ONLY:
//
//   - github.com/wcyws/xui/internal/contracts/result
//   - github.com/wcyws/xui/internal/contracts/errors
//
// and nothing from internal/controller/** or internal/node/**. If a reviewer
// ever sees an import of a PM00 business package here, the proof is broken.

import (
	"errors"
	"fmt"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
)

// ExampleResult_success shows the happy path: a downstream function returns a
// typed success Result and the caller unwraps it.
func ExampleResult_success() {
	// A PM05-style "build inbound IR" helper returning a Result.
	buildIR := func(name string) result.Result[string] {
		if name == "" {
			return result.Err[string](derrors.Invalid("inbound name is empty", "inbound.Build"))
		}
		return result.Ok("inbound:" + name)
	}

	r := buildIR("vless-443")
	if r.IsOk() {
		fmt.Println("ir:", r.Value())
	} else {
		fmt.Println("err:", r.Err())
	}
	// Output:
	// ir: inbound:vless-443
}

// ExampleResult_failureWithDomainError shows a failure carrying a structured
// *DomainError that downstream code can match by code via errors.Is and read by
// type via errors.As — without importing any Controller business package.
func ExampleResult_failureWithDomainError() {
	// A PM01-style node lookup that fails with NotFound.
	lookupNode := func(id string) result.Result[string] {
		return result.Err[string](
			derrors.NotFound("node not found", "node.Get", "node", id),
		)
	}

	r := lookupNode("n7")
	if r.IsErr() {
		err := r.Err()
		// 1) Match by stable code against the package sentinel.
		if errors.Is(err, derrors.ErrNotFound) {
			fmt.Println("matched: not_found")
		}
		// 2) Extract the typed error for its diagnostic context.
		var de *derrors.DomainError
		if errors.As(err, &de) {
			fmt.Println("op:", de.Op)
			fmt.Println("ctx:", de.Context[0].Key, "=", de.Context[0].Value)
		}
	}
	// Output:
	// matched: not_found
	// op: node.Get
	// ctx: node = n7
}

// ExampleResult_chaining shows the From / AndThen / Map combinators letting a
// downstream PM compose a small pipeline while keeping domain errors first
// class all the way to the caller.
func ExampleResult_chaining() {
	parsePort := func(raw string) result.Result[int] {
		// Pretend parse; empty is invalid.
		if raw == "" {
			return result.Err[int](derrors.Invalid("port is empty", "parsePort"))
		}
		return result.Ok(len(raw))
	}
	render := func(n int) string { return fmt.Sprintf("len=%d", n) }

	out := result.Map(result.AndThen(parsePort("443"), func(n int) result.Result[int] {
		return result.Ok(n + 1)
	}), render)
	fmt.Println(out.Value())
	// Output:
	// len=4
}
