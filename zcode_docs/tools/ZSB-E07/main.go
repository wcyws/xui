// Command ZSB-E07 indexes Go concurrency primitive facts (navigation only) for
// the XUI production module: `go` statements and their resolved callees,
// channel type/make/send/receive/close sites, select statements and cases, and
// sync WaitGroup/Mutex/RWMutex/Once/Cond plus sync/atomic method/function call
// sites, each with its enclosing top-level declaration.
//
// All resolution is by go/types OBJECT IDENTITY (Info.Uses / Info.Defs /
// Info.Selections), never text/name matching. Goroutine callees that are not a
// statically resolved named function or concrete method (function variables,
// method values, interface methods, func literals, indirect calls) are recorded
// in a SEPARATE goroutines_dynamic list instead of being guessed.
//
// This is a mechanical navigation index: no race, deadlock, ordering,
// correctness or performance judgments are made or implied.
//
// Provenance: the generator takes -source <checkout> and mandatory
// -source-commit <sha> and BEFORE any analysis verifies the checkout is a git
// work tree whose HEAD exactly equals the declared commit and whose working
// tree is clean. On any mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <concurrency_index.json>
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

const generatorPath = "zcode_docs/tools/ZSB-E07"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e07:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	out := flag.String("out", "", "output JSON artifact path (required)")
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
	// guarantees equals the commit blobs). Inputs per the task package:
	// git-tracked production Go files plus go.mod/go.sum.
	prodFiles, generatedCount, err := productionFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}
	prodFilesSHA, err := hashProdFiles(absSource, prodFiles)
	if err != nil {
		return err
	}
	goModSHA, err := hashFile(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("read go.mod for hash: %w", err)
	}
	goSumSHA, err := hashFile(filepath.Join(absSource, "go.sum"))
	if err != nil {
		return fmt.Errorf("read go.sum for hash: %w", err)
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

	// --- Build the concurrency fact index (type-resolved counts).
	index, err := buildIndex(xui, absSource)
	if err != nil {
		return err
	}

	// --- Independent syntax-only (AST) counts for reconciliation.
	astCounts, err := astSyntaxCounts(absSource, prodFiles)
	if err != nil {
		return fmt.Errorf("ast syntax counts: %w", err)
	}
	recon, ok := reconcile(astCounts, index)
	if !ok {
		return fmt.Errorf("AST vs type-resolved count mismatch (stop, no artifact): %s", reconString(recon))
	}

	// --- Emit JSON artifact.
	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	meta := metaBlock{
		TaskID:            "ZSB-E07",
		SourceBaseCommit:  *sourceCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   len(prodFiles),
		ProdGoFilesSHA256: prodFilesSHA,
		GoModSHA256:       goModSHA,
		GoSumSHA256:       goSumSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		Counts:            index.counts(),
		ASTReconcile:      recon,
		FactModel: "mechanical navigation facts only: go statements and resolved callees, " +
			"channel type/make/send/receive/close sites, select statements and cases, and " +
			"sync WaitGroup/Mutex/RWMutex/Once/Cond plus sync/atomic call sites, each with " +
			"its enclosing top-level declaration; no race, deadlock, ordering, correctness " +
			"or performance judgments",
		ResolutionModel: "all resolution is by go/types object identity (Info.Uses for identifiers, " +
			"Info.Selections for fields/methods, Info.Defs for declarations); goroutine callees " +
			"that do not resolve to a named function object or a concrete method selection are " +
			"recorded in goroutines_dynamic with their mechanical callee_kind and never guessed",
		DynamicModel: "goroutines_dynamic lists every go statement whose callee is dynamic or " +
			"unresolved to a named object: func_literal, function_variable, method_value, " +
			"interface_method, function_field, package_var_function, indirect; " +
			"resolved + dynamic always equals the total go statement count",
		Exclusions: exclusions{
			TestFiles: "*_test.go",
			Vendor:    "vendor/",
			Sidecar:   "zcode_docs/",
			Generated: "files whose header comment block contains a line matching " +
				fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount),
		},
		SyncTypes: map[string][]string{
			"sync":        {"WaitGroup", "Mutex", "RWMutex", "Once", "Cond"},
			"sync/atomic": {"Int32", "Int64", "Uint32", "Uint64", "Uintptr", "Bool", "Pointer", "Value"},
		},
	}

	artifact := artifactBlock{
		Meta:              meta,
		Goroutines:        index.Goroutines,
		GoroutinesDynamic: index.GoroutinesDynamic,
		ChanTypeSites:     index.ChanTypeSites,
		ChanMakes:         index.ChanMakes,
		ChanSends:         index.ChanSends,
		ChanReceives:      index.ChanReceives,
		ChanCloses:        index.ChanCloses,
		Selects:           index.Selects,
		SyncCalls:         index.SyncCalls,
		AtomicCalls:       index.AtomicCalls,
	}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	fmt.Printf("zsb-e07: %d packages, %d go statements (%d resolved, %d dynamic), "+
		"%d chan type sites, %d make, %d send, %d receive, %d close, %d selects/%d cases, "+
		"%d sync calls, %d atomic calls -> %s (sha256 %s)\n",
		len(pkgPaths), meta.Counts.GoStatementCount,
		meta.Counts.GoroutineResolvedCount, meta.Counts.GoroutineDynamicCount,
		meta.Counts.ChanTypeSiteCount, meta.Counts.ChanMakeCount, meta.Counts.ChanSendCount,
		meta.Counts.ChanReceiveCount, meta.Counts.ChanCloseCount,
		meta.Counts.SelectStatementCount, meta.Counts.SelectCaseCount,
		meta.Counts.SyncCallCount, meta.Counts.AtomicCallCount, *out, jsonSum)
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
		sum, err := hashFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", p, err)
		}
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(sum)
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

