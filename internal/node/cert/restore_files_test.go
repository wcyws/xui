package cert

import (
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/node/state/core"
)

func TestRestoreThisInstallKeepsOriginalBytesAndModes(t *testing.T) {
	root := t.TempDir()
	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	oldPEM, oldKey := certificateMaterial(t, "cedar.invalid")
	newPEM, newKey := certificateMaterial(t, "cedar.invalid")
	crt, key := filepath.Join(root, "fullchain.pem"), filepath.Join(root, "key.pem")
	writeFile(t, crt, oldPEM, 0640)
	writeFile(t, key, oldKey, 0600)
	candidate, candidateKey := filepath.Join(root, "candidate.pem"), filepath.Join(root, "candidate.key")
	writeFile(t, candidate, newPEM, 0600)
	writeFile(t, candidateKey, newKey, 0600)
	var recovery InstallationRecovery
	if err := NewCertificateInstaller(core.NewMetaRepository(db)).InstallCertificateFiles(InstallCertificateInput{ProfileID: "cedar", ExpectedDomains: []string{"cedar.invalid"}, CertificatePath: candidate, PrivateKeyPath: candidateKey, TargetCertificatePath: crt, TargetPrivateKeyPath: key, Recovery: &recovery}); err != nil {
		t.Fatal(err)
	}
	if err := RestoreInstallationFiles(recovery); err != nil {
		t.Fatal(err)
	}
	assertFileContents(t, crt, oldPEM)
	assertFileContents(t, key, oldKey)
	assertMode(t, crt, 0640)
	assertMode(t, key, 0600)
	// The factual F05 install record is intentionally not rewritten by file
	// recovery: its independent enclosing operation reports the later failure.
	view, err := NewCertificateSnapshotReader(core.NewMetaRepository(db)).GetCertificateSnapshot()
	if err != nil || len(view) != 1 || view[0].LastResult.Outcome != "success" {
		t.Fatal(view, err)
	}
}
