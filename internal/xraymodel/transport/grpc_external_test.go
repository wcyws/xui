package transport_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestRenderGRPCSettingsExternalCaller(t *testing.T) {
	config, err := transport.CreateTransport(transport.KindGRPC)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}
	config.GRPC.ServiceName = "grpc-service"
	config.GRPC.Authority = "authority.example"
	config.GRPC.MultiMode = true
	config.GRPC.IdleTimeout = 30
	config.GRPC.HealthCheckTimeout = 15
	config.GRPC.PermitWithoutStream = true
	config.GRPC.InitialWindowsSize = 65536
	config.GRPC.UserAgent = "xui-agent"

	got, err := transport.RenderGRPCSettings(config)
	if err != nil {
		t.Fatalf("RenderGRPCSettings() error = %v", err)
	}
	if got.ServiceName != config.GRPC.ServiceName || got.Authority != config.GRPC.Authority ||
		got.MultiMode != config.GRPC.MultiMode || got.IdleTimeout != config.GRPC.IdleTimeout ||
		got.HealthCheckTimeout != config.GRPC.HealthCheckTimeout ||
		got.PermitWithoutStream != config.GRPC.PermitWithoutStream ||
		got.InitialWindowsSize != config.GRPC.InitialWindowsSize || got.UserAgent != config.GRPC.UserAgent {
		t.Fatalf("RenderGRPCSettings() = %#v, want eight-field mapping", got)
	}
}
