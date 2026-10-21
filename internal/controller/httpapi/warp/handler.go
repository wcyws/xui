package warp

import (
	"errors"
	"net/http"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/contracts/result"
	"github.com/wcyws/xui/internal/controller/httpapi/common"
	domainwarp "github.com/wcyws/xui/internal/controller/warp"
)

type Handler struct {
	service *domainwarp.Service
	source  domainwarp.Source
}

func NewHandler(service *domainwarp.Service, source domainwarp.Source) *Handler {
	return &Handler{service: service, source: source}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = h.Handle(w, r)
}

func (h *Handler) Handle(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	failure := func(err error) error {
		return errors.Join(err, common.WriteAPIResultContext(w, r.Context(), result.Err[domainwarp.WARPParameters](err)))
	}
	if h == nil || h.service == nil {
		return failure(derr.New(derr.CodeUnavailable, "WARP parameter service is unavailable"))
	}
	input := domainwarp.Input{Source: h.source}
	if h.source == domainwarp.Generate {
		var object *struct{}
		if err := common.DecodeJSON(r, &object); err != nil {
			return failure(err)
		}
		if object == nil {
			return failure(derr.New(derr.CodeInvalid, "request object is required"))
		}
	} else {
		var object *struct {
			DeviceID    *string `json:"device_id"`
			AccessToken *string `json:"access_token"`
			PrivateKey  *string `json:"private_key"`
		}
		if err := common.DecodeJSON(r, &object); err != nil {
			return failure(err)
		}
		if object == nil || object.DeviceID == nil || object.AccessToken == nil || object.PrivateKey == nil {
			return failure(derr.New(derr.CodeInvalid, "device_id, access_token and private_key are required"))
		}
		input.DeviceID, input.AccessToken, input.PrivateKey = *object.DeviceID, *object.AccessToken, *object.PrivateKey
	}
	parameters, err := h.service.PrepareWARPParameters(r.Context(), input)
	if err != nil {
		return failure(err)
	}
	return common.WriteAPIResultContext(w, r.Context(), result.Ok(parameters))
}
