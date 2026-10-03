package install_test

import (
	"errors"
	"path/filepath"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
)

func TestInitNodeNewCounterAndExistingState(t *testing.T) {
	root := t.TempDir()
	cfg := install.InitNodeConfig{NodeID: "new-node", AgentBinary: "/bin/true", Root: root, DryRun: true}
	init := func() {
		t.Helper()
		if r := install.NewBootstrapper().InitNode(cfg); r.IsErr() {
			t.Fatal(r.Err())
		}
	}
	init()
	path := filepath.Join(root, "var/lib/xui/state.db")
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	repo := counters.NewCounterRepo(db)
	scope := counters.TrafficScope{Type: "node", ID: cfg.NodeID}
	got, err := repo.Get(scope)
	if err != nil {
		t.Fatal(err)
	}
	if got.Scope != scope || got.UplinkTotal != 0 || got.DownlinkTotal != 0 || got.CycleUsage != 0 || got.LastRawUplink != 0 || got.LastRawDownlink != 0 || got.XrayBootID != "" {
		t.Fatalf("new counter: %+v", got)
	}
	want, err := repo.AddDelta(scope, counters.TrafficDelta{Uplink: 7, Downlink: 11}, 11, 17, 23, "old-boot")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	init()
	db, err = core.OpenStateDB(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err = counters.NewCounterRepo(db).Get(scope)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("existing counter changed: %+v -> %+v", want, got)
	}
	// Historical missing row and identity are not evidence of a new database.
	if _, err := db.Exec("DELETE FROM traffic_counters; DELETE FROM node_meta"); err != nil {
		t.Fatal(err)
	}
	init()
	if _, err := counters.NewCounterRepo(db).Get(scope); !errors.Is(err, derrors.ErrNotFound) {
		t.Fatalf("missing historical counter: %v", err)
	}
}
