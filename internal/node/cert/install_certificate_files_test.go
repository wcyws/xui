package cert

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	statecore "github.com/wcyws/xui/internal/node/state/core"
)

func TestCertificateInstallerInstallsFullchainAndPersistsAcrossReopen(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test", "www.example.test")
	otherCertificatePEM, otherPrivateKeyPEM := certificateMaterial(t, "other.test")
	root := t.TempDir()
	candidateCertificate := filepath.Join(root, "candidate-fullchain.pem")
	candidateKey := filepath.Join(root, "candidate-key.pem")
	otherCandidateCertificate := filepath.Join(root, "other-candidate.pem")
	otherCandidateKey := filepath.Join(root, "other-key.pem")
	certificatePEM = bytes.TrimSuffix(certificatePEM, []byte("\n"))
	writeFile(t, candidateCertificate, certificatePEM, 0o644)
	writeFile(t, candidateKey, privateKeyPEM, 0o600)
	writeFile(t, otherCandidateCertificate, otherCertificatePEM, 0o644)
	writeFile(t, otherCandidateKey, otherPrivateKeyPEM, 0o600)

	targets := filepath.Join(root, "targets")
	if err := os.Mkdir(targets, 0o755); err != nil {
		t.Fatalf("Mkdir(%q): %v", targets, err)
	}
	certificateTarget := filepath.Join(targets, "server.crt")
	privateKeyTarget := filepath.Join(targets, "server.key")
	oldCertificate := []byte("old certificate")
	oldPrivateKey := []byte("old private key")
	writeFile(t, certificateTarget, oldCertificate, 0o640)
	writeFile(t, privateKeyTarget, oldPrivateKey, 0o640)

	otherTargets := filepath.Join(root, "other-targets")
	if err := os.Mkdir(otherTargets, 0o755); err != nil {
		t.Fatalf("Mkdir(%q): %v", otherTargets, err)
	}

	dbPath := filepath.Join(root, "state.db")
	db := openMigratedStateDB(t, dbPath)
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	recovery := &InstallationRecovery{}
	if err := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "main",
		ExpectedDomains:       []string{"example.test", "www.example.test"},
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        candidateKey,
		TargetCertificatePath: certificateTarget,
		TargetPrivateKeyPath:  privateKeyTarget,
		Recovery:              recovery,
	}); err != nil {
		t.Fatalf("InstallCertificateFiles(main): %v", err)
	}
	assertInstalledFiles(t, certificateTarget, privateKeyTarget, certificatePEM, privateKeyPEM)
	if !recovery.Certificate.Existed || !recovery.PrivateKey.Existed {
		t.Fatalf("recovery existed = %#v, want both destinations recorded", recovery)
	}
	if !recovery.Certificate.Replaced || !recovery.PrivateKey.Replaced {
		t.Fatalf("recovery replacement flags = %#v, want both true", recovery)
	}
	if recovery.Certificate.Mode.Perm() != 0o640 || recovery.PrivateKey.Mode.Perm() != 0o640 {
		t.Fatalf("recovery original modes = %o/%o, want 0640/0640", recovery.Certificate.Mode.Perm(), recovery.PrivateKey.Mode.Perm())
	}
	assertFileContents(t, recovery.Certificate.BackupPath, oldCertificate)
	assertFileContents(t, recovery.PrivateKey.BackupPath, oldPrivateKey)
	assertMode(t, recovery.Certificate.BackupPath, 0o600)
	assertMode(t, recovery.PrivateKey.BackupPath, 0o600)

	otherRecovery := &InstallationRecovery{}
	if err := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "other",
		ExpectedDomains:       []string{"other.test"},
		CertificatePath:       otherCandidateCertificate,
		PrivateKeyPath:        otherCandidateKey,
		TargetCertificatePath: filepath.Join(otherTargets, "other.crt"),
		TargetPrivateKeyPath:  filepath.Join(otherTargets, "other.key"),
		Recovery:              otherRecovery,
	}); err != nil {
		t.Fatalf("InstallCertificateFiles(other): %v", err)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("Close(): %v", err)
	}
	reopened := openMigratedStateDB(t, dbPath)
	defer reopened.Close()
	raw, err := statecore.NewMetaRepository(reopened).GetMeta(CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(%q) after reopen: %v", CertificateInstallationsMetaKey, err)
	}
	var installations CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		t.Fatalf("Unmarshal installations: %v", err)
	}
	if len(installations) != 2 {
		t.Fatalf("installation profiles = %d, want 2", len(installations))
	}
	for profile, wantPaths := range map[string][2]string{
		"main":  {certificateTarget, privateKeyTarget},
		"other": {filepath.Join(otherTargets, "other.crt"), filepath.Join(otherTargets, "other.key")},
	} {
		wantCertificate, wantKey := wantPaths[0], wantPaths[1]
		entry, ok := installations[profile]
		if !ok {
			t.Fatalf("missing profile %q in %#v", profile, installations)
		}
		if entry.CertificatePath != wantCertificate || entry.PrivateKeyPath != wantKey {
			t.Fatalf("profile %q paths = %#v, want %q/%q", profile, entry, wantCertificate, wantKey)
		}
		if entry.LastResult.Stage != installationStepInstall || entry.LastResult.Outcome != "success" {
			t.Fatalf("profile %q result = %#v, want install success", profile, entry.LastResult)
		}
		if entry.LastResult.Time.IsZero() || entry.LastResult.Time.Location() != time.UTC {
			t.Fatalf("profile %q result time = %#v, want non-zero UTC", profile, entry.LastResult.Time)
		}
	}
}

