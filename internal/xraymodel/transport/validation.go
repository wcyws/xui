package transport

import "sort"

const (
	// CodeKindMismatch identifies a supplied kind that differs from Config.Kind.
	CodeKindMismatch = "transport.kind_mismatch"
	// CodeUnsupportedKind identifies a kind outside the C14-F01 surface.
	CodeUnsupportedKind = "transport.kind_unsupported"
	// CodeMissingSettings identifies a nil matching settings arm.
	CodeMissingSettings = "transport.settings_missing"
	// CodeMultipleSettings identifies more than one active settings arm.
	CodeMultipleSettings = "transport.settings_multiple"
	// CodeWrongSettingsArm identifies an active non-matching settings arm.
	CodeWrongSettingsArm = "transport.settings_wrong_arm"
	// CodeUnsupportedXHTTPMode identifies an XHTTP mode outside the frozen set.
	CodeUnsupportedXHTTPMode = "transport.xhttp_mode_unsupported"
	// CodeUnsupportedHysteriaVersion identifies a Hysteria version other than 2.
	CodeUnsupportedHysteriaVersion = "transport.hysteria_version_unsupported"
	// CodeInvalidHysteriaUDPIdleTimeout identifies an invalid Hysteria timeout.
	CodeInvalidHysteriaUDPIdleTimeout = "transport.hysteria_udp_idle_timeout_invalid"
)

// Validation is one package-local transport validation finding.
type Validation struct {
	Code string `json:"code"`
	Path string `json:"path"`
}

// ValidationReport is the stable result of ValidateTransport.
type ValidationReport struct {
	Valid    bool         `json:"valid"`
	Findings []Validation `json:"findings"`
}

// ValidateTransport checks only the C14-F01 transport Config surface. It does
// not mutate config, call another package, or render Xray JSON.
func ValidateTransport(kind Kind, config Config) ValidationReport {
	report := ValidationReport{
		Valid:    true,
		Findings: make([]Validation, 0),
	}
	findings := &report.Findings

	matching, supported := matchingSettingsArm(kind, config)
	if !supported {
		*findings = append(*findings, Validation{
			Code: CodeUnsupportedKind,
			Path: "kind",
		})
	}
	if config.Kind != kind {
		*findings = append(*findings, Validation{
			Code: CodeKindMismatch,
			Path: "config.kind",
		})
	}

	activeCount := 0
	for _, arm := range settingsArms(config) {
		if !arm.active {
			continue
		}
		activeCount++
		if !supported || arm.kind != kind {
			*findings = append(*findings, Validation{
				Code: CodeWrongSettingsArm,
				Path: arm.path,
			})
		}
	}
	if supported && !matching.active {
		*findings = append(*findings, Validation{
			Code: CodeMissingSettings,
			Path: matching.path,
		})
	}
	if activeCount > 1 {
		*findings = append(*findings, Validation{
			Code: CodeMultipleSettings,
			Path: "config",
		})
	}

	switch kind {
	case KindRaw:
		if config.Raw != nil {
			validateRawFields(*config.Raw, findings)
		}
	case KindXHTTP:
		if config.XHTTP != nil {
			validateXHTTPFields(*config.XHTTP, findings)
		}
		if config.XHTTP != nil && !isSupportedXHTTPMode(config.XHTTP.Mode) {
			*findings = append(*findings, Validation{
				Code: CodeUnsupportedXHTTPMode,
				Path: "config.xhttp.mode",
			})
		}
	case KindHysteria:
		if config.Hysteria != nil {
			validateHysteriaMasquerade(config.Hysteria.Masquerade, findings)
			if config.Hysteria.Version != 2 {
				*findings = append(*findings, Validation{
					Code: CodeUnsupportedHysteriaVersion,
					Path: "config.hysteria.version",
				})
			}
			if !isSupportedHysteriaUDPIdleTimeout(config.Hysteria.UDPIdleTimeout) {
				*findings = append(*findings, Validation{
					Code: CodeInvalidHysteriaUDPIdleTimeout,
					Path: "config.hysteria.udp_idle_timeout",
				})
			}
		}
	}

	sort.Slice(report.Findings, func(i, j int) bool {
		left, right := report.Findings[i], report.Findings[j]
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		return left.Path < right.Path
	})
	report.Valid = len(report.Findings) == 0
	return report
}

type settingsArm struct {
	kind   Kind
	path   string
	active bool
}

func settingsArms(config Config) []settingsArm {
	return []settingsArm{
		{kind: KindRaw, path: "config.raw", active: config.Raw != nil},
		{kind: KindXHTTP, path: "config.xhttp", active: config.XHTTP != nil},
		{kind: KindWS, path: "config.ws", active: config.WS != nil},
		{kind: KindGRPC, path: "config.grpc", active: config.GRPC != nil},
		{kind: KindHysteria, path: "config.hysteria", active: config.Hysteria != nil},
	}
}

func matchingSettingsArm(kind Kind, config Config) (settingsArm, bool) {
	for _, arm := range settingsArms(config) {
		if arm.kind == kind {
			return arm, true
		}
	}
	return settingsArm{}, false
}

func isSupportedXHTTPMode(mode string) bool {
	switch mode {
	case "", "auto", "packet-up", "stream-up", "stream-one":
		return true
	default:
		return false
	}
}

func isSupportedHysteriaUDPIdleTimeout(timeout uint32) bool {
	return timeout == 0 || timeout >= 2 && timeout <= 600
}
