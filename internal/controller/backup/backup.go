// Package backup creates Controller database backup artifacts.
package backup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	storecore "github.com/wcyws/xui/internal/controller/store/core"
	_ "modernc.org/sqlite"
)

const (
	downloadFilename = "controller-backup.db"
	mediaType        = "application/vnd.sqlite3"
	snapshotFilename = "snapshot.db"
	temporaryPrefix  = "controller-backup-"
)

// Artifact identifies the temporary Controller database snapshot returned to
// a future download consumer. The consumer owns removing Path after use.
type Artifact struct {
	Path      string
	Filename  string
	MediaType string
}

// Provider is the C01-F03 Controller database snapshot seam.
type Provider func(context.Context, *sql.DB, string) (storecore.BackupInfo, error)

// Controller creates backup artifacts from a caller-owned database.
type Controller struct {
	db         *sql.DB
	outputRoot string
	provider   Provider
}

// NewController binds the caller-owned database, temporary output root, and
// C01-F03 backup provider.
func NewController(db *sql.DB, outputRoot string, provider Provider) *Controller {
	return &Controller{db: db, outputRoot: outputRoot, provider: provider}
}

// BackupController creates one temporary Controller database artifact by
// calling the C01-F03 provider exactly once. The returned path remains owned
// by the future consumer until it removes the artifact.
func (c *Controller) BackupController(ctx context.Context) (Artifact, error) {
	temporaryDirectory, err := os.MkdirTemp(c.outputRoot, temporaryPrefix)
	if err != nil {
		return Artifact{}, err
	}
	destination := filepath.Join(temporaryDirectory, snapshotFilename)

	info, err := c.provider(ctx, c.db, destination)
	if err != nil {
		return failedArtifact(temporaryDirectory, err)
	}
	if info.Path != destination {
		return failedArtifact(
			temporaryDirectory,
			fmt.Errorf("backup provider returned path %q, want %q", info.Path, destination),
		)
	}

	fileInfo, err := os.Stat(destination)
	if err != nil {
		return failedArtifact(temporaryDirectory, err)
	}
	if !fileInfo.Mode().IsRegular() || fileInfo.Size() == 0 {
		return failedArtifact(
			temporaryDirectory,
			fmt.Errorf("backup provider returned an empty snapshot at %q", destination),
		)
	}

	file, err := os.Open(destination)
	if err != nil {
		return failedArtifact(temporaryDirectory, err)
	}
	var header [16]byte
	_, readErr := io.ReadFull(file, header[:])
	closeErr := file.Close()
	if readErr != nil {
		return failedArtifact(temporaryDirectory, readErr)
	}
	if closeErr != nil {
		return failedArtifact(temporaryDirectory, closeErr)
	}
	if string(header[:]) != "SQLite format 3\x00" {
		return failedArtifact(
			temporaryDirectory,
			fmt.Errorf("backup provider returned a non-SQLite snapshot at %q", destination),
		)
	}
	if err := validateSQLiteSnapshot(destination); err != nil {
		return failedArtifact(temporaryDirectory, err)
	}

	return Artifact{
		Path:      destination,
		Filename:  downloadFilename,
		MediaType: mediaType,
	}, nil
}

func failedArtifact(temporaryDirectory string, cause error) (Artifact, error) {
	if cleanupErr := os.RemoveAll(temporaryDirectory); cleanupErr != nil {
		return Artifact{}, errors.Join(cause, cleanupErr)
	}
	return Artifact{}, cause
}

func validateSQLiteSnapshot(path string) error {
	snapshot, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	if err := snapshot.Ping(); err != nil {
		_ = snapshot.Close()
		return err
	}
	return snapshot.Close()
}