// ----------------------------- Fact model -----------------------------

type declKey struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
}

type pos struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

func (p pos) sortKey() (string, int, int) { return p.File, p.Line, p.Column }

type funcLitPos struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// exprRef describes an operand expression (typically a channel or a sync
// primitive receiver) mechanically: how it was written (ident/selector/other),
// which object (if any) it resolves to by go/types identity, the scope of that
// object, and the operand's type string.
type exprRef struct {
	Expr   string  `json:"expr"`   // ident | selector | other
	Object *string `json:"object"` // stable object key or null
	Scope  string  `json:"scope"`  // package | local | field | method_result | func_result | unresolved_expr
	Type   string  `json:"type"`
}

type goroutineFact struct {
	Position     pos         `json:"position"`
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
	CalleeKind   string      `json:"callee_kind"` // resolved: function | method
	Callee       string      `json:"callee"`
	RecvType     string      `json:"recv_type"`
}

type goroutineDynamicFact struct {
	Position     pos         `json:"position"`
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
	CalleeKind   string      `json:"callee_kind"`
	Detail       string      `json:"detail"`
}

type chanTypeFact struct {
	Position  pos     `json:"position"`
	Direction string  `json:"direction"` // bidir | send_only | recv_only
	ChanType  string  `json:"chan_type"`
	Context   string  `json:"context"` // make_arg | param | result | receiver | var | field | typespec | composite | other
	Enclosing declKey `json:"enclosing"`
}

type chanMakeFact struct {
	Position     pos         `json:"position"`
	ChanType     string      `json:"chan_type"`
	Capacity     string      `json:"capacity"` // absent | int_literal | expression
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
}

type chanSendFact struct {
	Position     pos         `json:"position"`
	Channel      exprRef     `json:"channel"`
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
}

type chanReceiveFact struct {
	Position     pos         `json:"position"`
	Form         string      `json:"form"` // statement | assignment | select_case | range | expression
	Channel      exprRef     `json:"channel"`
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
}

type chanCloseFact struct {
	Position     pos         `json:"position"`
	Channel      exprRef     `json:"channel"`
	Deferred     bool        `json:"deferred"`
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
}

type selectCase struct {
	Index    int     `json:"index"`
	Kind     string  `json:"kind"` // send | receive | default
	Position pos     `json:"position"`
	Channel  exprRef `json:"channel"`
}

type selectFact struct {
	Position     pos          `json:"position"`
	CaseCount    int          `json:"case_count"`
	Cases        []selectCase `json:"cases"`
	Enclosing    declKey      `json:"enclosing"`
	InnerFuncLit *funcLitPos  `json:"inner_func_lit"`
}

type primCall struct {
	Position     pos         `json:"position"`
	CallKind     string      `json:"call_kind"` // method | package_function
	Primitive    string      `json:"primitive"` // WaitGroup | Mutex | ... | atomic
	Operation    string      `json:"operation"`
	Callee       string      `json:"callee"` // e.g. sync.Once.Do, sync/atomic.Uint64.Add
	Receiver     exprRef     `json:"receiver"`
	Enclosing    declKey     `json:"enclosing"`
	InnerFuncLit *funcLitPos `json:"inner_func_lit"`
}

type factIndex struct {
	Goroutines        []goroutineFact        `json:"-"`
	GoroutinesDynamic []goroutineDynamicFact `json:"-"`
	ChanTypeSites     []chanTypeFact         `json:"-"`
	ChanMakes         []chanMakeFact         `json:"-"`
	ChanSends         []chanSendFact         `json:"-"`
	ChanReceives      []chanReceiveFact      `json:"-"`
	ChanCloses        []chanCloseFact        `json:"-"`
	Selects           []selectFact           `json:"-"`
	SyncCalls         []primCall             `json:"-"`
	AtomicCalls       []primCall             `json:"-"`
}

type countsBlock struct {
	GoStatementCount       int `json:"go_statement_count"`
	GoroutineResolvedCount int `json:"goroutine_resolved_count"`
	GoroutineDynamicCount  int `json:"goroutine_dynamic_count"`
	ChanTypeSiteCount      int `json:"chan_type_site_count"`
	ChanMakeCount          int `json:"chan_make_count"`
	ChanSendCount          int `json:"chan_send_count"`
	ChanReceiveCount       int `json:"chan_receive_count"`
	ChanCloseCount         int `json:"chan_close_count"`
	SelectStatementCount   int `json:"select_statement_count"`
	SelectCaseCount        int `json:"select_case_count"`
	SyncCallCount          int `json:"sync_call_count"`
	AtomicCallCount        int `json:"atomic_call_count"`
}

func (f *factIndex) counts() countsBlock {
	selectCases := 0
	for _, s := range f.Selects {
		selectCases += len(s.Cases)
	}
	return countsBlock{
		GoStatementCount:       len(f.Goroutines) + len(f.GoroutinesDynamic),
		GoroutineResolvedCount: len(f.Goroutines),
		GoroutineDynamicCount:  len(f.GoroutinesDynamic),
		ChanTypeSiteCount:      len(f.ChanTypeSites),
		ChanMakeCount:          len(f.ChanMakes),
		ChanSendCount:          len(f.ChanSends),
		ChanReceiveCount:       len(f.ChanReceives),
		ChanCloseCount:         len(f.ChanCloses),
		SelectStatementCount:   len(f.Selects),
		SelectCaseCount:        selectCases,
		SyncCallCount:          len(f.SyncCalls),
		AtomicCallCount:        len(f.AtomicCalls),
	}
}

