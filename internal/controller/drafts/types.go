package drafts

import "time"

// Draft is the mutable configuration draft owned by PM17 for each Node. The
// repository owns CreatedAt and UpdatedAt; Payload is opaque JSON, defaulting
// to []byte("{}") when GetOrCreate creates a new row.
type Draft struct {
	NodeID    string
	Payload   []byte
	CreatedAt time.Time
	UpdatedAt time.Time
	// LastAppliedRevisionID is the revision_id most recently applied to this
	// draft. An empty string means no revision has been applied yet; a NULL
	// database value is read back as the empty string.
	LastAppliedRevisionID string
}

// Revision is an immutable historical snapshot of one Node Draft. The
// repository owns CreatedAt; the caller provides revision_id, node_id,
// revision_number, and an opaque payload.
type Revision struct {
	RevisionID     string
	NodeID         string
	RevisionNumber int
	Payload        []byte
	CreatedAt      time.Time
}
