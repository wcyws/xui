package coreversions

import (
	"context"
	"encoding/json"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domain "github.com/wcyws/xui/internal/controller/coreversions"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"net/http"
)

type Provider interface {
	Versions(context.Context) (domain.Versions, error)
	Official(context.Context) (domain.OfficialVersions, error)
	Install(context.Context, string, string) (contracttask.Task, error)
}

func NewHandler(p Provider, action string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p == nil {
			common.WriteAPIResultContext(w, r.Context(), result.Err[any](derrors.New(derrors.CodeUnavailable, "Core versions unavailable")))
			return
		}
		switch action {
		case "versions":
			v, err := p.Versions(r.Context())
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.Versions](err))
				return
			}
			common.WriteAPIResultContext(w, r.Context(), result.Ok(v))
		case "official":
			v, err := p.Official(r.Context())
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[domain.OfficialVersions](err))
				return
			}
			common.WriteAPIResultContext(w, r.Context(), result.Ok(v))
		case "install":
			var raw json.RawMessage
			if err := common.DecodeJSON(r, &raw); err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			v, err := domain.ParseVersion(raw)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			t, err := p.Install(r.Context(), r.PathValue("id"), v)
			if err != nil {
				common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
				return
			}
			common.WriteAPIResultContext(acceptedWriter{w}, r.Context(), result.Ok(t))
		}
	})
}

type acceptedWriter struct{ http.ResponseWriter }

func (w acceptedWriter) WriteHeader(status int) {
	if status == http.StatusOK {
		status = http.StatusAccepted
	}
	w.ResponseWriter.WriteHeader(status)
}
