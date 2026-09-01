package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	sqlite "modernc.org/sqlite"
)

const (
	// CodeBackupInvalid identifies an invalid backup request or destination.
	CodeBackupInvalid derrors.Code = "controller.backup_invalid"
	// CodeBackupConflict identifies a destination that already exists.
	CodeBackupConflict derrors.Code = "controller.backup_conflict"
	// CodeBackupFailed identifies a backup that could not be completed.
	CodeBackupFailed derrors.Code = "controller.backup_failed"
)

// BackupInfo identifies the consistent Controller database snapshot created by
// BackupControllerDB.
type BackupInfo struct {
	Path string
}

// BackupControllerDB creates a consistent SQLite snapshot at dest while db
// remains open and caller-owned. It uses SQLite's online backup API so WAL
// content is included in the snapshot.
func BackupControllerDB(ctx context.Context, db *sql.DB, dest string) (BackupInfo, error) {
	var info BackupInfo

	if ctx == nil {
		return info, backupInvalidError(errors.New("context must not be nil"))
	}
	if err := ctx.Err(); err != nil {
		return info, backupFailedError(err)
	}
	if db == nil {
		return info, backupInvalidError(errors.New("database must not be nil"))
	}
	if dest == "" {
		return info, backupInvalidError(errors.New("destination path must not be empty"))
	}

	reservation, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return info, backupConflictError(err)
		}
		return info, backupInvalidError(err)
	}

	cleanup := func(cause error) error {
		if closeErr := reservation.Close(); closeErr != nil {
			cause = errors.Join(cause, closeErr)
		}
		if removeErr := os.Remove(dest); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			cause = errors.Join(cause, fmt.Errorf("remove partial backup %q: %w", dest, removeErr))
		}
		return cause
	}

	conn, err := db.Conn(ctx)
	if err != nil {
		return info, backupFailedError(cleanup(err))
	}
	defer conn.Close()

	if err := conn.Raw(func(driverConn any) error {
		return runSQLiteBackup(ctx, driverConn, dest)
	}); err != nil {
		return info, backupFailedError(cleanup(err))
	}
	if err := reservation.Close(); err != nil {
		if removeErr := os.Remove(dest); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			err = errors.Join(err, fmt.Errorf("remove incomplete backup %q: %w", dest, removeErr))
		}
		return info, backupFailedError(err)
	}

	slog.Default().LogAttrs(ctx, slog.LevelInfo, "DB_BACKUP_DONE", slog.String("path", dest))
	return BackupInfo{Path: dest}, nil
}

type sqliteOnlineBackuper interface {
	NewBackup(string) (*sqlite.Backup, error)
}

func runSQLiteBackup(ctx context.Context, driverConn any, dest string) error {
	backuper, ok := driverConn.(sqliteOnlineBackuper)
	if !ok {
		return fmt.Errorf("sqlite driver connection %T does not support online backup", driverConn)
	}

	backup, err := backuper.NewBackup(dest)
	if err != nil {
		return err
	}

	for {
		if err := ctx.Err(); err != nil {
			return finishSQLiteBackup(backup, err)
		}
		more, err := backup.Step(1)
		if err != nil {
			return finishSQLiteBackup(backup, err)
		}
		if !more {
			if err := ctx.Err(); err != nil {
				return finishSQLiteBackup(backup, err)
			}
			return backup.Finish()
		}
	}
}

func finishSQLiteBackup(backup *sqlite.Backup, cause error) error {
	if finishErr := backup.Finish(); finishErr != nil {
		return errors.Join(cause, finishErr)
	}
	return cause
}

func backupInvalidError(cause error) error {
	return derrors.New(CodeBackupInvalid, "controller database backup request is invalid").
		WithOp("core.BackupControllerDB").
		WithWrap(cause)
}

func backupConflictError(cause error) error {
	return derrors.New(CodeBackupConflict, "controller database backup destination already exists").
		WithOp("core.BackupControllerDB").
		WithWrap(cause)
}

func backupFailedError(cause error) error {
	return derrors.New(CodeBackupFailed, "controller database backup failed").
		WithOp("core.BackupControllerDB").
		WithWrap(cause)
}
