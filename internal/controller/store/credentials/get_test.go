package credentials_test

import (
	"context"
	"testing"

	"github.com/wcyws/xui/internal/controller/credentials"
	storecore "github.com/wcyws/xui/internal/controller/store/core"
	storecredentials "github.com/wcyws/xui/internal/controller/store/credentials"
)

func TestCredentialRepositoryGetReadsExistingCredential(t *testing.T) {
	db, _ := openCredentialDB(t)
	defer db.Close()

	repo := storecredentials.NewRepository(db, nil)
	want := credentials.SSHCredential{
		ID:              "credential-get-red",
		Name:            "red",
		Kind:            credentials.CredentialKindPassword,
		Username:        "root",
		EncryptedSecret: []byte("opaque-ciphertext"),
	}
	if _, err := storecredentials.NewRepository(db, storecore.NewTransactor(db)).Create(context.Background(), want); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.Get(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != want.ID {
		t.Fatalf("Get() ID = %q, want %q", got.ID, want.ID)
	}
}
