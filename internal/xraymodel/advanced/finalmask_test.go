package advanced

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestValidateFinalMaskAcceptsEmptyAndFrozenMaskTypes(t *testing.T) {
	tests := []struct {
		name      string
		config    FinalMaskConfig
		transport transport.Config
	}{
		{
			name:      "empty",
			config:    FinalMaskConfig{},
			transport: transport.Config{Kind: transport.KindRaw},
		},
		{
			name: "all mask types and representative quic params",
			config: FinalMaskConfig{
				TCP: []TCPMask{
					{Type: "header-custom"},
					{Type: "fragment"},
					{Type: "sudoku"},
					{Type: "xmc"},
				},
				UDP: []UDPMask{
					{Type: "header-custom"},
					{Type: "mkcp-legacy"},
					{Type: "noise"},
					{Type: "salamander"},
					{Type: "sudoku"},
					{Type: "xdns"},
					{Type: "xicmp"},
					{Type: "realm"},
				},
				QuicParams: &QuicParamsConfig{
					Congestion:                  "force-brutal",
					BbrProfile:                  "aggressive",
					BrutalUp:                    "512kbps",
					BrutalDown:                  "1mbps",
					UdpHop:                      UdpHop{Interval: Int32Range{From: 5, To: 5}},
					InitStreamReceiveWindow:     16384,
					MaxStreamReceiveWindow:      16384,
					InitConnectionReceiveWindow: 16384,
					MaxConnectionReceiveWindow:  16384,
					MaxIdleTimeout:              4,
					KeepAlivePeriod:             2,
					MaxIncomingStreams:          8,
				},
			},
			transport: transport.Config{Kind: transport.KindRaw, Raw: &transport.RawSettings{}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateFinalMask(tc.config, tc.transport)
			if !got.Valid || len(got.Findings) != 0 {
				t.Fatalf("ValidateFinalMask() = %#v, want valid empty report", got)
			}
		})
	}
}

func TestValidateFinalMaskDoesNotApplyTransportMaskMatrix(t *testing.T) {
	config := FinalMaskConfig{
		TCP: []TCPMask{{Type: "fragment"}},
		UDP: []UDPMask{{Type: "noise"}},
	}

	for _, kind := range []transport.Kind{transport.KindRaw, transport.KindXHTTP, transport.KindWS, transport.KindGRPC, transport.KindHysteria} {
		t.Run(string(kind), func(t *testing.T) {
			got := ValidateFinalMask(config, transport.Config{Kind: kind})
			if !got.Valid || len(got.Findings) != 0 {
				t.Fatalf("ValidateFinalMask(%q) = %#v, want valid report", kind, got)
			}
		})
	}
}

func TestValidateFinalMaskRejectsUnknownMaskTypes(t *testing.T) {
	got := ValidateFinalMask(FinalMaskConfig{
		TCP: []TCPMask{{Type: "tcp-unknown"}},
		UDP: []UDPMask{{Type: "udp-unknown"}},
	}, transport.Config{Kind: transport.KindRaw})

	want := ir.ValidationReport{
		Valid: false,
		Findings: []ir.Validation{
			{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedTCPMask,
				Message:  "TCP mask type is not supported",
				Path:     "config.tcp[0].type",
			},
			{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedUDPMask,
				Message:  "UDP mask type is not supported",
				Path:     "config.udp[0].type",
			},
		},
	}
	assertValidationReport(t, got, want)
}

func TestValidateFinalMaskRejectsUnsupportedCongestionAndProfile(t *testing.T) {
	got := ValidateFinalMask(FinalMaskConfig{
		QuicParams: &QuicParamsConfig{
			Congestion: "cubic",
			BbrProfile: "balanced",
		},
	}, transport.Config{})

	want := ir.ValidationReport{
		Valid: false,
		Findings: []ir.Validation{
			{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedBbrProfile,
				Message:  "QUIC BBR profile is not supported",
				Path:     "config.quicParams.bbrProfile",
			},
			{
				Severity: ir.SeverityError,
				Code:     CodeUnsupportedCongestion,
				Message:  "QUIC congestion value is not supported",
				Path:     "config.quicParams.congestion",
			},
		},
	}
	assertValidationReport(t, got, want)
}

func TestValidateFinalMaskForceBrutalRequiresUp(t *testing.T) {
	got := ValidateFinalMask(FinalMaskConfig{
		QuicParams: &QuicParamsConfig{Congestion: "force-brutal"},
	}, transport.Config{})

	want := ir.ValidationReport{
		Valid: false,
		Findings: []ir.Validation{
			{
				Severity: ir.SeverityError,
				Code:     CodeForceBrutalRequiresUp,
				Message:  "force-brutal requires a non-zero brutal up bandwidth",
				Path:     "config.quicParams.congestion",
			},
		},
	}
	assertValidationReport(t, got, want)
}

