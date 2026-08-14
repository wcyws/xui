// Command astscan is ZSB-E10's INDEPENDENT import-aware AST-only cross-check
// for the codec type-flow index. It deliberately uses ONLY go/parser + go/ast
// (no go/types, no object identity) so that its counts are produced by a
// different method than the generator and can be reconciled against them:
//
//   - package-selector calls: every `json.Sym(...)` call in a production file
//     that imports "encoding/json" (local import name resolved import-aware);
//   - package-selector references: non-call uses of `json.Sym`;
//   - method-call candidates: every `.Encode(...)`, `.Decode(...)`,
//     `.UseNumber(...)`, `.Token(...)`, `.Buffered(...)`, `.More(...)` method
//     call in a file importing encoding/json, with receiver text — the
//     generator must resolve exactly the encoding/json subset of these by
//     object identity.
//
// It applies the same provenance gate as the generator (HEAD == -source-commit,
// clean tree) before scanning and writes NO artifact on mismatch. Output is
// canonical JSON (two-space indent, sorted keys, trailing newline).
//
// Usage:
//
//	go run ./astscan -source <frozen-checkout> -source-commit <sha> -out <scan.json>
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
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

// methodCandidates are method names on *json.Encoder / *json.Decoder whose
// call sites the generator must have classified (json or not) by object
// identity.
var methodCandidates = map[string]bool{
	"Encode": true, "Decode": true, "UseNumber": true, "Token": true,
	"Buffered": true, "More": true,
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e10-astscan:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to scan (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	out := flag.String("out", "", "output JSON scan path (required)")
	flag.Parse()

	if strings.TrimSpace(*source) == "" {
		return fmt.Errorf("-source is required")
	}
	if strings.TrimSpace(*sourceCommit) == "" {
		return fmt.Errorf("-source-commit is required (mandatory)")
	}
	if strings.TrimSpace(*out) == "" {
		return fmt.Errorf("-out is required")
	}

	// --- Provenance gate: BEFORE any scanning; writes NO artifact on failure.
	if err := provenanceGate(*source, *sourceCommit); err != nil {
		return fmt.Errorf("provenance gate: %w", err)
	}

	absSource, err := filepath.Abs(*source)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}

	prodFiles, generatedCount, err := productionFiles(*source, *sourceCommit)
	if err != nil {
		return err
	}

	fset := token.NewFileSet()
	var selCalls []selectorRef
	var selRefs []selectorRef
	var methods []methodCall
	importerFiles := []string{}

	for _, rel := range prodFiles {
		name := jsonImportName(filepath.Join(absSource, filepath.FromSlash(rel)))
		if name == "" {
			continue
		}
		importerFiles = append(importerFiles, rel)
		f, err := parser.ParseFile(fset, filepath.Join(absSource, filepath.FromSlash(rel)), nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", rel, err)
		}
		calls, refs, meths := scanFile(f, fset, rel, name)
		selCalls = append(selCalls, calls...)
		selRefs = append(selRefs, refs...)
		methods = append(methods, meths...)
	}

	sortSelector(selCalls)
	sortSelector(selRefs)
	sort.SliceStable(methods, func(i, j int) bool {
		if methods[i].File != methods[j].File {
			return methods[i].File < methods[j].File
		}
		if methods[i].Line != methods[j].Line {
			return methods[i].Line < methods[j].Line
		}
		if methods[i].Column != methods[j].Column {
			return methods[i].Column < methods[j].Column
		}
		return methods[i].Method < methods[j].Method
	})

	packageCallCounts := map[string]int{}
	for _, c := range selCalls {
		packageCallCounts[c.Symbol]++
	}
	packageRefCounts := map[string]int{}
	for _, r := range selRefs {
		packageRefCounts[r.Symbol]++
	}
	methodCounts := map[string]int{}
	for _, m := range methods {
		methodCounts[m.Method]++
	}

	artifact := scanBlock{
		Meta: scanMeta{
			TaskID:            "ZSB-E10",
			Tool:              "zcode_docs/tools/ZSB-E10/astscan",
			Method:            "import-aware AST-only scan (go/parser + go/ast, NO go/types) — independent cross-check of the object-identity generator",
			SourceBaseCommit:  *sourceCommit,
			ProdGoFileCount:   len(prodFiles),
			ImporterFileCount: len(importerFiles),
			ImporterFiles:     importerFiles,
			GeneratedExcluded: generatedCount,
			ImportResolution:  "per-file local name of the \"encoding/json\" import (default json); files without that import are skipped entirely",
		},
		PackageSelectorCalls:      selCalls,
		PackageSelectorReferences: selRefs,
		MethodCallCandidates:      methods,
		PackageSelectorCallCounts: packageCallCounts,
		PackageSelectorRefCounts:  packageRefCounts,
		MethodCallCandidateCounts: methodCounts,
	}
	if err := writeCanonicalJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	sum, err := sha256File(*out)
	if err != nil {
		return err
	}
	fmt.Printf("zsb-e10-astscan: %d importer files, %d package-selector calls, %d method candidates -> %s (sha256 %s)\n",
		len(importerFiles), len(selCalls), len(methods), *out, sum)
	return nil
}

type selectorRef struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Symbol string `json:"symbol"`
}

type methodCall struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Method   string `json:"method"`
	Receiver string `json:"receiver"`
}

