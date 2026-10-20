//go:build linux

package cert

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type CertificateCommitter interface {
	InstallCertificateFiles(context.Context, InstallCertificateInput) (CommitResult, error)
}

// Service owns profile/result writes and per-profile admission. ACME jobs are
// outside the traffic owner; only their short file submission enters it.
type Service struct {
	root, nodeID  string
	metaInstaller *CertificateInstaller
	owner         CertificateCommitter
	acme          interface {
		Generate(context.Context, Policy, string, string, bool) (Candidate, error)
	}
	recoveryErr error
	ctx         context.Context
	jobs        context.Context
	cancelJobs  context.CancelFunc
	mu          sync.Mutex
	busy        map[string]bool
	wg          sync.WaitGroup
	closing     bool
}

func NewService(ctx context.Context, stateDBPath, nodeID string, installer *CertificateInstaller, owner CertificateCommitter) *Service {
	root := filepath.Join(filepath.Dir(stateDBPath), "certificates")
	jobs, cancelJobs := context.WithCancel(ctx)
	return &Service{jobs: jobs, cancelJobs: cancelJobs, root: root, nodeID: nodeID, metaInstaller: installer, owner: owner, acme: &ACMEClient{Root: filepath.Join(root, "client")}, ctx: ctx, busy: make(map[string]bool)}
}
func (s *Service) ApplyCertificatePolicy(ctx context.Context, p Policy) (PolicyReceipt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out PolicyReceipt
	if err := ctx.Err(); err != nil {
		return out, err
	}
	if s.recoveryErr != nil {
		return out, s.recoveryErr
	}
	if s.closing {
		return out, context.Canceled
	}
	if err := p.Validate(); err != nil {
		return out, err
	}
	if p.NodeID != s.nodeID {
		return out, errors.New("certificate policy target mismatch")
	}
	if s.busy[p.ProfileID] {
		return out, errors.New("certificate profile is busy")
	}
	dir := profileDirectory(s.root, p.ProfileID)
	var previous SavedPolicy
	if err := readJSONFile(filepath.Join(dir, "policy.json"), &previous); err == nil {
		old := previous.Policy
		if old.NodeID != p.NodeID || old.Hostname != p.Hostname || old.ProviderID != p.ProviderID || old.CADirectory != p.CADirectory || old.CertificatePath != p.CertificatePath || old.PrivateKeyPath != p.PrivateKeyPath {
			return out, errors.New("existing profile association differs")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return out, err
	}
	// Check existing F05 associations without changing their install history.
	installations, err := s.metaInstaller.readInstallations()
	if err != nil {
		return out, err
	}
	if err := validateExistingPaths(installations, InstallCertificateInput{ProfileID: p.ProfileID, TargetCertificatePath: p.CertificatePath, TargetPrivateKeyPath: p.PrivateKeyPath}); err != nil {
		return out, err
	}
	now := time.Now().UTC()
	if err := writePrivateJSON(filepath.Join(dir, "policy.json"), SavedPolicy{Policy: p, ReceivedAt: now}); err != nil {
		return out, err
	}
	return PolicyReceipt{ProfileID: p.ProfileID, NodeID: s.nodeID, ReceivedAt: now, Received: true}, nil
}
func (s *Service) IssueCertificate(ctx context.Context, id string) (OperationResult, error) {
	return s.execute(ctx, time.Now(), id, "issue", "manual", false)
}
func (s *Service) RenewCertificates(ctx context.Context, now time.Time, id string, force bool) (OperationResult, error) {
	trigger := "daily"
	if force {
		trigger = "manual"
	}
	return s.execute(ctx, now, id, "renew", trigger, force)
}
func (s *Service) execute(ctx context.Context, now time.Time, id, operation, trigger string, force bool) (OperationResult, error) {
	s.mu.Lock()
	if s.recoveryErr != nil {
		err := s.recoveryErr
		s.mu.Unlock()
		return OperationResult{}, err
	}
	if s.closing || s.ctx.Err() != nil {
		s.mu.Unlock()
		return OperationResult{}, context.Canceled
	}
	if s.busy[id] {
		s.mu.Unlock()
		return OperationResult{}, errors.New("certificate profile is busy")
	}
	dir := profileDirectory(s.root, id)
	var saved SavedPolicy
	if err := readJSONFile(filepath.Join(dir, "policy.json"), &saved); err != nil {
		s.mu.Unlock()
		return OperationResult{}, err
	}
	if saved.Policy.ProfileID != id || saved.Policy.NodeID != s.nodeID {
		s.mu.Unlock()
		return OperationResult{}, errors.New("certificate policy target mismatch")
	}
	s.busy[id] = true
	s.wg.Add(1)
	jobParent := s.jobs
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.busy, id); s.mu.Unlock(); s.wg.Done() }()
	jobCtx, cancel := context.WithTimeout(jobParent, 20*time.Minute)
	defer cancel()
	stop := context.AfterFunc(ctx, cancel)
	defer stop()
	if ctx.Err() != nil {
		cancel()
	}
	result := OperationResult{ProfileID: id, NodeID: s.nodeID, PolicyReceivedAt: saved.ReceivedAt, Operation: operation, Trigger: trigger, StartedAt: time.Now().UTC(), Outcome: "running"}
	attempted := false
	finish := func(phase string, cause error) (OperationResult, error) {
		ended := time.Now().UTC()
		result.EndedAt = &ended
		if cause != nil {
			result.Outcome = "failed"
			result.FailurePhase = phase
			result.FailureCode = "certificate." + phase + "_failed"
			if jobCtx.Err() != nil {
				result.Outcome = "unknown"
			}
		}
		return result, errors.Join(cause, s.updateOperationState(dir, func(state *operationState) {
			if attempted {
				state.Current = nil
			}
			if attempted && result.Outcome != "skipped" {
				state.LastAttempt = &result
			} else {
				state.LastCheck = &result
			}
		}))
	}
	if operation == "renew" && !force {
		next, reason, err := RenewalDue(dir, saved.Policy, now)
		if err != nil {
			return finish("state", err)
		}
		if !next {
			result.Outcome = "skipped"
			result.SkipReason = reason
			return finish("", nil)
		}
	}
	attempted = true
	if err := s.updateOperationState(dir, func(state *operationState) { state.Current = &result }); err != nil {
		return result, err
	}
	candidate, err := s.acme.Generate(jobCtx, saved.Policy, dir, operation, force)
	result.ACMEExitCode = candidate.ExitCode
	if err != nil {
		return finish("acme", err)
	}
	if candidate.Skipped {
		result.Outcome = "skipped"
		result.SkipReason = "acme_not_due"
		return finish("", nil)
	}
	if err := jobCtx.Err(); err != nil {
		return finish("cancelled", err)
	}
	commit, err := s.owner.InstallCertificateFiles(jobCtx, InstallCertificateInput{ProfileID: id, ExpectedDomains: []string{saved.Policy.Hostname}, CertificatePath: candidate.CertificatePath, PrivateKeyPath: candidate.PrivateKeyPath, TargetCertificatePath: saved.Policy.CertificatePath, TargetPrivateKeyPath: saved.Policy.PrivateKeyPath})
	result.Commit = &commit
	if err != nil {
		return finish("commit", err)
	}
	result.Outcome = "success"
	return finish("", nil)
}

