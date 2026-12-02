package deployment

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/deployment"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type ReviewedPusher interface {
	ReviewPush(context.Context, string) (domain.PushReview, error)
	ConfirmPush(context.Context, string, string) (contracttask.Task, error)
}

func ReviewHandler(service ReviewedPusher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if service == nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[domain.PushReview](derrors.New(derrors.CodeUnavailable, "部署服务不可用")))
			return
		}
		value, err := service.ReviewPush(r.Context(), r.PathValue("id"))
		if err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[domain.PushReview](err))
			return
		}
		common.WriteAPIResultContext(w, r.Context(), result.Ok(value))
	}
}

func ConfirmHandler(service ReviewedPusher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Digest string `json:"digest"`
		}
		err := common.DecodeJSON(r, &request)
		if err == nil && request.Digest == "" {
			err = derrors.New(derrors.CodeInvalid, "请先核对本次配置。")
		}
		if err == nil && service == nil {
			err = derrors.New(derrors.CodeUnavailable, "部署服务不可用")
		}
		var value contracttask.Task
		if err == nil {
			value, err = service.ConfirmPush(r.Context(), r.PathValue("id"), request.Digest)
		}
		if err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
			return
		}
		common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(value))
	}
}
