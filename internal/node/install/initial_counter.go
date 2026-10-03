package install

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/wcyws/xui/internal/node/state/core"
	"github.com/wcyws/xui/internal/node/state/counters"
)

// Prepare only a demonstrably new database. Existing databases (including
// historical sidecars) retain the original init path and never acquire a
// counter merely because a row or identity is absent.
func (b Bootstrapper) initializeNewState(path, nodeID string) (bool, error) {
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		_, err := os.Lstat(path + suffix)
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
	}
	// A private sibling keeps an unsuccessful preparation from looking like an
	// existing initialized database on retry. Link publishes without replacement.
	f, err := os.CreateTemp(filepath.Dir(path), ".initial-state-*")
	if err != nil {
		return true, errStateFailed("prepare", path, err)
	}
	temporary := f.Name()
	defer os.Remove(temporary)
	defer os.Remove(temporary + "-wal")
	defer os.Remove(temporary + "-shm")
	if err := f.Close(); err != nil {
		return true, errStateFailed("prepare", path, err)
	}
	if err := b.initializeExistingState(temporary, nodeID); err != nil {
		return true, err
	}
	db, err := core.OpenStateDB(temporary)
	if err != nil {
		return true, errStateFailed("open", path, err)
	}
	_, writeErr := counters.NewCounterRepo(db).AddDelta(counters.TrafficScope{Type: "node", ID: nodeID}, counters.TrafficDelta{}, 0, 0, 0, "")
	closeErr := db.Close() // Last connection checkpoints the WAL before publication.
	if err := errors.Join(writeErr, closeErr); err != nil {
		return true, errStateFailed("counter", path, err)
	}
	// Do not publish over historical SQLite sidecars that appeared during prepare.
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, err := os.Lstat(path + suffix); !errors.Is(err, os.ErrNotExist) {
			return true, errStateFailed("publish", path, errors.New("state sidecar exists or cannot be checked"))
		}
	}
	if err := os.Link(temporary, path); err != nil {
		return true, errStateFailed("publish", path, err)
	}
	return true, nil
}
