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
}
