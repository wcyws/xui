package nodes

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

type HostKeyConfirmer interface {
	ConfirmHostKey(context.Context, string, domainnodes.ConfirmHostKeyInput) (domainnodes.HostKeyConfirmation, error)
}

func NewConfirmHostKeyHandler(service HostKeyConfirmer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input domainnodes.ConfirmHostKeyInput
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		err := decoder.Decode(&input)
		if err == nil {
			var tail any
			if decoder.Decode(&tail) != io.EOF {
				err = errors.New("trailing JSON")
			}
		}
		version, versionErr := strconv.ParseInt(input.ExpectedVersion, 10, 64)
		if err != nil || versionErr != nil || version <= 0 || strconv.FormatInt(version, 10) != input.ExpectedVersion || input.Endpoint == "" || input.Algorithm == "" || input.Fingerprint == "" {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[any](derrors.New(derrors.CodeInvalid, "invalid SSH trust confirmation input")))
			return
		}
		if isNilLike(service) {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[any](derrors.New(derrors.CodeUnavailable, "SSH trust confirmation is unavailable")))
			return
		}
		confirmed, err := service.ConfirmHostKey(r.Context(), r.PathValue("id"), input)
		if err != nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[any](err))
			return
		}
		_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(confirmed))
	})
}

func writeSSHTrustError(w http.ResponseWriter, ctx context.Context, err error, checks ...domainnodes.EditAuthCheck) (bool, error) {
	var trust *domainnodes.SSHTrustRequired
	if !errors.As(err, &trust) {
		return false, nil
	}
	requestID := common.RequestIDFrom(ctx, "")
	if requestID == "" {
		requestID = common.NewRequestID()
	}
	body, marshalErr := json.Marshal(struct {
		OK        bool   `json:"ok"`
		RequestID string `json:"request_id"`
		Error     any    `json:"error"`
	}{RequestID: requestID, Error: struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Details any    `json:"details"`
	}{Code: "CONFLICT", Message: trust.Error(), Details: struct {
		Type string `json:"type"`
		*domainnodes.SSHTrustRequired
		Checks []domainnodes.EditAuthCheck `json:"checks,omitempty"`
	}{Checks: checks, Type: "ssh_trust_confirmation_required", SSHTrustRequired: trust}}})
	if marshalErr != nil {
		return true, marshalErr
	}
	w.Header().Set(common.RequestIDHeader, requestID)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusConflict)
	_, writeErr := w.Write(body)
	return true, writeErr
}
