package xray

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
)

// InstalledCore reads immutable official bytes; it is not an installation registry.
type InstalledCore struct {
	Core            ConfiguredCore
	Version, SHA256 string
}

func TrustedCoreDigest(version, architecture string) (string, bool) {
	asset, ok := catalog.LookupAsset(catalog.Xray, version, architecture)
	return asset.BinarySHA256, ok
}

func ReadInstalledCore(ctx context.Context, version, configPath string) (InstalledCore, error) {
	return VerifyInstalledCore(ctx, ConfiguredCore{Binary: filepath.Join("/opt/xui/cores/xray", version, "xray"), ConfigPath: configPath}, version)
}

// VerifyInstalledCore also accepts the real legacy loaded path for recovery.
// The native official digest is verified before executing the version command.
func VerifyInstalledCore(ctx context.Context, core ConfiguredCore, version string) (InstalledCore, error) {
	var out InstalledCore
	want, ok := TrustedCoreDigest(version, runtime.GOARCH)
	if !ok {
		return out, errors.New("unsupported installed Core target")
	}
	raw, err := os.ReadFile(core.Binary)
	if err != nil {
		return out, err
	}
	sum := sha256.Sum256(raw)
	got := hex.EncodeToString(sum[:])
	if got != want {
		return out, errors.New("installed Core digest mismatch")
	}
	output, err := exec.CommandContext(ctx, core.Binary, "version").Output()
	if err != nil {
		return out, err
	}
	fields := strings.Fields(string(output))
	if len(fields) < 2 || fields[0] != "Xray" || fields[1] != version {
		return out, fmt.Errorf("installed Core version mismatch")
	}
	return InstalledCore{Core: core, Version: version, SHA256: got}, nil
}

type CoreInstallAsset = catalog.Asset
type CoreInstallPlan = catalog.XrayInstallPlan

func BuildCoreInstallPlan(node, version string) (CoreInstallPlan, error) {
	return catalog.BuildXrayInstallPlan(node, version)
}

type CoreInstallReceipt struct {
	NodeID        string  `json:"node_id"`
	CoreType      string  `json:"core_type"`
	Version       string  `json:"version"`
	ReleaseID     int64   `json:"release_id"`
	SourceCommit  string  `json:"source_commit"`
	PlanID        string  `json:"plan_id"`
	Phase         string  `json:"phase"`
	Outcome       string  `json:"outcome"`
	Architecture  *string `json:"architecture"`
	ArchiveSHA256 *string `json:"archive_sha256"`
	BinaryPath    *string `json:"binary_path"`
	BinarySHA256  *string `json:"binary_sha256"`
	ActualVersion *string `json:"actual_version"`
	Installed     *bool   `json:"installed"`
	SSHExitCode   *int    `json:"ssh_exit_code"`
	ErrorCode     *string `json:"error_code"`
}