func TestCertificateInstallerRejectsMismatchedCandidateAndPreservesInstalledFiles(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test")
	_, wrongPrivateKeyPEM := certificateMaterial(t, "wrong.test")
	root := t.TempDir()
	candidateCertificate := filepath.Join(root, "candidate.pem")
	candidateKey := filepath.Join(root, "candidate.key")
	wrongKey := filepath.Join(root, "wrong.key")
	certificateTarget := filepath.Join(root, "installed.crt")
	privateKeyTarget := filepath.Join(root, "installed.key")
	writeFile(t, candidateCertificate, certificatePEM, 0o644)
	writeFile(t, candidateKey, privateKeyPEM, 0o600)
	writeFile(t, wrongKey, wrongPrivateKeyPEM, 0o600)

	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	if err := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "main",
		ExpectedDomains:       []string{"example.test"},
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        candidateKey,
		TargetCertificatePath: certificateTarget,
		TargetPrivateKeyPath:  privateKeyTarget,
		Recovery:              &InstallationRecovery{},
	}); err != nil {
		t.Fatalf("initial InstallCertificateFiles(): %v", err)
	}

	recovery := &InstallationRecovery{}
	installErr := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "main",
		ExpectedDomains:       []string{"example.test"},
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        wrongKey,
		TargetCertificatePath: certificateTarget,
		TargetPrivateKeyPath:  privateKeyTarget,
		Recovery:              recovery,
	})
	if installErr == nil {
		t.Fatal("mismatched candidate returned nil error")
	}
	var installationErr *InstallationError
	if !errors.As(installErr, &installationErr) || installationErr.Step != installationStepValidation {
		t.Fatalf("error = %T/%v, want validation InstallationError", installErr, installErr)
	}
	assertInstalledFiles(t, certificateTarget, privateKeyTarget, certificatePEM, privateKeyPEM)
	if recovery.Certificate.Replaced || recovery.PrivateKey.Replaced || recovery.Certificate.BackupPath != "" || recovery.PrivateKey.BackupPath != "" {
		t.Fatalf("invalid candidate changed recovery context: %#v", recovery)
	}

	raw, err := statecore.NewMetaRepository(db).GetMeta(CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(): %v", err)
	}
	var installations CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		t.Fatalf("Unmarshal installations: %v", err)
	}
	entry := installations["main"]
	if entry.CertificatePath != certificateTarget || entry.PrivateKeyPath != privateKeyTarget {
		t.Fatalf("failed profile paths = %#v, want existing association", entry)
	}
	if entry.LastResult.Outcome != "failed" || entry.LastResult.FailureStep != installationStepValidation {
		t.Fatalf("failed result = %#v, want validation failure", entry.LastResult)
	}
	if strings.Contains(installErr.Error(), string(privateKeyPEM)) {
		t.Fatal("installation error contains private-key bytes")
	}
}

