package transport

import (
	"errors"
	"reflect"
	"testing"
)

func TestCreateTransport(t *testing.T) {
	tests := []struct {
		name  string
		kind  Kind
		check func(*testing.T, Config)
	}{
		{
			name: "raw",
			kind: KindRaw,
			check: func(t *testing.T, got Config) {
				if got.Raw == nil || *got.Raw != (RawSettings{}) {
					t.Fatalf("raw settings = %#v, want zero settings", got.Raw)
				}
			},
		},
		{
			name: "xhttp",
			kind: KindXHTTP,
			check: func(t *testing.T, got Config) {
				if got.XHTTP == nil || got.XHTTP.Mode != "auto" {
					t.Fatalf("xhttp settings = %#v, want mode auto", got.XHTTP)
				}
			},
		},
		{
			name: "ws",
			kind: KindWS,
			check: func(t *testing.T, got Config) {
				if got.WS == nil || !reflect.DeepEqual(*got.WS, WSSettings{}) {
					t.Fatalf("ws settings = %#v, want zero settings", got.WS)
				}
			},
		},
		{
			name: "grpc",
			kind: KindGRPC,
			check: func(t *testing.T, got Config) {
				if got.GRPC == nil || *got.GRPC != (GRPCSettings{}) {
					t.Fatalf("grpc settings = %#v, want zero settings", got.GRPC)
				}
			},
		},
		{
			name: "hysteria",
			kind: KindHysteria,
			check: func(t *testing.T, got Config) {
				want := HysteriaSettings{Version: 2, UDPIdleTimeout: 60}
				if got.Hysteria == nil || *got.Hysteria != want {
					t.Fatalf("hysteria settings = %#v, want %#v", got.Hysteria, want)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CreateTransport(tc.kind)
			if err != nil {
				t.Fatalf("CreateTransport(%q) error = %v", tc.kind, err)
			}
			if got.Kind != tc.kind {
				t.Fatalf("CreateTransport(%q) kind = %q", tc.kind, got.Kind)
			}
			if activeSettingsArms(got) != 1 {
				t.Fatalf("CreateTransport(%q) active settings arms = %d, want 1", tc.kind, activeSettingsArms(got))
			}
			tc.check(t, got)
		})
	}
}

func TestCreateTransportRejectsUnsupportedKind(t *testing.T) {
	for _, kind := range []Kind{"", "tcp"} {
		t.Run(string(kind), func(t *testing.T) {
			got, err := CreateTransport(kind)
			if !errors.Is(err, ErrUnsupportedKind) {
				t.Fatalf("CreateTransport(%q) error = %v, want ErrUnsupportedKind", kind, err)
			}
			if got != (Config{}) {
				t.Fatalf("CreateTransport(%q) config = %#v, want zero config", kind, got)
			}
		})
	}
}

func activeSettingsArms(config Config) int {
	count := 0
	if config.Raw != nil {
		count++
	}
	if config.XHTTP != nil {
		count++
	}
	if config.WS != nil {
		count++
	}
	if config.GRPC != nil {
		count++
	}
	if config.Hysteria != nil {
		count++
	}
	return count
}
