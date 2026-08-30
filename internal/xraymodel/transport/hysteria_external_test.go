package transport_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRenderHysteriaSettingsExternalCaller(t *testing.T) {
	config, err := transport.CreateTransport(transport.KindHysteria)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}

	for _, side := range []transport.Side{transport.SideInbound, transport.SideOutbound} {
		got, err := transport.RenderHysteriaSettings(config, side)
		if err != nil {
			t.Fatalf("RenderHysteriaSettings(%q) error = %v", side, err)
		}
		if got.Version != 2 || got.UDPIdleTimeout != 60 {
			t.Fatalf("RenderHysteriaSettings(%q) = %#v, want version=2 timeout=60", side, got)
		}
	}
}
