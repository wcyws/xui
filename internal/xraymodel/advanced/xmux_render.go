package advanced

import derr "github.com/wcyws/xui/internal/contracts/errors"

const (
	// CodeRenderXMUX identifies invalid input to RenderXMUX.
	CodeRenderXMUX derr.Code = "xray.advanced.xmux_invalid"

	renderXMUXOperation = "advanced.RenderXMUX"
)

// ErrRenderXMUX matches errors returned by RenderXMUX.
var ErrRenderXMUX = derr.New(CodeRenderXMUX, "xmux configuration is invalid")

// XMUXJSON is the typed XMUX JSON surface emitted for pinned Xray.
type XMUXJSON struct {
	MaxConcurrency   string `json:"maxConcurrency"`
	MaxConnections   string `json:"maxConnections"`
	CMaxReuseTimes   string `json:"cMaxReuseTimes"`
	HMaxRequestTimes string `json:"hMaxRequestTimes"`
	HMaxReusableSecs string `json:"hMaxReusableSecs"`
	HKeepAlivePeriod int64  `json:"hKeepAlivePeriod"`
}

// RenderXMUX validates and renders the typed six-field XMUX configuration.
// Range strings are copied as-is without changing the source configuration.
func RenderXMUX(config XMUXConfig) (XMUXJSON, error) {
	report := ValidateXMUX(config)
	if !report.Valid {
		finding := report.Findings[0]
		return XMUXJSON{}, renderXMUXError(finding.Path, finding.Code)
	}

	return XMUXJSON{
		MaxConcurrency:   config.MaxConcurrency,
		MaxConnections:   config.MaxConnections,
		CMaxReuseTimes:   config.CMaxReuseTimes,
		HMaxRequestTimes: config.HMaxRequestTimes,
		HMaxReusableSecs: config.HMaxReusableSecs,
		HKeepAlivePeriod: config.HKeepAlivePeriod,
	}, nil
}

func renderXMUXError(path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderXMUX, "xmux validation failed").
		WithOp(renderXMUXOperation).
		WithContext(
			"path", path,
			"validation_code", validationCode,
		)
}
