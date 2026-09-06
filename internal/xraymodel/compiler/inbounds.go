package compiler

import (
	"fmt"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/inbound"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeCompileInbounds identifies invalid input or a renderer failure while
	// compiling final inbound JSON.
	CodeCompileInbounds derr.Code = "xray.compiler.inbounds_invalid"

	compileInboundsOperation = "compiler.CompileInbounds"
)

// ErrCompileInbounds matches errors returned by CompileInbounds.
var ErrCompileInbounds = derr.New(CodeCompileInbounds, "inbound compilation failed")

// CompileInbounds consumes PM05's typed inbound IR in caller order and returns
// final Xray inbound JSON values. Every nested value is produced by a typed
// PM06 renderer; source IR is never used as a raw JSON passthrough.
func CompileInbounds(inputs []inbound.InboundIR) ([]map[string]any, error) {
	compiled := make([]map[string]any, 0, len(inputs))
	seenIDs := make(map[string]struct{}, len(inputs))
	seenTags := make(map[string]struct{}, len(inputs))

	for i := range inputs {
		input := &inputs[i]
		if err := validateInboundIdentity(*input, seenIDs, seenTags); err != nil {
			return nil, err
		}

		value, err := compileInbound(*input)
		if err != nil {
			return nil, compileInboundError(input.ID, "renderer failed", err)
		}
		compiled = append(compiled, value)
	}

	return compiled, nil
}

func validateInboundIdentity(input inbound.InboundIR, seenIDs, seenTags map[string]struct{}) error {
	if input.ID == "" {
		return compileInboundError(input.ID, "inbound id is empty", nil)
	}
	if _, exists := seenIDs[input.ID]; exists {
		return compileInboundError(input.ID, "duplicate inbound id", nil)
	}
	seenIDs[input.ID] = struct{}{}

	if input.Tag != "" {
		if _, exists := seenTags[input.Tag]; exists {
			return compileInboundError(input.ID, "duplicate inbound tag", nil)
		}
		seenTags[input.Tag] = struct{}{}
	}

	if input.Port <= 0 || input.Port > 65535 {
		return compileInboundError(input.ID, "inbound port is invalid", nil)
	}
	return nil
}

func compileInbound(input inbound.InboundIR) (map[string]any, error) {
	protocol, settings, err := renderProtocol(input)
	if err != nil {
		return nil, err
	}

	combination := inbound.ValidateInboundCombination(inbound.Config{
		Protocol:  input.Protocol,
		Transport: input.Transport,
		Security:  input.Security,
	})
	if !combination.Valid {
		return nil, validationFailure(combination.Findings)
	}

	securityName, securityKey, securitySettings, err := renderSecurity(
		input.Security,
		input.Protocol,
		input.Transport,
	)
	if err != nil {
		return nil, err
	}

	network, transportKey, transportSettings, err := renderTransport(input.Transport)
	if err != nil {
		return nil, err
	}

	sockopt, err := advanced.RenderSockopt(input.Sockopt)
	if err != nil {
		return nil, err
	}
	finalMask, err := advanced.RenderFinalMask(input.FinalMask)
	if err != nil {
		return nil, err
	}
	xmux, err := advanced.RenderXMUX(input.XMUX)
	if err != nil {
		return nil, err
	}

	streamSettings := map[string]any{
		"network":   network,
		"security":  securityName,
		"sockopt":   sockopt,
		"finalmask": finalMask,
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
	if input.Transport.Kind == transport.KindXHTTP {
		xhttpSettings, ok := transportSettings.(transport.XHTTPSettingsJSON)
		if !ok {
			return nil, fmt.Errorf("xhttp renderer returned unexpected output type %T", transportSettings)
		}
		streamSettings[transportKey] = map[string]any{
			"mode": xhttpSettings.Mode,
			"xmux": xmux,
		}
	}

	result := map[string]any{
		"port":           input.Port,
		"protocol":       protocol,
		"settings":       settings,
		"streamSettings": streamSettings,
	}
	if input.Tag != "" {
		result["tag"] = input.Tag
	}
	if input.Listen != "" {
		result["listen"] = input.Listen
	}
	return result, nil
}

func renderProtocol(input inbound.InboundIR) (string, map[string]any, error) {
	switch input.Protocol {
	case ir.ProtocolVLESS:
		decryption, err := security.RenderVLESSEncryption(
			security.VLESSProtocolConfig{Decryption: input.Decryption},
			transport.SideInbound,
		)
		if err != nil {
			return "", nil, err
		}

		clients := make([]map[string]any, 0, len(input.Clients))
		for i := range input.Clients {
			client := input.Clients[i]
			if client.ID == "" || !validVLESSUUID(client.UUID) {
				return "", nil, fmt.Errorf("vless client %d is invalid", i)
			}
			flow, err := security.RenderVLESSEncryption(
				security.VLESSProtocolConfig{Flow: client.Flow},
				transport.SideInbound,
			)
			if err != nil {
				return "", nil, err
			}

			compiled := map[string]any{"id": client.UUID}
			if client.Email != "" {
				compiled["email"] = client.Email
			}
			if flow.Flow != "" {
				compiled["flow"] = flow.Flow
			}
			clients = append(clients, compiled)
		}

		settings := map[string]any{"clients": clients}
		if decryption.Decryption != "" {
			settings["decryption"] = decryption.Decryption
		}
		return "vless", settings, nil

	case ir.ProtocolHysteria2:
		if input.Hysteria2Version != 2 {
			return "", nil, fmt.Errorf("hysteria2 version %d is unsupported", input.Hysteria2Version)
		}

		clients := make([]map[string]any, 0, len(input.Clients))
		for i := range input.Clients {
			client := input.Clients[i]
			if client.ID == "" || client.Hysteria2Auth == "" {
				return "", nil, fmt.Errorf("hysteria2 client %d is invalid", i)
			}
			compiled := map[string]any{"auth": client.Hysteria2Auth}
			if client.Email != "" {
				compiled["email"] = client.Email
			}
			clients = append(clients, compiled)
		}
		return "hysteria", map[string]any{
			"version": input.Hysteria2Version,
			"clients": clients,
		}, nil

	default:
		return "", nil, fmt.Errorf("unsupported inbound protocol %q", input.Protocol)
	}
}

func validVLESSUUID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i := range value {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if value[i] != '-' {
				return false
			}
			continue
		}
		if !isHex(value[i]) {
			return false
		}
	}
	return true
}

