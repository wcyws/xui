// Package drafts contains the PM17 Draft HTTP adapters.
package drafts

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domaindrafts "github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

const (
	eventDraftPatch = "API_DRAFT_PATCH"
	operationPatch  = "httpapi.drafts.HandlePatchDraft"
)

// DraftPatcher is the narrow C10-F02 seam consumed by this adapter. The
// handler does not construct a repository, database, transaction, or service.
type DraftPatcher interface {
	PatchDraft(context.Context, string, domaindrafts.Patch) (domaindrafts.Draft, error)
}

// PatchDraftRequest is the presence-aware JSON DTO for C02-F18. A nil field
// means that its persisted group is retained; a non-nil field is replaced in
// full, including an empty list or zero Core metadata.
type PatchDraftRequest struct {
	Inbounds  *[]domaindrafts.InboundConfig  `json:"inbounds,omitempty"`
	Outbounds *[]domaindrafts.OutboundConfig `json:"outbounds,omitempty"`
	Core      *domaindrafts.CoreMetadata     `json:"core,omitempty"`
	RawPatch  *domaindrafts.RawPatch         `json:"raw_patch,omitempty"`
}

// rawPatchRequest keeps the value as json.RawMessage so JSON numbers retain
// their source text instead of passing through float64.
type rawPatchRequest struct {
	Present bool            `json:"present"`
	Value   json.RawMessage `json:"value"`
}

// UnmarshalJSON rejects a null top-level body and explicit null group values
// while leaving unknown fields to the existing JSON adapter convention.
func (p *PatchDraftRequest) UnmarshalJSON(data []byte) error {
	if p == nil {
		return errors.New("draft patch request is unavailable")
	}

	*p = PatchDraftRequest{}
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return patchNullTypeError("", PatchDraftRequest{})
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields == nil {
		return patchNullTypeError("", PatchDraftRequest{})
	}

	if raw, ok := fields["inbounds"]; ok {
		var inbounds []domaindrafts.InboundConfig
		if err := decodePatchField(raw, "inbounds", &inbounds); err != nil {
			return err
		}
		p.Inbounds = &inbounds
	}
	if raw, ok := fields["outbounds"]; ok {
		var outbounds []domaindrafts.OutboundConfig
		if err := decodePatchField(raw, "outbounds", &outbounds); err != nil {
			return err
		}
		p.Outbounds = &outbounds
	}
	if raw, ok := fields["core"]; ok {
		var core domaindrafts.CoreMetadata
		if err := decodePatchField(raw, "core", &core); err != nil {
			return err
		}
		p.Core = &core
	}
	if raw, ok := fields["raw_patch"]; ok {
		var rawPatch rawPatchRequest
		if err := decodePatchField(raw, "raw_patch", &rawPatch); err != nil {
			return err
		}
		p.RawPatch = &domaindrafts.RawPatch{
			Present: rawPatch.Present,
			Value:   rawPatch.Value,
		}
	}
	return nil
}

func decodePatchField(raw json.RawMessage, field string, target any) error {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return patchNullTypeError(field, target)
	}
	return json.Unmarshal(raw, target)
}

func patchNullTypeError(field string, target any) error {
	targetType := reflect.TypeOf(target)
	if targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	return &json.UnmarshalTypeError{Value: "null", Type: targetType, Field: field}
}

func (p PatchDraftRequest) domainPatch() domaindrafts.Patch {
	return domaindrafts.Patch{
		Inbounds:  p.Inbounds,
		Outbounds: p.Outbounds,
		Core:      p.Core,
		RawPatch:  p.RawPatch,
	}
}

// Handler serves the Draft patch endpoint. Its patcher is caller-owned and
// no route is registered by this package.
type Handler struct {
	patcher DraftPatcher
}

// NewPatchHandler binds the existing C10-F02 patch service.
func NewPatchHandler(patcher DraftPatcher) *Handler {
	return &Handler{patcher: patcher}
}

// ServeHTTP makes Handler usable as a standard library http.Handler. Callers
// that need to observe service or response-writer failures should invoke
// HandlePatchDraft directly; net/http has no error return.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandlePatchDraft(w, r)
}

// HandlePatchDraft implements PATCH /api/v1/nodes/{id}/draft. It decodes the
// four optional typed groups, passes the exact request context and path value
// to C10-F02 once, and writes the complete persisted Draft. Provider and
// response-writer failures remain observable, including when both occur.
func (h *Handler) HandlePatchDraft(w http.ResponseWriter, r *http.Request) error {
	if w == nil {
		return errors.New("draft patch HTTP response writer is unavailable")
	}
	if r == nil {
		return errors.New("draft patch HTTP request is unavailable")
	}

	ctx := r.Context()
	nodeID := r.PathValue("id")
	if h == nil || h.patcher == nil {
		dependencyErr := draftPatchHandlerError(nodeID)
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaindrafts.Draft](dependencyErr))
		return joinErrors(dependencyErr, writeErr)
	}

	var request PatchDraftRequest
	if decodeErr := common.DecodeJSON(r, &request); decodeErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaindrafts.Draft](decodeErr))
		return joinErrors(decodeErr, writeErr)
	}

	patched, patchErr := h.patcher.PatchDraft(ctx, nodeID, request.domainPatch())
	if patchErr != nil {
		writeErr := common.WriteAPIResultContext(w, ctx, result.Err[domaindrafts.Draft](patchErr))
		return joinErrors(patchErr, writeErr)
	}
	return common.WriteAPIResultContext(w, ctx, result.Ok(patched))
}

func draftPatchHandlerError(nodeID string) error {
	return derrors.New(derrors.CodeUnavailable, "draft patch HTTP handler is unavailable").
		WithOp(operationPatch).
		WithContext(
			"event", eventDraftPatch,
			"phase", "dependencies",
			"node_id", nodeID,
		)
}

func joinErrors(primary, secondary error) error {
	switch {
	case primary == nil:
		return secondary
	case secondary == nil:
		return primary
	default:
		return errors.Join(primary, secondary)
	}
}
