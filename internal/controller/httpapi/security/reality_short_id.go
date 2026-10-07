package security

import (
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
)

type RealityShortIDGenerator func() (string, error)

type RealityShortIDHandler struct{ generate RealityShortIDGenerator }

type shortIDResponse struct {
	ShortID string `json:"short_id"`
}

func NewRealityShortIDHandler(generate RealityShortIDGenerator) *RealityShortIDHandler {
	return &RealityShortIDHandler{generate: generate}
}

func (h *RealityShortIDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGenerateRealityShortID(w, r)
}

// HandleGenerateRealityShortID consumes no body, query or target input.
func (h *RealityShortIDHandler) HandleGenerateRealityShortID(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[shortIDResponse](err)))
	}
	if h == nil || h.generate == nil {
		return failure(derrors.New(derrors.CodeUnavailable, "REALITY short ID generator is unavailable"))
	}
	shortID, err := h.generate()
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(shortIDResponse{ShortID: shortID}))
}
