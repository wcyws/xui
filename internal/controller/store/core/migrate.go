package core

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	coremigrations "github.com/wcyws/xui/migrations/controller/core"
	_ "modernc.org/sqlite"
)

const (
	// CodeMigrationInvalid identifies a malformed migration definition.
	CodeMigrationInvalid derrors.Code = "controller.migration_invalid"
	// CodeMigrationConflict identifies a duplicate or already-recorded
	// migration version/name conflict.
	CodeMigrationConflict derrors.Code = "controller.migration_conflict"
	// CodeMigrationFailed identifies a migration that could not be committed.
	CodeMigrationFailed derrors.Code = "controller.migration_failed"
	// CodeMigrationMetadata identifies a failure reading or creating the core
	// migration metadata table.
	CodeMigrationMetadata derrors.Code = "controller.migration_metadata"
)

// Migration is one versioned Controller schema change. Up is called with the
// migration transaction; the runner records Version and Name in that same
// transaction only after Up returns nil.
type Migration struct {
	Version int
	Name    string
	Up      func(*sql.Tx) error
}

// AppliedMigration identifies a migration committed by one Migrate call.
type AppliedMigration struct {
	Version int
	Name    string
}

// MigrationReport describes the migrations applied by one call and the
// highest version known to be committed after the call. Applied is empty for
// an idempotent no-op run.
type MigrationReport struct {
	Applied        []AppliedMigration
	CurrentVersion int
}

// MigrationError retains the version and name of the migration that failed.
// Its Err field wraps a PM00 DomainError, which in turn wraps the original
// cause so errors.Is/errors.As can inspect both the stable code and cause.
type MigrationError struct {
	Version int
	Name    string
	Err     error
}

// Error implements error.
func (e *MigrationError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return fmt.Sprintf("migration %d (%s) failed: %v", e.Version, e.Name, e.Err)
}

