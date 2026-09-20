package cert

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/state/core"
)

// CertificateInstaller validates and installs Node-local certificate files,
// then records the factual install result in the Node metadata database.
type CertificateInstaller struct {
	meta *core.MetaRepository
}

// NewCertificateInstaller binds the installer to the caller-owned Node state
// metadata repository. The repository remains responsible for DB lifecycle.
func NewCertificateInstaller(meta *core.MetaRepository) *CertificateInstaller {
	return &CertificateInstaller{meta: meta}
}

// InstallCertificateFiles validates the candidate certificate/key pair,
// preserves destination recovery material, installs the pair, and persists
// the result for the requested profile. File replacement and metadata write
// are intentionally not one cross-medium atomic operation.
func (i *CertificateInstaller) InstallCertificateFiles(result InstallCertificateInput) error {
	if err := validateInstallationInput(result); err != nil {
		return &InstallationError{Step: installationStepValidation, Err: err}
	}
	if i == nil {
		return &InstallationError{Step: installationStepRead, Err: errors.New("certificate installer must not be nil")}
	}

	installations, err := i.readInstallations()
	if err != nil {
		return &InstallationError{Step: installationStepRead, Err: err}
	}

	if err := validateExistingPaths(installations, result); err != nil {
		return i.fail(result, installations, installationStepValidation, err)
	}

	certificatePEM, err := os.ReadFile(result.CertificatePath)
	if err != nil {
		return i.fail(result, installations, installationStepRead, fmt.Errorf("read certificate candidate: %w", err))
	}
	privateKeyPEM, err := os.ReadFile(result.PrivateKeyPath)
	if err != nil {
		return i.fail(result, installations, installationStepRead, fmt.Errorf("read private-key candidate: %w", err))
	}
	if err := validateCertificateMaterial(certificatePEM, privateKeyPEM, result.ExpectedDomains); err != nil {
		return i.fail(result, installations, installationStepValidation, err)
	}

	result.Recovery.Certificate.TargetPath = result.TargetCertificatePath
	result.Recovery.PrivateKey.TargetPath = result.TargetPrivateKeyPath
	if err := backupDestination(&result.Recovery.Certificate); err != nil {
		return i.fail(result, installations, installationStepBackup, err)
	}
	if err := backupDestination(&result.Recovery.PrivateKey); err != nil {
		return i.fail(result, installations, installationStepBackup, err)
	}

	certificateStage, err := stageFile(result.TargetCertificatePath, certificatePEM, 0o644)
	if err != nil {
		return i.fail(result, installations, installationStepInstall, err)
	}
	privateKeyStage, err := stageFile(result.TargetPrivateKeyPath, privateKeyPEM, 0o600)
	if err != nil {
		_ = os.Remove(certificateStage)
		return i.fail(result, installations, installationStepInstall, err)
	}

	if err := os.Rename(certificateStage, result.TargetCertificatePath); err != nil {
		_ = os.Remove(certificateStage)
		_ = os.Remove(privateKeyStage)
		return i.fail(result, installations, installationStepInstall, fmt.Errorf("replace certificate destination: %w", err))
	}
	result.Recovery.Certificate.Replaced = true
	if err := os.Rename(privateKeyStage, result.TargetPrivateKeyPath); err != nil {
		_ = os.Remove(privateKeyStage)
		return i.fail(result, installations, installationStepInstall, fmt.Errorf("replace private-key destination: %w", err))
	}
	result.Recovery.PrivateKey.Replaced = true

	entry := installations[result.ProfileID]
	entry.CertificatePath = result.TargetCertificatePath
	entry.PrivateKeyPath = result.TargetPrivateKeyPath
	entry.LastResult = InstallationResult{
		Stage:   installationStepInstall,
		Outcome: "success",
		Time:    time.Now().UTC(),
	}
	installations[result.ProfileID] = entry
	if err := i.persistInstallations(installations); err != nil {
		return &InstallationError{Step: installationStepPersist, Err: err}
	}
	return nil
}

