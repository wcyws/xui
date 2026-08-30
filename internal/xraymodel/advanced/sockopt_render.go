package advanced

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderSockopt identifies invalid input to RenderSockopt.
	CodeRenderSockopt derr.Code = "xray.advanced.sockopt_invalid"

	renderSockoptOperation = "advanced.RenderSockopt"
)

// ErrRenderSockopt matches errors returned by RenderSockopt.
var ErrRenderSockopt = derr.New(CodeRenderSockopt, "sockopt configuration is invalid")

// SockoptJSON is the typed Sockopt JSON surface emitted for pinned Xray.
type SockoptJSON struct {
	Mark                 int32                 `json:"mark"`
	TCPFastOpen          any                   `json:"tcpFastOpen"`
	TProxy               string                `json:"tproxy"`
	AcceptProxyProtocol  bool                  `json:"acceptProxyProtocol"`
	DomainStrategy       string                `json:"domainStrategy"`
	DialerProxy          string                `json:"dialerProxy"`
	TCPKeepAliveInterval int32                 `json:"tcpKeepAliveInterval"`
	TCPKeepAliveIdle     int32                 `json:"tcpKeepAliveIdle"`
	TCPCongestion        string                `json:"tcpCongestion"`
	TCPWindowClamp       int32                 `json:"tcpWindowClamp"`
	TCPMaxSeg            int32                 `json:"tcpMaxSeg"`
	Penetrate            bool                  `json:"penetrate"`
	TCPUserTimeout       int32                 `json:"tcpUserTimeout"`
	V6Only               bool                  `json:"v6only"`
	Interface            string                `json:"interface"`
	TCPMPTCP             bool                  `json:"tcpMptcp"`
	CustomSockopt        []CustomSockoptConfig `json:"customSockopt"`
	AddressPortStrategy  string                `json:"addressPortStrategy"`
	HappyEyeballs        *HappyEyeballsConfig  `json:"happyEyeballs"`
	TrustedXForwardedFor []string              `json:"trustedXForwardedFor"`
}

// RenderSockopt normalizes, validates, and renders the typed Sockopt
// configuration. The returned mutable fields are isolated from config.
func RenderSockopt(config SockoptConfig) (SockoptJSON, error) {
	normalized := NormalizeSockopt(config)
	report := ValidateSockopt(normalized)
	if !report.Valid {
		finding := report.Findings[0]
		return SockoptJSON{}, renderSockoptError(finding.Path, finding.Code)
	}

	return SockoptJSON{
		Mark:                 normalized.Mark,
		TCPFastOpen:          normalized.TCPFastOpen,
		TProxy:               normalized.TProxy,
		AcceptProxyProtocol:  normalized.AcceptProxyProtocol,
		DomainStrategy:       normalized.DomainStrategy,
		DialerProxy:          normalized.DialerProxy,
		TCPKeepAliveInterval: normalized.TCPKeepAliveInterval,
		TCPKeepAliveIdle:     normalized.TCPKeepAliveIdle,
		TCPCongestion:        normalized.TCPCongestion,
		TCPWindowClamp:       normalized.TCPWindowClamp,
		TCPMaxSeg:            normalized.TCPMaxSeg,
		Penetrate:            normalized.Penetrate,
		TCPUserTimeout:       normalized.TCPUserTimeout,
		V6Only:               normalized.V6Only,
		Interface:            normalized.Interface,
		TCPMPTCP:             normalized.TCPMPTCP,
		CustomSockopt:        normalized.CustomSockopt,
		AddressPortStrategy:  normalized.AddressPortStrategy,
		HappyEyeballs:        normalized.HappyEyeballs,
		TrustedXForwardedFor: normalized.TrustedXForwardedFor,
	}, nil
}

func renderSockoptError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderSockopt, "sockopt validation failed").
		WithOp(renderSockoptOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
