package nodes

import "time"

// Node is the minimal Controller persistence entity owned by PM02. The
// repository owns CreatedAt and UpdatedAt; callers provide the opaque ID and
// the node's connection metadata.
type Node struct {
	ID           string
	Alias        string
	Host         string
	SSHPort      int
	CredentialID string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
