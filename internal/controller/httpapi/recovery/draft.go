package recovery

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type DraftExportHandler struct{ service *backup.DraftExportService }

func NewDraftExportHandler(service *backup.DraftExportService) *DraftExportHandler {
	return &DraftExportHandler{service: service}
}

func (h *DraftExportHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.Handle(w, r) }

// Reuses the existing recovery attachment adapter, adapted from
// MHSanaei/3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
// internal/web/controller/server.go getDb (GNU GPL v3).
// XUI writes the complete saved Draft JSON bytes, without an artifact file.
func (h *DraftExportHandler) Handle(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	nodeID := r.PathValue("id")
	format := "json"
	query, queryErr := url.ParseQuery(r.URL.RawQuery)
	if nodeID == "" || strings.TrimSpace(nodeID) != nodeID || queryErr != nil ||
		r.URL.RawQuery == "" && r.URL.ForceQuery {
		return fail(derrors.New(derrors.CodeInvalid, "Draft export requires an exact Node path and format"))
	}
	if r.URL.RawQuery != "" {
		values := query["format"]
		if len(query) != 1 || len(values) != 1 || (values[0] != "json" && values[0] != "yaml") {
			return fail(derrors.New(derrors.CodeInvalid, "Draft export format must be json or yaml"))
		}
		format = values[0]
	}
	if r.Body != nil {
		var first [1]byte
		n, err := r.Body.Read(first[:])
		if n != 0 || err != io.EOF {
			return fail(derrors.New(derrors.CodeInvalid, "Draft export requires an empty body").WithWrap(err))
		}
	}
	var body []byte
	var err error
	if format == "yaml" {
		body, err = h.service.ExportNodeDraftYAML(r.Context(), nodeID)
	} else {
		body, err = h.service.ExportNodeDraft(r.Context(), nodeID)
	}
	if err != nil {
		return fail(err)
	}
	requestID := common.RequestIDFrom(r.Context(), "")
	if requestID == "" {
		requestID = common.NewRequestID()
	}
	w.Header().Set(common.RequestIDHeader, requestID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=xui-node-draft.json")
	if format == "yaml" {
		w.Header().Set("Content-Type", "application/yaml")
		w.Header().Set("Content-Disposition", "attachment; filename=xui-node-draft.yaml")
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(body)
	return err
}
