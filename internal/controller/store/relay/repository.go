// Package relay provides the PM11 relay link persistence seam.
package relay

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	relaylink "github.com/wcyws/xui/internal/controller/relay"
)

const (
	// EventRelayRepoCreate identifies the Create repository operation in
	// diagnostics. It is deliberately safe to emit without the relay payload,
	// which is opaque caller-owned bytes.
	EventRelayRepoCreate = "RELAY_REPO_CREATE"
	// CodeRelayRepoCreateFailed identifies transaction and persistence failures
	// while creating a relay link.
	CodeRelayRepoCreateFailed derrors.Code = "relay.repo_create_failed"
	operationCreate                        = "storerelay.Repository.Create"
)

const insertRelayLinkSQL = `
INSERT INTO relay_links
    (id, source_node_id, landing_node_id, payload, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`

// TxRunner is the PM00 transaction seam consumed by a domain repository.
// Implementations own begin/commit/rollback policy; the repository owns only
// its single SQL callback.
type TxRunner interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// Repository binds caller-owned Controller DB and transaction runner. It does
// not open, migrate, health-check, or close the database.
type Repository struct {
	db    *sql.DB
	tx    TxRunner
	query relayQueryer
}

// NewRepository binds db and tx. Production callers pass the same db to
// core.NewTransactor and this constructor explicitly.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

