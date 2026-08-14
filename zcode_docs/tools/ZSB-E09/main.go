// Command ZSB-E09 builds an exact offline static index of Go standard-library
// OS process and filesystem-mutation call sites in the XUI production source.
//
// Indexed callee set (resolved by go/types OBJECT IDENTITY, never name matching):
//
//   - os/exec: Command, CommandContext
//   - os: Create, Mkdir, MkdirAll, MkdirTemp, Rename, Remove, RemoveAll, Symlink,
//     Chmod, Chown, Lchown, Truncate, WriteFile, OpenFile
//   - path/filepath: the standard-library package defines no functions that
//     create/write/rename/remove/chmod/chown/mkdir/truncate (all are pure path
//     operations or read-only traversal); it is in scope but yields 0 sites.
//
// For every resolved call site the tool records its repo-relative position, the
// enclosing top-level function, the call's mutation kind(s), and each argument:
// literal string arguments are captured verbatim; every other argument is marked
// dynamic with its verbatim source text. Path/command-bearing arguments (by the
// resolved callee's parameter name) are flagged. Call sites whose callee NAME
// matches a target but whose resolved object is NOT the standard-library target
// (e.g. dispatch through a wrapping interface, an unrelated same-named method)
// are recorded separately as unresolved candidates and are NEVER asserted to be
// mutations. Dynamic/unresolvable callees are facts only; nothing is guessed.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <calls.json> [-tsv <calls.tsv>]
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// generatedRe is the canonical Go-toolchain "generated file" marker. A file is
// treated as generated when one of its header lines (the comment block preceding
// the package clause) matches this regexp. Matches go/build.parseFileHeader.
var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

const generatorPath = "zcode_docs/tools/ZSB-E09"

