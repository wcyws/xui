package cert

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// CertificateInstallationsMetaKey is the Node-local metadata key containing
// the installation association and the latest persisted install result for
// each certificate profile.
const CertificateInstallationsMetaKey = "cert.installations"

const (
	installationStepRead       = "read"
	installationStepValidation = "validation"
	installationStepBackup     = "backup"
	installationStepInstall    = "install"
	installationStepPersist    = "persist"
)

// InstallCertificateInput describes one Node-local certificate installation.
// Candidate paths are read before either fixed target is changed.
type InstallCertificateInput struct {
	ProfileID             string
	ExpectedDomains       []string
	CertificatePath       string
	PrivateKeyPath        string
	TargetCertificatePath string
	TargetPrivateKeyPath  string
	Recovery              *InstallationRecovery
}

// InstallationRecovery is caller-owned state for one installation attempt.
// Backup files are kept on both success and failure for a later recovery
// owner. Callers must provide a fresh zero-valued instance for each attempt.
type InstallationRecovery struct {
	Certificate FileRecovery
	PrivateKey  FileRecovery
}

// FileRecovery describes the destination state observed by one attempt.
type FileRecovery struct {
	TargetPath string
	BackupPath string
	Existed    bool
	Mode       os.FileMode
	Replaced   bool
}

// CertificateInstallations is the complete JSON value stored under
// CertificateInstallationsMetaKey.
type CertificateInstallations map[string]CertificateInstallation

// CertificateInstallation associates one profile with its fixed destination
// paths and latest persisted installation result.
type CertificateInstallation struct {
	CertificatePath string             `json:"certificate_path"`
	PrivateKeyPath  string             `json:"private_key_path"`
	LastResult      InstallationResult `json:"last_result"`
}

// InstallationResult records only the file-install operation. It does not
// claim issuance, renewal, certificate loading, or readiness.
type InstallationResult struct {
	Stage       string    `json:"stage"`
	Outcome     string    `json:"outcome"`
	Time        time.Time `json:"time"`
	FailureStep string    `json:"failure_step,omitempty"`
}

// InstallationError identifies the operation stage that failed. RecordErr is
// populated only when persisting a failed attempt also fails; Unwrap exposes
// both causes to errors.Is/errors.As.
type InstallationError struct {
	Step      string
	Err       error
	RecordErr error
}

// Error implements error without including certificate or private-key bytes.
func (e *InstallationError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err == nil {
		if e.RecordErr == nil {
			return fmt.Sprintf("certificate installation %s failed", e.Step)
		}
		return fmt.Sprintf("certificate installation %s failed to record: %v", e.Step, e.RecordErr)
	}
	if e.RecordErr == nil {
		return fmt.Sprintf("certificate installation %s failed: %v", e.Step, e.Err)
	}
	return fmt.Sprintf("certificate installation %s failed: %v; recording failed: %v", e.Step, e.Err, e.RecordErr)
}

// Unwrap exposes the original operation cause and, when present, the failed
// result-recording cause.
func (e *InstallationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return errors.Join(e.Err, e.RecordErr)
}
