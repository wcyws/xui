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