// pathOrCommandParams are callee parameter names (read from the resolved
// standard-library signature) that carry a command or filesystem path. Arguments
// bound to such a parameter are flagged path_or_command=true.
var pathOrCommandParams = map[string]bool{
	"name":    true, // exec command name; os file name
	"path":    true,
	"oldpath": true,
	"newpath": true,
	"oldname": true,
	"newname": true,
	"dir":     true,
	"pattern": true,
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e09:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	out := flag.String("out", "", "output JSON artifact path (required)")
	tsv := flag.String("tsv", "", "optional output TSV artifact path")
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

	// --- Provenance gate: run BEFORE any analysis and write NO artifact on failure.
	if err := provenanceGate(*source, *sourceCommit); err != nil {
		return fmt.Errorf("provenance gate: %w", err)
	}

	absSource, err := filepath.Abs(*source)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}

	// --- Module metadata.
	modContent, err := os.ReadFile(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("read go.mod: %w", err)
	}
	modulePath, goDirective := parseGoMod(string(modContent))

	// --- Production file set + input hashes (authoritative tracked list from git
	// at the verified commit; content read from the clean checkout which the gate
	// guarantees equals the commit blobs).
	prodFiles, generatedCount, err := productionFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}
	prodFileCount := len(prodFiles)
	prodFilesSHA, err := hashProdFiles(absSource, prodFiles)
	if err != nil {
		return err
	}

	// --- Load all production packages with go/types info.
	pkgs, err := loadPackages(absSource)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}

	// --- Verify every production package loaded and type-checked cleanly.
	if err := verifyPackages(pkgs, modulePath, absSource, prodFiles); err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}

	xui := xuiPackages(pkgs, modulePath)

	// --- Resolve the exact standard-library target *types.Func objects.
	targetObjs, targetNameSet, targetDescs, err := resolveTargets(pkgs)
	if err != nil {
		return fmt.Errorf("resolve targets: %w", err)
	}

	// --- Build the call index.
	resolvedCalls, candidates, err := buildIndex(xui, absSource, targetObjs, targetNameSet)
	if err != nil {
		return err
	}

	// --- Emit JSON artifact.
	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	// Per-callee and per-package count reconciliation.
	calleeCounts := map[string]int{}
	pkgCounts := map[string]int{}
	kindCounts := map[string]int{}
	for _, c := range resolvedCalls {
		calleeCounts[c.CalleePackage+"."+c.Callee]++
		pkgCounts[c.EnclosingFunction.PackagePath]++
		for _, k := range c.MutationKinds {
			kindCounts[k]++
		}
	}

	meta := metaBlock{
		TaskID:             "ZSB-E09",
		SourceBaseCommit:   *sourceCommit,
		ModulePath:         modulePath,
		GoDirective:        goDirective,
		Generator:          generatorPath,
		ProdGoFileCount:    prodFileCount,
		ProdGoFilesSHA256:  prodFilesSHA,
		PackageCount:       len(pkgPaths),
		Packages:           pkgPaths,
		TargetPackages:     []string{"os/exec", "os", "path/filepath"},
		TargetCallees:      targetDescs,
		ResolvedCallCount:  len(resolvedCalls),
		UnresolvedCount:    len(candidates),
		CalleeCounts:       calleeCounts,
		PackageCounts:      pkgCounts,
		MutationKindCounts: kindCounts,
		CalleeResolutionModel: "every resolved call site is resolved by go/types " +
			"object identity (Info.Uses) to exactly one standard-library target " +
			"*types.Func object obtained from the loaded os/os-exec packages' " +
			"package scopes (pointer comparison); never text/name matching",
		ArgumentCaptureModel: "each argument is captured by position and resolved " +
			"parameter name; string-literal arguments record their verbatim value; " +
			"every other argument is marked dynamic with its verbatim source text " +
			"(byte-range substring of the file, never interpreted); arguments bound " +
			"to a command/path parameter name are flagged path_or_command",
		DynamicFactsModel: "selector/direct calls whose callee NAME matches a target " +
			"callee name but whose resolved object is NOT the standard-library target " +
			"(wrapping-interface dispatch, unrelated same-named methods) are recorded " +
			"as unresolved candidates with their exact resolved callee identity and " +
			"are NEVER asserted to be mutations; nothing is guessed",
	}
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)
	meta.MutationKinds = map[string][]string{
		"os/exec.Command":        {"exec"},
		"os/exec.CommandContext": {"exec"},
		"os.Create":              {"create", "write", "truncate"},
		"os.Mkdir":               {"mkdir"},
		"os.MkdirAll":            {"mkdir"},
		"os.MkdirTemp":           {"mkdir", "create"},
		"os.Rename":              {"rename"},
		"os.Remove":              {"remove"},
		"os.RemoveAll":           {"remove"},
		"os.Symlink":             {"create"},
		"os.Chmod":               {"chmod"},
		"os.Chown":               {"chown"},
		"os.Lchown":              {"chown"},
		"os.Truncate":            {"truncate"},
		"os.WriteFile":           {"create", "write", "truncate"},
		"os.OpenFile":            {"open_file"},
	}
	meta.OpenFileNote = "os.OpenFile can create/write/truncate depending on the flags " +
		"argument; the flags argument is captured verbatim and not interpreted, so the " +
		"actual capability of each OpenFile site is observable without judgment"
	meta.FilepathNote = "path/filepath is in scope per the issue; the Go standard-library " +
		"path/filepath package defines no functions that create, write, rename, remove, " +
		"chmod, chown, mkdir or truncate (all are pure path operations or read-only " +
		"traversal such as Walk/WalkDir/Glob), hence 0 resolved sites - a fact about the " +
		"standard-library API surface, not a name match"

	artifact := artifactBlock{Meta: meta, ResolvedCalls: resolvedCalls, UnresolvedCandidates: candidates}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, resolvedCalls); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-e09: %d packages, %d resolved call sites, %d unresolved candidates -> %s (sha256 %s)\n",
		len(pkgPaths), len(resolvedCalls), len(candidates), *out, jsonSum)
	return nil
}

// ----------------------------- Provenance gate -----------------------------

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

// ----------------------------- go.mod parsing -----------------------------

func parseGoMod(content string) (module string, goDirective string) {
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "module ") {
			module = strings.TrimSpace(strings.TrimPrefix(t, "module "))
		} else if strings.HasPrefix(t, "go ") {
			goDirective = strings.TrimSpace(strings.TrimPrefix(t, "go "))
		}
	}
	return
}

// ----------------------------- Production files -----------------------------

