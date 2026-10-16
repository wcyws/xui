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

type NodeScopeHistoryReader interface {
	GetNodeScopeHistory(context.Context, string, domain.NodeScopeHistoryQuery) (domain.NodeScopeHistory, error)
}
type NodeScopeHistoryHandler struct{ reader NodeScopeHistoryReader }

func NewNodeScopeHistoryHandler(reader NodeScopeHistoryReader) *NodeScopeHistoryHandler {
	return &NodeScopeHistoryHandler{reader: reader}
}
func (h *NodeScopeHistoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetNodeScopeHistory(w, r)
}
func (h *NodeScopeHistoryHandler) HandleGetNodeScopeHistory(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	original, err := parseHistoryQuery(r)
	scope := r.URL.Query().Get("scope")
	if err == nil && scope != "client" && scope != "inbound" && scope != "outbound" {
		err = derrors.New(derrors.CodeInvalid, "invalid scope history type")
	}
	if err == nil {
		if h == nil || isNilLike(h.reader) {
			err = derrors.New(derrors.CodeUnavailable, "node scope history unavailable")
		} else {
			q := domain.NodeScopeHistoryQuery{Scope: scope, From: original.From, To: original.To, Limit: original.Limit, Cursor: original.Cursor}
			var data domain.NodeScopeHistory
			data, err = h.reader.GetNodeScopeHistory(r.Context(), r.PathValue("id"), q)
			if err == nil {
				return common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
			}
		}
	}
	return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.NodeScopeHistory](err)))
}