// ----------------------------- Index building -----------------------------

func buildIndex(pkgs []*packages.Package, absSource string) (*factIndex, error) {
	// All fact slices start non-nil so empty sets marshal as [], never null.
	idx := &factIndex{
		Goroutines:        []goroutineFact{},
		GoroutinesDynamic: []goroutineDynamicFact{},
		ChanTypeSites:     []chanTypeFact{},
		ChanMakes:         []chanMakeFact{},
		ChanSends:         []chanSendFact{},
		ChanReceives:      []chanReceiveFact{},
		ChanCloses:        []chanCloseFact{},
		Selects:           []selectFact{},
		SyncCalls:         []primCall{},
		AtomicCalls:       []primCall{},
	}
	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProdFile(absSource, fname) {
				continue
			}
			for _, d := range file.Decls {
				key, ok := declKeyFor(p, info, fset, d)
				if !ok {
					continue
				}
				w := &factWalker{
					pkg:  p,
					info: info,
					fset: fset,
					abs:  absSource,
					cur:  key,
					idx:  idx,
				}
				ast.Walk(w, d)
			}
		}
	}

	sortFacts(idx)
	return idx, nil
}

// declKeyFor returns the stable enclosing top-level declaration key for a
// package-level decl (methods get their base receiver type name).
func declKeyFor(p *packages.Package, info *types.Info, fset *token.FileSet, d ast.Decl) (declKey, bool) {
	switch dd := d.(type) {
	case *ast.FuncDecl:
		kind := "func"
		receiver := ""
		if dd.Recv != nil && len(dd.Recv.List) > 0 {
			kind = "method"
			receiver = receiverBaseName(dd.Recv.List[0].Type)
		}
		if info.Defs[dd.Name] == nil {
			return declKey{}, false
		}
		return declKey{PackagePath: p.PkgPath, Receiver: receiver, Name: dd.Name.Name, Kind: kind}, true
	case *ast.GenDecl:
		var names []string
		kind := "var"
		switch dd.Tok {
		case token.CONST:
			kind = "const"
		case token.TYPE:
			kind = "type"
		case token.VAR:
			kind = "var"
		default:
			return declKey{}, false
		}
		for _, spec := range dd.Specs {
			switch sp := spec.(type) {
			case *ast.TypeSpec:
				names = append(names, sp.Name.Name)
			case *ast.ValueSpec:
				for _, n := range sp.Names {
					names = append(names, n.Name)
				}
			}
		}
		if len(names) == 0 {
			return declKey{}, false
		}
		sort.Strings(names)
		return declKey{PackagePath: p.PkgPath, Receiver: "", Name: strings.Join(names, ","), Kind: kind}, true
	}
	return declKey{}, false
}

// factWalker walks one top-level declaration recording concurrency facts.
// The stack holds ancestors of the node currently being handled.
type factWalker struct {
	pkg   *packages.Package
	info  *types.Info
	fset  *token.FileSet
	abs   string
	cur   declKey
	idx   *factIndex
	stack []ast.Node
}

func (w *factWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	w.handle(node)
	w.stack = append(w.stack, node)
	return w
}

func (w *factWalker) handle(node ast.Node) {
	switch n := node.(type) {
	case *ast.GoStmt:
		w.handleGo(n)
	case *ast.ChanType:
		w.handleChanType(n)
	case *ast.CallExpr:
		w.handleCall(n)
	case *ast.SendStmt:
		w.handleSend(n)
	case *ast.UnaryExpr:
		if n.Op == token.ARROW {
			w.handleReceive(n)
		}
	case *ast.RangeStmt:
		w.handleRange(n)
	case *ast.SelectStmt:
		w.handleSelect(n)
	}
}

// parent returns the immediate ancestor of the node being handled.
func (w *factWalker) parent() ast.Node {
	if len(w.stack) == 0 {
		return nil
	}
	return w.stack[len(w.stack)-1]
}

// ancestor finds the nearest ancestor satisfying pred.
func (w *factWalker) ancestor(pred func(ast.Node) bool) ast.Node {
	for i := len(w.stack) - 1; i >= 0; i-- {
		if pred(w.stack[i]) {
			return w.stack[i]
		}
	}
	return nil
}

func (w *factWalker) pos(p token.Pos) pos {
	fp := w.fset.Position(p)
	return pos{File: relOr(w.abs, fp.Filename), Line: fp.Line, Column: fp.Column}
}

func (w *factWalker) innerFuncLit() *funcLitPos {
	if lit := w.ancestor(func(n ast.Node) bool { _, ok := n.(*ast.FuncLit); return ok }); lit != nil {
		l := lit.(*ast.FuncLit)
		fp := w.fset.Position(l.Pos())
		return &funcLitPos{File: relOr(w.abs, fp.Filename), Line: fp.Line, Column: fp.Column}
	}
	return nil
}

func (w *factWalker) typeString(e ast.Expr) string {
	if t := w.info.TypeOf(e); t != nil {
		return t.String()
	}
	return ""
}

// ----------------------------- goroutines -----------------------------

