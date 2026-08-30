package transport

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderXHTTPSettings identifies invalid input to
	// RenderXHTTPSettings.
	CodeRenderXHTTPSettings derr.Code = "xray.transport.xhttp_settings_invalid"
	// CodeUnsupportedXHTTPSide identifies a side outside the XHTTP renderer's
	// inbound/outbound surface.
	CodeUnsupportedXHTTPSide = "transport.xhttp_side_unsupported"

	renderXHTTPSettingsOperation = "transport.RenderXHTTPSettings"
)

// ErrRenderXHTTPSettings matches errors returned by RenderXHTTPSettings.
var ErrRenderXHTTPSettings = derr.New(CodeRenderXHTTPSettings, "xhttp settings are invalid")

// Side identifies the Xray configuration side receiving transport settings.
type Side string

const (
	SideInbound  Side = "inbound"
	SideOutbound Side = "outbound"
)

// XHTTPSettingsJSON is the typed XHTTP settings JSON surface.
type XHTTPSettingsJSON struct {
	Mode string `json:"mode"`
}

// RenderXHTTPSettings validates and renders the typed XHTTP settings for one
// inbound or outbound side. The current XHTTP surface has no side-specific
// fields, so both accepted sides produce the same JSON object.
func RenderXHTTPSettings(config Config, side Side) (XHTTPSettingsJSON, error) {
	report := ValidateTransport(KindXHTTP, config)
	if !report.Valid {
		finding := report.Findings[0]
		return XHTTPSettingsJSON{}, renderXHTTPSettingsError(side, finding.Path, finding.Code)
	}
	if side != SideInbound && side != SideOutbound {
		return XHTTPSettingsJSON{}, renderXHTTPSettingsError(side, "side", CodeUnsupportedXHTTPSide)
	}

	mode := config.XHTTP.Mode
	if mode == "" {
		mode = "auto"
	}
	return XHTTPSettingsJSON{Mode: mode}, nil
}

func renderXHTTPSettingsError(side Side, path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderXHTTPSettings, "xhttp settings validation failed").
		WithOp(renderXHTTPSettingsOperation).
		WithContext(
			"side", string(side),
			"path", path,
			"validation_code", validationCode,
		)
}