type scanMeta struct {
	TaskID            string   `json:"task_id"`
	Tool              string   `json:"tool"`
	Method            string   `json:"method"`
	SourceBaseCommit  string   `json:"source_base_commit"`
	ProdGoFileCount   int      `json:"prod_go_file_count"`
	ImporterFileCount int      `json:"importer_file_count"`
	ImporterFiles     []string `json:"importer_files"`
	GeneratedExcluded int      `json:"generated_excluded"`
	ImportResolution  string   `json:"import_resolution"`
}

type scanBlock struct {
	Meta                      scanMeta       `json:"meta"`
	PackageSelectorCalls      []selectorRef  `json:"package_selector_calls"`
	PackageSelectorReferences []selectorRef  `json:"package_selector_references"`
	MethodCallCandidates      []methodCall   `json:"method_call_candidates"`
	PackageSelectorCallCounts map[string]int `json:"package_selector_call_counts"`
	PackageSelectorRefCounts  map[string]int `json:"package_selector_ref_counts"`
	MethodCallCandidateCounts map[string]int `json:"method_call_candidate_counts"`
}

// jsonImportName returns the local name bound to the "encoding/json" import in
// the file at path, or "" when the file does not import it.
func jsonImportName(path string) string {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		return ""
	}
	for _, imp := range f.Imports {
		val, err := strconv.Unquote(imp.Path.Value)
		if err != nil || val != "encoding/json" {
			continue
		}
		if imp.Name != nil {
			return imp.Name.Name
		}
		return "json"
	}
	return ""
}

// scanFile collects package-selector calls/references and method-call
// candidates from one parsed file.
func scanFile(f *ast.File, fset *token.FileSet, rel, jsonName string) (calls, refs []selectorRef, methods []methodCall) {
	callFunPos := map[token.Pos]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			callFunPos[sel.Sel.Pos()] = true
		}
		return true
	})

	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.SelectorExpr:
			id, ok := node.X.(*ast.Ident)
			if !ok || id.Name != jsonName {
				return true
			}
			pos := fset.Position(node.Sel.Pos())
			ref := selectorRef{File: rel, Line: pos.Line, Column: pos.Column, Symbol: node.Sel.Name}
			if callFunPos[node.Sel.Pos()] {
				calls = append(calls, ref)
			} else {
				refs = append(refs, ref)
			}
		case *ast.CallExpr:
			sel, ok := node.Fun.(*ast.SelectorExpr)
			if !ok || !methodCandidates[sel.Sel.Name] {
				return true
			}
			pos := fset.Position(sel.Sel.Pos())
			methods = append(methods, methodCall{
				File: rel, Line: pos.Line, Column: pos.Column,
				Method: sel.Sel.Name, Receiver: exprText(sel.X),
			})
		}
		return true
	})
	return calls, refs, methods
}

// exprText renders a small expression for the receiver column (best-effort;
// the authoritative receiver resolution lives in the generator's go/types
// object-identity pass).
func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprText(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		return exprText(x.Fun) + "(...)"
	case *ast.StarExpr:
		return "*" + exprText(x.X)
	case *ast.IndexExpr:
		return exprText(x.X) + "[" + exprText(x.Index) + "]"
	default:
		return fmt.Sprintf("%T", e)
	}
}

func sortSelector(list []selectorRef) {
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].File != list[j].File {
			return list[i].File < list[j].File
		}
		if list[i].Line != list[j].Line {
			return list[i].Line < list[j].Line
		}
		if list[i].Column != list[j].Column {
			return list[i].Column < list[j].Column
		}
		return list[i].Symbol < list[j].Symbol
	})
}

// ----------------------------- shared helpers (stdlib-only copies) -----------------------------

func provenanceGate(source, expected string) error {
	inside, err := gitText(source, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return fmt.Errorf("is-inside-work-tree: %w", err)
	}
	if strings.TrimSpace(inside) != "true" {
		return fmt.Errorf("not inside a git work tree (got %q)", strings.TrimSpace(inside))
	}
	head, err := gitText(source, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("rev-parse HEAD: %w", err)
	}
	head = strings.TrimSpace(head)
	if head != strings.TrimSpace(expected) {
		return fmt.Errorf("HEAD mismatch: checkout HEAD=%s != -source-commit=%s", head, strings.TrimSpace(expected))
	}
	status, err := gitText(source, "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("status --porcelain: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return fmt.Errorf("working tree not clean (git status --porcelain non-empty)")
	}
	return nil
}

// productionFiles enumerates git-tracked *.go files at the verified commit
// (blob content via `git cat-file`, independent of the working tree read),
// excluding test files, vendor/, sidecar (zcode_docs/) and generated files.
func productionFiles(repo, commit string) ([]string, int, error) {
	out, err := gitText(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, 0, fmt.Errorf("ls-tree: %w", err)
	}
	var prod []string
	generated := 0
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" || !strings.HasSuffix(p, ".go") {
			continue
		}
		if strings.HasSuffix(p, "_test.go") || strings.HasPrefix(p, "vendor/") || strings.HasPrefix(p, "zcode_docs/") {
			continue
		}
		content, err := gitText(repo, "cat-file", "blob", commit+":"+p)
		if err != nil {
			return nil, 0, fmt.Errorf("cat-file %s: %w", p, err)
		}
		if isGeneratedStr(content) {
			generated++
			continue
		}
		prod = append(prod, p)
	}
	sort.Strings(prod)
	return prod, generated, nil
}

func isGeneratedStr(content string) bool {
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "package ") {
			return false
		}
		if generatedRe.MatchString(line) {
			return true
		}
	}
	return false
}

func writeCanonicalJSON(path string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var generic any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return err
	}
	out, err := json.MarshalIndent(generic, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0o644)
}

func gitText(repo string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func sha256File(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
