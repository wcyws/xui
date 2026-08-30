package nodes

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	node "github.com/wcyws/xui/internal/controller/nodes"
)

const (
	// EventNodeHostKeyRepo identifies the Node host-key repository operation in
	// diagnostics. It never contains key material.
	EventNodeHostKeyRepo = "NODE_HOST_KEY_REPO"
	// CodeNodeHostKeyRepoFailed identifies transaction and persistence failures
	// while saving one Node host key.
	CodeNodeHostKeyRepoFailed derrors.Code = "nodes.host_key_repo_failed"
	operationSaveHostKey                   = "storenodes.Repository.SaveHostKey"
)

const (
	selectHostKeyNodeSQL = `
SELECT 1
FROM nodes
WHERE id = ?`
	selectHostKeySQL = `
SELECT algorithm, public_key, fingerprint, first_seen_at, updated_at
FROM node_ssh_host_keys
WHERE node_id = ?`
	insertHostKeySQL = `
INSERT INTO node_ssh_host_keys
    (node_id, algorithm, public_key, fingerprint, first_seen_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?)`
	updateHostKeySQL = `
UPDATE node_ssh_host_keys
SET algorithm = ?, public_key = ?, fingerprint = ?, updated_at = ?
WHERE node_id = ?`
)

// SaveHostKey performs the complete first-seen/no-op/replacement decision in
// one transaction. It returns only after that transaction commits; it emits
// no event, leaving post-commit diagnostics to the provider.
func (r *Repository) SaveHostKey(ctx context.Context, input node.HostKeyRecord) (node.HostKeyObservation, error) {
	if ctx == nil {
		return node.HostKeyObservation{}, invalidHostKeyError(input, "context")
	}
	if err := ctx.Err(); err != nil {
		return node.HostKeyObservation{}, failedHostKeyError(input, "context", err)
	}
	if !validNodeText(input.NodeID) || !validNodeText(input.Algorithm) || len(input.MarshaledPublicKey) == 0 || !validNodeText(input.Fingerprint) {
		return node.HostKeyObservation{}, invalidHostKeyError(input, "entity")
	}
	if r == nil || r.db == nil || isNilLike(r.tx) {
		return node.HostKeyObservation{}, unavailableHostKeyError(input, "dependencies")
	}

	var (
		callbackEntered   bool
		callbackCompleted bool
		callbackPhase     = "transaction"
		callbackErr       error
		observation       node.HostKeyObservation
	)
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		callbackEntered = true
		if tx == nil {
			callbackErr = errors.New("transaction callback received nil transaction")
			return callbackErr
		}

		callbackPhase = "node_lookup"
		var exists int
		if err := tx.QueryRowContext(ctx, selectHostKeyNodeSQL, input.NodeID).Scan(&exists); err != nil {
			callbackErr = err
			return err
		}

		callbackPhase = "read"
		var stored hostKeyRow
		err := tx.QueryRowContext(ctx, selectHostKeySQL, input.NodeID).Scan(
			&stored.Algorithm,
			&stored.MarshaledPublicKey,
			&stored.Fingerprint,
			&stored.FirstSeenAt,
			&stored.UpdatedAt,
		)
		if errors.Is(err, sql.ErrNoRows) {
			callbackPhase = "insert"
			now := time.Now().UTC().Format(time.RFC3339Nano)
			result, execErr := tx.ExecContext(
				ctx,
				insertHostKeySQL,
				input.NodeID,
				input.Algorithm,
				input.MarshaledPublicKey,
				input.Fingerprint,
				now,
				now,
			)
			if execErr != nil {
				callbackErr = execErr
				return execErr
			}
			rows, rowsErr := result.RowsAffected()
			if rowsErr != nil {
				callbackErr = rowsErr
				return rowsErr
			}
			if rows != 1 {
				callbackErr = errors.New("host-key insert affected no row")
				return callbackErr
			}
			observation.Change = node.HostKeyFirstSeen
			callbackCompleted = true
			return nil
		}
		if err != nil {
			callbackErr = err
			return err
		}
		if _, err := time.Parse(time.RFC3339Nano, stored.FirstSeenAt); err != nil {
			callbackPhase = "parse_first_seen_at"
			callbackErr = err
			return err
		}
		if _, err := time.Parse(time.RFC3339Nano, stored.UpdatedAt); err != nil {
			callbackPhase = "parse_updated_at"
			callbackErr = err
			return err
		}

		if stored.Algorithm == input.Algorithm && bytes.Equal(stored.MarshaledPublicKey, input.MarshaledPublicKey) {
			observation.Change = node.HostKeyUnchanged
			callbackCompleted = true
			return nil
		}

		callbackPhase = "update"
		result, execErr := tx.ExecContext(
			ctx,
			updateHostKeySQL,
			input.Algorithm,
			input.MarshaledPublicKey,
			input.Fingerprint,
			time.Now().UTC().Format(time.RFC3339Nano),
			input.NodeID,
		)
		if execErr != nil {
			callbackErr = execErr
			return execErr
		}
		rows, rowsErr := result.RowsAffected()
		if rowsErr != nil {
			callbackErr = rowsErr
			return rowsErr
		}
		if rows != 1 {
			callbackErr = errors.New("host-key replacement affected no row")
			return callbackErr
		}
		observation.Change = node.HostKeyReplaced
		observation.PreviousFingerprint = stored.Fingerprint
		callbackCompleted = true
		return nil
	})
	if err != nil {
		if callbackEntered && callbackPhase == "node_lookup" && errors.Is(callbackErr, sql.ErrNoRows) {
			return node.HostKeyObservation{}, notFoundHostKeyError(input, err)
		}
		return node.HostKeyObservation{}, failedHostKeyError(input, hostKeyFailurePhase(callbackEntered, callbackPhase, callbackErr, callbackCompleted), err)
	}
	if !callbackCompleted {
		return node.HostKeyObservation{}, failedHostKeyError(input, "callback", errors.New("transaction callback did not complete"))
	}
	return observation, nil
}

