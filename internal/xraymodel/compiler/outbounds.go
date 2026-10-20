package compiler

import (
	"fmt"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeCompileOutbounds identifies invalid input or a renderer failure while
	// compiling final outbound JSON.
	CodeCompileOutbounds derr.Code = "xray.compiler.outbounds_invalid"

	compileOutboundsOperation = "compiler.CompileOutbounds"
)

// ErrCompileOutbounds matches errors returned by CompileOutbounds.
var ErrCompileOutbounds = derr.New(CodeCompileOutbounds, "outbound compilation failed")

// CompileOutbounds consumes PM05's typed outbound IR in caller order and
// returns final Xray outbound JSON values. Every nested value is produced by a
// typed PM06 renderer or a fresh protocol-settings map.
func CompileOutbounds(inputs []outbound.OutboundIR) ([]map[string]any, error) {
	compiled := make([]map[string]any, 0, len(inputs))
	seenIDs := make(map[string]struct{}, len(inputs))
	seenTags := make(map[string]struct{}, len(inputs))

	for i := range inputs {
		input := &inputs[i]
		if err := validateOutboundIdentity(*input, seenIDs, seenTags); err != nil {
			return nil, err
		}

		value, err := compileOutbound(*input)
		if err != nil {
			return nil, compileOutboundError(input.ID, "renderer failed", err)
		}
		compiled = append(compiled, value)
	}

	return compiled, nil
}

func validateOutboundIdentity(input outbound.OutboundIR, seenIDs, seenTags map[string]struct{}) error {
	if input.ID == "" {
		return compileOutboundError(input.ID, "outbound id is empty", nil)
	}
	if _, exists := seenIDs[input.ID]; exists {
		return compileOutboundError(input.ID, "duplicate outbound id", nil)
	}
	seenIDs[input.ID] = struct{}{}

	if input.Tag != "" {
		if _, exists := seenTags[input.Tag]; exists {
			return compileOutboundError(input.ID, "duplicate outbound tag", nil)
		}
		seenTags[input.Tag] = struct{}{}
	}
	return nil
}

func compileOutbound(input outbound.OutboundIR) (map[string]any, error) {
	protocol, settings, err := renderOutboundProtocol(input)
	if err != nil {
		return nil, err
	}

	streamSettings, err := renderOutboundStreamSettings(input)
	if err != nil {
		return nil, err
	}

	mux, err := advanced.RenderMux(input.Mux)
	if err != nil {
		return nil, err
	}

	result := map[string]any{
		"protocol": protocol,
		"settings": settings,
		"mux":      mux,
	}
	if input.Tag != "" {
		result["tag"] = input.Tag
	}
	if input.SendThrough != "" {
		result["sendThrough"] = input.SendThrough
	}
	if streamSettings != nil {
		result["streamSettings"] = streamSettings
	}
	return result, nil
}

