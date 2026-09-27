package xray

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// ReplaceHysteriaUsersResult reports whether the active file changed and the
// status observed after the single restart.
type ReplaceHysteriaUsersResult struct {
	ConfigReplaced bool
	RuntimeStatus  RuntimeStatus
}

// ReplaceHysteriaUsers applies the caller's complete filtered Xray config to
// the one active file. The caller owns the application window and the user set.
func (p *RuntimeStatusProvider) ReplaceHysteriaUsers(ctx context.Context, core ConfiguredCore, filteredConfig []byte) (ReplaceHysteriaUsersResult, error) {
	var result ReplaceHysteriaUsersResult
	active, err := os.Stat(core.ConfigPath)
	if err != nil {
		return result, replaceHysteriaUsersError("read", err)
	}

	candidate, err := os.CreateTemp(filepath.Dir(core.ConfigPath), ".xui-hysteria-*.json")
	if err != nil {
		return result, replaceHysteriaUsersError("write", err)
	}
	defer os.Remove(candidate.Name())
	if _, err := candidate.Write(filteredConfig); err != nil {
		candidate.Close()
		return result, replaceHysteriaUsersError("write", err)
	}
	if err := candidate.Chmod(active.Mode().Perm()); err != nil {
		candidate.Close()
		return result, replaceHysteriaUsersError("write", err)
	}
	if err := candidate.Close(); err != nil {
		return result, replaceHysteriaUsersError("write", err)
	}

	_, err = TestConfig(core.Binary, candidate.Name())
	if err != nil {
		return result, replaceHysteriaUsersError("check", err)
	}
	if err := os.Rename(candidate.Name(), core.ConfigPath); err != nil {
		return result, replaceHysteriaUsersError("replace", err)
	}
	result.ConfigReplaced = true

	result.RuntimeStatus, err = p.RestartActive(ctx)
	if err != nil {
		return result, replaceHysteriaUsersError("restart", err)
	}
	if result.RuntimeStatus.PID <= 0 {
		return result, replaceHysteriaUsersError("status", fmt.Errorf("systemd reported non-positive MainPID %d after restart", result.RuntimeStatus.PID))
	}
	return result, nil
}

func replaceHysteriaUsersError(phase string, cause error) error {
	return fmt.Errorf("xray runtime control: module=xray function=ReplaceHysteriaUsers phase=%s: %w", phase, cause)
}
