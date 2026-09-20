package cert

import (
	"fmt"
	"time"
)

// CertificateSnapshot is the read-only observation of one installed
// certificate profile. Certificate facts come from the current installed PEM;
// LastResult comes from the persisted installation record.
type CertificateSnapshot struct {
	ProfileID       string             `json:"profile_id"`
	CertificatePath string             `json:"certificate_path"`
	DNSNames        []string           `json:"dns_names"`
	NotAfter        time.Time          `json:"not_after"`
	LastResult      InstallationResult `json:"last_result"`
}

// CertificateSnapshotError identifies the profile and read stage that
// prevented a complete snapshot. Err preserves the underlying cause.
type CertificateSnapshotError struct {
	ProfileID string
	Step      string
	Err       error
}

// Error implements error.
func (e *CertificateSnapshotError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.ProfileID == "" {
		return fmt.Sprintf("certificate snapshot %s failed: %v", e.Step, e.Err)
	}
	return fmt.Sprintf("certificate snapshot for profile %q %s failed: %v", e.ProfileID, e.Step, e.Err)
}

// Unwrap exposes the original metadata, decode, file, or PEM cause.
func (e *CertificateSnapshotError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}
