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

// TLSCertificate contains one inbound TLS certificate entry.
type TLSCertificate struct {
	CertificateFile string `json:"certificateFile,omitempty"`
	KeyFile         string `json:"keyFile,omitempty"`
	Usage           string `json:"usage,omitempty"`
	OCSPStapling    uint64 `json:"ocspStapling,omitempty"`
	OneTimeLoading  bool   `json:"oneTimeLoading,omitempty"`
	BuildChain      bool   `json:"buildChain,omitempty"`
}

// TLSCertificateSettings is an alias for the typed TLS certificate entry.
type TLSCertificateSettings = TLSCertificate

// TLSSettings contains the typed TLS security settings.
type TLSSettings struct {
	ServerName              string
	ALPN                    []string
	MinVersion              string
	MaxVersion              string
	CipherSuites            string
	AllowInsecure           bool
	Fingerprint             string
	RejectUnknownSNI        bool
	DisableSystemRoot       bool
	EnableSessionResumption bool
	CurvePreferences        []string
	PinnedPeerCertSHA256    string
	VerifyPeerCertByName    string
	ECHServerKeys           string
	ECHConfigList           string
	Certificates            []TLSCertificate
}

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
