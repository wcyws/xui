package dashboard

import (
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	domain "github.com/wcyws/xui/internal/controller/dashboard"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	"net/http"
)

func NodeCardsHandler(cards *domain.NodeCards) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cards == nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[[]domain.NodeCard](derrors.New(derrors.CodeUnavailable, "node cards unavailable")))
			return
		}
		rows, err := cards.GetNodeCards(r.Context())
		if err != nil {
			_ = common.WriteAPIResultContext(w, r.Context(), result.Err[[]domain.NodeCard](err))
			return
		}
		_ = common.WriteAPIResultContext(w, r.Context(), result.Ok(rows))
	})
}
