// Package certificates provides the PM12 certificate profile persistence seam.
package certificates

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	certmodel "github.com/wcyws/xui/internal/controller/certificates"
)

const (
	// EventCertificateRepoCreateProfile identifies the CreateProfile repository
	// operation in diagnostics. It is deliberately safe to emit without profile
	// payload material.
	EventCertificateRepoCreateProfile = "CERTIFICATE_REPO_CREATE_PROFILE"
	// CodeCertificateRepoCreateProfileFailed identifies transaction and
	// persistence failures while creating a certificate profile.
	CodeCertificateRepoCreateProfileFailed derrors.Code = "certificates.repo_create_profile_failed"
	operationCreate                                 = "storecertificates.Repository.CreateProfile"
)

const insertProfileSQL = `
INSERT INTO certificate_profiles (id, name, payload, created_at, updated_at)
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

// CreateProfile inserts one opaque-payload certificate profile. It calls the
// injected transaction runner exactly once for valid input and performs one
// parameterized no-op-on-conflict INSERT in its callback.
func (r *Repository) CreateProfile(ctx context.Context, input certmodel.CertificateProfile) (certmodel.CertificateProfile, error) {
	if ctx == nil {
		return certmodel.CertificateProfile{}, invalidCreateProfileError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return certmodel.CertificateProfile{}, failedCreateProfileError(input, "context", err)
	}
	if err := validateProfile(input); err != nil {
		return certmodel.CertificateProfile{}, invalidCreateProfileError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return certmodel.CertificateProfile{}, unavailableCreateProfileError(input)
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
			insertProfileSQL,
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
			callbackErr = errProfileConflict
			return errProfileConflict
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(err, errProfileConflict) {
			return certmodel.CertificateProfile{}, conflictCreateProfileError(input, err)
		}
		return certmodel.CertificateProfile{}, failedCreateProfileError(input, createProfileFailurePhase(callbackEntered, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return certmodel.CertificateProfile{}, failedCreateProfileError(input, "callback", errors.New("transaction callback did not complete"))
	}
	slog.DebugContext(
		ctx,
		EventCertificateRepoCreateProfile,
		"op", operationCreate,
		"profile_id", input.ID,
	)
	return created, nil
}

var errProfileConflict = errors.New("profile ID already exists")

func validateProfile(input certmodel.CertificateProfile) error {
	if !validProfileText(input.ID) || !validProfileText(input.Name) {
		return errors.New("profile text is invalid")
	}
	if len(input.Payload) == 0 {
		return errors.New("profile payload is empty")
	}
	return nil
}

func validProfileText(value string) bool {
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

func diagnosticProfileError(code derrors.Code, message, phase string, input certmodel.CertificateProfile, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationCreate).
		WithContext(
			"event", EventCertificateRepoCreateProfile,
			"phase", phase,
			"profile_id", input.ID,
		).
		WithWrap(cause)
}

func invalidCreateProfileError(input certmodel.CertificateProfile, phase string) error {
	return diagnosticProfileError(derrors.CodeInvalid, "profile input is invalid", phase, input, nil)
}

func unavailableCreateProfileError(input certmodel.CertificateProfile) error {
	return diagnosticProfileError(derrors.CodeUnavailable, "profile repository is unavailable", "dependencies", input, nil)
}

func conflictCreateProfileError(input certmodel.CertificateProfile, cause error) error {
	return diagnosticProfileError(derrors.CodeConflict, "profile already exists", "insert", input, cause)
}

func failedCreateProfileError(input certmodel.CertificateProfile, phase string, cause error) error {
	return diagnosticProfileError(CodeCertificateRepoCreateProfileFailed, "profile repository create failed", phase, input, cause)
}

func createProfileFailurePhase(callbackEntered bool, callbackErr error, callbackCompleted bool) string {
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
	// EventCertificateRepoListProfiles identifies the ListProfiles repository
	// operation in diagnostics. It is deliberately safe to emit without profile
	// payload material.
	EventCertificateRepoListProfiles = "CERTIFICATE_REPO_LIST_PROFILES"
	// CodeCertificateRepoListProfilesFailed identifies query, scan, iteration,
	// and timestamp failures while reading certificate profiles.
	CodeCertificateRepoListProfilesFailed derrors.Code = "certificates.repo_list_profiles_failed"
	operationList                                      = "storecertificates.Repository.ListProfiles"
)

const selectProfileListSQL = "SELECT id, name, payload, created_at, updated_at FROM certificate_profiles ORDER BY id ASC"

// ListProfiles reads every persisted certificate profile in deterministic ID
// order from the caller-owned, already-migrated database. It is a pure read:
// it never consults the transaction runner, never mutates the database, and
// trusts only caller-owned timestamps written back by CreateProfile. The
// filter is accepted today as an opaque seam so callers depend on this
// signature rather than an unstructured argument list; its contents are
// intentionally ignored until the filter contract is frozen. The diagnostic
// context emits only event/phase; payload material is never logged.
func (r *Repository) ListProfiles(ctx context.Context, filter certmodel.CertificateProfileFilter) ([]certmodel.CertificateProfile, error) {
	if ctx == nil {
		return nil, invalidListError("context")
	}
	if err := ctx.Err(); err != nil {
		return nil, failedListError("context", err)
	}
	if r == nil || r.db == nil {
		return nil, unavailableListError()
	}
	_ = filter

	rows, err := r.db.QueryContext(ctx, selectProfileListSQL)
	if err != nil {
		return nil, failedListError(listQueryFailurePhase(err), err)
	}

	items := make([]certmodel.CertificateProfile, 0)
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
		items = append(items, certmodel.CertificateProfile{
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
			"event", EventCertificateRepoListProfiles,
			"phase", phase,
		).
		WithWrap(cause)
}

func invalidListError(phase string) error {
	return diagnosticListError(derrors.CodeInvalid, "profile list input is invalid", phase, nil)
}

func unavailableListError() error {
	return diagnosticListError(derrors.CodeUnavailable, "profile repository is unavailable", "dependencies", nil)
}

func failedListError(phase string, cause error) error {
	return diagnosticListError(CodeCertificateRepoListProfilesFailed, "profile repository list failed", phase, cause)
}
