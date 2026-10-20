// Package recovery transports the normal Controller state package workflow.
package recovery

import (
	"context"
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

type Handler struct {
	service *backup.RecoveryService
	action  string
}

func NewControllerHandler(service *backup.RecoveryService, action string) *Handler {
	return &Handler{service, action}
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) { _ = h.Handle(w, r) }

// The attachment headers, FormFile/Close and upload-error flow below are
// adapted from MHSanaei/3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
// internal/web/controller/server.go getDb/importDB (GNU GPL v3).
// XUI uses its existing common envelope and original Task, a full package,
// and the one frozen multipart field "file"; it does not restart the panel.
func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) (resultErr error) {
	w.Header().Set("Cache-Control", "no-store")
	fail := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[any](err)))
	}
	if h.service == nil {
		return fail(derrors.New(derrors.CodeUnavailable, "Controller recovery is unavailable"))
	}
	if r.URL.RawQuery != "" {
		return fail(derrors.New(derrors.CodeInvalid, "Controller recovery does not accept query inputs"))
	}
	if h.action == "backup" {
		if r.Body != nil {
			var first [1]byte
			n, err := r.Body.Read(first[:])
			if n != 0 || err != io.EOF {
				return fail(derrors.New(derrors.CodeInvalid, "Controller backup requires an empty body"))
			}
		}
		artifact, err := h.service.BackupController(r.Context())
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
		return fail(derrors.New(derrors.CodeInvalid, "Controller restore requires multipart file").WithWrap(err))
	}
	defer func() { resultErr = errors.Join(resultErr, r.MultipartForm.RemoveAll()) }()
	if len(r.MultipartForm.Value) != 0 || len(r.MultipartForm.File) != 1 || len(r.MultipartForm.File["file"]) != 1 {
		return fail(derrors.New(derrors.CodeInvalid, "Controller restore requires exactly one file field named file"))
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		return fail(derrors.New(derrors.CodeInvalid, "Controller restore file could not be read").WithWrap(err))
	}
	defer func() { resultErr = errors.Join(resultErr, file.Close()) }()
	if h.action == "preview" {
		preview, err := h.service.PreviewRestore(r.Context(), file)
		if err != nil {
			return fail(err)
		}
		return common.WriteAPIResultContext(w, r.Context(), result.Ok(preview))
	}
	task, release, err := h.service.RestoreController(r.Context(), file)
	if err != nil {
		return fail(err)
	}
	defer release()
	return common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok[contracttask.Task](task))
}

// Same status-only adaptation used by the existing Task-producing adapters.
type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}

type requestReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r requestReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}