func (w *factWalker) handleGo(gs *ast.GoStmt) {
	fact := goroutineFact{Position: w.pos(gs.Pos()), Enclosing: w.cur, InnerFuncLit: w.innerFuncLit()}
	dyn := goroutineDynamicFact{Position: fact.Position, Enclosing: w.cur, InnerFuncLit: fact.InnerFuncLit}

	fun := stripParens(gs.Call.Fun)
	switch callee := fun.(type) {
	case *ast.Ident:
		obj := w.info.Uses[callee]
		switch o := obj.(type) {
		case *types.Func:
			fact.CalleeKind = "function"
			fact.Callee = objectKey(o)
			w.idx.Goroutines = append(w.idx.Goroutines, fact)
			return
		case *types.Var:
			dyn.CalleeKind = "function_variable"
			dyn.Detail = fmt.Sprintf("callee identifier %q resolves to a %s variable of func type %s",
				callee.Name, varScopeWord(o), o.Type().String())
		case *types.Builtin:
			dyn.CalleeKind = "builtin"
			dyn.Detail = fmt.Sprintf("callee identifier %q resolves to builtin %q", callee.Name, o.Name())
		default:
			dyn.CalleeKind = "unresolved"
			dyn.Detail = fmt.Sprintf("callee identifier %q has no go/types object in Info.Uses", callee.Name)
		}
	case *ast.FuncLit:
		dyn.CalleeKind = "func_literal"
		fp := w.fset.Position(callee.Pos())
		dyn.Detail = fmt.Sprintf("callee is the immediately-invoked func literal at %s:%d:%d",
			relOr(w.abs, fp.Filename), fp.Line, fp.Column)
	case *ast.SelectorExpr:
		if sel := w.info.Selections[callee]; sel != nil {
			if fn, ok := sel.Obj().(*types.Func); ok && sel.Kind() == types.MethodVal {
				if isInterfaceSelection(sel) {
					dyn.CalleeKind = "interface_method"
					dyn.Detail = fmt.Sprintf("callee is interface method %s.%s (dynamic dispatch)",
						recvBaseString(fn), fn.Name())
				} else {
					fact.CalleeKind = "method"
					fact.Callee = objectKey(fn)
					fact.RecvType = recvBaseString(fn)
					w.idx.Goroutines = append(w.idx.Goroutines, fact)
					return
				}
			} else if f, ok := sel.Obj().(*types.Var); ok && sel.Kind() == types.FieldVal {
				dyn.CalleeKind = "function_field"
				dyn.Detail = fmt.Sprintf("callee is struct field %s of func type %s", f.Name(), f.Type().String())
			} else {
				dyn.CalleeKind = "selector_other"
				dyn.Detail = fmt.Sprintf("callee selector resolves to %s selection", selectionKindString(sel))
			}
		} else if o := w.info.Uses[callee.Sel]; o != nil {
			switch ov := o.(type) {
			case *types.Func:
				fact.CalleeKind = "function"
				fact.Callee = objectKey(ov)
				w.idx.Goroutines = append(w.idx.Goroutines, fact)
				return
			case *types.Var:
				dyn.CalleeKind = "package_var_function"
				dyn.Detail = fmt.Sprintf("callee is package-level func-typed variable %s", objectKey(ov))
			default:
				dyn.CalleeKind = "selector_other"
				dyn.Detail = fmt.Sprintf("callee qualified identifier resolves to %s %s", objectKindWord(o), objectKey(o))
			}
		} else {
			dyn.CalleeKind = "unresolved"
			dyn.Detail = "callee selector has no go/types object in Info.Uses/Info.Selections"
		}
	default:
		dyn.CalleeKind = "indirect"
		dyn.Detail = fmt.Sprintf("callee is a %s expression (indirect call)", nodeKindString(fun))
	}
	w.idx.GoroutinesDynamic = append(w.idx.GoroutinesDynamic, dyn)
}

// ----------------------------- channels -----------------------------

func (w *factWalker) handleChanType(ct *ast.ChanType) {
	dir := "bidir"
	switch {
	case ct.Dir == ast.SEND:
		dir = "send_only"
	case ct.Dir == ast.RECV:
		dir = "recv_only"
	}
	w.idx.ChanTypeSites = append(w.idx.ChanTypeSites, chanTypeFact{
		Position:  w.pos(ct.Pos()),
		Direction: dir,
		ChanType:  w.typeString(ct),
		Context:   w.chanTypeContext(ct),
		Enclosing: w.cur,
	})
}

// chanTypeContext classifies where a channel type occurs, mechanically from
// the ancestor chain.
func (w *factWalker) chanTypeContext(ct *ast.ChanType) string {
	switch p := w.parent().(type) {
	case *ast.CallExpr:
		if len(p.Args) > 0 && p.Args[0] == ast.Expr(ct) && isMakeFun(p, w.info) {
			return "make_arg"
		}
	case *ast.Field:
		if fl, ok := w.ancestorAt(1).(*ast.FieldList); ok {
			switch owner := w.ancestorAt(2).(type) {
			case *ast.FuncType:
				if owner.Params == fl {
					return "param"
				}
				if owner.Results == fl {
					return "result"
				}
			case *ast.FuncDecl:
				if owner.Recv == fl {
					return "receiver"
				}
			case *ast.StructType:
				if owner.Fields == fl {
					return "field"
				}
			case *ast.InterfaceType:
				return "interface"
			}
		}
	case *ast.TypeSpec:
		return "typespec"
	case *ast.ValueSpec:
		return "var"
	case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.StarExpr, *ast.Ellipsis,
		*ast.IndexExpr, *ast.IndexListExpr, *ast.ParenExpr:
		return "composite"
	}
	return "other"
}

// ancestorAt returns the ancestor k levels above the node being handled.
func (w *factWalker) ancestorAt(k int) ast.Node {
	idx := len(w.stack) - 1 - k
	if idx < 0 {
		return nil
	}
	return w.stack[idx]
}