type hostKeyRow struct {
	Algorithm          string
	MarshaledPublicKey []byte
	Fingerprint        string
	FirstSeenAt        string
	UpdatedAt          string
}

func diagnosticHostKeyError(code derrors.Code, message, phase string, input node.HostKeyRecord, cause error) error {
	domainErr := derrors.New(code, message).
		WithOp(operationSaveHostKey).
		WithContext(
			"event", EventNodeHostKeyRepo,
			"phase", phase,
			"node_id", input.NodeID,
		)
	if cause != nil {
		domainErr = domainErr.WithWrap(cause)
	}
	return domainErr
}

func invalidHostKeyError(input node.HostKeyRecord, phase string) error {
	return diagnosticHostKeyError(derrors.CodeInvalid, "host-key input is invalid", phase, input, nil)
}

func unavailableHostKeyError(input node.HostKeyRecord, phase string) error {
	return diagnosticHostKeyError(derrors.CodeUnavailable, "host-key repository is unavailable", phase, input, nil)
}

func notFoundHostKeyError(input node.HostKeyRecord, cause error) error {
	return diagnosticHostKeyError(derrors.CodeNotFound, "node was not found", "node_lookup", input, cause)
}

func failedHostKeyError(input node.HostKeyRecord, phase string, cause error) error {
	return diagnosticHostKeyError(CodeNodeHostKeyRepoFailed, "host-key repository save failed", phase, input, cause)
}

func hostKeyFailurePhase(callbackEntered bool, callbackPhase string, callbackErr error, callbackCompleted bool) string {
	if !callbackEntered {
		return "begin"
	}
	if callbackErr != nil {
		return callbackPhase
	}
	if callbackCompleted {
		return "commit"
	}
	return callbackPhase
}
