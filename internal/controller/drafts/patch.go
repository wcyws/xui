package drafts

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const patchOperation = "drafts.PatchService.PatchDraft"

// Patch carries the independently optional typed groups accepted by
// PatchDraft. A nil field is retained from the current Draft; a non-nil field
// replaces that complete group, including an explicitly empty list or zero
// Core metadata.
type Patch struct {
	Inbounds  *[]InboundConfig
	Outbounds *[]OutboundConfig
	Core      *CoreMetadata
	RawPatch  *RawPatch
}

// PatchRepository is the narrow persistence seam used by PatchService. F21
// supplies the current Draft (creating its explicit empty state when needed),
// while F22 persists and returns the committed result.
type PatchRepository interface {
	DraftWriter
	GetOrCreate(context.Context, string) (Draft, error)
}

// PatchService reads the current Draft, applies only the supplied typed groups,
// advances its version, and delegates one real save.
type PatchService struct {
	repository PatchRepository
}

// NewPatchService binds the caller-owned Draft repository.
func NewPatchService(repository PatchRepository) *PatchService {
	return &PatchService{repository: repository}
}

// PatchDraft applies a structured partial update to one Draft. An empty Patch
// still saves the current Document with the next version, because versioning
// belongs to this service rather than the repository.
func (s *PatchService) PatchDraft(ctx context.Context, nodeID string, patch Patch) (Draft, error) {
	if ctx == nil {
		return Draft{}, patchError(derrors.CodeInvalid, "draft patch input is invalid", "context", nodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return Draft{}, patchError(derrors.CodeInvalid, "draft patch input is invalid", "context", nodeID, err)
	}
	if s == nil || s.repository == nil {
		return Draft{}, patchError(derrors.CodeUnavailable, "draft patch service is unavailable", "dependencies", nodeID, nil)
	}

	current, err := s.repository.GetOrCreate(ctx, nodeID)
	if err != nil {
		return Draft{}, err
	}

	current.Version++
	if patch.Inbounds != nil {
		current.Document.Inbounds = *patch.Inbounds
	}
	if patch.Outbounds != nil {
		current.Document.Outbounds = *patch.Outbounds
	}
	if patch.Core != nil {
		current.Document.Core = *patch.Core
	}
	if patch.RawPatch != nil {
		current.Document.RawPatch = *patch.RawPatch
	}

	saved, err := s.repository.Save(ctx, current)
	if err != nil {
		return Draft{}, err
	}
	return saved, nil
}

func patchError(code derrors.Code, message, phase, nodeID string, cause error) error {
	return derrors.New(code, message).
		WithOp(patchOperation).
		WithContext("phase", phase, "node_id", nodeID).
		WithWrap(cause)
}