func (w *factWalker) handleSend(ss *ast.SendStmt) {
	w.idx.ChanSends = append(w.idx.ChanSends, chanSendFact{
		Position:     w.pos(ss.Pos()),
		Channel:      w.describeExpr(ss.Chan),
		Enclosing:    w.cur,
		InnerFuncLit: w.innerFuncLit(),
	})
}

func (w *factWalker) handleReceive(ue *ast.UnaryExpr) {
	form := "expression"
	switch w.parent().(type) {
	case *ast.ExprStmt:
		form = "statement"
		if cl := w.ancestor(func(n ast.Node) bool { _, ok := n.(*ast.CommClause); return ok }); cl != nil {
			form = "select_case"
		}
	case *ast.AssignStmt:
		form = "assignment"
		if cl := w.ancestor(func(n ast.Node) bool { _, ok := n.(*ast.CommClause); return ok }); cl != nil {
			form = "select_case"
		}
	case *ast.CommClause:
		form = "select_case"
	}
	w.idx.ChanReceives = append(w.idx.ChanReceives, chanReceiveFact{
		Position:     w.pos(ue.OpPos),
		Form:         form,
		Channel:      w.describeExpr(ue.X),
		Enclosing:    w.cur,
		InnerFuncLit: w.innerFuncLit(),
	})
}

// handleRange records `for ... range ch` as a channel receive (form "range")
// when the range operand's type is a channel.
func (w *factWalker) handleRange(rs *ast.RangeStmt) {
	if rs.X == nil {
		return
	}
	if t, ok := w.info.TypeOf(rs.X).Underlying().(*types.Chan); ok && t != nil {
		w.idx.ChanReceives = append(w.idx.ChanReceives, chanReceiveFact{
			Position:     w.pos(rs.X.Pos()),
			Form:         "range",
			Channel:      w.describeExpr(rs.X),
			Enclosing:    w.cur,
			InnerFuncLit: w.innerFuncLit(),
		})
	}
}

func (w *factWalker) handleCall(call *ast.CallExpr) {
	// close(ch)
	if fun, ok := stripParens(call.Fun).(*ast.Ident); ok {
		if b, ok := w.info.Uses[fun].(*types.Builtin); ok && b.Name() == "close" && len(call.Args) == 1 {
			w.idx.ChanCloses = append(w.idx.ChanCloses, chanCloseFact{
				Position:     w.pos(fun.Pos()),
				Channel:      w.describeExpr(call.Args[0]),
				Deferred:     w.parent() != nil && isDeferCall(w.parent(), call),
				Enclosing:    w.cur,
				InnerFuncLit: w.innerFuncLit(),
			})
			return
		}
		// make(chan T[, cap]) — count the site, no duplicates with chan-type walk.
		if b, ok := w.info.Uses[fun].(*types.Builtin); ok && b.Name() == "make" && len(call.Args) >= 1 {
			if ct, ok := w.info.TypeOf(call.Args[0]).Underlying().(*types.Chan); ok && ct != nil {
				capacity := "expression"
				if len(call.Args) < 2 {
					capacity = "absent"
				} else if lit, ok := call.Args[1].(*ast.BasicLit); ok && lit.Kind == token.INT {
					capacity = "int_literal"
				}
				w.idx.ChanMakes = append(w.idx.ChanMakes, chanMakeFact{
					Position:     w.pos(fun.Pos()),
					ChanType:     ct.String(),
					Capacity:     capacity,
					Enclosing:    w.cur,
					InnerFuncLit: w.innerFuncLit(),
				})
			}
		}
		return
	}
	// sync / sync-atomic method calls (object identity via Info.Selections).
	sel, ok := stripParens(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return
	}
	if selection := w.info.Selections[sel]; selection != nil {
		fn, ok := selection.Obj().(*types.Func)
		if !ok || selection.Kind() != types.MethodVal {
			return
		}
		recv := fn.Type().(*types.Signature).Recv()
		if recv == nil {
			return
		}
		base := stripPointerNamed(recv.Type())
		if base == nil || base.Obj().Pkg() == nil {
			return
		}
		pkgPath := base.Obj().Pkg().Path()
		typeName := base.Obj().Name()
		fl := w.fset.Position(sel.Sel.Pos())
		switch pkgPath {
		case "sync":
			if !syncTypeNames[typeName] {
				return
			}
			w.idx.SyncCalls = append(w.idx.SyncCalls, primCall{
				Position:     pos{File: relOr(w.abs, fl.Filename), Line: fl.Line, Column: fl.Column},
				CallKind:     "method",
				Primitive:    typeName,
				Operation:    fn.Name(),
				Callee:       "sync." + typeName + "." + fn.Name(),
				Receiver:     w.describeExpr(sel.X),
				Enclosing:    w.cur,
				InnerFuncLit: w.innerFuncLit(),
			})
		case "sync/atomic":
			if !atomicTypeNames[typeName] {
				return
			}
			w.idx.AtomicCalls = append(w.idx.AtomicCalls, primCall{
				Position:     pos{File: relOr(w.abs, fl.Filename), Line: fl.Line, Column: fl.Column},
				CallKind:     "method",
				Primitive:    "atomic." + typeName,
				Operation:    fn.Name(),
				Callee:       "sync/atomic." + typeName + "." + fn.Name(),
				Receiver:     w.describeExpr(sel.X),
				Enclosing:    w.cur,
				InnerFuncLit: w.innerFuncLit(),
			})
		}
		return
	}
	// sync/atomic package functions (e.g. atomic.AddInt64) — qualified
	// identifier resolved by object identity, never by name alone.
	if selIdent, okIdent := sel.X.(*ast.Ident); okIdent {
		if pkgName, ok := w.info.Uses[selIdent].(*types.PkgName); ok && pkgName.Imported().Path() == "sync/atomic" {
			if fn, ok := w.info.Uses[sel.Sel].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == "sync/atomic" {
				fl := w.fset.Position(sel.Sel.Pos())
				argRef := exprRef{Expr: "other", Scope: "unresolved_expr"}
				if len(call.Args) > 0 {
					argRef = w.describeExpr(call.Args[0])
					argRef.Type = ""
				}
				w.idx.AtomicCalls = append(w.idx.AtomicCalls, primCall{
					Position:     pos{File: relOr(w.abs, fl.Filename), Line: fl.Line, Column: fl.Column},
					CallKind:     "package_function",
					Primitive:    "atomic",
					Operation:    fn.Name(),
					Callee:       "sync/atomic." + fn.Name(),
					Receiver:     argRef,
					Enclosing:    w.cur,
					InnerFuncLit: w.innerFuncLit(),
				})
			}
		}
	}
}

