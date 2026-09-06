package outbound

import "github.com/wcyws/xui/internal/xraymodel/advanced"

func cloneOutboundSockopt(config advanced.SockoptConfig) advanced.SockoptConfig {
	clone := config
	if config.CustomSockopt != nil {
		clone.CustomSockopt = make([]advanced.CustomSockoptConfig, len(config.CustomSockopt))
		copy(clone.CustomSockopt, config.CustomSockopt)
	}
	if config.HappyEyeballs != nil {
		happyEyeballs := *config.HappyEyeballs
		clone.HappyEyeballs = &happyEyeballs
	}
	if config.TrustedXForwardedFor != nil {
		clone.TrustedXForwardedFor = make([]string, len(config.TrustedXForwardedFor))
		copy(clone.TrustedXForwardedFor, config.TrustedXForwardedFor)
	}
	return clone
}
