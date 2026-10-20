//go:build linux

package cert

import (
	"context"
	"crypto/tls"
	"errors"
	"os"
	"path/filepath"
)

// PauseForRecovery closes certificate admission and cancels/drains all jobs
// before the traffic owner is acquired. Their final result writes and short
// owner submissions can finish while that original owner is still running.
func (s *Service) PauseForRecovery() {
	s.mu.Lock()
	s.closing = true
	s.cancelJobs()
	s.mu.Unlock()
	s.wg.Wait()
}
func (s *Service) ResumeAfterRecovery() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil {
		return
	}
	s.jobs, s.cancelJobs = context.WithCancel(s.ctx)
	s.closing = false
}

// RecoveryPaths includes installed F05 destinations, complete profile homes,
// actual account/domain state, policies, results and the pinned ACME client.
// The caller has already paused all jobs; only paths are returned publicly.
func (s *Service) RecoveryPaths() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	paths := []string{}
	records, err := s.metaInstaller.readInstallations()
	if err != nil {
		return nil, err
	}
	for _, r := range records {
		paths = append(paths, r.CertificatePath, r.PrivateKeyPath)
	}
	if _, err := os.Stat(s.root); err == nil {
		paths = append(paths, filepath.Clean(s.root))
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return paths, nil
}

func ValidateRecoveryPair(certificatePath, keyPath string) error {
	_, err := tls.LoadX509KeyPair(certificatePath, keyPath)
	return err
}
