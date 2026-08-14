// Command gen builds the ZSB-B20 Go compile-only package matrix.
//
// Provenance is bound to the frozen source base: before any compilation, the
// generator verifies that -src is a clean git work tree whose HEAD is exactly
// the declared -source-base (full commit SHA). This makes it impossible to
// record source-base while scanning a different tree: a missing, dirty, or
// HEAD-mismatched source dir fails fast with a clear error, before `go` runs.
//
// It is a point-in-time environment receipt: for each package resolved by
// `go list ./...` it runs `go test -run '^$'` with caches kept in a temp dir
// outside the repo (-mod=readonly, so go.mod/go.sum are never modified) and
// records the command, exit code, go version, and stdout/stderr hashes. No
// tests actually execute (-run '^$' matches none); the goal is to capture
// whether each package compiles. Failures are recorded raw and never gate
// anything. No race/coverage/full-test runs.
//
// `go test` prints elapsed-time strings (e.g. "0.123s") to stdout, so the raw
// stdout hash is non-deterministic; exit codes, stderr (compile diagnostics)
// and a timing-normalized stdout hash are stable and are the comparison keys.
//
// Usage:
//
//	gen -src <clean git checkout at source-base> -out <artifacts dir> -source-base <sha>
package main

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type pkgResult struct {
	ImportPath       string `json:"import_path"`
	Command          string `json:"command"`
	ExitCode         int    `json:"exit_code"`
	Result           string `json:"result"` // "pass" | "fail"
	StdoutBytes      int    `json:"stdout_bytes"`
	StderrBytes      int    `json:"stderr_bytes"`
	StdoutSHA256     string `json:"stdout_sha256"`
	StderrSHA256     string `json:"stderr_sha256"`
	StdoutNormSHA256 string `json:"stdout_norm_sha256"`
	StdoutRaw        string `json:"stdout_raw,omitempty"` // kept for failures (and short passes)
	StderrRaw        string `json:"stderr_raw,omitempty"` // kept for failures
}

type matrix struct {
	Meta struct {
		Task       string `json:"task"`
		SourceBase string `json:"source_base"`
		Provenance string `json:"provenance"`
		Note       string `json:"note"`
	} `json:"meta"`
	GoVersion string `json:"go_version"`
	GoEnvGo   string `json:"go_env_go"`
	Env       struct {
		ListCommand     string `json:"list_command"`
		TestCommandTmpl string `json:"test_command_template"`
		CachePolicy     string `json:"cache_policy"`
		ModPolicy       string `json:"mod_policy"`
	} `json:"env"`
	GoModBlobSHA1 string      `json:"go_mod_blob_sha1"`
	GoSumBlobSHA1 string      `json:"go_sum_blob_sha1"`
	Packages      []pkgResult `json:"packages"`
	Summary       struct {
		Total    int `json:"total"`
		Pass     int `json:"pass"`
		Fail     int `json:"fail"`
		NoErrors int `json:"no_errors"`
	} `json:"summary"`
	Determinism string `json:"determinism_note"`
}

var timingRe = regexp.MustCompile(`[0-9]+(\.[0-9]+)?s`)

