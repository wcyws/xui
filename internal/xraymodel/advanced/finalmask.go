// Package advanced contains typed Xray advanced-stream configuration seams.
package advanced

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	// CodeUnsupportedTCPMask identifies a TCP mask type outside Xray's pinned
	// loader set.
	CodeUnsupportedTCPMask = "advanced.finalmask.tcp_mask_unsupported"
	// CodeUnsupportedUDPMask identifies a UDP mask type outside Xray's pinned
	// loader set.
	CodeUnsupportedUDPMask = "advanced.finalmask.udp_mask_unsupported"
	// CodeUnsupportedCongestion identifies a QUIC congestion value outside the
	// pinned set.
	CodeUnsupportedCongestion = "advanced.finalmask.congestion_unsupported"
	// CodeUnsupportedBbrProfile identifies a BBR profile outside the pinned
	// set.
	CodeUnsupportedBbrProfile = "advanced.finalmask.bbr_profile_unsupported"
	// CodeInvalidBrutalUp identifies an unparsable brutal up bandwidth.
	CodeInvalidBrutalUp = "advanced.finalmask.brutal_up_invalid"
	// CodeInvalidBrutalDown identifies an unparsable brutal down bandwidth.
	CodeInvalidBrutalDown = "advanced.finalmask.brutal_down_invalid"
	// CodeBrutalUpTooSmall identifies a brutal up bandwidth below Xray's limit.
	CodeBrutalUpTooSmall = "advanced.finalmask.brutal_up_too_small"
	// CodeBrutalDownTooSmall identifies a brutal down bandwidth below Xray's
	// limit.
	CodeBrutalDownTooSmall = "advanced.finalmask.brutal_down_too_small"
	// CodeForceBrutalRequiresUp identifies force-brutal without an up
	// bandwidth.
	CodeForceBrutalRequiresUp = "advanced.finalmask.force_brutal_up_required"
	// CodeInvalidUDPHopInterval identifies an endpoint below the pinned
	// minimum interval.
	CodeInvalidUDPHopInterval = "advanced.finalmask.udp_hop_interval_invalid"
	// CodeInvalidInitStreamReceiveWindow identifies an undersized initial
	// stream receive window.
	CodeInvalidInitStreamReceiveWindow = "advanced.finalmask.init_stream_receive_window_invalid"
	// CodeInvalidMaxStreamReceiveWindow identifies an undersized maximum stream
	// receive window.
	CodeInvalidMaxStreamReceiveWindow = "advanced.finalmask.max_stream_receive_window_invalid"
	// CodeInvalidInitConnectionReceiveWindow identifies an undersized initial
	// connection receive window.
	CodeInvalidInitConnectionReceiveWindow = "advanced.finalmask.init_connection_receive_window_invalid"
	// CodeInvalidMaxConnectionReceiveWindow identifies an undersized maximum
	// connection receive window.
	CodeInvalidMaxConnectionReceiveWindow = "advanced.finalmask.max_connection_receive_window_invalid"
	// CodeInvalidMaxIdleTimeout identifies a max idle timeout outside the
	// pinned range.
	CodeInvalidMaxIdleTimeout = "advanced.finalmask.max_idle_timeout_invalid"
	// CodeInvalidKeepAlivePeriod identifies a keepalive period outside the
	// pinned range.
	CodeInvalidKeepAlivePeriod = "advanced.finalmask.keep_alive_period_invalid"
	// CodeInvalidMaxIncomingStreams identifies too few incoming streams.
	CodeInvalidMaxIncomingStreams = "advanced.finalmask.max_incoming_streams_invalid"
)

const (
	minimumBrutalBandwidth = uint64(65536)
	minimumUDPHopInterval  = int32(5)
	minimumReceiveWindow   = uint64(16384)
)

// Mask is the typed mask identity shared by the TCP and UDP mask lists. Its
// settings payload matches pinned Xray's optional Mask.Settings field; this
// function carries it without inspecting or rendering it.
type Mask struct {
	Type     string           `json:"type"`
	Settings *json.RawMessage `json:"settings"`
}

// TCPMask and UDPMask are nominal typed mask-list entries with the common Xray
// mask shape.
type TCPMask Mask
type UDPMask Mask

// Int32Range is the endpoint shape used by Xray's interval fields.
type Int32Range struct {
	From int32 `json:"from"`
	To   int32 `json:"to"`
}

// PortRange is one UDP-hop port interval. Port validation is outside this
// function's frozen scope, but the field remains typed for the QUIC seam.
type PortRange struct {
	From uint32 `json:"from"`
	To   uint32 `json:"to"`
}

// PortList is the typed UDP-hop port list shape used by the QUIC seam.
type PortList struct {
	Range []PortRange `json:"range"`
}

// UdpHop is the typed UDP-hop portion of QUIC parameters.
type UdpHop struct {
	PortList PortList   `json:"ports"`
	Interval Int32Range `json:"interval"`
}

