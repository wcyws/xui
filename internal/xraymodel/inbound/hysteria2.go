package inbound

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildHysteria2Inbound identifies invalid input to
	// BuildHysteria2InboundIR.
	CodeBuildHysteria2Inbound derr.Code = "xray.inbound.hysteria2_invalid"

	buildHysteria2Operation = "inbound.BuildHysteria2InboundIR"
)

// ErrBuildHysteria2InboundIR matches errors returned by
// BuildHysteria2InboundIR.
var ErrBuildHysteria2InboundIR = derr.New(CodeBuildHysteria2Inbound, "hysteria2 inbound input is invalid")

// BuildHysteria2InboundIR validates the inbound combination first, then maps
// the supplied clients in their existing order. It never mutates inbound,
// clients, or any nested raw payload.
func BuildHysteria2InboundIR(inbound ResolvedInbound, clients []ir.GlobalClient) (InboundIR, error) {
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
		return InboundIR{}, buildHysteria2Error(inbound.ID, "inbound combination is invalid", path, "validation_code", code)
	}
	if inbound.Protocol != ir.ProtocolHysteria2 {
		return InboundIR{}, buildHysteria2Error(inbound.ID, "inbound protocol is not hysteria2", "protocol")
	}

	payload, ok := parseHysteria2ProtocolConfig(inbound.ProtocolConfig)
	if !ok {
		return InboundIR{}, buildHysteria2Error(inbound.ID, "hysteria2 protocol payload is invalid", "protocol_config")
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
		Transport:          inbound.Transport,
		Security:           inbound.Security,
		Sockopt:            cloneInboundSockopt(inbound.Sockopt),
		FinalMask:          cloneInboundFinalMask(inbound.FinalMask),
		XMUX:               inbound.XMUX,
		Hysteria2Version:   payload.Version,
		Clients:            make([]ClientIR, 0, len(clients)),
	}
	if inbound.Transport.Hysteria != nil {
		settings := transport.CloneHysteriaSettings(*inbound.Transport.Hysteria)
		out.Transport.Hysteria = &settings
	}

	for i := range clients {
		client := clients[i]
		path := fmt.Sprintf("clients[%d].id", i)
		if client.ID == "" {
			return InboundIR{}, buildHysteria2Error(inbound.ID, "hysteria2 client id is invalid", path)
		}

		auth, ok := parseHysteria2Identity(client.Identity)
		if !ok {
			return InboundIR{}, buildHysteria2Error(
				inbound.ID,
				"hysteria2 client identity is invalid",
				fmt.Sprintf("clients[%d].identity.hy2_auth", i),
				"client_id", client.ID,
			)
		}

		out.Clients = append(out.Clients, ClientIR{
			ID:            client.ID,
			Email:         clientEmail(inbound.ClientRefs, client.ID),
			Hysteria2Auth: auth,
		})
	}

	return out, nil
}

type hysteria2ProtocolPayload struct {
	Version int
}

func parseHysteria2ProtocolConfig(raw json.RawMessage) (hysteria2ProtocolPayload, bool) {
	fields := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return hysteria2ProtocolPayload{}, false
	}
	if len(fields) != 1 {
		return hysteria2ProtocolPayload{}, false
	}

	value, ok := fields["version"]
	if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		return hysteria2ProtocolPayload{}, false
	}
	var version int
	if json.Unmarshal(value, &version) != nil || version != 2 {
		return hysteria2ProtocolPayload{}, false
	}
	return hysteria2ProtocolPayload{Version: version}, true
}

func parseHysteria2Identity(raw json.RawMessage) (string, bool) {
	fields := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) == 0 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return "", false
	}
	if len(fields) != 1 {
		return "", false
	}

	value, ok := fields["hy2_auth"]
	if !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		return "", false
	}
	var auth string
	if json.Unmarshal(value, &auth) != nil {
		return "", false
	}
	if auth == "" || strings.TrimSpace(auth) != auth {
		return "", false
	}
	return auth, true
}

func buildHysteria2Error(inboundID, message, path string, extra ...string) *derr.DomainError {
	pairs := []string{"inbound_id", inboundID, "path", path}
	if len(extra) >= 2 && extra[0] == "client_id" && extra[1] != "" {
		pairs = append(pairs, extra[0], extra[1])
	} else if len(extra) >= 2 && extra[0] == "validation_code" && extra[1] != "" {
		pairs = append(pairs, extra[0], extra[1])
	}
	return derr.New(CodeBuildHysteria2Inbound, message).WithOp(buildHysteria2Operation).WithContext(pairs...)
}
