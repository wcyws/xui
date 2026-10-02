// Package drafts provides the PM17 Node Draft persistence seam.
package drafts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	draft "github.com/wcyws/xui/internal/controller/drafts"
)

const (
	// EventDraftRepoGetOrCreate identifies the GetOrCreate repository event.
	// It contains only the operation, phase, and opaque Node ID.
	EventDraftRepoGetOrCreate = "DRAFT_REPO_GET_OR_CREATE"
	// CodeDraftRepoGetOrCreateFailed identifies SQL, document, timestamp, and
	// transaction failures while reading or creating a Draft.
	CodeDraftRepoGetOrCreateFailed derrors.Code = "drafts.repo_get_or_create_failed"
	operationGetOrCreate                        = "storedrafts.Repository.GetOrCreate"
)

const (
	selectDraftSQL = `
SELECT node_id, draft_version, document, created_at, updated_at, last_applied_revision
FROM node_drafts
WHERE node_id = ?`
	insertDraftSQL = `
INSERT INTO node_drafts
    (node_id, draft_version, document, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)`
)

// TxRunner is the caller-owned transaction seam consumed by the repository.
// The runner owns begin/commit/rollback policy; the repository owns one SQL
// callback.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// Repository binds caller-owned Controller database and transaction runner.
// It does not open, migrate, health-check, or close either dependency.
type Repository struct {
	db *sql.DB
	tx TxRunner
}

// NewRepository binds db and tx. Production callers pass the same db to the
// PM00 transactor and this constructor explicitly.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

// GetOrCreate returns the persisted Draft for nodeID, or creates version one
// with the explicit unconfigured Document when no row exists. A valid call
// uses exactly one caller-owned transaction and never updates an existing row.
func (r *Repository) GetOrCreate(ctx context.Context, nodeID string) (draft.Draft, error) {
	if ctx == nil {
		return draft.Draft{}, invalidGetOrCreateError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return draft.Draft{}, failedGetOrCreateError(nodeID, "context", err)
	}
	if !validNodeID(nodeID) {
		return draft.Draft{}, invalidGetOrCreateError(nodeID, "entity")
	}
	if r == nil || r.db == nil || r.tx == nil {
		return draft.Draft{}, unavailableGetOrCreateError(nodeID)
	}

	now := time.Now().UTC()
	var result draft.Draft
	phase := "transaction"

	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		phase = "query"
		var (
			gotNodeID           string
			gotVersion          int64
			gotDocument         string
			createdAtRaw        string
			updatedAtRaw        string
			lastAppliedRevision string
		)
		scanErr := tx.QueryRowContext(ctx, selectDraftSQL, nodeID).Scan(
			&gotNodeID,
			&gotVersion,
			&gotDocument,
			&createdAtRaw,
			&updatedAtRaw,
			&lastAppliedRevision,
		)
		if scanErr == nil {
			phase = "document"
			decodedDocument, decodeErr := decodeDocument(gotDocument)
			if decodeErr != nil {
				return decodeErr
			}

			phase = "time"
			createdAt, parseErr := parseDraftTime(createdAtRaw)
			if parseErr != nil {
				return parseErr
			}
			updatedAt, parseErr := parseDraftTime(updatedAtRaw)
			if parseErr != nil {
				return parseErr
			}

			result = draft.Draft{
				LastAppliedRevision: lastAppliedRevision,
				NodeID:              gotNodeID,
				Version:             gotVersion,
				Document:            decodedDocument,
				CreatedAt:           createdAt,
				UpdatedAt:           updatedAt,
			}
			phase = "commit"
			return nil
		}
		if !errors.Is(scanErr, sql.ErrNoRows) {
			return scanErr
		}

		phase = "insert"
		newDocument := draft.EmptyDocument()
		encodedDocument, encodeErr := json.Marshal(newDocument)
		if encodeErr != nil {
			return encodeErr
		}
		_, execErr := tx.ExecContext(
			ctx,
			insertDraftSQL,
			nodeID,
			int64(1),
			string(encodedDocument),
			now.Format(time.RFC3339Nano),
			now.Format(time.RFC3339Nano),
		)
		if execErr != nil {
			return execErr
		}

		result = draft.Draft{
			NodeID:    nodeID,
			Version:   1,
			Document:  newDocument,
			CreatedAt: now,
			UpdatedAt: now,
		}
		phase = "commit"
		return nil
	})
	if err != nil {
		return draft.Draft{}, failedGetOrCreateError(nodeID, phase, err)
	}

	slog.DebugContext(
		ctx,
		EventDraftRepoGetOrCreate,
		"op", operationGetOrCreate,
		"phase", "commit",
		"node_id", nodeID,
	)
	return result, nil
}

func validNodeID(nodeID string) bool {
	return nodeID != "" && strings.TrimSpace(nodeID) == nodeID
}

func decodeDocument(raw string) (draft.Document, error) {
	trimmed := bytes.TrimSpace([]byte(raw))
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return draft.Document{}, errors.New("persisted draft document must be a JSON object")
	}

	var document draft.Document
	if err := json.Unmarshal(trimmed, &document); err != nil {
		return draft.Document{}, err
	}
	if document.SchemaVersion != draft.DocumentSchemaVersion {
		return draft.Document{}, errors.New("persisted draft document schema_version is unsupported")
	}
	return document, nil
}

func parseDraftTime(raw string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, err
	}
	return parsed.UTC(), nil
}

func diagnosticGetOrCreateError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGetOrCreate).
		WithContext(
			"event", EventDraftRepoGetOrCreate,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidGetOrCreateError(nodeID, phase string) error {
	return diagnosticGetOrCreateError(derrors.CodeInvalid, "draft node ID is invalid", phase, nodeID, nil)
}

func unavailableGetOrCreateError(nodeID string) error {
	return diagnosticGetOrCreateError(derrors.CodeUnavailable, "draft repository is unavailable", "dependencies", nodeID, nil)
}

func failedGetOrCreateError(nodeID, phase string, cause error) error {
	return diagnosticGetOrCreateError(CodeDraftRepoGetOrCreateFailed, "draft repository get_or_create failed", phase, nodeID, cause)
}
