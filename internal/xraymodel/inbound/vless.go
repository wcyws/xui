package inbound

import (
	"bytes"
	"encoding/json"
	"fmt"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildVLESSInbound identifies invalid input to BuildVLESSInboundIR.
	CodeBuildVLESSInbound derr.Code = "xray.inbound.vless_invalid"

	buildVLESSOperation = "inbound.BuildVLESSInboundIR"
)

// ErrBuildVLESSInboundIR matches errors returned by BuildVLESSInboundIR.
var ErrBuildVLESSInboundIR = derr.New(CodeBuildVLESSInbound, "vless inbound input is invalid")

// ResolvedInbound is the caller-shaped input for BuildVLESSInboundIR. The
// embedded neutral resolved inbound carries stable references and the typed
// transport/security configurations remain separate from protocol payloads.
type ResolvedInbound struct {
	ir.ResolvedInbound
	Services  []ServiceMember
	Transport transport.Config
	Security  security.SecurityConfig
	Sockopt   advanced.SockoptConfig
	FinalMask advanced.FinalMaskConfig
	XMUX      advanced.XMUXConfig
}

// ServiceMember comes only from the Controller's transaction-bound Relay
// reader. It is never a GlobalClient or a persisted Draft membership.
type ServiceMember struct {
	ServiceID    string
	LinkID       string
	Version      int64
	UUID         string
	StatIdentity string
}

// InboundIR is the typed PM05 view of one VLESS or Hysteria2 inbound. It
// intentionally does not contain Xray JSON aliases or source payloads.
type InboundIR struct {
	ID                 string                   `json:"id"`
	Tag                string                   `json:"tag"`
	Protocol           ir.ProtocolKind          `json:"protocol"`
	Listen             string                   `json:"listen,omitempty"`
	Port               int                      `json:"port"`
	DefaultOutboundID  string                   `json:"default_outbound_id,omitempty"`
	ResolvedOutboundID string                   `json:"resolved_outbound_id,omitempty"`
	TrafficPolicyRef   string                   `json:"traffic_policy_ref,omitempty"`
	Transport          transport.Config         `json:"transport"`
	Security           security.SecurityConfig  `json:"security"`
	Sockopt            advanced.SockoptConfig   `json:"sockopt"`
	FinalMask          advanced.FinalMaskConfig `json:"final_mask"`
	XMUX               advanced.XMUXConfig      `json:"xmux"`
	Decryption         string                   `json:"decryption,omitempty"`
	Hysteria2Version   int                      `json:"hysteria2_version,omitempty"`
	Clients            []ClientIR               `json:"clients"`
}

// ClientIR is one typed protocol client entry. VLESS UUID/flow and Hysteria2
// auth remain separate fields and are never treated as server security.
type ClientIR struct {
	ServiceID     string `json:"service_id,omitempty"`
	RelayLinkID   string `json:"relay_link_id,omitempty"`
	RelayVersion  int64  `json:"relay_version,omitempty"`
	ID            string `json:"id"`
	UUID          string `json:"uuid"`
	Email         string `json:"email,omitempty"`
	Flow          string `json:"flow,omitempty"`
	Hysteria2Auth string `json:"hysteria2_auth,omitempty"`
}

