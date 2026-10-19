package certificates

import "time"

// CloudflareProvider is the PM12-owned persistence entity for a Cloudflare DNS
// provider. Payload is opaque JSON (token/zone) the repository persists without
// parsing and never logs. The repository owns CreatedAt and UpdatedAt; callers
// provide only the ID, Name, and opaque Payload.
type CloudflareProvider struct {
	ID        string
	Name      string
	Payload   []byte // opaque JSON: token/zone
	CreatedAt time.Time
	UpdatedAt time.Time
}
