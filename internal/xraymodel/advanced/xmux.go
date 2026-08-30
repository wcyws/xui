package advanced

import (
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// CodeXMUXConcurrencyConflict identifies the mutually exclusive XMUX limits.
const CodeXMUXConcurrencyConflict = "advanced.xmux.concurrency_conflict"

// XMUXConfig is the typed six-field XMUX configuration surface from pinned
// Xray. The range fields stay strings so their original representation is
// retained for the downstream renderer.
type XMUXConfig struct {
	MaxConcurrency   string `json:"maxConcurrency"`
	MaxConnections   string `json:"maxConnections"`
	CMaxReuseTimes   string `json:"cMaxReuseTimes"`
	HMaxRequestTimes string `json:"hMaxRequestTimes"`
	HMaxReusableSecs string `json:"hMaxReusableSecs"`
	HKeepAlivePeriod int64  `json:"hKeepAlivePeriod"`
}

// ValidateXMUX validates the only XMUX combination constraint. It preserves
// all range strings and does not modify config.
func ValidateXMUX(config XMUXConfig) ir.ValidationReport {
	findings := make([]ir.Validation, 0, 1)
	if xmuxRangeUpperBound(config.MaxConcurrency) > 0 && xmuxRangeUpperBound(config.MaxConnections) > 0 {
		findings = append(findings, ir.Validation{
			Severity: ir.SeverityError,
			Code:     CodeXMUXConcurrencyConflict,
			Message:  "maxConnections cannot be specified together with maxConcurrency",
			Path:     "config.xmux",
		})
	}

	return ir.ValidationReport{
		Valid:    len(findings) == 0,
		Findings: findings,
	}
}

// xmuxRangeUpperBound follows Xray's Int32Range parsing for the endpoint
// needed by the XMUX mutual-exclusion rule. Invalid range text contributes no
// positive upper bound; range validity itself is outside this validator.
func xmuxRangeUpperBound(value string) int64 {
	if parsed, err := strconv.ParseInt(value, 10, 64); err == nil {
		return parsed
	}
	if value == "" {
		return 0
	}

	var pair []string
	if strings.HasPrefix(value, "-") {
		parts := strings.SplitN(value, "-", 3)
		if len(parts) < 3 {
			return 0
		}
		pair = []string{parts[0] + "-" + parts[1], parts[2]}
	} else {
		pair = strings.SplitN(value, "-", 2)
	}
	if len(pair) != 2 {
		return 0
	}

	left, leftErr := strconv.ParseInt(pair[0], 10, 64)
	right, rightErr := strconv.ParseInt(pair[1], 10, 64)
	if leftErr != nil || rightErr != nil {
		return 0
	}
	if left > right {
		return left
	}
	return right
}
