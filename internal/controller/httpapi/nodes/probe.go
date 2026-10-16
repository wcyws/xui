package nodes

import (
	"context"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"github.com/wcyws/xui/internal/controller/telemetry"
	"net/http"
)

type NodeProber interface {
	ProbeNodeNow(context.Context, string) (contracttask.Task, error)
}
type probeAcceptedWriter struct{ http.ResponseWriter }

func (w probeAcceptedWriter) WriteHeader(status int) {
	if status == 200 {
		status = 202
	}
	w.ResponseWriter.WriteHeader(status)
}
func ProbeHandler(prober NodeProber) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isNilLike(prober) {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](derrors.New(derrors.CodeUnavailable, "probe unavailable")))
			return
		}
		task, err := prober.ProbeNodeNow(r.Context(), r.PathValue("id"))
		if err != nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[contracttask.Task](err))
			return
		}
		_ = common.WriteAPIResultContext(probeAcceptedWriter{w}, r.Context(), result.Ok(task))
	})
}
func ProbeSelectionsHandler(cards *dashboard.NodeCards) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fail := func(err error) {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[[]telemetry.ProbeRecord](err))
		}
		if cards == nil {
			fail(derrors.New(derrors.CodeUnavailable, "probe selections unavailable"))
			return
		}
		var rows []telemetry.ProbeRecord
		var err error
		if r.Method == http.MethodPut {
			var request struct {
				Selections []telemetry.ProbeSelection `json:"selections"`
			}
			if err = common.DecodeJSON(r, &request); err != nil {
				fail(err)
				return
			}
			rows, err = cards.PutSelections(r.Context(), r.PathValue("id"), request.Selections)
		} else {
			rows, err = cards.GetSelections(r.Context(), r.PathValue("id"))
		}
		if err != nil {
			fail(err)
			return
		}
		_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(rows))
	})
}
