package credentials

import "time"

// CredentialView is the non-secret projection returned to credential callers.
// Its fields are the complete public display contract; persistence identity,
// username, ciphertext, and creation metadata remain in SSHCredential only.
type CredentialView struct {
	Name      string         `json:"name"`
	Type      CredentialKind `json:"type"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// MaskCredential projects an SSHCredential into its non-secret public view.
// It performs no validation, normalization, or mutation.
func MaskCredential(entity SSHCredential) CredentialView {
	return CredentialView{
		Name:      entity.Name,
		Type:      entity.Kind,
		UpdatedAt: entity.UpdatedAt,
	}
}