// Bandwidth is an Xray bandwidth value such as "10mbps".
type Bandwidth string

// QuicParamsConfig is the complete typed QUIC parameter surface mirrored from
// the pinned Xray configuration type. Validation only applies the frozen
// congestion, profile, bandwidth, interval, window, timeout, and stream
// limits.
type QuicParamsConfig struct {
	Congestion                  string    `json:"congestion"`
	Debug                       bool      `json:"debug"`
	BbrProfile                  string    `json:"bbrProfile"`
	BrutalUp                    Bandwidth `json:"brutalUp"`
	BrutalDown                  Bandwidth `json:"brutalDown"`
	UdpHop                      UdpHop    `json:"udpHop"`
	InitStreamReceiveWindow     uint64    `json:"initStreamReceiveWindow"`
	MaxStreamReceiveWindow      uint64    `json:"maxStreamReceiveWindow"`
	InitConnectionReceiveWindow uint64    `json:"initConnectionReceiveWindow"`
	MaxConnectionReceiveWindow  uint64    `json:"maxConnectionReceiveWindow"`
	MaxIdleTimeout              int64     `json:"maxIdleTimeout"`
	KeepAlivePeriod             int64     `json:"keepAlivePeriod"`
	DisablePathMTUDiscovery     bool      `json:"disablePathMTUDiscovery"`
	MaxIncomingStreams          int64     `json:"maxIncomingStreams"`
}

// FinalMaskConfig is the sole typed FinalMask seam owned by this package.
type FinalMaskConfig struct {
	TCP        []TCPMask         `json:"tcp"`
	UDP        []UDPMask         `json:"udp"`
	QuicParams *QuicParamsConfig `json:"quicParams"`
}

// ValidateFinalMask validates the Xray final-mask type sets and QUIC limits.
// The selected transport does not narrow the mask sets: pinned Xray accepts
// these TCP/UDP mask lists independently of the transport kind. This function
// only reads both inputs and returns findings in deterministic order.
func ValidateFinalMask(config FinalMaskConfig, transportConfig transport.Config) ir.ValidationReport {
	_ = transportConfig

	findings := make([]ir.Validation, 0)
	for i, mask := range config.TCP {
		if !isSupportedTCPMask(mask.Type) {
			appendFinding(
				&findings,
				CodeUnsupportedTCPMask,
				"TCP mask type is not supported",
				"config.tcp["+strconv.Itoa(i)+"].type",
			)
		}
	}
	for i, mask := range config.UDP {
		if !isSupportedUDPMask(mask.Type) {
			appendFinding(
				&findings,
				CodeUnsupportedUDPMask,
				"UDP mask type is not supported",
				"config.udp["+strconv.Itoa(i)+"].type",
			)
		}
	}
	if config.QuicParams != nil {
		validateQuicParams(*config.QuicParams, &findings)
	}

	sortFindings(findings)
	return ir.ValidationReport{
		Valid:    len(findings) == 0,
		Findings: findings,
	}
}

