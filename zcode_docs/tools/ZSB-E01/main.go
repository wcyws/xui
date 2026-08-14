// Command ZSB-E01 builds a direct static CALL GRAPH of XUI-owned PRODUCTION
// Go calls, using golang.org/x/tools/go/packages + go/types OBJECT IDENTITY
// (go/types Object), never text/name matching.
//
// It records every production function/method declaration, and for every direct
// CallExpr whose callee resolves by object identity to an XUI-owned concrete
// function or method, emits a caller→callee and callee→caller edge. Callees are
// classified mechanically and SEPARATELY into: function, method,
// generic_instantiation. Calls that do NOT statically resolve to an XUI-owned
// concrete callee (interface dispatch, reflection/builtins, external packages,
// function-typed values, complex expressions) are recorded SEPARATELY in the
// unresolved/dynamic artifact — never guessed.
//
// Resolution is by object identity only:
//   - declarations come from Info.Defs (the *types.Func of each FuncDecl);
//   - call callees come from Info.Uses (Ident) and Info.Selections (SelectorExpr)
//     and are matched against the declared set by POINTER IDENTITY;
//   - generic instantiation is signalled by Info.Instances (or explicit type
//     arguments in the AST); type conversions (CallExpr.Fun resolves to a
//     *types.TypeName) are NOT calls and are excluded.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <dir>
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// generatedRe is the canonical Go-toolchain "generated file" marker. A file is
// treated as generated when one of its header lines (the comment block preceding
// the package clause) matches this regexp. Matches go/build.parseFileHeader.
var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