// ----------------------------- selects -----------------------------

func (w *factWalker) handleSelect(ss *ast.SelectStmt) {
	fact := selectFact{
		Position:     w.pos(ss.Pos()),
		Enclosing:    w.cur,
		InnerFuncLit: w.innerFuncLit(),
		Cases:        []selectCase{},
	}
	for i, stmt := range ss.Body.List {
		cl, ok := stmt.(*ast.CommClause)
		if !ok {
			continue
		}
		sc := selectCase{Index: i, Position: w.pos(cl.Pos()), Channel: exprRef{Expr: "other", Scope: "unresolved_expr"}}
		switch comm := cl.Comm.(type) {
		case nil:
			sc.Kind = "default"
		case *ast.SendStmt:
			sc.Kind = "send"
			sc.Channel = w.describeExpr(comm.Chan)
		case *ast.ExprStmt:
			if ue, ok := comm.X.(*ast.UnaryExpr); ok && ue.Op == token.ARROW {
				sc.Kind = "receive"
				sc.Channel = w.describeExpr(ue.X)
			} else {
				sc.Kind = "other"
			}
		case *ast.AssignStmt:
			if len(comm.Rhs) == 1 {
				if ue, ok := comm.Rhs[0].(*ast.UnaryExpr); ok && ue.Op == token.ARROW {
					sc.Kind = "receive"
					sc.Channel = w.describeExpr(ue.X)
				} else {
					sc.Kind = "other"
				}
			} else {
				sc.Kind = "other"
			}
		default:
			sc.Kind = "other"
		}
		fact.Cases = append(fact.Cases, sc)
	}
	fact.CaseCount = len(fact.Cases)
	w.idx.Selects = append(w.idx.Selects, fact)
}

// ----------------------------- expression reference -----------------------------

// describeExpr mechanically describes an operand expression (typically a
// channel): how it is written and, when it resolves by go/types object
// identity, the stable key and scope of that object. Never guesses.
func (w *factWalker) describeExpr(e ast.Expr) exprRef {
	ref := exprRef{Expr: "other", Scope: "unresolved_expr", Type: w.typeString(e)}
	switch x := stripParens(e).(type) {
	case *ast.Ident:
		ref.Expr = "ident"
		switch o := w.info.Uses[x].(type) {
		case *types.Var:
			if o.Pkg() != nil && o.Parent() != nil && o.Parent() == o.Pkg().Scope() {
				ref.Scope = "package"
				key := objectKey(o)
				ref.Object = &key
			} else if o.IsField() {
				ref.Scope = "field"
				key := objectKey(o)
				ref.Object = &key
			} else {
				ref.Scope = "local"
				key := x.Name
				ref.Object = &key
			}
		case *types.Func:
			ref.Scope = "func_result"
			key := objectKey(o)
			ref.Object = &key
		}
	case *ast.SelectorExpr:
		ref.Expr = "selector"
		if sel := w.info.Selections[x]; sel != nil {
			switch sel.Kind() {
			case types.FieldVal:
				if f, ok := sel.Obj().(*types.Var); ok {
					ref.Scope = "field"
					key := stripPointerString(sel.Recv()) + "." + f.Name()
					ref.Object = &key
				}
			case types.MethodVal:
				if fn, ok := sel.Obj().(*types.Func); ok {
					ref.Scope = "method_result"
					key := objectKey(fn)
					ref.Object = &key
				}
			}
			return ref
		}
		if o := w.info.Uses[x.Sel]; o != nil {
			if xid, okIdent := x.X.(*ast.Ident); okIdent {
				if pn, ok := w.info.Uses[xid].(*types.PkgName); ok {
					switch ov := o.(type) {
					case *types.Var:
						ref.Scope = "package"
						key := pn.Imported().Path() + "." + ov.Name()
						ref.Object = &key
					case *types.Func:
						ref.Scope = "func_result"
						key := pn.Imported().Path() + "." + ov.Name()
						ref.Object = &key
					}
				}
			}
		}
	}
	return ref
}

// ----------------------------- helpers -----------------------------

var syncTypeNames = map[string]bool{
	"WaitGroup": true, "Mutex": true, "RWMutex": true, "Once": true, "Cond": true,
}

var atomicTypeNames = map[string]bool{
	"Int32": true, "Int64": true, "Uint32": true, "Uint64": true, "Uintptr": true,
	"Bool": true, "Pointer": true, "Value": true,
}

