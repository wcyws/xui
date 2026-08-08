package install

import (
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// This file declares the stable, namespaced PM01 error codes for the Node
// Layout & Installer slice. They are [derrors.Code] values (plain strings) so
// they interoperate with the PM00 contract without modifying the contracts
// package: callers match them with errors.Is / errors.CodeOf, and construct
// failures with the helpers below which always set the Op and (for path errors)
// a "path" Context entry so a failure pinpoints the step and the path.
//
// Naming follows the PM00 recommendation: a "node." namespace prefix plus a
// short stable qualifier. These codes are part of the stable interface and must
// not be renamed once released to a downstream PM.
const (
	// codeEnvironmentUnavailable signals that host environment detection could
	// not produce a usable EnvironmentReport (e.g. not running on Linux or a
	// required discovery file is missing).
	codeEnvironmentUnavailable derrors.Code = "node.environment_unavailable"

	// codeDirectoryCreateFailed signals a failure to create one of the XUI node
	// layout directories. The failing path is always present in Context under
	// "path".
	codeDirectoryCreateFailed derrors.Code = "node.directory_create_failed"

	// codeBinaryMissing signals that an input binary path supplied to install or
	// upgrade does not exist. Context carries "path".
	codeBinaryMissing derrors.Code = "node.binary_missing"

	// codeBinaryCopyFailed signals a failure while copying or replacing the
	// agent binary. Context carries "src" and "dst".
	codeBinaryCopyFailed derrors.Code = "node.binary_copy_failed"

	// codeVersionUnreadable signals that the version of an installed binary
	// could not be read (e.g. the binary failed to report a version). Context
	// carries "binary".
	codeVersionUnreadable derrors.Code = "node.version_unreadable"

	// codeUnitRenderFailed signals a failure while rendering a systemd unit from
	// its template. Context carries "unit".
	codeUnitRenderFailed derrors.Code = "node.unit_render_failed"

	// codeUnitWriteFailed signals a failure while writing a rendered systemd
	// unit to disk. Context carries "path".
	codeUnitWriteFailed derrors.Code = "node.unit_write_failed"

	// codeDaemonReloadFailed signals a failure executing the (injectable)
	// systemctl daemon-reload after writing units.
	codeDaemonReloadFailed derrors.Code = "node.daemon_reload_failed"

	// codeBootstrapFailed signals that one of the InitNode orchestration steps
	// failed. The Op names the failed step (detect/dirs/agent/units) and the
	// underlying error is wrapped so its original code is preserved.
	codeBootstrapFailed derrors.Code = "node.bootstrap_failed"

	// codeConfigInvalid signals a configuration value that cannot be accepted
	// before any host detection or write takes place.
	codeConfigInvalid derrors.Code = "node.config_invalid"

	// codeStateFailed signals a Node state lifecycle failure. Context carries the
	// state phase and database path; the original cause remains wrapped.
	codeStateFailed derrors.Code = "node.state_failed"

	// codeIdentityConflict signals an attempt to initialize a host whose exact
	// existing node.id differs from the requested identity.
	codeIdentityConflict derrors.Code = "node.identity_conflict"

	// codeUpgradeFailed signals a binary upgrade failure. Context carries
	// "old_version" and "new_version" when known; the old binary is preserved
	// (or restored) on this error.
	codeUpgradeFailed derrors.Code = "node.upgrade_failed"
)

// errEnvironmentUnavailable is the canonical constructor for environment
// detection failures.
func errEnvironmentUnavailable(op, message string, pairs ...string) *derrors.DomainError {
	if message == "" {
		message = "node environment unavailable"
	}
	return derrors.New(codeEnvironmentUnavailable, message).WithOp(op).WithContext(pairs...)
}

// errDirectoryCreateFailed builds a directory-creation failure that always
// includes the offending path in Context.
func errDirectoryCreateFailed(op, path string, cause error) *derrors.DomainError {
	return derrors.New(codeDirectoryCreateFailed, "failed to create node directory").
		WithOp(op).
		WithContext("path", path).
		WithWrap(cause)
}

// errBinaryMissing builds an input-binary-missing error carrying the path.
func errBinaryMissing(op, path string) *derrors.DomainError {
	return derrors.New(codeBinaryMissing, "input binary does not exist").
		WithOp(op).
		WithContext("path", path)
}

// errBinaryCopyFailed builds a binary copy/replace failure carrying src and dst.
func errBinaryCopyFailed(op, src, dst string, cause error) *derrors.DomainError {
	return derrors.New(codeBinaryCopyFailed, "failed to copy/replace binary").
		WithOp(op).
		WithContext("src", src, "dst", dst).
		WithWrap(cause)
}

// errVersionUnreadable builds a version-read failure carrying the binary path.
func errVersionUnreadable(op, binary string, cause error) *derrors.DomainError {
	return derrors.New(codeVersionUnreadable, "failed to read binary version").
		WithOp(op).
		WithContext("binary", binary).
		WithWrap(cause)
}

// errUnitRenderFailed builds a unit render failure carrying the unit name.
func errUnitRenderFailed(op, unit string, cause error) *derrors.DomainError {
	return derrors.New(codeUnitRenderFailed, "failed to render systemd unit").
		WithOp(op).
		WithContext("unit", unit).
		WithWrap(cause)
}

// errUnitWriteFailed builds a unit write failure carrying the target path.
func errUnitWriteFailed(op, path string, cause error) *derrors.DomainError {
	return derrors.New(codeUnitWriteFailed, "failed to write systemd unit").
		WithOp(op).
		WithContext("path", path).
		WithWrap(cause)
}

// errDaemonReloadFailed builds a daemon-reload failure.
func errDaemonReloadFailed(op string, cause error) *derrors.DomainError {
	return derrors.New(codeDaemonReloadFailed, "systemctl daemon-reload failed").
		WithOp(op).
		WithWrap(cause)
}

// errBootstrapFailed wraps an orchestration step failure, tagging the step in
// Op. The wrapped error keeps its original code so callers can still match the
// precise cause (e.g. directory_create_failed) via errors.Is/CodeOf.
func errBootstrapFailed(step string, cause error) *derrors.DomainError {
	return derrors.New(codeBootstrapFailed, "node bootstrap failed").
		WithOp("InitNode." + step).
		WithWrap(cause)
}

func errConfigInvalid(field string) *derrors.DomainError {
	return derrors.New(codeConfigInvalid, "node initialization configuration is invalid").
		WithOp("InitNode.validate").
		WithContext("field", field)
}

func errStateFailed(phase, path string, cause error) *derrors.DomainError {
	err := derrors.New(codeStateFailed, "node state initialization failed").
		WithOp("InitNode.state."+phase).
		WithContext("phase", phase, "path", path)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}

func errIdentityConflict(path, existing, requested string) *derrors.DomainError {
	return derrors.New(codeIdentityConflict, "node identity conflicts with existing state").
		WithOp("InitNode.state.identity").
		WithContext("path", path, "existing_node_id", existing, "requested_node_id", requested)
}

// errUpgradeFailed builds an upgrade failure carrying old/new version when known.
func errUpgradeFailed(op, oldVer, newVer string, cause error) *derrors.DomainError {
	e := derrors.New(codeUpgradeFailed, "node package upgrade failed").WithOp(op)
	if oldVer != "" {
		e = e.WithContext("old_version", oldVer)
	}
	if newVer != "" {
		e = e.WithContext("new_version", newVer)
	}
	if cause != nil {
		e = e.WithWrap(cause)
	}
	return e
}
