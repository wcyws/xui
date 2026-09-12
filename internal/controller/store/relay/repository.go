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
	db *sql.DB
	tx TxRunner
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