func stripParens(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

func isMakeFun(call *ast.CallExpr, info *types.Info) bool {
	if fun, ok := stripParens(call.Fun).(*ast.Ident); ok {
		if b, ok := info.Uses[fun].(*types.Builtin); ok && b.Name() == "make" {
			return true
		}
	}
	return false
}

func isDeferCall(parent ast.Node, call *ast.CallExpr) bool {
	ds, ok := parent.(*ast.DeferStmt)
	return ok && ds.Call == call
}

// objectKey returns the stable fq key of a package-level object:
// "<pkg path>.<name>" (empty string when the object has no package).
func objectKey(o types.Object) string {
	if o.Pkg() == nil {
		return o.Name()
	}
	return o.Pkg().Path() + "." + o.Name()
}

// stripPointerNamed strips pointers and returns the *types.Named base, if any.
func stripPointerNamed(t types.Type) *types.Named {
	for {
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
			continue
		}
		n, ok := t.(*types.Named)
		if !ok {
			return nil
		}
		return n
	}
}

func stripPointerString(t types.Type) string {
	if n := stripPointerNamed(t); n != nil {
		return n.Obj().Pkg().Path() + "." + n.Obj().Name()
	}
	return t.String()
}

// isInterfaceSelection reports whether a method selection dispatches through an
// interface (dynamic target).
func isInterfaceSelection(sel *types.Selection) bool {
	if fn, ok := sel.Obj().(*types.Func); ok {
		recv := fn.Type().(*types.Signature).Recv()
		if recv == nil {
			return false
		}
		t := recv.Type()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		_, isIface := t.Underlying().(*types.Interface)
		return isIface
	}
	return false
}

// recvBaseString returns "<pkg>.<RecvBaseTypeName>" for a method's receiver.
func recvBaseString(fn *types.Func) string {
	recv := fn.Type().(*types.Signature).Recv()
	if recv == nil {
		return ""
	}
	return stripPointerString(recv.Type())
}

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

func varScopeWord(v *types.Var) string {
	if v.Pkg() != nil && v.Parent() != nil && v.Parent() == v.Pkg().Scope() {
		return "package-level"
	}
	if v.IsField() {
		return "struct-field"
	}
	return "local"
}

func selectionKindString(sel *types.Selection) string {
	switch sel.Kind() {
	case types.FieldVal:
		return "field"
	case types.MethodVal:
		return "method-value"
	case types.MethodExpr:
		return "method-expression"
	}
	return "unknown"
}

func objectKindWord(o types.Object) string {
	if o == nil {
		return "nil"
	}
	switch o.(type) {
	case *types.Func:
		return "func"
	case *types.Var:
		return "var"
	case *types.TypeName:
		return "type"
	case *types.Const:
		return "const"
	}
	return o.Type().String()
}

func nodeKindString(n ast.Node) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
}

func isProdFile(absSource, absFile string) bool {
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

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}

// ----------------------------- Sorting -----------------------------

func sortFacts(idx *factIndex) {
	sort.Slice(idx.Goroutines, func(i, j int) bool {
		a, b := idx.Goroutines[i], idx.Goroutines[j]
		f, l, c := a.Position.sortKey()
		bf, bl, bc := b.Position.sortKey()
		if f != bf {
			return f < bf
		}
		if l != bl {
			return l < bl
		}
		if c != bc {
			return c < bc
		}
		return a.Callee < b.Callee
	})
	sort.Slice(idx.GoroutinesDynamic, func(i, j int) bool {
		a, b := idx.GoroutinesDynamic[i], idx.GoroutinesDynamic[j]
		f, l, c := a.Position.sortKey()
		bf, bl, bc := b.Position.sortKey()
		if f != bf {
			return f < bf
		}
		if l != bl {
			return l < bl
		}
		if c != bc {
			return c < bc
		}
		return a.CalleeKind < b.CalleeKind
	})
	sort.Slice(idx.ChanTypeSites, func(i, j int) bool {
		a, b := idx.ChanTypeSites[i], idx.ChanTypeSites[j]
		f, l, c := a.Position.sortKey()
		bf, bl, bc := b.Position.sortKey()
		if f != bf {
			return f < bf
		}
		if l != bl {
			return l < bl
		}
		if c != bc {
			return c < bc
		}
		return a.Context < b.Context
	})
	sort.Slice(idx.ChanMakes, func(i, j int) bool { return lessPos(idx.ChanMakes[i].Position, idx.ChanMakes[j].Position) })
	sort.Slice(idx.ChanSends, func(i, j int) bool { return lessPos(idx.ChanSends[i].Position, idx.ChanSends[j].Position) })
	sort.Slice(idx.ChanReceives, func(i, j int) bool { return lessPos(idx.ChanReceives[i].Position, idx.ChanReceives[j].Position) })
	sort.Slice(idx.ChanCloses, func(i, j int) bool { return lessPos(idx.ChanCloses[i].Position, idx.ChanCloses[j].Position) })
	sort.Slice(idx.Selects, func(i, j int) bool { return lessPos(idx.Selects[i].Position, idx.Selects[j].Position) })
	sort.Slice(idx.SyncCalls, func(i, j int) bool {
		a, b := idx.SyncCalls[i], idx.SyncCalls[j]
		if !lessPos(a.Position, b.Position) && !lessPos(b.Position, a.Position) {
			return a.Callee < b.Callee
		}
		return lessPos(a.Position, b.Position)
	})
	sort.Slice(idx.AtomicCalls, func(i, j int) bool {
		a, b := idx.AtomicCalls[i], idx.AtomicCalls[j]
		if !lessPos(a.Position, b.Position) && !lessPos(b.Position, a.Position) {
			return a.Callee < b.Callee
		}
		return lessPos(a.Position, b.Position)
	})
}

