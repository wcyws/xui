// Package clients provides the PM04 global Client persistence seam.
package clients

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

const (
	// EventClientRepoCreate identifies the Create repository operation in
	// diagnostics. It is safe to emit: it carries only the opaque client ID.
	EventClientRepoCreate = "CLIENT_REPO_CREATE"
	// CodeClientRepoCreateFailed identifies transaction and persistence
	// failures while creating a client.
	CodeClientRepoCreateFailed derrors.Code = "clients.repo_create_failed"
	operationCreate                         = "storeclients.Repository.Create"
)

const insertClientSQL = `
INSERT INTO global_clients
    (id, vless_id, name, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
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
	db *sql.DB
	tx TxRunner
}

// NewRepository binds db and tx. Production callers pass the same db to
// core.NewTransactor and this constructor explicitly.
func NewRepository(db *sql.DB, tx TxRunner) *Repository {
	return &Repository{db: db, tx: tx}
}

// Create inserts one opaque client. It calls the injected transaction runner
// exactly once for valid input and performs one parameterized
// no-op-on-conflict INSERT in its callback.
func (r *Repository) Create(ctx context.Context, input client.Client) (client.Client, error) {
	if ctx == nil {
		return client.Client{}, invalidCreateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Client{}, failedCreateError(input, "context", err)
	}
	if err := validateClient(input); err != nil {
		return client.Client{}, invalidCreateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.Client{}, unavailableCreateError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted.
	now := time.Now().UTC()
	created := input
	created.CreatedAt = now
	created.UpdatedAt = now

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
			insertClientSQL,
			input.ID,
			input.VLESSID,
			input.Name,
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
			callbackErr = errClientConflict
			return errClientConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errClientConflict) {
			return client.Client{}, conflictCreateError(input, err)
		}
		return client.Client{}, failedCreateError(input, createFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return client.Client{}, failedCreateError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventClientRepoCreate,
		"op", operationCreate,
		"client_id", input.ID,
	)
	return created, nil
}

var errClientConflict = errors.New("client ID already exists")

func validateClient(input client.Client) error {
	if !validClientText(input.ID) || !validClientText(input.VLESSID) || !validClientText(input.Name) {
		return errors.New("client text is invalid")
	}
	return nil
}

func validClientText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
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

func diagnosticError(code derrors.Code, message, phase string, input client.Client, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventClientRepoCreate,
			"phase", phase,
			"client_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateError(input client.Client, phase string) error {
	return diagnosticError(derrors.CodeInvalid, "client input is invalid", phase, input, nil)
}

func unavailableCreateError(input client.Client) error {
	return diagnosticError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", input, nil)
}

func conflictCreateError(input client.Client, cause error) error {
	return diagnosticError(derrors.CodeConflict, "client already exists", "insert", input, cause)
}

func failedCreateError(input client.Client, phase string, cause error) error {
	return diagnosticError(CodeClientRepoCreateFailed, "client repository create failed", phase, input, cause)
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
	// EventClientRepoGet identifies the Get repository operation in
	// diagnostics. It carries no client material beyond the opaque ID context.
	EventClientRepoGet = "CLIENT_REPO_GET"
	// CodeClientRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one client.
	CodeClientRepoGetFailed derrors.Code = "clients.repo_get_failed"
	operationGet                         = "storeclients.Repository.Get"
)

const selectClientGetSQL = `
SELECT id, vless_id, name, created_at, updated_at
FROM global_clients
WHERE id = ?`

// Get reads one opaque client by its exact ID from the caller-owned,
// already-migrated database. It is read-only and does not use the repository
// transaction seam; callers may construct the repository with a nil or
// typed-nil runner.
func (r *Repository) Get(ctx context.Context, clientID string) (client.Client, error) {
	if ctx == nil {
		return client.Client{}, invalidGetError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Client{}, failedGetError(clientID, "context", err)
	}
	if !validClientText(clientID) {
		return client.Client{}, invalidGetError(clientID, "entity")
	}
	if r == nil || r.db == nil {
		return client.Client{}, unavailableGetError(clientID)
	}

	var (
		got                        client.Client
		createdAtRaw, updatedAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectClientGetSQL, clientID).Scan(
		&got.ID,
		&got.VLESSID,
		&got.Name,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return client.Client{}, notFoundGetError(clientID, err)
		}
		return client.Client{}, failedGetError(clientID, getQueryFailurePhase(err), err)
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return client.Client{}, failedGetError(clientID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return client.Client{}, failedGetError(clientID, "parse_updated_at", err)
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

func diagnosticGetError(code derrors.Code, message, phase, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationGet).
		WithContext(
			"event", EventClientRepoGet,
			"phase", phase,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidGetError(clientID, phase string) error {
	return diagnosticGetError(derrors.CodeInvalid, "client get input is invalid", phase, clientID, nil)
}

func unavailableGetError(clientID string) error {
	return diagnosticGetError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", clientID, nil)
}

func notFoundGetError(clientID string, cause error) error {
	return diagnosticGetError(derrors.CodeNotFound, "client was not found", "lookup", clientID, cause)
}

func failedGetError(clientID, phase string, cause error) error {
	return diagnosticGetError(CodeClientRepoGetFailed, "client repository get failed", phase, clientID, cause)
}

const (
	// EventClientRepoUpdate identifies the Update repository operation in
	// diagnostics. Its context carries only the opaque client ID.
	EventClientRepoUpdate = "CLIENT_REPO_UPDATE"
	// CodeClientRepoUpdateFailed identifies transaction and persistence
	// failures while updating a client.
	CodeClientRepoUpdateFailed derrors.Code = "clients.repo_update_failed"
	operationUpdate                         = "storeclients.Repository.Update"
)

const (
	selectClientCreatedAtSQL = `SELECT created_at FROM global_clients WHERE id = ?`
	updateClientSQL          = `UPDATE global_clients SET vless_id = ?, name = ?, updated_at = ? WHERE id = ?`
)

// errClientUpdateNotFound signals that the created_at lookup leg of an update
// targeted a row that does not exist. It is deliberately distinct from
// sql.ErrNoRows so the outer handler can map only the genuine lookup miss to
// CodeNotFound; a zero-rows UPDATE (theoretically impossible after a successful
// SELECT) is classified as a transaction failure instead.
var errClientUpdateNotFound = errors.New("client was not found for update")

// Update replaces the mutable identity fields (vless_id and name) of one
// existing client on the caller-owned, already-migrated database. It uses the
// injected transaction runner exactly once for valid input and returns the
// persisted entity with its stored creation time and a repository-owned update
// time. Caller-supplied timestamps are never trusted.
func (r *Repository) Update(ctx context.Context, input client.Client) (client.Client, error) {
	if ctx == nil {
		return client.Client{}, invalidUpdateError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Client{}, failedUpdateError(input, "context", err)
	}
	if err := validateClient(input); err != nil {
		return client.Client{}, invalidUpdateError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.Client{}, unavailableUpdateError(input)
	}

	// One repository-owned UTC instant is captured before entering the
	// transaction and used verbatim for both the persisted column and the
	// returned entity.
	now := time.Now().UTC()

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
		if err := tx.QueryRowContext(ctx, selectClientCreatedAtSQL, input.ID).Scan(&createdAtRaw); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				callbackErr = errClientUpdateNotFound
				return errClientUpdateNotFound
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
			updateClientSQL,
			input.VLESSID,
			input.Name,
			now.Format(time.RFC3339Nano),
			input.ID,
		)
		if err != nil {
			// A UNIQUE violation on vless_id surfaces here as a generic
			// SQLite driver error, exactly as it does in Create. It is not
			// reclassified as a conflict: it propagates as a transaction
			// failure so the classification stays stable and predictable.
			callbackErr = err
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil {
			callbackErr = err
			return err
		}
		if rows == 0 {
			callbackErr = errors.New("client update affected zero rows after successful lookup")
			return callbackErr
		}

		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errClientUpdateNotFound) {
			return client.Client{}, notFoundUpdateError(input, err)
		}
		return client.Client{}, failedUpdateError(input, updateFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return client.Client{}, failedUpdateError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventClientRepoUpdate,
		"op", operationUpdate,
		"phase", "commit",
		"client_id", input.ID,
	)
	return client.Client{
		ID:        input.ID,
		VLESSID:   input.VLESSID,
		Name:      input.Name,
		CreatedAt: createdAt,
		UpdatedAt: now,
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

func diagnosticUpdateError(code derrors.Code, message, phase string, input client.Client, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdate).
		WithContext(
			"event", EventClientRepoUpdate,
			"phase", phase,
			"client_id", input.ID,
		).
		WithWrap(cause)
}

func invalidUpdateError(input client.Client, phase string) error {
	return diagnosticUpdateError(derrors.CodeInvalid, "client update input is invalid", phase, input, nil)
}

func unavailableUpdateError(input client.Client) error {
	return diagnosticUpdateError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", input, nil)
}

func notFoundUpdateError(input client.Client, cause error) error {
	return diagnosticUpdateError(derrors.CodeNotFound, "client was not found", "lookup", input, cause)
}

func failedUpdateError(input client.Client, phase string, cause error) error {
	return diagnosticUpdateError(CodeClientRepoUpdateFailed, "client repository update failed", phase, input, cause)
}

const (
	// EventClientRepoDelete identifies the Delete repository operation in
	// diagnostics. Its context carries only the opaque client ID.
	EventClientRepoDelete = "CLIENT_REPO_DELETE"
	// CodeClientRepoDeleteFailed identifies transaction and persistence
	// failures while deleting a client.
	CodeClientRepoDeleteFailed derrors.Code = "clients.repo_delete_failed"
	operationDelete                         = "storeclients.Repository.Delete"
)

const deleteClientSQL = `DELETE FROM global_clients WHERE id = ?`

// errClientDeleteNotFound signals that the DELETE targeted a row that does not
// exist. It is deliberately distinct from sql.ErrNoRows so the outer handler
// can map only the genuine zero-rows DELETE to CodeNotFound; any other
// transaction failure propagates as a repository failure instead.
var errClientDeleteNotFound = errors.New("client was not found for delete")

// Delete removes one opaque client by its exact ID from the caller-owned,
// already-migrated database. It uses the injected transaction runner exactly
// once for valid input and performs one parameterized DELETE in its callback.
// No binding-level cascade is performed: the binding table is not implemented
// in this repository seam.
func (r *Repository) Delete(ctx context.Context, clientID string) error {
	if ctx == nil {
		return invalidDeleteError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedDeleteError(clientID, "context", err)
	}
	if !validClientText(clientID) {
		return invalidDeleteError(clientID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableDeleteError(clientID)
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

		result, err := tx.ExecContext(ctx, deleteClientSQL, clientID)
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
			callbackErr = errClientDeleteNotFound
			return errClientDeleteNotFound
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errClientDeleteNotFound) {
			return notFoundDeleteError(clientID, err)
		}
		return failedDeleteError(clientID, deleteFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedDeleteError(clientID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventClientRepoDelete,
		"op", operationDelete,
		"phase", "commit",
		"client_id", clientID,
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

func diagnosticDeleteError(code derrors.Code, message, phase, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationDelete).
		WithContext(
			"event", EventClientRepoDelete,
			"phase", phase,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidDeleteError(clientID, phase string) error {
	return diagnosticDeleteError(derrors.CodeInvalid, "client delete input is invalid", phase, clientID, nil)
}

func unavailableDeleteError(clientID string) error {
	return diagnosticDeleteError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", clientID, nil)
}

func notFoundDeleteError(clientID string, cause error) error {
	return diagnosticDeleteError(derrors.CodeNotFound, "client was not found", "delete", clientID, cause)
}

func failedDeleteError(clientID, phase string, cause error) error {
	return diagnosticDeleteError(CodeClientRepoDeleteFailed, "client repository delete failed", phase, clientID, cause)
}

const (
	// EventClientRepoList identifies the List repository operation in
	// diagnostics. It carries no client material.
	EventClientRepoList = "CLIENT_REPO_LIST"
	// CodeClientRepoListFailed identifies query, scan, iteration, and
	// timestamp failures while reading clients.
	CodeClientRepoListFailed derrors.Code = "clients.repo_list_failed"
	operationList                         = "storeclients.Repository.List"
)

const selectClientListSQL = `
SELECT id, vless_id, name, created_at, updated_at
FROM global_clients
ORDER BY id ASC`

// List reads every persisted client in deterministic ID order from the
// caller-owned, already-migrated database. It is read-only and does not use
// the repository transaction seam; callers may construct the repository with a
// nil or typed-nil runner. The filter is currently the empty all-client
// representation and is intentionally not expanded here.
func (r *Repository) List(ctx context.Context, filter client.ClientFilter) ([]client.Client, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, selectClientListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]client.Client, 0)
	for rows.Next() {
		var (
			got                        client.Client
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&got.ID, &got.VLESSID, &got.Name, &createdAtRaw, &updatedAtRaw); err != nil {
			_ = rows.Close()
			return nil, failedListError("scan", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListError("parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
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
			"event", EventClientRepoList,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "client list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "client repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeClientRepoListFailed, "client repository list failed", phase, cause)
}

const (
	// EventBindingRepoUpsert identifies the UpsertBinding repository operation
	// in diagnostics. Its context carries only the opaque node and client IDs.
	EventBindingRepoUpsert = "BINDING_REPO_UPSERT"
	// CodeBindingRepoUpsertFailed identifies transaction and persistence
	// failures while upserting a node-client binding.
	CodeBindingRepoUpsertFailed derrors.Code = "clients.binding_upsert_failed"
	operationUpsertBinding                  = "storeclients.Repository.UpsertBinding"
)

const (
	selectBindingCreatedAtSQL = `SELECT created_at FROM node_client_bindings WHERE node_id = ? AND client_id = ?`
	insertBindingSQL          = `INSERT INTO node_client_bindings (node_id, client_id, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	updateBindingSQL          = `UPDATE node_client_bindings SET enabled = ?, updated_at = ? WHERE node_id = ? AND client_id = ?`
)

