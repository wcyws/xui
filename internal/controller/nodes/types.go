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

// NodeSummary is the persisted, non-status view returned by the Node list
// service. It intentionally contains no online, health, latency, region,
// Xray-version, or Snapshot data.
type NodeSummary struct {
	ID           string
	Alias        string
	Host         string
	SSHPort      int
	CredentialID string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NodeFilter is the PM02-owned filter seam for the scheduler's all-node read.
// It intentionally has no fields until a broader filter contract is frozen.
type NodeFilter struct{}
