//go:build linux

package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/node/install"
	"github.com/wcyws/xui/internal/node/xray"
)

type confirmRelease struct{ release Release }

func (r confirmRelease) Resolve(context.Context, string) (Release, error) { return r.release, nil }

type existingCoreFixture struct {
	t          *testing.T
	root       string
	plan       Plan
	input      ExistingCoreInput
	scripts    []string
	afterProbe func()
}

func (f *existingCoreFixture) Run(ctx context.Context, _ string, command string, stdin []byte) (sshtransport.CommandResult, error) {
	if command != "/bin/sh -s" {
		f.t.Fatal("unexpected remote command", command)
	}
	f.scripts = append(f.scripts, string(stdin))
	cmd := exec.CommandContext(ctx, "chroot", f.root, "/bin/sh", "-s")
	cmd.Env = []string{"PATH=/bin:/usr/bin", "LC_ALL=C"}
	cmd.Stdin = strings.NewReader(string(stdin))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	result := sshtransport.CommandResult{Stdout: out, Stderr: []byte(stderr.String())}
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			result.ExitCode = e.ExitCode()
		}
	}
	if len(f.scripts) == 1 && f.afterProbe != nil {
		f.afterProbe()
	}
	return result, err
}

func newExistingCoreFixture(t *testing.T) *existingCoreFixture {
	t.Helper()
	core := []byte("DD pre-CLI synthetic Core fixture; never executed\n")
	want, _ := xray.TrustedCoreDigest("26.9.9", "amd64")
	if want != digest(core) || os.Geteuid() != 0 {
		t.Skip("requires root and the explicit existing synthetic Core digest overlay; no real Node is opened")
	}
	f := &existingCoreFixture{t: t, root: t.TempDir()}
	write := func(path string, data []byte, mode os.FileMode) {
		t.Helper()
		path = filepath.Join(f.root, path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, mode); err != nil {
			t.Fatal(err)
		}
	}
	// Reuse the CLI chroot technique: copy only public shell tools/libraries;
	// no host proc, service sockets, credentials or Controller Source are mounted.
	for _, name := range []string{"sh", "id", "flock", "stat", "sha256sum", "cut", "tr", "awk", "sed", "uname", "cat", "date", "sleep"} {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		write("/bin/"+name, data, 0755)
		deps, err := exec.Command("ldd", path).CombinedOutput()
		if err != nil {
			t.Fatal(err, string(deps))
		}
		for _, dep := range strings.Fields(string(deps)) {
			if strings.HasPrefix(dep, "/") {
				data, err := os.ReadFile(dep)
				if err != nil {
					t.Fatal(err)
				}
				write(dep, data, 0755)
			}
		}
	}
	write("/run/xui-bootstrap.lock", nil, 0600)
	write("/dev/null", nil, 0666)
	write("/proc/sys/kernel/random/boot_id", []byte("fixture-os-boot\n"), 0600)
	write("/proc/2788/stat", []byte("2788 (xray) S "+strings.Repeat("0 ", 18)+"99\n"), 0600)
	binary := "/opt/xui/cores/xray/26.9.9/xray"
	write(binary, core, 0755)
	write("/proc/2788/cmdline", []byte(binary+"\x00run\x00-config\x00/etc/xui/core/config.json\x00"), 0600)
	write("/proc/2788/environ", nil, 0600)
	write("/usr/local/bin/xnode-agent", []byte("synthetic Agent; never executed\n"), 0755)
	write("/proc/501/cmdline", []byte("/usr/local/bin/xnode-agent\x00"), 0600)
	for path, target := range map[string]string{"/proc/2788/exe": binary, "/proc/501/exe": "/usr/local/bin/xnode-agent"} {
		if err := os.Symlink(target, filepath.Join(f.root, path)); err != nil {
			t.Fatal(err)
		}
	}
	health := `{"type":"response","request_id":"fresh-health","ok":true,"data":{"db_healthy":true,"core_healthy":true,"core_type":"xray"}}`
	snapshot := `{"type":"response","request_id":"fresh-snapshot","ok":true,"data":{"schema_version":"snapshot.xui/v1","traffic":{"value":{"node_id":"confirmation-node","source":"persisted_node_counters","node":{"inbound_total":0,"outbound_total":0,"cycle_usage":0}},"error":null},"running_config":{"value":null,"error":null},"xray":{"value":{"version":"26.9.9","runtime":{"pid":2788},"listeners":[{"address":"127.0.0.1","port":10085}]},"error":null}}}`
	cli := []byte("#!/bin/sh\ncase \"$*\" in\n'agent health --json') printf '%s\\n' " + shellSingleQuote(health) + ";;\n'snapshot --json') printf '%s\\n' " + shellSingleQuote(snapshot) + ";;\n*) exit 1;;\nesac\n")
	write("/usr/local/bin/xnode", cli, 0755)
	release := Release{Tag: "v0.1.5", Commit: strings.Repeat("a", 40), MetadataCommit: strings.Repeat("b", 40), ID: 1, CLI: map[string]Asset{}, Agent: map[string]Asset{}}
	for _, arch := range []string{"amd64", "arm64"} {
		release.CLI[arch] = Asset{SHA256: digest(cli), Name: "xnode", URL: "https://fixture.invalid/xnode", Size: int64(len(cli)), ID: 1}
		release.Agent[arch] = Asset{SHA256: digest([]byte("synthetic Agent; never executed\n")), Name: "agent", URL: "https://fixture.invalid/agent", Size: 33, ID: 2}
	}
	var err error
	f.plan, err = BuildReinstallPlan(context.Background(), "confirmation-node", Options{NodeRelease: release.Tag, Core: CoreOptions{Type: "xray", Version: "26.9.9", APIAddress: "127.0.0.1:10085"}}, confirmRelease{release})
	if err != nil {
		t.Fatal(err)
	}
	write("/etc/xui/core/config.json", f.plan.CoreConfig, 0600)
	write("/etc/xui/agent/config.json", f.plan.AgentConfig, 0600)
	unit, _ := install.RenderXrayUnit(binary, "/etc/xui/core/config.json")
	write("/etc/systemd/system/xray.service", []byte(unit.Content), 0644)
	write("/etc/systemd/system/xnode-agent.service", []byte(install.RenderAgentUnit(install.AgentUnitSpec{User: "root", WantsCore: true}).Content), 0644)
	files, _ := existingCoreFiles(f.plan, "amd64")
	input, _ := json.Marshal(map[string]any{"node_release": release.Tag, "core": f.plan.Options.Core, "cli_sha256": release.CLI["amd64"].SHA256, "agent_sha256": release.Agent["amd64"].SHA256, "core_archive_sha256": f.plan.CoreAssets["amd64"].SHA256, "core_config_sha256": digest(f.plan.CoreConfig), "agent_config_sha256": digest(f.plan.AgentConfig)})
	owner, _ := json.Marshal(install.BootstrapOwnership{Input: input, TaskID: "original-root", NodeID: f.plan.NodeID, PlanID: f.plan.ID, Files: files, Paths: install.BootstrapPaths(), Started: true, StateInitialized: true})
	write("/var/lib/xui/bootstrap-input.json", owner, 0600)
	write("/run/xui/socket-dir", nil, 0600)
	if err := syscall.Mknod(filepath.Join(f.root, "/run/xui/agent.sock"), syscall.S_IFSOCK|0600, 0); err != nil {
		t.Fatal(err)
	}
	write("/bin/systemctl", []byte(`#!/bin/sh
case "$1" in
is-active) if test -f /agent-started; then echo active; exit 0; else echo inactive; exit 3; fi;;
show)
 case "$3" in
 --property=ActiveState) echo active;;
 --property=FragmentPath) echo "/etc/systemd/system/$2";;
 --property=DropInPaths) echo;;
 --property=NeedDaemonReload) echo no;;
 --property=MainPID) if test "$2" = xray.service; then echo 2788; elif test -f /agent-started; then echo 501; else echo 0; fi;;
 --property=ExecMainPID|--property=ExecMainStartTimestampMonotonic|--property=ExecMainExitTimestampMonotonic|--property=NRestarts) if test -f /agent-ran-before; then echo 501; else echo 0; fi;;
 *) exit 1;;
 esac;;
enable) if flock -n /run/xui-bootstrap.lock -c ':'; then exit 90; fi; printf '%s\n' "$*" >> /actions;;
--job-mode=ignore-dependencies) test "$2 $3" = 'start xnode-agent.service' || exit 1; printf '%s\n' "$*" >> /actions; : > /agent-started;;
*) exit 1;;
esac
`), 0755)
	r := &Receipt{NodeID: f.plan.NodeID, Arch: "amd64", NodeRelease: release.Tag, CoreType: "xray", CoreVersion: "26.9.9", Outcome: "unknown", Phase: "core-start", ErrorCode: "bootstrap.core-start_failed", AgentConfigSHA256: digest(f.plan.AgentConfig), ObservedAt: time.Now().UTC(), CompletedActions: []string{"verified-assets", "installed-cli", "installed-core", "init-detect", "init-dirs", "init-state", "init-agent-config", "init-agent", "init-units", "core-checked"}}
	f.input = ExistingCoreInput{RootTaskID: "original-root", PreviousTaskID: "original-unknown", OSBootID: "fixture-os-boot", Original: Result{NodeID: f.plan.NodeID, NodeRelease: release.Tag, SourceCommit: release.Commit, MetadataCommit: release.MetadataCommit, ReleaseID: release.ID, PlanID: f.plan.ID, RetryRoot: "original-root", Outcome: "unknown", Phase: "unknown", ErrorCode: r.ErrorCode, Receipt: r}}
	return f
}