// UpsertBinding writes one node-client binding: if a row for the
// (node_id, client_id) composite key already exists it updates enabled (and
// preserves the stored creation time); otherwise it inserts a new row. It uses
// the injected transaction runner exactly once for valid input and returns the
// persisted entity with its stored (or repository-owned) creation time and a
// repository-owned update time. Caller-supplied timestamps are never trusted.
func (r *Repository) UpsertBinding(ctx context.Context, input client.Binding) (client.Binding, error) {
	if ctx == nil {
		return client.Binding{}, invalidBindingUpsertError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Binding{}, failedBindingUpsertError(input, "context", err)
	}
	if !validClientText(input.NodeID) || !validClientText(input.ClientID) {
		return client.Binding{}, invalidBindingUpsertError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.Binding{}, unavailableBindingUpsertError(input)
	}

	// One repository-owned UTC instant is captured before entering the
	// transaction and used verbatim for both the persisted column(s) and the
	// returned entity.
	now := time.Now().UTC()
	enabled := 0
	if input.Enabled {
		enabled = 1
	}

	var created time.Time
	callbackEntered := false
	callbackCompleted := false
	var callbackErr error
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		// The SELECT created_at leg is the upsert discriminator: a hit drives
		// UPDATE (preserving the stored creation time); a genuine miss drives
		// INSERT (creation time becomes the repository-owned now). Any other
		// scan error is a transaction failure.
		var createdAtRaw string
		scanErr := tx.QueryRowContext(ctx, selectBindingCreatedAtSQL, input.NodeID, input.ClientID).Scan(&createdAtRaw)
		switch {
		case scanErr == nil:
			parsed, perr := time.Parse(time.RFC3339Nano, createdAtRaw)
			if perr != nil {
				callbackErr = perr
				return perr
			}
			created = parsed.UTC()
			if _, eerr := tx.ExecContext(
				ctx,
				updateBindingSQL,
				enabled,
				now.Format(time.RFC3339Nano),
				input.NodeID,
				input.ClientID,
			); eerr != nil {
				callbackErr = eerr
				return eerr
			}
			callbackCompleted = true
			return nil
		case errors.Is(scanErr, sql.ErrNoRows):
			if _, eerr := tx.ExecContext(
				ctx,
				insertBindingSQL,
				input.NodeID,
				input.ClientID,
				enabled,
				now.Format(time.RFC3339Nano),
				now.Format(time.RFC3339Nano),
			); eerr != nil {
				callbackErr = eerr
				return eerr
			}
			created = now
			callbackCompleted = true
			return nil
		default:
			callbackErr = scanErr
			return scanErr
		}
	})
	if err != nil {
		return client.Binding{}, failedBindingUpsertError(input, bindingUpsertFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return client.Binding{}, failedBindingUpsertError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventBindingRepoUpsert,
		"op", operationUpsertBinding,
		"phase", "commit",
		"node_id", input.NodeID,
		"client_id", input.ClientID,
	)
	return client.Binding{
		NodeID:    input.NodeID,
		ClientID:  input.ClientID,
		Enabled:   input.Enabled,
		CreatedAt: created,
		UpdatedAt: now,
	}, nil
}

func bindingUpsertFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return "upsert"
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

func diagnosticBindingUpsertError(code derrors.Code, message, phase string, input client.Binding, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpsertBinding).
		WithContext(
			"event", EventBindingRepoUpsert,
			"phase", phase,
			"node_id", input.NodeID,
			"client_id", input.ClientID,
		).
		WithWrap(cause)
}

func invalidBindingUpsertError(input client.Binding, phase string) error {
	return diagnosticBindingUpsertError(derrors.CodeInvalid, "binding upsert input is invalid", phase, input, nil)
}

func unavailableBindingUpsertError(input client.Binding) error {
	return diagnosticBindingUpsertError(derrors.CodeUnavailable, "binding repository is unavailable", "dependencies", input, nil)
}

func failedBindingUpsertError(input client.Binding, phase string, cause error) error {
	return diagnosticBindingUpsertError(CodeBindingRepoUpsertFailed, "binding repository upsert failed", phase, input, cause)
}

const (
	// EventBindingRepoGet identifies the GetBinding repository operation in
	// diagnostics. Its context carries only the opaque node and client IDs.
	EventBindingRepoGet = "BINDING_REPO_GET"
	// CodeBindingRepoGetFailed identifies query, scan, and timestamp parse
	// failures while reading one node-client binding.
	CodeBindingRepoGetFailed derrors.Code = "clients.binding_get_failed"
	operationBindingGet                  = "storeclients.Repository.GetBinding"
)

