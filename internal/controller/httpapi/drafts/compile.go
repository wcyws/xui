package drafts

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/xraymodel/compiler"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// DraftCompiler is the narrow C10-F06 seam consumed by this adapter. The
// handler does not construct persistence, transactions, or compiler services.
type DraftCompiler interface {
	CompilePreview(context.Context, string) (compiler.CompiledNode, error)
}

// CompileDraftResponse is the complete compiled preview returned by C02-F20.
// JSON is kept as RawMessage so the final provider-produced document is
// transported as its JSON value rather than as a base64-encoded byte slice.
type CompileDraftResponse struct {
	ServiceIdentities  []compiler.ServiceIdentity       `json:"service_identities"`
	RelayOutbounds     []compiler.RelayOutboundIdentity `json:"relay_outbounds"`
	NodeID             string                           `json:"node_id"`
	CoreType           string                           `json:"core_type"`
	TargetVersion      string                           `json:"target_version"`
	APIAddress         string                           `json:"api_address"`
	Config             map[string]any                   `json:"config"`
	JSON               json.RawMessage                  `json:"json"`
	ClientIdentities   []compiler.ClientIdentity        `json:"client_identities"`
	InboundBindings    []compiler.InboundBinding        `json:"inbound_bindings"`
	OutboundIdentities []compiler.OutboundIdentity      `json:"outbound_identities"`
	Warnings           []ir.Warning                     `json:"warnings"`
	Validation         ir.ValidationReport              `json:"validation"`
	Trace              compiler.TraceMap                `json:"trace"`
}

// CompileHandler serves the Draft compile preview endpoint. Its compiler is
// caller-owned and no route is registered by this package.
type CompileHandler struct {
	compiler DraftCompiler
}

// NewCompileHandler binds the existing C10-F06 preview service.
func NewCompileHandler(compiler DraftCompiler) *CompileHandler {
	return &CompileHandler{compiler: compiler}
}

// ServeHTTP makes CompileHandler usable as a standard library http.Handler.
// Callers that need to observe compiler or response-writer failures should
// invoke HandleCompileDraft directly; net/http has no error return.
func (h *CompileHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleCompileDraft(w, r)
}

// HandleCompileDraft implements POST /api/v1/nodes/{id}/draft/compile. The
// endpoint decodes an empty request DTO with no compile input overrides, then
// passes the exact request context and path value to C10-F06 once. The response
// preserves every field of the atomic CompiledNode artifact.
func (h *CompileHandler) HandleCompileDraft(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	nodeID := r.PathValue("id")

	var request struct{}
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[CompileDraftResponse](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	compiled, compileErr := h.compiler.CompilePreview(ctx, nodeID)
	if compileErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[CompileDraftResponse](compileErr))
		return joinErrors(compileErr, writeErr)
	}

	response := CompileDraftResponse{
		ServiceIdentities:  compiled.ServiceIdentities,
		RelayOutbounds:     compiled.RelayOutbounds,
		NodeID:             compiled.NodeID,
		CoreType:           compiled.CoreType,
		TargetVersion:      compiled.TargetVersion,
		APIAddress:         compiled.APIAddress,
		Config:             compiled.Config,
		JSON:               json.RawMessage(compiled.JSON),
		ClientIdentities:   compiled.ClientIdentities,
		InboundBindings:    compiled.InboundBindings,
		OutboundIdentities: compiled.OutboundIdentities,
		Warnings:           compiled.Warnings,
		Validation:         compiled.Validation,
		Trace:              compiled.Trace,
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(response))
}