func TestConfirmExistingCoreRunsOnlyManagementTailWithOriginalLock(t *testing.T) {
	f := newExistingCoreFixture(t)
	before, _ := json.Marshal(f.input.Original)
	var saved []Result
	r, err := NewService(nil, nil, f, nil, nil, nil).ConfirmExistingCore(context.Background(), "new-operation", f.plan, f.input, func(r Result, _ int) error { saved = append(saved, r); return nil })
	if err != nil {
		t.Fatalf("ConfirmExistingCore: %v; scripts=%d", err, len(f.scripts))
	}
	if r.Outcome != "managed" || r.Confirmation == nil || r.Confirmation.CoreBootID != "2788:99" || r.Confirmation.PreviousTaskID != f.input.PreviousTaskID || len(saved) != 3 {
		t.Fatal("confirmation facts lost", fmt.Sprintf("%+v", r))
	}
	if err := VerifyBootstrap(f.plan, *r.Receipt); err == nil {
		t.Fatal("confirmation forged an original full installation receipt")
	}
	after, _ := json.Marshal(f.input.Original)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("old unknown changed")
	}
	for _, script := range f.scripts {
		if strings.Contains(script, "bootstrap-managed") || strings.Contains(script, "curl ") || strings.Contains(script, "systemctl start xray.service") {
			t.Fatal("installation/Core start replayed")
		}
	}
	data, _ := os.ReadFile(filepath.Join(f.root, "actions"))
	if strings.Count(string(data), "start xnode-agent.service") != 1 {
		t.Fatal("Agent was not started exactly once", string(data))
	}
	t.Log("real fixed shell/flock/file hashes in isolated chroot; systemd/proc/CLI replies are fixtures, no host or remote service started")
}

