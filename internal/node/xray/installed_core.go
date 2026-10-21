package xray

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// InstalledCore reads immutable official bytes; it is not an installation registry.
type InstalledCore struct {
	Core            ConfiguredCore
	Version, SHA256 string
}

func TrustedCoreDigest(version, architecture string) (string, bool) {
	switch version + "/" + architecture {
	case "26.7.28/amd64":
		return "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d", true
	case "26.7.28/arm64":
		return "4b8af237444801bf17b3dc10a1c5c24581fbe3d433eba3d78c6c3a0da1df56fc", true
	case "26.9.9/amd64":
		return "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a", true
	case "26.9.9/arm64":
		return "c1defe42b6db958a97c5e049a02a00a4baaedaca7b51c1c229f0830e288acef5", true
	default:
		return "", false
	}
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

type CoreInstallAsset struct {
	URL           string `json:"url"`
	ArchiveSHA256 string `json:"archive_sha256"`
	BinarySHA256  string `json:"binary_sha256"`
}
type CoreInstallPlan struct {
	NodeID       string                      `json:"node_id"`
	Version      string                      `json:"version"`
	ReleaseID    int64                       `json:"release_id"`
	SourceCommit string                      `json:"source_commit"`
	PlanID       string                      `json:"plan_id"`
	Assets       map[string]CoreInstallAsset `json:"assets"`
}

func BuildCoreInstallPlan(node, version string) (CoreInstallPlan, error) {
	v, err := normalizeInstallVersion(version)
	if err != nil {
		return CoreInstallPlan{}, err
	}
	p := CoreInstallPlan{NodeID: node, Version: v, Assets: map[string]CoreInstallAsset{}}
	for _, r := range coreInstallVersions() {
		if r.Version == v {
			p.ReleaseID = r.ReleaseID
			p.SourceCommit = r.SourceCommit
		}
	}
	if v == "26.7.28" {
		p.Assets["amd64"] = CoreInstallAsset{"", "8195d909f1109b8f3d99eefe401a3c451d7bf4af71f24d3815420f77e5dd2a40", "64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d"}
		p.Assets["arm64"] = CoreInstallAsset{"", "f5698bb218ada3b4022db26fafc39601c5f53b46b19eb76c9616325985807501", "4b8af237444801bf17b3dc10a1c5c24581fbe3d433eba3d78c6c3a0da1df56fc"}
	} else {
		p.Assets["amd64"] = CoreInstallAsset{"", "1eb9175d0f0a8f8149c9230a7fc5ae66ce332ed20a53155ce61fe62e3f58b7df", "c4ae6798c38e0e5343b192406746333cd0ba7ff3eb984f8c4b9939dcb68c3f8a"}
		p.Assets["arm64"] = CoreInstallAsset{"", "3e38d72dfc5eb65c91df0e5583e9b6676c32232041da47de6ae73946b526d66c", "c1defe42b6db958a97c5e049a02a00a4baaedaca7b51c1c229f0830e288acef5"}
	}
	for arch, asset := range p.Assets {
		name := "Xray-linux-64.zip"
		if arch == "arm64" {
			name = "Xray-linux-arm64-v8a.zip"
		}
		asset.URL = "https://github.com/XTLS/Xray-core/releases/download/v" + v + "/" + name
		p.Assets[arch] = asset
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return CoreInstallPlan{}, err
	}
	sum := sha256.Sum256(raw)
	p.PlanID = hex.EncodeToString(sum[:])
	return p, nil
}

func normalizeInstallVersion(v string) (string, error) {
	switch v {
	case "26.7.28", "26.9.9":
		return v, nil
	default:
		return "", errors.New("unsupported exact Core target")
	}
}
func coreInstallVersions() []struct {
	Version, SourceCommit string
	ReleaseID             int64
} {
	return []struct {
		Version, SourceCommit string
		ReleaseID             int64
	}{{"26.7.28", "5ca6f4b7d4dc20a881d4330e498892697627ec0c", 360920780}, {"26.9.9", "52a412d9e2f5c2a5142b1b4e2ab3771dacb8b120", 385102732}}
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
