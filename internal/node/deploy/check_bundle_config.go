package deploy

import (
	"errors"

	"github.com/wcyws/xui/internal/contracts/bundle"
)

// ErrBundleCoreUnsupported identifies a Bundle targeting a Core that this
// deployment check does not support.
var ErrBundleCoreUnsupported = errors.New("bundle core type is unsupported")

// CheckBundleConfig checks the materialized candidate configuration for the
// Bundle's target Core. Xray uses the existing candidate checker; other Core
// types are rejected without executing a binary.
func CheckBundleConfig(manifest bundle.Manifest, binary, configPath string) (ConfigCheckResult, error) {
	if manifest.CoreType != "xray" {
		return ConfigCheckResult{RevisionID: manifest.RevisionID}, ErrBundleCoreUnsupported
	}

	return CheckCandidateConfig(manifest.RevisionID, binary, configPath)
}
