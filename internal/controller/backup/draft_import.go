package backup

import (
	"context"
	"database/sql"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
)

// DraftImportRepository uses only the caller's existing transaction.
type DraftImportRepository interface {
	GetTx(context.Context, *sql.Tx, string) (drafts.Draft, error)
	SaveTx(context.Context, *sql.Tx, drafts.Draft) (drafts.Draft, error)
}

type DraftImportService struct {
	tx         drafts.TxRunner
	repository DraftImportRepository
}

func NewDraftImportService(tx drafts.TxRunner, repository DraftImportRepository) *DraftImportService {
	return &DraftImportService{tx: tx, repository: repository}
}

// ImportNodeDraft replaces only the Document of the exact saved target. The
// existing writer owns timestamps and preserves the target's applied identity.
func (s *DraftImportService) ImportNodeDraft(ctx context.Context, nodeID string, source drafts.Draft) (drafts.Draft, error) {
	if s == nil || s.tx == nil || s.repository == nil {
		return drafts.Draft{}, derrors.New(derrors.CodeUnavailable, "Draft import is unavailable")
	}
	var saved drafts.Draft
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		target, err := s.repository.GetTx(ctx, tx, nodeID)
		if err != nil {
			return err
		}
		target.Version++
		target.Document = source.Document
		saved, err = drafts.NewReplaceService(importDraftTx{s.repository, tx}).ReplaceDraft(ctx, target)
		return err
	})
	if err != nil {
		return drafts.Draft{}, err
	}
	return saved, nil
}

// Reuses templates.copyDraftTx's Save -> SaveTx adapter; no nested transaction.
type importDraftTx struct {
	repository DraftImportRepository
	tx         *sql.Tx
}

func (a importDraftTx) Save(ctx context.Context, input drafts.Draft) (drafts.Draft, error) {
	return a.repository.SaveTx(ctx, a.tx, input)
}
