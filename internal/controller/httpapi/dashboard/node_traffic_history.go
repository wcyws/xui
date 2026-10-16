package dashboard

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type NodeTrafficHistoryReader interface {
	GetNodeTrafficHistory(context.Context, string, domain.NodeTrafficHistoryQuery) (domain.NodeTrafficHistory, error)
}
type NodeTrafficHistoryHandler struct{ reader NodeTrafficHistoryReader }

func NewNodeTrafficHistoryHandler(reader NodeTrafficHistoryReader) *NodeTrafficHistoryHandler {
	return &NodeTrafficHistoryHandler{reader: reader}
}
func (h *NodeTrafficHistoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGetNodeTrafficHistory(w, r)
}
func (h *NodeTrafficHistoryHandler) HandleGetNodeTrafficHistory(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	q, err := parseHistoryQuery(r)
	if err == nil {
		if h == nil || isNilLike(h.reader) {
			err = derrors.New(derrors.CodeUnavailable, "node traffic history unavailable")
		} else {
			var data domain.NodeTrafficHistory
			data, err = h.reader.GetNodeTrafficHistory(r.Context(), r.PathValue("id"), q)
			if err == nil {
				return common.WriteAPIResultContext(w, r.Context(), result.Ok(data))
			}
		}
	}
	return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domain.NodeTrafficHistory](err)))
}
func parseHistoryQuery(r *http.Request) (domain.NodeTrafficHistoryQuery, error) {
	invalid := func() (domain.NodeTrafficHistoryQuery, error) {
		return domain.NodeTrafficHistoryQuery{}, derrors.New(derrors.CodeInvalid, "invalid traffic history range or cursor")
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return invalid()
	}
	for _, v := range values {
		if len(v) != 1 {
			return invalid()
		}
	}
	from, err := time.Parse(time.RFC3339Nano, values.Get("from"))
	if err != nil {
		return invalid()
	}
	to, err := time.Parse(time.RFC3339Nano, values.Get("to"))
	if err != nil || !from.Before(to) {
		return invalid()
	}
	limit := 200
	if raw, present := values["limit"]; present {
		if raw[0] == "" {
			return invalid()
		}
		for _, c := range raw[0] {
			if c < '0' || c > '9' {
				return invalid()
			}
		}
		limit, err = strconv.Atoi(raw[0])
		if err != nil || limit < 1 || limit > 500 {
			return invalid()
		}
	}
	if raw, present := values["cursor"]; present && raw[0] == "" {
		return invalid()
	}
	return domain.NodeTrafficHistoryQuery{From: from.UTC(), To: to.UTC(), Limit: limit, Cursor: values.Get("cursor")}, nil
}