// productionFiles enumerates git-tracked *.go files at the verified commit,
// excluding test files, vendor/, sidecar (zcode_docs/), and generated files.
// Paths are repo-relative. Returns the production set and the count of
// generated files that were excluded.
func productionFiles(repo, commit, absSource string) ([]string, int, error) {
	out, err := gitText(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, 0, fmt.Errorf("ls-tree: %w", err)
	}
	var all []string
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		if !strings.HasSuffix(p, ".go") {
			continue
		}
		all = append(all, p)
	}
	sort.Strings(all)

	var prod []string
	generatedCount := 0
	for _, p := range all {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		if strings.HasPrefix(p, "vendor/") {
			continue
		}
		if strings.HasPrefix(p, "zcode_docs/") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return nil, 0, fmt.Errorf("read %s: %w", p, err)
		}
		if isGenerated(content) {
			generatedCount++
			continue
		}
		prod = append(prod, p)
	}
	sort.Strings(prod)
	return prod, generatedCount, nil
}

// isGenerated reports whether the file's leading comment block (before the
// package clause) contains a generated-file marker line.
func isGenerated(content []byte) bool {
	for _, raw := range bytes.Split(content, []byte("\n")) {
		line := strings.TrimSpace(string(raw))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "package ") {
			return false // reached package clause; no marker found in header
		}
		if generatedRe.MatchString(line) {
			return true
		}
	}
	return false
}

// hashProdFiles computes the stable input hash: sha256 over the concatenation
// of "relpath\n<file-content-sha256>\n" for every production file (sorted).
// go.mod and go.sum are appended as additional inputs.
func hashProdFiles(absSource string, prodFiles []string) (string, error) {
	var buf bytes.Buffer
	for _, p := range prodFiles {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", p, err)
		}
		sum := sha256.Sum256(content)
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(hex.EncodeToString(sum[:]))
		buf.WriteByte('\n')
	}
	for _, extra := range []string{"go.mod", "go.sum"} {
		content, err := os.ReadFile(filepath.Join(absSource, extra))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", extra, err)
		}
		sum := sha256.Sum256(content)
		buf.WriteString(extra)
		buf.WriteByte('\n')
		buf.WriteString(hex.EncodeToString(sum[:]))
		buf.WriteByte('\n')
	}
	all := sha256.Sum256(buf.Bytes())
	return hex.EncodeToString(all[:]), nil
}

// ----------------------------- Package loading -----------------------------

func loadPackages(absSource string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedSyntax | packages.NeedFiles | packages.NeedDeps |
			packages.NeedImports | packages.NeedModule,
		Dir:        absSource,
		Tests:      false,
		BuildFlags: []string{"-mod=readonly"},
		Fset:       token.NewFileSet(),
	}
	return packages.Load(cfg, "./...")
}

func xuiPackages(pkgs []*packages.Package, modulePath string) []*packages.Package {
	var out []*packages.Package
	for _, p := range pkgs {
		if p.Types == nil || p.TypesInfo == nil {
			continue
		}
		if isXUI(p.PkgPath, modulePath) {
			out = append(out, p)
		}
	}
	// Deterministic order.
	sort.Slice(out, func(i, j int) bool { return out[i].PkgPath < out[j].PkgPath })
	return out
}

func isXUI(pkgPath, modulePath string) bool {
	return pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
}

// verifyPackages checks that every production package loaded and type-checked
// cleanly, and that the union of analyzed production files equals the input
// production file set.
func verifyPackages(pkgs []*packages.Package, modulePath, absSource string, prodFiles []string) error {
	// 1. Any error in an XUI package is a hard stop (do not degrade).
	var errs []string
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		for _, e := range p.Errors {
			errs = append(errs, p.PkgPath+": "+e.Error())
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		head := errs
		if len(head) > 12 {
			head = head[:12]
		}
		return fmt.Errorf("type-check errors in %d production package(s) (stop, no artifact):\n%s",
			len(errs), strings.Join(head, "\n"))
	}

	// 2. Every production package dir must be present among loaded XUI packages.
	wantDirs := map[string]bool{}
	for _, p := range prodFiles {
		wantDirs[filepath.Dir(p)] = true
	}
	gotPaths := map[string]bool{}
	for _, p := range pkgs {
		if isXUI(p.PkgPath, modulePath) && p.Types != nil {
			gotPaths[p.PkgPath] = true
		}
	}
	for dir := range wantDirs {
		wantPath := importPath(modulePath, dir)
		if !gotPaths[wantPath] {
			return fmt.Errorf("production package not loaded: %s (%s) — stop, no artifact", dir, wantPath)
		}
	}

	// 3. The union of analyzed production files (XUI packages' GoFiles) must equal
	// the input production file set.
	analyzed := map[string]bool{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		for _, f := range p.GoFiles {
			rel, err := filepath.Rel(absSource, f)
			if err != nil {
				return fmt.Errorf("rel path %s: %w", f, err)
			}
			rel = filepath.ToSlash(rel)
			analyzed[rel] = true
		}
	}
	prodSet := map[string]bool{}
	for _, p := range prodFiles {
		prodSet[p] = true
	}
	for p := range prodSet {
		if !analyzed[p] {
			return fmt.Errorf("production file not analyzed: %s — stop, no artifact", p)
		}
	}
	for p := range analyzed {
		if !prodSet[p] {
			return fmt.Errorf("analyzed file not in production set: %s — stop, no artifact", p)
		}
	}
	return nil
}

