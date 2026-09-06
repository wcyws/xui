package outbound

import (
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildHTTPOutbound identifies invalid input to BuildHTTPOutboundIR.
	CodeBuildHTTPOutbound derr.Code = "xray.outbound.http_invalid"

	buildHTTPOperation = "outbound.BuildHTTPOutboundIR"

	codeHTTPAddressInvalid        = "outbound.http_address_invalid"
	codeHTTPPortInvalid           = "outbound.http_port_invalid"
	codeHTTPAuthenticationInvalid = "outbound.http_authentication_invalid"
)

// ErrBuildHTTPOutboundIR matches errors returned by BuildHTTPOutboundIR.
var ErrBuildHTTPOutboundIR = derr.New(CodeBuildHTTPOutbound, "http outbound input is invalid")

// HTTPConfig is the PM05-owned neutral surface for one HTTP client server.
// It intentionally excludes Xray headers and runtime behavior.
type HTTPConfig struct {
	Address   string `json:"address"`
	Port      int    `json:"port"`
	Username  string `json:"username,omitempty"`
	Password  string `json:"password,omitempty"`
	UserLevel uint32 `json:"user_level"`
}

// BuildHTTPOutboundIR validates the outbound combination first, then maps one
// typed HTTP server endpoint without modifying the input.
func BuildHTTPOutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  outbound.Protocol,
		Transport: transport.Config{},
		Security:  security.SecurityConfig{Kind: security.KindNone},
		FinalMask: advanced.FinalMaskConfig{},
	})
	if !report.Valid {
		path := "protocol"
		code := ""
		if len(report.Findings) > 0 {
			path = report.Findings[0].Path
			code = report.Findings[0].Code
		}
		return OutboundIR{}, buildHTTPError(outbound.ID, "outbound combination is invalid", path, code)
	}
	if outbound.Protocol != ir.ProtocolHTTP {
		return OutboundIR{}, buildHTTPError(outbound.ID, "outbound protocol is not http", "protocol", "outbound.protocol_mismatch")
	}
	if outbound.HTTP.Address == "" || strings.TrimSpace(outbound.HTTP.Address) != outbound.HTTP.Address {
		return OutboundIR{}, buildHTTPError(
			outbound.ID,
			"http server address is invalid",
			"http.address",
			codeHTTPAddressInvalid,
		)
	}
	if outbound.HTTP.Port < 1 || outbound.HTTP.Port > 65535 {
		return OutboundIR{}, buildHTTPError(
			outbound.ID,
			"http server port is invalid",
			"http.port",
			codeHTTPPortInvalid,
		)
	}
	if (outbound.HTTP.Username == "") != (outbound.HTTP.Password == "") {
		return OutboundIR{}, buildHTTPError(
			outbound.ID,
			"http authentication must include username and password together",
			"http.authentication",
			codeHTTPAuthenticationInvalid,
		)
	}

	http := outbound.HTTP
	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		HTTP:                 &http,
	}, nil
}

func buildHTTPError(outboundID, message, path, validationCode string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if validationCode != "" {
		pairs = append(pairs, "validation_code", validationCode)
	}
	return derr.New(CodeBuildHTTPOutbound, message).WithOp(buildHTTPOperation).WithContext(pairs...)
}
