package advanced

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
)

func TestValidateSockoptZeroValue(t *testing.T) {
	got := ValidateSockopt(SockoptConfig{})

	want := ir.ValidationReport{Valid: true, Findings: []ir.Validation{}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ValidateSockopt() = %#v, want %#v", got, want)
	}
}

func TestValidateSockoptValidEnumsAndTCPFastOpenBoundaries(t *testing.T) {
	validDomainStrategies := []string{
		"",
		"AsIs",
		"UseIP",
		"UseIPv4",
		"UseIPv6",
		"UseIPv4v6",
		"UseIPv6v4",
		"ForceIP",
		"ForceIPv4",
		"ForceIPv6",
		"ForceIPv4v6",
		"ForceIPv6v4",
	}
	validAddressPortStrategies := []string{
		"",
		"none",
		"srvPortOnly",
		"srvAddressOnly",
		"srvPortAndAddress",
		"txtPortOnly",
		"txtAddressOnly",
		"txtPortAndAddress",
	}

	for _, domainStrategy := range validDomainStrategies {
		for _, addressPortStrategy := range validAddressPortStrategies {
			for _, tcpFastOpen := range []any{nil, true, false, float64(-1), float64(0), float64(-1 << 31), float64(math.MaxInt32)} {
				config := SockoptConfig{
					TCPFastOpen:         tcpFastOpen,
					DomainStrategy:      domainStrategy,
					AddressPortStrategy: addressPortStrategy,
				}

				got := ValidateSockopt(config)
				if !got.Valid || len(got.Findings) != 0 {
					t.Fatalf("ValidateSockopt(%q, %q, %#v) = %#v, want valid empty report", domainStrategy, addressPortStrategy, tcpFastOpen, got)
				}
			}
		}
	}
}

func TestValidateSockoptRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		config SockoptConfig
		code   string
		path   string
	}{
		{
			name: "tcp fast open type",
			config: SockoptConfig{
				TCPFastOpen: "true",
			},
			code: CodeInvalidTCPFastOpenType,
			path: "config.tcpFastOpen",
		},
		{
			name: "tcp fast open range",
			config: SockoptConfig{
				TCPFastOpen: float64(math.MaxInt32) + 1,
			},
			code: CodeInvalidTCPFastOpenRange,
			path: "config.tcpFastOpen",
		},
		{
			name: "domain strategy",
			config: SockoptConfig{
				DomainStrategy: "UseIPv7",
			},
			code: CodeUnsupportedDomainStrategy,
			path: "config.domainStrategy",
		},
		{
			name: "address port strategy",
			config: SockoptConfig{
				AddressPortStrategy: "srvUnknown",
			},
			code: CodeUnsupportedAddressPortStrategy,
			path: "config.addressPortStrategy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidateSockopt(tt.config)
			if got.Valid || len(got.Findings) == 0 {
				t.Fatalf("ValidateSockopt() = %#v, want invalid non-empty report", got)
			}
			if got.Findings[0].Severity != ir.SeverityError || got.Findings[0].Code != tt.code || got.Findings[0].Path != tt.path {
				t.Fatalf("first finding = %#v, want error %s at %s", got.Findings[0], tt.code, tt.path)
			}
		})
	}
}

func TestValidateSockoptHappyEyeballsWarningPrerequisite(t *testing.T) {
	for _, domainStrategy := range []string{"", "AsIs", "asis", "ASIS"} {
		got := ValidateSockopt(SockoptConfig{
			DomainStrategy: domainStrategy,
			HappyEyeballs:  &HappyEyeballsConfig{},
		})

		want := ir.ValidationReport{
			Valid: true,
			Findings: []ir.Validation{{
				Severity: ir.SeverityWarning,
				Code:     CodeHappyEyeballsAsIs,
				Message:  "happyEyeballs is present with an empty or AsIs domainStrategy",
				Path:     "config.happyEyeballs",
			}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ValidateSockopt(%q) = %#v, want %#v", domainStrategy, got, want)
		}
	}

	for _, domainStrategy := range []string{"UseIP", "UseIPv4", "ForceIPv6"} {
		got := ValidateSockopt(SockoptConfig{
			DomainStrategy: domainStrategy,
			HappyEyeballs:  &HappyEyeballsConfig{},
		})
		if !got.Valid || len(got.Findings) != 0 {
			t.Fatalf("ValidateSockopt(%q) = %#v, want valid empty report", domainStrategy, got)
		}
	}

	got := ValidateSockopt(SockoptConfig{})
	if !got.Valid || len(got.Findings) != 0 {
		t.Fatalf("ValidateSockopt(absent HE) = %#v, want valid empty report", got)
	}
}

func TestValidateSockoptIsDeterministicAndInputPreserving(t *testing.T) {
	config := SockoptConfig{
		TCPFastOpen:         "invalid",
		AddressPortStrategy: "invalid",
		HappyEyeballs:       &HappyEyeballsConfig{},
	}
	wantInput := SockoptConfig{
		TCPFastOpen:         "invalid",
		AddressPortStrategy: "invalid",
		HappyEyeballs:       &HappyEyeballsConfig{},
	}

	first := ValidateSockopt(config)
	second := ValidateSockopt(config)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated reports differ: first=%#v second=%#v", first, second)
	}
	if first.Valid || len(first.Findings) != 3 {
		t.Fatalf("invalid config report = %#v, want two errors and one warning", first)
	}
	if first.Findings[0].Severity != ir.SeverityError || first.Findings[1].Severity != ir.SeverityError || first.Findings[2].Severity != ir.SeverityWarning {
		t.Fatalf("finding order = %#v, want errors before warning", first.Findings)
	}
	if !reflect.DeepEqual(config, wantInput) {
		t.Fatalf("ValidateSockopt() mutated input: got=%#v want=%#v", config, wantInput)
	}
}