func renderOutboundProtocol(input outbound.OutboundIR) (string, map[string]any, error) {
	switch input.Protocol {
	case ir.ProtocolFreedom:
		return "freedom", renderFreedomSettings(input.Freedom), nil
	case ir.ProtocolBlackhole:
		if input.Blackhole == nil {
			return "", nil, fmt.Errorf("blackhole settings are missing")
		}
		return "blackhole", renderBlackholeSettings(*input.Blackhole), nil
	case ir.ProtocolVLESS:
		if input.VLESS == nil {
			return "", nil, fmt.Errorf("vless settings are missing")
		}
		id := input.VLESS.ServiceUUID
		if input.VLESS.ID != nil {
			if input.VLESS.ServiceUUID != "" {
				return "", nil, derr.New(CodeCompileOutbounds, "vless credential sources conflict").WithContext("outbound_id", input.ID, "path", "vless.id", "validation_code", "outbound.vless_source_conflict")
			}
			id = *input.VLESS.ID
			if id == "" || strings.TrimSpace(id) != id {
				return "", nil, derr.New(CodeCompileOutbounds, "vless upstream id is invalid").WithContext("outbound_id", input.ID, "path", "vless.id", "validation_code", "outbound.vless_id_invalid")
			}
		} else {
			if id == "" {
				return "", nil, derr.New(CodeCompileOutbounds, "vless credential is missing").WithContext("outbound_id", input.ID, "path", "vless.service_uuid", "validation_code", "outbound.vless_service_uuid_invalid")
			}
			if input.VLESS.Level != nil {
				return "", nil, derr.New(CodeCompileOutbounds, "vless internal level is not supported").WithContext("outbound_id", input.ID, "path", "vless.level", "validation_code", "outbound.vless_level_invalid")
			}
		}
		if input.VLESS.Encryption == "" {
			return "", nil, fmt.Errorf("vless encryption is missing")
		}
		encryption, err := security.RenderVLESSEncryption(
			security.VLESSProtocolConfig{
				Encryption: input.VLESS.Encryption,
				Flow:       input.VLESS.Flow,
			},
			transport.SideOutbound,
		)
		if err != nil {
			return "", nil, err
		}
		settings := map[string]any{
			"address":    input.VLESS.Address,
			"port":       input.VLESS.Port,
			"id":         id,
			"encryption": encryption.Encryption,
		}
		if encryption.Flow != "" {
			settings["flow"] = encryption.Flow
		}
		if input.VLESS.ID != nil && input.VLESS.Level != nil {
			settings["level"] = *input.VLESS.Level
		}
		return "vless", settings, nil
	case ir.ProtocolHysteria2:
		if input.Hysteria2 == nil {
			return "", nil, fmt.Errorf("hysteria2 settings are missing")
		}
		return "hysteria", map[string]any{
			"version": input.Hysteria2.Version,
			"address": input.Hysteria2.Address,
			"port":    input.Hysteria2.Port,
		}, nil
	case ir.ProtocolSocks:
		if input.Socks == nil {
			return "", nil, fmt.Errorf("socks settings are missing")
		}
		return "socks", renderSocksSettings(*input.Socks), nil
	case ir.ProtocolHTTP:
		if input.HTTP == nil {
			return "", nil, fmt.Errorf("http settings are missing")
		}
		return "http", renderHTTPSettings(*input.HTTP), nil
	case ir.ProtocolWireGuard:
		if input.WireGuard == nil {
			return "", nil, fmt.Errorf("wireguard settings are missing")
		}
		return "wireguard", renderWireGuardSettings(*input.WireGuard), nil
	default:
		return "", nil, fmt.Errorf("unsupported outbound protocol %q", input.Protocol)
	}
}

func renderOutboundStreamSettings(input outbound.OutboundIR) (map[string]any, error) {
	var config transport.Config
	var securityConfig security.SecurityConfig
	var finalMask advanced.FinalMaskConfig
	switch input.Protocol {
	case ir.ProtocolFreedom, ir.ProtocolSocks, ir.ProtocolHTTP, ir.ProtocolWireGuard:
		sockopt, err := advanced.RenderSockopt(input.Sockopt)
		if err != nil {
			return nil, err
		}
		return map[string]any{"sockopt": sockopt}, nil
	case ir.ProtocolVLESS:
		if input.VLESS == nil {
			return nil, fmt.Errorf("vless settings are missing")
		}
		config = input.VLESS.Transport
		securityConfig = input.VLESS.Security
		finalMask = input.VLESS.FinalMask
	case ir.ProtocolHysteria2:
		if input.Hysteria2 == nil {
			return nil, fmt.Errorf("hysteria2 settings are missing")
		}
		config = input.Hysteria2.Transport
		securityConfig = input.Hysteria2.Security
		finalMask = input.Hysteria2.FinalMask
	default:
		return nil, nil
	}

	if input.VLESS != nil && input.VLESS.DownloadSettings != nil {
		if report := outbound.ValidateXHTTPDownload(*input.VLESS); !report.Valid {
			f := report.Findings[0]
			return nil, derr.New(CodeCompileOutbounds, f.Message).WithContext("path", f.Path, "validation_code", f.Code)
		}
	}
	securityName, securityKey, securitySettings, err := renderOutboundSecurity(
		securityConfig,
		input.Protocol,
		config,
	)
	if err != nil {
		return nil, err
	}

	network, transportKey, transportSettings, err := renderOutboundTransport(config)
	if err != nil {
		return nil, err
	}

	sockopt, err := advanced.RenderSockopt(input.Sockopt)
	if err != nil {
		return nil, err
	}
	finalMaskSettings, err := advanced.RenderFinalMask(finalMask)
	if err != nil {
		return nil, err
	}
	streamSettings := map[string]any{
		"network":   network,
		"security":  securityName,
		"sockopt":   sockopt,
		"finalmask": finalMaskSettings,
	}
	if transportKey != "" {
		if websocketSettings, ok := transportSettings.(transport.WebSocketSettingsJSON); ok {
			websocketSettings.Headers = cloneStringMap(websocketSettings.Headers)
			transportSettings = websocketSettings
		}
		streamSettings[transportKey] = transportSettings
	}
	if securityKey != "" {
		streamSettings[securityKey] = securitySettings
	}
	if config.Kind == transport.KindXHTTP {
		xhttpSettings, ok := transportSettings.(transport.XHTTPSettingsJSON)
		if !ok {
			return nil, fmt.Errorf("xhttp renderer returned unexpected output type %T", transportSettings)
		}
		xmux, err := advanced.RenderXMUX(input.XMUX)
		if err != nil {
			return nil, err
		}
		xhttpFields := xhttpSettings.Map()
		xhttpFields["xmux"] = xmux
		if input.VLESS != nil && input.VLESS.DownloadSettings != nil {
			download, err := renderXHTTPDownload(*input.VLESS)
			if err != nil {
				return nil, err
			}
			xhttpFields["downloadSettings"] = download
		}
		streamSettings[transportKey] = xhttpFields
	}
	return streamSettings, nil
}

