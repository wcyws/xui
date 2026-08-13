// Command zsb-b13 inventories `//go:build` constraints on tracked Go files at
// a frozen git source-base commit.
//
// For every tracked *.go file it records the raw build-constraint expression
// that `go build` would apply (extracted with the same algorithm as
// go/build.parseFileHeader + go/build/constraint.IsGoBuild), or an empty value
// when the file is unconstrained. Both constrained and unconstrained files are
// listed. No compatibility/GOOS/GOARCH decision is made — constraints are
// reported verbatim, never evaluated.
//
// The tool reads source content only through git plumbing (ls-tree / cat-file)
// against a fixed commit, so its output is cwd-independent and reproducible.
//
// Usage:
//
//	go run . -repo <git-dir> -commit <sha> -out <dir>
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"flag"
	"fmt"
	"go/build/constraint"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-b13:", err)
		os.Exit(1)
	}
}

func run() error {
	repo := flag.String("repo", ".", "git repository (working tree or .git) containing the commit object")
	commit := flag.String("commit", "", "frozen source-base commit SHA (required)")
	out := flag.String("out", "", "output directory for artifacts (required)")
	flag.Parse()

	if strings.TrimSpace(*commit) == "" {
		return fmt.Errorf("-commit is required")
	}
	if strings.TrimSpace(*out) == "" {
		return fmt.Errorf("-out is required")
	}

	commitSHA, err := resolveCommit(*repo, *commit)
	if err != nil {
		return err
	}

	files, err := listGoFiles(*repo, commitSHA)
	if err != nil {
		return err
	}

	rows, parseErrors, err := scan(*repo, commitSHA, files)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fmt.Errorf("create out dir: %w", err)
	}

	csvPath := *out + "/build_constraints.csv"
	csvSum, err := writeCSV(csvPath, rows)
	if err != nil {
		return err
	}

	reportPath := *out + "/run_report.json"
	if err := writeReport(reportPath, report{
		Commit:      commitSHA,
		Input:       "git ls-tree tracked *.go files at frozen source-base commit",
		GoFiles:     len(files),
		Constrained: countConstrained(rows),
		Constraints: distinctConstraints(rows),
		Errors:      parseErrors,
		CSV:         "build_constraints.csv",
		CSVSHA256:   csvSum,
		Generator:   "zcode_docs/tools/ZSB-B13",
	}); err != nil {
		return err
	}

	fmt.Printf("zsb-b13: %d go files, %d constrained -> %s (sha256 %s)\n",
		len(files), countConstrained(rows), csvPath, csvSum)
	return nil
}

func resolveCommit(repo, commit string) (string, error) {
	out, err := git(repo, "rev-parse", commit)
	if err != nil {
		return "", fmt.Errorf("resolve commit: %w", err)
	}
	return strings.TrimSpace(out), nil
}

func listGoFiles(repo, commit string) ([]string, error) {
	out, err := git(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, fmt.Errorf("ls-tree: %w", err)
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasSuffix(line, ".go") {
			files = append(files, line)
		}
	}
	sort.Strings(files)
	return files, nil
}

type row struct {
	File       string
	Constraint string
}

func scan(repo, commit string, files []string) (rows []row, parseErrors []string, err error) {
	for _, path := range files {
		src, perr := gitBytes(repo, "cat-file", "blob", commit+":"+path)
		if perr != nil {
			return nil, nil, fmt.Errorf("cat-file %s: %w", path, perr)
		}
		constr, extractErr := extractBuildConstraint(src)
		if extractErr != nil {
			parseErrors = append(parseErrors, fmt.Sprintf("%s: %v", path, extractErr))
		}
		rows = append(rows, row{File: path, Constraint: constr})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].File < rows[j].File })
	return rows, parseErrors, nil
}

