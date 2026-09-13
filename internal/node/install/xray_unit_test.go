package install

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func xrayShowKey() string {
	return keyOf("systemctl", []string{"show", xrayServiceUnit, "--property=FragmentPath", "--property=DropInPaths"})
}

func TestRenderXrayUnit_UsesEnvExecAndSystemdPathEscaping(t *testing.T) {
	binary := `/opt/x ray\bin/"xray"'$%.bin`
	config := `/etc/x ray\config/"active"'$%.json`

	tmpl, err := renderXrayUnit(binary, config)
	if err != nil {
		t.Fatalf("renderXrayUnit error: %v", err)
	}
	if tmpl.Name != xrayServiceUnit {
		t.Fatalf("Name = %q, want %q", tmpl.Name, xrayServiceUnit)
	}
	wantExec := `ExecStart=/usr/bin/env -u xray.location.confdir -u XRAY_LOCATION_CONFDIR -- "/opt/x ray\\bin/\"xray\"'$$%%.bin" run -config "/etc/x ray\\config/\"active\"'$$%%.json"` + "\n"
	if !strings.Contains(tmpl.Content, wantExec) {
		t.Fatalf("ExecStart missing or incorrect:\nwant substring:\n%s\ngot:\n%s", wantExec, tmpl.Content)
	}
	for _, want := range []string{"Type=simple\n", "Restart=on-failure\n", "WantedBy=multi-user.target\n"} {
		if !strings.Contains(tmpl.Content, want) {
			t.Errorf("unit missing %q:\n%s", want, tmpl.Content)
		}
	}
	for _, forbidden := range []string{"UnsetEnvironment=", "Environment="} {
		if strings.Contains(tmpl.Content, forbidden) {
			t.Errorf("unit contains forbidden %q:\n%s", forbidden, tmpl.Content)
		}
	}
}

func TestRenderXrayUnit_RejectsNonAbsoluteAndControlPaths(t *testing.T) {
	tests := []struct {
		name   string
		binary string
		config string
	}{
		{name: "relative binary", binary: "xray", config: "/etc/xray/config.json"},
		{name: "relative config", binary: "/usr/bin/xray", config: "config.json"},
		{name: "control binary", binary: "/usr/bin/xray\nprobe", config: "/etc/xray/config.json"},
		{name: "control config", binary: "/usr/bin/xray", config: "/etc/xray/config\t.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := renderXrayUnit(tt.binary, tt.config); err == nil {
				t.Fatal("renderXrayUnit succeeded, want path validation error")
			}
		})
	}
}

func TestUnitInstaller_BindXrayService_WritesReloadsAndVerifies(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	runner.outputs[xrayShowKey()] = "FragmentPath=/etc/systemd/system/xray.service\nDropInPaths=\n"
	writeFS := &recordingWriteFS{Filesystem: fs}
	u := UnitInstaller{
		fs:      writeFS,
		runner:  runner,
		UnitDir: "/etc/systemd/system",
	}

	binary := "/opt/xray/bin/xray"
	config := "/etc/xui/xray/config.json"
	if err := u.BindXrayService(binary, config); err != nil {
		t.Fatalf("BindXrayService error: %v", err)
	}

	unitPath := "/etc/systemd/system/xray.service"
	if !fs.Exists(unitPath) {
		t.Fatalf("unit was not written at %s", unitPath)
	}
	got, err := fs.ReadFile(unitPath)
	if err != nil {
		t.Fatal(err)
	}
	want, err := renderXrayUnit(binary, config)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want.Content {
		t.Errorf("unit content mismatch:\nwant:\n%s\ngot:\n%s", want.Content, got)
	}
	if writeFS.lastPerm != 0o644 {
		t.Errorf("unit write mode = %o, want 0644", writeFS.lastPerm)
	}
	wantCalls := []string{"systemctl daemon-reload", xrayShowKey()}
	if !reflect.DeepEqual(runner.calls, wantCalls) {
		t.Errorf("runner calls = %v, want %v", runner.calls, wantCalls)
	}
}

func TestUnitInstaller_BindXrayService_RejectsDryRun(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	u := UnitInstaller{fs: fs, runner: runner, UnitDir: "/etc/systemd/system", DryRun: true}

	if err := u.BindXrayService("/usr/bin/xray", "/etc/xui/xray.json"); err == nil {
		t.Fatal("BindXrayService succeeded in DryRun")
	}
	if fs.Exists("/etc/systemd/system/xray.service") {
		t.Fatal("DryRun wrote xray.service")
	}
	if len(runner.calls) != 0 {
		t.Fatalf("DryRun runner calls = %v, want none", runner.calls)
	}
}