func importPath(modulePath, dir string) string {
	if dir == "." || dir == "" {
		return modulePath
	}
	clean := filepath.ToSlash(filepath.Clean(dir))
	if clean == "." {
		return modulePath
	}
	return modulePath + "/" + clean
}

// ----------------------------- Target resolution -----------------------------

// os/exec and os target functions indexed. Each name is resolved by object
// identity to its standard-library *types.Func via the loaded package graph.
var osExecTargets = []string{"Command", "CommandContext"}

var osTargets = []string{
	"Create", "Mkdir", "MkdirAll", "MkdirTemp", "Rename", "Remove", "RemoveAll",
	"Symlink", "Chmod", "Chown", "Lchown", "Truncate", "WriteFile", "OpenFile",
}

// targetObjKey is the resolved *types.Func object for an indexed standard-library
// target function.
type targetObjKey struct {
	Pkg  string
	Name string
}

// resolveTargets walks the full loaded package graph (XUI + stdlib deps),
// locates the os and os/exec packages, and reads the exact *types.Func objects
// for every indexed target from their package scopes. Returns:
//   - targetObjs: map keyed by *types.Object pointer identity -> {pkg,name}
//   - targetNameSet: the union of all target callee names (for candidate scan)
//   - targetDescs: the static callee table for the meta block
func resolveTargets(pkgs []*packages.Package) (targetObjs map[types.Object]targetObjKey, targetNameSet map[string]bool, targetDescs map[string][]string, err error) {
	all := map[string]*packages.Package{}
	var walk func(*packages.Package)
	walk = func(p *packages.Package) {
		if p == nil || p.Types == nil {
			return
		}
		if _, ok := all[p.PkgPath]; ok {
			return
		}
		all[p.PkgPath] = p
		for _, imp := range p.Imports {
			walk(imp)
		}
	}
	for _, p := range pkgs {
		walk(p)
	}

	osPkg, ok := all["os"]
	if !ok || osPkg.Types == nil {
		return nil, nil, nil, fmt.Errorf("standard-library package os not found in loaded graph")
	}
	execPkg, ok := all["os/exec"]
	if !ok || execPkg.Types == nil {
		return nil, nil, nil, fmt.Errorf("standard-library package os/exec not found in loaded graph")
	}

	targetObjs = map[types.Object]targetObjKey{}
	targetNameSet = map[string]bool{}
	targetDescs = map[string][]string{
		"os/exec":       append([]string{}, osExecTargets...),
		"os":            append([]string{}, osTargets...),
		"path/filepath": {},
	}

	lookup := func(pkg *packages.Package, pkgPath string, names []string) error {
		scope := pkg.Types.Scope()
		for _, name := range names {
			obj := scope.Lookup(name)
			if obj == nil {
				return fmt.Errorf("target %s.%s not found in package scope", pkgPath, name)
			}
			if _, ok := obj.(*types.Func); !ok {
				return fmt.Errorf("target %s.%s is not a *types.Func (got %T)", pkgPath, name, obj)
			}
			targetObjs[obj] = targetObjKey{Pkg: pkgPath, Name: name}
			targetNameSet[name] = true
		}
		return nil
	}
	if err := lookup(execPkg, "os/exec", osExecTargets); err != nil {
		return nil, nil, nil, err
	}
	if err := lookup(osPkg, "os", osTargets); err != nil {
		return nil, nil, nil, err
	}
	return targetObjs, targetNameSet, targetDescs, nil
}

// ----------------------------- Index building -----------------------------

