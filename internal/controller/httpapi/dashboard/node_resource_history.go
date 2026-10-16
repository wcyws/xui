package dashboard

import (
	"context"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"net/http"
)

type NodeResourceHistoryReader interface {
	GetSystemHistory(context.Context, string, domain.NodeResourceHistoryQuery) (domain.NodeResourceHistory, error)
	GetXrayHistory(context.Context, string, domain.NodeResourceHistoryQuery) (domain.NodeResourceHistory, error)
	GetXrayOnlineHistory(context.Context, string, domain.NodeResourceHistoryQuery) (domain.NodeResourceHistory, error)
}
type NodeResourceHistoryHandler struct{ reader NodeResourceHistoryReader }

func NewNodeResourceHistoryHandler(reader NodeResourceHistoryReader) *NodeResourceHistoryHandler {
	return &NodeResourceHistoryHandler{reader: reader}
}
func (h *NodeResourceHistoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetNodeResourceHistory(w, r)
}
func (h *NodeResourceHistoryHandler) HandleGetNodeResourceHistory(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	original, err := parseHistoryQuery(r)
	resource := r.URL.Query().Get("resource")
	if err == nil && resource != "system" && resource != "xray" && resource != "xray_online" {
		err = derrors.New(derrors.CodeInvalid, "invalid resource history type")
	}
	if err == nil {
		if h == nil || isNilLike(h.reader) {
			err = derrors.New(derrors.CodeUnavailable, "node resource history unavailable")
		} else {
			q := domain.NodeResourceHistoryQuery{From: original.From, To: original.To, Limit: original.Limit, Cursor: original.Cursor}
			var data domain.NodeResourceHistory
			if resource == "system" {
				data, err = h.reader.GetSystemHistory(r.Context(), r.PathValue("id"), q)
			} else if resource == "xray" {
				data, err = h.reader.GetXrayHistory(r.Context(), r.PathValue("id"), q)
			} else {
				data, err = h.reader.GetXrayOnlineHistory(r.Context(), r.PathValue("id"), q)
			}
			if err == nil {
				return common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
			}
		}
	}
	return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.NodeResourceHistory](err)))
}
