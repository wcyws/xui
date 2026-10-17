package inbound

import (
	"encoding/json"

	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func cloneInboundSockopt(config advanced.SockoptConfig) advanced.SockoptConfig {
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

func cloneInboundFinalMask(config advanced.FinalMaskConfig) advanced.FinalMaskConfig {
	clone := config
	if config.TCP != nil {
		clone.TCP = make([]advanced.TCPMask, len(config.TCP))
		for i := range config.TCP {
			clone.TCP[i] = config.TCP[i]
			clone.TCP[i].Settings = cloneInboundRawMessage(config.TCP[i].Settings)
		}
	}
	if config.UDP != nil {
		clone.UDP = make([]advanced.UDPMask, len(config.UDP))
		for i := range config.UDP {
			clone.UDP[i] = config.UDP[i]
			clone.UDP[i].Settings = cloneInboundRawMessage(config.UDP[i].Settings)
		}
	}
	if config.QuicParams != nil {
		quicParams := *config.QuicParams
		if config.QuicParams.UdpHop.PortList.Range != nil {
			quicParams.UdpHop.PortList.Range = make([]advanced.PortRange, len(config.QuicParams.UdpHop.PortList.Range))
			copy(quicParams.UdpHop.PortList.Range, config.QuicParams.UdpHop.PortList.Range)
		}
		clone.QuicParams = &quicParams
	}
	return clone
}

func cloneInboundRawMessage(value *json.RawMessage) *json.RawMessage {
	if value == nil {
		return nil
	}
	clone := json.RawMessage(nil)
	if *value != nil {
		clone = make(json.RawMessage, len(*value))
		copy(clone, *value)
	}
	return &clone
}

func cloneInboundXHTTPTransport(config transport.Config) transport.Config {
	if config.Raw != nil {
		settings := transport.CloneRawSettings(*config.Raw)
		config.Raw = &settings
	}
	if config.XHTTP != nil {
		settings := transport.CloneXHTTPSettings(*config.XHTTP)
		config.XHTTP = &settings
	}
	return config
}
