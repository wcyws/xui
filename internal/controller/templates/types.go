package templates

import "time"

// Template is the PM15 persistence entity. The repository owns CreatedAt and
// UpdatedAt; callers provide the opaque ID, Name, and an opaque JSON payload
// that the store persists verbatim and never interprets.
type Template struct {
	ID        string
	Name      string
	Payload   []byte
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TemplateFilter is the PM15-owned filter seam for the template list read. It
// intentionally has no fields until a broader filter contract is frozen.
type TemplateFilter struct{}
