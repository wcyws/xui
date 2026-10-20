package recovery

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeHandler struct {
	service *backup.NodeRecoveryService
	action  string
}

func NewNodeHandler(service *backup.NodeRecoveryService, action string) *NodeHandler {
	return &NodeHandler{service, action}
}
func (h *NodeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.Handle(w, r) }

// Directly adapted from the existing Controller recovery HTTP adapter.
// The attachment headers, FormFile/Close and upload-error flow below are
// adapted from MHSanaei/3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
// internal/web/controller/server.go getDb/importDB (GNU GPL v3).
// XUI uses its existing common envelope and original Task, a full package,
// and the one frozen multipart field "file"; it does not restart the panel.
func (h *NodeHandler) Handle(w http.ResponseWriter, r *http.Request) (resultErr error) {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	if h.service == nil {
		return fail(derrors.New(derrors.CodeUnavailable, "Node recovery is unavailable"))
	}
	if r.URL.RawQuery != "" {
		return fail(derrors.New(derrors.CodeInvalid, "Node recovery does not accept query inputs"))
	}
	if h.action == "state" {
		value, err := h.service.ReadNodeRestore(r.Context(), r.PathValue("id"), r.PathValue("taskID"))
		if err != nil {
			return fail(err)
		}
		return common.WriteAPIResultContext(w, r.Context(), result.Ok(value))
	}
	if h.action == "backup" {
		if r.Body != nil {
			var first [1]byte
			n, err := r.Body.Read(first[:])
			if n != 0 || err != io.EOF {
				return fail(derrors.New(derrors.CodeInvalid, "Node backup requires an empty body"))
			}
		}
		artifact, err := h.service.BackupNode(r.Context(), r.PathValue("id"))
		if err != nil {
			return fail(err)
		}
		defer func() { resultErr = errors.Join(resultErr, os.RemoveAll(filepath.Dir(artifact.Path))) }()
		file, err := os.Open(artifact.Path)
		if err != nil {
			return fail(err)
		}
		defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
		info, err := file.Stat()
		if err != nil {
			return fail(err)
		}
		w.Header().Set("Content-Type", artifact.MediaType)
		w.Header().Set("Content-Disposition", "attachment; filename="+artifact.Filename)
		w.Header().Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		_, err = io.Copy(w, requestReader{r.Context(), file})
		return err
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return fail(derrors.New(derrors.CodeInvalid, "Node restore requires multipart file").WithWrap(err))
	}
	defer func() { resultErr = errors.Join(resultErr, r.MultipartForm.RemoveAll()) }()
	validValues := len(r.MultipartForm.Value) == 0
	if h.action == "restore" {
		validValues = len(r.MultipartForm.Value) == 1 && len(r.MultipartForm.Value["previous_instance_stopped"]) == 1 && r.MultipartForm.Value["previous_instance_stopped"][0] == "true"
	}
	if !validValues || len(r.MultipartForm.File) != 1 || len(r.MultipartForm.File["file"]) != 1 {
		return fail(derrors.New(derrors.CodeInvalid, "Node restore requires one file field named file; confirmation also requires previous_instance_stopped=true"))
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return fail(derrors.New(derrors.CodeInvalid, "Node restore file could not be read").WithWrap(err))
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	if h.action == "preview" {
		preview, err := h.service.PreviewNodeRestore(r.Context(), r.PathValue("id"), file)
		if err != nil {
			return fail(err)
		}
		return common.WriteAPIResultContext(w, r.Context(), result.Ok(preview))
	}
	task, err := h.service.RestoreNode(r.Context(), r.PathValue("id"), file)
	if err != nil {
		return fail(err)
	}
	return common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok[contracttask.Task](task))
}