// BuildVLESSInboundIR validates the inbound combination first, then maps the
// supplied clients in their existing order. It never mutates inbound, clients,
// or any nested raw payload.
func BuildVLESSInboundIR(inbound ResolvedInbound, clients []ir.GlobalClient) (InboundIR, error) {
	report := ValidateInboundCombination(Config{
		Protocol:  inbound.Protocol,
		Transport: inbound.Transport,
		Security:  inbound.Security,
	})
	if !report.Valid {
		path := "protocol"
		code := ""
		if len(report.Findings) > 0 {
			path = report.Findings[0].Path
			code = report.Findings[0].Code
		}
		return InboundIR{}, buildVLESSError(inbound.ID, "inbound combination is invalid", path, "validation_code", code)
	}
	if inbound.Protocol != ir.ProtocolVLESS {
		return InboundIR{}, buildVLESSError(inbound.ID, "inbound protocol is not vless", "protocol")
	}

	payload, ok := parseVLESSProtocolConfig(inbound.ProtocolConfig)
	if !ok {
		return InboundIR{}, buildVLESSError(inbound.ID, "vless protocol payload is invalid", "protocol_config")
	}

	out := InboundIR{
		ID:                 inbound.ID,
		Tag:                inbound.Tag,
		Protocol:           inbound.Protocol,
		Listen:             inbound.Listen,
		Port:               inbound.Port,
		DefaultOutboundID:  inbound.DefaultOutboundID,
		ResolvedOutboundID: inbound.ResolvedOutboundID,
		TrafficPolicyRef:   inbound.TrafficPolicyRef,
		Transport:          cloneInboundXHTTPTransport(inbound.Transport),
		Security:           inbound.Security,
		Sockopt:            cloneInboundSockopt(inbound.Sockopt),
		FinalMask:          cloneInboundFinalMask(inbound.FinalMask),
		XMUX:               inbound.XMUX,
		Decryption:         payload.Decryption,
		Clients:            make([]ClientIR, 0, len(clients)),
	}

	for i := range clients {
		client := clients[i]
		path := fmt.Sprintf("clients[%d].id", i)
		if client.ID == "" {
			return InboundIR{}, buildVLESSError(inbound.ID, "vless client id is invalid", path)
		}

		uuid, ok := parseVLESSIdentity(client.Identity)
		if !ok {
			return InboundIR{}, buildVLESSError(
				inbound.ID,
				"vless client identity is invalid",
				fmt.Sprintf("clients[%d].identity.uuid", i),
				"client_id", client.ID,
			)
		}

		out.Clients = append(out.Clients, ClientIR{
			ID:    client.ID,
			UUID:  uuid,
			Email: clientEmail(inbound.ClientRefs, client.ID),
			Flow:  payload.Flow,
		})
	}
	for _, service := range inbound.Services {
		if len(clients) != 0 || inbound.Transport.Kind != transport.KindRaw || inbound.Security.Kind != security.KindReality || service.ServiceID == "" || service.LinkID == "" || service.Version < 1 || service.StatIdentity == "" || !validUUIDText(service.UUID) {
			return InboundIR{}, buildVLESSError(inbound.ID, "relay service membership is invalid", "services")
		}
		out.Clients = append(out.Clients, ClientIR{ID: service.ServiceID, ServiceID: service.ServiceID, RelayLinkID: service.LinkID, RelayVersion: service.Version, UUID: service.UUID, Email: service.StatIdentity, Flow: payload.Flow})
	}

	return out, nil
}

type vlessProtocolPayload struct {
	Decryption string
	Flow       string
}

func parseVLESSProtocolConfig(raw json.RawMessage) (vlessProtocolPayload, bool) {
	fields := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return vlessProtocolPayload{}, false
	}

	var payload vlessProtocolPayload
	for key, value := range fields {
		if key != "decryption" && key != "flow" {
			return vlessProtocolPayload{}, false
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) || json.Unmarshal(value, stringField(key, &payload)) != nil {
			return vlessProtocolPayload{}, false
		}
	}
	return payload, true
}

func stringField(key string, payload *vlessProtocolPayload) *string {
	if key == "decryption" {
		return &payload.Decryption
	}
	return &payload.Flow
}

func parseVLESSIdentity(raw json.RawMessage) (string, bool) {
	fields := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return "", false
	}
	if len(fields) != 1 {
		return "", false
	}

	value, ok := fields["uuid"]
	if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		return "", false
	}
	var uuid string
	if json.Unmarshal(value, &uuid) != nil || !validUUIDText(uuid) {
		return "", false
	}
	return uuid, true
}

func validUUIDText(value string) bool {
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

func clientEmail(refs []ir.ClientRef, clientID string) string {
	for i := range refs {
		if refs[i].ClientID == clientID {
			return refs[i].Email
		}
	}
	return ""
}

func buildVLESSError(inboundID, message, path string, extra ...string) *derr.DomainError {
	pairs := []string{"inbound_id", inboundID, "path", path}
	if len(extra) >= 2 && extra[0] == "client_id" && extra[1] != "" {
		pairs = append(pairs, extra[0], extra[1])
	} else if len(extra) >= 2 && extra[0] == "validation_code" && extra[1] != "" {
		pairs = append(pairs, extra[0], extra[1])
	}
	return derr.New(CodeBuildVLESSInbound, message).WithOp(buildVLESSOperation).WithContext(pairs...)
}
