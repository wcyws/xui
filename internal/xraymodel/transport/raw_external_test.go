package transport_test

import (
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRenderRawSettingsExternalCaller(t *testing.T) {
	config, err := transport.CreateTransport(transport.KindRaw)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}

	got, err := transport.RenderRawSettings(config)
	if err != nil {
		t.Fatalf("RenderRawSettings() error = %v", err)
	}
	if got != (transport.RawSettingsJSON{}) {
		t.Fatalf("RenderRawSettings() = %#v, want zero value", got)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(encoded) != `{}` {
		t.Fatalf("JSON = %s, want {}", encoded)
	}
}
