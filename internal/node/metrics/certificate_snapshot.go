package metrics

import "github.com/wcyws/xui/internal/node/cert"

// CertificateSnapshotProvider is the PM12 N09-F07 provider for the
// Node-local certificate snapshot.
type CertificateSnapshotProvider interface {
	GetCertificateSnapshot() ([]cert.CertificateSnapshot, error)
}

// CertificateSnapshotCollector collects the Node-local certificate snapshot
// through the injected N09-F07 provider.
type CertificateSnapshotCollector struct {
	provider CertificateSnapshotProvider
}

// NewCertificateSnapshotCollector binds the collector to an existing
// certificate snapshot provider.
func NewCertificateSnapshotCollector(provider CertificateSnapshotProvider) *CertificateSnapshotCollector {
	return &CertificateSnapshotCollector{provider: provider}
}

// CollectCertificateSnapshot returns the exact snapshot and error supplied by
// the provider.
func (c *CertificateSnapshotCollector) CollectCertificateSnapshot() ([]cert.CertificateSnapshot, error) {
	return c.provider.GetCertificateSnapshot()
}
