package metrics_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/cert"
	"github.com/wcyws/xui/internal/node/metrics"
	statecore "github.com/wcyws/xui/internal/node/state/core"
	"modernc.org/sqlite"
)

func TestCertificateSnapshotCollectorDelegatesExactSliceAndErrorOnce(t *testing.T) {
	want := []cert.CertificateSnapshot{{
		ProfileID:       "profile-a",
		CertificatePath: "/var/lib/xui/certificate.pem",
		DNSNames:        []string{"example.test"},
	}}
	wantErr := errors.New("certificate snapshot provider failed")
	provider := &certificateSnapshotProvider{snapshot: want, err: wantErr}

	got, gotErr := metrics.NewCertificateSnapshotCollector(provider).CollectCertificateSnapshot()

	if &got[0] != &want[0] || &got[0].DNSNames[0] != &want[0].DNSNames[0] {
		t.Fatal("CollectCertificateSnapshot() did not preserve the provider slice")
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("CollectCertificateSnapshot() = %#v, want %#v", got, want)
	}
	if gotErr != wantErr {
		t.Fatalf("CollectCertificateSnapshot() error = %v, want exact %v", gotErr, wantErr)
	}
	if provider.calls != 1 {
		t.Fatalf("GetCertificateSnapshot() calls = %d, want 1", provider.calls)
	}
}

