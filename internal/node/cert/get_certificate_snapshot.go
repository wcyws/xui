package cert

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/state/core"
)

const (
	certificateSnapshotStepMeta   = "meta"
	certificateSnapshotStepDecode = "decode"
	certificateSnapshotStepRead   = "read"
	certificateSnapshotStepParse  = "parse"
)

// CertificateSnapshotReader reads the Node-local installation associations
// and the currently installed certificate files without changing either.
type CertificateSnapshotReader struct {
	meta *core.MetaRepository
}

// NewCertificateSnapshotReader binds the reader to the caller-owned Node
// metadata repository. The repository remains responsible for DB lifecycle.
func NewCertificateSnapshotReader(meta *core.MetaRepository) *CertificateSnapshotReader {
	return &CertificateSnapshotReader{meta: meta}
}

// GetCertificateSnapshot returns deterministic, all-or-nothing observations
// of the explicitly associated installed certificate paths. It reads Meta
// once and never reads the associated private-key paths.
func (r *CertificateSnapshotReader) GetCertificateSnapshot() ([]CertificateSnapshot, error) {
	raw, err := r.meta.GetMeta(CertificateInstallationsMetaKey)
	if err != nil {
		if errors.Is(err, derrors.ErrNotFound) {
			return make([]CertificateSnapshot, 0), nil
		}
		return nil, &CertificateSnapshotError{Step: certificateSnapshotStepMeta, Err: err}
	}

	var installations CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		return nil, &CertificateSnapshotError{
			Step: certificateSnapshotStepDecode,
			Err:  fmt.Errorf("decode certificate installations: %w", err),
		}
	}
	if len(installations) == 0 {
		return make([]CertificateSnapshot, 0), nil
	}

	profiles := make([]string, 0, len(installations))
	for profileID := range installations {
		profiles = append(profiles, profileID)
	}
	sort.Strings(profiles)

	snapshots := make([]CertificateSnapshot, 0, len(profiles))
	for _, profileID := range profiles {
		installation := installations[profileID]
		certificatePEM, err := os.ReadFile(installation.CertificatePath)
		if err != nil {
			return nil, &CertificateSnapshotError{
				ProfileID: profileID,
				Step:      certificateSnapshotStepRead,
				Err:       fmt.Errorf("read installed certificate: %w", err),
			}
		}

		certificates, err := parseCertificateChain(certificatePEM)
		if err != nil {
			return nil, &CertificateSnapshotError{
				ProfileID: profileID,
				Step:      certificateSnapshotStepParse,
				Err:       fmt.Errorf("parse installed certificate: %w", err),
			}
		}
		leaf := certificates[0]
		snapshots = append(snapshots, CertificateSnapshot{
			ProfileID:       profileID,
			CertificatePath: installation.CertificatePath,
			DNSNames:        append([]string(nil), leaf.DNSNames...),
			NotAfter:        leaf.NotAfter,
			LastResult:      installation.LastResult,
		})
	}

	return snapshots, nil
}