const generatorPath = "zcode_docs/tools/ZSB-E01"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e01:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	out := flag.String("out", "", "output artifact DIRECTORY (required)")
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
	absOut, err := filepath.Abs(*out)
	if err != nil {
		return fmt.Errorf("resolve out path: %w", err)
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

	// --- Build the call graph.
	graph, err := buildCallGraph(xui, absSource, modulePath)
	if err != nil {
		return err
	}

	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	// --- Prepare output directory.
	if err := os.MkdirAll(absOut, 0o755); err != nil {
		return fmt.Errorf("mkdir out: %w", err)
	}

	meta := fullMeta{
		TaskID:            "ZSB-E01",
		SourceBaseCommit:  *sourceCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		DeclarationCount:  graph.declCount,
		DeclarationModel: "production function/method declarations (FuncDecl): package-level funcs " +
			"and concrete methods declared with a receiver; interface methods are part of their " +
			"interface type declaration and are NOT indexed as declarations (calls to them are " +
			"recorded as interface_dispatch in the unresolved/dynamic artifact)",
		DeclarationKey: "package_path + receiver + name + kind; receiver is the base receiver type " +
			"name (pointer and type-argument syntax stripped) for methods, empty for funcs; kind in " +
			"{func, method}",
		ResolutionModel: "each direct CallExpr is resolved by go/types object identity: the callee is " +
			"Info.Uses[Ident] or Info.Selections[SelectorExpr].Obj(), matched against the declared set " +
			"by POINTER IDENTITY (never text/name). A resolved edge requires the callee to be a " +
			"concrete (non-interface) XUI-owned function/method present in the declared set. Calls to " +
			"interface methods (dynamic dispatch), builtins, external/stdlib funcs, function-typed " +
			"values, and complex expressions are NOT resolvable to a single declared callee and are " +
			"recorded SEPARATELY in unresolved_dynamic.json; they are never guessed. Type conversions " +
			"(CallExpr.Fun resolves to a *types.TypeName) are not calls and are excluded (counted in " +
			"summary only).",
		Exclusions: exclusions{
			TestFiles: "*_test.go",
			Vendor:    "vendor/",
			Sidecar:   "zcode_docs/",
			Generated: "files whose header comment block contains a line matching " +
				fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount),
		},
		CallerModel: "the caller of a call site is its nearest enclosing top-level FuncDecl " +
			"(function or method); calls inside function literals are attributed to the enclosing " +
			"named function. A call with no enclosing top-level FuncDecl (package-level var/const " +
			"initializer, or a top-level func literal) is attributed to a synthetic per-package " +
			"caller named \"<package-init>\" with kind \"init\" (not counted in declaration_count).",
		CalleeKindModel: "resolved XUI edges are classified into exactly one of: function (package-level " +
			"func, no receiver), method (concrete method with receiver), generic_instantiation (callee " +
			"is a generic func/method instantiated at the site, signalled by Info.Instances or explicit " +
			"type arguments; takes precedence over function/method).",
		UnresolvedModel: "unresolved/dynamic calls are categorized mechanically: builtin " +
			"(Info.Uses/Selection.Obj is *types.Builtin), external (callee *types.Func not XUI-owned), " +
			"interface_dispatch (callee is a method whose declared receiver type is an interface), " +
			"func_value (callee is a *types.Var of function type or a complex/indirect expression), " +
			"other (anything not matching). Categories are disjoint and exhaustive over non-resolved " +
			"CallExprs.",
	}

	prov := provenance{
		TaskID:            meta.TaskID,
		SourceBaseCommit:  meta.SourceBaseCommit,
		ModulePath:        meta.ModulePath,
		GoDirective:       meta.GoDirective,
		Generator:         meta.Generator,
		ProdGoFileCount:   meta.ProdGoFileCount,
		ProdGoFilesSHA256: meta.ProdGoFilesSHA256,
		PackageCount:      meta.PackageCount,
	}

	// caller_to_callee.json
	c2c := callerToCalleePayload{Provenance: prov, MetaRef: "summary.json#meta", Callers: graph.callers}
	if err := writeJSON(filepath.Join(absOut, "caller_to_callee.json"), c2c); err != nil {
		return fmt.Errorf("write caller_to_callee.json: %w", err)
	}
	// callee_to_caller.json
	c2cr := calleeToCallerPayload{Provenance: prov, MetaRef: "summary.json#meta", Callees: graph.callees}
	if err := writeJSON(filepath.Join(absOut, "callee_to_caller.json"), c2cr); err != nil {
		return fmt.Errorf("write callee_to_caller.json: %w", err)
	}
	// unresolved_dynamic.json
	ud := unresolvedPayload{Provenance: prov, MetaRef: "summary.json#meta", UnresolvedCount: len(graph.unresolved), Items: graph.unresolved}
	if err := writeJSON(filepath.Join(absOut, "unresolved_dynamic.json"), ud); err != nil {
		return fmt.Errorf("write unresolved_dynamic.json: %w", err)
	}
	// summary.json (canonical full meta + reconciled counts)
	summary := summaryPayload{Meta: meta, Counts: graph.counts}
	if err := writeJSON(filepath.Join(absOut, "summary.json"), summary); err != nil {
		return fmt.Errorf("write summary.json: %w", err)
	}

	// Report hashes.
	names := []string{"caller_to_callee.json", "callee_to_caller.json", "unresolved_dynamic.json", "summary.json"}
	fmt.Printf("zsb-e01: %d packages, %d declarations, %d resolved call sites (%d distinct edges), %d unresolved/dynamic -> %s\n",
		len(pkgPaths), graph.declCount, graph.counts.ResolvedCallSiteCount, graph.counts.ResolvedDistinctEdgeCount, len(graph.unresolved), absOut)
	for _, n := range names {
		sum, err := sha256File(filepath.Join(absOut, n))
		if err != nil {
			return err
		}
		fmt.Printf("zsb-e01:   %s  sha256 %s\n", n, sum)
	}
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

// ----------------------------- Call graph -----------------------------

// declRef is the stable, position-disambiguated reference to a function or
// method declaration (or a synthetic "<package-init>" caller).
type declRef struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // func | method | init (synthetic caller only)
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
}

type site struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// resolvedEdge is one resolved XUI call: caller -> callee at site, classified.
type resolvedEdge struct {
	callerObj *types.Func
	calleeObj *types.Func
	callerRef declRef
	calleeRef declRef
	site      site
	kind      string // function | method | generic_instantiation
}

// unresolvedItem is a call that does not resolve to a declared XUI callee.
type unresolvedItem struct {
	Site      site     `json:"site"`
	Caller    *declRef `json:"caller"`
	Category  string   `json:"category"` // builtin|external|interface_dispatch|func_value|other
	FunText   string   `json:"fun_text"`
	CalleePkg string   `json:"callee_pkg,omitempty"`
}

type callerEntry struct {
	Caller        declRef       `json:"caller"`
	OutgoingCount int           `json:"outgoing_count"` // resolved call-site count
	Callees       []calleeGroup `json:"callees"`
}

