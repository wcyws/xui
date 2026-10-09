package drafts

import (
	"context"
	"database/sql"
	"errors"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"time"
)

// AppliedExportSource preserves the immutable revision; Reason describes a missing
// or conflicting pointer. Storage errors remain errors, never empty sources.
type AppliedExportSource struct {
	Frozen     FrozenCompilation
	RevisionID string
	RecordedAt time.Time
	ReadAt     time.Time
	Reason     string
}
type AppliedExportSourceReader struct {
	tx        TxRunner
	drafts    DraftReader
	revisions RevisionReader
}

func NewAppliedExportSourceReader(tx TxRunner, drafts DraftReader, revisions RevisionReader) *AppliedExportSourceReader {
	return &AppliedExportSourceReader{tx, drafts, revisions}
}
func (s *AppliedExportSourceReader) ReadAppliedExportSource(ctx context.Context, nodeID string) (AppliedExportSource, error) {
	var draft Draft
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error { var err error; draft, err = s.drafts.GetTx(ctx, tx, nodeID); return err })
	if err != nil {
		if errors.Is(err, derrors.ErrNotFound) {
			return AppliedExportSource{ReadAt: time.Now().UTC(), Reason: "no_applied_revision"}, nil
		}
		return AppliedExportSource{}, err
	}
	if draft.LastAppliedRevision == "" {
		return AppliedExportSource{ReadAt: time.Now().UTC(), Reason: "no_applied_revision"}, nil
	}
	revision, err := s.revisions.GetRevision(ctx, draft.LastAppliedRevision)
	if err != nil {
		if errors.Is(err, derrors.ErrNotFound) {
			return AppliedExportSource{ReadAt: time.Now().UTC(), Reason: "applied_revision_missing"}, nil
		}
		return AppliedExportSource{}, err
	}
	if revision.Frozen.Draft.NodeID != nodeID {
		return AppliedExportSource{ReadAt: time.Now().UTC(), Reason: "applied_revision_node_mismatch"}, nil
	}
	return AppliedExportSource{Frozen: revision.Frozen, RevisionID: revision.RevisionID, RecordedAt: revision.CreatedAt, ReadAt: time.Now().UTC()}, nil
}
