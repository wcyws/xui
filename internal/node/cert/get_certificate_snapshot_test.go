package cert

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	statecore "github.com/wcyws/xui/internal/node/state/core"
)

type installedSnapshotMaterial struct {
	certificatePath string
	privateKeyPath  string
	dnsNames        []string
	notAfter        time.Time
}

func TestCertificateSnapshotReaderReadsRealF05InstallationsInProfileOrder(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db := openMigratedStateDB(t, dbPath)
	defer db.Close()
	db.SetMaxOpenConns(1)

	meta := statecore.NewMetaRepository(db)
	installer := NewCertificateInstaller(meta)
	zeta := installSnapshotProfile(t, installer, "zeta", "zeta.example.test", "www.zeta.example.test")
	alpha := installSnapshotProfile(t, installer, "alpha", "alpha.example.test")
	persisted := readSnapshotInstallations(t, meta)

	reader := NewCertificateSnapshotReader(meta)
	snapshots, err := reader.GetCertificateSnapshot()
	if err != nil {
		t.Fatalf("GetCertificateSnapshot(): %v", err)
	}
	if snapshots == nil {
		t.Fatal("GetCertificateSnapshot() returned nil slice for installed profiles")
	}

	wantProfiles := []struct {
		profile  string
		material installedSnapshotMaterial
	}{
		{profile: "alpha", material: alpha},
		{profile: "zeta", material: zeta},
	}
	if len(snapshots) != len(wantProfiles) {
		t.Fatalf("snapshot count = %d, want %d", len(snapshots), len(wantProfiles))
	}
	for index, want := range wantProfiles {
		got := snapshots[index]
		if got.ProfileID != want.profile {
			t.Fatalf("snapshot[%d].ProfileID = %q, want %q", index, got.ProfileID, want.profile)
		}
		if got.CertificatePath != want.material.certificatePath {
			t.Fatalf("snapshot[%d].CertificatePath = %q, want %q", index, got.CertificatePath, want.material.certificatePath)
		}
		if !reflect.DeepEqual(got.DNSNames, want.material.dnsNames) {
			t.Fatalf("snapshot[%d].DNSNames = %#v, want %#v", index, got.DNSNames, want.material.dnsNames)
		}
		if !got.NotAfter.Equal(want.material.notAfter) {
			t.Fatalf("snapshot[%d].NotAfter = %s, want %s", index, got.NotAfter, want.material.notAfter)
		}
		if !reflect.DeepEqual(got.LastResult, persisted[want.profile].LastResult) {
			t.Fatalf("snapshot[%d].LastResult = %#v, want persisted %#v", index, got.LastResult, persisted[want.profile].LastResult)
		}
		if got.LastResult.Time.IsZero() {
			t.Fatalf("snapshot[%d].LastResult.Time is zero", index)
		}

		encoded, err := json.Marshal(got)
		if err != nil {
			t.Fatalf("json.Marshal(snapshot[%d]): %v", index, err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(encoded, &fields); err != nil {
			t.Fatalf("json.Unmarshal(snapshot[%d]): %v", index, err)
		}
		for _, field := range []string{"profile_id", "certificate_path", "dns_names", "not_after", "last_result"} {
			if _, ok := fields[field]; !ok {
				t.Fatalf("snapshot[%d] JSON missing snake_case field %q: %s", index, field, encoded)
			}
		}
	}

	if err := os.Chmod(zeta.privateKeyPath, 0); err != nil {
		t.Fatalf("Chmod(private key): %v", err)
	}
	withoutPrivateKeyRead, err := reader.GetCertificateSnapshot()
	if err != nil {
		t.Fatalf("GetCertificateSnapshot() with unreadable private key: %v", err)
	}
	if len(withoutPrivateKeyRead) != 2 {
		t.Fatalf("snapshot count with unreadable private key = %d, want 2", len(withoutPrivateKeyRead))
	}

	if err := db.Close(); err != nil {
		t.Fatalf("Close(): %v", err)
	}
	reopened := openMigratedStateDB(t, dbPath)
	defer reopened.Close()
	reopened.SetMaxOpenConns(1)
	reopenedReader := NewCertificateSnapshotReader(statecore.NewMetaRepository(reopened))
	afterReopen, err := reopenedReader.GetCertificateSnapshot()
	if err != nil {
		t.Fatalf("GetCertificateSnapshot() after reopen: %v", err)
	}
	if !reflect.DeepEqual(withoutPrivateKeyRead, afterReopen) {
		t.Fatalf("snapshot after reopen = %#v, want %#v", afterReopen, withoutPrivateKeyRead)
	}
	if _, err := reopened.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("PRAGMA query_only: %v", err)
	}
	readOnlySnapshot, err := reopenedReader.GetCertificateSnapshot()
	if err != nil {
		t.Fatalf("GetCertificateSnapshot() on read-only DB: %v", err)
	}
	if !reflect.DeepEqual(readOnlySnapshot, afterReopen) {
		t.Fatalf("read-only snapshot = %#v, want %#v", readOnlySnapshot, afterReopen)
	}
}

func TestCertificateSnapshotReaderReturnsNonNilEmptySliceWithoutRecordOrWithEmptyMap(t *testing.T) {
	for _, test := range []struct {
		name      string
		seedEmpty bool
	}{
		{name: "missing metadata"},
		{name: "empty metadata map", seedEmpty: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
			defer db.Close()
			meta := statecore.NewMetaRepository(db)
			if test.seedEmpty {
				if err := meta.SetMeta(CertificateInstallationsMetaKey, "{}"); err != nil {
					t.Fatalf("seed empty metadata map: %v", err)
				}
			}

			snapshots, err := NewCertificateSnapshotReader(meta).GetCertificateSnapshot()
			if err != nil {
				t.Fatalf("GetCertificateSnapshot(): %v", err)
			}
			if snapshots == nil {
				t.Fatal("GetCertificateSnapshot() returned nil slice")
			}
			if len(snapshots) != 0 {
				t.Fatalf("snapshot count = %d, want 0", len(snapshots))
			}
		})
	}
}

