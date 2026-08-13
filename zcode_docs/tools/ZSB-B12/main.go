// Command zsb-b12 inventories Go test-suite functions declared in tracked
// *_test.go files at a frozen git source-base commit.
//
// It classifies top-level functions into the four Go testing kinds
// (Test / Benchmark / Fuzz / Example) using the same name-prefix rule that
// `go test` applies, and records each match with its file and declaration
// line. Dynamic and duplicate facts are preserved verbatim: every matching
// declaration is emitted as its own row, with no de-duplication.
//
// The tool reads source content only through git plumbing (ls-tree / cat-file)
// against a fixed commit, so its output is cwd-independent and reproducible.
// It never executes tests, fuzz, or coverage tooling.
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
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"sort"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-b12:", err)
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

	files, err := listTestFiles(*repo, commitSHA)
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

	csvPath := *out + "/test_inventory.csv"
	csvSum, rowCount, err := writeCSV(csvPath, rows)
	if err != nil {
		return err
	}

	reportPath := *out + "/run_report.json"
	if err := writeReport(reportPath, report{
		Commit:      commitSHA,
		Input:       "git ls-tree tracked *_test.go files at frozen source-base commit",
		TestFiles:   len(files),
		TotalRows:   rowCount,
		KindCounts:  countKinds(rows),
		Errors:      parseErrors,
		CSV:         "test_inventory.csv",
		CSVSHA256:   csvSum,
		Generator:   "zcode_docs/tools/ZSB-B12",
	}); err != nil {
		return err
	}

	fmt.Printf("zsb-b12: %d test files, %d rows -> %s (sha256 %s)\n", len(files), rowCount, csvPath, csvSum)
	return nil
}

// resolveCommit normalizes the requested commit to its full SHA via git, so the
// recorded artifact is independent of how the caller spelled the revision.
func resolveCommit(repo, commit string) (string, error) {
	out, err := git(repo, "rev-parse", commit)
	if err != nil {
		return "", fmt.Errorf("resolve commit: %w", err)
	}
	return strings.TrimSpace(out), nil
}

// listTestFiles returns repo-relative *_test.go paths tracked at commit, in the
// deterministic order git emits them (already sorted).
func listTestFiles(repo, commit string) ([]string, error) {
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
		if strings.HasSuffix(line, "_test.go") {
			files = append(files, line)
		}
	}
	// Defensive: ensure a total, stable order regardless of git version quirks.
	sort.Strings(files)
	return files, nil
}

type row struct {
	Kind string
	Name string
	File string
	Line int
}

func scan(repo, commit string, files []string) (rows []row, parseErrors []string, err error) {
	for _, path := range files {
		src, perr := gitBytes(repo, "cat-file", "blob", commit+":"+path)
		if perr != nil {
			return nil, nil, fmt.Errorf("cat-file %s: %w", path, perr)
		}
		fset := token.NewFileSet()
		file, perr := parser.ParseFile(fset, path, src, parser.ParseComments)
		if perr != nil {
			// Record but keep going: an unparseable file is a factual finding.
			parseErrors = append(parseErrors, fmt.Sprintf("%s: %v", path, perr))
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fn.Recv != nil {
				// `go test` only matches package-level functions, never methods.
				continue
			}
			kind, ok := classify(fn.Name.Name)
			if !ok {
				continue
			}
			rows = append(rows, row{
				Kind: kind,
				Name: fn.Name.Name,
				File: path,
				Line: fset.Position(fn.Pos()).Line,
			})
		}
	}
	// Deterministic emission order: by file, then line, then kind, then name.
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].File != rows[j].File {
			return rows[i].File < rows[j].File
		}
		if rows[i].Line != rows[j].Line {
			return rows[i].Line < rows[j].Line
		}
		if rows[i].Kind != rows[j].Kind {
			return rows[i].Kind < rows[j].Kind
		}
		return rows[i].Name < rows[j].Name
	})
	return rows, parseErrors, nil
}

// classify applies the `go test` name-prefix rule: the prefix must be followed
// by end-of-name or a non-lowercase letter. See `go help testfunc`.
func classify(name string) (string, bool) {
	if kind, ok := matchPrefix(name, "Benchmark"); ok {
		return kind, true
	}
	if kind, ok := matchPrefix(name, "Example"); ok {
		return kind, true
	}
	if kind, ok := matchPrefix(name, "Fuzz"); ok {
		return kind, true
	}
	if kind, ok := matchPrefix(name, "Test"); ok {
		return kind, true
	}
	return "", false
}

func matchPrefix(name, prefix string) (string, bool) {
	if !strings.HasPrefix(name, prefix) {
		return "", false
	}
	rest := name[len(prefix):]
	if rest == "" {
		return prefix, true
	}
	if isLowerASCII(rest[0]) {
		// e.g. "Testosterone" is not a test; "Tester" would be, but "Tester"
		// has 'e' (lowercase) so it is excluded, matching `go test` exactly.
		return "", false
	}
	return prefix, true
}

func isLowerASCII(c byte) bool { return c >= 'a' && c <= 'z' }

func writeCSV(path string, rows []row) (sum string, rowCount int, err error) {
	var buf bytes.Buffer
	// Write LF-terminated rows manually for byte-stable, platform-independent
	// output (csv.Writer defaults are stable but this makes the contract explicit).
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"kind", "name", "file", "line"}); err != nil {
		return "", 0, err
	}
	for _, r := range rows {
		if err := w.Write([]string{r.Kind, r.Name, r.File, fmt.Sprintf("%d", r.Line)}); err != nil {
			return "", 0, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return "", 0, err
	}
	// Force LF line endings regardless of platform.
	data := bytes.ReplaceAll(buf.Bytes(), []byte("\r\n"), []byte("\n"))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", 0, err
	}
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:]), len(rows), nil
}

type report struct {
	Commit     string   `json:"commit"`
	Input      string   `json:"input"`
	TestFiles  int      `json:"test_files"`
	TotalRows  int      `json:"total_rows"`
	KindCounts map[string]int `json:"kind_counts"`
	Errors     []string `json:"parse_errors"`
	CSV        string   `json:"csv"`
	CSVSHA256  string   `json:"csv_sha256"`
	Generator  string   `json:"generator"`
}

func writeReport(path string, r report) error {
	if r.Errors == nil {
		r.Errors = []string{}
	}
	// map keys sorted by json.Marshal of a map are not guaranteed; emit a
	// stable shape via manual ordering for byte-identical reruns.
	var b bytes.Buffer
	b.WriteString("{\n")
	fmt.Fprintf(&b, "  \"commit\": %q,\n", r.Commit)
	fmt.Fprintf(&b, "  \"input\": %q,\n", r.Input)
	fmt.Fprintf(&b, "  \"generator\": %q,\n", r.Generator)
	fmt.Fprintf(&b, "  \"test_files\": %d,\n", r.TestFiles)
	fmt.Fprintf(&b, "  \"total_rows\": %d,\n", r.TotalRows)
	b.WriteString("  \"kind_counts\": {")
	kinds := []string{"Test", "Benchmark", "Fuzz", "Example"}
	first := true
	for _, k := range kinds {
		if !first {
			b.WriteString(",")
		}
		first = false
		fmt.Fprintf(&b, "\n    %q: %d", k, r.KindCounts[k])
	}
	b.WriteString("\n  },\n")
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

func countKinds(rows []row) map[string]int {
	m := map[string]int{"Test": 0, "Benchmark": 0, "Fuzz": 0, "Example": 0}
	for _, r := range rows {
		m[r.Kind]++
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
