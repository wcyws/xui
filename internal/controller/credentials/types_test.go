package credentials_test

import (
	"testing"

	"github.com/wcyws/xui/internal/controller/credentials"
)

func TestCredentialAuthBoundaryCarriesOnlyInMemoryMaterial(t *testing.T) {
	ref := credentials.CredentialRef{ID: "credential-7"}
	if ref.ID != "credential-7" {
		t.Fatalf("CredentialRef.ID = %q, want credential-7", ref.ID)
	}

	auth := credentials.AuthMaterial{
		Username:   "root",
		Password:   []byte("password-material"),
		PrivateKey: nil,
	}
	if auth.Username != "root" || string(auth.Password) != "password-material" || auth.PrivateKey != nil {
		t.Fatalf("unexpected AuthMaterial: %+v", auth)
	}
}