// Create inserts one relay link with its opaque payload. It calls the injected
// transaction runner exactly once for valid input and performs one
// parameterized no-op-on-conflict INSERT in its callback. The repository does
// not parse Payload; it is cloned so the caller retains ownership of its
// backing array, and it is never emitted in diagnostics.
func (r *Repository) Create(ctx context.Context, input relaylink.RelayLink) (relaylink.RelayLink, error) {
	if ctx == nil {
		return relaylink.RelayLink{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return relaylink.RelayLink{}, failedCreateError(input, "context", err)
	}
	if err := validateRelayLink(input); err != nil {
		return relaylink.RelayLink{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return relaylink.RelayLink{}, unavailableCreateError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted.
	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now
	created.Payload = cloneBytes(input.Payload)

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}
		result, err := tx.ExecContext(
			ctx,
			insertRelayLinkSQL,
			input.ID,
			input.SourceNodeID,
			input.LandingNodeID,
			input.Payload,
			now.Format(time.RFC3339Nano),
			now.Format(time.RFC3339Nano),
		)
		if err != nil {
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errRelayConflict
			return errRelayConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errRelayConflict) {
			return relaylink.RelayLink{}, conflictCreateError(input, err)
		}
		return relaylink.RelayLink{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return relaylink.RelayLink{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventRelayRepoCreate,
		"op", operationCreate,
		"relay_id", input.ID,
	)
	return created, nil
}

var errRelayConflict = errors.New("relay link ID already exists")

func validateRelayLink(input relaylink.RelayLink) error {
	if !validRelayText(input.ID) || !validRelayText(input.SourceNodeID) || !validRelayText(input.LandingNodeID) {
		return errors.New("relay link text is invalid")
	}
	if len(input.Payload) == 0 {
		return errors.New("relay link payload is empty")
	}
	return nil
}

func validRelayText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func cloneBytes(input []byte) []byte {
	if input == nil {
		return nil
	}
	return append([]byte(nil), input...)
}

func isNilLike(value any) bool {
	if value == nil {
		return true
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return rv.IsNil()
	default:
		return false
	}
}

func diagnosticError(code derrors.Code, message, phase string, input relaylink.RelayLink, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventRelayRepoCreate,
			"phase", phase,
			"relay_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateError(input relaylink.RelayLink, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "relay link input is invalid", phase, input, nil)
}

func unavailableCreateError(input relaylink.RelayLink) error {
	return diagnosticError(derrors.CodeUnavailable, "relay link repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input relaylink.RelayLink, cause error) error {
	return diagnosticError(derrors.CodeConflict, "relay link already exists", "insert", input, cause)
}

func failedCreateError(input relaylink.RelayLink, phase string, cause error) error {
	return diagnosticError(CodeRelayRepoCreateFailed, "relay link repository create failed", phase, input, cause)
}

func createFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "insert"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

const (
	// EventRelayRepoGet identifies the Get repository operation in
	// diagnostics. It carries no relay material beyond the opaque ID context;
	// Payload is never emitted.
	EventRelayRepoGet = "RELAY_REPO_GET"
	// CodeRelayRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one relay link.
	CodeRelayRepoGetFailed derrors.Code = "relay.repo_get_failed"
	operationGet                        = "storerelay.Repository.Get"
)

const selectRelayGetSQL = `
SELECT id, source_node_id, landing_node_id, payload, created_at, updated_at
FROM relay_links
WHERE id = ?`

// Get reads one relay link by its exact ID from the caller-owned,
// already-migrated database. It is read-only and does not use the repository
// transaction seam; Payload is opaque bytes returned without interpretation,
// and it is never emitted in diagnostics.
func (r *Repository) Get(ctx context.Context, relayID string) (relaylink.RelayLink, error) {
	if ctx == nil {
		return relaylink.RelayLink{}, invalidGetError(relayID, "context")
	}
	if err := ctx.Err(); err != nil {
		return relaylink.RelayLink{}, failedGetError(relayID, "context", err)
	}
	if !validRelayText(relayID) {
		return relaylink.RelayLink{}, invalidGetError(relayID, "entity")
	}
	if r == nil || r.db == nil {
		return relaylink.RelayLink{}, unavailableGetError(relayID)
	}

	var (
		got                    relaylink.RelayLink
		createdRaw, updatedRaw string
	)
	if err := r.readDB().QueryRowContext(ctx, selectRelayGetSQL, relayID).Scan(
		&got.ID,
		&got.SourceNodeID,
		&got.LandingNodeID,
		&got.Payload,
		&createdRaw,
		&updatedRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return relaylink.RelayLink{}, notFoundGetError(relayID, err)
		}
		return relaylink.RelayLink{}, failedGetError(relayID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdRaw)
	if err != nil {
		return relaylink.RelayLink{}, failedGetError(relayID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedRaw)
	if err != nil {
		return relaylink.RelayLink{}, failedGetError(relayID, "parse_updated_at", err)
	}
	got.CreatedAt = createdAt.UTC()
	got.UpdatedAt = updatedAt.UTC()
	return got, nil
}

func getQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticGetError(code derrors.Code, message, phase, relayID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventRelayRepoGet,
			"phase", phase,
			"relay_id", relayID,
		).
		WithWrap(cause)
}

func invalidGetError(relayID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "relay link get input is invalid", phase, relayID, nil)
}

func unavailableGetError(relayID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "relay link repository is unavailable", "dependencies", relayID, nil)
}

func notFoundGetError(relayID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "relay link was not found", "lookup", relayID, cause)
}

func failedGetError(relayID, phase string, cause error) error {
	return diagnosticGetError(CodeRelayRepoGetFailed, "relay link repository get failed", phase, relayID, cause)
}

const (
	// EventRelayRepoUpdate identifies the Update repository operation in
	// diagnostics. Its context carries no relay material beyond the opaque ID;
	// Payload is never emitted.
	EventRelayRepoUpdate = "RELAY_REPO_UPDATE"
	// CodeRelayRepoUpdateFailed identifies transaction and persistence failures
	// while updating a relay link.
	CodeRelayRepoUpdateFailed derrors.Code = "relay.repo_update_failed"
	operationUpdate                        = "storerelay.Repository.Update"
)

const (
	// selectRelayCreatedAtSQL reads the immutable creation timestamp of one
	// relay link so Update can return it without trusting caller input and so a
	// missing row is detected before any mutation.
	selectRelayCreatedAtSQL = `SELECT created_at FROM relay_links WHERE id = ?`

	// updateRelaySQL replaces the mutable fields of one relay link and stamps the
	// repository-owned update time.
	updateRelaySQL = `UPDATE relay_links SET source_node_id = ?, landing_node_id = ?, payload = ?, updated_at = ? WHERE id = ?`
)

// errRelayUpdateNotFound is the in-transaction sentinel for a missing relay
// link. It is returned to the runner so the repository can map it to
// CodeNotFound without conflating a missing row with a genuine query failure.
var errRelayUpdateNotFound = errors.New("relay link was not found")

// Update replaces the mutable fields (source_node_id, landing_node_id, payload)
// of one existing relay link on the caller-owned database. It calls the
// injected transaction runner exactly once for valid input and performs one
// SELECT created_at followed by one UPDATE inside its callback. The repository
// does not parse Payload; it is cloned so the caller retains ownership of its
// backing array, and it is never emitted in diagnostics. The persisted and
// returned update time is repository-owned; caller timestamps are ignored.
func (r *Repository) Update(ctx context.Context, input relaylink.RelayLink) (relaylink.RelayLink, error) {
	if ctx == nil {
		return relaylink.RelayLink{}, invalidUpdateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return relaylink.RelayLink{}, failedUpdateError(input, "context", err)
	}
	if err := validateRelayLink(input); err != nil {
		return relaylink.RelayLink{}, invalidUpdateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return relaylink.RelayLink{}, unavailableUpdateError(input)
	}

	// Capture one repository-owned UTC timestamp before entering the
	// transaction; the same instant is persisted and returned verbatim. Payload
	// is cloned so the caller retains ownership of its backing array.
	now := time.Now().UTC()
	payload := cloneBytes(input.Payload)

	var createdAt time.Time
	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		var createdAtRaw string
		if err := tx.QueryRowContext(ctx, selectRelayCreatedAtSQL, input.ID).Scan(&createdAtRaw); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				callbackErr = errRelayUpdateNotFound
				return errRelayUpdateNotFound
			}
			callbackErr = err
			return err
		}
		parsed, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			callbackErr = err
			return err
		}
		createdAt = parsed.UTC()

		result, err := tx.ExecContext(
			ctx,
			updateRelaySQL,
			input.SourceNodeID,
			input.LandingNodeID,
			payload,
			now.Format(time.RFC3339Nano),
			input.ID,
		)
		if err != nil {
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errRelayUpdateNotFound
			return errRelayUpdateNotFound
		}

		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errRelayUpdateNotFound) {
			return relaylink.RelayLink{}, notFoundUpdateError(input, err)
		}
		return relaylink.RelayLink{}, failedUpdateError(input, updateFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return relaylink.RelayLink{}, failedUpdateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventRelayRepoUpdate,
		"op", operationUpdate,
		"phase", "commit",
		"relay_id", input.ID,
	)
	return relaylink.RelayLink{
		ID:            input.ID,
		SourceNodeID:  input.SourceNodeID,
		LandingNodeID: input.LandingNodeID,
		Payload:       payload,
		CreatedAt:     createdAt,
		UpdatedAt:     now,
	}, nil
}

func updateFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "update"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

func diagnosticUpdateError(code derrors.Code, message, phase string, input relaylink.RelayLink, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdate).
		WithContext(
			"event", EventRelayRepoUpdate,
			"phase", phase,
			"relay_id", input.ID,
		).
		WithWrap(cause)
}

func invalidUpdateError(input relaylink.RelayLink, phase string) error {
	return diagnosticUpdateError(derrors.CodeInvalid, "relay link update input is invalid", phase, input, nil)
}

func unavailableUpdateError(input relaylink.RelayLink) error {
	return diagnosticUpdateError(derrors.CodeUnavailable, "relay link repository is unavailable", "dependencies", input, nil)
}

func notFoundUpdateError(input relaylink.RelayLink, cause error) error {
	return diagnosticUpdateError(derrors.CodeNotFound, "relay link was not found", "lookup", input, cause)
}

func failedUpdateError(input relaylink.RelayLink, phase string, cause error) error {
	return diagnosticUpdateError(CodeRelayRepoUpdateFailed, "relay link repository update failed", phase, input, cause)
}

const (
	// EventRelayRepoList identifies the List repository operation in
	// diagnostics. It carries no relay material beyond the opaque ID context;
	// Payload is never emitted.
	EventRelayRepoList = "RELAY_REPO_LIST"
	// CodeRelayRepoListFailed identifies query, scan, iteration, and timestamp
	// failures while reading relay links.
	CodeRelayRepoListFailed derrors.Code = "relay.repo_list_failed"
	operationList                        = "storerelay.Repository.List"
)

const selectRelayListSQL = "SELECT id, source_node_id, landing_node_id, payload, created_at, updated_at FROM relay_links ORDER BY id ASC"