func validateInstallationInput(result InstallCertificateInput) error {
	if strings.TrimSpace(result.ProfileID) == "" {
		return errors.New("profile ID must not be blank")
	}
	if len(result.ExpectedDomains) == 0 {
		return errors.New("expected domains must not be empty")
	}
	for _, domain := range result.ExpectedDomains {
		if strings.TrimSpace(domain) == "" {
			return errors.New("expected domains must not contain blank values")
		}
	}
	if strings.TrimSpace(result.CertificatePath) == "" || strings.TrimSpace(result.PrivateKeyPath) == "" {
		return errors.New("candidate paths must not be blank")
	}
	if strings.TrimSpace(result.TargetCertificatePath) == "" || strings.TrimSpace(result.TargetPrivateKeyPath) == "" {
		return errors.New("target paths must not be blank")
	}
	if filepath.Clean(result.TargetCertificatePath) == filepath.Clean(result.TargetPrivateKeyPath) {
		return errors.New("certificate and private-key targets must be distinct")
	}
	if result.Recovery == nil {
		return errors.New("installation recovery must not be nil")
	}
	if *result.Recovery != (InstallationRecovery{}) {
		return errors.New("installation recovery must be fresh")
	}
	return nil
}

func validateExistingPaths(installations CertificateInstallations, result InstallCertificateInput) error {
	entry, ok := installations[result.ProfileID]
	if !ok {
		return nil
	}
	if entry.CertificatePath != "" && filepath.Clean(entry.CertificatePath) != filepath.Clean(result.TargetCertificatePath) {
		return errors.New("certificate target conflicts with the existing profile association")
	}
	if entry.PrivateKeyPath != "" && filepath.Clean(entry.PrivateKeyPath) != filepath.Clean(result.TargetPrivateKeyPath) {
		return errors.New("private-key target conflicts with the existing profile association")
	}
	return nil
}

func (i *CertificateInstaller) readInstallations() (CertificateInstallations, error) {
	if i.meta == nil {
		return nil, errors.New("metadata repository must not be nil")
	}
	raw, err := i.meta.GetMeta(CertificateInstallationsMetaKey)
	if err != nil {
		if errors.Is(err, derrors.ErrNotFound) {
			return make(CertificateInstallations), nil
		}
		return nil, err
	}

	installations := make(CertificateInstallations)
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		return nil, fmt.Errorf("decode certificate installations: %w", err)
	}
	if installations == nil {
		installations = make(CertificateInstallations)
	}
	return installations, nil
}

func (i *CertificateInstaller) persistInstallations(installations CertificateInstallations) error {
	encoded, err := json.Marshal(installations)
	if err != nil {
		return fmt.Errorf("encode certificate installations: %w", err)
	}
	return i.meta.SetMeta(CertificateInstallationsMetaKey, string(encoded))
}

func (i *CertificateInstaller) fail(result InstallCertificateInput, installations CertificateInstallations, step string, cause error) error {
	entry, ok := installations[result.ProfileID]
	if !ok {
		entry = CertificateInstallation{
			CertificatePath: result.TargetCertificatePath,
			PrivateKeyPath:  result.TargetPrivateKeyPath,
		}
	}
	entry.LastResult = InstallationResult{
		Stage:       installationStepInstall,
		Outcome:     "failed",
		Time:        time.Now().UTC(),
		FailureStep: step,
	}
	installations[result.ProfileID] = entry

	return &InstallationError{
		Step:      step,
		Err:       cause,
		RecordErr: i.persistInstallations(installations),
	}
}

func validateCertificateMaterial(certificatePEM, privateKeyPEM []byte, expectedDomains []string) error {
	if _, err := tls.X509KeyPair(certificatePEM, privateKeyPEM); err != nil {
		return fmt.Errorf("certificate and private key do not match: %w", err)
	}

	certificates, err := parseCertificateChain(certificatePEM)
	if err != nil {
		return err
	}
	leaf := certificates[0]
	for _, domain := range expectedDomains {
		if err := leaf.VerifyHostname(domain); err != nil {
			return fmt.Errorf("certificate does not cover expected domain %q: %w", domain, err)
		}
	}
	return nil
}

