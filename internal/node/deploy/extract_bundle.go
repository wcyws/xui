package deploy

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// BundleExtractDiagnostic is the stable diagnostic identity for local
	// Bundle extraction failures.
	BundleExtractDiagnostic = "NODE_BUNDLE_EXTRACT"

	bundleExtractOp = "deploy.ExtractBundle"
)

const (
	// CodeBundleExtractPathInvalid identifies an empty or whitespace-only
	// Bundle path.
	CodeBundleExtractPathInvalid derrors.Code = "node.bundle_extract_path_invalid"
	// CodeBundleExtractStagingInvalid identifies an empty or whitespace-only
	// staging path.
	CodeBundleExtractStagingInvalid derrors.Code = "node.bundle_extract_staging_invalid"
	// CodeBundleExtractReadFailed identifies a local Bundle file read failure.
	CodeBundleExtractReadFailed derrors.Code = "node.bundle_extract_read_failed"
	// CodeBundleExtractDecodeFailed identifies a malformed or invalid Bundle
	// wire value.
	CodeBundleExtractDecodeFailed derrors.Code = "node.bundle_extract_decode_failed"
	// CodeBundleExtractStagingConflict identifies staging that already exists.
	CodeBundleExtractStagingConflict derrors.Code = "node.bundle_extract_staging_conflict"
	// CodeBundleExtractStagingCreateFailed identifies failure to create the
	// invocation-owned staging directory.
	CodeBundleExtractStagingCreateFailed derrors.Code = "node.bundle_extract_staging_create_failed"
	// CodeBundleExtractMaterializeFailed identifies failure to create or write
	// a known component below staging.
	CodeBundleExtractMaterializeFailed derrors.Code = "node.bundle_extract_materialize_failed"
	// CodeBundleExtractCleanupFailed identifies failure to remove staging after
	// a post-create primary failure.
	CodeBundleExtractCleanupFailed derrors.Code = "node.bundle_extract_cleanup_failed"
)

var (
	// ErrBundleExtractPathInvalid is the stable category sentinel for an
	// invalid Bundle path.
	ErrBundleExtractPathInvalid = derrors.New(
		CodeBundleExtractPathInvalid,
		"bundle path must not be blank",
	)
	// ErrBundleExtractStagingInvalid is the stable category sentinel for an
	// invalid staging path.
	ErrBundleExtractStagingInvalid = derrors.New(
		CodeBundleExtractStagingInvalid,
		"staging path must not be blank",
	)
	// ErrBundleExtractReadFailed is the stable category sentinel for a Bundle
	// file read failure.
	ErrBundleExtractReadFailed = derrors.New(
		CodeBundleExtractReadFailed,
		"bundle file read failed",
	)
	// ErrBundleExtractDecodeFailed is the stable category sentinel for a
	// Bundle wire decode failure.
	ErrBundleExtractDecodeFailed = derrors.New(
		CodeBundleExtractDecodeFailed,
		"bundle wire decode failed",
	)
	// ErrBundleExtractStagingConflict is the stable category sentinel for
	// staging that already exists.
	ErrBundleExtractStagingConflict = derrors.New(
		CodeBundleExtractStagingConflict,
		"staging path already exists",
	)
	// ErrBundleExtractStagingCreateFailed is the stable category sentinel for
	// failure to create staging.
	ErrBundleExtractStagingCreateFailed = derrors.New(
		CodeBundleExtractStagingCreateFailed,
		"staging directory creation failed",
	)
	// ErrBundleExtractMaterializeFailed is the stable category sentinel for
	// failure to materialize a known component.
	ErrBundleExtractMaterializeFailed = derrors.New(
		CodeBundleExtractMaterializeFailed,
		"bundle component materialization failed",
	)
	// ErrBundleExtractCleanupFailed is the stable category sentinel for
	// failure to remove staging after a primary failure.
	ErrBundleExtractCleanupFailed = derrors.New(
		CodeBundleExtractCleanupFailed,
		"staging cleanup failed",
	)
)

