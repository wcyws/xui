package outbound

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeBuildBlackholeOutbound identifies invalid input to
	// BuildBlackholeOutboundIR.
	CodeBuildBlackholeOutbound derr.Code = "xray.outbound.blackhole_invalid"

	buildBlackholeOperation = "outbound.BuildBlackholeOutboundIR"

	// BlackholeResponseNone drops traffic without a response body.
	BlackholeResponseNone BlackholeResponseType = "none"
	// BlackholeResponseHTTP returns an HTTP response before dropping traffic.
	BlackholeResponseHTTP BlackholeResponseType = "http"
)

// ErrBuildBlackholeOutboundIR matches errors returned by
// BuildBlackholeOutboundIR.
var ErrBuildBlackholeOutboundIR = derr.New(CodeBuildBlackholeOutbound, "blackhole outbound input is invalid")

// BlackholeResponseType is the explicit response discriminator supported by
// the pinned Xray Blackhole surface.
type BlackholeResponseType string

// BlackholeResponse is the typed response arm of BlackholeConfig.
type BlackholeResponse struct {
	Type BlackholeResponseType `json:"type"`
}

// BlackholeConfig is the PM05-owned typed Blackhole configuration surface.
// Its response must be explicit; an empty response is not a fallback.
type BlackholeConfig struct {
	Response BlackholeResponse `json:"response"`
}

// BuildBlackholeOutboundIR validates the frozen Blackhole combination, then
// maps neutral outbound identity fields and the explicit typed response
// without mutating the input.
func BuildBlackholeOutboundIR(outbound ResolvedOutbound) (OutboundIR, error) {
	report := ValidateOutboundCombination(Config{
		Protocol:  ir.ProtocolBlackhole,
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
		return OutboundIR{}, buildBlackholeError(outbound.ID, "outbound combination is invalid", path, "validation_code", code)
	}
	if outbound.Protocol != ir.ProtocolBlackhole {
		return OutboundIR{}, buildBlackholeError(outbound.ID, "outbound protocol is not blackhole", "protocol", "", "")
	}
	if !isSupportedBlackholeResponse(outbound.Blackhole.Response.Type) {
		return OutboundIR{}, buildBlackholeError(
			outbound.ID,
			"blackhole response type is invalid",
			"blackhole.response.type",
			"response_type",
			string(outbound.Blackhole.Response.Type),
		)
	}

	blackhole := outbound.Blackhole
	return OutboundIR{
		ID:                   outbound.ID,
		Tag:                  outbound.Tag,
		Protocol:             outbound.Protocol,
		SendThrough:          outbound.SendThrough,
		DependencyOutboundID: outbound.DependencyOutboundID,
		Sockopt:              cloneOutboundSockopt(outbound.Sockopt),
		XMUX:                 outbound.XMUX,
		Mux:                  outbound.Mux,
		Blackhole:            &blackhole,
	}, nil
}

func isSupportedBlackholeResponse(response BlackholeResponseType) bool {
	switch response {
	case BlackholeResponseNone, BlackholeResponseHTTP:
		return true
	default:
		return false
	}
}

func buildBlackholeError(outboundID, message, path, contextKey, contextValue string) *derr.DomainError {
	pairs := []string{"outbound_id", outboundID, "path", path}
	if contextKey != "" && contextValue != "" {
		pairs = append(pairs, contextKey, contextValue)
	}
	return derr.New(CodeBuildBlackholeOutbound, message).WithOp(buildBlackholeOperation).WithContext(pairs...)
}