func renderOutboundTransport(config transport.Config) (string, string, any, error) {
	switch config.Kind {
	case transport.KindRaw:
		settings, err := transport.RenderRawSettings(config)
		return "tcp", "tcpSettings", settings, err
	case transport.KindXHTTP:
		settings, err := transport.RenderXHTTPSettings(config, transport.SideOutbound)
		return "splithttp", "xhttpSettings", settings, err
	case transport.KindWS:
		settings, err := transport.RenderWebSocketSettings(config)
		return "websocket", "wsSettings", settings, err
	case transport.KindGRPC:
		settings, err := transport.RenderGRPCSettings(config)
		return "grpc", "grpcSettings", settings, err
	case transport.KindHysteria:
		settings, err := transport.RenderHysteriaSettings(config, transport.SideOutbound)
		return "hysteria", "hysteriaSettings", settings, err
	default:
		return "", "", nil, fmt.Errorf("unsupported transport kind %q", config.Kind)
	}
}

func renderOutboundSecurity(config security.SecurityConfig, protocol ir.ProtocolKind, transportConfig transport.Config) (string, string, any, error) {
	report := security.ValidateSecurity(config, protocol, transportConfig, transport.SideOutbound)
	if !report.Valid {
		return "", "", nil, validationFailure(report.Findings)
	}

	switch config.Kind {
	case security.KindNone:
		return "none", "", nil, nil
	case security.KindTLS:
		settings, err := security.RenderTLSSettings(config, transport.SideOutbound)
		return "tls", "tlsSettings", settings, err
	case security.KindReality:
		settings, err := security.RenderRealitySettings(config, transport.SideOutbound)
		return "reality", "realitySettings", settings, err
	default:
		return "", "", nil, fmt.Errorf("unsupported security kind %q", config.Kind)
	}
}

