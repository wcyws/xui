//go:build linux

package cert

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/node/state/core"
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
	// A previous local pair remains installed after this rejected attempt.
	oldCRT, oldKey := certificateMaterial(t, p.Hostname)
	writeFile(t, p.CertificatePath, oldCRT, 0644)
	writeFile(t, p.PrivateKeyPath, oldKey, 0600)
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
	current, err := os.ReadFile(p.CertificatePath)
	if err != nil || string(current) != string(oldCRT) {
		t.Fatal("rejected candidate replaced previous pair")
	}
}

type cancelledCandidate struct {
	entered  chan struct{}
	crt, key string
}

func (g cancelledCandidate) Generate(ctx context.Context, _ Policy, _ string, _ string, _ bool) (Candidate, error) {
	close(g.entered)
	<-ctx.Done()
	// Even a generator which returns a late local candidate cannot submit it.
	return Candidate{CertificatePath: g.crt, PrivateKeyPath: g.key}, nil
}
func TestCancellationDrainsWithoutSubmittingLateCandidate(t *testing.T) {
	root := t.TempDir()
	dbPath := filepath.Join(root, "state.db")
	db := openMigratedStateDB(t, dbPath)
	defer db.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	installer := NewCertificateInstaller(core.NewMetaRepository(db))
	s := NewService(ctx, dbPath, "node", installer, localFileCommitter{installer})
	p := Policy{ProfileID: "late", NodeID: "node", Hostname: "cedar.invalid", ProviderID: "provider", ZoneID: "zone", Token: "private", CADirectory: "https://acme-staging-v02.api.letsencrypt.org/directory", CertificatePath: filepath.Join(root, "fullchain.pem"), PrivateKeyPath: filepath.Join(root, "key.pem")}
	if _, err := s.ApplyCertificatePolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	crt, key := certificateMaterial(t, p.Hostname)
	cp, kp := filepath.Join(root, "candidate.pem"), filepath.Join(root, "candidate.key")
	writeFile(t, cp, crt, 0600)
	writeFile(t, kp, key, 0600)
	entered := make(chan struct{})
	s.acme = cancelledCandidate{entered, cp, kp}
	done := make(chan OperationResult, 1)
	go func() { r, _ := s.IssueCertificate(ctx, p.ProfileID); done <- r }()
	<-entered
	cancel()
	s.Drain()
	r := <-done
	if r.Outcome != "unknown" || r.Commit != nil {
		t.Fatal("cancelled candidate reached installation", r)
	}
	if _, err := os.Stat(p.CertificatePath); !os.IsNotExist(err) {
		t.Fatal("late candidate installed", err)
	}
	if _, err := s.ApplyCertificatePolicy(context.Background(), p); err == nil {
		t.Fatal("drained service admitted new work")
	}
}

func TestRenewalDueUsesExplicitNowAndDistinctMissingFacts(t *testing.T) {
	root := t.TempDir()
	p := Policy{Hostname: "cedar.invalid", CertificatePath: filepath.Join(root, "fullchain.pem"), PrivateKeyPath: filepath.Join(root, "key.pem")}
	now := time.Date(2026, 10, 19, 0, 0, 0, 0, time.UTC)
	check := func(want string, at time.Time) {
		t.Helper()
		due, reason, err := RenewalDue(root, p, at)
		if err != nil || reason != want || due != (want == "") {
			t.Fatal(due, reason, err)
		}
	}
	check("not_installed", now)
	writeFile(t, p.CertificatePath, []byte("local file presence only"), 0600)
	writeFile(t, p.PrivateKeyPath, []byte("local file presence only"), 0600)
	check("state_unavailable", now)
	dir := filepath.Join(root, "acme", "certs", p.Hostname+"_ecc")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, p.Hostname+".conf")
	writeFile(t, path, []byte("Le_Domain='cedar.invalid'\n"), 0600)
	check("not_issued", now)
	writeFile(t, path, []byte("Le_CertCreateTime='1'\n"), 0600)
	check("state_unavailable", now)
	writeFile(t, path, []byte(fmt.Sprintf("Le_CertCreateTime='1'\nLe_NextRenewTime='%d'\n", now.Add(time.Hour).Unix())), 0600)
	check("not_due", now)
	check("", now.Add(time.Hour))
}
