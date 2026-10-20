package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
)

// NodeSchema identifies the supported, fully migrated tables/indices
// and migration identities. Data, triggers and migration timestamps are not
// compared: the whole uploaded database, including its history, is restored.
type NodeSchema struct {
	Objects    []string           `json:"objects"`
	Migrations []AppliedMigration `json:"migrations"`
}

func ReadNodeSchema(ctx context.Context, db *sql.DB) (NodeSchema, error) {
	var schema NodeSchema
	rows, err := db.QueryContext(ctx, `SELECT type || ':' || name || ':' || sql FROM sqlite_schema
		WHERE type IN ('table','index') AND sql IS NOT NULL AND name NOT LIKE 'sqlite_%' ORDER BY type,name`)
	if err != nil {
		return schema, err
	}
	for rows.Next() {
		var object string
		if err := rows.Scan(&object); err != nil {
			rows.Close()
			return schema, err
		}
		schema.Objects = append(schema.Objects, object)
	}
	err = errors.Join(rows.Err(), rows.Close())
	if err != nil {
		return schema, err
	}
	rows, err = db.QueryContext(ctx, `SELECT version,name FROM schema_migrations ORDER BY version`)
	if err != nil {
		return schema, err
	}
	for rows.Next() {
		var m AppliedMigration
		if err := rows.Scan(&m.Version, &m.Name); err != nil {
			rows.Close()
			return schema, err
		}
		schema.Migrations = append(schema.Migrations, m)
	}
	return schema, errors.Join(rows.Err(), rows.Close())
}

// ValidateNodeDB adapts ValidateSQLiteDB from MHSanaei/3x-ui,
// 2730e4d071ae7d05225d44930463fccfa89b630e, internal/database/db.go
// (GNU GPL v3). XUI uses its existing database/sql driver, a read-only
// candidate and exact supported schema identities instead of global GORM.
// The caller closes the returned candidate after checking its encrypted rows.
func ValidateNodeDB(ctx context.Context, path string, supported NodeSchema) (*sql.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite", u.String()+"?mode=ro")
	if err != nil {
		return nil, err
	}
	fail := func(cause error) (*sql.DB, error) { return nil, errors.Join(cause, db.Close()) }
	var res string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check;").Scan(&res); err != nil {
		return fail(err)
	}
	if res != "ok" {
		return fail(errors.New("sqlite integrity check failed: " + res))
	}
	schema, err := ReadNodeSchema(ctx, db)
	if err != nil {
		return fail(err)
	}
	if !reflect.DeepEqual(schema, supported) {
		return fail(errors.New("unsupported Node schema or migration identities"))
	}
	return db, nil
}

// RestoreNodeDB is called only after every old DB user and the pool
// have closed. The stage/retain/rename sequence is adapted from 3x-ui
// ImportDB, same commit/license as above (internal/web/service/server.go).
// Unlike that source, XUI keeps unique previous files and WAL/SHM, reports
// every error, and lets the real composition root reopen all dependencies.
func RestoreNodeDB(livePath, candidatePath, retainedDir string) error {
	for _, suffix := range []string{"", "-wal", "-shm"} {
		path := livePath + suffix
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if err := os.Rename(path, filepath.Join(retainedDir, "previous.db"+suffix)); err != nil {
			return err
		}
	}
	if err := os.Rename(candidatePath, livePath); err != nil {
		return fmt.Errorf("install Node database: %w", err)
	}
	return nil
}

// RecoverNodeDB retains the failed installed files, then restores the
// consistent online pre-switch snapshot. No previous copy is overwritten.
// The root makes one explicit attempt to reopen this original database.
func RecoverNodeDB(livePath, snapshotPath, retainedDir string) error {
	for _, suffix := range []string{"", "-wal", "-shm"} {
		path := livePath + suffix
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		if err := os.Rename(path, filepath.Join(retainedDir, "failed.db"+suffix)); err != nil {
			return err
		}
	}
	source, err := os.Open(snapshotPath)
	if err != nil {
		return err
	}
	defer source.Close()
	dst, err := os.OpenFile(livePath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dst, source)
	return errors.Join(copyErr, dst.Close())
}

// SupportedNodeSchema uses the original production migration composition on a
// private empty file, so a damaged target never supplies schema authority.
func SupportedNodeSchema(ctx context.Context, directory string) (NodeSchema, error) {
	dir, err := os.MkdirTemp(directory, ".node-schema-")
	if err != nil {
		return NodeSchema{}, err
	}
	defer os.RemoveAll(dir)
	db, err := OpenStateDB(filepath.Join(dir, "schema.db"))
	if err != nil {
		return NodeSchema{}, err
	}
	if _, err := MigrateStateDB(db); err != nil {
		return NodeSchema{}, errors.Join(err, db.Close())
	}
	schema, err := ReadNodeSchema(ctx, db)
	return schema, errors.Join(err, db.Close())
}
