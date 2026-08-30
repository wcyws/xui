package transport_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRenderWebSocketSettingsExternalCaller(t *testing.T) {
	config, err := transport.CreateTransport(transport.KindWS)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}
	config.WS.Host = "example.com"
	config.WS.Path = "/ws"
	config.WS.Headers = map[string]string{"Host": "example.com"}
	config.WS.AcceptProxyProtocol = true
	config.WS.HeartbeatPeriod = 30

	got, err := transport.RenderWebSocketSettings(config)
	if err != nil {
		t.Fatalf("RenderWebSocketSettings() error = %v", err)
	}
	if got.Host != config.WS.Host || got.Path != config.WS.Path ||
		got.Headers["Host"] != config.WS.Headers["Host"] ||
		got.AcceptProxyProtocol != config.WS.AcceptProxyProtocol ||
		got.HeartbeatPeriod != config.WS.HeartbeatPeriod {
		t.Fatalf("RenderWebSocketSettings() = %#v, want five-field mapping", got)
	}
}
