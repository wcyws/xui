package backup

import (
	"context"
	"database/sql"
	"encoding/json"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/controller/drafts"
)

// DraftExportService reads the complete saved Draft through the caller's DB.
type DraftExportService struct {
	tx     drafts.TxRunner
	reader drafts.DraftReader
}

func NewDraftExportService(tx drafts.TxRunner, reader drafts.DraftReader) *DraftExportService {
	return &DraftExportService{tx: tx, reader: reader}
}

// ExportNodeDraft returns JSON only after the one read transaction succeeds.
// GetTx owns decoding; no initialization, projection, or save participates.
func (s *DraftExportService) ExportNodeDraft(ctx context.Context, nodeID string) ([]byte, error) {
	if s == nil || s.tx == nil || s.reader == nil {
		return nil, derrors.New(derrors.CodeUnavailable, "Draft export is unavailable")
	}
	var body []byte
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		draft, err := s.reader.GetTx(ctx, tx, nodeID)
		if err != nil {
			return err
		}
		body, err = json.Marshal(draft)
		return err
	})
	if err != nil {
		return nil, err
	}
	return body, nil
}
