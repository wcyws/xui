// Command zsb-b16-gen builds the Go log-call inventory (ZSB-B16) by static AST
// analysis only. It records logging call sites and statically visible field
// keys. Dynamic values are marked dynamic; no code is executed and no secrets
// are collected.
//
// Determinism: input .go files are walked in sorted order; output slices are
// sorted before marshalling; no timestamps or absolute paths are written.
//
// Provenance: -source must be a clean git checkout whose HEAD exactly equals
// -source-commit; the tool verifies this before scanning and fails hard on any
// mismatch, so the recorded source_base_commit is always the tree that was
// scanned.
//
// Usage:
//
//	zsb-b16-gen -source <source-root> -out <artifact.json> -source-commit <sha>
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type lit struct {
	Kind  string `json:"kind"`
	Value string `json:"value,omitempty"`
}

type logCall struct {
	File       string `json:"file"`
	Line       int    `json:"line"`
	Package    string `json:"package"`
	TestFile   bool   `json:"test_file"`
	Callee     string `json:"callee"`
	SelName    string `json:"sel_name"`
	ImportPath string `json:"import_path"`
	Category   string `json:"category"`
	Message    *lit   `json:"message,omitempty"`
	FieldKeys  []lit  `json:"field_keys,omitempty"`
	ArgCount   int    `json:"arg_count"`
}

type summary struct {
	TotalCalls            int            `json:"total_calls"`
	ByCategory            map[string]int `json:"by_category"`
	ByCallee              map[string]int `json:"by_callee"`
	EventCalls            int            `json:"event_calls"`
	FieldKeyLiteralCount  int            `json:"field_key_literal_count"`
	FieldKeyDynamicCount  int            `json:"field_key_dynamic_count"`
}

type artifact struct {
	Meta struct {
		TaskID           string `json:"task_id"`
		Generator        string `json:"generator"`
		SourceBaseCommit string `json:"source_base_commit"`
		ModulePath       string `json:"module_path"`
		GoDirective      string `json:"go_directive"`
		Input            struct {
			GoFileCount int      `json:"go_file_count"`
			GoFilesSHA  string   `json:"go_files_sha256"`
			Exclusions  []string `json:"exclusions"`
			ScopeRule   string   `json:"scope_rule"`
		} `json:"input"`
		DetectionRules struct {
			LogPkgRule       string `json:"log_pkg_rule"`
			VerbCategories   string `json:"verb_categories"`
			KeyRule          string `json:"key_rule"`
		} `json:"detection_rules"`
		Note string `json:"note"`
	} `json:"meta"`
	LogCalls []logCall `json:"log_calls"`
	Summary  summary   `json:"summary"`
}

// Verb categories (applied to the SelectorExpr.Sel.Name of a call whose
// package resolves to log/slog or log).
var eventVerbs = map[string]bool{
	"Info": true, "InfoContext": true,
	"Debug": true, "DebugContext": true,
	"Warn": true, "WarnContext": true,
	"Error": true, "ErrorContext": true,
	"Fatal": true, "FatalContext": true, "Fatalf": true, "Fatalln": true,
	"Panic": true, "PanicContext": true, "Panicf": true, "Panicln": true,
	"Log": true, "LogContext": true,
	"Output": true,
	// stdlib log package events:
	"Print": true, "Printf": true, "Println": true,
}

var attrVerbs = map[string]bool{
	"String": true, "Int": true, "Int64": true, "Uint64": true,
	"Float64": true, "Bool": true, "Duration": true, "Time": true,
	"Any": true, "Group": true,
}

var loggerVerbs = map[string]bool{
	"New": true, "Default": true, "With": true, "WithGroup": true,
	"WithAttrs": true, "NewTextHandler": true, "NewJSONHandler": true,
}

var configVerbs = map[string]bool{
	"SetDefault": true,
}

