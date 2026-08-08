package core

// SchemaMigrationsTable is the one metadata table owned by the Controller
// migration core. Domain migration packages must not create a second table.
const SchemaMigrationsTable = "schema_migrations"

// CreateSchemaMigrationsSQL creates the Controller migration metadata table.
// The version primary key is the idempotency boundary for applied migrations.
const CreateSchemaMigrationsSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version INTEGER NOT NULL PRIMARY KEY,
	name TEXT NOT NULL,
	applied_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
)`