func TestValidateFinalMaskRejectsInvalidBandwidth(t *testing.T) {
	got := ValidateFinalMask(FinalMaskConfig{
		QuicParams: &QuicParamsConfig{BrutalUp: "10furlongs"},
	}, transport.Config{})

	want := ir.ValidationReport{
		Valid: false,
		Findings: []ir.Validation{
			{
				Severity: ir.SeverityError,
				Code:     CodeInvalidBrutalUp,
				Message:  "brutal up bandwidth is invalid",
				Path:     "config.quicParams.brutalUp",
			},
		},
	}
	assertValidationReport(t, got, want)
}

func TestValidateFinalMaskAcceptsPinnedLowerAndUpperBoundaries(t *testing.T) {
	config := FinalMaskConfig{
		QuicParams: &QuicParamsConfig{
			BrutalUp:                    "512kbps",
			BrutalDown:                  "512kbps",
			UdpHop:                      UdpHop{Interval: Int32Range{From: 5, To: 5}},
			InitStreamReceiveWindow:     16384,
			MaxStreamReceiveWindow:      16384,
			InitConnectionReceiveWindow: 16384,
			MaxConnectionReceiveWindow:  16384,
			MaxIdleTimeout:              120,
			KeepAlivePeriod:             60,
			MaxIncomingStreams:          8,
		},
	}

	got := ValidateFinalMask(config, transport.Config{Kind: transport.KindHysteria})
	if !got.Valid || len(got.Findings) != 0 {
		t.Fatalf("ValidateFinalMask() = %#v, want valid report", got)
	}
}

func TestValidateFinalMaskRejectsPinnedRangeViolations(t *testing.T) {
	tests := []struct {
		name   string
		params QuicParamsConfig
		code   string
		path   string
	}{
		{
			name:   "brutal up below minimum",
			params: QuicParamsConfig{BrutalUp: "511kbps"},
			code:   CodeBrutalUpTooSmall,
			path:   "config.quicParams.brutalUp",
		},
		{
			name:   "brutal down below minimum",
			params: QuicParamsConfig{BrutalDown: "511kbps"},
			code:   CodeBrutalDownTooSmall,
			path:   "config.quicParams.brutalDown",
		},
		{
			name: "udp hop from below minimum",
			params: QuicParamsConfig{
				UdpHop: UdpHop{Interval: Int32Range{From: 4, To: 5}},
			},
			code: CodeInvalidUDPHopInterval,
			path: "config.quicParams.udpHop.interval.from",
		},
		{
			name: "udp hop to below minimum",
			params: QuicParamsConfig{
				UdpHop: UdpHop{Interval: Int32Range{From: 5, To: 4}},
			},
			code: CodeInvalidUDPHopInterval,
			path: "config.quicParams.udpHop.interval.to",
		},
		{
			name:   "initial stream window below minimum",
			params: QuicParamsConfig{InitStreamReceiveWindow: 16383},
			code:   CodeInvalidInitStreamReceiveWindow,
			path:   "config.quicParams.initStreamReceiveWindow",
		},
		{
			name:   "maximum stream window below minimum",
			params: QuicParamsConfig{MaxStreamReceiveWindow: 16383},
			code:   CodeInvalidMaxStreamReceiveWindow,
			path:   "config.quicParams.maxStreamReceiveWindow",
		},
		{
			name:   "initial connection window below minimum",
			params: QuicParamsConfig{InitConnectionReceiveWindow: 16383},
			code:   CodeInvalidInitConnectionReceiveWindow,
			path:   "config.quicParams.initConnectionReceiveWindow",
		},
		{
			name:   "maximum connection window below minimum",
			params: QuicParamsConfig{MaxConnectionReceiveWindow: 16383},
			code:   CodeInvalidMaxConnectionReceiveWindow,
			path:   "config.quicParams.maxConnectionReceiveWindow",
		},
		{
			name:   "max idle timeout below range",
			params: QuicParamsConfig{MaxIdleTimeout: 3},
			code:   CodeInvalidMaxIdleTimeout,
			path:   "config.quicParams.maxIdleTimeout",
		},
		{
			name:   "max idle timeout above range",
			params: QuicParamsConfig{MaxIdleTimeout: 121},
			code:   CodeInvalidMaxIdleTimeout,
			path:   "config.quicParams.maxIdleTimeout",
		},
		{
			name:   "keepalive below range",
			params: QuicParamsConfig{KeepAlivePeriod: 1},
			code:   CodeInvalidKeepAlivePeriod,
			path:   "config.quicParams.keepAlivePeriod",
		},
		{
			name:   "keepalive above range",
			params: QuicParamsConfig{KeepAlivePeriod: 61},
			code:   CodeInvalidKeepAlivePeriod,
			path:   "config.quicParams.keepAlivePeriod",
		},
		{
			name:   "incoming streams below minimum",
			params: QuicParamsConfig{MaxIncomingStreams: 7},
			code:   CodeInvalidMaxIncomingStreams,
			path:   "config.quicParams.maxIncomingStreams",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateFinalMask(FinalMaskConfig{QuicParams: &tc.params}, transport.Config{})
			if got.Valid || len(got.Findings) != 1 {
				t.Fatalf("ValidateFinalMask() = %#v, want one finding", got)
			}
			finding := got.Findings[0]
			if finding.Code != tc.code || finding.Path != tc.path || finding.Severity != ir.SeverityError {
				t.Fatalf("finding = %#v, want error code=%q path=%q", finding, tc.code, tc.path)
			}
		})
	}
}

