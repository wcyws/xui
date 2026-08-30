package transport

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderHysteriaSettings identifies invalid input to
	// RenderHysteriaSettings.
	CodeRenderHysteriaSettings derr.Code = "xray.transport.hysteria_settings_invalid"
	// CodeUnsupportedHysteriaSide identifies a side outside the Hysteria
	// renderer's inbound/outbound surface.
	CodeUnsupportedHysteriaSide = "transport.hysteria_side_unsupported"

	renderHysteriaSettingsOperation = "transport.RenderHysteriaSettings"
)

// ErrRenderHysteriaSettings matches errors returned by
// RenderHysteriaSettings.
var ErrRenderHysteriaSettings = derr.New(CodeRenderHysteriaSettings, "hysteria settings are invalid")

// HysteriaSettingsJSON is the typed Hysteria settings JSON surface.
type HysteriaSettingsJSON struct {
	Version        uint32 `json:"version"`
	UDPIdleTimeout uint32 `json:"udpIdleTimeout"`
}

// RenderHysteriaSettings validates and renders the typed Hysteria settings
// for one inbound or outbound side. The current Hysteria surface has no
// side-specific fields, so both accepted sides produce the same JSON object.
func RenderHysteriaSettings(config Config, side Side) (HysteriaSettingsJSON, error) {
	report := ValidateTransport(KindHysteria, config)
	if !report.Valid {
		finding := report.Findings[0]
		return HysteriaSettingsJSON{}, renderHysteriaSettingsError(side, finding.Path, finding.Code)
	}
	if side != SideInbound && side != SideOutbound {
		return HysteriaSettingsJSON{}, renderHysteriaSettingsError(side, "side", CodeUnsupportedHysteriaSide)
	}

	timeout := config.Hysteria.UDPIdleTimeout
	if timeout == 0 {
		timeout = 60
	}
	return HysteriaSettingsJSON{
		Version:        config.Hysteria.Version,
		UDPIdleTimeout: timeout,
	}, nil
}

func renderHysteriaSettingsError(side Side, path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderHysteriaSettings, "hysteria settings validation failed").
		WithOp(renderHysteriaSettingsOperation).
		WithContext(
			"side", string(side),
			"path", path,
			"validation_code", validationCode,
		)
}
