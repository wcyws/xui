package security

import (
	"errors"
	"net/http"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	modelsecurity "github.com/wcyws/xui/internal/xraymodel/security"
)

type RealityKeyPairGenerator func() (modelsecurity.KeyPair, error)

type RealityKeyPairHandler struct{ generate RealityKeyPairGenerator }

type keyPairResponse struct {
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
}

func NewRealityKeyPairHandler(generate RealityKeyPairGenerator) *RealityKeyPairHandler {
	return &RealityKeyPairHandler{generate: generate}
}

func (h *RealityKeyPairHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.HandleGenerateRealityKeyPair(w, r)
}

// HandleGenerateRealityKeyPair consumes no body, query or target input.
func (h *RealityKeyPairHandler) HandleGenerateRealityKeyPair(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[keyPairResponse](err)))
	}
	if h == nil || h.generate == nil {
		return failure(derrors.New(derrors.CodeUnavailable, "REALITY key pair generator is unavailable"))
	}
	pair, err := h.generate()
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(keyPairResponse{PrivateKey: pair.PrivateKey, PublicKey: pair.PublicKey}))
}