func renderFreedomSettings(config outbound.FreedomConfig) map[string]any {
	settings := make(map[string]any)
	if config.DomainStrategy != "" {
		settings["domainStrategy"] = config.DomainStrategy
	}
	if config.Redirect != "" {
		settings["redirect"] = config.Redirect
	}
	if config.UserLevel != 0 {
		settings["userLevel"] = config.UserLevel
	}
	if config.Fragment != nil {
		fragment := map[string]any{"packets": config.Fragment.Packets}
		if config.Fragment.Length != nil {
			fragment["length"] = renderFreedomRange(*config.Fragment.Length)
		}
		if config.Fragment.Interval != nil {
			fragment["interval"] = renderFreedomRange(*config.Fragment.Interval)
		}
		if config.Fragment.MaxSplit != nil {
			fragment["maxSplit"] = renderFreedomRange(*config.Fragment.MaxSplit)
		}
		settings["fragment"] = fragment
	}
	if config.Noises != nil {
		noises := make([]map[string]any, len(config.Noises))
		for i, noise := range config.Noises {
			compiled := map[string]any{
				"type":    noise.Type,
				"packet":  noise.Packet,
				"applyTo": noise.ApplyTo,
			}
			if noise.Delay != nil {
				compiled["delay"] = renderFreedomRange(*noise.Delay)
			}
			noises[i] = compiled
		}
		settings["noises"] = noises
	}
	if config.ProxyProtocol != 0 {
		settings["proxyProtocol"] = config.ProxyProtocol
	}
	if config.FinalRules != nil {
		rules := make([]map[string]any, len(config.FinalRules))
		for i, rule := range config.FinalRules {
			compiled := map[string]any{"action": rule.Action}
			if rule.Network != nil {
				compiled["network"] = append([]string(nil), rule.Network...)
			}
			if rule.Port != nil {
				ports := make([]string, len(rule.Port))
				for j, port := range rule.Port {
					ports[j] = formatFreedomRange(int64(port.From), int64(port.To))
				}
				compiled["port"] = strings.Join(ports, ",")
			}
			if rule.IP != nil {
				compiled["ip"] = append([]string(nil), rule.IP...)
			}
			if rule.BlockDelay != nil {
				compiled["blockDelay"] = renderFreedomRange(*rule.BlockDelay)
			}
			rules[i] = compiled
		}
		settings["finalRules"] = rules
	}
	return settings
}

func renderFreedomRange(value outbound.FreedomRange) string {
	return formatFreedomRange(int64(value.From), int64(value.To))
}

func formatFreedomRange(from, to int64) string {
	if from == to {
		return fmt.Sprintf("%d", from)
	}
	return fmt.Sprintf("%d-%d", from, to)
}

func renderBlackholeSettings(config outbound.BlackholeConfig) map[string]any {
	return map[string]any{
		"response": map[string]any{"type": string(config.Response.Type)},
	}
}

func renderSocksSettings(config outbound.SocksConfig) map[string]any {
	settings := map[string]any{
		"address": config.Address,
		"port":    config.Port,
		"level":   config.UserLevel,
	}
	if config.Username != "" {
		settings["user"] = config.Username
		settings["pass"] = config.Password
	}
	return settings
}

func renderHTTPSettings(config outbound.HTTPConfig) map[string]any {
	settings := map[string]any{
		"address": config.Address,
		"port":    config.Port,
		"level":   config.UserLevel,
	}
	if config.Username != "" {
		settings["user"] = config.Username
		settings["pass"] = config.Password
	}
	return settings
}

func renderWireGuardSettings(config outbound.WireGuardConfig) map[string]any {
	peers := make([]map[string]any, len(config.Peers))
	for i, peer := range config.Peers {
		compiled := map[string]any{
			"endpoint":  peer.Endpoint,
			"publicKey": peer.PublicKey,
		}
		if peer.PreSharedKey != "" {
			compiled["preSharedKey"] = peer.PreSharedKey
		}
		peers[i] = compiled
	}

	settings := map[string]any{
		"secretKey": config.PrivateKey,
		"address":   append([]string(nil), config.Addresses...),
		"peers":     peers,
	}
	if config.Reserved != nil {
		settings["reserved"] = append([]byte(nil), config.Reserved...)
	}
	if config.MTU != 0 {
		settings["mtu"] = config.MTU
	}
	if config.NoKernelTun {
		settings["noKernelTun"] = true
	}
	if config.DomainStrategy != "" {
		settings["domainStrategy"] = config.DomainStrategy
	}
	return settings
}

func compileOutboundError(outboundID, message string, cause error) error {
	err := derr.New(CodeCompileOutbounds, message).
		WithOp(compileOutboundsOperation).
		WithContext("outbound_id", outboundID)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}
