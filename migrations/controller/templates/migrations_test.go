package templates_test

import (
	"crypto/sha256"
	"fmt"
	migration "github.com/wcyws/xui/migrations/controller/templates"
	"testing"
)

func TestPublishedSQLIdentity(t *testing.T) {
	// SHA256 of the actual SQL string in preserved 47ff23b6, including its leading newline.
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(migration.CreateTemplatesSQL))); got != "b4cb7f0f4c62ea19b3b9d57b1277b0d1247c5f0c73c1e8880b94e3a30b96d85b" {
		t.Fatal("published SQL bytes changed")
	}
	d := migration.Definitions()
	if len(d) != 1 || d[0].Version != 3006 || d[0].Name != "create_templates" {
		t.Fatal("published identity changed")
	}
}
