package security

import "errors"

// Kind identifies a supported security configuration.
type Kind string

const (
	KindNone    Kind = "none"
	KindTLS     Kind = "tls"
	KindReality Kind = "reality"
)

// ErrUnsupportedKind is returned when a security kind is not supported.
var ErrUnsupportedKind = errors.New("unsupported security kind")

// TLSSettings contains TLS security settings.
type TLSSettings struct{}

// RealitySettings contains the typed REALITY security settings used by both
// Xray configuration sides.
type RealitySettings struct {
	Target      string
	ServerNames []string
	PrivateKey  string
	ShortIDs    []string
	Fingerprint string
	ServerName  string
	PublicKey   string
	ShortID     string
	SpiderX     string
}

// SecurityConfig is a security kind with only its matching settings arm active.
type SecurityConfig struct {
	Kind    Kind
	TLS     *TLSSettings
	Reality *RealitySettings
}

// CreateSecurity creates the in-memory configuration for a supported kind.
func CreateSecurity(kind Kind) (SecurityConfig, error) {
	switch kind {
	case KindNone:
		return SecurityConfig{Kind: kind}, nil
	case KindTLS:
		return SecurityConfig{Kind: kind, TLS: &TLSSettings{}}, nil
	case KindReality:
		return SecurityConfig{Kind: kind, Reality: &RealitySettings{}}, nil
	default:
		return SecurityConfig{}, ErrUnsupportedKind
	}
}
