package slots

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/singbox"
)

// CoreInstallInput contains a previously selected official archive and its
// trusted digest. Core versions are installed independently of running state.
type CoreInstallInput struct {
	Type          string
	Version       string
	Archive       string
	ArchiveSHA256 string
	BinarySHA256  string
	// Root relocates the installation for isolated tests; empty is production.
	Root string
}
type CoreInstallResult struct {
	ArchiveSHA256 string
	Binary        string
	SHA256        string
	Installed     bool
	ActualVersion string
}

func InstallCore(ctx context.Context, input CoreInstallInput) (CoreInstallResult, error) {
	var out CoreInstallResult
	if input.Type == singbox.Type {
		return installSingBox(ctx, input)
	}
	if _, supported := catalog.Lookup(catalog.Xray, input.Version); input.Type != catalog.Xray || !supported {
		return out, errors.New("unsupported Core/version")
	}
	want, err := hex.DecodeString(input.ArchiveSHA256)
	if err != nil || len(want) != sha256.Size {
		return out, errors.New("invalid trusted archive digest")
	}
	f, err := os.Open(input.Archive)
	if err != nil {
		return out, err
	}
	defer f.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, f); err != nil {
		return out, err
	}
	out.ArchiveSHA256 = hex.EncodeToString(digest.Sum(nil))
	if !bytes.Equal(digest.Sum(nil), want) {
		return out, ErrCoreArchiveDigestMismatch
	}
	info, err := f.Stat()
	if err != nil {
		return out, err
	}
	archive, err := zip.NewReader(f, info.Size())
	if err != nil {
		return out, fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
	}
	var entry *zip.File
	for _, file := range archive.File {
		if file.Name == "xray" {
			if entry != nil {
				return out, fmt.Errorf("%w: duplicate Core executable", ErrCoreArchiveInvalid)
			}
			entry = file
		}
	}
	if entry == nil || !entry.Mode().IsRegular() {
		return out, fmt.Errorf("%w: missing regular executable", ErrCoreArchiveInvalid)
	}
	dir := filepath.Join(input.Root, "/opt/xui/cores/xray", input.Version)
	return publishCore(dir, "xray", out, input.BinarySHA256, entry.Open, func(candidate string) (string, error) {
		version, err := exec.CommandContext(ctx, candidate, "version").Output()
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
		}
		fields := strings.Fields(string(version))
		if len(fields) < 2 || fields[0] != "Xray" || fields[1] != input.Version {
			return "", ErrCoreVersionMismatch
		}
		return fields[1], nil
	})
}

func publishCore(dir, name string, out CoreInstallResult, binaryHash string, open func() (io.ReadCloser, error), version func(string) (string, error)) (CoreInstallResult, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return out, err
	}
	candidate, err := os.CreateTemp(dir, ".core-")
	if err != nil {
		return out, err
	}
	defer os.Remove(candidate.Name())
	reader, err := open()
	if err != nil {
		candidate.Close()
		return out, fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
	}
	hash := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(candidate, hash), reader)
	closeErr := errors.Join(reader.Close(), candidate.Close())
	if err := errors.Join(copyErr, closeErr); err != nil {
		return out, fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
	}
	if binaryHash != "" && hex.EncodeToString(hash.Sum(nil)) != binaryHash {
		return out, ErrCoreArchiveInvalid
	}
	if err := os.Chmod(candidate.Name(), 0755); err != nil {
		return out, err
	}
	actual, err := version(candidate.Name())
	if err != nil {
		return out, err
	}
	out.ActualVersion = actual
	out.Binary = filepath.Join(dir, name)
	out.SHA256 = hex.EncodeToString(hash.Sum(nil))
	existing, err := os.ReadFile(out.Binary)
	if err == nil {
		sum := sha256.Sum256(existing)
		if hex.EncodeToString(sum[:]) != out.SHA256 {
			return out, ErrCoreExistingConflict
		}
		return out, nil
	}
	if !os.IsNotExist(err) {
		return out, err
	}
	// Link publishes exclusively; a concurrent existing file is never replaced.
	if err := os.Link(candidate.Name(), out.Binary); err != nil {
		return out, fmt.Errorf("publish Core: %w", err)
	}
	out.Installed = true
	return out, nil
}

var (
	ErrCoreArchiveDigestMismatch = errors.New("core_archive_digest_mismatch")
	ErrCoreArchiveInvalid        = errors.New("core_archive_invalid")
	ErrCoreVersionMismatch       = errors.New("core_version_mismatch")
	ErrCoreExistingConflict      = errors.New("core_existing_binary_conflict")
)
