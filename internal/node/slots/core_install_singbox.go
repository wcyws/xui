package slots

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/singbox"
)

func installSingBox(ctx context.Context, input CoreInstallInput) (CoreInstallResult, error) {
	var out CoreInstallResult
	asset, ok := catalog.LookupAsset(catalog.SingBox, input.Version, runtime.GOARCH)
	if !ok || input.ArchiveSHA256 != asset.ArchiveSHA256 {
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
	entry := strings.TrimSuffix(path.Base(asset.URL), ".tar.gz") + "/" + singbox.Type
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return out, ErrCoreArchiveInvalid
		}
		if err != nil {
			return out, fmt.Errorf("%w: %w", ErrCoreArchiveInvalid, err)
		}
		if header.Name == entry && header.Typeflag == tar.TypeReg {
			return publishCore(filepath.Join(input.Root, "/opt/xui/cores/sing-box", input.Version), singbox.Type, out, asset.BinarySHA256,
				func() (io.ReadCloser, error) { return io.NopCloser(archive), nil },
				func(candidate string) (string, error) {
					if err := singbox.VerifyVersion(ctx, candidate, input.Version); err != nil {
						return "", errors.Join(ErrCoreVersionMismatch, err)
					}
					return input.Version, nil
				})
		}
	}
}