type calleeGroup struct {
	Callee    declRef `json:"callee"`
	Kind      string  `json:"kind"`
	SiteCount int     `json:"site_count"`
	Sites     []site  `json:"sites"`
}

type calleeEntry struct {
	Callee        declRef       `json:"callee"`
	Kind          string        `json:"kind"`
	IncomingCount int           `json:"incoming_count"` // resolved call-site count
	Callers       []callerGroup `json:"callers"`
}

type callerGroup struct {
	Caller    declRef `json:"caller"`
	SiteCount int     `json:"site_count"`
	Sites     []site  `json:"sites"`
}

// declInfo pairs a declaration's stable ref with its go/types object.
type declInfo struct {
	ref declRef
	obj *types.Func
}

type callCounts struct {
	DeclarationCount          int            `json:"declaration_count"`
	FunctionDeclCount         int            `json:"function_declaration_count"`
	MethodDeclCount           int            `json:"method_declaration_count"`
	CallerCount               int            `json:"caller_count"`             // distinct callers with >=1 resolved edge
	CalleeCount               int            `json:"callee_count"`             // distinct callees with >=1 resolved edge
	ResolvedCallSiteCount     int            `json:"resolved_call_site_count"` // total resolved call sites
	ResolvedDistinctEdgeCount int            `json:"resolved_distinct_edge_count"`
	ResolvedKindCounts        map[string]int `json:"resolved_kind_counts"` // function|method|generic_instantiation -> site count
	UnresolvedDynamicCount    int            `json:"unresolved_dynamic_count"`
	UnresolvedCategoryCounts  map[string]int `json:"unresolved_category_counts"` // builtin|external|interface_dispatch|func_value|other
	ConversionCount           int            `json:"conversion_count"`           // CallExprs that are type conversions (excluded)
	TotalCallExprCount        int            `json:"total_callexpr_count"`       // resolved + unresolved + conversion
}

type callGraph struct {
	declCount  int
	callers    []callerEntry
	callees    []calleeEntry
	unresolved []unresolvedItem
	counts     callCounts
}

func buildCallGraph(pkgs []*packages.Package, absSource, modulePath string) (*callGraph, error) {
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

	// Pass 1: enumerate function/method declarations (top-level FuncDecl) and
	// build the declared set keyed by object identity.
	byObj := map[*types.Func]*declInfo{}
	funcDeclCount, methodDeclCount := 0, 0
	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			for _, d := range file.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				obj, ok := info.Defs[fd.Name].(*types.Func)
				if !ok || obj == nil {
					continue
				}
				kind := "func"
				receiver := ""
				if fd.Recv != nil && len(fd.Recv.List) > 0 {
					kind = "method"
					receiver = receiverBaseName(fd.Recv.List[0].Type)
				}
				pos := fset.Position(fd.Name.Pos())
				di := &declInfo{
					obj: obj,
					ref: declRef{
						PackagePath: p.PkgPath,
						Receiver:    receiver,
						Name:        fd.Name.Name,
						Kind:        kind,
						File:        relOr(absSource, pos.Filename),
						Line:        pos.Line,
						Column:      pos.Column,
					},
				}
				byObj[obj] = di
				if kind == "func" {
					funcDeclCount++
				} else {
					methodDeclCount++
				}
			}
		}
	}

	// Pass 2: walk every production AST file, tracking the enclosing top-level
	// FuncDecl, and classify each CallExpr.
	var edges []resolvedEdge
	var unresolved []unresolvedItem
	conversions := 0
	totalCalls := 0

	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			w := &callWalker{
				fset:             fset,
				info:             info,
				byObj:            byObj,
				absSource:        absSource,
				pkgPath:          p.PkgPath,
				handleEdge:       func(e resolvedEdge) { edges = append(edges, e) },
				handleUnresolved: func(u unresolvedItem) { unresolved = append(unresolved, u) },
				conv:             func() { conversions++ },
				tick:             func() { totalCalls++ },
			}
			ast.Walk(w, file)
		}
	}

	g := &callGraph{}
	g.declCount = len(byObj)

	// Sort edges deterministically: by caller, then callee, then site.
	sort.SliceStable(edges, func(i, j int) bool {
		a, b := edges[i], edges[j]
		if c := compareDeclRef(a.callerRef, b.callerRef); c != 0 {
			return c < 0
		}
		if c := compareDeclRef(a.calleeRef, b.calleeRef); c != 0 {
			return c < 0
		}
		if c := compareSite(a.site, b.site); c != 0 {
			return c < 0
		}
		return a.kind < b.kind
	})
	sort.SliceStable(unresolved, func(i, j int) bool {
		if c := compareSite(unresolved[i].Site, unresolved[j].Site); c != 0 {
			return c < 0
		}
		return unresolved[i].Category < unresolved[j].Category
	})

	// Group edges into caller->callee.
	g.callers = groupCallerToCallee(edges)
	// Group edges into callee->caller.
	g.callees = groupCalleeToCaller(edges)
	g.unresolved = unresolved

	// Counts.
	kindCounts := map[string]int{"function": 0, "method": 0, "generic_instantiation": 0}
	catCounts := map[string]int{"builtin": 0, "external": 0, "interface_dispatch": 0, "func_value": 0, "other": 0}
	distinct := map[string]bool{}
	for _, e := range edges {
		kindCounts[e.kind]++
		distinct[edgeKey(e.callerRef, e.calleeRef)] = true
	}
	for _, u := range unresolved {
		catCounts[u.Category]++
	}
	g.counts = callCounts{
		DeclarationCount:          g.declCount,
		FunctionDeclCount:         funcDeclCount,
		MethodDeclCount:           methodDeclCount,
		CallerCount:               len(g.callers),
		CalleeCount:               len(g.callees),
		ResolvedCallSiteCount:     len(edges),
		ResolvedDistinctEdgeCount: len(distinct),
		ResolvedKindCounts:        kindCounts,
		UnresolvedDynamicCount:    len(unresolved),
		UnresolvedCategoryCounts:  catCounts,
		ConversionCount:           conversions,
		TotalCallExprCount:        totalCalls,
	}
	return g, nil
}