const selectBindingGetSQL = `SELECT node_id, client_id, enabled, created_at, updated_at FROM node_client_bindings WHERE node_id = ? AND client_id = ?`

// GetBinding reads one node-client binding by its exact (node_id, client_id)
// composite key from the caller-owned, already-migrated database. It is
// read-only and does not use the repository transaction seam; callers may
// construct the repository with a nil or typed-nil runner.
func (r *Repository) GetBinding(ctx context.Context, nodeID, clientID string) (client.Binding, error) {
	if ctx == nil {
		return client.Binding{}, invalidBindingGetError(nodeID, clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.Binding{}, failedBindingGetError(nodeID, clientID, "context", err)
	}
	if !validClientText(nodeID) || !validClientText(clientID) {
		return client.Binding{}, invalidBindingGetError(nodeID, clientID, "entity")
	}
	if r == nil || r.db == nil {
		return client.Binding{}, unavailableBindingGetError(nodeID, clientID)
	}

	var (
		got                        client.Binding
		enabledInt                 int
		createdAtRaw, updatedAtRaw string
	)
	if err := r.db.QueryRowContext(ctx, selectBindingGetSQL, nodeID, clientID).Scan(
		&got.NodeID,
		&got.ClientID,
		&enabledInt,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return client.Binding{}, notFoundBindingGetError(nodeID, clientID, err)
		}
		return client.Binding{}, failedBindingGetError(nodeID, clientID, bindingGetQueryFailurePhase(err), err)
	}
	got.Enabled = enabledInt == 1

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return client.Binding{}, failedBindingGetError(nodeID, clientID, "parse_created_at", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return client.Binding{}, failedBindingGetError(nodeID, clientID, "parse_updated_at", err)
	}
	got.CreatedAt = createdAt.UTC()
	got.UpdatedAt = updatedAt.UTC()
	return got, nil
}

func bindingGetQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticBindingGetError(code derrors.Code, message, phase, nodeID, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationBindingGet).
		WithContext(
			"event", EventBindingRepoGet,
			"phase", phase,
			"node_id", nodeID,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidBindingGetError(nodeID, clientID, phase string) error {
	return diagnosticBindingGetError(derrors.CodeInvalid, "binding get input is invalid", phase, nodeID, clientID, nil)
}

func unavailableBindingGetError(nodeID, clientID string) error {
	return diagnosticBindingGetError(derrors.CodeUnavailable, "binding repository is unavailable", "dependencies", nodeID, clientID, nil)
}

func notFoundBindingGetError(nodeID, clientID string, cause error) error {
	return diagnosticBindingGetError(derrors.CodeNotFound, "binding was not found", "lookup", nodeID, clientID, cause)
}

func failedBindingGetError(nodeID, clientID, phase string, cause error) error {
	return diagnosticBindingGetError(CodeBindingRepoGetFailed, "binding repository get failed", phase, nodeID, clientID, cause)
}

const (
	// EventBindingRepoListNode identifies the ListBindingsByNode repository
	// operation in diagnostics. Its context carries only the opaque node ID.
	EventBindingRepoListNode = "BINDING_REPO_LIST_NODE"
	// CodeBindingRepoListNodeFailed identifies query, scan, iteration, and
	// timestamp failures while reading bindings scoped to one node.
	CodeBindingRepoListNodeFailed derrors.Code = "clients.binding_list_node_failed"
	operationBindingListNode                  = "storeclients.Repository.ListBindingsByNode"
)

const selectBindingListNodeSQL = `SELECT node_id, client_id, enabled, created_at, updated_at FROM node_client_bindings WHERE node_id = ? ORDER BY client_id ASC`

// ListBindingsByNode reads every persisted node-client binding for one node in
// deterministic client_id order from the caller-owned, already-migrated
// database. It is read-only and does not use the repository transaction seam;
// callers may construct the repository with a nil or typed-nil runner.
func (r *Repository) ListBindingsByNode(ctx context.Context, nodeID string) ([]client.Binding, error) {
	if ctx == nil {
		return nil, invalidBindingListNodeError(nodeID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedBindingListNodeError(nodeID, "context", err)
	}
	if !validClientText(nodeID) {
		return nil, invalidBindingListNodeError(nodeID, "entity")
	}
	if r == nil || r.db == nil {
		return nil, unavailableBindingListNodeError(nodeID)
	}

	rows, err := r.db.QueryContext(ctx, selectBindingListNodeSQL, nodeID)
	if err != nil {
		return nil, failedBindingListNodeError(nodeID, bindingListNodeQueryFailurePhase(err), err)
	}

	items := make([]client.Binding, 0)
	for rows.Next() {
		var (
			got                        client.Binding
			enabledInt                 int
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&got.NodeID, &got.ClientID, &enabledInt, &createdAtRaw, &updatedAtRaw); err != nil {
			_ = rows.Close()
			return nil, failedBindingListNodeError(nodeID, "scan", err)
		}
		got.Enabled = enabledInt == 1
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedBindingListNodeError(nodeID, "parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedBindingListNodeError(nodeID, "parse_updated_at", err)
		}
		got.CreatedAt = createdAt.UTC()
		got.UpdatedAt = updatedAt.UTC()
		items = append(items, got)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedBindingListNodeError(nodeID, "rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedBindingListNodeError(nodeID, "rows", err)
	}
	return items, nil
}

func bindingListNodeQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticBindingListNodeError(code derrors.Code, message, phase, nodeID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationBindingListNode).
		WithContext(
			"event", EventBindingRepoListNode,
			"phase", phase,
			"node_id", nodeID,
		).
		WithWrap(cause)
}

func invalidBindingListNodeError(nodeID, phase string) error {
	return diagnosticBindingListNodeError(derrors.CodeInvalid, "binding list-node input is invalid", phase, nodeID, nil)
}

func unavailableBindingListNodeError(nodeID string) error {
	return diagnosticBindingListNodeError(derrors.CodeUnavailable, "binding repository is unavailable", "dependencies", nodeID, nil)
}

func failedBindingListNodeError(nodeID, phase string, cause error) error {
	return diagnosticBindingListNodeError(CodeBindingRepoListNodeFailed, "binding repository list-node failed", phase, nodeID, cause)
}

const (
	// EventBindingRepoListClient identifies the ListBindingsByClient repository
	// operation in diagnostics. Its context carries only the opaque client ID.
	EventBindingRepoListClient = "BINDING_REPO_LIST_CLIENT"
	// CodeBindingRepoListClientFailed identifies query, scan, iteration, and
	// timestamp failures while reading bindings scoped to one client.
	CodeBindingRepoListClientFailed derrors.Code = "clients.binding_list_client_failed"
	operationBindingListClient                  = "storeclients.Repository.ListBindingsByClient"
)

const selectBindingListClientSQL = `SELECT node_id, client_id, enabled, created_at, updated_at FROM node_client_bindings WHERE client_id = ? ORDER BY node_id ASC`

// ListBindingsByClient reads every persisted node-client binding for one client
// in deterministic node_id order from the caller-owned, already-migrated
// database. It is read-only and does not use the repository transaction seam;
// callers may construct the repository with a nil or typed-nil runner.
func (r *Repository) ListBindingsByClient(ctx context.Context, clientID string) ([]client.Binding, error) {
	if ctx == nil {
		return nil, invalidBindingListClientError(clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedBindingListClientError(clientID, "context", err)
	}
	if !validClientText(clientID) {
		return nil, invalidBindingListClientError(clientID, "entity")
	}
	if r == nil || r.db == nil {
		return nil, unavailableBindingListClientError(clientID)
	}

	rows, err := r.db.QueryContext(ctx, selectBindingListClientSQL, clientID)
	if err != nil {
		return nil, failedBindingListClientError(clientID, bindingListClientQueryFailurePhase(err), err)
	}

	items := make([]client.Binding, 0)
	for rows.Next() {
		var (
			got                        client.Binding
			enabledInt                 int
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&got.NodeID, &got.ClientID, &enabledInt, &createdAtRaw, &updatedAtRaw); err != nil {
			_ = rows.Close()
			return nil, failedBindingListClientError(clientID, "scan", err)
		}
		got.Enabled = enabledInt == 1
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedBindingListClientError(clientID, "parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedBindingListClientError(clientID, "parse_updated_at", err)
		}
		got.CreatedAt = createdAt.UTC()
		got.UpdatedAt = updatedAt.UTC()
		items = append(items, got)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedBindingListClientError(clientID, "rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedBindingListClientError(clientID, "rows", err)
	}
	return items, nil
}

func bindingListClientQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticBindingListClientError(code derrors.Code, message, phase, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationBindingListClient).
		WithContext(
			"event", EventBindingRepoListClient,
			"phase", phase,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidBindingListClientError(clientID, phase string) error {
	return diagnosticBindingListClientError(derrors.CodeInvalid, "binding list-client input is invalid", phase, clientID, nil)
}

func unavailableBindingListClientError(clientID string) error {
	return diagnosticBindingListClientError(derrors.CodeUnavailable, "binding repository is unavailable", "dependencies", clientID, nil)
}

func failedBindingListClientError(clientID, phase string, cause error) error {
	return diagnosticBindingListClientError(CodeBindingRepoListClientFailed, "binding repository list-client failed", phase, clientID, cause)
}

const (
	// EventBindingRepoDelete identifies the DeleteBinding repository operation
	// in diagnostics. Its context carries only the opaque node and client IDs.
	EventBindingRepoDelete = "BINDING_REPO_DELETE"
	// CodeBindingRepoDeleteFailed identifies transaction and persistence
	// failures while deleting a node-client binding.
	CodeBindingRepoDeleteFailed derrors.Code = "clients.binding_delete_failed"
	operationBindingDelete                  = "storeclients.Repository.DeleteBinding"
)

const deleteBindingSQL = `DELETE FROM node_client_bindings WHERE node_id = ? AND client_id = ?`

// errBindingDeleteNotFound signals that the DELETE targeted a row that does not
// exist. It is deliberately distinct from sql.ErrNoRows so the outer handler
// can map only the genuine zero-rows DELETE to CodeNotFound; any other
// transaction failure propagates as a repository failure instead.
var errBindingDeleteNotFound = errors.New("binding was not found for delete")

// DeleteBinding removes one node-client binding by its exact (node_id,
// client_id) composite key from the caller-owned, already-migrated database.
// It uses the injected transaction runner exactly once for valid input and
// performs one parameterized DELETE in its callback.
func (r *Repository) DeleteBinding(ctx context.Context, nodeID, clientID string) error {
	if ctx == nil {
		return invalidBindingDeleteError(nodeID, clientID, "context")
	}
	if err := ctx.Err(); err != nil {
		return failedBindingDeleteError(nodeID, clientID, "context", err)
	}
	if !validClientText(nodeID) || !validClientText(clientID) {
		return invalidBindingDeleteError(nodeID, clientID, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return unavailableBindingDeleteError(nodeID, clientID)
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

		result, err := tx.ExecContext(ctx, deleteBindingSQL, nodeID, clientID)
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
			callbackErr = errBindingDeleteNotFound
			return errBindingDeleteNotFound
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errBindingDeleteNotFound) {
			return notFoundBindingDeleteError(nodeID, clientID, err)
		}
		return failedBindingDeleteError(nodeID, clientID, bindingDeleteFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return failedBindingDeleteError(nodeID, clientID, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventBindingRepoDelete,
		"op", operationBindingDelete,
		"phase", "commit",
		"node_id", nodeID,
		"client_id", clientID,
	)
	return nil
}

func bindingDeleteFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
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

func diagnosticBindingDeleteError(code derrors.Code, message, phase, nodeID, clientID string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationBindingDelete).
		WithContext(
			"event", EventBindingRepoDelete,
			"phase", phase,
			"node_id", nodeID,
			"client_id", clientID,
		).
		WithWrap(cause)
}

func invalidBindingDeleteError(nodeID, clientID, phase string) error {
	return diagnosticBindingDeleteError(derrors.CodeInvalid, "binding delete input is invalid", phase, nodeID, clientID, nil)
}

func unavailableBindingDeleteError(nodeID, clientID string) error {
	return diagnosticBindingDeleteError(derrors.CodeUnavailable, "binding repository is unavailable", "dependencies", nodeID, clientID, nil)
}

func notFoundBindingDeleteError(nodeID, clientID string, cause error) error {
	return diagnosticBindingDeleteError(derrors.CodeNotFound, "binding was not found", "delete", nodeID, clientID, cause)
}

func failedBindingDeleteError(nodeID, clientID, phase string, cause error) error {
	return diagnosticBindingDeleteError(CodeBindingRepoDeleteFailed, "binding repository delete failed", phase, nodeID, clientID, cause)
}
