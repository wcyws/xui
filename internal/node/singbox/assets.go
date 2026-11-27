package singbox

import (
	"path"
	"path/filepath"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
)

const (
	Type       = "sing-box"
	Version    = "1.14.4"
	Unit       = "sing-box.service"
	ConfigPath = "/etc/xui/core/config.json"
)

type Asset struct {
	Name, URL, ArchiveSHA256, BinarySHA256 string
}

// OfficialAsset identifies the fixed, unmodified upstream Linux executable.
func OfficialAsset(arch string) (Asset, bool) {
	a, ok := catalog.LookupAsset(catalog.SingBox, Version, arch)
	if !ok {
		return Asset{}, false
	}
	return Asset{Name: path.Base(a.URL), URL: a.URL, ArchiveSHA256: a.ArchiveSHA256, BinarySHA256: a.BinarySHA256}, true
}

func BinaryPath(root string) string {
	return installedBinaryPath(root, Version)
}

func installedBinaryPath(root, version string) string {
	return filepath.Join(root, "/opt/xui/cores/sing-box", version, Type)
}