// callWalker walks a file's AST tracking the enclosing top-level FuncDecl and
// classifying every CallExpr.
type callWalker struct {
	fset      *token.FileSet
	info      *types.Info
	byObj     map[*types.Func]*declInfo
	absSource string
	pkgPath   string

	curFuncObj *types.Func
	curFuncRef *declRef

	handleEdge       func(resolvedEdge)
	handleUnresolved func(unresolvedItem)
	conv             func()
	tick             func()
}

func (w *callWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	if fd, ok := node.(*ast.FuncDecl); ok {
		// Push enclosing function context, walk body, restore.
		prevObj := w.curFuncObj
		prevRef := w.curFuncRef
		fnObj, _ := w.info.Defs[fd.Name].(*types.Func)
		if fnObj != nil {
			if di, ok := w.byObj[fnObj]; ok {
				w.curFuncObj = di.obj
				ref := di.ref
				w.curFuncRef = &ref
			} else {
				w.curFuncObj = nil
				w.curFuncRef = nil
			}
		} else {
			w.curFuncObj = nil
			w.curFuncRef = nil
		}
		if fd.Body != nil {
			ast.Walk(w, fd.Body)
		}
		w.curFuncObj = prevObj
		w.curFuncRef = prevRef
		return nil // already walked body
	}
	if call, ok := node.(*ast.CallExpr); ok {
		w.handleCall(call)
	}
	return w
}

func (w *callWalker) handleCall(call *ast.CallExpr) {
	w.tick()
	res := resolve(w.info, call.Fun)
	// Site position = the callee NAME position (rightmost identifier), not the
	// start of the receiver chain. For a chained call a.B().C().D() this points
	// at D, not at a — so each call in the chain records a distinct, navigable
	// site instead of collapsing onto the chain's leftmost token.
	pos := w.fset.Position(calleeNamePos(call.Fun))
	st := site{File: relOr(w.absSource, pos.Filename), Line: pos.Line, Column: pos.Column}

	if res.isConversion {
		w.conv()
		return
	}

	callerRef := w.currentCaller()

	switch {
	case res.calleeFunc != nil && res.isInterface:
		// Dynamic dispatch to an interface method (callee method's declared
		// receiver type is an interface) — never statically resolvable.
		w.handleUnresolved(unresolvedItem{
			Site: st, Caller: callerRef, Category: "interface_dispatch",
			FunText: funText(w.fset, call.Fun), CalleePkg: res.calleePkg,
		})
	case res.calleeFunc != nil:
		if di, ok := w.byObj[res.calleeFunc]; ok {
			kind := "function"
			if res.hasReceiver {
				kind = "method"
			}
			if res.isGenericInst {
				kind = "generic_instantiation"
			}
			w.handleEdge(resolvedEdge{
				callerObj: w.curFuncObj,
				calleeObj: res.calleeFunc,
				callerRef: *callerRef,
				calleeRef: di.ref,
				site:      st,
				kind:      kind,
			})
		} else {
			// Non-XUI function (stdlib / external module).
			w.handleUnresolved(unresolvedItem{
				Site: st, Caller: callerRef, Category: "external",
				FunText: funText(w.fset, call.Fun), CalleePkg: res.calleePkg,
			})
		}
	case res.isBuiltin:
		w.handleUnresolved(unresolvedItem{
			Site: st, Caller: callerRef, Category: "builtin",
			FunText: funText(w.fset, call.Fun),
		})
	case res.isFuncValue:
		w.handleUnresolved(unresolvedItem{
			Site: st, Caller: callerRef, Category: "func_value",
			FunText: funText(w.fset, call.Fun),
		})
	default:
		w.handleUnresolved(unresolvedItem{
			Site: st, Caller: callerRef, Category: "other",
			FunText: funText(w.fset, call.Fun),
		})
	}
}