// ExtractReport describes the known component files materialized into the
// invocation-owned staging directory.
type ExtractReport struct {
	CoreConfigPath    string
	TrafficPolicyPath string
}

// BundleExtractError exposes the project's structured DomainError as the
// stable error shape for Bundle extraction failures.
type BundleExtractError = derrors.DomainError

// ExtractBundle reads and fully decodes one PM07 Bundle wire file, then
// materializes its known opaque components below a new staging directory.
// Ownership of staging transfers to the caller only on success.
func ExtractBundle(path, staging string) (ExtractReport, error) {
	if strings.TrimSpace(path) == "" {
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractPathInvalid,
			"bundle path must not be blank",
			"path",
			path,
			staging,
			nil,
		)
	}
	if strings.TrimSpace(staging) == "" {
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractStagingInvalid,
			"staging path must not be blank",
			"staging",
			path,
			staging,
			nil,
		)
	}

	wire, err := os.ReadFile(path)
	if err != nil {
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractReadFailed,
			"bundle file read failed",
			"read",
			path,
			staging,
			err,
		)
	}

	var decoded bundle.Bundle
	if err := json.Unmarshal(wire, &decoded); err != nil {
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractDecodeFailed,
			"bundle wire decode failed",
			"decode",
			path,
			staging,
			err,
		)
	}

	if _, err := os.Lstat(staging); err == nil {
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractStagingConflict,
			"staging path already exists",
			"staging_conflict",
			path,
			staging,
			os.ErrExist,
		)
	} else if !errors.Is(err, os.ErrNotExist) {
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractStagingConflict,
			"staging path could not be inspected",
			"staging_conflict",
			path,
			staging,
			err,
		)
	}

	if err := os.Mkdir(staging, 0o755); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ExtractReport{}, bundleExtractError(
				CodeBundleExtractStagingConflict,
				"staging path already exists",
				"staging_conflict",
				path,
				staging,
				err,
			)
		}
		return ExtractReport{}, bundleExtractError(
			CodeBundleExtractStagingCreateFailed,
			"staging directory creation failed",
			"create",
			path,
			staging,
			err,
		)
	}

	cleanupAfterFailure := func(primary error) (ExtractReport, error) {
		if cleanupErr := os.RemoveAll(staging); cleanupErr != nil {
			cleanupFailure := bundleExtractError(
				CodeBundleExtractCleanupFailed,
				"staging cleanup failed",
				"cleanup",
				path,
				staging,
				cleanupErr,
			)
			return ExtractReport{}, errors.Join(primary, cleanupFailure)
		}
		return ExtractReport{}, primary
	}

	materialize := func(target string, payload json.RawMessage) error {
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return bundleExtractError(
				CodeBundleExtractMaterializeFailed,
				"bundle component directory creation failed",
				"materialize",
				path,
				staging,
				err,
			)
		}
		if err := os.WriteFile(target, payload, 0o600); err != nil {
			return bundleExtractError(
				CodeBundleExtractMaterializeFailed,
				"bundle component file write failed",
				"materialize",
				path,
				staging,
				err,
			)
		}
		return nil
	}

	var report ExtractReport
	if payload := decoded.CoreConfig(); payload != nil {
		target := filepath.Join(staging, "core", "config.json")
		if err := materialize(target, payload); err != nil {
			return cleanupAfterFailure(err)
		}
		report.CoreConfigPath = target
	}
	if payload := decoded.TrafficPolicy(); payload != nil {
		target := filepath.Join(staging, "policy", "traffic-policy.json")
		if err := materialize(target, payload); err != nil {
			return cleanupAfterFailure(err)
		}
		report.TrafficPolicyPath = target
	}

	return report, nil
}

func bundleExtractError(code derrors.Code, message, phase, path, staging string, cause error) *BundleExtractError {
	err := derrors.New(code, message).
		WithOp(bundleExtractOp).
		WithContext(
			"event", BundleExtractDiagnostic,
			"phase", phase,
			"path", path,
			"staging", staging,
		)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}