// extractBuildConstraint mirrors go/build.parseFileHeader: it scans the file's
// leading run of "//" line-comments and blank lines, ending at the first
// non-blank, non-// line (typically the package clause). The first //go:build
// line found in that run is the constraint go/build applies (identified with
// go/build/constraint.IsGoBuild). Multiple //go:build lines are an error, as in
// go/build. Returns "" for unconstrained files.
func extractBuildConstraint(src []byte) (string, error) {
	var goBuild string
	seen := false
	for _, raw := range bytes.Split(src, []byte("\n")) {
		line := bytes.TrimSpace(raw)
		if len(line) == 0 {
			continue // blank line: still inside the leading run
		}
		if !bytes.HasPrefix(line, []byte("//")) {
			break // package clause or other non-comment line ends the run
		}
		if constraint.IsGoBuild(string(line)) {
			if seen {
				return "", fmt.Errorf("multiple //go:build comments")
			}
			goBuild = string(line)
			seen = true
		}
	}
	if !seen {
		return "", nil
	}
	expr := strings.TrimSpace(strings.TrimPrefix(goBuild, "//go:build"))
	return expr, nil
}

func writeCSV(path string, rows []row) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"file", "constraint"}); err != nil {
		return "", err
	}
	for _, r := range rows {
		if err := w.Write([]string{r.File, r.Constraint}); err != nil {
			return "", err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	data := bytes.ReplaceAll(buf.Bytes(), []byte("\r\n"), []byte("\n"))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:]), nil
}

type report struct {
	Commit      string         `json:"commit"`
	Input       string         `json:"input"`
	Generator   string         `json:"generator"`
	GoFiles     int            `json:"go_files"`
	Constrained int            `json:"constrained_files"`
	Constraints map[string]int `json:"distinct_constraints"`
	Errors      []string       `json:"parse_errors"`
	CSV         string         `json:"csv"`
	CSVSHA256   string         `json:"csv_sha256"`
}

func writeReport(path string, r report) error {
	if r.Errors == nil {
		r.Errors = []string{}
	}
	var b bytes.Buffer
	b.WriteString("{\n")
	fmt.Fprintf(&b, "  \"commit\": %q,\n", r.Commit)
	fmt.Fprintf(&b, "  \"input\": %q,\n", r.Input)
	fmt.Fprintf(&b, "  \"generator\": %q,\n", r.Generator)
	fmt.Fprintf(&b, "  \"go_files\": %d,\n", r.GoFiles)
	fmt.Fprintf(&b, "  \"constrained_files\": %d,\n", r.Constrained)
	b.WriteString("  \"distinct_constraints\": {")
	keys := make([]string, 0, len(r.Constraints))
	for k := range r.Constraints {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		b.WriteString("},\n")
	} else {
		for i, k := range keys {
			if i == 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "    %q: %d", k, r.Constraints[k])
			if i < len(keys)-1 {
				b.WriteString(",\n")
			} else {
				b.WriteString("\n  },\n")
			}
		}
	}
	if len(r.Errors) == 0 {
		b.WriteString("  \"parse_errors\": [],\n")
	} else {
		b.WriteString("  \"parse_errors\": [\n")
		for i, e := range r.Errors {
			if i > 0 {
				b.WriteString(",\n")
			}
			fmt.Fprintf(&b, "    %q", e)
		}
		b.WriteString("\n  ],\n")
	}
	fmt.Fprintf(&b, "  \"csv\": %q,\n", r.CSV)
	fmt.Fprintf(&b, "  \"csv_sha256\": %q\n", r.CSVSHA256)
	b.WriteString("}\n")
	return os.WriteFile(path, b.Bytes(), 0o644)
}

func countConstrained(rows []row) int {
	n := 0
	for _, r := range rows {
		if r.Constraint != "" {
			n++
		}
	}
	return n
}

func distinctConstraints(rows []row) map[string]int {
	m := map[string]int{}
	for _, r := range rows {
		if r.Constraint != "" {
			m[r.Constraint]++
		}
	}
	return m
}

func git(repo string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func gitBytes(repo string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}