// currentCaller returns the declRef of the enclosing top-level FuncDecl, or a
// synthetic per-package "<package-init>" caller when there is none.
func (w *callWalker) currentCaller() *declRef {
	if w.curFuncRef != nil {
		r := *w.curFuncRef
		return &r
	}
	return &declRef{
		PackagePath: w.pkgPath,
		Receiver:    "",
		Name:        "<package-init>",
		Kind:        "init",
		File:        "",
		Line:        0,
		Column:      0,
	}
}

// resolution is the mechanical classification of a CallExpr.Fun.
type resolution struct {
	calleeFunc    *types.Func
	calleePkg     string
	hasReceiver   bool
	isGenericInst bool
	isConversion  bool
	isBuiltin     bool
	isInterface   bool
	isFuncValue   bool
}

// resolve classifies the Fun expression of a CallExpr via go/types object
// identity. It unwraps parentheses and explicit type-argument syntax and uses
// Info.Uses, Info.Selections and Info.Instances.
func resolve(info *types.Info, fun ast.Expr) resolution {
	var res resolution

	// A conversion is any CallExpr whose Fun is a TYPE expression — named or
	// unnamed (pointer, slice, map, chan, struct, func, or instantiated generic
	// type), e.g. T(x), pkg.T(x), (*T)(x), []T(x). It is NOT a function call and
	// is excluded from the call graph. info.Types[fun].IsType() is the
	// authoritative, mechanical detector (catches composite types the
	// *types.TypeName object lookup would miss).
	if tv, ok := info.Types[fun]; ok && tv.IsType() {
		res.isConversion = true
		return res
	}

	// Unwrap parentheses.
	base := unwrapParen(fun)
	// Unwrap explicit type-argument syntax (generic instantiation). The
	// instantiation is also recorded in Info.Instances; we check that below.
	base = unwrapParen(unwrapIndex(base))

	var instID *ast.Ident
	switch b := base.(type) {
	case *ast.Ident:
		instID = b
		res = classifyObj(info.Uses[b])
	case *ast.SelectorExpr:
		instID = b.Sel
		if sel := info.Selections[b]; sel != nil {
			res = classifySelection(sel)
		} else {
			// Package-qualified identifier (sel.X is a package name).
			res = classifyObj(info.Uses[b.Sel])
		}
	default:
		// Complex expression: call result, composite value, etc.
		res.isFuncValue = true
	}

	// Generic instantiation is signalled by Info.Instances on the callee ident
	// (covers both explicit type arguments and inferred instantiation).
	if instID != nil {
		if _, ok := info.Instances[instID]; ok {
			res.isGenericInst = true
		}
	}
	return res
}

// calleeNamePos returns the position of the callee NAME (the rightmost
// identifier of the call expression), unwrapping parentheses, explicit type
// arguments, and receiver chains. For a.B().C().D() it returns D's position;
// for f() it returns f's position; for pkg.F() it returns F's position.
func calleeNamePos(fun ast.Expr) token.Pos {
	base := unwrapIndex(unwrapParen(fun))
	switch b := base.(type) {
	case *ast.Ident:
		return b.Pos()
	case *ast.SelectorExpr:
		return b.Sel.Pos()
	}
	return fun.Pos()
}

