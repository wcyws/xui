package outbound

import (
	"encoding/json"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildVLESSOutbound identifies invalid input to
	// BuildVLESSOutboundIR.
	CodeBuildVLESSOutbound derr.Code = "xray.outbound.vless_invalid"

	buildVLESSOperation = "outbound.BuildVLESSOutboundIR"

	codeVLESSTransportInvalid   = "outbound.vless_transport_invalid"
	codeVLESSSecurityInvalid    = "outbound.vless_security_invalid"
	codeVLESSAddressInvalid     = "outbound.vless_address_invalid"
	codeVLESSPortInvalid        = "outbound.vless_port_invalid"
	codeVLESSServiceUUIDInvalid = "outbound.vless_service_uuid_invalid"
	codeVLESSEncryptionInvalid  = "outbound.vless_encryption_invalid"
)

// ErrBuildVLESSOutboundIR matches errors returned by BuildVLESSOutboundIR.
var ErrBuildVLESSOutboundIR = derr.New(CodeBuildVLESSOutbound, "vless outbound input is invalid")

// VLESSConfig is the minimal typed PM05 surface for one VLESS relay outbound.
// ServiceUUID is the system-internal RelayLink credential; user client
// identity fields are intentionally absent.
type VLESSConfig struct {
	Address     string                   `json:"address"`
	Port        int                      `json:"port"`
	ServiceUUID string                   `json:"service_uuid"`
	Encryption  string                   `json:"encryption"`
	Flow        string                   `json:"flow,omitempty"`
	Transport   transport.Config         `json:"transport"`
	Security    security.SecurityConfig  `json:"security"`
	FinalMask   advanced.FinalMaskConfig `json:"final_mask"`
}

// BuildVLESSOutboundIR validates the supplied combination first, then applies
// the P0 VLESS + RAW + REALITY restriction and maps one typed relay endpoint
// without modifying or aliasing the input.
func BuildVLESSOutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  outbound.Protocol,
		Transport: outbound.VLESS.Transport,
		Security:  outbound.VLESS.Security,
		FinalMask: outbound.VLESS.FinalMask,
	})
	if !report.Valid {
		path := "protocol"
		code := ""
		if len(report.Findings) > 0 {
			path = report.Findings[0].Path
			code = report.Findings[0].Code
		}
		return OutboundIR{}, buildVLESSError(outbound.ID, "outbound combination is invalid", path, code)
	}
	if outbound.Protocol != ir.ProtocolVLESS {
		return OutboundIR{}, buildVLESSError(outbound.ID, "outbound protocol is not vless", "protocol", "outbound.protocol_mismatch")
	}
	if outbound.VLESS.Transport.Kind != transport.KindRaw {
		return OutboundIR{}, buildVLESSError(
			outbound.ID,
			"vless outbound requires raw transport in P0",
			"vless.transport.kind",
			codeVLESSTransportInvalid,
		)
	}
	if outbound.VLESS.Security.Kind != security.KindReality {
		return OutboundIR{}, buildVLESSError(
			outbound.ID,
			"vless outbound requires reality security in P0",
			"vless.security.kind",
			codeVLESSSecurityInvalid,
		)
	}
	if outbound.VLESS.Encryption == "" {
		return OutboundIR{}, buildVLESSError(
			outbound.ID,
			"vless encryption is invalid",
			"vless.encryption",
			codeVLESSEncryptionInvalid,
		)
	}
	if outbound.VLESS.Address == "" || strings.TrimSpace(outbound.VLESS.Address) != outbound.VLESS.Address {
		return OutboundIR{}, buildVLESSError(
			outbound.ID,
			"vless landing address is invalid",
			"vless.address",
			codeVLESSAddressInvalid,
		)
	}
	if outbound.VLESS.Port < 1 || outbound.VLESS.Port > 65535 {
		return OutboundIR{}, buildVLESSError(
			outbound.ID,
			"vless landing port is invalid",
			"vless.port",
			codeVLESSPortInvalid,
		)
	}
	if !isCanonicalVLESSServiceUUID(outbound.VLESS.ServiceUUID) {
		return OutboundIR{}, buildVLESSError(
			outbound.ID,
			"vless service UUID is invalid",
			"vless.service_uuid",
			codeVLESSServiceUUIDInvalid,
		)
	}

	vless := cloneVLESSConfig(outbound.VLESS)
	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		VLESS:                &vless,
	}, nil
}

