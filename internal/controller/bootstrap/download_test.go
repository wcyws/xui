package bootstrap

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type downloadRelease struct{}

func (downloadRelease) Resolve(_ context.Context, tag string) (Release, error) {
	r := Release{Tag: tag, Commit: strings.Repeat("a", 40), ID: 1, CLI: map[string]Asset{}, Agent: map[string]Asset{}}
	for _, arch := range []string{"amd64", "arm64"} {
		a := Asset{URL: "https://github.com/wcyws/xui-releases/releases/download/" + tag + "/xnode-" + arch, SHA256: strings.Repeat("0", 64)}
		r.CLI[arch] = a
		r.Agent[arch] = a
	}
	return r, nil
}

// This executes the generated download shell with isolated filesystem probes
// and fixture curl/uname. The real sha256sum must reject bytes before execute;
// it is architecture/protocol evidence, not a systemd installation test.
func TestNodeDownloadSelectsArchitectureAndRejectsWrongDigest(t *testing.T) {
	plan, err := BuildBootstrapPlan(context.Background(), "node-proof", Options{NodeRelease: "v0.1.0-proof", Core: CoreOptions{Type: "xray", Version: "26.7.28", APIAddress: "127.0.0.1:19813"}}, downloadRelease{})
	if err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"x86_64", "aarch64", "riscv64"} {
		t.Run(arch, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			if err := os.MkdirAll(bin, 0755); err != nil {
				t.Fatal(err)
			}
			write := func(p, s string) {
				t.Helper()
				if err := os.WriteFile(p, []byte(s), 0755); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(root, "os-release"), "ID=debian\nVERSION_ID=12\n")
			write(filepath.Join(bin, "id"), "#!/bin/sh\necho 0\n")
			write(filepath.Join(bin, "uname"), "#!/bin/sh\necho "+arch+"\n")
			write(filepath.Join(bin, "systemctl"), "#!/bin/sh\necho inactive\nexit 3\n")
			write(filepath.Join(bin, "curl"), "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$PROOF_ROOT/downloads\"\nwhile [ \"$1\" != '-o' ]; do shift; done\nprintf '#!/bin/sh\\ntouch %s/executed\\n' \"$PROOF_ROOT\" > \"$2\"\n")
			script, err := downloadScript(plan, "download-proof")
			if err != nil {
				t.Fatal(err)
			}
			script = strings.ReplaceAll(script, ". /etc/os-release", ". "+shellSingleQuote(filepath.Join(root, "os-release")))
			script = strings.ReplaceAll(script, "/run/systemd/system", root)
			script = strings.ReplaceAll(script, "/var/tmp/", root+"/")
			// Protected absolute paths are redirected only for this shell fixture.
			for _, prefix := range []string{"/usr/local/", "/etc/", "/var/lib/", "/opt/", "/run/", "/usr/lib/", "/lib/"} {
				script = strings.ReplaceAll(script, prefix, root+"/abs"+prefix)
			}
			cmd := exec.Command("/bin/sh", "-s")
			cmd.Stdin = strings.NewReader(script)
			cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "PROOF_ROOT="+root)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("bad bytes accepted: %s", out)
			}
			if _, err := os.Stat(filepath.Join(root, "executed")); !os.IsNotExist(err) {
				t.Fatal("unverified binary executed")
			}
			downloads, _ := os.ReadFile(filepath.Join(root, "downloads"))
			if arch == "riscv64" {
				if len(downloads) != 0 || !strings.Contains(string(out), "unsupported_arch") {
					t.Fatalf("unsupported arch reached download: %s %s", downloads, out)
				}
				return
			}
			selected := "amd64"
			if arch == "aarch64" {
				selected = "arm64"
			}
			if !strings.Contains(string(downloads), "/xnode-"+selected) || !strings.Contains(string(out), "asset_digest_mismatch") {
				t.Fatalf("wrong selection/digest boundary: %s %s", downloads, out)
			}
		})
	}
}
