package nodes

import "time"

// The displayed connection fields are preconditions. The dial target and login
// user always come from the persisted Node and Credential.
type EditAuthInput struct {
	TrustVersion        string    `json:"trust_version,omitempty"`
	Host                string    `json:"host"`
	Port                int       `json:"ssh_port"`
	CredentialID        string    `json:"credential_id"`
	CredentialUpdatedAt time.Time `json:"credential_updated_at"`
	Password            string    `json:"password,omitempty"`
}

type EditAuthCheck struct {
	Source string `json:"source"`
	Method string `json:"method"`
	Status string `json:"status"`
}