func unwrapParen(e ast.Expr) ast.Expr {
	for {
		pe, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = pe.X
	}
}

func unwrapIndex(e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.IndexExpr:
		return x.X
	case *ast.IndexListExpr:
		return x.X
	}
	return e
}

func classifyObj(obj types.Object) resolution {
	var res resolution
	if obj == nil {
		res.isFuncValue = true
		return res
	}
	switch o := obj.(type) {
	case *types.Func:
		res.calleeFunc = o
		res.calleePkg = pkgPathOf(o.Pkg())
		if sig, ok := o.Type().(*types.Signature); ok && sig.Recv() != nil {
			res.hasReceiver = true
			if types.IsInterface(sig.Recv().Type()) {
				res.isInterface = true
			}
		}
	case *types.Builtin:
		res.isBuiltin = true
	case *types.TypeName:
		res.isConversion = true
	case *types.Var:
		res.isFuncValue = true
	default:
		res.isFuncValue = true
	}
	return res
}

func classifySelection(sel *types.Selection) resolution {
	var res resolution
	switch o := sel.Obj().(type) {
	case *types.Func:
		res.calleeFunc = o
		res.calleePkg = pkgPathOf(o.Pkg())
		if sig, ok := o.Type().(*types.Signature); ok && sig.Recv() != nil {
			res.hasReceiver = true
			if types.IsInterface(sig.Recv().Type()) {
				res.isInterface = true
			}
		}
	case *types.TypeName:
		res.isConversion = true
	case *types.Var:
		res.isFuncValue = true
	default:
		res.isFuncValue = true
	}
	return res
}

func pkgPathOf(p *types.Package) string {
	if p == nil {
		return ""
	}
	return p.Path()
}

// funText renders a verbatim source snippet of the Fun expression via go/format
// (AST-derived, mechanical; never a guess about the callee).
func funText(fset *token.FileSet, node ast.Node) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return ""
	}
	s := buf.String()
	if len(s) > 120 {
		s = s[:120] + "…"
	}
	return s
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

// ----------------------------- Grouping -----------------------------

func groupCallerToCallee(edges []resolvedEdge) []callerEntry {
	type cg struct {
		kind  string
		sites []site
	}
	byCaller := map[declRef]map[declRef]*cg{}
	for _, e := range edges {
		cm, ok := byCaller[e.callerRef]
		if !ok {
			cm = map[declRef]*cg{}
			byCaller[e.callerRef] = cm
		}
		g, ok := cm[e.calleeRef]
		if !ok {
			g = &cg{kind: e.kind}
			cm[e.calleeRef] = g
		}
		g.sites = append(g.sites, e.site)
	}
	out := make([]callerEntry, 0, len(byCaller))
	for cref, cm := range byCaller {
		callees := make([]calleeGroup, 0, len(cm))
		outgoing := 0
		for cref2, g := range cm {
			ss := sortedSites(g.sites)
			callees = append(callees, calleeGroup{Callee: cref2, Kind: g.kind, SiteCount: len(ss), Sites: ss})
			outgoing += len(ss)
		}
		sort.Slice(callees, func(i, j int) bool {
			if c := compareDeclRef(callees[i].Callee, callees[j].Callee); c != 0 {
				return c < 0
			}
			return callees[i].Kind < callees[j].Kind
		})
		out = append(out, callerEntry{Caller: cref, OutgoingCount: outgoing, Callees: callees})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return compareDeclRef(out[i].Caller, out[j].Caller) < 0
	})
	return out
}

func groupCalleeToCaller(edges []resolvedEdge) []calleeEntry {
	type cg struct{ sites []site }
	type entry struct {
		kind    string
		callers map[declRef]*cg
	}
	byCallee := map[declRef]*entry{}
	for _, e := range edges {
		en, ok := byCallee[e.calleeRef]
		if !ok {
			en = &entry{kind: e.kind, callers: map[declRef]*cg{}}
			byCallee[e.calleeRef] = en
		}
		g, ok := en.callers[e.callerRef]
		if !ok {
			g = &cg{}
			en.callers[e.callerRef] = g
		}
		g.sites = append(g.sites, e.site)
	}
	out := make([]calleeEntry, 0, len(byCallee))
	for cref, en := range byCallee {
		callers := make([]callerGroup, 0, len(en.callers))
		incoming := 0
		for cref2, g := range en.callers {
			ss := sortedSites(g.sites)
			callers = append(callers, callerGroup{Caller: cref2, SiteCount: len(ss), Sites: ss})
			incoming += len(ss)
		}
		sort.Slice(callers, func(i, j int) bool {
			return compareDeclRef(callers[i].Caller, callers[j].Caller) < 0
		})
		out = append(out, calleeEntry{Callee: cref, Kind: en.kind, IncomingCount: incoming, Callers: callers})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return compareDeclRef(out[i].Callee, out[j].Callee) < 0
	})
	return out
}

