package relay

import "time"

// RelayLink is the PM11 persistence entity for an encrypted relay hop. Payload
// is opaque JSON owned by the caller; the repository stores it without
// interpretation. The repository owns CreatedAt and UpdatedAt; callers provide
// the opaque ID, the source and landing node identifiers, and the payload.
type RelayLink struct {
	ID            string
	SourceNodeID  string
	LandingNodeID string
	Payload       []byte
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
