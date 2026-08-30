package security_test

import (
	"testing"

	"github.com/wcyws/xui/internal/xraymodel/security"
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
