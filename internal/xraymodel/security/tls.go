package security

import (
	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeRenderTLSSettings identifies invalid input to RenderTLSSettings.
	CodeRenderTLSSettings derr.Code = "xray.security.tls_settings_invalid"
	// CodeUnsupportedTLSKind identifies a supported security kind that is not
	// TLS.
	CodeUnsupportedTLSKind = "security.tls_kind_unsupported"
	// CodeUnsupportedTLSVersion identifies a TLS version that cannot be mapped
	// to the pinned Xray wire value.
	CodeUnsupportedTLSVersion = "security.tls_version_unsupported"
	// CodeUnsupportedTLSAllowInsecure identifies the removed Xray
	// allowInsecure feature.
	CodeUnsupportedTLSAllowInsecure = "security.tls_allow_insecure_unsupported"

	renderTLSSettingsOperation = "security.RenderTLSSettings"
)

// ErrRenderTLSSettings matches errors returned by RenderTLSSettings.
var ErrRenderTLSSettings = derr.New(CodeRenderTLSSettings, "tls settings are invalid")

const (
	// These are the TLS version values accepted by the pinned Xray renderer.
	TLSVersion10 = "1.0"
	TLSVersion11 = "1.1"
	TLSVersion12 = "1.2"
	TLSVersion13 = "1.3"
)

// TLSCertificateJSON is the typed inbound TLS certificate JSON entry.
type TLSCertificateJSON = TLSCertificate

// TLSSettingsJSON is the typed, side-filtered Xray tlsSettings JSON surface.
type TLSSettingsJSON struct {
	ALPN                    []string             `json:"alpn,omitempty"`
	MinVersion              string               `json:"minVersion,omitempty"`
	MaxVersion              string               `json:"maxVersion,omitempty"`
	CipherSuites            string               `json:"cipherSuites,omitempty"`
	EnableSessionResumption bool                 `json:"enableSessionResumption,omitempty"`
	CurvePreferences        []string             `json:"curvePreferences,omitempty"`
	Certificates            []TLSCertificateJSON `json:"certificates,omitempty"`
	RejectUnknownSNI        bool                 `json:"rejectUnknownSni,omitempty"`
	ECHServerKeys           string               `json:"echServerKeys,omitempty"`
	ServerName              string               `json:"serverName,omitempty"`
	Fingerprint             string               `json:"fingerprint,omitempty"`
	DisableSystemRoot       bool                 `json:"disableSystemRoot,omitempty"`
	PinnedPeerCertSHA256    string               `json:"pinnedPeerCertSha256,omitempty"`
	VerifyPeerCertByName    string               `json:"verifyPeerCertByName,omitempty"`
	ECHConfigList           string               `json:"echConfigList,omitempty"`
}

// RenderTLSSettings validates and renders typed TLS settings for one Xray
// configuration side. Security validation intentionally uses the frozen
// VLESS + RAW context before the renderer-specific kind and version checks.
func RenderTLSSettings(config SecurityConfig, side transport.Side) (TLSSettingsJSON, error) {
	report := ValidateSecurity(
		config,
		ir.ProtocolVLESS,
		transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		side,
	)
	if !report.Valid {
		finding := report.Findings[0]
		return TLSSettingsJSON{}, renderTLSSettingsError(side, finding.Path, finding.Code)
	}
	if config.Kind != KindTLS {
		return TLSSettingsJSON{}, renderTLSSettingsError(side, "config.kind", CodeUnsupportedTLSKind)
	}

	settings := config.TLS
	if settings.AllowInsecure {
		return TLSSettingsJSON{}, renderTLSSettingsError(side, "config.tls.allowInsecure", CodeUnsupportedTLSAllowInsecure)
	}
	minVersion, ok := mapTLSVersion(settings.MinVersion)
	if !ok {
		return TLSSettingsJSON{}, renderTLSSettingsError(side, "config.tls.minVersion", CodeUnsupportedTLSVersion)
	}
	maxVersion, ok := mapTLSVersion(settings.MaxVersion)
	if !ok {
		return TLSSettingsJSON{}, renderTLSSettingsError(side, "config.tls.maxVersion", CodeUnsupportedTLSVersion)
	}

	result := TLSSettingsJSON{
		ALPN:                    cloneStrings(settings.ALPN),
		MinVersion:              minVersion,
		MaxVersion:              maxVersion,
		CipherSuites:            settings.CipherSuites,
		EnableSessionResumption: settings.EnableSessionResumption,
		CurvePreferences:        cloneStrings(settings.CurvePreferences),
	}
	if side == transport.SideInbound {
		result.Certificates = cloneTLSCertificates(settings.Certificates)
		result.RejectUnknownSNI = settings.RejectUnknownSNI
		result.ECHServerKeys = settings.ECHServerKeys
	} else {
		result.ServerName = settings.ServerName
		result.Fingerprint = settings.Fingerprint
		result.DisableSystemRoot = settings.DisableSystemRoot
		result.PinnedPeerCertSHA256 = settings.PinnedPeerCertSHA256
		result.VerifyPeerCertByName = settings.VerifyPeerCertByName
		result.ECHConfigList = settings.ECHConfigList
	}
	return result, nil
}

func mapTLSVersion(version string) (string, bool) {
	switch version {
	case "":
		return "", true
	case TLSVersion10, TLSVersion11, TLSVersion12, TLSVersion13:
		return version, true
	default:
		return "", false
	}
}

func cloneTLSCertificates(values []TLSCertificate) []TLSCertificateJSON {
	if values == nil {
		return nil
	}
	return append([]TLSCertificateJSON(nil), values...)
}

func renderTLSSettingsError(side transport.Side, path, validationCode string) *derr.DomainError {
	return derr.New(CodeRenderTLSSettings, "tls settings validation failed").
		WithOp(renderTLSSettingsOperation).
		WithContext(
			"side", string(side),
			"path", path,
			"validation_code", validationCode,
		)
}