func parseCertificateChain(certificatePEM []byte) ([]*x509.Certificate, error) {
	var certificates []*x509.Certificate
	rest := certificatePEM
	for {
		trimmed := bytes.TrimLeftFunc(rest, unicode.IsSpace)
		if len(trimmed) == 0 {
			break
		}
		if !bytes.HasPrefix(trimmed, []byte("-----BEGIN CERTIFICATE-----")) {
			return nil, errors.New("certificate candidate contains non-certificate PEM data")
		}
		beginLineEnd := bytes.IndexByte(trimmed, '\n')
		if beginLineEnd < 0 || string(bytes.TrimSuffix(trimmed[:beginLineEnd], []byte{'\r'})) != "-----BEGIN CERTIFICATE-----" {
			return nil, errors.New("certificate candidate contains an invalid certificate PEM block")
		}

		const endMarker = "-----END CERTIFICATE-----"
		cursor := beginLineEnd + 1
		blockEnd := 0
		nextStart := 0
		for cursor <= len(trimmed) {
			lineEnd := bytes.IndexByte(trimmed[cursor:], '\n')
			if lineEnd < 0 {
				lineEnd = len(trimmed)
			} else {
				lineEnd += cursor
			}
			line := bytes.TrimSuffix(trimmed[cursor:lineEnd], []byte{'\r'})
			if bytes.HasPrefix(line, []byte("-----BEGIN ")) {
				return nil, errors.New("certificate candidate contains a nested PEM block")
			}
			if bytes.HasPrefix(line, []byte("-----END ")) && string(line) != endMarker {
				return nil, errors.New("certificate candidate contains an invalid PEM end block")
			}
			if string(line) == endMarker {
				blockEnd = lineEnd
				if lineEnd < len(trimmed) {
					nextStart = lineEnd + 1
				}
				break
			}
			if lineEnd == len(trimmed) {
				break
			}
			cursor = lineEnd + 1
		}
		if blockEnd == 0 {
			return nil, errors.New("certificate candidate contains an unterminated certificate PEM block")
		}

		block, blockRest := pem.Decode(trimmed[:blockEnd])
		if block == nil || len(blockRest) != 0 || block.Type != "CERTIFICATE" {
			return nil, errors.New("certificate candidate contains an invalid certificate PEM block")
		}
		certificate, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse certificate chain: %w", err)
		}
		if len(certificate.Raw) != len(block.Bytes) {
			return nil, errors.New("certificate candidate contains trailing certificate data")
		}
		certificates = append(certificates, certificate)
		rest = trimmed[nextStart:]
	}
	if len(certificates) == 0 {
		return nil, errors.New("certificate candidate contains no certificate PEM block")
	}
	return certificates, nil
}

func backupDestination(recovery *FileRecovery) error {
	info, err := os.Lstat(recovery.TargetPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect existing destination: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("existing destination is not a regular file")
	}

	recovery.Existed = true
	recovery.Mode = info.Mode()
	contents, err := os.ReadFile(recovery.TargetPath)
	if err != nil {
		return fmt.Errorf("read existing destination: %w", err)
	}
	backupPath, err := createProtectedBackup(recovery.TargetPath, contents)
	if err != nil {
		return fmt.Errorf("create destination recovery backup: %w", err)
	}
	recovery.BackupPath = backupPath
	return nil
}

func createProtectedBackup(target string, contents []byte) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".xui-recovery-*")
	if err != nil {
		return "", err
	}
	path := file.Name()
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(path)
		}
	}()

	if err := file.Chmod(0o600); err != nil {
		_ = file.Close()
		return "", err
	}
	if _, err := file.Write(contents); err != nil {
		_ = file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	keep = true
	return path, nil
}

func stageFile(target string, contents []byte, mode os.FileMode) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".xui-install-*")
	if err != nil {
		return "", fmt.Errorf("stage file: %w", err)
	}
	path := file.Name()
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(path)
		}
	}()

	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		return "", fmt.Errorf("set staged file mode: %w", err)
	}
	if _, err := file.Write(contents); err != nil {
		_ = file.Close()
		return "", fmt.Errorf("write staged file: %w", err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close staged file: %w", err)
	}
	keep = true
	return path, nil
}
