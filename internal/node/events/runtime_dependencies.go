//go:build linux

package events

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// RuntimeDependencies resolves the assets actually used by the fixed Core.
// The geo prefixes and search order below are adapted from XTLS/Xray-core
// 5ca6f4b7d4dc20a881d4330e498892697627ec0c, common/geodata/rule_parser.go
// and common/platform/{platform,others}.go, Mozilla Public License 2.0.
// XUI records exact paths/content; it does not download or update these assets.
func runtimeAssetNames(config []byte) ([]string, error) {
	var root any
	if err := json.Unmarshal(config, &root); err != nil {
		return nil, err
	}
	names := map[string]bool{}
	var walk func(any)
	walk = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			for key, value := range v {
				if key == "file" {
					if name, ok := value.(string); ok && !filepath.IsAbs(name) {
						names[name] = true
					}
				}
				walk(value)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		case string:
			rule := strings.TrimLeft(v, "!")
			switch {
			case strings.HasPrefix(rule, "geoip:"):
				names["geoip.dat"] = true
			case strings.HasPrefix(rule, "geosite:"):
				names["geosite.dat"] = true
			default:
				for _, prefix := range []string{"ext:", "ext-ip:", "ext-domain:", "ext-site:"} {
					if rest, ok := strings.CutPrefix(rule, prefix); ok {
						name, _, _ := strings.Cut(rest, ":")
						names[name] = true
					}
				}
			}
		}
	}
	walk(root)
	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func RuntimeDependencies(config []byte, binary string, pid int) ([]string, error) {
	names, err := runtimeAssetNames(config)
	if err != nil {
		return nil, err
	}
	paths := []string{}
	if len(names) == 0 {
		return paths, nil
	}
	if pid <= 0 {
		return nil, errors.New("Core dependency environment unavailable")
	}
	environ, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, raw := range bytes.Split(environ, []byte{0}) {
		key, value, ok := strings.Cut(string(raw), "=")
		if ok && (key == "xray.location.asset" || key == "XRAY_LOCATION_ASSET") {
			values[key] = value
		}
	}
	assetRoot := filepath.Dir(binary)
	if value, ok := values["xray.location.asset"]; ok {
		assetRoot = value
	} else if value, ok := values["XRAY_LOCATION_ASSET"]; ok {
		assetRoot = value
	}
	if !filepath.IsAbs(assetRoot) {
		cwd, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
		if err != nil {
			return nil, err
		}
		assetRoot = filepath.Join(cwd, assetRoot)
	}
	for _, name := range names {
		if !filepath.IsLocal(name) || name == "." {
			return nil, errors.New("Core asset must stay in its asset directory")
		}
		found := ""
		for _, dir := range []string{assetRoot, "/usr/local/share/xray", "/usr/share/xray", "/opt/share/xray"} {
			path := filepath.Join(dir, name)
			info, err := os.Stat(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				return nil, errors.New("Core asset is not a regular file")
			}
			found = path
			break
		}
		if found == "" {
			return nil, errors.New("Core exact asset dependency unavailable")
		}
		paths = append(paths, found)
	}
	sort.Strings(paths)
	return paths, nil
}

func relativeCertificateNames(config []byte) ([]string, error) {
	var root any
	if err := json.Unmarshal(config, &root); err != nil {
		return nil, err
	}
	names := map[string]bool{}
	var walk func(any)
	walk = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			for key, x := range v {
				if key == "certificateFile" || key == "keyFile" {
					if name, ok := x.(string); ok && name != "" && !filepath.IsAbs(name) {
						names[name] = true
					}
				}
				walk(x)
			}
		case []any:
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(root)
	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

// RuntimeCertificates applies the same pinned platform.GetCertLocation rule
// to relative certificate/key inputs. Only the selected path flags are read;
// the Core process environment itself is never retained or exported.
func RuntimeCertificates(config []byte, binary string, pid int) (map[string]string, error) {
	names, err := relativeCertificateNames(config)
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	if len(names) == 0 {
		return files, nil
	}
	if pid <= 0 {
		return nil, errors.New("Core certificate origins unavailable")
	}
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/environ", pid))
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, item := range bytes.Split(raw, []byte{0}) {
		key, value, ok := strings.Cut(string(item), "=")
		if ok && (key == "xray.location.cert" || key == "XRAY_LOCATION_CERT") {
			values[key] = value
		}
	}
	root := filepath.Dir(binary)
	if value, ok := values["xray.location.cert"]; ok {
		root = value
	} else if value, ok := values["XRAY_LOCATION_CERT"]; ok {
		root = value
	}
	if !filepath.IsAbs(root) {
		cwd, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
		if err != nil {
			return nil, err
		}
		root = filepath.Join(cwd, root)
	}
	for _, name := range names {
		files[name] = filepath.Join(root, name)
	}
	return files, nil
}
