package core

import (
	"database/sql"
	"errors"
	"log/slog"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	metaGetEvent = "NODE_META_GET"
	metaGetOp    = "core.MetaRepository.GetMeta"

	metaInvalidCode     derrors.Code = "node.meta_invalid"
	metaUnavailableCode derrors.Code = "node.meta_unavailable"
	metaGetFailedCode   derrors.Code = "node.meta_get_failed"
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
