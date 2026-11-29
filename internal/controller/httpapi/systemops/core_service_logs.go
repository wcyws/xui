package systemops

import (
	"context"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domain "github.com/wcyws/xui/internal/controller/systemops"
)

type CoreServiceLogReader interface {
	ReadCoreServiceLogs(context.Context, string, string) (domain.CoreServiceLogs, error)
}

func CoreServiceLogsHandler(reader CoreServiceLogReader) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var logs domain.CoreServiceLogs
		var err error
		cores := r.URL.Query()["core"]
		if len(cores) != 1 {
			err = derrors.New(derrors.CodeInvalid, "select one core")
		} else if reader == nil {
			err = derrors.New(derrors.CodeUnavailable, "core service log reader is unavailable")
		} else {
			logs, err = reader.ReadCoreServiceLogs(r.Context(), r.PathValue("id"), cores[0])
		}
		if err != nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[domain.CoreServiceLogs](err))
			return
		}
		_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(logs))
	})
}
