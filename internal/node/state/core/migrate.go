package core

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	nodemigrations "github.com/wcyws/xui/migrations/node/core"
	slotmigrations "github.com/wcyws/xui/migrations/node/slots"
	trafficmigrations "github.com/wcyws/xui/migrations/node/traffic"
)

const (
	// CodeMigrationInvalid identifies a malformed Node migration definition.
	CodeMigrationInvalid derrors.Code = "node.migration_invalid"
	// CodeMigrationConflict identifies a duplicate or already-recorded
	// migration version/name conflict.
	CodeMigrationConflict derrors.Code = "node.migration_conflict"
	// CodeMigrationFailed identifies a Node migration that could not be
	// committed.
	CodeMigrationFailed derrors.Code = "node.migration_failed"
	// CodeMigrationMetadata identifies a failure reading or creating the Node
	// migration metadata table.
	CodeMigrationMetadata derrors.Code = "node.migration_metadata"
	// CodeDBMigrationUnavailable identifies a nil or closed Node state DB.
	CodeDBMigrationUnavailable derrors.Code = "node.db_migration_unavailable"
)

// AppliedMigration identifies a migration committed by one MigrateStateDB
// call.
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
// Err wraps a Node DomainError, which in turn wraps the original cause.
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

// MigrateStateDB validates and applies the explicit Node core migrations.
// Schema changes and their schema_migrations records are committed in one
// transaction per migration. The Node metadata namespace is independent of
// Controller migrations.
func MigrateStateDB(db *sql.DB) (MigrationReport, error) {
	var report MigrationReport

	migrations := nodemigrations.Definitions()
	migrations = append(migrations, trafficmigrations.Definitions()...)
	migrations = append(migrations, slotmigrations.Definitions()...)
	migrations, err := normalizeMigrations(migrations)
	if err != nil {
		return report, err
	}
	if db == nil {
		return report, databaseUnavailableError(errors.New("database must not be nil"))
	}
	if err := db.Ping(); err != nil {
		return report, databaseUnavailableError(err)
	}

	if _, err := db.Exec(nodemigrations.CreateSchemaMigrationsSQL); err != nil {
		return report, metadataError("create migration metadata table", err)
	}

	applied, currentVersion, err := loadApplied(db)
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

		tx, err := db.Begin()
		if err != nil {
			return report, migrationFailure(migration, err)
		}
		if err := migration.Up(tx); err != nil {
			_ = tx.Rollback()
			return report, migrationFailure(migration, err)
		}
		if _, err := tx.Exec(
			"INSERT INTO "+nodemigrations.SchemaMigrationsTable+" (version, name) VALUES (?, ?)",
			migration.Version,
			migration.Name,
		); err != nil {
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

func normalizeMigrations(input []nodemigrations.Migration) ([]nodemigrations.Migration, error) {
	migrations := append([]nodemigrations.Migration(nil), input...)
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

func loadApplied(db *sql.DB) (map[int]AppliedMigration, int, error) {
	rows, err := db.Query(
		"SELECT version, name FROM " + nodemigrations.SchemaMigrationsTable + " ORDER BY version",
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

func invalidMigrationErrorWithDefinition(migration nodemigrations.Migration, message string) error {
	return derrors.New(CodeMigrationInvalid, message).
		WithOp("core.MigrateStateDB").
		WithContext("version", strconv.Itoa(migration.Version), "name", migration.Name)
}

func migrationConflictError(migration nodemigrations.Migration, message string) error {
	return derrors.New(CodeMigrationConflict, message).
		WithOp("core.MigrateStateDB").
		WithContext("version", strconv.Itoa(migration.Version), "name", migration.Name)
}

func migrationFailure(migration nodemigrations.Migration, cause error) error {
	structured := derrors.New(CodeMigrationFailed, "node migration failed").
		WithOp("core.MigrateStateDB").
		WithContext("version", strconv.Itoa(migration.Version), "name", migration.Name).
		WithWrap(cause)
	return &MigrationError{
		Version: migration.Version,
		Name:    migration.Name,
		Err:     structured,
	}
}

func metadataError(operation string, cause error) error {
	return derrors.New(CodeMigrationMetadata, "node migration metadata operation failed").
		WithOp("core.MigrateStateDB").
		WithContext("operation", operation).
		WithWrap(cause)
}

func databaseUnavailableError(cause error) error {
	return derrors.New(CodeDBMigrationUnavailable, "node state database is unavailable").
		WithOp("core.MigrateStateDB").
		WithWrap(cause)
}
