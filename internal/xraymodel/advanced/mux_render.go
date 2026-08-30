package advanced

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderMux identifies an invalid Mux/XUDP renderer input.
	CodeRenderMux derr.Code = "xray.advanced.mux_invalid"
	// CodeUnsupportedXUDPProxyUDP443 identifies an XUDP UDP/443 policy outside
	// the pinned Xray set.
	CodeUnsupportedXUDPProxyUDP443 = "advanced.mux.xudp_proxy_udp443_unsupported"

	MuxXUDPProxyUDP443Reject = "reject"
	MuxXUDPProxyUDP443Allow  = "allow"
	MuxXUDPProxyUDP443Skip   = "skip"

	renderMuxOperation = "advanced.RenderMux"
)

// ErrRenderMux matches errors returned by RenderMux.
var ErrRenderMux = derr.New(CodeRenderMux, "mux configuration is invalid")

// MuxJSON is the typed Mux/XUDP JSON surface.
type MuxJSON struct {
	Enabled         bool   `json:"enabled"`
	Concurrency     int16  `json:"concurrency"`
	XudpConcurrency int16  `json:"xudpConcurrency"`
	XudpProxyUDP443 string `json:"xudpProxyUDP443"`
}

// RenderMux renders the typed Mux/XUDP configuration. An empty XUDP UDP/443
// policy uses Xray's reject default without changing the input configuration.
func RenderMux(config MuxConfig) (MuxJSON, error) {
	policy := config.XudpProxyUDP443
	if policy == "" {
		policy = MuxXUDPProxyUDP443Reject
	}
	switch policy {
	case MuxXUDPProxyUDP443Reject, MuxXUDPProxyUDP443Allow, MuxXUDPProxyUDP443Skip:
	default:
		return MuxJSON{}, renderMuxError(policy)
	}

	return MuxJSON{
		Enabled:         config.Enabled,
		Concurrency:     config.Concurrency,
		XudpConcurrency: config.XudpConcurrency,
		XudpProxyUDP443: policy,
	}, nil
}

func renderMuxError(policy string) *derr.DomainError {
	return derr.New(CodeRenderMux, "mux xudpProxyUDP443 policy is invalid").
		WithOp(renderMuxOperation).
		WithContext(
			"path", "config.xudpProxyUDP443",
			"validation_code", CodeUnsupportedXUDPProxyUDP443,
			"policy", policy,
		)
}