func TestCertificateInstallerRejectsEmptyExpectedDomainsBeforeChangingFiles(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test")
	root := t.TempDir()
	candidateCertificate := filepath.Join(root, "candidate.pem")
	candidateKey := filepath.Join(root, "candidate.key")
	certificateTarget := filepath.Join(root, "installed.crt")
	privateKeyTarget := filepath.Join(root, "installed.key")
	oldCertificate := []byte("old certificate")
	oldPrivateKey := []byte("old private key")
	writeFile(t, candidateCertificate, certificatePEM, 0o644)
	writeFile(t, candidateKey, privateKeyPEM, 0o600)
	writeFile(t, certificateTarget, oldCertificate, 0o640)
	writeFile(t, privateKeyTarget, oldPrivateKey, 0o640)

	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	recovery := &InstallationRecovery{}
	err := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "missing-domains",
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        candidateKey,
		TargetCertificatePath: certificateTarget,
		TargetPrivateKeyPath:  privateKeyTarget,
		Recovery:              recovery,
	})
	if err == nil {
		t.Fatal("empty ExpectedDomains returned nil error")
	}
	var installationErr *InstallationError
	if !errors.As(err, &installationErr) || installationErr.Step != installationStepValidation {
		t.Fatalf("error = %T/%v, want validation InstallationError", err, err)
	}
	assertFileContents(t, certificateTarget, oldCertificate)
	assertFileContents(t, privateKeyTarget, oldPrivateKey)
	if *recovery != (InstallationRecovery{}) {
		t.Fatalf("empty ExpectedDomains changed recovery context: %#v", recovery)
	}
}

func TestCertificateInstallerRejectsDamagedOrMixedFullchainBeforeChangingFiles(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test")
	root := t.TempDir()
	candidateKey := filepath.Join(root, "candidate.key")
	certificateTarget := filepath.Join(root, "installed.crt")
	privateKeyTarget := filepath.Join(root, "installed.key")
	oldCertificate := []byte("old certificate")
	oldPrivateKey := []byte("old private key")
	writeFile(t, candidateKey, privateKeyPEM, 0o600)
	writeFile(t, certificateTarget, oldCertificate, 0o640)
	writeFile(t, privateKeyTarget, oldPrivateKey, 0o640)

	badCandidates := map[string][]byte{
		"damaged leading PEM":   append([]byte("-----BEGIN CERTIFICATE-----\n damaged\n-----END CERTIFICATE-----\n"), certificatePEM...),
		"damaged trailing PEM":  append(append([]byte(nil), certificatePEM...), []byte("-----BEGIN CERTIFICATE-----\n damaged\n-----END CERTIFICATE-----\n")...),
		"mixed private-key PEM": append(append([]byte(nil), certificatePEM...), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte("not a certificate")})...),
	}

	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	for name, badCertificatePEM := range badCandidates {
		t.Run(name, func(t *testing.T) {
			candidateCertificate := filepath.Join(root, strings.ReplaceAll(name, " ", "-")+".pem")
			writeFile(t, candidateCertificate, badCertificatePEM, 0o644)
			recovery := &InstallationRecovery{}
			err := installer.InstallCertificateFiles(InstallCertificateInput{
				ProfileID:             "damaged-fullchain-" + strings.ReplaceAll(name, " ", "-"),
				ExpectedDomains:       []string{"example.test"},
				CertificatePath:       candidateCertificate,
				PrivateKeyPath:        candidateKey,
				TargetCertificatePath: certificateTarget,
				TargetPrivateKeyPath:  privateKeyTarget,
				Recovery:              recovery,
			})
			if err == nil {
				t.Fatal("damaged or mixed fullchain returned nil error")
			}
			var installationErr *InstallationError
			if !errors.As(err, &installationErr) || installationErr.Step != installationStepValidation {
				t.Fatalf("error = %T/%v, want validation InstallationError", err, err)
			}
			assertFileContents(t, certificateTarget, oldCertificate)
			assertFileContents(t, privateKeyTarget, oldPrivateKey)
			if recovery.Certificate.Replaced || recovery.PrivateKey.Replaced || recovery.Certificate.BackupPath != "" || recovery.PrivateKey.BackupPath != "" {
				t.Fatalf("invalid fullchain changed recovery context: %#v", recovery)
			}
		})
	}
}

