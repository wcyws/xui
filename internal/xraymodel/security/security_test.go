package security

import (
	"errors"
	"reflect"
	"testing"
)

func TestCreateSecurity(t *testing.T) {
	tests := []struct {
		name  string
		kind  Kind
		check func(*testing.T, SecurityConfig)
	}{
		{
			name: "none",
			kind: KindNone,
			check: func(t *testing.T, got SecurityConfig) {
				if got.TLS != nil || got.Reality != nil {
					t.Fatalf("none settings = %#v, want no settings arms", got)
				}
			},
		},
		{
			name: "tls",
			kind: KindTLS,
			check: func(t *testing.T, got SecurityConfig) {
				if got.TLS == nil || *got.TLS != (TLSSettings{}) {
					t.Fatalf("tls settings = %#v, want zero settings", got.TLS)
				}
				if got.Reality != nil {
					t.Fatalf("tls reality settings = %#v, want nil", got.Reality)
				}
			},
		},
		{
			name: "reality",
			kind: KindReality,
			check: func(t *testing.T, got SecurityConfig) {
				if got.Reality == nil || *got.Reality != (RealitySettings{}) {
					t.Fatalf("reality settings = %#v, want zero settings", got.Reality)
				}
				if got.TLS != nil {
					t.Fatalf("reality tls settings = %#v, want nil", got.TLS)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CreateSecurity(tc.kind)
			if err != nil {
				t.Fatalf("CreateSecurity(%q) error = %v", tc.kind, err)
			}
			if got.Kind != tc.kind {
				t.Fatalf("CreateSecurity(%q) kind = %q", tc.kind, got.Kind)
			}
			tc.check(t, got)

			again, err := CreateSecurity(tc.kind)
			if err != nil {
				t.Fatalf("CreateSecurity(%q) second call error = %v", tc.kind, err)
			}
			if !reflect.DeepEqual(got, again) {
				t.Fatalf("CreateSecurity(%q) is not deterministic: first=%#v second=%#v", tc.kind, got, again)
			}
		})
	}
}

func TestCreateSecurityRejectsUnsupportedKind(t *testing.T) {
	for _, kind := range []Kind{"", "quic"} {
		t.Run(string(kind), func(t *testing.T) {
			got, err := CreateSecurity(kind)
			if !errors.Is(err, ErrUnsupportedKind) {
				t.Fatalf("CreateSecurity(%q) error = %v, want ErrUnsupportedKind", kind, err)
			}
			if got != (SecurityConfig{}) {
				t.Fatalf("CreateSecurity(%q) config = %#v, want zero config", kind, got)
			}
		})
	}
}
