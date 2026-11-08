package recovery

import (
	"errors"
	"mime"
	"net/http"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type DraftImportHandler struct{ service *backup.DraftImportService }

func NewDraftImportHandler(service *backup.DraftImportService) *DraftImportHandler {
	return &DraftImportHandler{service: service}
}

func (h *DraftImportHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.Handle(w, r) }

// Uses the original recovery/common response and typed JSON adapters. Only the
// uploaded Document participates in the existing target replacement service.
func (h *DraftImportHandler) Handle(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	nodeID := r.PathValue("id")
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID || r.URL.RawQuery != "" || r.URL.ForceQuery {
		return fail(derrors.New(derrors.CodeInvalid, "Draft import requires an exact Node path and no query"))
	}
	var source drafts.Draft
	mediaType, _, mediaErr := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaErr == nil && mediaType == "application/yaml" {
		var err error
		source, err = backup.ReadDraftYAML(http.MaxBytesReader(nil, r.Body, common.MaxJSONBody))
		if err != nil {
			return fail(derrors.New(derrors.CodeInvalid, "Draft YAML body is invalid").WithWrap(err))
		}
	} else if err := common.DecodeJSON(r, &source); err != nil {
		return fail(err)
	}
	saved, err := h.service.ImportNodeDraft(r.Context(), nodeID, source)
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(saved))
}
