package bootstrap

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wcyws/xui/internal/controller/sshtransport"
)

// Preserve the pre-migration asset URLs in the frozen-plan fixtures.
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

type downloadShellRunner func(context.Context, string, string, []byte) (sshtransport.CommandResult, error)

func (run downloadShellRunner) Run(ctx context.Context, nodeID, command string, input []byte) (sshtransport.CommandResult, error) {
	return run(ctx, nodeID, command, input)
}

// ExecutePlan and its entire generated /bin/sh script are real. OS/path probes,
// APT and curl are isolated fixtures; sha256sum verifies actual fixture bytes.
// The downloaded CLI stops at an explicit fixture installation boundary. This
// proves preparation/receipt handling, not HTTPS connectivity or Node install.
func TestExecutePlanPreparesDownloadDependencies(t *testing.T) {
	const cli = `#!/bin/sh
printf 'execute:%s\n' "$*" >> "$PROOF_ROOT/events"
cat > "$PROOF_ROOT/received-input.json"
printf '{"phase":"install","outcome":"failed","error_code":"fixture_install_boundary"}\n'
exit 1
`
	const curl = `#!/bin/sh
printf '%s\n' "$*" >> "$PROOF_ROOT/downloads"
while [ "$1" != '-o' ]; do shift; done
printf 'curl:%s\n' "${2##*/}" >> "$PROOF_ROOT/events"
[ "${2##*/}" != "$PROOF_CURL_FAIL" ] || { printf 'fixture curl failed\n' >&2; exit 18; }
cp "$PROOF_ROOT/${2##*/}.bytes" "$2"
[ "${2##*/}" != "$PROOF_DIGEST_FAIL" ] || printf 'fixture corrupt bytes\n' >> "$2"
`
	const digest = `#!/bin/sh
IFS= read -r entry
file=${entry#*  }
if printf '%s\n' "$entry" | "$PROOF_SHA256SUM" "$@"; then code=0; else code=$?; fi
printf 'digest:%s:%s\n' "${file##*/}" "$code" >> "$PROOF_ROOT/events"
exit "$code"
`
	const apt = `#!/bin/sh
printf 'apt:%s:%s\n' "$*" "${DEBIAN_FRONTEND-}" >> "$PROOF_ROOT/events"
printf 'APT fixture stdout: %s\n' "$*"
printf 'APT fixture stderr: %s\n' "$*" >&2
[ "$1" != "$PROOF_APT_FAIL" ] || exit 42
if [ "$1" = install ]; then
 cp "$PROOF_ROOT/curl-fixture" "$PROOF_ROOT/bin/curl"
 mkdir -p "$PROOF_ROOT/abs/etc/ssl/certs"
 printf 'fixture CA\n' > "$PROOF_ROOT/abs/etc/ssl/certs/ca-certificates.crt"
fi
`
	const cliVerified = "curl:xnode\ndigest:xnode:0\n"
	const agentVerified = cliVerified + "curl:xnode-agent\ndigest:xnode-agent:0\n"
	const downloaded = agentVerified + "curl:core.zip\ndigest:core.zip:0\nexecute:bootstrap-managed --json\n"
	const prepared = "apt:update:\napt:install -y --no-install-recommends curl ca-certificates:noninteractive\n" + downloaded
	const packageOutput = "APT fixture stdout: update\nAPT fixture stderr: update\nAPT fixture stdout: install -y --no-install-recommends curl ca-certificates\nAPT fixture stderr: install -y --no-install-recommends curl ca-certificates\n"
	for _, tc := range []struct {
		name, ca, aptFail, phase, code, events, stderr string
		curlFail, digestFail                           string
		curl, caFile                                   bool
	}{
		{name: "both_missing", phase: "install", code: "fixture_install_boundary", events: prepared, stderr: packageOutput},
		{name: "curl_missing_ca_present", caFile: true, ca: "fixture CA\n", phase: "install", code: "fixture_install_boundary", events: prepared, stderr: packageOutput},
		{name: "curl_present_ca_missing", curl: true, phase: "install", code: "fixture_install_boundary", events: prepared, stderr: packageOutput},
		{name: "curl_present_ca_empty", curl: true, caFile: true, phase: "install", code: "fixture_install_boundary", events: prepared, stderr: packageOutput},
		{name: "both_present", curl: true, caFile: true, ca: "fixture CA\n", phase: "install", code: "fixture_install_boundary", events: downloaded},
		{name: "update_failed", aptFail: "update", phase: "download", code: "download_dependency_failed", events: "apt:update:\n", stderr: "APT fixture stdout: update\nAPT fixture stderr: update\n"},
		{name: "install_failed", aptFail: "install", phase: "download", code: "download_dependency_failed", events: "apt:update:\napt:install -y --no-install-recommends curl ca-certificates:noninteractive\n", stderr: packageOutput},
		{name: "http1_cli_curl_failed", curl: true, caFile: true, ca: "fixture CA\n", curlFail: "xnode", phase: "download", code: "download_failed", events: "curl:xnode\n", stderr: "fixture curl failed\n"},
		{name: "http1_agent_curl_failed", curl: true, caFile: true, ca: "fixture CA\n", curlFail: "xnode-agent", phase: "download", code: "download_failed", events: cliVerified + "curl:xnode-agent\n", stderr: "fixture curl failed\n"},
		{name: "http1_core_curl_failed", curl: true, caFile: true, ca: "fixture CA\n", curlFail: "core.zip", phase: "download", code: "download_failed", events: agentVerified + "curl:core.zip\n", stderr: "fixture curl failed\n"},
		{name: "http1_cli_digest_failed", curl: true, caFile: true, ca: "fixture CA\n", digestFail: "xnode", phase: "verify-assets", code: "asset_digest_mismatch", events: "curl:xnode\ndigest:xnode:1\n"},
		{name: "http1_agent_digest_failed", curl: true, caFile: true, ca: "fixture CA\n", digestFail: "xnode-agent", phase: "verify-assets", code: "asset_digest_mismatch", events: cliVerified + "curl:xnode-agent\ndigest:xnode-agent:1\n"},
		{name: "http1_core_digest_failed", curl: true, caFile: true, ca: "fixture CA\n", digestFail: "core.zip", phase: "verify-assets", code: "asset_digest_mismatch", events: agentVerified + "curl:core.zip\ndigest:core.zip:1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			write := func(path, content string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0700); err != nil {
					t.Fatal(err)
				}
			}
			for _, command := range []string{"mkdir", "rm", "chmod", "cat", "cp"} {
				path, err := exec.LookPath(command)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(bin, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path, filepath.Join(bin, command)); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(root, "os-release"), "ID=debian\nVERSION_ID=12\n")
			write(filepath.Join(bin, "id"), "#!/bin/sh\nprintf '0\\n'\n")
			write(filepath.Join(bin, "uname"), "#!/bin/sh\nprintf 'x86_64\\n'\n")
			write(filepath.Join(bin, "systemctl"), "#!/bin/sh\nprintf 'inactive\\n'\nexit 3\n")
			write(filepath.Join(bin, "apt-get"), apt)
			write(filepath.Join(bin, "sha256sum"), digest)
			sha256sum, err := exec.LookPath("sha256sum")
			if err != nil {
				t.Fatal(err)
			}
			write(filepath.Join(root, "curl-fixture"), curl)
			if tc.curl {
				write(filepath.Join(bin, "curl"), curl)
			}
			if tc.caFile {
				write(filepath.Join(root, "abs/etc/ssl/certs/ca-certificates.crt"), tc.ca)
			}
			contents := map[string]string{"xnode": cli, "xnode-agent": "fixture Agent bytes\n", "core.zip": "fixture Core archive bytes\n"}
			plan := Plan{NodeID: "node-proof", ID: "fixture-plan", Options: Options{NodeRelease: "v0.1.0-proof", Core: CoreOptions{Type: "xray", Version: "26.7.28", APIAddress: "127.0.0.1:19813"}}, CoreConfig: json.RawMessage(`{}`), CoreAssets: map[string]Asset{}}
			plan.Release = Release{Tag: plan.Options.NodeRelease, Commit: strings.Repeat("a", 40), CLI: map[string]Asset{}, Agent: map[string]Asset{}}
			assets := map[string]Asset{}
			for name, content := range contents {
				write(filepath.Join(root, name+".bytes"), content)
				sum := sha256.Sum256([]byte(content))
				assets[name] = Asset{URL: "https://github.com/wcyws/xui/fixture/" + name, SHA256: hex.EncodeToString(sum[:])}
			}
			for _, arch := range []string{"amd64", "arm64"} {
				plan.Release.CLI[arch], plan.Release.Agent[arch], plan.CoreAssets[arch] = assets["xnode"], assets["xnode-agent"], assets["core.zip"]
			}
			var remote sshtransport.CommandResult
			var generatedScript, isolatedScript string
			runner := downloadShellRunner(func(ctx context.Context, nodeID, command string, input []byte) (sshtransport.CommandResult, error) {
				if nodeID != plan.NodeID || command != "/bin/sh -s" {
					t.Fatalf("unexpected command boundary: %q %q", nodeID, command)
				}
				script := strings.NewReplacer(". /etc/os-release", ". "+shellSingleQuote(filepath.Join(root, "os-release")), "/run/systemd/system", root, "/var/tmp/", root+"/", "/usr/local/", root+"/abs/usr/local/", "/etc/", root+"/abs/etc/", "/var/lib/", root+"/abs/var/lib/", "/opt/", root+"/abs/opt/", "/run/", root+"/abs/run/", "/usr/lib/", root+"/abs/usr/lib/", "/lib/", root+"/abs/lib/").Replace(string(input))
				cmd := exec.CommandContext(ctx, "/bin/sh", "-s")
				cmd.Stdin = strings.NewReader(script)
				cmd.Env = append(os.Environ(), "PATH="+bin, "PROOF_ROOT="+root, "PROOF_APT_FAIL="+tc.aptFail, "PROOF_CURL_FAIL="+tc.curlFail, "PROOF_DIGEST_FAIL="+tc.digestFail, "PROOF_SHA256SUM="+sha256sum, "DEBIAN_FRONTEND=")
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Run(); err != nil {
					var exit *exec.ExitError
					if !errors.As(err, &exit) {
						return sshtransport.CommandResult{}, err
					}
				}
				remote = sshtransport.CommandResult{Stdout: stdout.Bytes(), Stderr: stderr.Bytes(), ExitCode: cmd.ProcessState.ExitCode()}
				generatedScript, isolatedScript = string(input), script
				return remote, nil // Known command exit; no SSH/network operation occurs.
			})
			var saved json.RawMessage
			result, err := NewService(nil, nil, runner, nil, nil, nil).ExecutePlan(context.Background(), "download-dependency-proof", plan, func(r Result, _ int) error {
				var err error
				saved, err = json.Marshal(r)
				return err
			})
			events, _ := os.ReadFile(filepath.Join(root, "events"))
			downloads, _ := os.ReadFile(filepath.Join(root, "downloads"))
			observation, _ := json.Marshal(map[string]any{"case": tc.name, "stdout": string(remote.Stdout), "stderr": string(remote.Stderr), "exit_code": remote.ExitCode, "generated_script": generatedScript, "isolated_script": isolatedScript, "events": string(events), "downloads": string(downloads), "saved_result": saved})
			t.Logf("DOWNLOAD_PROOF %s", observation)
			var receipt Receipt
			decoder := json.NewDecoder(bytes.NewReader(remote.Stdout))
			if err := decoder.Decode(&receipt); err != nil {
				t.Fatalf("stdout is not a safe receipt: %q: %v", remote.Stdout, err)
			}
			if err := decoder.Decode(new(any)); err != io.EOF {
				t.Fatalf("stdout contains more than one receipt: %q", remote.Stdout)
			}
			var persisted Result
			if err := json.Unmarshal(saved, &persisted); err != nil {
				t.Fatal(err)
			}
			if err == nil || remote.ExitCode != 1 || result.Outcome != "failed" || result.Phase != tc.phase || result.ErrorCode != tc.code || persisted.Outcome != "failed" || persisted.Phase != tc.phase || persisted.ErrorCode != tc.code || persisted.Receipt == nil || receipt.ErrorCode != tc.code {
				t.Fatalf("ExecutePlan misclassified shell result: %#v, saved=%s, exit=%d, err=%v", result, saved, remote.ExitCode, err)
			}
			if string(events) != tc.events || (tc.digestFail == "" && string(remote.Stderr) != tc.stderr) || (tc.digestFail != "" && !strings.Contains(string(remote.Stderr), "computed checksum did NOT match")) {
				t.Fatalf("preparation order/output mismatch: events=%q stderr=%q", events, remote.Stderr)
			}
			if tc.phase != "install" {
				if _, err := os.Stat(filepath.Join(root, "received-input.json")); !os.IsNotExist(err) {
					t.Fatal("download/digest failure reached the installation fixture")
				}
			}
			want := ""
			for _, name := range []string{"xnode", "xnode-agent", "core.zip"}[:strings.Count(tc.events, "curl:")] {
				want += "--http1.1 --fail --silent --show-error --location --proto =https --proto-redir =https " + assets[name].URL + " -o " + filepath.Join(root, "xui-bootstrap-download-dependency-proof", name) + "\n"
			}
			if string(downloads) != want {
				t.Fatalf("frozen HTTP/1.1 HTTPS asset download changed: %s", downloads)
			}
		})
	}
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
			write(filepath.Join(bin, "apt-get"), "#!/bin/sh\nprintf 'unexpected APT in digest fixture\\n' >&2\nexit 99\n")
			if err := os.MkdirAll(filepath.Join(root, "abs/etc/ssl/certs"), 0755); err != nil {
				t.Fatal(err)
			}
			write(filepath.Join(root, "abs/etc/ssl/certs/ca-certificates.crt"), "fixture CA\n")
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