// Unwrap exposes the structured failure and its underlying cause.
func (e *MigrationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// Migrator applies Controller migrations using an explicitly injected DB and
// migration list. NewMigrator copies the list so later caller mutations do
// not change the runner's contract.
type Migrator struct {
	db         *sql.DB
	migrations []Migration
}

// NewMigrator constructs a migration runner for db and migrations. Definition
// validation is deliberately deferred to Migrate so invalid and duplicate
// versions are rejected immediately before any database write.
func NewMigrator(db *sql.DB, migrations []Migration) *Migrator {
	return &Migrator{
		db:         db,
		migrations: append([]Migration(nil), migrations...),
	}
}

// Migrate creates the core metadata table, then applies each not-yet-recorded
// migration in ascending Version order. Each migration's schema change and
// metadata record share one transaction. A successful rerun is a no-op.
func (m *Migrator) Migrate(ctx context.Context) (MigrationReport, error) {
	var report MigrationReport

	if ctx == nil {
		return report, invalidMigrationError("context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	if m == nil || m.db == nil {
		return report, invalidMigrationError("database must not be nil")
	}

	migrations, err := normalizeMigrations(m.migrations)
	if err != nil {
		return report, err
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}

	if _, err := m.db.ExecContext(ctx, coremigrations.CreateSchemaMigrationsSQL); err != nil {
		return report, metadataError("create migration metadata table", err)
	}

	applied, currentVersion, err := loadApplied(ctx, m.db)
	if err != nil {
		return report, err
	}
	report.CurrentVersion = currentVersion

	for _, migration := range migrations {
		if recorded, ok := applied[migration.Version]; ok {
			if recorded.Name != migration.Name {
				return report, migrationConflictError(
					migration,
					fmt.Sprintf("metadata records name %q", recorded.Name),
				)
			}
			continue
		}

		if err := ctx.Err(); err != nil {
			return report, err
		}
		tx, err := m.db.BeginTx(ctx, nil)
		if err != nil {
			return report, migrationFailure(migration, err)
		}

		if err := ctx.Err(); err != nil {
			_ = tx.Rollback()
			return report, migrationFailure(migration, err)
		}
		if err := migration.Up(tx); err != nil {
			_ = tx.Rollback()
			return report, migrationFailure(migration, err)
		}
		if err := ctx.Err(); err != nil {
			_ = tx.Rollback()
			return report, migrationFailure(migration, err)
		}

		if _, err := tx.ExecContext(
			ctx,
			"INSERT INTO "+coremigrations.SchemaMigrationsTable+" (version, name) VALUES (?, ?)",
			migration.Version,
			migration.Name,
		); err != nil {
			_ = tx.Rollback()
			return report, migrationFailure(migration, err)
		}
		if err := ctx.Err(); err != nil {
			_ = tx.Rollback()
			return report, migrationFailure(migration, err)
		}
		if err := tx.Commit(); err != nil {
			return report, migrationFailure(migration, err)
		}

		record := AppliedMigration{Version: migration.Version, Name: migration.Name}
		applied[migration.Version] = record
		report.Applied = append(report.Applied, record)
		if migration.Version > report.CurrentVersion {
			report.CurrentVersion = migration.Version
		}
	}

	return report, nil
}

func normalizeMigrations(input []Migration) ([]Migration, error) {
	migrations := append([]Migration(nil), input...)
	seen := make(map[int]struct{}, len(migrations))
	for _, migration := range migrations {
		if migration.Version <= 0 {
			return nil, invalidMigrationErrorWithDefinition(
				migration,
				"version must be a positive integer",
			)
		}
		if strings.TrimSpace(migration.Name) == "" {
			return nil, invalidMigrationErrorWithDefinition(migration, "name must not be empty")
		}
		if migration.Up == nil {
			return nil, invalidMigrationErrorWithDefinition(migration, "up function must not be nil")
		}
		if _, exists := seen[migration.Version]; exists {
			return nil, migrationConflictError(migration, "version appears more than once")
		}
		seen[migration.Version] = struct{}{}
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})
	return migrations, nil
}

func loadApplied(ctx context.Context, db *sql.DB) (map[int]AppliedMigration, int, error) {
	rows, err := db.QueryContext(
		ctx,
		"SELECT version, name FROM "+coremigrations.SchemaMigrationsTable+" ORDER BY version",
	)
	if err != nil {
		return nil, 0, metadataError("read migration metadata", err)
	}
	defer rows.Close()

	applied := make(map[int]AppliedMigration)
	currentVersion := 0
	for rows.Next() {
		var record AppliedMigration
		if err := rows.Scan(&record.Version, &record.Name); err != nil {
			return nil, 0, metadataError("scan migration metadata", err)
		}
		applied[record.Version] = record
		if record.Version > currentVersion {
			currentVersion = record.Version
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, metadataError("read migration metadata rows", err)
	}
	return applied, currentVersion, nil
}

func invalidMigrationError(message string) error {
	return derrors.New(CodeMigrationInvalid, message).WithOp("core.Migrator.Migrate")
}

func invalidMigrationErrorWithDefinition(migration Migration, message string) error {
	return derrors.New(CodeMigrationInvalid, message).
		WithOp("core.Migrator.Migrate").
		WithContext("version", strconv.Itoa(migration.Version), "name", migration.Name)
}

func migrationConflictError(migration Migration, message string) error {
	return derrors.New(CodeMigrationConflict, message).
		WithOp("core.Migrator.Migrate").
		WithContext("version", strconv.Itoa(migration.Version), "name", migration.Name)
}

func migrationFailure(migration Migration, cause error) error {
	structured := derrors.New(CodeMigrationFailed, "controller migration failed").
		WithOp("core.Migrator.Migrate").
		WithContext("version", strconv.Itoa(migration.Version), "name", migration.Name).
		WithWrap(cause)
	return &MigrationError{
		Version: migration.Version,
		Name:    migration.Name,
		Err:     structured,
	}
}

func metadataError(operation string, cause error) error {
	return derrors.New(CodeMigrationMetadata, "controller migration metadata operation failed").
		WithOp("core.Migrator.Migrate").
		WithContext("operation", operation).
		WithWrap(cause)
}
