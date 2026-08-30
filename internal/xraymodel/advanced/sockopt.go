package advanced

// CustomSockoptConfig is the typed custom socket-option configuration shape
// mirrored from pinned Xray.
type CustomSockoptConfig struct {
	System  string `json:"system"`
	Network string `json:"network"`
	Level   string `json:"level"`
	Opt     string `json:"opt"`
	Value   string `json:"value"`
	Type    string `json:"type"`
}

// SockoptConfig is the complete typed socket-option configuration surface
// mirrored from pinned Xray.
type SockoptConfig struct {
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

// NormalizeSockopt returns a normalized copy without changing config. The
// nested Happy Eyeballs defaults are applied only when the input is present.
func NormalizeSockopt(config SockoptConfig) SockoptConfig {
	normalized := config
	normalized.CustomSockopt = cloneCustomSockoptConfigs(config.CustomSockopt)
	normalized.TrustedXForwardedFor = cloneStrings(config.TrustedXForwardedFor)

	if config.HappyEyeballs != nil {
		happyEyeballs := NormalizeHappyEyeballs(*config.HappyEyeballs)
		normalized.HappyEyeballs = &happyEyeballs
	}

	return normalized
}

func cloneCustomSockoptConfigs(values []CustomSockoptConfig) []CustomSockoptConfig {
	if values == nil {
		return nil
	}
	clone := make([]CustomSockoptConfig, len(values))
	copy(clone, values)
	return clone
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	clone := make([]string, len(values))
	copy(clone, values)
	return clone
}
