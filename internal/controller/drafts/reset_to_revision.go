package drafts

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type RevisionPatcher interface {
	PatchDraft(context.Context, string, Patch) (Draft, error)
}

type ResetService struct {
	revisions RevisionReader
	patcher   RevisionPatcher
}

func NewResetService(revisionReader RevisionReader, patcher RevisionPatcher) *ResetService {
	return &ResetService{revisions: revisionReader, patcher: patcher}
}

// ResetDraftToRevision saves only the historical Document groups as a new Draft.
// Current schema, version, timestamps and applied state belong to PatchDraft.
func (s *ResetService) ResetDraftToRevision(ctx context.Context, nodeID, revisionID string) (Draft, error) {
	if ctx == nil || nodeID == "" || revisionID == "" {
		return Draft{}, resetError(derrors.CodeInvalid, "revision restore input is invalid", nodeID, revisionID)
	}
	if s == nil || s.revisions == nil || s.patcher == nil {
		return Draft{}, resetError(derrors.CodeUnavailable, "revision restore service is unavailable", nodeID, revisionID)
	}
	revision, err := s.revisions.GetRevision(ctx, revisionID)
	if err != nil {
		return Draft{}, err
	}
	if revision.Frozen.Draft.NodeID != nodeID || revision.Frozen.Compiled.NodeID != nodeID {
		return Draft{}, resetError(derrors.CodeConflict, "revision belongs to a different node", nodeID, revisionID)
	}
	document := revision.Frozen.Draft.Document
	saved, err := s.patcher.PatchDraft(ctx, nodeID, Patch{
		Inbounds: &document.Inbounds, Outbounds: &document.Outbounds,
		Core: &document.Core, RawPatch: &document.RawPatch,
	})
	if err != nil {
		return Draft{}, err
	}
	return saved, nil
}

func resetError(code derrors.Code, message, nodeID, revisionID string) error {
	return derrors.New(code, message).WithOp("drafts.ResetService.ResetDraftToRevision").
		WithContext("node_id", nodeID, "revision_id", revisionID)
}
