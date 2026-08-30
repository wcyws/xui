package security

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeRenderRealitySettings identifies invalid input to
	// RenderRealitySettings.
	CodeRenderRealitySettings derr.Code = "xray.security.reality_settings_invalid"
	// CodeUnsupportedRealityKind identifies a supported security kind that is
	// not REALITY.
	CodeUnsupportedRealityKind = "security.reality_kind_unsupported"
	// CodeUnsupportedRealitySide identifies a side outside the REALITY
	// renderer's inbound/outbound surface.
	CodeUnsupportedRealitySide = "security.reality_side_unsupported"

	renderRealitySettingsOperation = "security.RenderRealitySettings"
)

// ErrRenderRealitySettings matches errors returned by RenderRealitySettings.
var ErrRenderRealitySettings = derr.New(CodeRenderRealitySettings, "reality settings are invalid")

// RealitySettingsJSON is the typed REALITY settings JSON surface.
type RealitySettingsJSON struct {
	Target      string   `json:"target,omitempty"`
	ServerNames []string `json:"serverNames,omitempty"`
	PrivateKey  string   `json:"privateKey,omitempty"`
	ShortIDs    []string `json:"shortIds,omitempty"`

	Fingerprint string `json:"fingerprint,omitempty"`
	ServerName  string `json:"serverName,omitempty"`
	PublicKey   string `json:"publicKey,omitempty"`
	ShortID     string `json:"shortId,omitempty"`
	SpiderX     string `json:"spiderX,omitempty"`
}

// RenderRealitySettings validates and renders typed REALITY settings for one
// inbound or outbound side. Security validation intentionally uses the frozen
// VLESS + RAW context before the renderer-specific kind and side checks.
func RenderRealitySettings(config SecurityConfig, side transport.Side) (RealitySettingsJSON, error) {
	report := ValidateSecurity(
		config,
		ir.ProtocolVLESS,
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		side,
	)
	if !report.Valid {
		finding := report.Findings[0]
		return RealitySettingsJSON{}, renderRealitySettingsError(side, finding.Path, finding.Code)
	}
	if config.Kind != KindReality {
		return RealitySettingsJSON{}, renderRealitySettingsError(side, "config.kind", CodeUnsupportedRealityKind)
	}
	if side != transport.SideInbound && side != transport.SideOutbound {
		return RealitySettingsJSON{}, renderRealitySettingsError(side, "side", CodeUnsupportedRealitySide)
	}

	settings := config.Reality
	if side == transport.SideInbound {
		return RealitySettingsJSON{
			Target:      settings.Target,
			ServerNames: cloneStrings(settings.ServerNames),
			PrivateKey:  settings.PrivateKey,
			ShortIDs:    cloneStrings(settings.ShortIDs),
		}, nil
	}
	return RealitySettingsJSON{
		Fingerprint: settings.Fingerprint,
		ServerName:  settings.ServerName,
		PublicKey:   settings.PublicKey,
		ShortID:     settings.ShortID,
		SpiderX:     settings.SpiderX,
	}, nil
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	return append([]string(nil), values...)
}

func renderRealitySettingsError(side transport.Side, path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderRealitySettings, "reality settings validation failed").
		WithOp(renderRealitySettingsOperation).
		WithContext(
			"side", string(side),
			"path", path,
			"validation_code", validationCode,
		)
}