func isCanonicalVLESSServiceUUID(value string) bool {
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
		if (value[i] < '0' || value[i] > '9') &&
			(value[i] < 'a' || value[i] > 'f') {
			return false
		}
	}
	return true
}

func buildVLESSError(outboundID, message, path, validationCode string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if validationCode != "" {
		pairs = append(pairs, "validation_code", validationCode)
	}
	return derr.New(CodeBuildVLESSOutbound, message).WithOp(buildVLESSOperation).WithContext(pairs...)
}

func cloneVLESSConfig(config VLESSConfig) VLESSConfig {
	config.Transport = cloneVLESSTransport(config.Transport)
	config.Security = cloneVLESSSecurity(config.Security)
	config.FinalMask = cloneVLESSFinalMask(config.FinalMask)
	return config
}

func cloneVLESSTransport(config transport.Config) transport.Config {
	cloned := config
	if config.Raw != nil {
		raw := *config.Raw
		cloned.Raw = &raw
	}
	if config.XHTTP != nil {
		xhttp := transport.CloneXHTTPSettings(*config.XHTTP)
		cloned.XHTTP = &xhttp
	}
	if config.WS != nil {
		ws := *config.WS
		if config.WS.Headers != nil {
			ws.Headers = make(map[string]string, len(config.WS.Headers))
			for key, value := range config.WS.Headers {
				ws.Headers[key] = value
			}
		}
		cloned.WS = &ws
	}
	if config.GRPC != nil {
		grpc := *config.GRPC
		cloned.GRPC = &grpc
	}
	if config.Hysteria != nil {
		hysteria := *config.Hysteria
		cloned.Hysteria = &hysteria
	}
	return cloned
}

func cloneVLESSSecurity(config security.SecurityConfig) security.SecurityConfig {
	cloned := config
	if config.TLS != nil {
		tls := *config.TLS
		cloned.TLS = &tls
	}
	if config.Reality != nil {
		reality := *config.Reality
		if config.Reality.ServerNames != nil {
			reality.ServerNames = make([]string, len(config.Reality.ServerNames))
			copy(reality.ServerNames, config.Reality.ServerNames)
		}
		if config.Reality.ShortIDs != nil {
			reality.ShortIDs = make([]string, len(config.Reality.ShortIDs))
			copy(reality.ShortIDs, config.Reality.ShortIDs)
		}
		cloned.Reality = &reality
	}
	return cloned
}

func cloneVLESSFinalMask(config advanced.FinalMaskConfig) advanced.FinalMaskConfig {
	cloned := config
	if config.TCP != nil {
		cloned.TCP = make([]advanced.TCPMask, len(config.TCP))
		for i := range config.TCP {
			cloned.TCP[i] = config.TCP[i]
			if config.TCP[i].Settings != nil {
				settings := make(json.RawMessage, len(*config.TCP[i].Settings))
				copy(settings, *config.TCP[i].Settings)
				cloned.TCP[i].Settings = &settings
			}
		}
	}
	if config.UDP != nil {
		cloned.UDP = make([]advanced.UDPMask, len(config.UDP))
		for i := range config.UDP {
			cloned.UDP[i] = config.UDP[i]
			if config.UDP[i].Settings != nil {
				settings := make(json.RawMessage, len(*config.UDP[i].Settings))
				copy(settings, *config.UDP[i].Settings)
				cloned.UDP[i].Settings = &settings
			}
		}
	}
	if config.QuicParams != nil {
		params := *config.QuicParams
		if config.QuicParams.UdpHop.PortList.Range != nil {
			params.UdpHop.PortList.Range = make([]advanced.PortRange, len(config.QuicParams.UdpHop.PortList.Range))
			copy(params.UdpHop.PortList.Range, config.QuicParams.UdpHop.PortList.Range)
		}
		cloned.QuicParams = &params
	}
	return cloned
}
