// Command zsb-b14 inventories Go compiler/build directives (`//go:<name>` line
// comments such as go:generate, go:embed, go:linkname, go:build, go:inline, …)
// across tracked Go files at a frozen git source-base commit.
//
// For every directive occurrence it records the directive name, the file, the
// 1-based line, and the raw argument text following the directive on that line.
// Directives are located by parsing comments with go/parser; they are never
// executed and their arguments are never interpreted.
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
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

// directiveRe matches a line comment of the form "//go:<name>". The "//" must
// be immediately followed by "go:" with no intervening space, exactly as the
// Go toolchain requires; "// go:embed" is an ordinary comment, not a directive.
// <name> must begin with a letter (matching compiler-recognized directives).
var directiveRe = regexp.MustCompile(`^//go:([A-Za-z][A-Za-z0-9_]*)`)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-b14:", err)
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

	csvPath := *out + "/directives.csv"
	csvSum, err := writeCSV(csvPath, rows)
	if err != nil {
		return err
	}

	reportPath := *out + "/run_report.json"
	if err := writeReport(reportPath, report{
		Commit:      commitSHA,
		Input:       "git ls-tree tracked *.go files at frozen source-base commit",
		GoFiles:     len(files),
		TotalRows:   len(rows),
		Directives:  countDirectives(rows),
		Errors:      parseErrors,
		CSV:         "directives.csv",
		CSVSHA256:   csvSum,
		Generator:   "zcode_docs/tools/ZSB-B14",
	}); err != nil {
		return err
	}

	fmt.Printf("zsb-b14: %d go files, %d directives -> %s (sha256 %s)\n",
		len(files), len(rows), csvPath, csvSum)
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
	Directive string
	File      string
	Line      int
	Args      string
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
			parseErrors = append(parseErrors, fmt.Sprintf("%s: %v", path, perr))
			continue
		}
		for _, cg := range file.Comments {
			for _, c := range cg.List {
				if !strings.HasPrefix(c.Text, "//") {
					continue // block /* */ comments are not directives
				}
				m := directiveRe.FindStringSubmatch(c.Text)
				if m == nil {
					continue
				}
				name := m[1]
				args := strings.TrimSpace(c.Text[len("//go:")+len(name):])
				rows = append(rows, row{
					Directive: "go:" + name,
					File:      path,
					Line:      fset.Position(c.Pos()).Line,
					Args:      args,
				})
			}
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].File != rows[j].File {
			return rows[i].File < rows[j].File
		}
		if rows[i].Line != rows[j].Line {
			return rows[i].Line < rows[j].Line
		}
		return rows[i].Directive < rows[j].Directive
	})
	return rows, parseErrors, nil
}

func writeCSV(path string, rows []row) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"directive", "file", "line", "arguments"}); err != nil {
		return "", err
	}
	for _, r := range rows {
		if err := w.Write([]string{r.Directive, r.File, fmt.Sprintf("%d", r.Line), r.Args}); err != nil {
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
	Commit     string         `json:"commit"`
	Input      string         `json:"input"`
	Generator  string         `json:"generator"`
	GoFiles    int            `json:"go_files"`
	TotalRows  int            `json:"total_directives"`
	Directives map[string]int `json:"directive_counts"`
	Errors     []string       `json:"parse_errors"`
	CSV        string         `json:"csv"`
	CSVSHA256  string         `json:"csv_sha256"`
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
	fmt.Fprintf(&b, "  \"total_directives\": %d,\n", r.TotalRows)
	b.WriteString("  \"directive_counts\": {")
	keys := make([]string, 0, len(r.Directives))
	for k := range r.Directives {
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
			fmt.Fprintf(&b, "    %q: %d", k, r.Directives[k])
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

func countDirectives(rows []row) map[string]int {
	m := map[string]int{}
	for _, r := range rows {
		m[r.Directive]++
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