func TestCertificateSnapshotReaderReportsFirstFailedInstallationWithoutTarget(t *testing.T) {
	root := t.TempDir()
	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	meta := statecore.NewMetaRepository(db)
	installer := NewCertificateInstaller(meta)
	targetCertificatePath := filepath.Join(root, "installed", "server.crt")
	targetPrivateKeyPath := filepath.Join(root, "installed", "server.key")

	installErr := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             "first-failure",
		ExpectedDomains:       []string{"first-failure.example.test"},
		CertificatePath:       filepath.Join(root, "missing-candidate.pem"),
		PrivateKeyPath:        filepath.Join(root, "missing-candidate.key"),
		TargetCertificatePath: targetCertificatePath,
		TargetPrivateKeyPath:  targetPrivateKeyPath,
		Recovery:              &InstallationRecovery{},
	})
	if installErr == nil {
		t.Fatal("InstallCertificateFiles() returned nil for missing candidate")
	}
	persisted := readSnapshotInstallations(t, meta)["first-failure"]
	if persisted.CertificatePath != targetCertificatePath || persisted.PrivateKeyPath != targetPrivateKeyPath {
		t.Fatalf("failed installation association = %#v, want target paths", persisted)
	}
	if persisted.LastResult.Outcome != "failed" {
		t.Fatalf("failed installation result = %#v, want failed", persisted.LastResult)
	}

	snapshots, err := NewCertificateSnapshotReader(meta).GetCertificateSnapshot()
	if snapshots != nil {
		t.Fatalf("GetCertificateSnapshot() snapshots = %#v, want nil on missing target", snapshots)
	}
	snapshotErr := requireCertificateSnapshotError(t, err, "first-failure", "read")
	if !errors.Is(snapshotErr, os.ErrNotExist) {
		t.Fatalf("snapshot error = %v, want os.ErrNotExist cause", snapshotErr)
	}
}

func TestCertificateSnapshotReaderDoesNotTrustOldSuccessWhenCurrentPEMIsUnavailable(t *testing.T) {
	for _, test := range []struct {
		name   string
		modify func(*testing.T, string)
		step   string
	}{
		{
			name: "missing PEM",
			modify: func(t *testing.T, path string) {
				if err := os.Remove(path); err != nil {
					t.Fatalf("Remove(%q): %v", path, err)
				}
			},
			step: "read",
		},
		{
			name: "corrupt PEM",
			modify: func(t *testing.T, path string) {
				if err := os.WriteFile(path, []byte("not a certificate"), 0o644); err != nil {
					t.Fatalf("WriteFile(%q): %v", path, err)
				}
			},
			step: "parse",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
			defer db.Close()
			meta := statecore.NewMetaRepository(db)
			material := installSnapshotProfile(t, NewCertificateInstaller(meta), "old-success", "old-success.example.test")
			before := readSnapshotMetaRaw(t, meta)
			test.modify(t, material.certificatePath)

			snapshots, err := NewCertificateSnapshotReader(meta).GetCertificateSnapshot()
			if snapshots != nil {
				t.Fatalf("GetCertificateSnapshot() snapshots = %#v, want nil", snapshots)
			}
			requireCertificateSnapshotError(t, err, "old-success", test.step)
			if after := readSnapshotMetaRaw(t, meta); after != before {
				t.Fatalf("metadata changed while reading unavailable PEM: before %q, after %q", before, after)
			}
		})
	}
}