func TestCertificateInstallerFilesystemFailureKeepsBackupAndRecordsPartialAttempt(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test")
	root := t.TempDir()
	candidateCertificate := filepath.Join(root, "candidate.pem")
	candidateKey := filepath.Join(root, "candidate.key")
	writeFile(t, candidateCertificate, certificatePEM, 0o644)
	writeFile(t, candidateKey, privateKeyPEM, 0o600)
	targets := filepath.Join(root, "targets")
	if err := os.Mkdir(targets, 0o755); err != nil {
		t.Fatalf("Mkdir(%q): %v", targets, err)
	}
	certificateTarget := filepath.Join(targets, "server.crt")
	privateKeyTarget := filepath.Join(targets, "missing", "server.key")
	oldCertificate := []byte("old certificate")
	writeFile(t, certificateTarget, oldCertificate, 0o640)

	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	recovery := &InstallationRecovery{}
	err := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "filesystem-failure",
		ExpectedDomains:       []string{"example.test"},
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        candidateKey,
		TargetCertificatePath: certificateTarget,
		TargetPrivateKeyPath:  privateKeyTarget,
		Recovery:              recovery,
	})
	if err == nil {
		t.Fatal("filesystem failure returned nil error")
	}
	var installationErr *InstallationError
	if !errors.As(err, &installationErr) || installationErr.Step != installationStepInstall {
		t.Fatalf("error = %T/%v, want install InstallationError", err, err)
	}
	assertFileContents(t, certificateTarget, oldCertificate)
	if recovery.Certificate.Replaced || recovery.PrivateKey.Replaced {
		t.Fatalf("replacement flags = %#v, want both false", recovery)
	}
	if recovery.Certificate.BackupPath == "" {
		t.Fatalf("certificate recovery backup is empty: %#v", recovery)
	}
	assertFileContents(t, recovery.Certificate.BackupPath, oldCertificate)
	if _, statErr := os.Stat(privateKeyTarget); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("private-key target stat error = %v, want absent target", statErr)
	}

	raw, getErr := statecore.NewMetaRepository(db).GetMeta(CertificateInstallationsMetaKey)
	if getErr != nil {
		t.Fatalf("GetMeta(): %v", getErr)
	}
	var installations CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		t.Fatalf("Unmarshal installations: %v", err)
	}
	if installations["filesystem-failure"].LastResult.Outcome != "failed" {
		t.Fatalf("filesystem failure record = %#v, want failed", installations["filesystem-failure"])
	}
}

func TestCertificateInstallerSQLiteWriteFailureLeavesInstalledFilesAndNoFalseSuccess(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test")
	root := t.TempDir()
	candidateCertificate := filepath.Join(root, "candidate.pem")
	candidateKey := filepath.Join(root, "candidate.key")
	certificateTarget := filepath.Join(root, "installed.crt")
	privateKeyTarget := filepath.Join(root, "installed.key")
	oldCertificate := []byte("old certificate")
	oldPrivateKey := []byte("old private key")
	writeFile(t, candidateCertificate, certificatePEM, 0o644)
	writeFile(t, candidateKey, privateKeyPEM, 0o600)
	writeFile(t, certificateTarget, oldCertificate, 0o640)
	writeFile(t, privateKeyTarget, oldPrivateKey, 0o640)

	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	_, err := db.Exec(`
		CREATE TRIGGER fail_certificate_install_insert
		BEFORE INSERT ON node_meta
		BEGIN
			SELECT RAISE(ABORT, 'forced certificate install write failure');
		END`)
	if err != nil {
		t.Fatalf("CREATE TRIGGER: %v", err)
	}
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	recovery := &InstallationRecovery{}
	err = installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "db-failure",
		ExpectedDomains:       []string{"example.test"},
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        candidateKey,
		TargetCertificatePath: certificateTarget,
		TargetPrivateKeyPath:  privateKeyTarget,
		Recovery:              recovery,
	})
	if err == nil {
		t.Fatal("SQLite write failure returned nil error")
	}
	var installationErr *InstallationError
	if !errors.As(err, &installationErr) || installationErr.Step != installationStepPersist {
		t.Fatalf("error = %T/%v, want persist InstallationError", err, err)
	}
	if !strings.Contains(err.Error(), "forced certificate install write failure") {
		t.Fatalf("error = %v, want SQLite cause", err)
	}
	assertInstalledFiles(t, certificateTarget, privateKeyTarget, certificatePEM, privateKeyPEM)
	if !recovery.Certificate.Replaced || !recovery.PrivateKey.Replaced || recovery.Certificate.BackupPath == "" || recovery.PrivateKey.BackupPath == "" {
		t.Fatalf("recovery = %#v, want backups and both replacements", recovery)
	}
	if _, getErr := statecore.NewMetaRepository(db).GetMeta(CertificateInstallationsMetaKey); !errors.Is(getErr, derrors.ErrNotFound) {
		t.Fatalf("GetMeta() error = %v, want no false success record", getErr)
	}
}

