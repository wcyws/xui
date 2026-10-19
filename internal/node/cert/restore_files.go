package cert

import (
	"errors"
	"fmt"
	"os"
)

// RestoreInstallationFiles consumes only this attempt's F05 recovery material.
// The caller must keep a consuming Core stopped throughout the two replacements.
func RestoreInstallationFiles(recovery InstallationRecovery) error {
	var failures []error
	for _, file := range []FileRecovery{recovery.Certificate, recovery.PrivateKey} {
		if !file.Replaced {
			continue
		}
		if !file.Existed {
			if err := os.Remove(file.TargetPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				failures = append(failures, fmt.Errorf("remove newly installed file: %w", err))
			}
			continue
		}
		contents, err := os.ReadFile(file.BackupPath)
		if err != nil {
			failures = append(failures, fmt.Errorf("read this installation's backup: %w", err))
			continue
		}
		staged, err := stageFile(file.TargetPath, contents, file.Mode)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if err := os.Rename(staged, file.TargetPath); err != nil {
			_ = os.Remove(staged)
			failures = append(failures, fmt.Errorf("restore this installation's file: %w", err))
		}
	}
	return errors.Join(failures...)
}
