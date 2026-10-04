package drafts

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type RevisionListRepository interface {
	ListRevisions(context.Context, string) ([]NodeRevision, error)
}

type RevisionListService struct{ repository RevisionListRepository }

func NewRevisionListService(repository RevisionListRepository) *RevisionListService {
	return &RevisionListService{repository: repository}
}

// ListRevisions returns the repository's original history; no compilation occurs.
func (s *RevisionListService) ListRevisions(ctx context.Context, nodeID string) ([]NodeRevision, error) {
	if s == nil || s.repository == nil {
		return nil, derrors.New(derrors.CodeUnavailable, "revision list service is unavailable").WithOp("drafts.RevisionListService.ListRevisions")
	}
	revisions, err := s.repository.ListRevisions(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	return revisions, nil
}
