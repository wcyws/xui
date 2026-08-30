package transport

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderRawSettings identifies invalid input to RenderRawSettings.
	CodeRenderRawSettings derr.Code = "xray.transport.raw_settings_invalid"

	renderRawSettingsOperation = "transport.RenderRawSettings"
)

// ErrRenderRawSettings matches errors returned by RenderRawSettings.
var ErrRenderRawSettings = derr.New(CodeRenderRawSettings, "raw settings are invalid")

// RawSettingsJSON is the typed RAW settings JSON surface.
type RawSettingsJSON struct{}

// RenderRawSettings validates and renders the typed RAW settings.
func RenderRawSettings(config Config) (RawSettingsJSON, error) {
	report := ValidateTransport(KindRaw, config)
	if !report.Valid {
		finding := report.Findings[0]
		return RawSettingsJSON{}, renderRawSettingsError(finding.Path, finding.Code)
	}
	return RawSettingsJSON{}, nil
}

func renderRawSettingsError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderRawSettings, "raw settings validation failed").
		WithOp(renderRawSettingsOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
