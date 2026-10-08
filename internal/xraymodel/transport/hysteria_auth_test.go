package transport_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestHysteriaAuthTypedAndOutboundOnly(t *testing.T) {
	for _, input := range []string{`{"Version":2,"UDPIdleTimeout":0}`, `{"Version":2,"UDPIdleTimeout":0,"Auth":null}`, `{"Version":2,"UDPIdleTimeout":0,"Auth":""}`, `{"Version":2,"UDPIdleTimeout":0,"Auth":" raw upstream secret "}`} {
		var settings transport.HysteriaSettings
		if err := json.Unmarshal([]byte(input), &settings); err != nil {
			t.Fatal(err)
		}
		saved, err := json.Marshal(settings)
		if err != nil {
			t.Fatal(err)
		}
		var reopened transport.HysteriaSettings
		if err := json.Unmarshal(saved, &reopened); err != nil || !reflect.DeepEqual(settings, reopened) {
			t.Fatal("typed round trip changed value", err)
		}
		for _, side := range []transport.Side{transport.SideInbound, transport.SideOutbound} {
			rendered, err := transport.RenderHysteriaSettings(transport.Config{Kind: transport.KindHysteria, Hysteria: &reopened}, side)
			if err != nil {
				t.Fatal(err)
			}
			data, _ := json.Marshal(rendered)
			var wire map[string]any
			json.Unmarshal(data, &wire)
			auth, exists := wire["auth"]
			if side == transport.SideOutbound && settings.Auth != "" {
				if !exists || auth != settings.Auth {
					t.Fatal("outbound lost raw Auth")
				}
			} else if exists {
				t.Fatal("auth leaked to inbound or empty output")
			}
			if rendered.UDPIdleTimeout != 60 || reopened.UDPIdleTimeout != 0 {
				t.Fatal("default timeout rewrote input")
			}
		}
	}
	var invalid transport.HysteriaSettings
	if json.Unmarshal([]byte(`{"Auth":3}`), &invalid) == nil {
		t.Fatal("non-string Auth accepted")
	}
	cfg := transport.Config{Kind: transport.KindHysteria, Hysteria: &transport.HysteriaSettings{Version: 2, Auth: "no-leak-secret", UDPIdleTimeout: 1}}
	for _, side := range []transport.Side{transport.SideOutbound, transport.Side("bad")} {
		got, err := transport.RenderHysteriaSettings(cfg, side)
		if err == nil || got != (transport.HysteriaSettingsJSON{}) || strings.Contains(err.Error(), cfg.Hysteria.Auth) || !strings.Contains(err.Error(), "udp_idle_timeout") {
			t.Fatal("validation ordering, zero output or no-leak changed", err)
		}
	}
}
