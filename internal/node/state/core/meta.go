package core

import (
	"database/sql"
	"errors"
	"log/slog"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	// NodeIDMetaKey is the provider-owned exact metadata vocabulary for the
	// authoritative Node identity. Consumers and producers must use this key
	// byte-for-byte; the repository remains generic.
	NodeIDMetaKey = "node.id"

	metaGetEvent = "NODE_META_GET"
	metaGetOp    = "core.MetaRepository.GetMeta"
	metaSetEvent = "NODE_META_SET"
	metaSetOp    = "core.MetaRepository.SetMeta"

	metaInvalidCode     derrors.Code = "node.meta_invalid"
	metaUnavailableCode derrors.Code = "node.meta_unavailable"
	metaGetFailedCode   derrors.Code = "node.meta_get_failed"
	metaSetFailedCode   derrors.Code = "node.meta_set_failed"
)

// MetaRepository reads Node-local metadata from a caller-owned state DB.
// Opening, migrating, and closing the DB remain the caller's responsibility.
type MetaRepository struct {
	db *sql.DB
}

// NewMetaRepository binds a metadata repository to db without opening,
// migrating, or otherwise modifying the database.
func NewMetaRepository(db *sql.DB) *MetaRepository {
	return &MetaRepository{db: db}
}

// GetMeta returns the value stored for the exact, non-blank key. The lookup is
// read-only and preserves the database value byte-for-byte in the returned Go
// string.
func (r *MetaRepository) GetMeta(key string) (string, error) {
	if r == nil {
		return "", metaInvalidError("meta repository must not be nil", key)
	}
	if strings.TrimSpace(key) == "" {
		return "", metaInvalidError("metadata key must not be empty", key)
	}
	if r.db == nil {
		return "", metaUnavailableError(errors.New("database must not be nil"), key)
	}

	var value string
	err := r.db.QueryRow(
		`SELECT value FROM node_meta WHERE key = ?`,
		key,
	).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", derrors.NotFound(
			"node metadata key not found",
			metaGetOp,
			"event", metaGetEvent,
			"key", key,
		)
	}
	if err != nil {
		return "", metaGetFailure(err, key)
	}

	slog.Debug(metaGetEvent, "op", metaGetOp, "key", key)
	return value, nil
}

// SetMeta stores the value for the exact, non-blank key in the caller-owned
// state database. The single UPSERT also refreshes updated_at on replacement.
func (r *MetaRepository) SetMeta(key, value string) error {
	if r == nil {
		return metaSetInvalidError("meta repository must not be nil", key)
	}
	if strings.TrimSpace(key) == "" {
		return metaSetInvalidError("metadata key must not be empty", key)
	}
	if r.db == nil {
		return metaSetUnavailableError(errors.New("database must not be nil"), key)
	}

	_, err := r.db.Exec(`
		INSERT INTO node_meta (key, value, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET
			value = excluded.value,
			updated_at = CURRENT_TIMESTAMP
	`, key, value)
	if err != nil {
		return metaSetFailure(err, key)
	}

	slog.Debug(metaSetEvent, "op", metaSetOp, "key", key)
	return nil
}

func metaInvalidError(message, key string) error {
	return derrors.New(metaInvalidCode, message).
		WithOp(metaGetOp).
		WithContext("event", metaGetEvent, "key", key)
}

func metaUnavailableError(cause error, key string) error {
	return derrors.New(metaUnavailableCode, "node state database is unavailable").
		WithOp(metaGetOp).
		WithContext("event", metaGetEvent, "key", key).
		WithWrap(cause)
}

func metaGetFailure(cause error, key string) error {
	return derrors.New(metaGetFailedCode, "node metadata lookup failed").
		WithOp(metaGetOp).
		WithContext("event", metaGetEvent, "key", key).
		WithWrap(cause)
}

func metaSetInvalidError(message, key string) error {
	return derrors.New(metaInvalidCode, message).
		WithOp(metaSetOp).
		WithContext("event", metaSetEvent, "key", key)
}

func metaSetUnavailableError(cause error, key string) error {
	return derrors.New(metaUnavailableCode, "node state database is unavailable").
		WithOp(metaSetOp).
		WithContext("event", metaSetEvent, "key", key).
		WithWrap(cause)
}

func metaSetFailure(cause error, key string) error {
	return derrors.New(metaSetFailedCode, "node metadata write failed").
		WithOp(metaSetOp).
		WithContext("event", metaSetEvent, "key", key).
		WithWrap(cause)
}