func main() {
	var sourceRoot, outPath, sourceCommit string
	flag.StringVar(&sourceRoot, "source", "", "source root (frozen checkout)")
	flag.StringVar(&outPath, "out", "", "output artifact json path")
	flag.StringVar(&sourceCommit, "source-commit", "", "frozen source base commit sha")
	flag.Parse()
	if sourceRoot == "" || outPath == "" {
		fmt.Fprintln(os.Stderr, "usage: zsb-b16-gen -source <root> -out <json> -source-commit <sha>")
		os.Exit(2)
	}

	// Bind provenance to the actual input: the declared -source-commit MUST
	// describe the exact tree being scanned. Require -source to be a clean git
	// checkout whose HEAD equals the declared commit, so the on-disk tree can
	// never differ from the recorded source_base_commit. Fail hard on any
	// missing or mismatched provenance before scanning.
	verifyProvenance(sourceRoot, sourceCommit)

	modulePath, goDirective := readGoMod(filepath.Join(sourceRoot, "go.mod"))

	var goFiles []string
	_ = filepath.Walk(sourceRoot, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, rerr := filepath.Rel(sourceRoot, p)
		if rerr != nil {
			return nil
		}
		goFiles = append(goFiles, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(goFiles)

	h := sha256.New()
	for _, rel := range goFiles {
		b, err := os.ReadFile(filepath.Join(sourceRoot, rel))
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", rel, err)
			os.Exit(1)
		}
		sh := sha256.Sum256(b)
		h.Write([]byte(rel + "\n" + hex.EncodeToString(sh[:]) + "\n"))
	}
	goFilesSHA := hex.EncodeToString(h.Sum(nil))

	fset := token.NewFileSet()
	art := artifact{}
	art.Meta.TaskID = "ZSB-B16"
	art.Meta.Generator = "zsb-b16-gen (static Go log-call inventory)"
	art.Meta.SourceBaseCommit = sourceCommit
	art.Meta.ModulePath = modulePath
	art.Meta.GoDirective = goDirective
	art.Meta.Input.GoFileCount = len(goFiles)
	art.Meta.Input.GoFilesSHA = goFilesSHA
	art.Meta.Input.Exclusions = []string{"none (no vendor/ at frozen base; reference_projects has no .go files)"}
	art.Meta.Input.ScopeRule = "all *.go under module root at frozen source base"
	art.Meta.DetectionRules.LogPkgRule = "CallExpr with SelectorExpr Fun where the package identifier resolves (via file imports) to import path \"log/slog\" or \"log\""
	art.Meta.DetectionRules.VerbCategories = "event=Info/Debug/Warn/Error/Fatal/Panic/Log[+Context]/Output and stdlib log Print*/Fatal*/Panic*; attr=String/Int/Int64/Uint64/Float64/Bool/Duration/Time/Any/Group; logger=New/Default/With/WithGroup/WithAttrs/NewTextHandler/NewJSONHandler; config=SetDefault"
	art.Meta.DetectionRules.KeyRule = "field key = first literal-string arg of an attr call; for event/With calls, alternating key/value args after the message (key positions only). Non-literal keys are marked dynamic."
	art.Meta.Note = "Static AST facts only; no code execution, no secrets. Dynamic values marked dynamic. Paths are repo-relative. Method/receiver-style loggers are not present in this source."

	for _, rel := range goFiles {
		path := filepath.Join(sourceRoot, rel)
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", rel, err)
			os.Exit(1)
		}
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", rel, err)
			continue
		}
		pkgName := f.Name.Name
		imports := buildImportMap(f)
		isTest := strings.HasSuffix(rel, "_test.go")

		ast.Inspect(f, func(n ast.Node) bool {
			ce, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ce.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkgIdent, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			imp := imports[pkgIdent.Name]
			if imp != "log/slog" && imp != "log" {
				return true
			}
			selName := sel.Sel.Name
			category := categorize(selName)
			if category == "" {
				// Not a recognized logging verb (e.g., a type/constant ref used
				// in a call we don't model). Still record as "other" for
				// completeness since it is a slog/log package call site.
				category = "other"
			}
			rec := logCall{
				File: rel, Line: fset.Position(ce.Pos()).Line,
				Package: pkgName, TestFile: isTest,
				Callee: pkgIdent.Name + "." + selName, SelName: selName,
				ImportPath: imp, Category: category, ArgCount: len(ce.Args),
			}

			switch category {
			case "event":
				// Determine message position: *Context variants take ctx then msg.
				msgIdx := 0
				if strings.HasSuffix(selName, "Context") {
					msgIdx = 1
				}
				if msgIdx < len(ce.Args) {
					m := litInfo(ce.Args[msgIdx])
					rec.Message = &m
				}
				// Field keys: args after the message, alternating key/value.
				start := msgIdx + 1
				for i := start; i < len(ce.Args); i += 2 {
					rec.FieldKeys = append(rec.FieldKeys, litInfo(ce.Args[i]))
					// If the value at i+1 is an attr constructor call, its key
					// is also recorded as a separate call site by Inspect.
				}
			case "attr":
				// First arg is the key.
				if len(ce.Args) > 0 {
					rec.FieldKeys = append(rec.FieldKeys, litInfo(ce.Args[0]))
				}
			case "logger":
				// slog.With("k", v, ...) carries key/value pairs.
				if selName == "With" {
					for i := 0; i+1 < len(ce.Args); i += 2 {
						rec.FieldKeys = append(rec.FieldKeys, litInfo(ce.Args[i]))
					}
				}
			}
			art.LogCalls = append(art.LogCalls, rec)
			return true
		})
	}

	// Summary.
	art.Summary.TotalCalls = len(art.LogCalls)
	art.Summary.ByCategory = map[string]int{}
	art.Summary.ByCallee = map[string]int{}
	for _, c := range art.LogCalls {
		art.Summary.ByCategory[c.Category]++
		art.Summary.ByCallee[c.Callee]++
		if c.Category == "event" {
			art.Summary.EventCalls++
		}
		for _, k := range c.FieldKeys {
			if k.Kind == "literal" {
				art.Summary.FieldKeyLiteralCount++
			} else {
				art.Summary.FieldKeyDynamicCount++
			}
		}
	}

	sort.SliceStable(art.LogCalls, func(i, j int) bool {
		a, b := art.LogCalls[i], art.LogCalls[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})

	buf, err := json.MarshalIndent(art, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
		os.Exit(1)
	}
	buf = append(buf, '\n')
	if err := os.WriteFile(outPath, buf, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", outPath, err)
		os.Exit(1)
	}
	fmt.Printf("ZSB-B16 files=%d log_calls=%d events=%d attr=%d logger=%d config=%d field_keys(literal=%d dynamic=%d) input_sha256=%s\n",
		len(goFiles), art.Summary.TotalCalls, art.Summary.ByCategory["event"],
		art.Summary.ByCategory["attr"], art.Summary.ByCategory["logger"],
		art.Summary.ByCategory["config"],
		art.Summary.FieldKeyLiteralCount, art.Summary.FieldKeyDynamicCount, goFilesSHA)
}

