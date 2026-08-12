// Package cloudflare provides the PM12 Cloudflare provider persistence seam.
package cloudflare

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	certificate "github.com/wcyws/xui/internal/controller/certificates"
)

const (
	// EventCloudflareRepoCreateProvider identifies the CreateProvider repository
	// operation in diagnostics. It is deliberately safe to emit without provider
	// token or zone material.
	EventCloudflareRepoCreateProvider = "CLOUDFLARE_REPO_CREATE_PROVIDER"
	// CodeCloudflareRepoCreateProviderFailed identifies transaction and
	// persistence failures while creating a Cloudflare provider.
	CodeCloudflareRepoCreateProviderFailed derrors.Code = "cloudflare.repo_create_provider_failed"
	operationCreate                                     = "storecloudflare.Repository.CreateProvider"
)

const insertProviderSQL = `
INSERT INTO dns_providers (id, name, payload, created_at, updated_at)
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

// CreateProvider inserts one opaque-payload Cloudflare provider. It calls the
// injected transaction runner exactly once for valid input and performs one
// parameterized no-op-on-conflict INSERT in its callback.
func (r *Repository) CreateProvider(ctx context.Context, input certificate.CloudflareProvider) (certificate.CloudflareProvider, error) {
	if ctx == nil {
		return certificate.CloudflareProvider{}, invalidCreateProviderError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return certificate.CloudflareProvider{}, failedCreateProviderError(input, "context", err)
	}
	if err := validateProvider(input); err != nil {
		return certificate.CloudflareProvider{}, invalidCreateProviderError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return certificate.CloudflareProvider{}, unavailableCreateProviderError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted. The payload
	// is cloned so the returned entity never aliases the caller's backing array.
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
			insertProviderSQL,
			input.ID,
			input.Name,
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
			callbackErr = errProviderConflict
			return errProviderConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errProviderConflict) {
			return certificate.CloudflareProvider{}, conflictCreateProviderError(input, err)
		}
		return certificate.CloudflareProvider{}, failedCreateProviderError(input, createProviderFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return certificate.CloudflareProvider{}, failedCreateProviderError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventCloudflareRepoCreateProvider,
		"op", operationCreate,
		"provider_id", input.ID,
	)
	return created, nil
}

var errProviderConflict = errors.New("provider ID already exists")

func validateProvider(input certificate.CloudflareProvider) error {
	if !validProviderText(input.ID) || !validProviderText(input.Name) {
		return errors.New("provider text is invalid")
	}
	if len(input.Payload) == 0 {
		return errors.New("provider payload is empty")
	}
	return nil
}

func validProviderText(value string) bool {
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

func diagnosticProviderError(code derrors.Code, message, phase string, input certificate.CloudflareProvider, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventCloudflareRepoCreateProvider,
			"phase", phase,
			"provider_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateProviderError(input certificate.CloudflareProvider, phase string) error {
	return diagnosticProviderError(derrors.CodeInvalid, "provider input is invalid", phase, input, nil)
}

func unavailableCreateProviderError(input certificate.CloudflareProvider) error {
	return diagnosticProviderError(derrors.CodeUnavailable, "provider repository is unavailable", "dependencies", input, nil)
}

func conflictCreateProviderError(input certificate.CloudflareProvider, cause error) error {
	return diagnosticProviderError(derrors.CodeConflict, "provider already exists", "insert", input, cause)
}

func failedCreateProviderError(input certificate.CloudflareProvider, phase string, cause error) error {
	return diagnosticProviderError(CodeCloudflareRepoCreateProviderFailed, "provider repository create failed", phase, input, cause)
}

func createProviderFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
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
	// EventCloudflareRepoListProviders identifies the ListProviders repository
	// operation in diagnostics. It is deliberately safe to emit without provider
	// token or zone material.
	EventCloudflareRepoListProviders = "CLOUDFLARE_REPO_LIST_PROVIDERS"
	// CodeCloudflareRepoListProvidersFailed identifies query, scan, iteration,
	// and timestamp failures while reading Cloudflare providers.
	CodeCloudflareRepoListProvidersFailed derrors.Code = "cloudflare.repo_list_providers_failed"
	operationList                                      = "storecloudflare.Repository.ListProviders"
)

const selectProviderListSQL = `
SELECT id, name, payload, created_at, updated_at
FROM dns_providers
ORDER BY id ASC`

// ListProviders reads every persisted Cloudflare provider in deterministic ID
// order from the caller-owned, already-migrated database. It is a pure read:
// it never consults the transaction runner, never mutates the database, and
// trusts only caller-owned timestamps written back by CreateProvider. The
// diagnostic context emits only event/phase; payload material is never logged.
func (r *Repository) ListProviders(ctx context.Context) ([]certificate.CloudflareProvider, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}

	rows, err := r.db.QueryContext(ctx, selectProviderListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]certificate.CloudflareProvider, 0)
	for rows.Next() {
		var (
			id, name                   string
			payload                    []byte
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&id, &name, &payload, &createdAtRaw, &updatedAtRaw); err != nil {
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
		items = append(items, certificate.CloudflareProvider{
			ID:        id,
			Name:      name,
			Payload:   payload,
			CreatedAt: createdAt.UTC(),
			UpdatedAt: updatedAt.UTC(),
		})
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
			"event", EventCloudflareRepoListProviders,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "provider list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "provider repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeCloudflareRepoListProvidersFailed, "provider repository list failed", phase, cause)
}

const (
	// EventCloudflareRepoCreateHostname identifies the CreateHostname repository
	// operation in diagnostics. It is deliberately safe to emit without hostname
	// payload material.
	EventCloudflareRepoCreateHostname = "CLOUDFLARE_REPO_CREATE_HOSTNAME"
	// CodeCloudflareRepoCreateHostnameFailed identifies transaction and
	// persistence failures while creating a Cloudflare hostname.
	CodeCloudflareRepoCreateHostnameFailed derrors.Code = "cloudflare.repo_create_hostname_failed"
	operationCreateHostname                          = "storecloudflare.Repository.CreateHostname"
)

const insertHostnameSQL = `
INSERT INTO hostnames (id, provider_id, payload, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(id) DO NOTHING`

var errHostnameConflict = errors.New("hostname ID already exists")

// CreateHostname inserts one opaque-payload Cloudflare hostname bound to a
// provider. It calls the injected transaction runner exactly once for valid
// input and performs one parameterized no-op-on-conflict INSERT in its
// callback. It does not validate that ProviderID references an existing
// provider; that relationship is the callee's responsibility.
func (r *Repository) CreateHostname(ctx context.Context, input certificate.Hostname) (certificate.Hostname, error) {
	if ctx == nil {
		return certificate.Hostname{}, invalidCreateHostnameError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return certificate.Hostname{}, failedCreateHostnameError(input, "context", err)
	}
	if err := validateHostname(input); err != nil {
		return certificate.Hostname{}, invalidCreateHostnameError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return certificate.Hostname{}, unavailableCreateHostnameError(input)
	}

	// The timestamp is intentionally captured once, before entering the
	// transaction, and is used verbatim for both persisted columns and the
	// returned entity. Caller-provided timestamps are never trusted. The payload
	// is cloned so the returned entity never aliases the caller's backing array.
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
			insertHostnameSQL,
			input.ID,
			input.ProviderID,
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
			callbackErr = errHostnameConflict
			return errHostnameConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errHostnameConflict) {
			return certificate.Hostname{}, conflictCreateHostnameError(input, err)
		}
		return certificate.Hostname{}, failedCreateHostnameError(input, createHostnameFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return certificate.Hostname{}, failedCreateHostnameError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventCloudflareRepoCreateHostname,
		"op", operationCreateHostname,
		"hostname_id", input.ID,
	)
	return created, nil
}

func validateHostname(input certificate.Hostname) error {
	if !validProviderText(input.ID) || !validProviderText(input.ProviderID) {
		return errors.New("hostname text is invalid")
	}
	if len(input.Payload) == 0 {
		return errors.New("hostname payload is empty")
	}
	return nil
}

func diagnosticCreateHostnameError(code derrors.Code, message, phase string, input certificate.Hostname, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreateHostname).
		WithContext(
			"event", EventCloudflareRepoCreateHostname,
			"phase", phase,
			"hostname_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateHostnameError(input certificate.Hostname, phase string) error {
	return diagnosticCreateHostnameError(derrors.CodeInvalid, "hostname input is invalid", phase, input, nil)
}

func unavailableCreateHostnameError(input certificate.Hostname) error {
	return diagnosticCreateHostnameError(derrors.CodeUnavailable, "hostname repository is unavailable", "dependencies", input, nil)
}

func conflictCreateHostnameError(input certificate.Hostname, cause error) error {
	return diagnosticCreateHostnameError(derrors.CodeConflict, "hostname already exists", "insert", input, cause)
}

func failedCreateHostnameError(input certificate.Hostname, phase string, cause error) error {
	return diagnosticCreateHostnameError(CodeCloudflareRepoCreateHostnameFailed, "hostname repository create failed", phase, input, cause)
}

func createHostnameFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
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
	// EventCloudflareRepoUpdateHostname identifies the UpdateHostname repository
	// operation in diagnostics. It is deliberately safe to emit without hostname
	// payload material.
	EventCloudflareRepoUpdateHostname = "CLOUDFLARE_REPO_UPDATE_HOSTNAME"
	// CodeCloudflareRepoUpdateHostnameFailed identifies transaction and
	// persistence failures while updating a Cloudflare hostname.
	CodeCloudflareRepoUpdateHostnameFailed derrors.Code = "cloudflare.repo_update_hostname_failed"
	operationUpdateHostname                          = "storecloudflare.Repository.UpdateHostname"
)

const (
	selectHostnameCreatedAtSQL = "SELECT created_at FROM hostnames WHERE id = ?"
	updateHostnameSQL          = "UPDATE hostnames SET provider_id = ?, payload = ?, updated_at = ? WHERE id = ?"
)

var errHostnameUpdateNotFound = errors.New("hostname was not found")

// UpdateHostname replaces the mutable provider_id and payload of one existing
// hostname on the caller-owned database. It calls the injected transaction
// runner exactly once for valid input: the callback first SELECTs the stored
// created_at (mapping a missing row to NotFound) and then UPDATEs the mutable
// columns. The repository owns the updated_at timestamp; caller timestamps are
// never trusted. The payload is cloned so the returned entity never aliases the
// caller's backing array. It does not validate that ProviderID references an
// existing provider; that relationship is the callee's responsibility.
func (r *Repository) UpdateHostname(ctx context.Context, input certificate.Hostname) (certificate.Hostname, error) {
	if ctx == nil {
		return certificate.Hostname{}, invalidUpdateHostnameError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return certificate.Hostname{}, failedUpdateHostnameError(input, "context", err)
	}
	if err := validateHostname(input); err != nil {
		return certificate.Hostname{}, invalidUpdateHostnameError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return certificate.Hostname{}, unavailableUpdateHostnameError(input)
	}

	// Generate one repository-owned UTC timestamp before entering the
	// transaction. The same instant is persisted and returned verbatim; caller
	// timestamps are deliberately ignored. The payload is cloned once so neither
	// the persisted value nor the returned entity aliases the caller's backing
	// array.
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
		if err := tx.QueryRowContext(ctx, selectHostnameCreatedAtSQL, input.ID).Scan(&createdAtRaw); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				callbackErr = errHostnameUpdateNotFound
				return errHostnameUpdateNotFound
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

		if _, err := tx.ExecContext(
			ctx,
			updateHostnameSQL,
			input.ProviderID,
			payload,
			now.Format(time.RFC3339Nano),
			input.ID,
		); err != nil {
			callbackErr = err
			return err
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errHostnameUpdateNotFound) {
			return certificate.Hostname{}, notFoundUpdateHostnameError(input, err)
		}
		return certificate.Hostname{}, failedUpdateHostnameError(input, updateHostnameFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return certificate.Hostname{}, failedUpdateHostnameError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventCloudflareRepoUpdateHostname,
		"op", operationUpdateHostname,
		"phase", "commit",
		"hostname_id", input.ID,
	)
	return certificate.Hostname{
		ID:         input.ID,
		ProviderID: input.ProviderID,
		Payload:    payload,
		CreatedAt:  createdAt,
		UpdatedAt:  now,
	}, nil
}

func diagnosticUpdateHostnameError(code derrors.Code, message, phase string, input certificate.Hostname, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpdateHostname).
		WithContext(
			"event", EventCloudflareRepoUpdateHostname,
			"phase", phase,
			"hostname_id", input.ID,
		).
		WithWrap(cause)
}

func invalidUpdateHostnameError(input certificate.Hostname, phase string) error {
	return diagnosticUpdateHostnameError(derrors.CodeInvalid, "hostname input is invalid", phase, input, nil)
}

func unavailableUpdateHostnameError(input certificate.Hostname) error {
	return diagnosticUpdateHostnameError(derrors.CodeUnavailable, "hostname repository is unavailable", "dependencies", input, nil)
}

func notFoundUpdateHostnameError(input certificate.Hostname, cause error) error {
	return diagnosticUpdateHostnameError(derrors.CodeNotFound, "hostname was not found", "lookup", input, cause)
}

func failedUpdateHostnameError(input certificate.Hostname, phase string, cause error) error {
	return diagnosticUpdateHostnameError(CodeCloudflareRepoUpdateHostnameFailed, "hostname repository update failed", phase, input, cause)
}

func updateHostnameFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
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

const (
	// EventCloudflareRepoListHostnames identifies the ListHostnames repository
	// operation in diagnostics. It is deliberately safe to emit without hostname
	// payload material.
	EventCloudflareRepoListHostnames = "CLOUDFLARE_REPO_LIST_HOSTNAMES"
	// CodeCloudflareRepoListHostnamesFailed identifies query, scan, iteration,
	// and timestamp failures while reading Cloudflare hostnames.
	CodeCloudflareRepoListHostnamesFailed derrors.Code = "cloudflare.repo_list_hostnames_failed"
	operationListHostnames                         = "storecloudflare.Repository.ListHostnames"
)

const selectHostnameListSQL = "SELECT id, provider_id, payload, created_at, updated_at FROM hostnames ORDER BY id ASC"

// ListHostnames reads every persisted Cloudflare hostname in deterministic ID
// order from the caller-owned, already-migrated database. It is a pure read:
// it never consults the transaction runner, never mutates the database, and
// trusts only caller-owned timestamps written back by CreateHostname or
// UpdateHostname. The filter is accepted today as an opaque seam so callers
// depend on this signature rather than an unstructured argument list; its
// contents are intentionally ignored until the filter contract is frozen. The
// diagnostic context emits only event/phase; payload material is never logged.
func (r *Repository) ListHostnames(ctx context.Context, filter certificate.HostnameFilter) ([]certificate.Hostname, error) {
	if ctx == nil {
		return nil, invalidListHostnamesError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListHostnamesError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListHostnamesError()
	}
	_ = filter

	rows, err := r.db.QueryContext(ctx, selectHostnameListSQL)
	if err != nil {
		return nil, failedListHostnamesError(listHostnamesQueryFailurePhase(err), err)
	}

	items := make([]certificate.Hostname, 0)
	for rows.Next() {
		var (
			id, providerID            string
			payload                   []byte
			createdAtRaw, updatedAtRaw string
		)
		if err := rows.Scan(&id, &providerID, &payload, &createdAtRaw, &updatedAtRaw); err != nil {
			_ = rows.Close()
			return nil, failedListHostnamesError("scan", err)
		}
		createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListHostnamesError("parse_created_at", err)
		}
		updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
		if err != nil {
			_ = rows.Close()
			return nil, failedListHostnamesError("parse_updated_at", err)
		}
		items = append(items, certificate.Hostname{
			ID:         id,
			ProviderID: providerID,
			Payload:    payload,
			CreatedAt:  createdAt.UTC(),
			UpdatedAt:  updatedAt.UTC(),
		})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, failedListHostnamesError("rows", err)
	}
	if err := rows.Close(); err != nil {
		return nil, failedListHostnamesError("rows", err)
	}
	return items, nil
}

func listHostnamesQueryFailurePhase(cause error) string {
	if errors.Is(cause, context.Canceled) || errors.Is(cause, context.DeadlineExceeded) {
		return "context"
	}
	return "query"
}

func diagnosticListHostnamesError(code derrors.Code, message, phase string, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationListHostnames).
		WithContext(
			"event", EventCloudflareRepoListHostnames,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListHostnamesError(phase string) error {
	return diagnosticListHostnamesError(derrors.CodeInvalid, "hostname list input is invalid", phase, nil)
}

func unavailableListHostnamesError() error {
	return diagnosticListHostnamesError(derrors.CodeUnavailable, "hostname repository is unavailable", "dependencies", nil)
}

func failedListHostnamesError(phase string, cause error) error {
	return diagnosticListHostnamesError(CodeCloudflareRepoListHostnamesFailed, "hostname repository list failed", phase, cause)
}
