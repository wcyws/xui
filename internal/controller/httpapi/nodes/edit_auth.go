package nodes

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

type EditAuthTester interface {
	TestEditAuth(context.Context, string, domainnodes.EditAuthInput) ([]domainnodes.EditAuthCheck, error)
}

func NewEditAuthHandler(service EditAuthTester) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var input domainnodes.EditAuthInput
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Host == "" || input.Port < 1 || input.CredentialID == "" || input.CredentialUpdatedAt.IsZero() {
			_ = common.WriteAPIResultContext(w, ctx, result.Err[any](derrors.New(derrors.CodeInvalid, "invalid edit authentication input")))
			return
		}
		if service == nil {
			_ = common.WriteAPIResultContext(w, ctx, result.Err[any](derrors.New(derrors.CodeUnavailable, "edit authentication unavailable")))
			return
		}
		checks, err := service.TestEditAuth(ctx, r.PathValue("id"), input)
		if err != nil {
			if handled, _ := writeSSHTrustError(w, ctx, err, checks...); handled {
				return
			}
			_ = common.WriteAPIResultContext(w, ctx, result.Err[any](err))
			return
		}
		_ = common.WriteAPIResultContext(w, ctx, result.Ok(checks))
	})
}
