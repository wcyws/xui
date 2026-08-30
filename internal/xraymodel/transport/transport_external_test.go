package transport_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCreateTransportExternalConsumer(t *testing.T) {
	config, err := transport.CreateTransport(transport.KindXHTTP)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}
	if config.Kind != transport.KindXHTTP {
		t.Fatalf("config kind = %q, want %q", config.Kind, transport.KindXHTTP)
	}
	if config.XHTTP == nil || config.XHTTP.Mode != "auto" {
		t.Fatalf("config XHTTP = %#v, want mode auto", config.XHTTP)
	}
}

func TestRenderXHTTPSettingsExternalCaller(t *testing.T) {
	config, err := transport.CreateTransport(transport.KindXHTTP)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}

	for _, side := range []transport.Side{transport.SideInbound, transport.SideOutbound} {
		got, err := transport.RenderXHTTPSettings(config, side)
		if err != nil {
			t.Fatalf("RenderXHTTPSettings(%q) error = %v", side, err)
		}
		if got.Mode != "auto" {
			t.Fatalf("RenderXHTTPSettings(%q) mode = %q, want auto", side, got.Mode)
		}
	}
}
