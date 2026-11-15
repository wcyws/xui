//go:build linux

package agent

import (
	"github.com/wcyws/xui/internal/node/state/core"
	"os"
	"testing"
)

// The normal material creates a genuinely independent Node database through
// the existing migrations and identity repository, never from a saved DB.
func TestSystemCommandProductionSeed(t *testing.T) {
	path := os.Getenv("COMMAND_TEMPLATES_NODE_DB")
	if path == "" {
		t.Skip("explicit fresh normal database only")
	}
	id := os.Getenv("COMMAND_TEMPLATES_NODE_ID")
	if id == "" {
		t.Fatal("explicit Node identity required")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("fresh Node DB required")
	}
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := core.MigrateStateDB(db); err != nil {
		t.Fatal(err)
	}
	if err := core.NewMetaRepository(db).SetMeta(core.NodeIDMetaKey, id); err != nil {
		t.Fatal(err)
	}
}
