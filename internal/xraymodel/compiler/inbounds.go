package compiler

import (
	"fmt"
	"strings"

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

// ClientStatIdentity is the explicit persisted statistics identity for one
// stable global client. The compiler keeps the value opaque and uses it
// verbatim as the Core user email.
type ClientStatIdentity struct {
	ClientID             string
	XrayUserStatIdentity string
}

// ClientIdentity records the Core email actually emitted for one compiled
// client. A client appears at most once in this mapping.
type ClientIdentity struct {
	ClientID  string
	CoreEmail string
}

// InboundBinding records the actual tag, Core protocol, and client members of
// one compiled inbound.
type ServiceIdentity struct {
	ServiceID string
	LinkID    string
	Version   int64
	CoreEmail string
}

type RelayOutboundIdentity struct {
	ServiceID  string
	LinkID     string
	Version    int64
	OutboundID string
}

type InboundBinding struct {
	ServiceIDs []string
	InboundID  string
	Tag        string
	Protocol   string
	ClientIDs  []string
}

// CompiledInbounds is the atomic result of one inbound compilation. JSON and
// the identity/binding mappings are produced from the same rendered values.
type CompiledInbounds struct {
	ServiceIdentities []ServiceIdentity
	JSON              []map[string]any
	ClientIdentities  []ClientIdentity
	InboundBindings   []InboundBinding
}

// CompileInbounds consumes PM05's typed inbound IR in caller order and returns
// final Xray inbound JSON values plus the identity and binding mappings from
// those same rendered values. Every nested value is produced by a typed PM06
// renderer; source IR is never used as a raw JSON passthrough.
func CompileInbounds(inputs []inbound.InboundIR, identities []ClientStatIdentity) (CompiledInbounds, error) {
	identityByClient, err := indexClientStatIdentities(identities)
	if err != nil {
		return CompiledInbounds{}, err
	}

	compiled := CompiledInbounds{
		JSON:             make([]map[string]any, 0, len(inputs)),
		ClientIdentities: make([]ClientIdentity, 0),
		InboundBindings:  make([]InboundBinding, 0, len(inputs)),
	}
	seenIDs := make(map[string]struct{}, len(inputs))
	seenTags := make(map[string]struct{}, len(inputs))
	seenClients := make(map[string]struct{})
	clientByCoreEmail := make(map[string]string)

	for i := range inputs {
		input := &inputs[i]
		if err := validateInboundIdentity(*input, seenIDs, seenTags); err != nil {
			return CompiledInbounds{}, err
		}

		clientIDs, clientIdentities, err := applyClientStatIdentities(
			*input,
			identityByClient,
			clientByCoreEmail,
		)
		if err != nil {
			return CompiledInbounds{}, err
		}

		compiledInput := *input
		compiledInput.Clients = clientIdentities
		value, err := compileInbound(compiledInput)
		if err != nil {
			return CompiledInbounds{}, compileInboundError(input.ID, "renderer failed", err)
		}

		serviceIDs := []string(nil)
		for _, member := range clientIdentities {
			if member.ServiceID != "" {
				serviceIDs = append(serviceIDs, member.ServiceID)
				compiled.ServiceIdentities = append(compiled.ServiceIdentities, ServiceIdentity{ServiceID: member.ServiceID, LinkID: member.RelayLinkID, Version: member.RelayVersion, CoreEmail: member.Email})
			}
		}
		compiled.JSON = append(compiled.JSON, value)
		for _, clientID := range clientIDs {
			if _, exists := seenClients[clientID]; exists {
				continue
			}
			seenClients[clientID] = struct{}{}
			compiled.ClientIdentities = append(compiled.ClientIdentities, ClientIdentity{
				ClientID:  clientID,
				CoreEmail: identityByClient[clientID],
			})
		}

		protocol := value["protocol"].(string)
		compiled.InboundBindings = append(compiled.InboundBindings, InboundBinding{
			ServiceIDs: serviceIDs,
			InboundID:  input.ID,
			Tag:        input.Tag,
			Protocol:   protocol,
			ClientIDs:  clientIDs,
		})
	}

	return compiled, nil
}

func indexClientStatIdentities(identities []ClientStatIdentity) (map[string]string, error) {
	byClient := make(map[string]string, len(identities))
	for _, identity := range identities {
		if identity.ClientID == "" || identity.XrayUserStatIdentity == "" {
			err := compileInboundError("", "client statistics identity is incomplete", nil)
			if identity.ClientID != "" {
				err = err.WithContext("client_id", identity.ClientID)
			}
			return nil, err
		}
		if existing, ok := byClient[identity.ClientID]; ok {
			if existing != identity.XrayUserStatIdentity {
				return nil, compileInboundError("", "client statistics identity is contradictory", nil).
					WithContext("client_id", identity.ClientID)
			}
			continue
		}
		byClient[identity.ClientID] = identity.XrayUserStatIdentity
	}
	return byClient, nil
}

func applyClientStatIdentities(
	input inbound.InboundIR,
	identityByClient map[string]string,
	clientByCoreEmail map[string]string,
) ([]string, []inbound.ClientIR, error) {
	clients := append([]inbound.ClientIR(nil), input.Clients...)
	clientIDs := make([]string, 0, len(clients))
	caseFolded := make(map[string]struct{}, len(clients))

	for i := range clients {
		clientID := clients[i].ID
		coreEmail, ok := identityByClient[clientID]
		if clients[i].ServiceID != "" {
			if clients[i].ServiceID != clientID || clients[i].RelayLinkID == "" || clients[i].RelayVersion < 1 || ok {
				return nil, nil, compileInboundError(input.ID, "service identity is ambiguous", nil)
			}
			coreEmail, ok = clients[i].Email, true
		}
		if !ok || coreEmail == "" {
			return nil, nil, compileInboundError(input.ID, "client statistics identity is missing", nil).
				WithContext("client_id", clientID)
		}

		if existingClient, ok := clientByCoreEmail[coreEmail]; ok && existingClient != clientID {
			return nil, nil, compileInboundError(input.ID, "client statistics identity maps to multiple clients", nil).
				WithContext("client_id", clientID)
		}
		clientByCoreEmail[coreEmail] = clientID

		if input.Protocol == ir.ProtocolVLESS {
			folded := strings.ToLower(coreEmail)
			if _, ok := caseFolded[folded]; ok {
				return nil, nil, compileInboundError(input.ID, "vless client statistics identities are ambiguous", nil).
					WithContext("client_id", clientID)
			}
			caseFolded[folded] = struct{}{}
		}

		clients[i].Email = coreEmail
		if clients[i].ServiceID == "" {
			clientIDs = append(clientIDs, clientID)
		}
	}
	return clientIDs, clients, nil
}

func validateInboundIdentity(input inbound.InboundIR, seenIDs, seenTags map[string]struct{}) error {
	if input.ID == "" {
		return compileInboundError(input.ID, "inbound id is empty", nil)
	}
	if _, exists := seenIDs[input.ID]; exists {
		return compileInboundError(input.ID, "duplicate inbound id", nil)
	}
	seenIDs[input.ID] = struct{}{}

	if input.Tag == "" {
		return compileInboundError(input.ID, "inbound tag is empty", nil)
	}
	if _, exists := seenTags[input.Tag]; exists {
		return compileInboundError(input.ID, "duplicate inbound tag", nil)
	}
	seenTags[input.Tag] = struct{}{}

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
		xhttpFields := xhttpSettings.Map()
		xhttpFields["xmux"] = xmux
		streamSettings[transportKey] = xhttpFields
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

func compileInboundError(inboundID, message string, cause error) *derr.DomainError {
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