type argRec struct {
	Position       int    `json:"position"`
	Param          string `json:"param,omitempty"`
	Kind           string `json:"kind"` // string_literal | dynamic
	Value          string `json:"value,omitempty"`
	SourceText     string `json:"source_text,omitempty"`
	PathOrCommand  bool   `json:"path_or_command"`
	VariadicSpread bool   `json:"variadic_spread,omitempty"`
}

type enclosingFunc struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver,omitempty"`
	Name        string `json:"name"`
	File        string `json:"file"`
	Line        int    `json:"line"`
}

type resolvedCall struct {
	CalleePackage      string        `json:"callee_package"`
	Callee             string        `json:"callee"`
	MutationKinds      []string      `json:"mutation_kinds"`
	File               string        `json:"file"`
	Line               int           `json:"line"`
	Column             int           `json:"column"`
	EnclosingFunction  enclosingFunc `json:"enclosing_function"`
	CommandOrPathKind  string        `json:"command_or_path_kind"` // string_literal | dynamic | none
	CommandOrPathValue string        `json:"command_or_path_value,omitempty"`
	CommandOrPathParam string        `json:"command_or_path_param,omitempty"`
	Arguments          []argRec      `json:"arguments"`
}

type unresolvedCandidate struct {
	Selector     string `json:"selector"`
	CalleeName   string `json:"callee_name"`
	ResolvedKind string `json:"resolved_kind"` // func | method
	ResolvedPkg  string `json:"resolved_package"`
	ResolvedName string `json:"resolved_name"`
	ResolvedRecv string `json:"resolved_receiver,omitempty"`
	File         string `json:"file"`
	Line         int    `json:"line"`
	Column       int    `json:"column"`
	Note         string `json:"note"`
}

func buildIndex(pkgs []*packages.Package, absSource string, targetObjs map[types.Object]targetObjKey, targetNameSet map[string]bool) ([]resolvedCall, []unresolvedCandidate, error) {
	isProd := func(absFile string) bool {
		rel, err := filepath.Rel(absSource, absFile)
		if err != nil {
			return false
		}
		rel = filepath.ToSlash(rel)
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return false
		}
		if strings.HasPrefix(rel, "vendor/") || strings.HasPrefix(rel, "zcode_docs/") {
			return false
		}
		return true
	}

	// File bytes cache for verbatim argument source text.
	fileBytes := map[string][]byte{}
	readFile := func(absFile string) ([]byte, error) {
		if b, ok := fileBytes[absFile]; ok {
			return b, nil
		}
		b, err := os.ReadFile(absFile)
		if err != nil {
			return nil, err
		}
		fileBytes[absFile] = b
		return b, nil
	}

	var resolved []resolvedCall
	var candidates []unresolvedCandidate

	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			w := &callWalker{
				fset:       fset,
				info:       info,
				pkgPath:    p.PkgPath,
				absSource:  absSource,
				isProd:     isProd,
				readFile:   readFile,
				targetObjs: targetObjs,
				nameSet:    targetNameSet,
				resolved:   &resolved,
				candidates: &candidates,
			}
			ast.Walk(w, file)
		}
	}

	// Deterministic sort of resolved calls.
	sort.SliceStable(resolved, func(i, j int) bool {
		a, b := resolved[i], resolved[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.CalleePackage != b.CalleePackage {
			return a.CalleePackage < b.CalleePackage
		}
		return a.Callee < b.Callee
	})
	// Deterministic sort of unresolved candidates.
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		return a.Selector < b.Selector
	})
	return resolved, candidates, nil
}

// callWalker walks each production AST file maintaining an ancestor stack so
// each *ast.CallExpr knows its enclosing top-level *ast.FuncDecl.
type callWalker struct {
	stack      []ast.Node
	fset       *token.FileSet
	info       *types.Info
	pkgPath    string
	absSource  string
	isProd     func(string) bool
	readFile   func(string) ([]byte, error)
	targetObjs map[types.Object]targetObjKey
	nameSet    map[string]bool
	resolved   *[]resolvedCall
	candidates *[]unresolvedCandidate
}

func (w *callWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	if call, ok := node.(*ast.CallExpr); ok {
		w.handleCall(call)
	}
	w.stack = append(w.stack, node)
	return w
}

