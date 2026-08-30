package advanced

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	derr "github.com/wcyws/xui/internal/contracts/errors"
)

func TestRenderMuxRendersAllFieldsAndPolicies(t *testing.T) {
	for _, policy := range []string{
		MuxXUDPProxyUDP443Reject,
		MuxXUDPProxyUDP443Allow,
		MuxXUDPProxyUDP443Skip,
	} {
		t.Run(policy, func(t *testing.T) {
			got, err := RenderMux(MuxConfig{
				Enabled:         true,
				Concurrency:     8,
				XudpConcurrency: 4,
				XudpProxyUDP443: policy,
			})
			if err != nil {
				t.Fatalf("RenderMux() error = %v", err)
			}
			want := MuxJSON{
				Enabled:         true,
				Concurrency:     8,
				XudpConcurrency: 4,
				XudpProxyUDP443: policy,
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("RenderMux() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestRenderMuxDefaultsEmptyPolicyToReject(t *testing.T) {
	got, err := RenderMux(MuxConfig{Concurrency: 2, XudpConcurrency: 1})
	if err != nil {
		t.Fatalf("RenderMux() error = %v", err)
	}
	if got.XudpProxyUDP443 != MuxXUDPProxyUDP443Reject {
		t.Fatalf("XudpProxyUDP443 = %q, want %q", got.XudpProxyUDP443, MuxXUDPProxyUDP443Reject)
	}
}

func TestRenderMuxRejectsInvalidPolicyWithZeroOutput(t *testing.T) {
	got, err := RenderMux(MuxConfig{XudpProxyUDP443: "invalid"})
	if !reflect.DeepEqual(got, MuxJSON{}) {
		t.Fatalf("RenderMux() output = %#v, want zero output", got)
	}
	if err == nil {
		t.Fatal("RenderMux() error = nil, want typed error")
	}
	if !errors.Is(err, ErrRenderMux) {
		t.Fatalf("errors.Is(err, ErrRenderMux) = false; err=%v", err)
	}
	if gotCode, ok := derr.CodeOf(err); !ok || gotCode != CodeRenderMux {
		t.Fatalf("CodeOf(err) = (%q, %v), want (%q, true)", gotCode, ok, CodeRenderMux)
	}
	if !strings.Contains(err.Error(), "path=config.xudpProxyUDP443") ||
		!strings.Contains(err.Error(), "validation_code="+CodeUnsupportedXUDPProxyUDP443) ||
		!strings.Contains(err.Error(), "policy=invalid") {
		t.Fatalf("error = %v, want stable policy context", err)
	}
}

func TestRenderMuxIsDeterministicAndInputPreserving(t *testing.T) {
	config := MuxConfig{
		Enabled:         true,
		Concurrency:     -1,
		XudpConcurrency: 3,
		XudpProxyUDP443: "",
	}
	wantConfig := config

	first, firstErr := RenderMux(config)
	second, secondErr := RenderMux(config)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("RenderMux() errors = %v, %v", firstErr, secondErr)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated results differ: first=%#v second=%#v", first, second)
	}
	if !reflect.DeepEqual(config, wantConfig) {
		t.Fatalf("RenderMux() mutated input: got=%#v want=%#v", config, wantConfig)
	}

	encoded, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != `{"enabled":true,"concurrency":-1,"xudpConcurrency":3,"xudpProxyUDP443":"reject"}` {
		t.Fatalf("JSON = %s, want stable field order and defaults", encoded)
	}
}