type operationState struct {
	LastAttempt *OperationResult `json:"last_attempt"`
	Current     *OperationResult `json:"current"`
	LastCheck   *OperationResult `json:"last_check"`
}

func (s *Service) updateOperationState(dir string, update func(*operationState)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var state operationState
	if err := readJSONFile(filepath.Join(dir, "result.json"), &state); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	update(&state)
	return writePrivateJSON(filepath.Join(dir, "result.json"), state)
}

// RenewalDue reads acme.sh's actual domain state, never PEM NotAfter or an
// installation timestamp. The explicit now is also the public proof seam.
func RenewalDue(dir string, p Policy, now time.Time) (bool, string, error) {
	if now.IsZero() {
		return false, "", errors.New("renewal time is required")
	}
	for _, target := range []string{p.CertificatePath, p.PrivateKeyPath} {
		if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
			return false, "not_installed", nil
		} else if err != nil {
			return false, "", err
		}
	}
	path := filepath.Join(dir, "acme", "certs", p.Hostname+"_ecc", p.Hostname+".conf")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, "state_unavailable", nil
	}
	if err != nil {
		return false, "", err
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if key == "Le_NextRenewTime" || key == "Le_CertCreateTime" {
			values[key] = strings.Trim(value, "'\"")
		}
	}
	if values["Le_CertCreateTime"] == "" {
		return false, "not_issued", nil
	}
	next, err := strconv.ParseInt(values["Le_NextRenewTime"], 10, 64)
	if err != nil || next <= 0 {
		return false, "state_unavailable", nil
	}
	if now.Unix() < next {
		return false, "not_due", nil
	}
	return true, "", nil
}

