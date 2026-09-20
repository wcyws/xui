package drafts

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const revisionCreateOperation = "drafts.RevisionService.CreateRevision"

// RevisionWriter is the persistence seam consumed by RevisionService. The
// repository owns CreatedAt, serialization, and the append-only transaction.
type RevisionWriter interface {
	CreateRevision(context.Context, NodeRevision) (NodeRevision, error)
}

type revisionIDGenerator func() (string, error)

// RevisionService turns one already-frozen compilation into one immutable
// revision. It does not reread, recompile, or own persistence state.
type RevisionService struct {
	writer     RevisionWriter
	generateID revisionIDGenerator
}

// NewRevisionService binds the caller-owned revision writer.
func NewRevisionService(writer RevisionWriter) *RevisionService {
	return newRevisionService(writer, generateRevisionID)
}

func newRevisionService(writer RevisionWriter, generateID revisionIDGenerator) *RevisionService {
	return &RevisionService{writer: writer, generateID: generateID}
}

// CreateRevision generates one opaque revision ID, passes the complete
// FrozenCompilation to the writer once, and returns the writer's persisted
// value. CreatedAt remains zero in the service input so the repository owns it.
func (s *RevisionService) CreateRevision(ctx context.Context, frozen FrozenCompilation) (NodeRevision, error) {
	if ctx == nil {
		return NodeRevision{}, revisionCreateError(derrors.CodeInvalid, "revision create input is invalid", "context", nil)
	}
	if err := ctx.Err(); err != nil {
		return NodeRevision{}, revisionCreateError(derrors.CodeInvalid, "revision create input is invalid", "context", err)
	}
	if s == nil || s.writer == nil || s.generateID == nil {
		return NodeRevision{}, revisionCreateError(derrors.CodeUnavailable, "revision service is unavailable", "dependencies", nil)
	}

	id, err := s.generateID()
	if err != nil {
		return NodeRevision{}, err
	}

	created, err := s.writer.CreateRevision(ctx, NodeRevision{
		RevisionID: id,
		Frozen:     frozen,
	})
	if err != nil {
		return NodeRevision{}, err
	}
	return created, nil
}

func revisionCreateError(code derrors.Code, message, phase string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(revisionCreateOperation).
		WithContext("phase", phase).
		WithWrap(cause)
}

func generateRevisionID() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}
