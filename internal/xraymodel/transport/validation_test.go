package transport

import (
	"reflect"
	"testing"
)

func TestValidateTransportAcceptsCreateTransportResults(t *testing.T) {
	for _, kind := range []Kind{KindRaw, KindXHTTP, KindWS, KindGRPC, KindHysteria} {
		t.Run(string(kind), func(t *testing.T) {
			config, err := CreateTransport(kind)
			if err != nil {
				t.Fatalf("CreateTransport(%q) error = %v", kind, err)
			}

			assertValidationFindings(t, ValidateTransport(kind, config), []Validation{})
		})
	}
}

func TestValidateTransportStructuralFindings(t *testing.T) {
	tests := []struct {
		name   string
		kind   Kind
		config Config
		want   []Validation
	}{
		{
			name: "unsupported kind",
			kind: Kind("tcp"),
			want: []Validation{
				{Code: CodeKindMismatch, Path: "config.kind"},
				{Code: CodeUnsupportedKind, Path: "kind"},
			},
		},
		{
			name: "mismatched kind",
			kind: KindRaw,
			config: Config{
				Kind: KindWS,
				Raw:  &RawSettings{},
			},
			want: []Validation{{Code: CodeKindMismatch, Path: "config.kind"}},
		},
		{
			name:   "nil matching arm",
			kind:   KindXHTTP,
			config: Config{Kind: KindXHTTP},
			want:   []Validation{{Code: CodeMissingSettings, Path: "config.xhttp"}},
		},
		{
			name: "wrong active arm",
			kind: KindRaw,
			config: Config{
				Kind: KindRaw,
				WS:   &WSSettings{},
			},
			want: []Validation{
				{Code: CodeMissingSettings, Path: "config.raw"},
				{Code: CodeWrongSettingsArm, Path: "config.ws"},
			},
		},
		{
			name: "multiple active arms",
			kind: KindRaw,
			config: Config{
				Kind: KindRaw,
				Raw:  &RawSettings{},
				WS:   &WSSettings{},
			},
			want: []Validation{
				{Code: CodeMultipleSettings, Path: "config"},
				{Code: CodeWrongSettingsArm, Path: "config.ws"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertValidationFindings(t, ValidateTransport(tc.kind, tc.config), tc.want)
		})
	}
}

func TestValidateTransportFindingsHaveStableCodePathOrder(t *testing.T) {
	config := Config{
		Kind:  KindWS,
		Raw:   &RawSettings{},
		XHTTP: &XHTTPSettings{Mode: "invalid"},
		WS:    &WSSettings{},
	}
	want := []Validation{
		{Code: CodeKindMismatch, Path: "config.kind"},
		{Code: CodeMultipleSettings, Path: "config"},
		{Code: CodeWrongSettingsArm, Path: "config.raw"},
		{Code: CodeWrongSettingsArm, Path: "config.ws"},
		{Code: CodeUnsupportedXHTTPMode, Path: "config.xhttp.mode"},
	}

	first := ValidateTransport(KindXHTTP, config)
	assertValidationFindings(t, first, want)
	if again := ValidateTransport(KindXHTTP, config); !reflect.DeepEqual(first, again) {
		t.Fatalf("repeated validation = %#v, want %#v", again, first)
	}
}

func TestValidateTransportXHTTPModes(t *testing.T) {
	for _, mode := range []string{"", "auto", "packet-up", "stream-up", "stream-one"} {
		t.Run("accept/"+mode, func(t *testing.T) {
			config := Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{Mode: mode}}
			assertValidationFindings(t, ValidateTransport(KindXHTTP, config), []Validation{})
		})
	}

	for _, mode := range []string{"packet", "stream", "AUTO", "stream-two"} {
		t.Run("reject/"+mode, func(t *testing.T) {
			config := Config{Kind: KindXHTTP, XHTTP: &XHTTPSettings{Mode: mode}}
			assertValidationFindings(t, ValidateTransport(KindXHTTP, config), []Validation{
				{Code: CodeUnsupportedXHTTPMode, Path: "config.xhttp.mode"},
			})
		})
	}
}

func TestValidateTransportHysteriaValues(t *testing.T) {
	for _, tc := range []struct {
		name    string
		version uint32
		timeout uint32
	}{
		{name: "timeout zero", version: 2, timeout: 0},
		{name: "timeout lower bound", version: 2, timeout: 2},
		{name: "timeout upper bound", version: 2, timeout: 600},
	} {
		t.Run("accept/"+tc.name, func(t *testing.T) {
			config := Config{
				Kind: KindHysteria,
				Hysteria: &HysteriaSettings{
					Version:        tc.version,
					UDPIdleTimeout: tc.timeout,
				},
			}
			assertValidationFindings(t, ValidateTransport(KindHysteria, config), []Validation{})
		})
	}

	for _, tc := range []struct {
		name string
		want []Validation
		set  func(*HysteriaSettings)
	}{
		{
			name: "version below two",
			set:  func(settings *HysteriaSettings) { settings.Version = 1 },
			want: []Validation{{Code: CodeUnsupportedHysteriaVersion, Path: "config.hysteria.version"}},
		},
		{
			name: "version above two",
			set:  func(settings *HysteriaSettings) { settings.Version = 3 },
			want: []Validation{{Code: CodeUnsupportedHysteriaVersion, Path: "config.hysteria.version"}},
		},
		{
			name: "timeout one",
			set:  func(settings *HysteriaSettings) { settings.UDPIdleTimeout = 1 },
			want: []Validation{{Code: CodeInvalidHysteriaUDPIdleTimeout, Path: "config.hysteria.udp_idle_timeout"}},
		},
		{
			name: "timeout above six hundred",
			set:  func(settings *HysteriaSettings) { settings.UDPIdleTimeout = 601 },
			want: []Validation{{Code: CodeInvalidHysteriaUDPIdleTimeout, Path: "config.hysteria.udp_idle_timeout"}},
		},
	} {
		t.Run("reject/"+tc.name, func(t *testing.T) {
			settings := HysteriaSettings{Version: 2, UDPIdleTimeout: 60}
			tc.set(&settings)
			config := Config{Kind: KindHysteria, Hysteria: &settings}
			assertValidationFindings(t, ValidateTransport(KindHysteria, config), tc.want)
		})
	}
}

func assertValidationFindings(t *testing.T, report ValidationReport, want []Validation) {
	t.Helper()
	if report.Valid != (len(want) == 0) {
		t.Fatalf("Valid = %v, want %v (findings = %#v)", report.Valid, len(want) == 0, report.Findings)
	}
	if !reflect.DeepEqual(report.Findings, want) {
		t.Fatalf("Findings = %#v, want %#v", report.Findings, want)
	}
}