func TestValidateFinalMaskReportsStableOrderAndPaths(t *testing.T) {
	config := FinalMaskConfig{
		TCP: []TCPMask{{Type: "bad-tcp"}},
		UDP: []UDPMask{{Type: "bad-udp"}},
		QuicParams: &QuicParamsConfig{
			Congestion: "bad-congestion",
			BbrProfile: "bad-profile",
			UdpHop:     UdpHop{Interval: Int32Range{From: 4}},
		},
	}

	want := []ir.Validation{
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedBbrProfile,
			Message:  "QUIC BBR profile is not supported",
			Path:     "config.quicParams.bbrProfile",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedCongestion,
			Message:  "QUIC congestion value is not supported",
			Path:     "config.quicParams.congestion",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedTCPMask,
			Message:  "TCP mask type is not supported",
			Path:     "config.tcp[0].type",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeInvalidUDPHopInterval,
			Message:  "UDP-hop interval must be at least 5 when non-zero",
			Path:     "config.quicParams.udpHop.interval.from",
		},
		{
			Severity: ir.SeverityError,
			Code:     CodeUnsupportedUDPMask,
			Message:  "UDP mask type is not supported",
			Path:     "config.udp[0].type",
		},
	}

	first := ValidateFinalMask(config, transport.Config{Kind: transport.KindWS})
	second := ValidateFinalMask(config, transport.Config{Kind: transport.KindWS})
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated reports differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(first.Findings, want) {
		t.Fatalf("findings = %#v, want %#v", first.Findings, want)
	}
}

func TestValidateFinalMaskIsInputPreserving(t *testing.T) {
	tcpSettings := json.RawMessage(`{"mode":"prefix"}`)
	udpSettings := json.RawMessage(`{"password":"secret"}`)
	config := FinalMaskConfig{
		TCP: []TCPMask{{Type: "header-custom", Settings: &tcpSettings}},
		UDP: []UDPMask{{Type: "sudoku", Settings: &udpSettings}},
		QuicParams: &QuicParamsConfig{
			Congestion:                  "FORCE-BRUTAL",
			Debug:                       true,
			BbrProfile:                  "AGGRESSIVE",
			BrutalUp:                    "512KBPS",
			BrutalDown:                  "1MBPS",
			UdpHop:                      UdpHop{Interval: Int32Range{From: 5, To: 5}},
			InitStreamReceiveWindow:     16384,
			MaxStreamReceiveWindow:      16384,
			InitConnectionReceiveWindow: 16384,
			MaxConnectionReceiveWindow:  16384,
			MaxIdleTimeout:              120,
			KeepAlivePeriod:             60,
			DisablePathMTUDiscovery:     true,
			MaxIncomingStreams:          8,
		},
	}
	wantConfig := cloneFinalMaskConfig(config)

	first := ValidateFinalMask(config, transport.Config{Kind: transport.KindHysteria})
	second := ValidateFinalMask(config, transport.Config{Kind: transport.KindHysteria})
	if !first.Valid || !second.Valid {
		t.Fatalf("reports = %#v, %#v, want valid reports", first, second)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated reports differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("ValidateFinalMask() mutated input: got=%#v want=%#v", config, wantConfig)
	}
}

func assertValidationReport(t *testing.T, got, want ir.ValidationReport) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ValidationReport = %#v, want %#v", got, want)
	}
}

func cloneFinalMaskConfig(config FinalMaskConfig) FinalMaskConfig {
	clone := config
	clone.TCP = append([]TCPMask(nil), config.TCP...)
	clone.UDP = append([]UDPMask(nil), config.UDP...)
	for i := range clone.TCP {
		if config.TCP[i].Settings != nil {
			settings := append(json.RawMessage(nil), (*config.TCP[i].Settings)...)
			clone.TCP[i].Settings = &settings
		}
	}
	for i := range clone.UDP {
		if config.UDP[i].Settings != nil {
			settings := append(json.RawMessage(nil), (*config.UDP[i].Settings)...)
			clone.UDP[i].Settings = &settings
		}
	}
	if config.QuicParams != nil {
		params := *config.QuicParams
		params.UdpHop.PortList.Range = append([]PortRange(nil), config.QuicParams.UdpHop.PortList.Range...)
		clone.QuicParams = &params
	}
	return clone
}
