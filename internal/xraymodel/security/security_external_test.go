package security_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

func TestCreateSecurityExternalConsumer(t *testing.T) {
	config, err := security.CreateSecurity(security.KindTLS)
	if err != nil {
		t.Fatalf("CreateSecurity() error = %v", err)
	}

	var settings *security.TLSSettings = config.TLS
	if settings == nil {
		t.Fatal("CreateSecurity() TLS settings = nil, want typed settings")
	}
}

func TestValidateSecurityExternalConsumer(t *testing.T) {
	config, err := security.CreateSecurity(security.KindTLS)
	if err != nil {
		t.Fatalf("CreateSecurity() error = %v", err)
	}
	transportConfig, err := transport.CreateTransport(transport.KindGRPC)
	if err != nil {
		t.Fatalf("CreateTransport() error = %v", err)
	}

	report := security.ValidateSecurity(config, ir.ProtocolVLESS, transportConfig, transport.SideOutbound)
	if !report.Valid {
		t.Fatalf("ValidateSecurity() report = %#v, want valid", report)
	}
	if report.Findings == nil {
		t.Fatal("ValidateSecurity() findings = nil, want non-nil empty slice")
	}
}

func TestRenderRealitySettingsExternalConsumer(t *testing.T) {
	config, err := security.CreateSecurity(security.KindReality)
	if err != nil {
		t.Fatalf("CreateSecurity() error = %v", err)
	}
	config.Reality.Target = "target.example:443"
	config.Reality.ServerNames = []string{"target.example"}
	config.Reality.PrivateKey = "private-key"
	config.Reality.ShortIDs = []string{"00112233"}

	got, err := security.RenderRealitySettings(config, transport.SideInbound)
	if err != nil {
		t.Fatalf("RenderRealitySettings() error = %v", err)
	}
	if got.Target != "target.example:443" || len(got.ServerNames) != 1 || got.ServerNames[0] != "target.example" {
		t.Fatalf("RenderRealitySettings() = %#v, want typed inbound fields", got)
	}
}

func TestRenderTLSSettingsExternalConsumer(t *testing.T) {
	config, err := security.CreateSecurity(security.KindTLS)
	if err != nil {
		t.Fatalf("CreateSecurity() error = %v", err)
	}
	config.TLS.ALPN = []string{"h2"}
	config.TLS.MinVersion = security.TLSVersion12
	config.TLS.MaxVersion = security.TLSVersion13

	got, err := security.RenderTLSSettings(config, transport.SideOutbound)
	if err != nil {
		t.Fatalf("RenderTLSSettings() error = %v", err)
	}
	if len(got.ALPN) != 1 || got.ALPN[0] != "h2" || got.MinVersion != security.TLSVersion12 || got.MaxVersion != security.TLSVersion13 {
		t.Fatalf("RenderTLSSettings() = %#v, want typed outbound fields", got)
	}
}