func sortedSites(s []site) []site {
	sort.SliceStable(s, func(i, j int) bool { return compareSite(s[i], s[j]) < 0 })
	return s
}

func compareDeclRef(a, b declRef) int {
	if a.PackagePath != b.PackagePath {
		if a.PackagePath < b.PackagePath {
			return -1
		}
		return 1
	}
	if a.Receiver != b.Receiver {
		if a.Receiver < b.Receiver {
			return -1
		}
		return 1
	}
	if a.Name != b.Name {
		if a.Name < b.Name {
			return -1
		}
		return 1
	}
	if a.Kind != b.Kind {
		if a.Kind < b.Kind {
			return -1
		}
		return 1
	}
	if a.File != b.File {
		if a.File < b.File {
			return -1
		}
		return 1
	}
	if a.Line != b.Line {
		if a.Line < b.Line {
			return -1
		}
		return 1
	}
	if a.Column != b.Column {
		if a.Column < b.Column {
			return -1
		}
		return 1
	}
	return 0
}

func compareSite(a, b site) int {
	if a.File != b.File {
		if a.File < b.File {
			return -1
		}
		return 1
	}
	if a.Line != b.Line {
		if a.Line < b.Line {
			return -1
		}
		return 1
	}
	if a.Column != b.Column {
		if a.Column < b.Column {
			return -1
		}
		return 1
	}
	return 0
}

func edgeKey(caller, callee declRef) string {
	return refKey(caller) + "\x01" + refKey(callee)
}

func refKey(r declRef) string {
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%d", r.PackagePath, r.Receiver, r.Name, r.Kind, r.Line, r.Column)
}

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}

// ----------------------------- Output -----------------------------

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type fullMeta struct {
	TaskID            string     `json:"task_id"`
	SourceBaseCommit  string     `json:"source_base_commit"`
	ModulePath        string     `json:"module_path"`
	GoDirective       string     `json:"go_directive"`
	Generator         string     `json:"generator"`
	ProdGoFileCount   int        `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string     `json:"prod_go_files_sha256"`
	PackageCount      int        `json:"package_count"`
	Packages          []string   `json:"packages"`
	DeclarationCount  int        `json:"declaration_count"`
	DeclarationModel  string     `json:"declaration_model"`
	DeclarationKey    string     `json:"declaration_key"`
	ResolutionModel   string     `json:"resolution_model"`
	Exclusions        exclusions `json:"exclusions"`
	CallerModel       string     `json:"caller_model"`
	CalleeKindModel   string     `json:"callee_kind_model"`
	UnresolvedModel   string     `json:"unresolved_model"`
}

// provenance is the compact, per-artifact provenance block (enough to verify
// each file independently; full models live in summary.json#meta).
type provenance struct {
	TaskID            string `json:"task_id"`
	SourceBaseCommit  string `json:"source_base_commit"`
	ModulePath        string `json:"module_path"`
	GoDirective       string `json:"go_directive"`
	Generator         string `json:"generator"`
	ProdGoFileCount   int    `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string `json:"prod_go_files_sha256"`
	PackageCount      int    `json:"package_count"`
}

type callerToCalleePayload struct {
	Provenance provenance    `json:"provenance"`
	MetaRef    string        `json:"meta_ref"`
	Callers    []callerEntry `json:"callers"`
}

type calleeToCallerPayload struct {
	Provenance provenance    `json:"provenance"`
	MetaRef    string        `json:"meta_ref"`
	Callees    []calleeEntry `json:"callees"`
}

type unresolvedPayload struct {
	Provenance      provenance       `json:"provenance"`
	MetaRef         string           `json:"meta_ref"`
	UnresolvedCount int              `json:"unresolved_count"`
	Items           []unresolvedItem `json:"items"`
}

type summaryPayload struct {
	Meta   fullMeta   `json:"meta"`
	Counts callCounts `json:"counts"`
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	// json.Encode already appends a trailing newline.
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
