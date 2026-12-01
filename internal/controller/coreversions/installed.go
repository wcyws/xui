package coreversions

import (
	"context"
	"encoding/json"
	"errors"
	"path"
	"reflect"
	"regexp"
	"strings"
	"time"

	catalog "github.com/wcyws/xui/internal/contracts/coreversions"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	"golang.org/x/crypto/ssh"
)

// InstalledFiles describes a single read of the selected Node's managed
// files. It is neither the install receipt nor a running-version observation.
type InstalledFiles struct {
	NodeID         string          `json:"node_id"`
	Core           string          `json:"core"`
	Architecture   string          `json:"architecture"`
	ReadAt         time.Time       `json:"read_at"`
	Files          []InstalledFile `json:"files"`
	LegacyXrayPath *LoadedXrayPath `json:"legacy_xray_path"`
}

type InstalledFile struct {
	Path            string  `json:"path"`
	Source          string  `json:"source"`
	ExpectedVersion *string `json:"expected_version"`
	ActualVersion   *string `json:"actual_version"`
	State           string  `json:"state"`
	SHA256          *string `json:"sha256"`
}

type LoadedXrayPath struct {
	State string  `json:"state"`
	Path  *string `json:"path"`
}

type installedCandidate struct {
	version, sha256 string
}

func installedUnavailable() error {
	return derrors.New(derrors.CodeUnavailable, "本次未能核验所选节点已安装文件。")
}

// Installed reads the fixed native catalog on the existing authenticated
// SSH connection. No Task, receipt, draft or runtime state is updated.
func (s *Service) Installed(ctx context.Context, nodeID, core string) (InstalledFiles, error) {
	if core != catalog.Xray && core != catalog.SingBox {
		return InstalledFiles{}, derrors.New(derrors.CodeInvalid, "select xray or sing-box")
	}
	if s == nil || s.nodes == nil || s.runner == nil {
		return InstalledFiles{}, installedUnavailable()
	}
	if _, err := s.nodes.Get(ctx, nodeID); err != nil {
		return InstalledFiles{}, err
	}
	// As in the existing target sing-box checker, the architecture comes
	// from the Node itself, not the center or a browser-supplied plan.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	remote, err := s.runner.Run(ctx, nodeID, "uname -m", nil)
	if err != nil || ctx.Err() != nil || remote.ExitCode != 0 || len(remote.Stderr) != 0 {
		return InstalledFiles{}, installedUnavailable()
	}
	var arch string
	switch strings.TrimSpace(string(remote.Stdout)) {
	case "x86_64", "amd64":
		arch = "amd64"
	case "aarch64", "arm64":
		arch = "arm64"
	default:
		return InstalledFiles{}, installedUnavailable()
	}
	out := InstalledFiles{NodeID: nodeID, Core: core, Architecture: arch, Files: []InstalledFile{}}
	var candidates []installedCandidate
	for _, release := range catalog.Releases(core) {
		version := release.Version
		file := InstalledFile{
			Path: path.Join("/opt/xui/cores", core, version, core), Source: "versioned", ExpectedVersion: &version,
		}
		var match []installedCandidate
		if asset, ok := catalog.LookupAsset(core, version, arch); ok {
			match = []installedCandidate{{version, asset.BinarySHA256}}
			candidates = append(candidates, match[0])
		}
		file, err = s.inspectInstalledFile(ctx, nodeID, core, file, match)
		if err != nil {
			return InstalledFiles{}, err
		}
		out.Files = append(out.Files, file)
	}
	if core == catalog.Xray {
		binary, err := s.readLoadedXrayPath(ctx, nodeID)
		if err != nil {
			return InstalledFiles{}, err
		}
		out.LegacyXrayPath = &LoadedXrayPath{State: "unconfirmed"}
		if binary != "" {
			out.LegacyXrayPath = &LoadedXrayPath{State: "resolved", Path: &binary}
			listed := false
			for _, file := range out.Files {
				if file.Path == binary {
					listed = true
					break
				}
			}
			if !listed {
				file, err := s.inspectInstalledFile(ctx, nodeID, core, InstalledFile{Path: binary, Source: "loaded_xray"}, candidates)
				if err != nil {
					return InstalledFiles{}, err
				}
				out.Files = append(out.Files, file)
			}
		}
	}
	if ctx.Err() != nil {
		return InstalledFiles{}, installedUnavailable()
	}
	out.ReadAt = time.Now().UTC()
	return out, nil
}

