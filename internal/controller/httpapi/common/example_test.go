package common_test

// This file lives in the EXTERNAL test package (common_test, not common) on
// purpose: it is the consumer proof required by the C02-F02/F03/F04 task. It
// demonstrates that a future C02 handler can use the three adapters by importing
// ONLY:
//
//   - github.com/wcyws/xui/internal/controller/httpapi/common
//   - github.com/wcyws/xui/internal/contracts/result
//   - github.com/wcyws/xui/internal/contracts/errors
//
// and nothing else from internal/controller/**. It shows the handler call site
// stays a one-liner even though the three functions share an envelope, a request
// id boundary, and a stable error vocabulary.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

// createInboundRequest is the DTO a future handler would decode. It is kept here
// to make the example self-contained; a real handler would declare its DTOs in
// its own package.
type createInboundRequest struct {
	Tag  string `json:"tag"`
	Port int    `json:"port"`
}

// inboundView is the success payload a future handler would return.
type inboundView struct {
	ID  string `json:"id"`
	Tag string `json:"tag"`
}

// fakeApply is a stand-in for a domain service. It returns a result.Result so
// the handler can hand it straight to WriteAPIResult without branching.
func fakeApply(req createInboundRequest) result.Result[inboundView] {
	if req.Tag == "" {
		return result.Err[inboundView](derrors.Invalid("tag is empty", "inbound.Create"))
	}
	if req.Port == 0 {
		return result.Err[inboundView](derrors.Invalid("port is required", "inbound.Create"))
	}
	return result.Ok(inboundView{ID: "inb_1", Tag: req.Tag})
}

// makeHandler is a minimal, realistic C02 handler built ONLY on top of the three
// common adapters. It is the shape this task promises to enable. Note the call
// site: decode, apply, write — three lines, one envelope.
func makeHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A future router (C02-F01) would put the request id into the context;
		// here we accept whatever the router provided, or generate one.
		var req createInboundRequest
		if err := common.DecodeJSON(r, &req); err != nil {
			// Decode failure is already an API_BAD_JSON error; pass it through.
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[inboundView](err))
			return
		}
		// Domain work returns a Result; WriteAPIResult renders it uniformly.
		_ = common.WriteAPIResultContext(w, r.Context(), fakeApply(req))
	})
}

// ExampleWriteAPIResult_handlerStyle shows the end-to-end protocol a client sees
// for a successful create: 200, one JSON envelope, request id echoed.
func ExampleWriteAPIResult_handlerStyle() {
	h := makeHandler()

	// Inject a request id via the context, exactly as a router would.
	h = withRequestID(h, "req-example-1")

	body := `{"tag":"vless-443","port":443}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/inbounds", strBody(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	fmt.Println("status:", rec.Code)
	fmt.Println("content-type:", rec.Header().Get("Content-Type"))
	fmt.Println("request-id:", rec.Header().Get(common.RequestIDHeader))
	fmt.Println("body:", rec.Body.String())
	// Output:
	// status: 200
	// content-type: application/json; charset=utf-8
	// request-id: req-example-1
	// body: {"ok":true,"request_id":"req-example-1","data":{"id":"inb_1","tag":"vless-443"}}
}

// ExampleWriteAPIResult_failureStyle shows a validation failure: a domain
// Invalid error is mapped to 400 INVALID_ARGUMENT through MapDomainError, with
// the same envelope shape as success.
func ExampleWriteAPIResult_failureStyle() {
	h := withRequestID(makeHandler(), "req-example-2")

	body := `{"tag":"","port":0}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/inbounds", strBody(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	fmt.Println("status:", rec.Code)
	fmt.Println("body:", rec.Body.String())
	// Output:
	// status: 400
	// body: {"ok":false,"request_id":"req-example-2","error":{"code":"INVALID_ARGUMENT","message":"tag is empty"}}
}

// ExampleDecodeJSON_badBody shows a malformed body surfaced as API_BAD_JSON with
// a stable envelope and the request id preserved.
func ExampleDecodeJSON_badBody() {
	h := withRequestID(makeHandler(), "req-example-3")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/inbounds", strBody(`{"tag":`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	fmt.Println("status:", rec.Code)
	fmt.Println("body:", rec.Body.String())
	// Output:
	// status: 400
	// body: {"ok":false,"request_id":"req-example-3","error":{"code":"API_BAD_JSON","message":"request body is not valid JSON"}}
}

// ExampleWriteAPIResult_catalogEntry proves the stable C02-F03 public entry
// retains the catalog's two-argument, no-return shape. Callers that need to
// observe marshal/write errors use WriteAPIResultContext instead.
func ExampleWriteAPIResult_catalogEntry() {
	rec := httptest.NewRecorder()
	var _ func(http.ResponseWriter, result.Result[inboundView]) = common.WriteAPIResult[inboundView]
	common.WriteAPIResult(rec, result.Ok(inboundView{ID: "inb_1", Tag: "vless-443"}))

	var env struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
	}
	_ = json.NewDecoder(rec.Body).Decode(&env)
	fmt.Println("status:", rec.Code)
	fmt.Println("ok:", env.OK)
	fmt.Println("request-id-nonempty:", env.RequestID != "")
	// Output:
	// status: 200
	// ok: true
	// request-id-nonempty: true
}

// ExampleMapDomainError shows the stable mapping for a wrapped not-found error,
// proving errors.Is/As traversal through the wrap chain.
func ExampleMapDomainError() {
	// A domain layer returns a wrapped not-found error.
	err := wrapNotFound("inbound", "inb_404")

	m := common.MapDomainError(err)
	fmt.Println(m.Status, m.Error.Code, "-", m.Error.Message)
	// Output:
	// 404 NOT_FOUND - inbound inb_404 not found
}

// withRequestID is a tiny middleware shim for the example only; a real router
// (C02-F01) would do this. It lives here so the example does not depend on a
// router that does not exist yet.
func withRequestID(h http.Handler, id string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := common.WithRequestID(r.Context(), id)
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

// strBody returns an io.Reader for a string; kept local so the example does not
// import strings just for NewReader.
func strBody(s string) *stringReader { return &stringReader{s: s} }

type stringReader struct {
	s   string
	pos int
}

func (r *stringReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.pos:])
	r.pos += n
	return n, nil
}

// wrapNotFound is a stand-in domain helper for the MapDomainError example.
func wrapNotFound(kind, id string) error {
	return fmt.Errorf("%s lookup: %w", kind, derrors.NotFound(kind+" "+id+" not found", kind+".Get"))
}
