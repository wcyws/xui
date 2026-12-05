package clients

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

const (
	// EventClientRepoUpsertBinding identifies the binding upsert repository
	// operation. Only opaque node and client IDs are emitted.
	EventClientRepoUpsertBinding = "BINDING_REPO_UPSERT"
	// CodeClientRepoUpsertBindingFailed identifies transaction and persistence
	// failures while upserting a node-client binding.
	CodeClientRepoUpsertBindingFailed derrors.Code = "clients.repo_upsert_binding_failed"
	operationUpsertBinding                         = "storeclients.Repository.UpsertBinding"
)

const (
	selectBindingNodeSQL = `
SELECT 1
FROM nodes
WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)`
	selectBindingClientSQL = `
SELECT 1
FROM clients
WHERE id = ?`
	upsertBindingSQL = `
INSERT INTO node_client_bindings
    (node_id, client_id, inbound_ids, enabled, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(node_id, client_id) DO UPDATE SET
    inbound_ids = excluded.inbound_ids,
    enabled = excluded.enabled,
    updated_at = excluded.updated_at`
	selectBindingSQL = `
SELECT node_id, client_id, inbound_ids, enabled, created_at, updated_at
FROM node_client_bindings
WHERE node_id = ? AND client_id = ?`
)

var (
	errBindingNodeNotFound   = errors.New("binding node reference was not found")
	errBindingClientNotFound = errors.New("binding client reference was not found")
)

// UpsertBinding atomically inserts or updates one caller-owned node-client
// binding. The injected transaction runner is entered once for valid input;
// the returned value is decoded from the row written in that transaction.
func (r *Repository) UpsertBinding(ctx context.Context, input client.NodeClientBinding) (client.NodeClientBinding, error) {
	if ctx == nil {
		return client.NodeClientBinding{}, invalidBindingError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.NodeClientBinding{}, failedBindingError(input, "context", err)
	}
	if err := validateBinding(input); err != nil {
		return client.NodeClientBinding{}, invalidBindingError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return client.NodeClientBinding{}, unavailableBindingError(input)
	}

	inboundIDs := cloneBindingStrings(input.InboundIDs)
	encodedInboundIDs, err := json.Marshal(inboundIDs)
	if err != nil {
		return client.NodeClientBinding{}, failedBindingError(input, "encode", err)
	}
	now := time.Now().UTC()

	callbackEntered := false
	callbackCompleted := false
	callbackPhase := "transaction"
	var callbackErr error
	var persisted client.NodeClientBinding
	err = r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		persisted, callbackErr = writeBinding(ctx, tx, input, encodedInboundIDs, now, &callbackPhase)
		if callbackErr != nil {
			return callbackErr
		}
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if errors.Is(callbackErr, errBindingNodeNotFound) || errors.Is(err, errBindingNodeNotFound) ||
			errors.Is(callbackErr, errBindingClientNotFound) || errors.Is(err, errBindingClientNotFound) {
			return client.NodeClientBinding{}, notFoundBindingError(input, err)
		}
		return client.NodeClientBinding{}, failedBindingError(input, bindingFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return client.NodeClientBinding{}, failedBindingError(input, "callback", errors.New("transaction callback did not complete"))
	}

	slog.DebugContext(
		ctx,
		EventClientRepoUpsertBinding,
		"op", operationUpsertBinding,
		"phase", "commit",
		"node_id", input.NodeID,
		"client_id", input.ClientID,
	)
	return persisted, nil
}

func validateBinding(input client.NodeClientBinding) error {
	if !validBindingText(input.NodeID) || !validBindingText(input.ClientID) {
		return errors.New("binding node or client ID is invalid")
	}
	for _, inboundID := range input.InboundIDs {
		if !validBindingText(inboundID) {
			return errors.New("binding inbound ID is invalid")
		}
	}
	return nil
}

func validBindingText(value string) bool {
	return value != "" && strings.TrimSpace(value) == value
}

func cloneBindingStrings(input []string) []string {
	if input == nil {
		return nil
	}
	return append(make([]string, 0, len(input)), input...)
}

func bindingEnabledValue(enabled bool) int64 {
	if enabled {
		return 1
	}
	return 0
}

func scanBinding(ctx context.Context, queryer sqlQueryer, nodeID, clientID string) (client.NodeClientBinding, error) {
	var (
		inboundIDsRaw string
		enabledValue  int64
		createdAtRaw  string
		updatedAtRaw  string
	)
	if err := queryer.QueryRowContext(ctx, selectBindingSQL, nodeID, clientID).Scan(
		&nodeID,
		&clientID,
		&inboundIDsRaw,
		&enabledValue,
		&createdAtRaw,
		&updatedAtRaw,
	); err != nil {
		return client.NodeClientBinding{}, err
	}
	return decodeBinding(nodeID, clientID, inboundIDsRaw, enabledValue, createdAtRaw, updatedAtRaw)
}

