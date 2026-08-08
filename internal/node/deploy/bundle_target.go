// Package deploy contains Node-local deployment validation and apply seams.
package deploy

import (
	"reflect"
	"strings"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// NodeIDMetaKey is the deploy-owned vocabulary for the Node's local
	// identity metadata. Bundle target validation only reads this key.
	NodeIDMetaKey = "node.id"

	// BundleTargetValidationDiagnostic is the stable diagnostic identity for
	// bundle target validation failures.
	BundleTargetValidationDiagnostic = "NODE_BUNDLE_TARGET_VALIDATE"

	bundleTargetValidationOp = "deploy.BundleTargetValidator.ValidateBundleTarget"
)

const (
	// CodeBundleTargetSchemaUnsupported identifies a blank or unsupported
	// bundle schema version.
	CodeBundleTargetSchemaUnsupported derrors.Code = "node.bundle_target_schema_unsupported"
	// CodeBundleTargetNodeIDBlank identifies a blank or whitespace-only target
	// Node ID.
	CodeBundleTargetNodeIDBlank derrors.Code = "node.bundle_target_node_id_blank"
	// CodeBundleTargetSlotInvalid identifies a slot other than A or B.
	CodeBundleTargetSlotInvalid derrors.Code = "node.bundle_target_slot_invalid"
	// CodeBundleTargetMismatch identifies a target Node ID that does not exact
	// match the local Node ID.
	CodeBundleTargetMismatch derrors.Code = "node.bundle_target_mismatch"
	// CodeBundleTargetValidatorUnavailable identifies a nil validator receiver.
	CodeBundleTargetValidatorUnavailable derrors.Code = "node.bundle_target_validator_unavailable"
	// CodeBundleTargetMetaReaderUnavailable identifies a nil metadata reader.
	CodeBundleTargetMetaReaderUnavailable derrors.Code = "node.bundle_target_meta_reader_unavailable"
	// CodeBundleTargetMetaReadFailed identifies a metadata reader failure. The
	// reader error remains wrapped and is never converted to a mismatch.
	CodeBundleTargetMetaReadFailed derrors.Code = "node.bundle_target_meta_read_failed"
)

// ErrBundleTargetSchemaUnsupported is the stable category sentinel for a
// blank or unsupported bundle schema version.
var ErrBundleTargetSchemaUnsupported = derrors.New(
	CodeBundleTargetSchemaUnsupported,
	"bundle schema version is unsupported",
)

// ErrBundleTargetNodeIDBlank is the stable category sentinel for a blank
// target Node ID.
var ErrBundleTargetNodeIDBlank = derrors.New(
	CodeBundleTargetNodeIDBlank,
	"bundle target Node ID is blank",
)

// ErrBundleTargetSlotInvalid is the stable category sentinel for an invalid
// target slot.
var ErrBundleTargetSlotInvalid = derrors.New(
	CodeBundleTargetSlotInvalid,
	"bundle target slot is invalid",
)

// ErrBundleTargetMismatch is the stable category sentinel for a target Node ID
// that differs from the local Node ID.
var ErrBundleTargetMismatch = derrors.New(
	CodeBundleTargetMismatch,
	"bundle target Node ID does not match local Node ID",
)

// MetaReader is the narrow read-only dependency required to validate a Bundle
// target. *core.MetaRepository satisfies this interface directly.
type MetaReader interface {
	GetMeta(key string) (string, error)
}

// BundleTargetValidator validates a Bundle manifest against the local Node
// identity. It never owns metadata database lifecycle or Bundle payloads.
type BundleTargetValidator struct {
	meta MetaReader
}

// BundleTargetValidationError exposes the project's structured DomainError as
// the stable error shape for this functional validation seam.
type BundleTargetValidationError = derrors.DomainError

// NewBundleTargetValidator binds a read-only metadata reader to the validator.
// A nil reader is retained and causes a structured failure when validation is
// attempted; construction never opens, migrates, or closes a database.
func NewBundleTargetValidator(meta MetaReader) *BundleTargetValidator {
	return &BundleTargetValidator{meta: meta}
}

// ValidateBundleTarget validates manifest fields in order, then reads the
// local Node ID exactly once from node.id and compares it byte-for-byte with
// manifest.NodeID. It does not inspect or mutate any Bundle component payload.
func (v *BundleTargetValidator) ValidateBundleTarget(manifest bundle.Manifest) error {
	if v == nil {
		return bundleTargetError(
			CodeBundleTargetValidatorUnavailable,
			"bundle target validator is unavailable",
			"receiver",
			bundle.Manifest{},
			nil,
		)
	}

	if manifest.SchemaVersion != bundle.SchemaVersionV1 {
		return bundleTargetError(
			CodeBundleTargetSchemaUnsupported,
			"bundle schema version is unsupported",
			"schema",
			manifest,
			nil,
		)
	}
	if strings.TrimSpace(manifest.NodeID) == "" {
		return bundleTargetError(
			CodeBundleTargetNodeIDBlank,
			"bundle target Node ID must not be blank",
			"node_id",
			manifest,
			nil,
		)
	}
	if manifest.Slot != bundle.SlotA && manifest.Slot != bundle.SlotB {
		return bundleTargetError(
			CodeBundleTargetSlotInvalid,
			"bundle target slot must be A or B",
			"slot",
			manifest,
			nil,
		)
	}
	if isNilMetaReader(v.meta) {
		return bundleTargetError(
			CodeBundleTargetMetaReaderUnavailable,
			"bundle target metadata reader is unavailable",
			"metadata_reader",
			manifest,
			nil,
		)
	}

	localNodeID, err := v.meta.GetMeta(NodeIDMetaKey)
	if err != nil {
		return bundleTargetError(
			CodeBundleTargetMetaReadFailed,
			"local Node ID metadata lookup failed",
			"metadata_read",
			manifest,
			err,
		)
	}
	if localNodeID != manifest.NodeID {
		return bundleTargetError(
			CodeBundleTargetMismatch,
			"bundle target Node ID does not match local Node ID",
			"identity_match",
			manifest,
			nil,
		)
	}
	return nil
}

func bundleTargetError(code derrors.Code, message, phase string, manifest bundle.Manifest, cause error) *BundleTargetValidationError {
	err := derrors.New(code, message).
		WithOp(bundleTargetValidationOp).
		WithContext(
			"event", BundleTargetValidationDiagnostic,
			"phase", phase,
			"schema", manifest.SchemaVersion,
			"node_id", manifest.NodeID,
			"slot", manifest.Slot.String(),
		)
	if cause != nil {
		err = err.WithWrap(cause)
	}
	return err
}

func isNilMetaReader(reader MetaReader) bool {
	if reader == nil {
		return true
	}
	value := reflect.ValueOf(reader)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return value.IsNil()
	default:
		return false
	}
}
