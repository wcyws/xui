package compiler

import (
	"errors"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/advanced"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/outbound"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func renderXHTTPDownload(parent outbound.VLESSConfig) (map[string]any, error) {
	report := outbound.ValidateXHTTPDownload(parent)
	if !report.Valid {
		f := report.Findings[0]
		return nil, derr.New(CodeCompileOutbounds, f.Message).WithContext("path", f.Path, "validation_code", f.Code)
	}
	d := parent.DownloadSettings
	settings, err := transport.RenderXHTTPSettings(d.Transport, transport.SideOutbound)
	if err != nil {
		return nil, downloadRenderError("transport", err)
	}
	securityName, securityKey, securitySettings, err := renderOutboundSecurity(d.Security, ir.ProtocolVLESS, d.Transport)
	if err != nil {
		return nil, downloadRenderError("security", err)
	}
	fields := settings.Map()
	if d.XMUX != nil {
		x, err := advanced.RenderXMUX(*d.XMUX)
		if err != nil {
			return nil, downloadRenderError("xmux", err)
		}
		fields["xmux"] = x
	}
	result := map[string]any{"address": d.Address, "port": d.Port, "network": "splithttp", "security": securityName, "xhttpSettings": fields}
	if securityKey != "" {
		result[securityKey] = securitySettings
	}
	if d.Sockopt != nil {
		s, err := advanced.RenderSockopt(*d.Sockopt)
		if err != nil {
			return nil, downloadRenderError("sockopt", err)
		}
		result["sockopt"] = s
	}
	if d.FinalMask != nil {
		m, err := advanced.RenderFinalMask(*d.FinalMask)
		if err != nil {
			return nil, downloadRenderError("final_mask", err)
		}
		result["finalmask"] = m
	}
	return result, nil
}

func downloadRenderError(leaf string, cause error) error {
	path := "vless.download_settings." + leaf
	code := ""
	var domain *derr.DomainError
	if errors.As(cause, &domain) {
		for _, pair := range domain.Context {
			if pair.Key == "path" {
				suffix := strings.TrimPrefix(pair.Value, "config.")
				suffix = strings.TrimPrefix(suffix, leaf+".")
				if suffix != leaf && suffix != "config" && suffix != "" {
					path += "." + suffix
				}
			}
			if pair.Key == "validation_code" {
				code = pair.Value
			}
		}
	}
	return derr.New(CodeCompileOutbounds, "download_settings renderer failed").WithContext("path", path, "validation_code", code).WithWrap(cause)
}