func TestCertificateSnapshotCollectorUsesRealF05AndF07(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "state.db")
	db, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB() error = %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if _, err := statecore.MigrateStateDB(db); err != nil {
		t.Fatalf("MigrateStateDB() error = %v", err)
	}

	meta := statecore.NewMetaRepository(db)
	collector := metrics.NewCertificateSnapshotCollector(cert.NewCertificateSnapshotReader(meta))
	empty, err := collector.CollectCertificateSnapshot()
	if err != nil {
		t.Fatalf("empty CollectCertificateSnapshot() error = %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty CollectCertificateSnapshot() = %#v, want nonnil empty slice", empty)
	}

	dnsNames := []string{"example.test", "alias.example.test"}
	certificatePEM, privateKeyPEM, notAfter := certificateSnapshotMaterial(t, dnsNames)
	candidateCertificatePath := filepath.Join(root, "candidate.pem")
	candidatePrivateKeyPath := filepath.Join(root, "candidate.key")
	targetCertificatePath := filepath.Join(root, "installed.pem")
	targetPrivateKeyPath := filepath.Join(root, "installed.key")
	writeCertificateSnapshotFile(t, candidateCertificatePath, certificatePEM, 0o600)
	writeCertificateSnapshotFile(t, candidatePrivateKeyPath, privateKeyPEM, 0o600)

	input := cert.InstallCertificateInput{
		ProfileID:             "profile-a",
		ExpectedDomains:       dnsNames,
		CertificatePath:       candidateCertificatePath,
		PrivateKeyPath:        candidatePrivateKeyPath,
		TargetCertificatePath: targetCertificatePath,
		TargetPrivateKeyPath:  targetPrivateKeyPath,
		Recovery:              &cert.InstallationRecovery{},
	}
	if err := cert.NewCertificateInstaller(meta).InstallCertificateFiles(input); err != nil {
		t.Fatalf("InstallCertificateFiles() error = %v", err)
	}

	persistedRaw, err := meta.GetMeta(cert.CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta() after F05 install error = %v", err)
	}
	var persisted cert.CertificateInstallations
	if err := json.Unmarshal([]byte(persistedRaw), &persisted); err != nil {
		t.Fatalf("decode persisted installation = %v", err)
	}
	installedPEM, err := os.ReadFile(targetCertificatePath)
	if err != nil {
		t.Fatalf("ReadFile(installed certificate) error = %v", err)
	}

	if _, err := db.Exec("PRAGMA query_only = ON"); err != nil {
		t.Fatalf("enable read-only database = %v", err)
	}
	got, err := collector.CollectCertificateSnapshot()
	if err != nil {
		t.Fatalf("real CollectCertificateSnapshot() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("real CollectCertificateSnapshot() length = %d, want 1", len(got))
	}
	snapshot := got[0]
	if snapshot.ProfileID != input.ProfileID || snapshot.CertificatePath != targetCertificatePath {
		t.Fatalf("snapshot identity = %#v", snapshot)
	}
	if !reflect.DeepEqual(snapshot.DNSNames, dnsNames) || !snapshot.NotAfter.Equal(notAfter) {
		t.Fatalf("snapshot certificate facts = %#v, want names=%v notAfter=%v", snapshot, dnsNames, notAfter)
	}
	if snapshot.LastResult != persisted[input.ProfileID].LastResult {
		t.Fatalf("snapshot LastResult = %#v, want persisted %#v", snapshot.LastResult, persisted[input.ProfileID].LastResult)
	}
	if snapshot.LastResult.Stage != "install" || snapshot.LastResult.Outcome != "success" || snapshot.LastResult.Time.IsZero() {
		t.Fatalf("snapshot LastResult = %#v, want persisted successful install", snapshot.LastResult)
	}
	if !bytes.Equal(installedPEM, certificatePEM) {
		t.Fatal("F05 did not install the candidate certificate bytes at the associated target")
	}
	afterRaw, err := meta.GetMeta(cert.CertificateInstallationsMetaKey)
	if err != nil {
		t.Fatalf("GetMeta() after read-only collector error = %v", err)
	}
	if afterRaw != persistedRaw {
		t.Fatal("collector changed persisted installation metadata")
	}
	unchangedPEM, err := os.ReadFile(targetCertificatePath)
	if err != nil {
		t.Fatalf("ReadFile(installed certificate after collector) error = %v", err)
	}
	if !bytes.Equal(unchangedPEM, installedPEM) {
		t.Fatal("collector changed the installed certificate file")
	}

	if err := db.Close(); err != nil {
		t.Fatalf("CloseStateDB() error = %v", err)
	}
	reopened, err := statecore.OpenStateDB(dbPath)
	if err != nil {
		t.Fatalf("OpenStateDB(reopen) error = %v", err)
	}
	reopened.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = reopened.Close() })
	if _, err := statecore.MigrateStateDB(reopened); err != nil {
		t.Fatalf("MigrateStateDB(reopen) error = %v", err)
	}
	reopenedCollector := metrics.NewCertificateSnapshotCollector(
		cert.NewCertificateSnapshotReader(statecore.NewMetaRepository(reopened)),
	)
	reopenedGot, err := reopenedCollector.CollectCertificateSnapshot()
	if err != nil {
		t.Fatalf("reopened CollectCertificateSnapshot() error = %v", err)
	}
	if !reflect.DeepEqual(reopenedGot, got) {
		t.Fatalf("reopened CollectCertificateSnapshot() = %#v, want %#v", reopenedGot, got)
	}

	if err := os.Remove(targetCertificatePath); err != nil {
		t.Fatalf("Remove(installed certificate) error = %v", err)
	}
	missing, err := reopenedCollector.CollectCertificateSnapshot()
	var fileSnapshotErr *cert.CertificateSnapshotError
	if missing != nil || !errors.As(err, &fileSnapshotErr) || fileSnapshotErr.ProfileID != input.ProfileID || fileSnapshotErr.Step != "read" || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing installed certificate result = %#v, error = %v", missing, err)
	}

	if _, err := reopened.Exec("DROP TABLE node_meta"); err != nil {
		t.Fatalf("DROP TABLE node_meta error = %v", err)
	}
	databaseFailure, err := reopenedCollector.CollectCertificateSnapshot()
	var databaseSnapshotErr *cert.CertificateSnapshotError
	var sqliteErr *sqlite.Error
	if databaseFailure != nil || !errors.As(err, &databaseSnapshotErr) || databaseSnapshotErr.Step != "meta" || !errors.As(err, &sqliteErr) {
		t.Fatalf("database failure result = %#v, error = %v", databaseFailure, err)
	}
}

func certificateSnapshotMaterial(t *testing.T, dnsNames []string) ([]byte, []byte, time.Time) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey() error = %v", err)
	}
	notAfter := time.Date(2035, 6, 1, 12, 0, 0, 0, time.UTC)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: dnsNames[0]},
		DNSNames:     dnsNames,
		NotBefore:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("CreateCertificate() error = %v", err)
	}
	certificatePEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	privateKeyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey() error = %v", err)
	}
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDER})
	return certificatePEM, privateKeyPEM, notAfter
}

func writeCertificateSnapshotFile(t *testing.T, path string, contents []byte, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, contents, mode); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", path, err)
	}
}

type certificateSnapshotProvider struct {
	snapshot []cert.CertificateSnapshot
	err      error
	calls    int
}

func (p *certificateSnapshotProvider) GetCertificateSnapshot() ([]cert.CertificateSnapshot, error) {
	p.calls++
	return p.snapshot, p.err
}
