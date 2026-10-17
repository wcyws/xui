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
type RawSettingsJSON struct {
	AcceptProxyProtocol *bool          `json:"acceptProxyProtocol,omitempty"`
	Header              *RawHeaderJSON `json:"header,omitempty"`
}

type RawHeaderJSON struct {
	Type     *string          `json:"type,omitempty"`
	Request  *RawRequestJSON  `json:"request,omitempty"`
	Response *RawResponseJSON `json:"response,omitempty"`
}

type RawRequestJSON struct {
	Version *string              `json:"version,omitempty"`
	Method  *string              `json:"method,omitempty"`
	Path    *[]string            `json:"path,omitempty"`
	Headers *map[string][]string `json:"headers,omitempty"`
}

type RawResponseJSON struct {
	Version *string              `json:"version,omitempty"`
	Status  *string              `json:"status,omitempty"`
	Reason  *string              `json:"reason,omitempty"`
	Headers *map[string][]string `json:"headers,omitempty"`
}

// RenderRawSettings validates and renders the typed RAW settings.
func RenderRawSettings(config Config) (RawSettingsJSON, error) {
	report := ValidateTransport(KindRaw, config)
	if !report.Valid {
		finding := report.Findings[0]
		return RawSettingsJSON{}, renderRawSettingsError(finding.Path, finding.Code)
	}
	raw := CloneRawSettings(*config.Raw)
	out := RawSettingsJSON{AcceptProxyProtocol: raw.AcceptProxyProtocol}
	if h := raw.Header; h != nil {
		out.Header = &RawHeaderJSON{Type: h.Type}
		if r := h.Request; r != nil {
			out.Header.Request = &RawRequestJSON{Version: r.Version, Method: r.Method, Path: r.Path, Headers: r.Headers}
		}
		if r := h.Response; r != nil {
			out.Header.Response = &RawResponseJSON{Version: r.Version, Status: r.Status, Reason: r.Reason, Headers: r.Headers}
		}
	}
	return out, nil
}

func renderRawSettingsError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderRawSettings, "raw settings validation failed").
		WithOp(renderRawSettingsOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