func categorize(sel string) string {
	if eventVerbs[sel] {
		return "event"
	}
	if attrVerbs[sel] {
		return "attr"
	}
	if loggerVerbs[sel] {
		return "logger"
	}
	if configVerbs[sel] {
		return "config"
	}
	return ""
}

func buildImportMap(f *ast.File) map[string]string {
	m := map[string]string{}
	for _, im := range f.Imports {
		path := strings.Trim(im.Path.Value, "\"")
		name := ""
		if im.Name != nil {
			name = im.Name.Name
		} else {
			name = pathBase(path)
		}
		if name == "." || name == "_" {
			continue
		}
		m[name] = path
	}
	return m
}

func pathBase(p string) string {
	if idx := strings.LastIndex(p, "/"); idx >= 0 {
		return p[idx+1:]
	}
	return p
}

func litInfo(e ast.Expr) lit {
	switch v := e.(type) {
	case *ast.BasicLit:
		return lit{Kind: "literal", Value: v.Value}
	case *ast.Ident:
		return lit{Kind: "ident", Value: v.Name}
	case *ast.BinaryExpr, *ast.CallExpr:
		// A key computed from a value (e.g., string concatenation or a
		// function call) is dynamic.
		return lit{Kind: "dynamic", Value: renderLite(e)}
	default:
		return lit{Kind: "dynamic"}
	}
}

// renderLite renders an expression for the dynamic value hint, capped.
func renderLite(e ast.Expr) string {
	fset := token.NewFileSet()
	var b strings.Builder
	_ = printer.Fprint(&b, fset, e)
	s := b.String()
	if len(s) > 80 {
		s = s[:80] + "..."
	}
	return s
}

func readGoMod(path string) (modulePath, goDirective string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "module ") {
			modulePath = strings.TrimSpace(strings.TrimPrefix(t, "module "))
		}
		if strings.HasPrefix(t, "go ") {
			goDirective = strings.TrimSpace(strings.TrimPrefix(t, "go "))
		}
	}
	return modulePath, goDirective
}

// fail prints a message to stderr and exits non-zero. Used for provenance and
// other hard failures.
func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

// gitOutput runs git -C dir with the given args and returns trimmed stdout.
func gitOutput(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// verifyProvenance binds the declared source commit to the tree on disk. The
// source root must be a git repository, its HEAD must equal the declared
// commit, and its working tree must be clean. This guarantees the files about
// to be scanned are exactly the declared commit's tree (the recorded
// source_base_commit can never be independent of the scanned input).
func verifyProvenance(sourceRoot, declaredCommit string) {
	if declaredCommit == "" {
		fail("provenance: -source-commit is required and must exactly match the scanned tree")
	}
	head, err := gitOutput(sourceRoot, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		fail("provenance: %s is not a git repository with a HEAD commit: %v", sourceRoot, err)
	}
	head = strings.TrimSpace(head)
	if head != declaredCommit {
		fail("provenance: source HEAD %s does not match declared -source-commit %s", head, declaredCommit)
	}
	// A clean working tree (no staged, unstaged, or untracked changes) means the
	// on-disk files equal the committed tree == declared commit.
	status, err := gitOutput(sourceRoot, "status", "--porcelain")
	if err != nil {
		fail("provenance: git status failed: %v", err)
	}
	if strings.TrimSpace(status) != "" {
		fail("provenance: source working tree is not clean; refusing to scan a tree that differs from %s", declaredCommit)
	}
}