func TestUnitInstaller_BindXrayService_PreservesReloadCause(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	reloadErr := errors.New("reload failed")
	runner.errs["systemctl daemon-reload"] = reloadErr
	u := UnitInstaller{fs: fs, runner: runner, UnitDir: "/etc/systemd/system"}

	err := u.BindXrayService("/usr/bin/xray", "/etc/xui/xray.json")
	if err == nil {
		t.Fatal("BindXrayService succeeded, want reload error")
	}
	if !errors.Is(err, reloadErr) {
		t.Errorf("error = %v, want reload cause", err)
	}
	if !fs.Exists("/etc/systemd/system/xray.service") {
		t.Fatal("unit was not retained after reload failure")
	}
	if len(runner.calls) != 1 || runner.calls[0] != "systemctl daemon-reload" {
		t.Errorf("runner calls = %v, want reload only", runner.calls)
	}
}

func TestUnitInstaller_BindXrayService_PreservesShowCause(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	showErr := errors.New("show failed")
	runner.errs[xrayShowKey()] = showErr
	u := UnitInstaller{fs: fs, runner: runner, UnitDir: "/etc/systemd/system"}

	err := u.BindXrayService("/usr/bin/xray", "/etc/xui/xray.json")
	if err == nil {
		t.Fatal("BindXrayService succeeded, want show error")
	}
	if !errors.Is(err, showErr) {
		t.Errorf("error = %v, want show cause", err)
	}
	if !fs.Exists("/etc/systemd/system/xray.service") {
		t.Fatal("unit was not retained after show failure")
	}
}

func TestUnitInstaller_BindXrayService_RejectsDropInAndKeepsIt(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system/xray.service.d")
	dropIn := "/etc/systemd/system/xray.service.d/override.conf"
	if err := fs.WriteFile(dropIn, []byte("[Service]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := newFakeRunner()
	runner.outputs[xrayShowKey()] = "FragmentPath=/etc/systemd/system/xray.service\nDropInPaths=" + dropIn + "\n"
	u := UnitInstaller{fs: fs, runner: runner, UnitDir: "/etc/systemd/system"}

	err := u.BindXrayService("/usr/bin/xray", "/etc/xui/xray.json")
	if err == nil || !strings.Contains(err.Error(), "drop-in") {
		t.Fatalf("error = %v, want drop-in rejection", err)
	}
	if !fs.Exists(dropIn) {
		t.Fatal("drop-in was removed")
	}
	if !fs.Exists("/etc/systemd/system/xray.service") {
		t.Fatal("base unit was not retained after drop-in rejection")
	}
}

func TestUnitInstaller_BindXrayService_RejectsWrongFragmentPath(t *testing.T) {
	fs := newMemFS(t)
	mkdir(t, fs, "/etc/systemd/system")
	runner := newFakeRunner()
	runner.outputs[xrayShowKey()] = "FragmentPath=/usr/lib/systemd/system/xray.service\nDropInPaths=\n"
	u := UnitInstaller{fs: fs, runner: runner, UnitDir: "/etc/systemd/system"}

	err := u.BindXrayService("/usr/bin/xray", "/etc/xui/xray.json")
	if err == nil || !strings.Contains(err.Error(), "FragmentPath") {
		t.Fatalf("error = %v, want FragmentPath rejection", err)
	}
}

func TestRenderXrayUnit_SystemdAnalyzeVerify(t *testing.T) {
	analyzer, err := exec.LookPath("systemd-analyze")
	if err != nil {
		t.Skipf("systemd-analyze unavailable: %v", err)
	}
	dir := filepath.Join(t.TempDir(), `xray root 'quote" slash\ dollar$ percent%`)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, `xray 'bin" slash\ dollar$ percent%`)
	if err := os.WriteFile(binary, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, `config 'file" slash\ dollar$ percent%.json`)
	if err := os.WriteFile(config, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tmpl, err := renderXrayUnit(binary, config)
	if err != nil {
		t.Fatal(err)
	}
	unitPath := filepath.Join(dir, tmpl.Name)
	if err := os.WriteFile(unitPath, []byte(tmpl.Content), 0o644); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(analyzer, "verify", unitPath).CombinedOutput()
	if err != nil {
		t.Fatalf("systemd-analyze verify failed: %v\n%s", err, output)
	}
	if trimmed := strings.TrimSpace(string(output)); trimmed != "" {
		t.Fatalf("systemd-analyze verify emitted diagnostic: %s", trimmed)
	}
}

func TestXrayExec_EnvProbeClearsBothConfdirNames(t *testing.T) {
	cmd := exec.Command("/usr/bin/env", "-u", "xray.location.confdir", "-u", "XRAY_LOCATION_CONFDIR", "--", "/usr/bin/env")
	cmd.Env = append(os.Environ(), "xray.location.confdir=/tmp/dotted", "XRAY_LOCATION_CONFDIR=/tmp/uppercase")
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("env probe failed: %v", err)
	}
	for _, line := range strings.Split(string(output), "\n") {
		for _, name := range []string{"xray.location.confdir", "XRAY_LOCATION_CONFDIR"} {
			if strings.HasPrefix(line, name+"=") {
				t.Errorf("final env still contains %q: %q", name, line)
			}
		}
	}
}