// enclosingFuncDecl returns the nearest *ast.FuncDecl ancestor in the stack.
func (w *callWalker) enclosingFuncDecl() *ast.FuncDecl {
	for i := len(w.stack) - 1; i >= 0; i-- {
		if fd, ok := w.stack[i].(*ast.FuncDecl); ok {
			return fd
		}
	}
	return nil
}

func (w *callWalker) handleCall(call *ast.CallExpr) {
	// Determine the callee ident (direct or via selector) and resolved object.
	var sel *ast.SelectorExpr
	var id *ast.Ident
	switch fn := call.Fun.(type) {
	case *ast.SelectorExpr:
		sel = fn
		id = fn.Sel
	case *ast.Ident:
		id = fn
	default:
		// e.g. an immediately-invoked function literal or parenthesised call —
		// callee identity is not a named target; record nothing (not guessed).
		return
	}
	if id == nil {
		return
	}
	pos := w.fset.Position(id.Pos())
	if !w.isProd(pos.Filename) {
		return
	}
	obj := w.info.Uses[id]
	if obj == nil {
		// Unresolved identifier (e.g. blank or builtin); not a target.
		return
	}

	if key, ok := w.targetObjs[obj]; ok {
		// Resolved target standard-library call (object identity).
		w.recordResolved(call, key, pos)
		return
	}

	// Candidate: callee NAME matches a target callee name but the resolved
	// object is NOT the standard-library target. Record as unresolved; never
	// assert it is a mutation.
	fn, isFn := obj.(*types.Func)
	if !isFn {
		return
	}
	if !w.nameSet[fn.Name()] {
		return
	}
	w.recordCandidate(fn, sel, id, pos)
}

func (w *callWalker) recordResolved(call *ast.CallExpr, key targetObjKey, pos token.Position) {
	sig := calleeSignature(call.Fun, w.info)
	fullKey := key.Pkg + "." + key.Name
	kinds := mutationKindsFor(fullKey)

	rc := resolvedCall{
		CalleePackage:     key.Pkg,
		Callee:            key.Name,
		MutationKinds:     kinds,
		File:              relOr(w.absSource, pos.Filename),
		Line:              pos.Line,
		Column:            pos.Column,
		EnclosingFunction: w.enclosing(),
		Arguments:         []argRec{},
		CommandOrPathKind: "none",
	}

	// Capture arguments.
	paramNames := paramNamesOf(sig)
	variadic := sig != nil && sig.Variadic()
	nParams := 0
	if sig != nil {
		nParams = sig.Params().Len()
	}
	for i, arg := range call.Args {
		param := ""
		isPath := false
		// Map call arg index to parameter name. For a variadic signature, the
		// trailing parameters collapse into the last (variadic) param.
		pIdx := i
		if variadic && pIdx >= nParams-1 && nParams > 0 {
			pIdx = nParams - 1
		}
		if pIdx < len(paramNames) {
			param = paramNames[pIdx]
			isPath = pathOrCommandParams[param]
		}
		rec := w.captureArg(arg, i, param, call)
		if isPath {
			rec.PathOrCommand = true
			if rc.CommandOrPathKind == "none" {
				// First path/command argument is the primary command/path.
				rc.CommandOrPathKind = rec.Kind
				rc.CommandOrPathParam = param
				if rec.Kind == "string_literal" {
					rc.CommandOrPathValue = rec.Value
				}
			}
		}
		rc.Arguments = append(rc.Arguments, rec)
	}
	*w.resolved = append(*w.resolved, rc)
}

func (w *callWalker) recordCandidate(fn *types.Func, sel *ast.SelectorExpr, id *ast.Ident, pos token.Position) {
	selectorText := ""
	if sel != nil {
		selectorText = sourceTextOf(sel, w.fset, w.readFile)
	} else {
		selectorText = id.Name
	}
	recv := ""
	kind := "func"
	if sig, ok := fn.Type().(*types.Signature); ok && sig.Recv() != nil {
		kind = "method"
		recv = receiverTypeName(sig.Recv().Type())
	}
	pkgPath := ""
	if fn.Pkg() != nil {
		pkgPath = fn.Pkg().Path()
	}
	*w.candidates = append(*w.candidates, unresolvedCandidate{
		Selector:     selectorText,
		CalleeName:   fn.Name(),
		ResolvedKind: kind,
		ResolvedPkg:  pkgPath,
		ResolvedName: fn.Name(),
		ResolvedRecv: recv,
		File:         relOr(w.absSource, pos.Filename),
		Line:         pos.Line,
		Column:       pos.Column,
		Note: "callee name matches indexed target '" + fn.Name() + "' but resolves by " +
			"object identity to " + kind + " " + fullCallee(pkgPath, recv, fn.Name()) +
			", not the os/os-exec standard-library target; not asserted to be a mutation",
	})
}