func TestCertificateInstallerFailedResultPreservesOperationAndRecordCauses(t *testing.T) {
	certificatePEM, privateKeyPEM := certificateMaterial(t, "example.test")
	root := t.TempDir()
	candidateCertificate := filepath.Join(root, "candidate.pem")
	candidateKey := filepath.Join(root, "candidate.key")
	writeFile(t, candidateCertificate, certificatePEM, 0o644)
	writeFile(t, candidateKey, privateKeyPEM, 0o600)

	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	_, err := db.Exec(`
		CREATE TRIGGER fail_certificate_install_record
		BEFORE INSERT ON node_meta
		BEGIN
			SELECT RAISE(ABORT, 'forced failed-record write failure');
		END`)
	if err != nil {
		t.Fatalf("CREATE TRIGGER: %v", err)
	}
	installer := NewCertificateInstaller(statecore.NewMetaRepository(db))
	err = installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "bad-candidate",
		ExpectedDomains:       []string{"missing.example.test"},
		CertificatePath:       candidateCertificate,
		PrivateKeyPath:        candidateKey,
		TargetCertificatePath: filepath.Join(root, "installed.crt"),
		TargetPrivateKeyPath:  filepath.Join(root, "installed.key"),
		Recovery:              &InstallationRecovery{},
	})
	if err == nil {
		t.Fatal("failed result persistence failure returned nil error")
	}
	var installationErr *InstallationError
	if !errors.As(err, &installationErr) || installationErr.Step != installationStepValidation {
		t.Fatalf("error = %T/%v, want validation InstallationError", err, err)
	}
	if installationErr.Err == nil || installationErr.RecordErr == nil {
		t.Fatalf("InstallationError = %#v, want both operation and record causes", installationErr)
	}
	if !strings.Contains(err.Error(), "missing.example.test") || !strings.Contains(err.Error(), "forced failed-record write failure") {
		t.Fatalf("error = %v, want both causes", err)
	}
}

func openMigratedStateDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := statecore.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q): %v", path, err)
	}
	if _, err := statecore.MigrateStateDB(db); err != nil {
		db.Close()
		t.Fatalf("MigrateStateDB(%q): %v", path, err)
	}
	return db
}

func certificateMaterial(t *testing.T, domains ...string) ([]byte, []byte) {
	t.Helper()
	rootKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey(root): %v", err)
	}
	rootTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "XUI test root"},
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, rootTemplate, rootTemplate, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatalf("CreateCertificate(root): %v", err)
	}

	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey(leaf): %v", err)
	}
	leafTemplate := &x509.Certificate{
		SerialNumber:          big.NewInt(2),
		Subject:               pkix.Name{CommonName: domains[0]},
		DNSNames:              append([]string(nil), domains...),
		NotBefore:             time.Now().Add(-time.Minute),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, rootTemplate, &leafKey.PublicKey, rootKey)
	if err != nil {
		t.Fatalf("CreateCertificate(leaf): %v", err)
	}
	privateKeyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		t.Fatalf("MarshalECPrivateKey(): %v", err)
	}
	certificatePEM := append(
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER}),
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: rootDER})...,
	)
	return certificatePEM, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: privateKeyDER})
}

func writeFile(t *testing.T, path string, contents []byte, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, contents, mode); err != nil {
		t.Fatalf("WriteFile(%q): %v", path, err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("Chmod(%q): %v", path, err)
	}
}

func assertInstalledFiles(t *testing.T, certificatePath, privateKeyPath string, wantCertificate, wantPrivateKey []byte) {
	t.Helper()
	assertFileContents(t, certificatePath, wantCertificate)
	assertFileContents(t, privateKeyPath, wantPrivateKey)
	assertMode(t, certificatePath, 0o644)
	assertMode(t, privateKeyPath, 0o600)
}

func assertFileContents(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	if string(got) != string(want) {
		t.Fatalf("contents of %q differ", path)
	}
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat(%q): %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("mode of %q = %o, want %o", path, got, want)
	}
}
