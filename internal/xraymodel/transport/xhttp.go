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
	Host                 *string            `json:"host,omitempty"`
	Path                 *string            `json:"path,omitempty"`
	Mode                 string             `json:"mode"`
	Headers              *map[string]string `json:"headers,omitempty"`
	XPaddingBytes        *XHTTPRange        `json:"xPaddingBytes,omitempty"`
	XPaddingObfsMode     *bool              `json:"xPaddingObfsMode,omitempty"`
	XPaddingKey          *string            `json:"xPaddingKey,omitempty"`
	XPaddingHeader       *string            `json:"xPaddingHeader,omitempty"`
	XPaddingPlacement    *string            `json:"xPaddingPlacement,omitempty"`
	XPaddingMethod       *string            `json:"xPaddingMethod,omitempty"`
	SessionIDPlacement   *string            `json:"sessionIDPlacement,omitempty"`
	SessionIDKey         *string            `json:"sessionIDKey,omitempty"`
	SessionIDTable       *string            `json:"sessionIDTable,omitempty"`
	SessionIDLength      *XHTTPRange        `json:"sessionIDLength,omitempty"`
	SeqPlacement         *string            `json:"seqPlacement,omitempty"`
	SeqKey               *string            `json:"seqKey,omitempty"`
	UplinkDataPlacement  *string            `json:"uplinkDataPlacement,omitempty"`
	UplinkDataKey        *string            `json:"uplinkDataKey,omitempty"`
	UplinkHTTPMethod     *string            `json:"uplinkHTTPMethod,omitempty"`
	UplinkChunkSize      *XHTTPRange        `json:"uplinkChunkSize,omitempty"`
	NoGRPCHeader         *bool              `json:"noGRPCHeader,omitempty"`
	NoSSEHeader          *bool              `json:"noSSEHeader,omitempty"`
	ScMaxEachPostBytes   *XHTTPRange        `json:"scMaxEachPostBytes,omitempty"`
	ScMinPostsIntervalMs *XHTTPRange        `json:"scMinPostsIntervalMs,omitempty"`
	ScMaxBufferedPosts   *int64             `json:"scMaxBufferedPosts,omitempty"`
	ScStreamUpServerSecs *XHTTPRange        `json:"scStreamUpServerSecs,omitempty"`
	ServerMaxHeaderBytes *int32             `json:"serverMaxHeaderBytes,omitempty"`
}

// RenderXHTTPSettings validates and renders the typed XHTTP settings for one
// inbound or outbound side. Both accepted sides preserve every
// authored field; client tuning in inbound JSON does not imply server consumption.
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
	settings := CloneXHTTPSettings(*config.XHTTP)
	return XHTTPSettingsJSON{
		Host:                 settings.Host,
		Path:                 settings.Path,
		Mode:                 mode,
		Headers:              settings.Headers,
		XPaddingBytes:        settings.XPaddingBytes,
		XPaddingObfsMode:     settings.XPaddingObfsMode,
		XPaddingKey:          settings.XPaddingKey,
		XPaddingHeader:       settings.XPaddingHeader,
		XPaddingPlacement:    settings.XPaddingPlacement,
		XPaddingMethod:       settings.XPaddingMethod,
		SessionIDPlacement:   settings.SessionIDPlacement,
		SessionIDKey:         settings.SessionIDKey,
		SessionIDTable:       settings.SessionIDTable,
		SessionIDLength:      settings.SessionIDLength,
		SeqPlacement:         settings.SeqPlacement,
		SeqKey:               settings.SeqKey,
		UplinkDataPlacement:  settings.UplinkDataPlacement,
		UplinkDataKey:        settings.UplinkDataKey,
		UplinkHTTPMethod:     settings.UplinkHTTPMethod,
		UplinkChunkSize:      settings.UplinkChunkSize,
		NoGRPCHeader:         settings.NoGRPCHeader,
		NoSSEHeader:          settings.NoSSEHeader,
		ScMaxEachPostBytes:   settings.ScMaxEachPostBytes,
		ScMinPostsIntervalMs: settings.ScMinPostsIntervalMs,
		ScMaxBufferedPosts:   settings.ScMaxBufferedPosts,
		ScStreamUpServerSecs: settings.ScStreamUpServerSecs,
		ServerMaxHeaderBytes: settings.ServerMaxHeaderBytes,
	}, nil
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
