package install

import (
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/wcyws/xui/internal/contracts/result"
)

// EnvironmentDetector implements N00-F05 DetectNodeEnvironment. It is a struct
// (not a free function) so the file-system, command and clock side effects it
// depends on can be injected at construction time and replaced with fakes in
// tests. The zero value is NOT usable; use [NewEnvironmentDetector].
//
// Detection is a read-only, derived view: it never mutates the host. On this
// host it reads /etc/os-release, runs `uname -r`/`uname -m`, checks for
// /run/systemd/system and systemctl on PATH, resolves the XUI layout paths, and
// records whether the process is root.
type EnvironmentDetector struct {
	fs       Filesystem
	runner   CommandRunner
	clock    Clock
	isRoot   func() int
	lookPath func(string) (string, error)
}

// NewEnvironmentDetector builds an EnvironmentDetector with operating-system
// defaults. Tests construct the struct directly to inject fakes.
func NewEnvironmentDetector() EnvironmentDetector {
	return EnvironmentDetector{
		fs:       OSFilesystem{},
		runner:   ExecRunner{},
		clock:    RealClock{},
		isRoot:   os.Getuid,
		lookPath: lookPathFunc,
	}
}

// Detect runs environment detection and returns a Result carrying the
// EnvironmentReport or a *DomainError with code node.environment_unavailable.
func (d EnvironmentDetector) Detect() result.Result[EnvironmentReport] {
	const op = "DetectNodeEnvironment"

	// Defaults so a partially-injected detector still works in tests.
	fs := d.fs
	if fs == nil {
		fs = OSFilesystem{}
	}
	clock := d.clock
	if clock == nil {
		clock = RealClock{}
	}
	isRoot := d.isRoot
	if isRoot == nil {
		isRoot = os.Getuid
	}
	lookPath := d.lookPath
	if lookPath == nil {
		lookPath = lookPathFunc
	}

	report := EnvironmentReport{
		Paths:      Layout{}.Paths(),
		DetectedAt: clock.Now(),
	}

	// /etc/os-release is the canonical distribution metadata source.
	if b, err := fs.ReadFile("/etc/os-release"); err == nil {
		id, ver := parseOSRelease(string(b))
		report.OS = id
		report.OSVersion = ver
		report.OSFamily = classifyFamily(string(b), id)
	} else {
		report.OS = "unknown"
		report.OSFamily = "linux-other"
	}

	// Kernel + arch via uname. Fall back to runtime.GOARCH when uname is not
	// usable so the report is still well-formed.
	report.Kernel = firstOutputToken(d.runner, "uname", "-r")
	report.Arch = normalizeArch(firstOutputToken(d.runner, "uname", "-m"), runtime.GOARCH)

	// systemd availability: /run/systemd/system present, or systemctl on PATH.
	report.Systemd = detectSystemd(fs, lookPath)

	report.IsRoot = isRoot() == 0

	// Detection never hard-fails on a missing optional signal; it returns the
	// best-effort report. A non-Linux host is the one hard failure because the
	// installer only targets Linux.
	if runtime.GOOS != "linux" {
		return result.Err[EnvironmentReport](
			errEnvironmentUnavailable(op, "XUI node install requires Linux",
				"goos", runtime.GOOS),
		)
	}
	return result.Ok(report)
}

// parseOSRelease extracts ID and VERSION_ID from the os-release(5) content.
// Lines are "KEY=value"; values may be double-quoted. Unknown keys are ignored.
func parseOSRelease(content string) (id, version string) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"`)
		switch key {
		case "ID":
			if id == "" {
				id = val
			}
		case "VERSION_ID":
			version = val
		}
	}
	return id, version
}

// classifyFamily decides the distribution family. It treats anything whose
// os-release ID or ID_LIKE contains a Debian-derived id as "debian"; everything
// else observed on Linux is "linux-other".
func classifyFamily(osReleaseContent, id string) string {
	lower := strings.ToLower(osReleaseContent)
	debIDs := []string{"debian", "ubuntu", "raspbian"}
	for _, deb := range debIDs {
		if id == deb {
			return "debian"
		}
		if strings.Contains(lower, "id_like=") && strings.Contains(lower, deb) {
			return "debian"
		}
		// Also catch "ID=..." lines or ID_LIKE mentioning the family.
		if strings.Contains(lower, "id="+deb) || strings.Contains(lower, deb) {
			return "debian"
		}
	}
	return "linux-other"
}

// detectSystemd applies the availability heuristic: /run/systemd/system exists,
// or systemctl is reachable on PATH. The unit directory is always
// /etc/systemd/system (rel resolved by Layout when relocated under a temp root,
// but environment detection reports the production path).
func detectSystemd(fs Filesystem, lookPath func(string) (string, error)) SystemdInfo {
	if fs.Exists("/run/systemd/system") {
		return SystemdInfo{Available: true, Reason: "/run/systemd/system exists", UnitDir: unitDirRel}
	}
	if _, err := lookPath("systemctl"); err == nil {
		return SystemdInfo{Available: true, Reason: "systemctl on PATH", UnitDir: unitDirRel}
	}
	return SystemdInfo{Available: false, Reason: "no /run/systemd/system and systemctl not on PATH", UnitDir: unitDirRel}
}

// normalizeArch maps raw uname -m output to one of amd64, arm64, arm, 386, or
// "unknown". When raw is empty it falls back to the Go runtime arch.
func normalizeArch(raw, fallback string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch raw {
	case "":
		return fallback
	case "x86_64", "amd64":
		return "amd64"
	case "aarch64", "arm64":
		return "arm64"
	case "armv5tel", "armv6l", "armv7l", "armv7", "arm", "arm32", "armv8":
		return "arm"
	case "i386", "i486", "i586", "i686", "x86":
		return "386"
	}
	return "unknown"
}

// firstOutputToken runs name with args and returns the first whitespace-delimited
// token of its stdout, or "" on any error. Used for uname queries where a
// missing token is a tolerable degradation.
func firstOutputToken(runner CommandRunner, name string, args ...string) string {
	if runner == nil {
		return ""
	}
	out, err := runner.Output(name, args...)
	if err != nil {
		return ""
	}
	if fields := strings.Fields(string(out)); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// lookPathFunc wraps exec.LookPath so it can be held as a field and faked.
var lookPathFunc = exec.LookPath
