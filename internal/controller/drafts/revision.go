package drafts

import "time"

// NodeRevision is one immutable typed snapshot of the source, identities, and
// compiled artifact produced by the same caller operation.
type NodeRevision struct {
	RevisionID string            `json:"revision_id"`
	Frozen     FrozenCompilation `json:"frozen"`
	CreatedAt  time.Time         `json:"created_at"`
}
