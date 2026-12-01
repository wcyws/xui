package bootstrap

import (
	"context"
	"encoding/json"
	domain "github.com/wcyws/xui/internal/controller/bootstrap"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeOnboarder interface {
	PasswordPolicy(context.Context, string) (domain.PasswordPolicyState, error)
	ContinueDownload(context.Context, string, domain.DownloadRecoveryRequest) (contracttask.Task, error)
	ContinuePasswordPolicy(context.Context, string, string) (contracttask.Task, error)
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

func NewDownloadRecoveryHandler(service NodeOnboarder) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input domain.DownloadRecoveryRequest
		ctx := r.Context()
		if err := common.DecodeJSON(r, &input); err != nil {
			common.WriteAPIResultContext(w, ctx, result.Err[any](derrors.ErrInvalid))
			return
		}
		if service == nil {
			common.WriteAPIResultContext(w, ctx, result.Err[any](derrors.ErrUnavailable))
			return
		}
		task, err := service.ContinueDownload(ctx, r.PathValue("id"), input)
		if err != nil {
			common.WriteAPIResultContext(w, ctx, result.Err[any](err))
			return
		}
		common.WriteAPIResultContext(acceptedWriter{w}, ctx, result.Ok(task))
	})
}

func NewPasswordPolicyHandler(service NodeOnboarder) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if service == nil {
			common.WriteAPIResultContext(w, ctx, result.Err[any](derrors.ErrUnavailable))
			return
		}
		id := r.PathValue("id")
		if r.Method == http.MethodGet {
			state, err := service.PasswordPolicy(ctx, id)
			if err != nil {
				common.WriteAPIResultContext(w, ctx, result.Err[any](err))
				return
			}
			common.WriteAPIResultContext(w, ctx, result.Ok(state))
			return
		}
		var fields map[string]json.RawMessage
		var after string
		if common.DecodeJSON(r, &fields) != nil || len(fields) != 1 || json.Unmarshal(fields["after_task_id"], &after) != nil || after == "" {
			common.WriteAPIResultContext(w, ctx, result.Err[any](derrors.ErrInvalid))
			return
		}
		task, err := service.ContinuePasswordPolicy(ctx, id, after)
		if err != nil {
			common.WriteAPIResultContext(w, ctx, result.Err[any](err))
			return
		}
		common.WriteAPIResultContext(acceptedWriter{w}, ctx, result.Ok(task))
	})
}
