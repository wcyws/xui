package install

import (
	"errors"
	"testing"
	"time"
)

func TestEnvironmentDetector_Detect_DebianLike(t *testing.T) {
	fs := newMemFS(t)
	writeDebianOSRelease(t, fs, "ubuntu", "22.04")

	runner := newFakeRunner()
	runner.outputs["uname -r"] = "6.1.0-test\n"
	runner.outputs["uname -m"] = "x86_64\n"

	clock := fixedClock{t: time.Unix(1_700_000_000, 0)}

	d := EnvironmentDetector{
		fs:       fs,
		runner:   runner,
		clock:    clock,
		isRoot:   func() int { return 1000 },
		lookPath: func(string) (string, error) { return "/usr/bin/systemctl", nil },
	}

	res := d.Detect()
	if res.IsErr() {
		t.Fatalf("Detect returned error: %v", res.Err())
	}
	r := res.Value()
	if r.OS != "ubuntu" {
		t.Errorf("OS = %q, want ubuntu", r.OS)
	}
	if r.OSVersion != "22.04" {
		t.Errorf("OSVersion = %q, want 22.04", r.OSVersion)
	}
	if r.OSFamily != "debian" {
		t.Errorf("OSFamily = %q, want debian", r.OSFamily)
	}
	if r.Kernel != "6.1.0-test" {
		t.Errorf("Kernel = %q, want 6.1.0-test", r.Kernel)
	}
	if r.Arch != "amd64" {
		t.Errorf("Arch = %q, want amd64", r.Arch)
	}
	if !r.Systemd.Available {
		t.Errorf("Systemd.Available = false, want true (%s)", r.Systemd.Reason)
	}
	if r.Systemd.UnitDir != "/etc/systemd/system" {
		t.Errorf("UnitDir = %q, want /etc/systemd/system", r.Systemd.UnitDir)
	}
	if r.IsRoot {
		t.Errorf("IsRoot = true, want false")
	}
	if r.DetectedAt != clock.t {
		t.Errorf("DetectedAt = %v, want %v", r.DetectedAt, clock.t)
	}
	if r.Paths["bin"] != "/usr/local/bin" {
		t.Errorf("Paths[bin] = %q, want /usr/local/bin", r.Paths["bin"])
	}
	if r.Paths["etc"] != "/etc/xui" {
		t.Errorf("Paths[etc] = %q, want /etc/xui", r.Paths["etc"])
	}
	if r.Paths["opt"] != "/opt/xui" {
		t.Errorf("Paths[opt] = %q, want /opt/xui", r.Paths["opt"])
	}
	if r.Paths["units"] != "/etc/systemd/system" {
		t.Errorf("Paths[units] = %q", r.Paths["units"])
	}
}

func TestEnvironmentDetector_Detect_ArchNormalization(t *testing.T) {
	cases := []struct {
		uname, want string
	}{
		{"aarch64\n", "arm64"},
		{"armv7l\n", "arm"},
		{"i686\n", "386"},
		{"x86_64\n", "amd64"},
	}
	for _, tc := range cases {
		t.Run(tc.uname, func(t *testing.T) {
			fs := newMemFS(t)
			runner := newFakeRunner()
			runner.outputs["uname -m"] = tc.uname
			d := EnvironmentDetector{fs: fs, runner: runner, clock: fixedClock{}, isRoot: func() int { return 0 }}
			res := d.Detect()
			if res.IsErr() {
				t.Fatalf("Detect error: %v", res.Err())
			}
			if got := res.Value().Arch; got != tc.want {
				t.Errorf("Arch = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEnvironmentDetector_Detect_NoSystemd(t *testing.T) {
	fs := newMemFS(t)
	d := EnvironmentDetector{
		fs:       fs,
		runner:   newFakeRunner(),
		clock:    fixedClock{},
		isRoot:   func() int { return 0 },
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
	}
	res := d.Detect()
	if res.IsErr() {
		t.Fatalf("Detect error: %v", res.Err())
	}
	r := res.Value()
	if r.Systemd.Available {
		t.Errorf("Systemd.Available = true, want false")
	}
	if r.Systemd.Reason == "" {
		t.Errorf("Reason should be non-empty when unavailable")
	}
	// No os-release -> unknown OS, linux-other family.
	if r.OS != "unknown" {
		t.Errorf("OS = %q, want unknown", r.OS)
	}
	if r.OSFamily != "linux-other" {
		t.Errorf("OSFamily = %q, want linux-other", r.OSFamily)
	}
}

func TestEnvironmentDetector_Detect_SystemdViaSocket(t *testing.T) {
	fs := newMemFS(t)
	if err := fs.MkdirAll("/run/systemd/system", 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	d := EnvironmentDetector{
		fs:     fs,
		runner: newFakeRunner(),
		clock:  fixedClock{},
		isRoot: func() int { return 0 },
		// lookPath would say not found, but the socket path should win
		lookPath: func(string) (string, error) { return "", errors.New("not found") },
	}
	res := d.Detect()
	if res.IsErr() {
		t.Fatalf("Detect error: %v", res.Err())
	}
	if !res.Value().Systemd.Available {
		t.Fatalf("Systemd.Available = false, want true via socket")
	}
	if got := res.Value().Systemd.Reason; got != "/run/systemd/system exists" {
		t.Errorf("Reason = %q", got)
	}
}

// TestEnvironmentDetector_RealHost is a tiny smoke that runs the production
// detector against this (Linux) host. It must not mutate anything. It only
// asserts the report is well-formed; values vary by host.
func TestEnvironmentDetector_RealHostSmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping real-host smoke in -short")
	}
	res := NewEnvironmentDetector().Detect()
	if res.IsErr() {
		t.Fatalf("real Detect error: %v", res.Err())
	}
	r := res.Value()
	if r.Arch == "" || r.Arch == "unknown" {
		t.Errorf("Arch = %q, want a known arch", r.Arch)
	}
	if r.Paths["bin"] != "/usr/local/bin" {
		t.Errorf("Paths[bin] = %q", r.Paths["bin"])
	}
}
