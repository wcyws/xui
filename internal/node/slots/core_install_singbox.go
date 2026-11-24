package slots

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
)

func installSingBox(ctx context.Context, input CoreInstallInput) (CoreInstallResult, error) {
	var out CoreInstallResult
	asset, ok := singbox.OfficialAsset(runtime.GOARCH)
	if !ok || input.Version != singbox.Version || input.ArchiveSHA256 != asset.ArchiveSHA256 {
		return out, errors.New("unsupported sing-box version, architecture or archive digest")
	}
	hash, err := install.FileSHA256(input.Archive)
	if err != nil {
		return out, err
	}
	out.ArchiveSHA256 = hash
	if hash != asset.ArchiveSHA256 {
		return out, ErrCoreArchiveDigestMismatch
	}
	f, err := os.Open(input.Archive)
	if err != nil {
		return out, err
	}
	defer f.Close()
	compressed, err := gzip.NewReader(f)
	if err != nil {
		return out, fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
	}
	defer compressed.Close()
	archive := tar.NewReader(compressed)
	entry := strings.TrimSuffix(asset.Name, ".tar.gz") + "/" + singbox.Type
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return out, ErrCoreArchiveInvalid
		}
		if err != nil {
			return out, fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
		}
		if header.Name == entry && header.Typeflag == tar.TypeReg {
			return publishCore(filepath.Dir(singbox.BinaryPath(input.Root)), singbox.Type, out, asset.BinarySHA256,
				func() (io.ReadCloser, error) { return io.NopCloser(archive), nil },
				func(candidate string) (string, error) {
					if err := singbox.VerifyVersion(ctx, candidate); err != nil {
						return "", errors.Join(ErrCoreVersionMismatch, err)
					}
					return singbox.Version, nil
				})
		}
	}
}
