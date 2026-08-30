package advanced

import (
	"math"
	"strings"

	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// CustomSockoptConfig is the typed custom socket-option configuration shape
// mirrored from pinned Xray.
type CustomSockoptConfig struct {
	System  string `json:"system"`
	Network string `json:"network"`
	Level   string `json:"level"`
	Opt     string `json:"opt"`
	Value   string `json:"value"`
	Type    string `json:"type"`
}

// SockoptConfig is the complete typed socket-option configuration surface
// mirrored from pinned Xray.
type SockoptConfig struct {
	Mark                 int32                 `json:"mark"`
	TCPFastOpen          any                   `json:"tcpFastOpen"`
	TProxy               string                `json:"tproxy"`
	AcceptProxyProtocol  bool                  `json:"acceptProxyProtocol"`
	DomainStrategy       string                `json:"domainStrategy"`
	DialerProxy          string                `json:"dialerProxy"`
	TCPKeepAliveInterval int32                 `json:"tcpKeepAliveInterval"`
	TCPKeepAliveIdle     int32                 `json:"tcpKeepAliveIdle"`
	TCPCongestion        string                `json:"tcpCongestion"`
	TCPWindowClamp       int32                 `json:"tcpWindowClamp"`
	TCPMaxSeg            int32                 `json:"tcpMaxSeg"`
	Penetrate            bool                  `json:"penetrate"`
	TCPUserTimeout       int32                 `json:"tcpUserTimeout"`
	V6Only               bool                  `json:"v6only"`
	Interface            string                `json:"interface"`
	TCPMPTCP             bool                  `json:"tcpMptcp"`
	CustomSockopt        []CustomSockoptConfig `json:"customSockopt"`
	AddressPortStrategy  string                `json:"addressPortStrategy"`
	HappyEyeballs        *HappyEyeballsConfig  `json:"happyEyeballs"`
	TrustedXForwardedFor []string              `json:"trustedXForwardedFor"`
}

const (
	// CodeInvalidTCPFastOpenType identifies a tcpFastOpen value with a type
	// Xray does not accept.
	CodeInvalidTCPFastOpenType = "advanced.sockopt.tcp_fast_open_type_invalid"
	// CodeInvalidTCPFastOpenRange identifies a numeric tcpFastOpen value above
	// the int32 upper bound used by Xray.
	CodeInvalidTCPFastOpenRange = "advanced.sockopt.tcp_fast_open_range_invalid"
	// CodeUnsupportedDomainStrategy identifies a domain strategy Xray rejects.
	CodeUnsupportedDomainStrategy = "advanced.sockopt.domain_strategy_unsupported"
	// CodeUnsupportedAddressPortStrategy identifies an address/port strategy
	// Xray rejects.
	CodeUnsupportedAddressPortStrategy = "advanced.sockopt.address_port_strategy_unsupported"
	// CodeHappyEyeballsAsIs identifies the non-blocking Happy Eyeballs/AsIs
	// prerequisite concern.
	CodeHappyEyeballsAsIs = "advanced.sockopt.happy_eyeballs_asis"
)

// ValidateSockopt validates the existing typed socket-option configuration
// against the pinned Xray input rules. It returns findings in a deterministic
// order and does not modify config or render Xray JSON.
func ValidateSockopt(config SockoptConfig) ir.ValidationReport {
	findings := make([]ir.Validation, 0, 5)
	valid := true

	add := func(severity ir.Severity, code, message, path string) {
		if severity == ir.SeverityError {
			valid = false
		}
		findings = append(findings, ir.Validation{
			Severity: severity,
			Code:     code,
			Message:  message,
			Path:     path,
		})
	}

	switch value := config.TCPFastOpen.(type) {
	case nil, bool:
	case float64:
		const maxInt32 = 1<<31 - 1
		if math.IsNaN(value) || math.IsInf(value, 0) || value > float64(maxInt32) {
			add(
				ir.SeverityError,
				CodeInvalidTCPFastOpenRange,
				"tcpFastOpen numeric value must fit in int32",
				"config.tcpFastOpen",
			)
		}
	default:
		add(
			ir.SeverityError,
			CodeInvalidTCPFastOpenType,
			"tcpFastOpen must be a boolean, number, or omitted",
			"config.tcpFastOpen",
		)
	}

	domainStrategy := strings.ToLower(config.DomainStrategy)
	switch domainStrategy {
	case "", "asis", "useip", "useipv4", "useipv6", "useipv4v6", "useipv6v4",
		"forceip", "forceipv4", "forceipv6", "forceipv4v6", "forceipv6v4":
	default:
		add(
			ir.SeverityError,
			CodeUnsupportedDomainStrategy,
			"domainStrategy is not supported by pinned Xray",
			"config.domainStrategy",
		)
	}

	switch strings.ToLower(config.AddressPortStrategy) {
	case "", "none", "srvportonly", "srvaddressonly", "srvportandaddress",
		"txtportonly", "txtaddressonly", "txtportandaddress":
	default:
		add(
			ir.SeverityError,
			CodeUnsupportedAddressPortStrategy,
			"addressPortStrategy is not supported by pinned Xray",
			"config.addressPortStrategy",
		)
	}

	if config.HappyEyeballs != nil && (domainStrategy == "" || domainStrategy == "asis") {
		add(
			ir.SeverityWarning,
			CodeHappyEyeballsAsIs,
			"happyEyeballs is present with an empty or AsIs domainStrategy",
			"config.happyEyeballs",
		)
	}

	return ir.ValidationReport{Valid: valid, Findings: findings}
}

// NormalizeSockopt returns a normalized copy without changing config. The
// nested Happy Eyeballs defaults are applied only when the input is present.
func NormalizeSockopt(config SockoptConfig) SockoptConfig {
	normalized := config
	normalized.CustomSockopt = cloneCustomSockoptConfigs(config.CustomSockopt)
	normalized.TrustedXForwardedFor = cloneStrings(config.TrustedXForwardedFor)

	if config.HappyEyeballs != nil {
		happyEyeballs := NormalizeHappyEyeballs(*config.HappyEyeballs)
		normalized.HappyEyeballs = &happyEyeballs
	}

	return normalized
}

func cloneCustomSockoptConfigs(values []CustomSockoptConfig) []CustomSockoptConfig {
	if values == nil {
		return nil
	}
	clone := make([]CustomSockoptConfig, len(values))
	copy(clone, values)
	return clone
}

func cloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	clone := make([]string, len(values))
	copy(clone, values)
	return clone
}
