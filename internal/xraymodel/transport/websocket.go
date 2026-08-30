package transport

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderWebSocketSettings identifies invalid input to
	// RenderWebSocketSettings.
	CodeRenderWebSocketSettings derr.Code = "xray.transport.websocket_settings_invalid"

	renderWebSocketSettingsOperation = "transport.RenderWebSocketSettings"
)

// ErrRenderWebSocketSettings matches errors returned by
// RenderWebSocketSettings.
var ErrRenderWebSocketSettings = derr.New(CodeRenderWebSocketSettings, "websocket settings are invalid")

// WebSocketSettingsJSON is the typed WebSocket settings JSON surface.
type WebSocketSettingsJSON struct {
	Host                string            `json:"host"`
	Path                string            `json:"path"`
	Headers             map[string]string `json:"headers"`
	AcceptProxyProtocol bool              `json:"acceptProxyProtocol"`
	HeartbeatPeriod     uint32            `json:"heartbeatPeriod"`
}

// RenderWebSocketSettings validates and renders the typed WebSocket settings.
func RenderWebSocketSettings(config Config) (WebSocketSettingsJSON, error) {
	report := ValidateTransport(KindWS, config)
	if !report.Valid {
		finding := report.Findings[0]
		return WebSocketSettingsJSON{}, renderWebSocketSettingsError(finding.Path, finding.Code)
	}

	return WebSocketSettingsJSON{
		Host:                config.WS.Host,
		Path:                config.WS.Path,
		Headers:             config.WS.Headers,
		AcceptProxyProtocol: config.WS.AcceptProxyProtocol,
		HeartbeatPeriod:     config.WS.HeartbeatPeriod,
	}, nil
}

func renderWebSocketSettingsError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderWebSocketSettings, "websocket settings validation failed").
		WithOp(renderWebSocketSettingsOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
