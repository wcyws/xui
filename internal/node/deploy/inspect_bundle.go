package deploy

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// BundleInspectDiagnostic is the stable diagnostic identity for local Bundle
	// wire-file inspection failures.
	BundleInspectDiagnostic = "NODE_BUNDLE_INSPECT"

	bundleInspectOp = "deploy.InspectBundle"
)

const (
	// CodeBundleInspectPathInvalid identifies an empty or whitespace-only path.
	CodeBundleInspectPathInvalid derrors.Code = "node.bundle_inspect_path_invalid"
	// CodeBundleInspectReadFailed identifies a local Bundle file read failure.
	CodeBundleInspectReadFailed derrors.Code = "node.bundle_inspect_read_failed"
	// CodeBundleInspectDecodeFailed identifies a malformed or invalid Bundle
	// wire value, including a second JSON value after the first one.
	CodeBundleInspectDecodeFailed derrors.Code = "node.bundle_inspect_decode_failed"
)

var (
	// ErrBundleInspectPathInvalid is the stable category sentinel for an
	// invalid Bundle path.
	ErrBundleInspectPathInvalid = derrors.New(
		CodeBundleInspectPathInvalid,
		"bundle path must not be blank",
	)
	// ErrBundleInspectReadFailed is the stable category sentinel for a Bundle
	// file read failure.
	ErrBundleInspectReadFailed = derrors.New(
		CodeBundleInspectReadFailed,
		"bundle file read failed",
	)
	// ErrBundleInspectDecodeFailed is the stable category sentinel for a Bundle
	// wire decode failure.
	ErrBundleInspectDecodeFailed = derrors.New(
		CodeBundleInspectDecodeFailed,
		"bundle wire decode failed",
	)
)

// BundleInspectError exposes the project's structured DomainError as the
// stable error shape for local Bundle inspection failures.
type BundleInspectError = derrors.DomainError

// InspectBundle reads one local Bundle wire JSON file and returns its public
// Manifest view. It deliberately leaves schema, Node identity, Slot, payload,
// and all apply-stage validation to their owning functions. The returned
// Manifest follows bundle.Bundle.Manifest's existing shallow-copy semantics;
// this function does not add a payload deep-copy or immutability guarantee.
func InspectBundle(path string) (bundle.Manifest, error) {
	if strings.TrimSpace(path) == "" {
		return bundle.Manifest{}, bundleInspectError(
			CodeBundleInspectPathInvalid,
			"bundle path must not be blank",
			"path",
			path,
			nil,
		)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return bundle.Manifest{}, bundleInspectError(
			CodeBundleInspectReadFailed,
			"bundle file read failed",
			"read",
			path,
			err,
		)
	}

	var decoded bundle.Bundle
	if err := json.Unmarshal(data, &decoded); err != nil {
		return bundle.Manifest{}, bundleInspectError(
			CodeBundleInspectDecodeFailed,
			"bundle wire decode failed",
			"decode",
			path,
			err,
		)
	}

	return decoded.Manifest(), nil
}

func bundleInspectError(code derrors.Code, message, phase, path string, cause error) *BundleInspectError {
	err := derrors.New(code, message).
		WithOp(bundleInspectOp).
		WithContext(
			"event", BundleInspectDiagnostic,
			"phase", phase,
			"path", path,
		)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}
