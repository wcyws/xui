package certificates

import (
	"database/sql"

	"github.com/wcyws/xui/internal/controller/store/core"
)

// Forward identities deliberately do not reuse the old unmerged 3008-3010.
func Definitions() []core.Migration {
	return []core.Migration{
		{Version: 3011, Name: "create_dns_providers", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE dns_providers(id TEXT PRIMARY KEY,name TEXT NOT NULL,zone_id TEXT NOT NULL,encrypted_token BLOB NOT NULL CHECK(length(encrypted_token)>0),created_at TEXT NOT NULL,updated_at TEXT NOT NULL)`)
			return err
		}},
		{Version: 3012, Name: "create_hostnames", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE hostnames(id TEXT PRIMARY KEY,node_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE RESTRICT,provider_id TEXT NOT NULL REFERENCES dns_providers(id) ON DELETE RESTRICT,fqdn TEXT NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,UNIQUE(id,node_id)); CREATE INDEX idx_hostnames_node ON hostnames(node_id); CREATE INDEX idx_hostnames_provider ON hostnames(provider_id)`)
			return err
		}},
		{Version: 3013, Name: "create_certificate_profiles", Up: func(tx *sql.Tx) error {
			_, err := tx.Exec(`CREATE TABLE certificate_profiles(id TEXT PRIMARY KEY,name TEXT NOT NULL,hostname_id TEXT NOT NULL,node_id TEXT NOT NULL REFERENCES nodes(id) ON DELETE RESTRICT,ca_directory TEXT NOT NULL,account_email TEXT,certificate_path TEXT NOT NULL,private_key_path TEXT NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,FOREIGN KEY(hostname_id,node_id) REFERENCES hostnames(id,node_id) ON DELETE RESTRICT); CREATE INDEX idx_certificate_profiles_node ON certificate_profiles(node_id)`)
			return err
		}},
	}
}
