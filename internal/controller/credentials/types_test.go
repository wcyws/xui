package credentials_test

import (
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/credentials"
)

func TestSSHCredentialEntityHasOpaquePersistenceFields(t *testing.T) {
	created := time.Date(2026, time.August, 9, 1, 2, 3, 4, time.UTC)
	entity := credentials.SSHCredential{
		ID:              "credential-7",
		Name:            "root",
		Kind:            credentials.CredentialKindPrivateKey,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
		CreatedAt:       created,
		UpdatedAt:       created,
	}
	if entity.ID != "credential-7" || entity.Name != "root" ||
		entity.Kind != credentials.CredentialKindPrivateKey || entity.Username != "root" ||
		string(entity.EncryptedSecret) != "opaque-ciphertext" ||
		!entity.CreatedAt.Equal(created) || !entity.UpdatedAt.Equal(created) {
		t.Fatalf("unexpected SSHCredential entity: %#v", entity)
	}
	if credentials.CredentialKindPassword != "password" ||
		credentials.CredentialKindPrivateKey != "private_key" {
		t.Fatalf("credential kind values changed")
	}
}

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