func lessPos(a, b pos) bool {
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Column < b.Column
}

// ----------------------------- AST reconciliation -----------------------------

// astSyntaxCounts counts syntax-identifiable concurrency constructs with the
// plain go/parser (no type information). These counts must equal the
// type-resolved counts recorded by buildIndex.
func astSyntaxCounts(absSource string, prodFiles []string) (map[string]int, error) {
	counts := map[string]int{}
	fset := token.NewFileSet()
	for _, p := range prodFiles {
		af, err := parser.ParseFile(fset, filepath.Join(absSource, filepath.FromSlash(p)), nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", p, err)
		}
		ast.Inspect(af, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.GoStmt:
				counts["go_statements"]++
			case *ast.SendStmt:
				counts["chan_send_stmts"]++
			case *ast.UnaryExpr:
				if node.Op == token.ARROW {
					counts["chan_receive_exprs"]++
				}
			case *ast.SelectStmt:
				counts["select_statements"]++
				counts["select_cases"] += len(node.Body.List)
			case *ast.CallExpr:
				if fun, ok := node.Fun.(*ast.Ident); ok && len(node.Args) >= 1 {
					switch fun.Name {
					case "make":
						if _, isChan := node.Args[0].(*ast.ChanType); isChan {
							counts["chan_make_calls"]++
						}
					case "close":
						if len(node.Args) == 1 {
							counts["chan_close_calls"]++
						}
					}
				}
			}
			return true
		})
	}
	return counts, nil
}

type reconEntry struct {
	AST          int  `json:"ast"`
	TypeResolved int  `json:"type_resolved"`
	Match        bool `json:"match"`
}

func reconcile(astCounts map[string]int, idx *factIndex) (map[string]reconEntry, bool) {
	typeRes := map[string]int{
		"go_statements":      len(idx.Goroutines) + len(idx.GoroutinesDynamic),
		"chan_send_stmts":    len(idx.ChanSends),
		"chan_receive_exprs": countReceiveExprs(idx.ChanReceives),
		"select_statements":  len(idx.Selects),
		"select_cases":       sumCases(idx.Selects),
		"chan_make_calls":    len(idx.ChanMakes),
		"chan_close_calls":   len(idx.ChanCloses),
	}
	out := map[string]reconEntry{}
	ok := true
	for _, key := range []string{
		"go_statements", "chan_send_stmts", "chan_receive_exprs", "select_statements",
		"select_cases", "chan_make_calls", "chan_close_calls",
	} {
		a, t := astCounts[key], typeRes[key]
		match := a == t
		if !match {
			ok = false
		}
		out[key] = reconEntry{AST: a, TypeResolved: t, Match: match}
	}
	return out, ok
}

func countReceiveExprs(rs []chanReceiveFact) int {
	n := 0
	for _, r := range rs {
		if r.Form != "range" {
			n++
		}
	}
	return n
}

func sumCases(ss []selectFact) int {
	n := 0
	for _, s := range ss {
		n += len(s.Cases)
	}
	return n
}

func reconString(r map[string]reconEntry) string {
	keys := make([]string, 0, len(r))
	for k := range r {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s: ast=%d type_resolved=%d match=%v", k, r[k].AST, r[k].TypeResolved, r[k].Match))
	}
	return strings.Join(parts, "; ")
}

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID            string                `json:"task_id"`
	SourceBaseCommit  string                `json:"source_base_commit"`
	ModulePath        string                `json:"module_path"`
	GoDirective       string                `json:"go_directive"`
	Generator         string                `json:"generator"`
	ProdGoFileCount   int                   `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string                `json:"prod_go_files_sha256"`
	GoModSHA256       string                `json:"go_mod_sha256"`
	GoSumSHA256       string                `json:"go_sum_sha256"`
	PackageCount      int                   `json:"package_count"`
	Packages          []string              `json:"packages"`
	Counts            countsBlock           `json:"counts"`
	ASTReconcile      map[string]reconEntry `json:"ast_reconcile"`
	FactModel         string                `json:"fact_model"`
	ResolutionModel   string                `json:"resolution_model"`
	DynamicModel      string                `json:"dynamic_model"`
	Exclusions        exclusions            `json:"exclusions"`
	SyncTypes         map[string][]string   `json:"sync_types_indexed"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type artifactBlock struct {
	Meta              metaBlock              `json:"meta"`
	Goroutines        []goroutineFact        `json:"goroutines"`
	GoroutinesDynamic []goroutineDynamicFact `json:"goroutines_dynamic"`
	ChanTypeSites     []chanTypeFact         `json:"chan_type_sites"`
	ChanMakes         []chanMakeFact         `json:"chan_makes"`
	ChanSends         []chanSendFact         `json:"chan_sends"`
	ChanReceives      []chanReceiveFact      `json:"chan_receives"`
	ChanCloses        []chanCloseFact        `json:"chan_closes"`
	Selects           []selectFact           `json:"selects"`
	SyncCalls         []primCall             `json:"sync_calls"`
	AtomicCalls       []primCall             `json:"atomic_calls"`
}

// writeJSON writes the artifact deterministically: JSON object keys sorted
// (sorted-map marshaling), two-space indent, HTML escaping off, trailing
// newline. Numbers are preserved exactly via json.Number.
func writeJSON(path string, a artifactBlock) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var generic any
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

func hashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func sha256File(path string) (string, error) {
	return hashFile(path)
}