func main() {
	var src, outDir, sourceBase string
	flag.StringVar(&src, "src", "", "repository root (read-only)")
	flag.StringVar(&outDir, "out", "", "artifacts output directory")
	flag.StringVar(&sourceBase, "source-base", "", "frozen source base commit; -src must be a clean git checkout at exactly this commit")
	flag.Parse()
	if src == "" || outDir == "" {
		fmt.Fprintln(os.Stderr, "gen: -src and -out are required")
		os.Exit(2)
	}

	m, err := build(src, sourceBase)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(outDir, "matrix.json"), buf.Bytes(), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(outDir, "matrix.md"), []byte(renderMarkdown(m)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %d packages: %d pass, %d fail\n", m.Summary.Total, m.Summary.Pass, m.Summary.Fail)
}

func build(src, sourceBase string) (*matrix, error) {
	// Bind provenance to the actual input: verify -src is a clean git work tree
	// whose HEAD is exactly the declared -source-base BEFORE any compilation.
	// This prevents recording source-base while scanning a different tree.
	if err := verifyProvenance(src, sourceBase); err != nil {
		return nil, err
	}

	goTool, err := exec.LookPath("go")
	if err != nil {
		return nil, err
	}
	verOut, _ := exec.Command(goTool, "version").Output()
	envGoOut, _ := exec.Command(goTool, "env", "GOVERSION").Output()

	// Anchor go.mod/go.sum (read-only).
	var goModSHA, goSumSHA string
	if b, err := os.ReadFile(filepath.Join(src, "go.mod")); err == nil {
		goModSHA = gitBlobSHA1(b)
	}
	if b, err := os.ReadFile(filepath.Join(src, "go.sum")); err == nil {
		goSumSHA = gitBlobSHA1(b)
	}

	m := &matrix{}
	m.Meta.Task = "ZSB-B20"
	m.Meta.SourceBase = sourceBase
	m.Meta.Provenance = fmt.Sprintf("Bound to source_base: verified -src is a clean git work tree with HEAD == %s before compilation (fails fast on missing/dirty/mismatched provenance).", sourceBase)
	m.Meta.Note = "Point-in-time compile-only receipt: go test -run '^$' per package (no tests executed). Failures recorded raw; never gate Codex."
	m.GoVersion = strings.TrimSpace(string(verOut))
	m.GoEnvGo = strings.TrimSpace(string(envGoOut))
	m.GoModBlobSHA1 = goModSHA
	m.GoSumBlobSHA1 = goSumSHA
	m.Env.ListCommand = goTool + " list ./...  (cwd: <src>; GOFLAGS=-mod=readonly; caches=temp)"
	m.Env.TestCommandTmpl = goTool + " test -run '^$' <pkg>  (cwd: <src>; GOFLAGS=-mod=readonly; caches=temp)"
	m.Env.CachePolicy = "fresh temp GOCACHE and GOMODCACHE per generator invocation, outside the repo; removed afterward"
	m.Env.ModPolicy = "GOFLAGS=-mod=readonly so go.mod/go.sum are never modified"
	m.Determinism = "Exit codes and stderr (compile diagnostics) are stable across reruns. Raw stdout carries non-deterministic elapsed-time strings (e.g. 0.123s); stdout_norm_sha256 normalizes those ([0-9]+s -> Ns) and is the stable per-package comparison key."

	// One temp cache dir for this whole invocation.
	tmpRoot, err := os.MkdirTemp("", "zsb20-cache-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpRoot)
	modCache := filepath.Join(tmpRoot, "gomodcache")
	goCache := filepath.Join(tmpRoot, "gocache")

	baseEnv := append(os.Environ(),
		"GOFLAGS=-mod=readonly",
		"GOMODCACHE="+modCache,
		"GOCACHE="+goCache,
		"GO111MODULE=on",
	)

	// Resolve package list.
	listCmd := exec.Command(goTool, "list", "./...")
	listCmd.Dir = src
	listCmd.Env = baseEnv
	var listOut, listErr bytes.Buffer
	listCmd.Stdout = &listOut
	listCmd.Stderr = &listErr
	if err := listCmd.Run(); err != nil {
		return nil, fmt.Errorf("go list: %w: stderr=%s", err, listErr.String())
	}
	pkgs := splitNonEmpty(listOut.String())
	sort.Strings(pkgs)

	for _, p := range pkgs {
		tc := exec.Command(goTool, "test", "-run", "^$", p)
		tc.Dir = src
		tc.Env = baseEnv
		var stdout, stderr bytes.Buffer
		tc.Stdout = &stdout
		tc.Stderr = &stderr
		err := tc.Run()
		exit := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				exit = ee.ExitCode()
			} else {
				exit = -1
			}
		}
		res := pkgResult{
			ImportPath:   p,
			Command:      strings.Join(tc.Args, " "),
			ExitCode:     exit,
			Result:       "pass",
			StdoutBytes:  stdout.Len(),
			StderrBytes:  stderr.Len(),
			StdoutSHA256: sha256hex(stdout.Bytes()),
			StderrSHA256: sha256hex(stderr.Bytes()),
		}
		res.StdoutNormSHA256 = sha256hex([]byte(timingRe.ReplaceAllString(stdout.String(), "Ns")))
		if exit != 0 {
			res.Result = "fail"
			res.StderrRaw = stderr.String()
			res.StdoutRaw = stdout.String()
		} else {
			// keep a trimmed stdout for passes (small, but may contain timing)
			res.StdoutRaw = strings.TrimSpace(stdout.String())
		}
		m.Packages = append(m.Packages, res)
	}

	for _, p := range m.Packages {
		m.Summary.Total++
		if p.Result == "pass" {
			m.Summary.Pass++
		} else {
			m.Summary.Fail++
		}
		if p.StderrBytes == 0 {
			m.Summary.NoErrors++
		}
	}
	return m, nil
}

// verifyProvenance binds the recorded source commit to the actual compiled
// tree. It requires -src to be a clean git working tree whose HEAD is exactly
// the declared -source-base, verified BEFORE any compilation. A missing,
// dirty, or HEAD-mismatched source dir fails fast with a clear error, so the
// artifact can never claim source-base while a different tree was scanned.
func verifyProvenance(src, sourceBase string) error {
	if sourceBase == "" {
		return fmt.Errorf("provenance: -source-base is required (missing provenance)")
	}
	gitTool, err := exec.LookPath("git")
	if err != nil {
		return fmt.Errorf("provenance: git not found in PATH: %w", err)
	}
	// -src must be inside a git work tree.
	if err := exec.Command(gitTool, "-C", src, "rev-parse", "--is-inside-work-tree").Run(); err != nil {
		return fmt.Errorf("provenance: %s is not a git work tree: %w", src, err)
	}
	// Resolve the declared source-base to a full commit SHA; fails if the
	// object is absent (missing provenance).
	declaredOut, err := exec.Command(gitTool, "-C", src, "rev-parse", "--verify", "--quiet", sourceBase+"^{commit}").Output()
	if err != nil || strings.TrimSpace(string(declaredOut)) == "" {
		return fmt.Errorf("provenance: source-base %q does not resolve to a commit in %s (missing provenance)", sourceBase, src)
	}
	declared := strings.TrimSpace(string(declaredOut))
	// HEAD of the working tree must equal the declared commit.
	headOut, err := exec.Command(gitTool, "-C", src, "rev-parse", "HEAD").Output()
	if err != nil {
		return fmt.Errorf("provenance: cannot read HEAD of %s: %w", src, err)
	}
	head := strings.TrimSpace(string(headOut))
	if head != declared {
		return fmt.Errorf("provenance: HEAD %s != source-base %s (resolved %s): working tree is not the frozen commit", head, sourceBase, declared)
	}
	// Working tree must be clean so the compiled files == HEAD == source-base.
	var st bytes.Buffer
	dirty := exec.Command(gitTool, "-C", src, "status", "--porcelain")
	dirty.Stdout = &st
	if err := dirty.Run(); err != nil {
		return fmt.Errorf("provenance: cannot check status of %s: %w", src, err)
	}
	if strings.TrimSpace(st.String()) != "" {
		return fmt.Errorf("provenance: working tree %s is dirty; require a clean checkout at %s", src, sourceBase)
	}
	return nil
}

