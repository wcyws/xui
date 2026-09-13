package install_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/wcyws/xui/internal/contracts/bundle"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/node/deploy"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/state/core"
)

func TestBootstrapper_InitNode_ProductionStatePersistsAndPM08Validates(t *testing.T) {
	root := t.TempDir()
	cfg := install.InitNodeConfig{
		NodeID:      "production-node-1",
		AgentBinary: "/bin/true",
		Root:        root,
		DryRun:      true,
	}

	first := install.NewBootstrapper().InitNode(cfg)
	if first.IsErr() {
		t.Fatalf("first production InitNode() error = %v", first.Err())
	}
	statePath := filepath.Join(root, "var/lib/xui/state.db")
	if first.Value().StateDBPath != statePath {
		t.Fatalf("first StateDBPath = %q, want %q", first.Value().StateDBPath, statePath)
	}

	assertProductionNodeIdentityAndBundleTarget(t, statePath, "production-node-1")

	replay := install.NewBootstrapper().InitNode(cfg)
	if replay.IsErr() {
		t.Fatalf("same-ID production replay error = %v", replay.Err())
	}
	assertProductionNodeIdentityAndBundleTarget(t, statePath, "production-node-1")

	different := install.NewBootstrapper().InitNode(install.InitNodeConfig{
		NodeID:      "production-node-2",
		AgentBinary: "/bin/true",
		Root:        root,
		DryRun:      true,
	})
	if different.IsOk() {
		t.Fatal("different-ID production replay succeeded")
	}
	if !errors.Is(different.Err(), derrors.New(derrors.Code("node.identity_conflict"), "")) {
		t.Fatalf("different-ID production error = %v, want identity conflict", different.Err())
	}
	assertProductionNodeIdentityAndBundleTarget(t, statePath, "production-node-1")
}

func assertProductionNodeIdentityAndBundleTarget(t *testing.T, path, want string) {
	t.Helper()
	db, err := core.OpenStateDB(path)
	if err != nil {
		t.Fatalf("OpenStateDB(%q): %v", path, err)
	}
	repo := core.NewMetaRepository(db)
	got, err := repo.GetMeta(core.NodeIDMetaKey)
	if err != nil {
		_ = db.Close()
		t.Fatalf("GetMeta(%q): %v", core.NodeIDMetaKey, err)
	}
	if got != want {
		_ = db.Close()
		t.Fatalf("node.id = %q, want %q", got, want)
	}
	var rowCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM node_meta`).Scan(&rowCount); err != nil {
		_ = db.Close()
		t.Fatalf("count node_meta: %v", err)
	}
	if rowCount != 1 {
		_ = db.Close()
		t.Fatalf("node_meta row count = %d, want one exact default meta row", rowCount)
	}
	if err := deploy.NewBundleTargetValidator(repo).ValidateBundleTarget(bundle.Manifest{
		SchemaVersion: bundle.SchemaVersionV2,
		NodeID:        want,
		RevisionID:    "revision-bootstrap",
	}); err != nil {
		_ = db.Close()
		t.Fatalf("PM08 BundleTargetValidator exact match error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close state database: %v", err)
	}
}