func validateQuicParams(params QuicParamsConfig, findings *[]ir.Validation) {
	congestion := strings.ToLower(params.Congestion)
	switch congestion {
	case "", "reno", "bbr", "brutal":
	case "force-brutal":
		up, valid := parseBandwidth(params.BrutalUp)
		if valid && up == 0 {
			appendFinding(
				findings,
				CodeForceBrutalRequiresUp,
				"force-brutal requires a non-zero brutal up bandwidth",
				"config.quicParams.congestion",
			)
		}
	default:
		appendFinding(
			findings,
			CodeUnsupportedCongestion,
			"QUIC congestion value is not supported",
			"config.quicParams.congestion",
		)
	}

	switch strings.ToLower(params.BbrProfile) {
	case "", "conservative", "standard", "aggressive":
	default:
		appendFinding(
			findings,
			CodeUnsupportedBbrProfile,
			"QUIC BBR profile is not supported",
			"config.quicParams.bbrProfile",
		)
	}

	up, upValid := parseBandwidth(params.BrutalUp)
	if !upValid {
		appendFinding(
			findings,
			CodeInvalidBrutalUp,
			"brutal up bandwidth is invalid",
			"config.quicParams.brutalUp",
		)
	} else if up > 0 && up < minimumBrutalBandwidth {
		appendFinding(
			findings,
			CodeBrutalUpTooSmall,
			"brutal up bandwidth must be at least 65536 bytes per second",
			"config.quicParams.brutalUp",
		)
	}

	down, downValid := parseBandwidth(params.BrutalDown)
	if !downValid {
		appendFinding(
			findings,
			CodeInvalidBrutalDown,
			"brutal down bandwidth is invalid",
			"config.quicParams.brutalDown",
		)
	} else if down > 0 && down < minimumBrutalBandwidth {
		appendFinding(
			findings,
			CodeBrutalDownTooSmall,
			"brutal down bandwidth must be at least 65536 bytes per second",
			"config.quicParams.brutalDown",
		)
	}

	if from := params.UdpHop.Interval.From; from != 0 && from < minimumUDPHopInterval {
		appendFinding(
			findings,
			CodeInvalidUDPHopInterval,
			"UDP-hop interval must be at least 5 when non-zero",
			"config.quicParams.udpHop.interval.from",
		)
	}
	if to := params.UdpHop.Interval.To; to != 0 && to < minimumUDPHopInterval {
		appendFinding(
			findings,
			CodeInvalidUDPHopInterval,
			"UDP-hop interval must be at least 5 when non-zero",
			"config.quicParams.udpHop.interval.to",
		)
	}

	validateReceiveWindow(
		findings,
		params.InitStreamReceiveWindow,
		CodeInvalidInitStreamReceiveWindow,
		"config.quicParams.initStreamReceiveWindow",
		"initial stream receive window",
	)
	validateReceiveWindow(
		findings,
		params.MaxStreamReceiveWindow,
		CodeInvalidMaxStreamReceiveWindow,
		"config.quicParams.maxStreamReceiveWindow",
		"maximum stream receive window",
	)
	validateReceiveWindow(
		findings,
		params.InitConnectionReceiveWindow,
		CodeInvalidInitConnectionReceiveWindow,
		"config.quicParams.initConnectionReceiveWindow",
		"initial connection receive window",
	)
	validateReceiveWindow(
		findings,
		params.MaxConnectionReceiveWindow,
		CodeInvalidMaxConnectionReceiveWindow,
		"config.quicParams.maxConnectionReceiveWindow",
		"maximum connection receive window",
	)

	if timeout := params.MaxIdleTimeout; timeout != 0 && (timeout < 4 || timeout > 120) {
		appendFinding(
			findings,
			CodeInvalidMaxIdleTimeout,
			"max idle timeout must be between 4 and 120 when non-zero",
			"config.quicParams.maxIdleTimeout",
		)
	}
	if keepAlive := params.KeepAlivePeriod; keepAlive != 0 && (keepAlive < 2 || keepAlive > 60) {
		appendFinding(
			findings,
			CodeInvalidKeepAlivePeriod,
			"keepalive period must be between 2 and 60 when non-zero",
			"config.quicParams.keepAlivePeriod",
		)
	}
	if streams := params.MaxIncomingStreams; streams != 0 && streams < 8 {
		appendFinding(
			findings,
			CodeInvalidMaxIncomingStreams,
			"max incoming streams must be at least 8 when non-zero",
			"config.quicParams.maxIncomingStreams",
		)
	}
}

func validateReceiveWindow(findings *[]ir.Validation, value uint64, code, path, name string) {
	if value > 0 && value < minimumReceiveWindow {
		appendFinding(
			findings,
			code,
			name+" must be at least 16384 when non-zero",
			path,
		)
	}
}

func parseBandwidth(value Bandwidth) (uint64, bool) {
	s := strings.TrimSpace(strings.ToLower(string(value)))
	if s == "" {
		return 0, true
	}

	idx := len(s)
	for i, character := range s {
		if (character < '0' || character > '9') && character != '.' {
			idx = i
			break
		}
	}

	number, err := strconv.ParseFloat(s[:idx], 64)
	if err != nil {
		return 0, false
	}
	unit := strings.TrimSpace(s[idx:])
	var multiplier uint64
	switch unit {
	case "", "b", "bps":
		multiplier = 1
	case "k", "kb", "kbps":
		multiplier = 1024
	case "m", "mb", "mbps":
		multiplier = 1024 * 1024
	case "g", "gb", "gbps":
		multiplier = 1024 * 1024 * 1024
	case "t", "tb", "tbps":
		multiplier = 1024 * 1024 * 1024 * 1024
	default:
		return 0, false
	}

	return uint64(number*float64(multiplier)) / 8, true
}

func isSupportedTCPMask(maskType string) bool {
	switch maskType {
	case "header-custom", "fragment", "sudoku", "xmc":
		return true
	default:
		return false
	}
}

func isSupportedUDPMask(maskType string) bool {
	switch maskType {
	case "header-custom", "mkcp-legacy", "noise", "salamander", "sudoku", "xdns", "xicmp", "realm":
		return true
	default:
		return false
	}
}

func appendFinding(findings *[]ir.Validation, code, message, path string) {
	*findings = append(*findings, ir.Validation{
		Severity: ir.SeverityError,
		Code:     code,
		Message:  message,
		Path:     path,
	})
}

func sortFindings(findings []ir.Validation) {
	sort.SliceStable(findings, func(i, j int) bool {
		left, right := findings[i], findings[j]
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		return left.Message < right.Message
	})
}