func splitNonEmpty(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func sha256hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func gitBlobSHA1(content []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(content))
	h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}

func renderMarkdown(m *matrix) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ZSB-B20 — Go compile-only package matrix\n\n")
	fmt.Fprintf(&b, "- **Task:** `ZSB-B20` (Issue #357)\n")
	fmt.Fprintf(&b, "- **Read-only source base:** `%s`\n", m.Meta.SourceBase)
	fmt.Fprintf(&b, "- **Provenance:** %s\n", m.Meta.Provenance)
	fmt.Fprintf(&b, "- **Point-in-time receipt.** Per package: `go test -run '^$'` (no tests executed).\n\n")

	fmt.Fprintf(&b, "## Environment\n\n")
	fmt.Fprintf(&b, "- `%s`\n", m.GoVersion)
	fmt.Fprintf(&b, "- `%s`\n", m.GoEnvGo)
	fmt.Fprintf(&b, "- go.mod blob sha1: `%s`\n", m.GoModBlobSHA1)
	fmt.Fprintf(&b, "- go.sum blob sha1: `%s`\n", m.GoSumBlobSHA1)
	fmt.Fprintf(&b, "- list command: `%s`\n", m.Env.ListCommand)
	fmt.Fprintf(&b, "- test template: `%s`\n", m.Env.TestCommandTmpl)
	fmt.Fprintf(&b, "- cache policy: %s\n", m.Env.CachePolicy)
	fmt.Fprintf(&b, "- mod policy: %s\n\n", m.Env.ModPolicy)

	fmt.Fprintf(&b, "## Summary\n\n")
	fmt.Fprintf(&b, "- total packages: %d\n", m.Summary.Total)
	fmt.Fprintf(&b, "- pass (exit 0): %d\n", m.Summary.Pass)
	fmt.Fprintf(&b, "- fail (exit != 0): %d\n", m.Summary.Fail)
	fmt.Fprintf(&b, "- packages with empty stderr: %d\n\n", m.Summary.NoErrors)

	fmt.Fprintf(&b, "## Per-package matrix\n\n")
	fmt.Fprintf(&b, "| import path | exit | result | stderr sha-256 | stdout norm sha-256 | stdout bytes |\n|---|---|---|---|---|---|\n")
	for _, p := range m.Packages {
		fmt.Fprintf(&b, "| `%s` | %d | %s | `%s` | `%s` | %d |\n",
			p.ImportPath, p.ExitCode, p.Result, short(p.StderrSHA256), short(p.StdoutNormSHA256), p.StdoutBytes)
	}
	b.WriteString("\n")

	// Failures raw
	fails := 0
	for _, p := range m.Packages {
		if p.Result == "fail" {
			fails++
		}
	}
	if fails > 0 {
		fmt.Fprintf(&b, "## Failures (raw)\n\n")
		for _, p := range m.Packages {
			if p.Result != "fail" {
				continue
			}
			fmt.Fprintf(&b, "### `%s` (exit %d)\n\n", p.ImportPath, p.ExitCode)
			fmt.Fprintf(&b, "**command:** `%s`\n\n", p.Command)
			if p.StderrRaw != "" {
				b.WriteString("**stderr:**\n\n```\n" + p.StderrRaw + "\n```\n\n")
			}
			if p.StdoutRaw != "" {
				b.WriteString("**stdout:**\n\n```\n" + p.StdoutRaw + "\n```\n\n")
			}
		}
	} else {
		b.WriteString("## Failures\n\nNone — all packages compiled (exit 0).\n\n")
	}

	fmt.Fprintf(&b, "## Determinism\n\n%s\n", m.Determinism)
	b.WriteString("\nStable comparison keys per package: exit code, `stderr_sha256`, `stdout_norm_sha256`. Raw `stdout_sha256` varies with timing and is recorded for information only.\n")

	return b.String()
}

func short(s string) string {
	if len(s) > 12 {
		return s[:12] + "…"
	}
	return s
}
