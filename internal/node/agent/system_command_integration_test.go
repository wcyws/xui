//go:build linux

package agent

import (
	"os"
	"testing"

	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
)

// The normal material seeds an independent Node database through the
// same migrations and repositories that the Agent uses.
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
	scope := counters.TrafficScope{Type: "node", ID: id}
	delta := counters.TrafficDelta{Uplink: 120, Downlink: 80}
	if _, err := counters.NewCounterRepo(db).AddDelta(scope, delta, delta.Uplink+delta.Downlink, delta.Uplink, delta.Downlink, "command-template-seed"); err != nil {
		t.Fatal(err)
	}
}
