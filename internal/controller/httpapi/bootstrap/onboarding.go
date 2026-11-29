package bootstrap

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeOnboarder interface {
	Onboard(context.Context, string, string) (contracttask.Task, error)
}

func NewOnboardingHandler(service NodeOnboarder) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			IP       string `json:"ip"`
			Password string `json:"password"`
		}
		if err := common.DecodeJSON(r, &input); err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeInvalid, "请填写有效的 IP 和密码。")))
			return
		}
		if service == nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "节点接入不可用。")))
			return
		}
		t, err := service.Onboard(r.Context(), input.IP, input.Password)
		if err != nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
			return
		}
		common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(t))
	})
}
