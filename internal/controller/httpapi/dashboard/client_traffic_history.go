package dashboard

import (
	"context"
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type ClientTrafficHistoryReader interface {
	GetClientTrafficHistory(context.Context, domain.ClientTrafficHistoryQuery) (domain.ClientTrafficHistory, error)
}
type ClientTrafficHistoryHandler struct{ reader ClientTrafficHistoryReader }

func NewClientTrafficHistoryHandler(reader ClientTrafficHistoryReader) *ClientTrafficHistoryHandler {
	return &ClientTrafficHistoryHandler{reader: reader}
}
func (h *ClientTrafficHistoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetClientTrafficHistory(w, r)
}
func (h *ClientTrafficHistoryHandler) HandleGetClientTrafficHistory(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	q, err := parseHistoryQuery(r)
	if err == nil {
		if h == nil || isNilLike(h.reader) {
			err = derrors.New(derrors.CodeUnavailable, "client traffic history unavailable")
		} else {
			var data domain.ClientTrafficHistory
			data, err = h.reader.GetClientTrafficHistory(r.Context(), domain.ClientTrafficHistoryQuery{From: q.From, To: q.To, Limit: q.Limit, Cursor: q.Cursor})
			if err == nil {
				return common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
			}
		}
	}
	return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.ClientTrafficHistory](err)))
}
