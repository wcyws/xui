//go:build linux

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestManagedBootstrapCLIUmask077(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("isolated production CLI installation requires root for chroot")
	}
	for _, coreVersion := range []string{"26.7.28", "26.9.9"} {
		t.Run(coreVersion, func(t *testing.T) { testManagedBootstrapCLI(t, coreVersion, "") })
	}
}

func TestManagedBootstrapCLIUnitModes(t *testing.T) {
	archive := os.Getenv("XUI_BOOTSTRAP_CORE_ARCHIVE")
	if archive == "" {
		t.Skip("supply the fixed official 26.9.9 archive for this real installer boundary")
	}
	testManagedBootstrapCLI(t, "26.9.9", archive)
}

func testManagedBootstrapCLI(t *testing.T, coreVersion, coreArchive string) {
	if os.Geteuid() != 0 {
		t.Skip("isolated production CLI installation requires root for chroot")
	}
	chroot, err := exec.LookPath("chroot")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, dir := range []string{"stage", "run", "proc/self", "usr/bin", "dev", "tmp"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mknod(filepath.Join(root, "dev/null"), syscall.S_IFCHR|0666, 0x103); err != nil {
		t.Fatal(err)
	}
	// os.Executable reads this path; no host /proc or service sockets are mounted.
	if err := os.Symlink("/stage/xnode", filepath.Join(root, "proc/self/exe")); err != nil {
		t.Fatal(err)
	}
	build := func(target, source string) {
		t.Helper()
		cmd := exec.Command("go", "build", "-mod=readonly", "-o", filepath.Join(root, target), source)
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", source, err, output)
		}
	}
	build("stage/xnode", ".")
	build("stage/xnode-agent", "../xnode-agent")
	// Only the service read boundary is a fixture. No service mutation succeeds.
	serviceSource := filepath.Join(root, "systemctl.go")
	if err := os.WriteFile(serviceSource, []byte(`package main
import ("fmt"; "os")
func main() {
 switch os.Args[1] {
 case "is-active": fmt.Println("inactive"); os.Exit(3)
 case "show":
  if _,err:=os.Stat("/etc/systemd/system/xray.service");err==nil { fmt.Println("FragmentPath=/etc/systemd/system/xray.service\nDropInPaths=") } else { fmt.Println("FragmentPath=\nDropInPaths=") }
 case "daemon-reload":
 default: os.Exit(1)
 }
}
`), 0600); err != nil {
		t.Fatal(err)
	}
	build("usr/bin/systemctl", serviceSource)
	// A matching digest reaches CLI installation, then the invalid archive stops
	// the real Core installer before any service/configuration mutation.
	archiveBytes := []byte("invalid Core archive")
	if coreArchive != "" {
		archiveBytes, err = os.ReadFile(coreArchive)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(archiveBytes)
		if hex.EncodeToString(sum[:]) != "1eb9175d0f0a8f8149c9230a7fc5ae66ce332ed20a53155ce61fe62e3f58b7df" {
			t.Fatal("use the fixed official 26.9.9 archive")
		}
	}
	if err := os.WriteFile(filepath.Join(root, "stage/core.zip"), archiveBytes, 0600); err != nil {
		t.Fatal(err)
	}
	digest := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		return hex.EncodeToString(sum[:])
	}
	input, err := json.Marshal(map[string]any{
		"node_id": "cli-mode-node", "node_release": "0.0.0-dev",
		"task_id": "cli-mode-task", "plan_id": "cli-mode-plan",
		"core":         map[string]string{"type": "xray", "version": coreVersion, "api_address": "127.0.0.1:10085"},
		"core_config":  json.RawMessage(`{}`),
		"agent_binary": "/stage/xnode-agent", "agent_sha256": digest("stage/xnode-agent"),
		"cli_sha256":   digest("stage/xnode"),
		"core_archive": "/stage/core.zip", "core_archive_sha256": digest("stage/core.zip"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if coreVersion == "26.9.9" {
		selected := filepath.Join(root, "opt/xui/cores/xray", coreVersion, "xray")
		if err := os.MkdirAll(filepath.Dir(selected), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(selected, []byte("unowned existing Core"), 0755); err != nil {
			t.Fatal(err)
		}
		probe := exec.Command(chroot, root, "/stage/xnode", "bootstrap-managed", "--json")
		probe.Env = append(os.Environ(), "PATH=/usr/bin")
		probe.Stdin = bytes.NewReader(input)
		var raw bytes.Buffer
		probe.Stdout = &raw
		if err := probe.Run(); err == nil || !strings.Contains(raw.String(), `"error_code":"existing_installation_conflict"`) {
			t.Fatalf("unowned selected Core accepted: %v %s", err, &raw)
		}
		if _, err := os.Stat(filepath.Join(root, "usr/local/bin/xnode")); !os.IsNotExist(err) {
			t.Fatalf("CLI installed before selected Core conflict: %v", err)
		}
		// Remove only this test's private conflict fixtures before the
		// independent fresh-install archive/mode observation below.
		for _, path := range []string{selected, filepath.Join(root, "var/lib/xui/bootstrap-input.json")} {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Set umask in the child shell, leaving the Go test process unchanged.
	cmd := exec.Command("sh", "-c", `umask 077; exec "$@"`, "bootstrap-mode-test", chroot, root, "/stage/xnode", "bootstrap-managed", "--json")
	cmd.Env = append(os.Environ(), "PATH=/usr/bin")
	cmd.Stdin = bytes.NewReader(input)
	var output, diagnostic bytes.Buffer
	cmd.Stdout, cmd.Stderr = &output, &diagnostic
	err = cmd.Run()
	wantFailure := "zip: not a valid zip file"
	if coreArchive != "" {
		wantFailure = "phase=start"
	}
	if err == nil || !strings.Contains(diagnostic.String(), wantFailure) {
		t.Fatalf("expected real archive failure after CLI installation: %v\nstdout=%s\nstderr=%s", err, output.String(), diagnostic.String())
	}
	var receipt struct {
		Phase            string   `json:"phase"`
		Outcome          string   `json:"outcome"`
		CompletedActions []string `json:"completed_actions"`
	}
	if err := json.Unmarshal(output.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	if coreArchive != "" {
		if receipt.Outcome != "unknown" || !slices.Contains(receipt.CompletedActions, "init-units") {
			t.Fatalf("real unit creation not reached: %s", output.String())
		}
		var owner struct {
			Files map[string]string `json:"files"`
		}
		raw, err := os.ReadFile(filepath.Join(root, "var/lib/xui/bootstrap-input.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &owner); err != nil {
			t.Fatal(err)
		}
		for _, unit := range []string{"xnode-agent.service", "xray.service"} {
			path := "/etc/systemd/system/" + unit
			info, err := os.Stat(filepath.Join(root, path))
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm() != 0644 || owner.Files[path] != digest(path) {
				t.Fatalf("unit mode/ownership differs: %s %04o", unit, info.Mode().Perm())
			}
			t.Logf("real CLI unit=%s mode=%04o ownership digest matched; service start deliberately fails, outcome=%s", unit, info.Mode().Perm(), receipt.Outcome)
		}
		return
	}
	if receipt.Phase != "install" || receipt.Outcome != "failed" || !slices.Contains(receipt.CompletedActions, "installed-cli") {
		t.Fatalf("CLI installation not completed: %s", output.String())
	}
	info, err := os.Stat(filepath.Join(root, "usr/local/bin/xnode"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("xnode bootstrap-managed --json: umask=077 target=/usr/local/bin/xnode mode=%04o phase=%s outcome=%s actions=%v", info.Mode().Perm(), receipt.Phase, receipt.Outcome, receipt.CompletedActions)
	if got := info.Mode().Perm(); got != 0755 {
		t.Fatalf("installed CLI mode=%04o, want 0755 under umask 077", got)
	}
}