func TestNormalizeSockoptZeroValueDoesNotInjectDefaults(t *testing.T) {
	got := NormalizeSockopt(SockoptConfig{})

	if !reflect.DeepEqual(got, SockoptConfig{}) {
		t.Fatalf("NormalizeSockopt() = %#v, want zero config", got)
	}
	if got.HappyEyeballs != nil {
		t.Fatal("NormalizeSockopt() instantiated absent HappyEyeballs")
	}
}

func TestNormalizeSockoptNormalizesPresentHappyEyeballs(t *testing.T) {
	config := SockoptConfig{HappyEyeballs: &HappyEyeballsConfig{}}

	got := NormalizeSockopt(config)
	want := &HappyEyeballsConfig{
		PrioritizeIPv6:   false,
		TryDelayMs:       0,
		Interleave:       1,
		MaxConcurrentTry: 4,
	}

	if !reflect.DeepEqual(got.HappyEyeballs, want) {
		t.Fatalf("HappyEyeballs = %#v, want %#v", got.HappyEyeballs, want)
	}
	if got.HappyEyeballs == config.HappyEyeballs {
		t.Fatal("NormalizeSockopt() reused the input HappyEyeballs pointer")
	}
	if !reflect.DeepEqual(config, SockoptConfig{HappyEyeballs: &HappyEyeballsConfig{}}) {
		t.Fatalf("NormalizeSockopt() mutated input: %#v", config)
	}
}

func TestNormalizeSockoptPreservesExplicitFieldsAndJSONNames(t *testing.T) {
	config := SockoptConfig{
		Mark:                 -17,
		TCPFastOpen:          true,
		TProxy:               "tproxy",
		AcceptProxyProtocol:  true,
		DomainStrategy:       "UseIP",
		DialerProxy:          "proxy",
		TCPKeepAliveInterval: 11,
		TCPKeepAliveIdle:     12,
		TCPCongestion:        "bbr",
		TCPWindowClamp:       13,
		TCPMaxSeg:            14,
		Penetrate:            true,
		TCPUserTimeout:       15,
		V6Only:               true,
		Interface:            "eth0",
		TCPMPTCP:             true,
		CustomSockopt: []CustomSockoptConfig{{
			System:  "linux",
			Network: "tcp",
			Level:   "1",
			Opt:     "2",
			Value:   "3",
			Type:    "int",
		}},
		AddressPortStrategy: "srvPortOnly",
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6:   false,
			TryDelayMs:       250,
			Interleave:       3,
			MaxConcurrentTry: 8,
		},
		TrustedXForwardedFor: []string{"10.0.0.1", "2001:db8::/32"},
	}

	got := NormalizeSockopt(config)
	if !reflect.DeepEqual(got, config) {
		t.Fatalf("NormalizeSockopt() = %#v, want explicit fields preserved", got)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	wantJSON := `{"mark":-17,"tcpFastOpen":true,"tproxy":"tproxy","acceptProxyProtocol":true,"domainStrategy":"UseIP","dialerProxy":"proxy","tcpKeepAliveInterval":11,"tcpKeepAliveIdle":12,"tcpCongestion":"bbr","tcpWindowClamp":13,"tcpMaxSeg":14,"penetrate":true,"tcpUserTimeout":15,"v6only":true,"interface":"eth0","tcpMptcp":true,"customSockopt":[{"system":"linux","network":"tcp","level":"1","opt":"2","value":"3","type":"int"}],"addressPortStrategy":"srvPortOnly","happyEyeballs":{"prioritizeIPv6":false,"tryDelayMs":250,"interleave":3,"maxConcurrentTry":8},"trustedXForwardedFor":["10.0.0.1","2001:db8::/32"]}`
	if string(encoded) != wantJSON {
		t.Fatalf("JSON = %s, want %s", encoded, wantJSON)
	}
}

func TestNormalizeSockoptIsDeterministicAndInputPreserving(t *testing.T) {
	config := SockoptConfig{
		TCPFastOpen: true,
		CustomSockopt: []CustomSockoptConfig{{
			System: "linux",
			Opt:    "reuseport",
		}},
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6: true,
			TryDelayMs:     500,
		},
		TrustedXForwardedFor: []string{"192.0.2.1"},
	}
	wantInput := SockoptConfig{
		TCPFastOpen: true,
		CustomSockopt: []CustomSockoptConfig{{
			System: "linux",
			Opt:    "reuseport",
		}},
		HappyEyeballs: &HappyEyeballsConfig{
			PrioritizeIPv6: true,
			TryDelayMs:     500,
		},
		TrustedXForwardedFor: []string{"192.0.2.1"},
	}

	first := NormalizeSockopt(config)
	second := NormalizeSockopt(config)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantInput) {
		t.Fatalf("NormalizeSockopt() mutated input: got=%#v want=%#v", config, wantInput)
	}

	first.CustomSockopt[0].Value = "changed"
	first.HappyEyeballs.Interleave = 9
	first.TrustedXForwardedFor[0] = "changed"
	if !reflect.DeepEqual(config, wantInput) {
		t.Fatalf("NormalizeSockopt() returned shared mutable data: got=%#v want=%#v", config, wantInput)
	}
}
