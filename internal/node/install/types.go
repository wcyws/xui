package install

import "time"

// This file defines the stable data-transfer objects returned by the N00
// installer Functions. They are plain value types (no behavior) so they can be
// serialized or logged without coupling callers to internal state. Field names
// are part of the stable interface.

// EnvironmentReport is the output of N00-F05 DetectNodeEnvironment. It is a
// read-only, derived view of the host: distribution, kernel, normalized
// architecture, systemd availability, the key XUI paths as resolved on this
// host, and whether the current process is privileged.
type EnvironmentReport struct {
	// OS is the distribution ID from /etc/os-release (the "ID" field), e.g.
	// "debian" or "ubuntu". It is "unknown" when os-release is absent.
	OS string
	// OSVersion is the distribution VERSION_ID from /etc/os-release, e.g.
	// "12". Empty when absent.
	OSVersion string
	// OSFamily is the distribution family. It is "debian" when the os-release
	// ID or ID_LIKE mentions a Debian-derived id, otherwise "linux-other".
	OSFamily string
	// Kernel is the kernel release (uname -r equivalent).
	Kernel string
	// Arch is the normalized machine architecture: one of amd64, arm64, arm,
	// 386, or "unknown".
	Arch string
	// Systemd describes systemd availability and the unit directory to write to.
	Systemd SystemdInfo
	// Paths maps logical names to the resolved absolute paths on this host
	// (e.g. "bin" -> "/usr/local/bin", "etc" -> "/etc/xui", ...).
	Paths map[string]string
	// IsRoot reports whether the current process is running as uid 0.
	IsRoot bool
	// DetectedAt is when detection ran (via the injected Clock).
	DetectedAt time.Time
}

// SystemdInfo describes systemd availability for N00-F05. Availability is
// decided by /run/systemd/system existing or systemctl being on PATH (the same
// heuristic used by common install scripts), and UnitDir defaults to
// /etc/systemd/system.
type SystemdInfo struct {
	// Available reports whether systemd appears to be the running init/system.
	Available bool
	// Reason is a short human-readable explanation of the availability decision
	// (e.g. "/run/systemd/system exists" or "systemctl not on PATH").
	Reason string
	// UnitDir is the directory units are written to, default /etc/systemd/system.
	UnitDir string
}

// LayoutReport is the output of N00-F04 CreateNodeDirectories. It records the
// resolved layout and which directories were newly created on this invocation
// (idempotency: a second run reports an empty Created slice).
type LayoutReport struct {
	// Root is the layout root the directories were created under ("/" in
	// production, a temp dir in tests).
	Root string
	// Created lists the directories that did not exist before and were created
	// during this invocation, in declaration order. Re-running is idempotent:
	// already-existing directories are not listed here.
	Created []string
	// Paths maps logical names to absolute paths that the layout guarantees
	// exist after a successful call (bin, etc, etc/agent, var, opt, run, log,
	// units).
	Paths map[string]string
}

// InstallResult is the output of N00-F02 InstallAgent. It describes where the
// binary was placed and what version it reports.
type InstallResult struct {
	// Binary is the absolute target path the agent was installed to.
	Binary string
	// Version is the version reported by the installed binary (read via the
	// injected VersionReader). Empty when the reader failed.
	Version string
	// SourceHash is the SHA-256 of the source binary, useful for idempotency
	// checks and audit.
	SourceHash string
	// Replaced reports whether an existing binary was replaced (true) or this
	// was a fresh install (false).
	Replaced bool
	// InstalledAt is when installation completed (via the injected Clock).
	InstalledAt time.Time
}

// InitResult is the output of N00-F01 InitNode. It aggregates the reports from
// each completed orchestration step. On failure, the wrapped error names the
// step that stopped the bootstrap (see [errBootstrapFailed]).
type InitResult struct {
	AgentConfigWritten bool
	FailurePhase       string
	// Environment is the report from the detect step (N00-F05).
	Environment EnvironmentReport
	// Layout is the report from the directory step (N00-F04).
	Layout LayoutReport
	// Agent is the report from the agent-install step (N00-F02).
	Agent InstallResult
	// Steps names the orchestration steps that completed successfully, in order
	// (a subset of: "detect", "dirs", "state", "agent", "units"). On failure it ends at
	// the step that succeeded just before the failing one.
	Steps []string
	// NodeID is the exact authoritative identity persisted in node.id.
	NodeID string
	// StateDBPath is the resolved path of the state database used by the state
	// step.
	StateDBPath string
}

// UpgradeResult is the output of N00-F06 UpgradeNodePackage. It reports the old
// and new versions and whether a failed upgrade rolled the binary back.
type UpgradeResult struct {
	// Binary is the absolute path of the upgraded package.
	Binary string
	// OldVersion is the version reported by the previously installed binary
	// (empty if there was no prior binary).
	OldVersion string
	// NewVersion is the version reported by the new binary after upgrade.
	NewVersion string
	// Replaced reports whether a prior binary was replaced.
	Replaced bool
	// UpgradedAt is when the upgrade completed (via the injected Clock).
	UpgradedAt time.Time
	// RolledBack reports whether a failure during upgrade restored the previous
	// binary. True only when a backup existed and was restored.
	RolledBack bool
}
