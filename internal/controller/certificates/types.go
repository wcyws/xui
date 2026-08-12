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

// Hostname is the PM12-owned persistence entity for a Cloudflare hostname bound
// to a CloudflareProvider. Payload is opaque JSON the repository persists
// without parsing and never logs. ProviderID is the relationship to a
// CloudflareProvider; the repository does not validate its existence. The
// repository owns CreatedAt and UpdatedAt; callers provide only the ID,
// ProviderID, and opaque Payload.
type Hostname struct {
	ID         string
	ProviderID string
	Payload    []byte // opaque JSON
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// HostnameFilter is the PM12 hostname list filter seam; it currently carries no
// fields and awaits a frozen filter contract. The repository accepts it today so
// callers depend on the ListHostnames signature rather than an unstructured
// argument list, allowing filtering to be added without breaking the call site.
type HostnameFilter struct{}

// CertificateProfile is the PM12-owned persistence entity for a certificate
// profile. Payload is opaque JSON (hostname/CA/mode/path) the repository
// persists without parsing and never logs. The repository owns CreatedAt and
// UpdatedAt; callers provide only the ID, Name, and opaque Payload.
type CertificateProfile struct {
	ID        string
	Name      string
	Payload   []byte // opaque JSON: hostname/CA/mode/path
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CertificateProfileFilter is the PM12 certificate profile list filter seam; it
// currently carries no fields and awaits a frozen filter contract. The
// repository accepts it today so callers depend on the ListProfiles signature
// rather than an unstructured argument list, allowing filtering to be added
// without breaking the call site.
type CertificateProfileFilter struct{}
