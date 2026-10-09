// Package templates owns the Controller persistence schema for Template static
// exports. It exports definitions for the PM00 migration composition root; it
// does not create a database or migration metadata table itself.
package templates

import (
	"database/sql"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
)

const (
	// TemplatesMigrationVersion is the stable Controller migration ID for the
	// templates table.
	TemplatesMigrationVersion = 3006
	// TemplatesMigrationName is the stable migration name paired with the
	// version in schema_migrations.
	TemplatesMigrationName = "create_templates"
)

// CreateTemplatesSQL is intentionally a plain CREATE TABLE statement. PM00's
// migration runner owns metadata and atomic execution; IF NOT EXISTS here
// would hide a domain schema drift or conflict. The payload column stores the
// opaque Template configuration block verbatim.
const CreateTemplatesSQL = `
CREATE TABLE templates (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    payload    BLOB NOT NULL CHECK (length(payload) > 0),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
)`

// Definitions returns a fresh list of the templates domain migrations. The
// caller passes it explicitly to PM00's Migrator.
func Definitions() []storecore.Migration {
	return []storecore.Migration{
		{
			Version: TemplatesMigrationVersion,
			Name:    TemplatesMigrationName,
			Up: func(tx *sql.Tx) error {
				_, err := tx.Exec(CreateTemplatesSQL)
				return err
			},
		},
	}
}