func TestCertificateSnapshotReaderReturnsNoPartialSnapshotOnLaterProfileFailure(t *testing.T) {
	root := t.TempDir()
	db := openMigratedStateDB(t, filepath.Join(root, "state.db"))
	defer db.Close()
	meta := statecore.NewMetaRepository(db)
	installer := NewCertificateInstaller(meta)
	installSnapshotProfile(t, installer, "good", "good.example.test")
	later := installSnapshotProfile(t, installer, "later", "later.example.test")
	if err := os.WriteFile(later.certificatePath, []byte("corrupt"), 0o644); err != nil {
		t.Fatalf("WriteFile(%q): %v", later.certificatePath, err)
	}

	snapshots, err := NewCertificateSnapshotReader(meta).GetCertificateSnapshot()
	if snapshots != nil {
		t.Fatalf("GetCertificateSnapshot() snapshots = %#v, want nil", snapshots)
	}
	requireCertificateSnapshotError(t, err, "later", "parse")
}

func TestCertificateSnapshotReaderReturnsMetaAndDecodeErrors(t *testing.T) {
	t.Run("decode", func(t *testing.T) {
		db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
		defer db.Close()
		meta := statecore.NewMetaRepository(db)
		if err := meta.SetMeta(CertificateInstallationsMetaKey, "not json"); err != nil {
			t.Fatalf("seed malformed metadata: %v", err)
		}

		snapshots, err := NewCertificateSnapshotReader(meta).GetCertificateSnapshot()
		if snapshots != nil {
			t.Fatalf("GetCertificateSnapshot() snapshots = %#v, want nil", snapshots)
		}
		requireCertificateSnapshotError(t, err, "", "decode")
	})

	t.Run("database failure", func(t *testing.T) {
		db := openMigratedStateDB(t, filepath.Join(t.TempDir(), "state.db"))
		meta := statecore.NewMetaRepository(db)
		reader := NewCertificateSnapshotReader(meta)
		if err := db.Close(); err != nil {
			t.Fatalf("Close(): %v", err)
		}

		snapshots, err := reader.GetCertificateSnapshot()
		if snapshots != nil {
			t.Fatalf("GetCertificateSnapshot() snapshots = %#v, want nil", snapshots)
		}
		requireCertificateSnapshotError(t, err, "", "meta")
	})
}

func installSnapshotProfile(t *testing.T, installer *CertificateInstaller, profile string, domains ...string) installedSnapshotMaterial {
	t.Helper()
	certificatePEM, privateKeyPEM := certificateMaterial(t, domains...)
	certificates, err := parseCertificateChain(certificatePEM)
	if err != nil {
		t.Fatalf("parse test certificate chain: %v", err)
	}
	root := t.TempDir()
	candidateCertificatePath := filepath.Join(root, "candidate.pem")
	candidatePrivateKeyPath := filepath.Join(root, "candidate.key")
	targetCertificatePath := filepath.Join(root, "installed.crt")
	targetPrivateKeyPath := filepath.Join(root, "installed.key")
	writeFile(t, candidateCertificatePath, certificatePEM, 0o644)
	writeFile(t, candidatePrivateKeyPath, privateKeyPEM, 0o600)
	if err := installer.InstallCertificateFiles(InstallCertificateInput{
		ProfileID:             profile,
		ExpectedDomains:       append([]string(nil), domains...),
		CertificatePath:       candidateCertificatePath,
		PrivateKeyPath:        candidatePrivateKeyPath,
		TargetCertificatePath: targetCertificatePath,
		TargetPrivateKeyPath:  targetPrivateKeyPath,
		Recovery:              &InstallationRecovery{},
	}); err != nil {
		t.Fatalf("InstallCertificateFiles(%q): %v", profile, err)
	}
	return installedSnapshotMaterial{
		certificatePath: targetCertificatePath,
		privateKeyPath:  targetPrivateKeyPath,
		dnsNames:        append([]string(nil), certificates[0].DNSNames...),
		notAfter:        certificates[0].NotAfter,
	}
}

func readSnapshotInstallations(t *testing.T, meta *statecore.MetaRepository) CertificateInstallations {
	t.Helper()
	raw := readSnapshotMetaRaw(t, meta)
	var installations CertificateInstallations
	if err := json.Unmarshal([]byte(raw), &installations); err != nil {
		t.Fatalf("Unmarshal certificate installations: %v", err)
	}
	return installations
}

func readSnapshotMetaRaw(t *testing.T, meta *statecore.MetaRepository) string {
	t.Helper()
	raw, err := meta.GetMeta(CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta(%q): %v", CertificateInstallationsMetaKey, err)
	}
	return raw
}

func requireCertificateSnapshotError(t *testing.T, err error, profileID, step string) *CertificateSnapshotError {
	t.Helper()
	if err == nil {
		t.Fatalf("error = nil, want profile %q step %q", profileID, step)
	}
	var snapshotErr *CertificateSnapshotError
	if !errors.As(err, &snapshotErr) {
		t.Fatalf("error = %T/%v, want CertificateSnapshotError", err, err)
	}
	if snapshotErr.ProfileID != profileID || snapshotErr.Step != step {
		t.Fatalf("CertificateSnapshotError = %#v, want profile %q step %q", snapshotErr, profileID, step)
	}
	if snapshotErr.Err == nil {
		t.Fatalf("CertificateSnapshotError = %#v, want cause", snapshotErr)
	}
	return snapshotErr
}
