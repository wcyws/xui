package app

import (
	"context"
	"database/sql"
	"log/slog"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
	certificatemigrations "github.com/wcyws/xui/migrations/controller/certificates"
	clientmigrations "github.com/wcyws/xui/migrations/controller/clients"
	credentialmigrations "github.com/wcyws/xui/migrations/controller/credentials"
	draftmigrations "github.com/wcyws/xui/migrations/controller/drafts"
	nodemigrations "github.com/wcyws/xui/migrations/controller/nodes"
	relaymigrations "github.com/wcyws/xui/migrations/controller/relay"
	snapshotmigrations "github.com/wcyws/xui/migrations/controller/snapshots"
	systemopsmigrations "github.com/wcyws/xui/migrations/controller/systemops"
	taskmigrations "github.com/wcyws/xui/migrations/controller/tasks"
	templatemigrations "github.com/wcyws/xui/migrations/controller/templates"
	trafficmigrations "github.com/wcyws/xui/migrations/controller/traffic"
)

const (
	// EventAppDBMigrationStart is the stable debug event emitted before a
	// Controller database migration call.
	EventAppDBMigrationStart = "APP_DB_MIGRATION_START"
	// EventAppDBMigrationDone is the stable debug event emitted after a
	// successful Controller database migration call.
	EventAppDBMigrationDone = "APP_DB_MIGRATION_DONE"
)

// RunControllerMigrations composes the Controller's domain migration
// definitions and applies them to the caller-owned database. The caller's
// context and database are passed through unchanged to the existing
// migration core; this function owns neither resource lifecycle.
func RunControllerMigrations(ctx context.Context, db *sql.DB) (storecore.MigrationReport, error) {
	loggerContext := ctx
	if loggerContext == nil {
		loggerContext = context.Background()
	}
	slog.InfoContext(loggerContext, EventAppDBMigrationStart)

	definitions := make([]storecore.Migration, 0)
	definitions = append(definitions, credentialmigrations.Definitions()...)
	definitions = append(definitions, nodemigrations.Definitions()...)
	definitions = append(definitions, clientmigrations.Definitions()...)
	definitions = append(definitions, taskmigrations.Definitions()...)
	definitions = append(definitions, snapshotmigrations.Definitions()...)
	definitions = append(definitions, draftmigrations.Definitions()...)
	definitions = append(definitions, trafficmigrations.Definitions()...)
	definitions = append(definitions, templatemigrations.Definitions()...)
	definitions = append(definitions, certificatemigrations.Definitions()...)
	definitions = append(definitions, relaymigrations.Definitions()...)
	definitions = append(definitions, systemopsmigrations.Definitions()...)
	report, err := storecore.NewMigrator(db, definitions).Migrate(ctx)
	if err != nil {
		return report, err
	}

	slog.InfoContext(
		loggerContext,
		EventAppDBMigrationDone,
		"applied_count",
		len(report.Applied),
		"current_version",
		report.CurrentVersion,
	)
	return report, nil
}