func fullCallee(pkgPath, recv, name string) string {
	switch {
	case recv != "":
		return pkgPath + "." + recv + "." + name
	default:
		return pkgPath + "." + name
	}
}

// captureArg captures a single call argument: verbatim value for string
// literals, verbatim source text (byte range) otherwise, marked dynamic.
func (w *callWalker) captureArg(arg ast.Expr, position int, param string, call *ast.CallExpr) argRec {
	rec := argRec{Position: position + 1, Param: param}
	if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
		val, err := unquoteStringLit(lit.Value)
		if err == nil {
			rec.Kind = "string_literal"
			rec.Value = val
			return rec
		}
	}
	rec.Kind = "dynamic"
	rec.SourceText = sourceTextOf(arg, w.fset, w.readFile)
	// Include a trailing variadic spread ("...") if this is the last arg and the
	// call uses an ellipsis.
	if len(call.Args) > 0 && call.Args[len(call.Args)-1] == arg && call.Ellipsis.IsValid() {
		rec.VariadicSpread = true
		rec.SourceText = rec.SourceText + "..."
	}
	return rec
}

// enclosing returns the enclosing top-level function record for a call.
func (w *callWalker) enclosing() enclosingFunc {
	fd := w.enclosingFuncDecl()
	ef := enclosingFunc{PackagePath: w.pkgPath}
	if fd != nil {
		ef.Name = fd.Name.Name
		if fd.Recv != nil && len(fd.Recv.List) > 0 {
			ef.Receiver = receiverBaseName(fd.Recv.List[0].Type)
		}
		pos := w.fset.Position(fd.Pos())
		ef.File = relOr(w.absSource, pos.Filename)
		ef.Line = pos.Line
	}
	return ef
}

// ----------------------------- type helpers -----------------------------

func calleeSignature(fun ast.Expr, info *types.Info) *types.Signature {
	var t types.Type
	switch e := fun.(type) {
	case *ast.SelectorExpr:
		if id, ok := info.Selections[e]; ok {
			t = id.Type()
		} else if o := info.Uses[e.Sel]; o != nil {
			t = o.Type()
		}
	case *ast.Ident:
		if o := info.Uses[e]; o != nil {
			t = o.Type()
		}
	}
	if t == nil {
		return nil
	}
	if sig, ok := t.(*types.Signature); ok {
		return sig
	}
	return nil
}

func paramNamesOf(sig *types.Signature) []string {
	if sig == nil {
		return nil
	}
	params := sig.Params()
	out := make([]string, params.Len())
	for i := 0; i < params.Len(); i++ {
		out[i] = params.At(i).Name()
	}
	return out
}

// receiverTypeName extracts the base type name of a receiver type for display,
// stripping pointer, named-wrapper and type-argument syntax.
func receiverTypeName(t types.Type) string {
	if t == nil {
		return ""
	}
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	if n, ok := t.(*types.Named); ok {
		return n.Obj().Name()
	}
	// Interface receiver (rare): show the underlying form best-effort.
	return t.String()
}