func isHex(value byte) bool {
	return value >= '0' && value <= '9' || value >= 'a' && value <= 'f' || value >= 'A' && value <= 'F'
}

func renderTransport(config transport.Config) (string, string, any, error) {
	switch config.Kind {
	case transport.KindRaw:
		settings, err := transport.RenderRawSettings(config)
		return "tcp", "tcpSettings", settings, err
	case transport.KindXHTTP:
		settings, err := transport.RenderXHTTPSettings(config, transport.SideInbound)
		return "splithttp", "xhttpSettings", settings, err
	case transport.KindWS:
		settings, err := transport.RenderWebSocketSettings(config)
		return "websocket", "wsSettings", settings, err
	case transport.KindGRPC:
		settings, err := transport.RenderGRPCSettings(config)
		return "grpc", "grpcSettings", settings, err
	case transport.KindHysteria:
		settings, err := transport.RenderHysteriaSettings(config, transport.SideInbound)
		return "hysteria", "hysteriaSettings", settings, err
	default:
		return "", "", nil, fmt.Errorf("unsupported transport kind %q", config.Kind)
	}
}

func renderSecurity(config security.SecurityConfig, protocol ir.ProtocolKind, transportConfig transport.Config) (string, string, any, error) {
	report := security.ValidateSecurity(config, protocol, transportConfig, transport.SideInbound)
	if !report.Valid {
		return "", "", nil, validationFailure(report.Findings)
	}

	switch config.Kind {
	case security.KindNone:
		return "none", "", nil, nil
	case security.KindTLS:
		settings, err := security.RenderTLSSettings(config, transport.SideInbound)
		return "tls", "tlsSettings", settings, err
	case security.KindReality:
		settings, err := security.RenderRealitySettings(config, transport.SideInbound)
		return "reality", "realitySettings", settings, err
	default:
		return "", "", nil, fmt.Errorf("unsupported security kind %q", config.Kind)
	}
}

func validationFailure(findings []ir.Validation) error {
	if len(findings) == 0 {
		return fmt.Errorf("validation failed")
	}
	return fmt.Errorf("%s at %s", findings[0].Code, findings[0].Path)
}

func compileInboundError(inboundID, message string, cause error) error {
	err := derr.New(CodeCompileInbounds, message).
		WithOp(compileInboundsOperation).
		WithContext("inbound_id", inboundID)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	clone := make(map[string]string, len(values))
	for key, value := range values {
		clone[key] = value
	}
	return clone
}
