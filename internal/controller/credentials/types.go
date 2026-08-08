package credentials

import "time"

// CredentialKind identifies the authentication material persisted for an SSH
// credential. The repository accepts only these two values.
type CredentialKind string

const (
	CredentialKindPassword   CredentialKind = "password"
	CredentialKindPrivateKey CredentialKind = "private_key"
)

// SSHCredential is the persistence entity owned by the PM02 credential
// repository. EncryptedSecret is opaque ciphertext produced by SecretCodec;
// it is never plaintext authentication material.
type SSHCredential struct {
	ID              string
	Name            string
	Kind            CredentialKind
	Username        string
	EncryptedSecret []byte
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// CredentialRef identifies a credential without carrying repository details
// or stored secret bytes. C04-F04 ResolveAuth will use it to load and decode a
// credential before handing only AuthMaterial to the SSH transport boundary.
type CredentialRef struct {
	ID string
}

// AuthMaterial is the in-memory authentication material consumed by PM03's
// SSH transport. The future C04-F04 resolver populates Username and exactly one
// of Password or PrivateKey; this type deliberately has no repository handle,
// ciphertext, persistence metadata, or transport connection state.
//
// Password and PrivateKey are sensitive byte slices. Callers must not log or
// persist them and should clear them when their ownership period ends.
type AuthMaterial struct {
	Username   string
	Password   []byte
	PrivateKey []byte
}