// receiverBaseName extracts the base receiver type name, stripping pointer and
// type-argument syntax (e.g. *T -> T, T[A] -> T, T[A,B] -> T).
func receiverBaseName(t ast.Expr) string {
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	if idx, ok := t.(*ast.IndexExpr); ok {
		t = idx.X
	}
	if idx, ok := t.(*ast.IndexListExpr); ok {
		t = idx.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func mutationKindsFor(fullKey string) []string {
	// Must stay in sync with the meta mutation_kinds table.
	return mutationKindTable[fullKey]
}

var mutationKindTable = map[string][]string{
	"os/exec.Command":        {"exec"},
	"os/exec.CommandContext": {"exec"},
	"os.Create":              {"create", "write", "truncate"},
	"os.Mkdir":               {"mkdir"},
	"os.MkdirAll":            {"mkdir"},
	"os.MkdirTemp":           {"mkdir", "create"},
	"os.Rename":              {"rename"},
	"os.Remove":              {"remove"},
	"os.RemoveAll":           {"remove"},
	"os.Symlink":             {"create"},
	"os.Chmod":               {"chmod"},
	"os.Chown":               {"chown"},
	"os.Lchown":              {"chown"},
	"os.Truncate":            {"truncate"},
	"os.WriteFile":           {"create", "write", "truncate"},
	"os.OpenFile":            {"open_file"},
}

// unquoteStringLit decodes a Go string literal token to its value. Supports
// double-quoted, back-quoted, and common escapes via strconv.Unquote.
func unquoteStringLit(lit string) (string, error) {
	return strconv.Unquote(lit)
}

// sourceTextOf returns the verbatim source bytes spanning [node.Pos, node.End)
// from the file containing the node.
func sourceTextOf(node ast.Node, fset *token.FileSet, readFile func(string) ([]byte, error)) string {
	if node == nil {
		return ""
	}
	start := fset.Position(node.Pos())
	end := fset.Position(node.End())
	if start.Filename != end.Filename || start.Filename == "" {
		return ""
	}
	b, err := readFile(start.Filename)
	if err != nil {
		return ""
	}
	so := start.Offset
	eo := end.Offset
	if so < 0 {
		so = 0
	}
	if eo > len(b) {
		eo = len(b)
	}
	if eo < so {
		return ""
	}
	return string(b[so:eo])
}

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID                string              `json:"task_id"`
	SourceBaseCommit      string              `json:"source_base_commit"`
	ModulePath            string              `json:"module_path"`
	GoDirective           string              `json:"go_directive"`
	Generator             string              `json:"generator"`
	ProdGoFileCount       int                 `json:"prod_go_file_count"`
	ProdGoFilesSHA256     string              `json:"prod_go_files_sha256"`
	PackageCount          int                 `json:"package_count"`
	Packages              []string            `json:"packages"`
	TargetPackages        []string            `json:"target_packages"`
	TargetCallees         map[string][]string `json:"target_callees"`
	MutationKinds         map[string][]string `json:"mutation_kinds"`
	ResolvedCallCount     int                 `json:"resolved_call_site_count"`
	UnresolvedCount       int                 `json:"unresolved_candidate_count"`
	CalleeCounts          map[string]int      `json:"resolved_calls_by_callee"`
	PackageCounts         map[string]int      `json:"resolved_calls_by_package"`
	MutationKindCounts    map[string]int      `json:"resolved_calls_by_mutation_kind"`
	CalleeResolutionModel string              `json:"callee_resolution_model"`
	ArgumentCaptureModel  string              `json:"argument_capture_model"`
	DynamicFactsModel     string              `json:"dynamic_facts_model"`
	Exclusions            exclusions          `json:"exclusions"`
	OpenFileNote          string              `json:"openfile_note"`
	FilepathNote          string              `json:"filepath_note"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type artifactBlock struct {
	Meta                 metaBlock             `json:"meta"`
	ResolvedCalls        []resolvedCall        `json:"resolved_calls"`
	UnresolvedCandidates []unresolvedCandidate `json:"unresolved_candidates"`
}

// writeJSON marshals the artifact with sorted keys (sort_keys), 2-space indent
// and a trailing newline. Sorting is achieved by round-tripping the typed
// artifact through interface{} so every object node becomes a map whose keys Go
// emits in lexicographic order; array order is preserved (explicitly sorted
// above). No timestamps, host paths or map iteration order leak.
func writeJSON(path string, a artifactBlock) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	var generic interface{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(generic); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeTSV(path string, calls []resolvedCall) error {
	var buf bytes.Buffer
	// Column order is chosen so the final column is always non-empty
	// (command_or_path_kind), avoiding trailing-whitespace lines in the TSV.
	buf.WriteString("callee_package\tcallee\tmutation_kinds\tfile\tline\tcolumn\tenclosing_package\tenclosing_func\tcommand_or_path_value\tcommand_or_path_kind\n")
	for _, c := range calls {
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\t%s\n",
			c.CalleePackage, c.Callee, strings.Join(c.MutationKinds, ","),
			c.File, c.Line, c.Column,
			c.EnclosingFunction.PackagePath, c.EnclosingFunction.Name,
			c.CommandOrPathValue, c.CommandOrPathKind)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// ----------------------------- git helpers -----------------------------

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
