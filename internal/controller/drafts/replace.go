package drafts

import (
	"context"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const replaceOperation = "drafts.ReplaceService.ReplaceDraft"

// DraftWriter is the persistence seam consumed by the complete replacement
// service. The store owns document encoding, structural checks, and the
// transaction that returns the committed Draft.
type DraftWriter interface {
	Save(context.Context, Draft) (Draft, error)
}

// ReplaceService validates the persisted Draft schema boundary and delegates
// the complete replacement to the existing Draft writer.
type ReplaceService struct {
	writer DraftWriter
}

// NewReplaceService binds the caller-owned Draft writer.
func NewReplaceService(writer DraftWriter) *ReplaceService {
	return &ReplaceService{writer: writer}
}

// ReplaceDraft validates the base document schema, then saves the caller's
// complete Draft once and returns the writer's persisted result. Serialization
// and typed structure validation remain owned by the F22 writer.
func (s *ReplaceService) ReplaceDraft(ctx context.Context, input Draft) (Draft, error) {
	if ctx == nil {
		return Draft{}, replaceError(derrors.CodeInvalid, "draft replacement input is invalid", "context", input.NodeID, nil)
	}
	if err := ctx.Err(); err != nil {
		return Draft{}, replaceError(derrors.CodeInvalid, "draft replacement input is invalid", "context", input.NodeID, err)
	}
	if input.Document.SchemaVersion != DocumentSchemaVersion {
		return Draft{}, replaceError(derrors.CodeInvalid, "draft replacement input is invalid", "schema", input.NodeID, nil)
	}
	if s == nil || s.writer == nil {
		return Draft{}, replaceError(derrors.CodeUnavailable, "draft replacement service is unavailable", "dependencies", input.NodeID, nil)
	}

	saved, err := s.writer.Save(ctx, input)
	if err != nil {
		return Draft{}, err
	}
	return saved, nil
}

func replaceError(code derrors.Code, message, phase, nodeID string, cause error) error {
	return derrors.New(code, message).
		WithOp(replaceOperation).
		WithContext("phase", phase, "node_id", nodeID).
		WithWrap(cause)
}
