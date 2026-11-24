package singbox

import "path/filepath"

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
	var a Asset
	switch arch {
	case "amd64":
		a.ArchiveSHA256 = "699a1b510aa4396b2176d32d1181920399ebf1e267835da6f3b598d0f7c24968"
		a.BinarySHA256 = "1264361b5f8868c8768f7555d3e77e20118bf503c41ac08bb290a0d99056aa3a"
	case "arm64":
		a.ArchiveSHA256 = "436441f76ee2f7fe21b5b2d426d3cb261a480455a704865789ad533e4273ec26"
		a.BinarySHA256 = "d953af885f11d6b547c21a3c0ffe70796963afc802fab959d548311002b4908a"
	default:
		return Asset{}, false
	}
	a.Name = "sing-box-" + Version + "-linux-" + arch + ".tar.gz"
	a.URL = "https://github.com/SagerNet/sing-box/releases/download/v" + Version + "/" + a.Name
	return a, true
}

func BinaryPath(root string) string {
	return filepath.Join(root, "/opt/xui/cores/sing-box", Version, Type)
}