func TestConfirmExistingCoreRejectsOwnerOrGenerationChangeBeforeActions(t *testing.T) {
	for _, which := range []string{"owner", "generation"} {
		t.Run(which, func(t *testing.T) {
			f := newExistingCoreFixture(t)
			f.afterProbe = func() {
				path := filepath.Join(f.root, "/proc/2788/stat")
				data := []byte("2788 (xray) S " + strings.Repeat("0 ", 18) + "100\n")
				if which == "owner" {
					path = filepath.Join(f.root, "/var/lib/xui/bootstrap-input.json")
					data, _ = os.ReadFile(path)
					data = []byte(strings.Replace(string(data), "original-root", "different-root", 1))
				}
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			r, err := NewService(nil, nil, f, nil, nil, nil).ConfirmExistingCore(context.Background(), "new-operation", f.plan, f.input, func(Result, int) error { return nil })
			if err == nil || r.Outcome != "unknown" {
				t.Fatal("changed binding accepted", err)
			}
			if _, err := os.Stat(filepath.Join(f.root, "actions")); !os.IsNotExist(err) {
				t.Fatal("mutation occurred after binding changed")
			}
		})
	}
}

func TestConfirmExistingCoreRejectsInactiveAgentWithExecutionHistory(t *testing.T) {
	f := newExistingCoreFixture(t)
	if err := os.WriteFile(filepath.Join(f.root, "agent-ran-before"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := NewService(nil, nil, f, nil, nil, nil).ConfirmExistingCore(context.Background(), "new-operation", f.plan, f.input, func(Result, int) error { return nil })
	if err == nil || r.Outcome != "unknown" || len(f.scripts) != 1 {
		t.Fatal("inactive Agent with Exec history was treated as unstarted")
	}
	if _, err := os.Stat(filepath.Join(f.root, "actions")); !os.IsNotExist(err) {
		t.Fatal("existing Agent execution was replayed")
	}
}