type ProfileObservation struct {
	ProfileID        string           `json:"profile_id"`
	NodeID           string           `json:"node_id"`
	Hostname         string           `json:"hostname"`
	ProviderID       string           `json:"provider_id"`
	CADirectory      string           `json:"ca_directory"`
	CertificatePath  string           `json:"certificate_path"`
	PrivateKeyPath   string           `json:"private_key_path"`
	ReceivedAt       time.Time        `json:"received_at"`
	LastOperation    *OperationResult `json:"last_operation"`
	CurrentOperation *OperationResult `json:"current_operation"`
	LastCheck        *OperationResult `json:"last_check"`
}
type AutonomyObservation struct {
	NodeID     string               `json:"node_id"`
	ObservedAt time.Time            `json:"observed_at"`
	Profiles   []ProfileObservation `json:"profiles"`
}

func (s *Service) CollectCertificateAutonomy(ctx context.Context) (AutonomyObservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := AutonomyObservation{NodeID: s.nodeID, ObservedAt: time.Now().UTC(), Profiles: make([]ProfileObservation, 0)}
	if s.recoveryErr != nil {
		return out, s.recoveryErr
	}
	entries, err := os.ReadDir(s.root)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "client" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return out, err
		}
		var p SavedPolicy
		dir := filepath.Join(s.root, e.Name())
		if err := readJSONFile(filepath.Join(dir, "policy.json"), &p); err != nil {
			return out, err
		}
		if p.Policy.NodeID != s.nodeID {
			return out, errors.New("certificate policy target mismatch")
		}
		v := ProfileObservation{ProfileID: p.Policy.ProfileID, NodeID: p.Policy.NodeID, Hostname: p.Policy.Hostname, ProviderID: p.Policy.ProviderID, CADirectory: p.Policy.CADirectory, CertificatePath: p.Policy.CertificatePath, PrivateKeyPath: p.Policy.PrivateKeyPath, ReceivedAt: p.ReceivedAt}
		var state operationState
		if err := readJSONFile(filepath.Join(dir, "result.json"), &state); err == nil {
			v.LastOperation, v.CurrentOperation, v.LastCheck = state.LastAttempt, state.Current, state.LastCheck
		} else if !errors.Is(err, os.ErrNotExist) {
			return out, err
		}
		out.Profiles = append(out.Profiles, v)
	}
	sort.Slice(out.Profiles, func(i, j int) bool { return out.Profiles[i].ProfileID < out.Profiles[j].ProfileID })
	return out, nil
}
func (s *Service) RecoverInterrupted(ctx context.Context) (err error) {
	defer func() {
		if err != nil {
			s.mu.Lock()
			s.recoveryErr = err
			s.mu.Unlock()
		}
	}()
	o, err := s.CollectCertificateAutonomy(ctx)
	if err != nil {
		return err
	}
	for _, p := range o.Profiles {
		if p.CurrentOperation != nil && p.CurrentOperation.EndedAt == nil {
			r := *p.CurrentOperation
			r.Outcome = "unknown"
			r.FailureCode = "certificate.process_interrupted"
			r.FailurePhase = "process_interrupted"
			if err := s.updateOperationState(profileDirectory(s.root, p.ProfileID), func(state *operationState) { state.Current = &r }); err != nil {
				return err
			}
		}
	}
	return nil
}
func (s *Service) RunDaily(ctx context.Context) {
	check := func() {
		o, err := s.CollectCertificateAutonomy(ctx)
		if err != nil {
			return
		}
		for _, p := range o.Profiles {
			if ctx.Err() != nil {
				return
			}
			_, _ = s.RenewCertificates(ctx, time.Now(), p.ProfileID, false)
		}
	}
	check()
	timer := time.NewTicker(24 * time.Hour)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			check()
		}
	}
}
func (s *Service) Drain() { s.PauseForRecovery() }