func installedShellWord(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

// Adapt node/xray/installed_core.go VerifyInstalledCore and the fixed
// drafts/singbox_node_check.go shell: verify the native official digest
// before executing version. The stat ENOENT distinction is the retained
// pre-dispatch probe; other OS errors remain unconfirmed.
func installedFileCommand(core, binary string, candidates []installedCandidate) string {
	script := `PATH=/usr/bin:/bin; export PATH
LC_ALL=C; export LC_ALL
exec 2>/dev/null
binary=` + installedShellWord(binary) + `
info=$(stat -L -c %F -- "$binary" 2>&1) || {
  case "$info" in
    *": No such file or directory") printf "missing\n";;
    *) printf "unconfirmed\n";;
  esac
  exit 0
}
[ -f "$binary" ] || { printf "unconfirmed\n"; exit 0; }
sum=$(sha256sum < "$binary") || { printf "unconfirmed\n"; exit 0; }
sum=${sum%% *}
case "$sum" in
`
	for _, candidate := range candidates {
		script += "  " + installedShellWord(candidate.sha256) + ") expected=" + installedShellWord(candidate.version) + ";;\n"
	}
	script += `  *) printf "unconfirmed\n"; exit 0;;
esac
version=$("$binary" version </dev/null) || { printf "unconfirmed\n"; exit 0; }
first=${version%%
*}
`
	if core == catalog.Xray {
		script += `set -f
set -- $first
[ "$1" = Xray ] && [ "$2" = "$expected" ] || { printf "unconfirmed\n"; exit 0; }
`
	} else {
		script += `[ "$first" = "sing-box version $expected" ] || { printf "unconfirmed\n"; exit 0; }
`
	}
	script += `printf "verified %s %s\n" "$expected" "$sum"
`
	return "sh -c " + installedShellWord(script)
}

func (s *Service) inspectInstalledFile(ctx context.Context, nodeID, core string, file InstalledFile, candidates []installedCandidate) (InstalledFile, error) {
	remote, err := s.runner.Run(ctx, nodeID, installedFileCommand(core, file.Path, candidates), nil)
	if err != nil || ctx.Err() != nil || remote.ExitCode != 0 || len(remote.Stderr) != 0 {
		return InstalledFile{}, installedUnavailable()
	}
	switch string(remote.Stdout) {
	case "missing\n":
		file.State = "missing"
	case "unconfirmed\n":
		file.State = "unconfirmed"
	default:
		for _, c := range candidates {
			if string(remote.Stdout) == "verified "+c.version+" "+c.sha256+"\n" {
				file.State, file.ActualVersion, file.SHA256 = "verified", &c.version, &c.sha256
				return file, nil
			}
		}
		return InstalledFile{}, installedUnavailable()
	}
	return file, nil
}

const installedSystemdBus = "org.freedesktop.systemd1"

var installedUnitObject = regexp.MustCompile(`^/org/freedesktop/systemd1/unit/[A-Za-z0-9_]+$`)

// The typed GetUnit/ExecStart binding and exact argv forms are adapted from
// node/xray/loaded_core.go GetLoadedCore. Only the file candidate is needed;
// there is no process inspection or recovery decision here.
func (s *Service) readLoadedXrayPath(ctx context.Context, nodeID string) (string, error) {
	read := func(command string) ([]byte, error) {
		remote, err := s.runner.Run(ctx, nodeID, command, nil)
		var exit *ssh.ExitError
		if ctx.Err() != nil || (err != nil && !errors.As(err, &exit)) {
			return nil, installedUnavailable()
		}
		// A known bus/unit failure is local to this candidate. A transport
		// failure above cannot establish a successful read at all.
		if err != nil || remote.ExitCode != 0 || len(remote.Stderr) != 0 {
			return nil, nil
		}
		return remote.Stdout, nil
	}
	raw, err := read("busctl --system --json=short call " + installedSystemdBus + " /org/freedesktop/systemd1 " + installedSystemdBus + ".Manager GetUnit s xray.service")
	if err != nil {
		return "", err
	}
	var unit struct {
		Type string
		Data []string
	}
	if json.Unmarshal(raw, &unit) != nil || unit.Type != "o" || len(unit.Data) != 1 || !installedUnitObject.MatchString(unit.Data[0]) {
		return "", nil
	}
	raw, err = read("busctl --system --json=short get-property " + installedSystemdBus + " " + installedShellWord(unit.Data[0]) + " " + installedSystemdBus + ".Service ExecStart")
	if err != nil {
		return "", err
	}
	var property struct {
		Type string
		Data [][]json.RawMessage
	}
	if json.Unmarshal(raw, &property) != nil || property.Type != "a(sasbttttuii)" || len(property.Data) != 1 || len(property.Data[0]) != 10 {
		return "", nil
	}
	var executable string
	var argv []string
	if json.Unmarshal(property.Data[0][0], &executable) != nil || json.Unmarshal(property.Data[0][1], &argv) != nil ||
		len(argv) == 0 || executable != argv[0] {
		return "", nil
	}
	if len(argv) == 10 && reflect.DeepEqual(argv[:6], []string{
		"/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--",
	}) {
		argv = argv[6:]
	}
	if len(argv) != 4 || argv[1] != "run" || argv[2] != "-config" || !path.IsAbs(argv[0]) || !path.IsAbs(argv[3]) ||
		strings.ContainsRune(argv[0], 0) || strings.ContainsRune(argv[3], 0) {
		return "", nil
	}
	return argv[0], nil
}