func decodeBinding(nodeID, clientID, inboundIDsRaw string, enabledValue int64, createdAtRaw, updatedAtRaw string) (client.NodeClientBinding, error) {
	if enabledValue != 0 && enabledValue != 1 {
		return client.NodeClientBinding{}, fmt.Errorf("binding enabled value %d is invalid", enabledValue)
	}

	var inboundIDs []string
	if err := json.Unmarshal([]byte(inboundIDsRaw), &inboundIDs); err != nil {
		return client.NodeClientBinding{}, err
	}
	createdAt, err := time.Parse(time.RFC3339Nano, createdAtRaw)
	if err != nil {
		return client.NodeClientBinding{}, err
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updatedAtRaw)
	if err != nil {
		return client.NodeClientBinding{}, err
	}

	return client.NodeClientBinding{
		NodeID:     nodeID,
		ClientID:   clientID,
		InboundIDs: inboundIDs,
		Enabled:    enabledValue == 1,
		CreatedAt:  createdAt.UTC(),
		UpdatedAt:  updatedAt.UTC(),
	}, nil
}

func bindingFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return "transaction"
}

func diagnosticBindingError(code derrors.Code, message, phase string, input client.NodeClientBinding, cause error) *derrors.DomainError {
	return derrors.New(code, message).
		WithOp(operationUpsertBinding).
		WithContext(
			"event", EventClientRepoUpsertBinding,
			"phase", phase,
			"node_id", input.NodeID,
			"client_id", input.ClientID,
		).
		WithWrap(cause)
}

func invalidBindingError(input client.NodeClientBinding, phase string) error {
	return diagnosticBindingError(derrors.CodeInvalid, "node-client binding input is invalid", phase, input, nil)
}

func unavailableBindingError(input client.NodeClientBinding) error {
	return diagnosticBindingError(derrors.CodeUnavailable, "node-client binding repository is unavailable", "dependencies", input, nil)
}

func notFoundBindingError(input client.NodeClientBinding, cause error) error {
	return diagnosticBindingError(derrors.CodeNotFound, "node or client was not found", "lookup", input, cause)
}

func failedBindingError(input client.NodeClientBinding, phase string, cause error) error {
	return diagnosticBindingError(CodeClientRepoUpsertBindingFailed, "node-client binding repository upsert failed", phase, input, cause)
}

// UpsertBindingTx writes through the caller transaction without owning its lifecycle.
func (r *Repository) UpsertBindingTx(ctx context.Context, tx *sql.Tx, input client.NodeClientBinding) (client.NodeClientBinding, error) {
	if ctx == nil {
		return client.NodeClientBinding{}, invalidBindingError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return client.NodeClientBinding{}, failedBindingError(input, "context", err)
	}
	if err := validateBinding(input); err != nil {
		return client.NodeClientBinding{}, invalidBindingError(input, "entity")
	}
	if r == nil || tx == nil {
		return client.NodeClientBinding{}, unavailableBindingError(input)
	}

	inboundIDs := cloneBindingStrings(input.InboundIDs)
	encodedInboundIDs, err := json.Marshal(inboundIDs)
	if err != nil {
		return client.NodeClientBinding{}, failedBindingError(input, "encode", err)
	}
	phase := "node_lookup"
	persisted, err := writeBinding(ctx, tx, input, encodedInboundIDs, time.Now().UTC(), &phase)
	if err != nil {
		if errors.Is(err, errBindingNodeNotFound) || errors.Is(err, errBindingClientNotFound) {
			return client.NodeClientBinding{}, notFoundBindingError(input, err)
		}
		return client.NodeClientBinding{}, failedBindingError(input, phase, err)
	}
	return persisted, nil
}

func writeBinding(ctx context.Context, tx *sql.Tx, input client.NodeClientBinding, encodedInboundIDs []byte, now time.Time, phase *string) (client.NodeClientBinding, error) {
	*phase = "node_lookup"
	var exists int
	var lookupErr error
	if err := tx.QueryRowContext(ctx, selectBindingNodeSQL, input.NodeID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			lookupErr = fmt.Errorf("%w: %w", errBindingNodeNotFound, err)
		} else {
			lookupErr = err
		}
		return client.NodeClientBinding{}, lookupErr
	}

	*phase = "client_lookup"
	if err := tx.QueryRowContext(ctx, selectBindingClientSQL, input.ClientID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			lookupErr = fmt.Errorf("%w: %w", errBindingClientNotFound, err)
		} else {
			lookupErr = err
		}
		return client.NodeClientBinding{}, lookupErr
	}

	*phase = "upsert"
	if _, err := tx.ExecContext(
		ctx,
		upsertBindingSQL,
		input.NodeID,
		input.ClientID,
		string(encodedInboundIDs),
		bindingEnabledValue(input.Enabled),
		now.Format(time.RFC3339Nano),
		now.Format(time.RFC3339Nano),
	); err != nil {
		return client.NodeClientBinding{}, err
	}

	*phase = "readback"
	persisted, err := scanBinding(ctx, tx, input.NodeID, input.ClientID)
	if err != nil {
		return client.NodeClientBinding{}, err
	}
	return persisted, nil
}
