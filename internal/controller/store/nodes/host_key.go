package nodes

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"net"
	"strconv"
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
SELECT host, ssh_port
FROM nodes
WHERE id = ? AND id NOT IN (SELECT node_id FROM removed_node_registrations)`
	selectHostKeySQL = `
SELECT algorithm, public_key, fingerprint, first_seen_at, updated_at, endpoint, confirmed, trust_version
FROM node_ssh_host_keys
WHERE node_id = ?`
	insertHostKeySQL = `
INSERT INTO node_ssh_host_keys
    (node_id, algorithm, public_key, fingerprint, first_seen_at, updated_at, endpoint, confirmed, trust_version)
VALUES (?, ?, ?, ?, ?, ?, ?, 1, 1)`
	updateHostKeySQL = `
UPDATE node_ssh_host_keys
SET algorithm = ?, public_key = ?, fingerprint = ?, endpoint = ?, confirmed = 1,
    trust_version = trust_version + 1, updated_at = ?
WHERE node_id = ? AND trust_version = ?`
)

// SaveHostKey performs the first-seen/no-op/confirmation-required decision in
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
		var host string
		var port int
		if err := tx.QueryRowContext(ctx, selectHostKeyNodeSQL, input.NodeID).Scan(&host, &port); err != nil {
			callbackErr = err
			return err
		}

		if input.Endpoint != net.JoinHostPort(host, strconv.Itoa(port)) {
			return derrors.New(derrors.CodeConflict, "node endpoint changed; test SSH again")
		}
		callbackPhase = "read"
		var stored hostKeyRow
		err := tx.QueryRowContext(ctx, selectHostKeySQL, input.NodeID).Scan(
			&stored.Algorithm,
			&stored.MarshaledPublicKey,
			&stored.Fingerprint,
			&stored.FirstSeenAt,
			&stored.UpdatedAt, &stored.Endpoint, &stored.Confirmed, &stored.Version,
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
				now, input.Endpoint,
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

		if stored.Confirmed && stored.Endpoint.Valid && stored.Endpoint.String == input.Endpoint && stored.Algorithm == input.Algorithm && bytes.Equal(stored.MarshaledPublicKey, input.MarshaledPublicKey) {
			observation.Change = node.HostKeyUnchanged
			callbackCompleted = true
			return nil
		}

		return &node.SSHTrustRequired{NodeID: input.NodeID, Trusted: stored.trust(), Observed: node.HostKeyCandidate{Endpoint: input.Endpoint, Algorithm: input.Algorithm, Fingerprint: input.Fingerprint}}

	})
	if err != nil {
		var trustErr *node.SSHTrustRequired
		if errors.As(err, &trustErr) {
			return node.HostKeyObservation{}, err
		}
		if code, _ := derrors.CodeOf(err); code == derrors.CodeConflict {
			return node.HostKeyObservation{}, err
		}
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
	Endpoint           sql.NullString
	Confirmed          bool
	Version            int64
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

func (s hostKeyRow) trust() node.SSHTrust {
	var endpoint *string
	if s.Endpoint.Valid {
		value := s.Endpoint.String
		endpoint = &value
	}
	return node.SSHTrust{Endpoint: endpoint, Algorithm: s.Algorithm, Fingerprint: s.Fingerprint, Version: strconv.FormatInt(s.Version, 10), Confirmed: s.Confirmed}
}

func (r *Repository) ReadSSHTrust(ctx context.Context, id string) (node.SSHTrustSnapshot, error) {
	var snapshot node.SSHTrustSnapshot
	var host string
	var port int
	var endpoint, algorithm sql.NullString
	var key []byte
	var version sql.NullInt64
	var confirmed sql.NullBool
	err := r.db.QueryRowContext(ctx, `SELECT n.host, n.ssh_port, n.credential_id, t.endpoint, t.algorithm, t.public_key, t.trust_version, t.confirmed
 FROM nodes n LEFT JOIN node_ssh_host_keys t ON t.node_id = n.id WHERE n.id = ? AND n.id NOT IN (SELECT node_id FROM removed_node_registrations)`, id).Scan(&host, &port, &snapshot.CredentialID, &endpoint, &algorithm, &key, &version, &confirmed)
	if errors.Is(err, sql.ErrNoRows) {
		return snapshot, notFoundHostKeyError(node.HostKeyRecord{NodeID: id}, err)
	}
	if err != nil {
		return snapshot, failedHostKeyError(node.HostKeyRecord{NodeID: id}, "snapshot", err)
	}
	snapshot.Endpoint = net.JoinHostPort(host, strconv.Itoa(port))
	snapshot.TrustEndpoint, snapshot.Algorithm, snapshot.Key = endpoint.String, algorithm.String, string(key)
	if version.Valid {
		snapshot.Version = strconv.FormatInt(version.Int64, 10)
	}
	snapshot.Confirmed = confirmed.Bool
	return snapshot, nil
}

// ConfirmHostKey commits only the observed endpoint at the exact UI trust version.
// The fresh network observation has already completed outside this transaction.
func (r *Repository) ConfirmHostKey(ctx context.Context, input node.HostKeyRecord, expected string) (node.SSHTrust, error) {
	var trusted node.SSHTrust
	err := r.tx.WithTx(ctx, func(tx *sql.Tx) error {
		var host string
		var port int
		if err := tx.QueryRowContext(ctx, selectHostKeyNodeSQL, input.NodeID).Scan(&host, &port); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return notFoundHostKeyError(input, err)
			}
			return err
		}
		if net.JoinHostPort(host, strconv.Itoa(port)) != input.Endpoint {
			return derrors.New(derrors.CodeConflict, "node endpoint changed; test SSH again")
		}
		var stored hostKeyRow
		if err := tx.QueryRowContext(ctx, selectHostKeySQL, input.NodeID).Scan(&stored.Algorithm, &stored.MarshaledPublicKey, &stored.Fingerprint, &stored.FirstSeenAt, &stored.UpdatedAt, &stored.Endpoint, &stored.Confirmed, &stored.Version); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return derrors.New(derrors.CodeConflict, "SSH trust is absent; test SSH first")
			}
			return err
		}
		if strconv.FormatInt(stored.Version, 10) != expected {
			return derrors.New(derrors.CodeConflict, "SSH trust changed; test SSH again")
		}
		result, err := tx.ExecContext(ctx, updateHostKeySQL, input.Algorithm, input.MarshaledPublicKey, input.Fingerprint, input.Endpoint, time.Now().UTC().Format(time.RFC3339Nano), input.NodeID, stored.Version)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return derrors.New(derrors.CodeConflict, "SSH trust changed; test SSH again")
		}
		trusted = node.SSHTrust{Endpoint: &input.Endpoint, Algorithm: input.Algorithm, Fingerprint: input.Fingerprint, Version: strconv.FormatInt(stored.Version+1, 10), Confirmed: true}
		return nil
	})
	if err != nil {
		return node.SSHTrust{}, err
	}
	return trusted, nil
}
