//go:build linux

package cert

import (
	"context"
	"errors"
	"fmt"
	"github.com/wcyws/xui/internal/node/state/core"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type localCandidate struct{ crt, key string }

func (c localCandidate) Generate(context.Context, Policy, string, string, bool) (Candidate, error) {
	code := 0
	return Candidate{CertificatePath: c.crt, PrivateKeyPath: c.key, ExitCode: &code}, nil
}

type localFileCommitter struct{ installer *CertificateInstaller }

func (c localFileCommitter) InstallCertificateFiles(_ context.Context, in InstallCertificateInput) (CommitResult, error) {
	var result CommitResult
	in.Recovery = &result.Recovery
	result.InstallAttempted = true
	err := c.installer.InstallCertificateFiles(in)
	result.Installed = err == nil
	result.FailurePhase = "install"
	return result, err
}

func TestDailySkipAndRestartPreserveRealFailedAttempt(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "state.db")
	db := openMigratedStateDB(t, dbPath)
	defer db.Close()
	installer := NewCertificateInstaller(core.NewMetaRepository(db))
	s := NewService(context.Background(), dbPath, "node", installer, localFileCommitter{installer})
	p := Policy{ProfileID: "cedar", NodeID: "node", Hostname: "cedar.invalid", ProviderID: "provider", ZoneID: "zone", Token: "private", CADirectory: "https://acme-staging-v02.api.letsencrypt.org/directory", CertificatePath: filepath.Join(root, "fullchain.pem"), PrivateKeyPath: filepath.Join(root, "key.pem")}
	if _, err := s.ApplyCertificatePolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	// Explicit local candidate proof, not an ACME or real due event: a valid
	// PEM for another hostname reaches production F05 and is truly rejected.
	crt, key := certificateMaterial(t, "other.invalid")
	cp, kp := filepath.Join(root, "candidate.pem"), filepath.Join(root, "candidate.key")
	writeFile(t, cp, crt, 0600)
	writeFile(t, kp, key, 0600)
	s.acme = localCandidate{cp, kp}
	failed, err := s.IssueCertificate(context.Background(), p.ProfileID)
	if err == nil || failed.Outcome != "failed" || failed.Commit == nil || !failed.Commit.InstallAttempted {
		t.Fatal(failed, err)
	}
	dir := profileDirectory(s.root, p.ProfileID)
	stateDir := filepath.Join(dir, "acme", "certs", p.Hostname+"_ecc")
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	writeFile(t, filepath.Join(stateDir, p.Hostname+".conf"), []byte(fmt.Sprintf("Le_CertCreateTime='%d'\nLe_NextRenewTime='%d'\n", now.Unix(), now.Add(48*time.Hour).Unix())), 0600)
	reopened := NewService(context.Background(), dbPath, "node", installer, nil)
	if err := reopened.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	skipped, err := reopened.RenewCertificates(context.Background(), now, p.ProfileID, false)
	if err != nil || skipped.Outcome != "skipped" || skipped.SkipReason != "not_due" {
		t.Fatal(skipped, err)
	}
	view, err := reopened.CollectCertificateAutonomy(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	v := view.Profiles[0]
	if v.LastOperation == nil || v.LastOperation.Outcome != "failed" || v.LastOperation.Commit == nil || v.LastCheck == nil || v.LastCheck.SkipReason != "not_due" {
		t.Fatal("skip erased real failed attempt", v)
	}
	if !v.LastOperation.StartedAt.Equal(failed.StartedAt) {
		t.Fatal("attempt time changed")
	}
	due, _, err := RenewalDue(dir, p, now.Add(49*time.Hour))
	if err != nil || !due {
		t.Fatal("explicit now due decision", due, err)
	}
	if err := reopened.updateOperationState(dir, func(st *operationState) {
		st.Current = &OperationResult{ProfileID: p.ProfileID, NodeID: p.NodeID, StartedAt: now, Outcome: "running"}
	}); err != nil {
		t.Fatal(err)
	}
	if err := reopened.RecoverInterrupted(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err = reopened.CollectCertificateAutonomy(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if view.Profiles[0].CurrentOperation.Outcome != "unknown" || view.Profiles[0].LastOperation.Outcome != "failed" {
		t.Fatal("restart overwrote prior failure")
	}
	if _, err := os.Stat(p.CertificatePath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("rejected candidate installed")
	}
}