// List reads every persisted relay link in deterministic ID order from the
// caller-owned, already-migrated database. It is read-only and does not use the
// repository transaction seam; Payload is opaque bytes returned without
// interpretation, and it is never emitted in diagnostics. The filter is
// currently the empty all-relay representation and is intentionally not
// expanded here.
func (r *Repository) List(ctx context.Context, filter relaylink.RelayFilter) ([]relaylink.RelayLink, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.readDB().QueryContext(ctx, selectRelayListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]relaylink.RelayLink, 0)
	for rows.Next() {
		var (
			got                    relaylink.RelayLink
			createdRaw, updatedRaw string
		)
		if err := rows.Scan(&got.ID, &got.SourceNodeID, &got.LandingNodeID, &got.Payload, &createdRaw, &updatedRaw); err != nil {
			_ = rows.Close()
			return nil, failedListError("scan", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_updated_at", err)
		}
		got.CreatedAt = createdAt.UTC()
		got.UpdatedAt = updatedAt.UTC()
		items = append(items, got)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListError("rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListError("rows", err)
	}
	return items, nil
}

func listQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticListError(code derrors.Code, message, phase string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationList).
		WithContext(
			"event", EventRelayRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "relay link list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "relay link repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeRelayRepoListFailed, "relay link repository list failed", phase, cause)
}

const (
	// EventRelayRepoDelete identifies the Delete repository operation in
	// diagnostics. Its context carries no relay material beyond the opaque ID;
	// Payload is never emitted.
	EventRelayRepoDelete = "RELAY_REPO_DELETE"
	// CodeRelayRepoDeleteFailed identifies transaction and persistence failures
	// while deleting a relay link.
	CodeRelayRepoDeleteFailed derrors.Code = "relay.repo_delete_failed"
	operationDelete                        = "storerelay.Repository.Delete"
)

const deleteRelaySQL = `DELETE FROM relay_links WHERE id = ?`

// errRelayDeleteNotFound is the in-transaction sentinel for a missing relay
// link. It is returned to the runner so the repository can map it to
// CodeNotFound without conflating a missing row with a genuine delete failure.
var errRelayDeleteNotFound = errors.New("relay link was not found")

// Delete removes one relay link by its exact ID from the caller-owned,
// already-migrated database. It calls the injected transaction runner exactly
// once for valid input and performs one parameterized DELETE in its callback.
// Payload is opaque and is never emitted in diagnostics.
func (r *Repository) Delete(ctx context.Context, relayID string) error {
	if ctx == nil {
		return invalidDeleteError(relayID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedDeleteError(relayID, "context", err)
	}
	if !validRelayText(relayID) {
		return invalidDeleteError(relayID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableDeleteError(relayID)
	}

	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		result, err := tx.ExecContext(ctx, deleteRelaySQL, relayID)
		if err != nil {
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errRelayDeleteNotFound
			return errRelayDeleteNotFound
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errRelayDeleteNotFound) {
			return notFoundDeleteError(relayID, err)
		}
		return failedDeleteError(relayID, deleteFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedDeleteError(relayID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventRelayRepoDelete,
		"op", operationDelete,
		"phase", "commit",
		"relay_id", relayID,
	)
	return nil
}

func deleteFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "delete"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

func diagnosticDeleteError(code derrors.Code, message, phase, relayID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationDelete).
		WithContext(
			"event", EventRelayRepoDelete,
			"phase", phase,
			"relay_id", relayID,
		).
		WithWrap(cause)
}

func invalidDeleteError(relayID, phase string) error {
	return diagnosticDeleteError(derrors.CodeInvalid, "relay link delete input is invalid", phase, relayID, nil)
}

func unavailableDeleteError(relayID string) error {
	return diagnosticDeleteError(derrors.CodeUnavailable, "relay link repository is unavailable", "dependencies", relayID, nil)
}

func notFoundDeleteError(relayID string, cause error) error {
	return diagnosticDeleteError(derrors.CodeNotFound, "relay link was not found", "delete", relayID, cause)
}

func failedDeleteError(relayID, phase string, cause error) error {
	return diagnosticDeleteError(CodeRelayRepoDeleteFailed, "relay link repository delete failed", phase, relayID, cause)
}
