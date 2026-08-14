// Command ZSB-E11 builds an exact offline index of the Go test topology of a
// frozen checkout: Test/Benchmark/Fuzz/Example declarations in git-tracked
// *_test.go files plus every nested t.Run / b.Run / f.Fuzz call site, using the
// Go parser + go/types OBJECT IDENTITY (Info.Types / Info.Uses / Info.Defs),
// never text/name matching.
//
// Recorded facts per Run/Fuzz site: repo-relative file/line/column, method,
// receiver type (*testing.T | *testing.B | *testing.F), name kind
// (literal | dynamic | missing | not_applicable), the exact interpreted literal
// name (never a guessed value), the verbatim source expression for dynamic
// names, the lexically enclosing top-level function (entrypoint or helper,
// resolved by go/types object identity), the chain of lexically enclosing
// Run/Fuzz sites, whether the site sits inside a table-driven range loop, and
// the entrypoint root(s) that reach the enclosing function through a call graph
// whose edges are resolved by go/types object identity.
//
// Selector calls named Run/Fuzz whose receiver does NOT resolve to a testing
// pointer type (e.g. exec.Cmd.Run) are recorded separately in
// non_testing_run_fuzz_calls and are never counted as subtests. Dynamic names
// are recorded as expressions and never guessed. Sites whose receiver type
// cannot be resolved are recorded as unresolved facts.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <topology.json> [-tsv <topology.tsv>]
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
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

const generatorPath = "zcode_docs/tools/ZSB-E11"

const testingPkgPath = "testing"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e11:", err)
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

	// --- Input set: ALL git-tracked *_test.go files at the verified commit
	// (authoritative tracked list from git; content read from the clean checkout
	// which the gate guarantees equals the commit blobs).
	inputFiles, err := testFiles(*source, *sourceCommit)
	if err != nil {
		return err
	}
	inputHash, inputSHA, err := hashInputFiles(absSource, inputFiles)
	if err != nil {
		return err
	}

	// --- Load all packages including test variants with go/types info.
	pkgs, err := loadPackages(absSource)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}

	// --- Verify every package loaded and type-checked cleanly and that the
	// analyzed test files equal the input set exactly (stop, no artifact).
	analyzed, err := verifyPackages(pkgs, modulePath, absSource, inputFiles)
	if err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}

	// --- Build the topology index.
	topo, err := buildTopology(buildInput{
		absSource:    absSource,
		sourceCommit: strings.TrimSpace(*sourceCommit),
		modulePath:   modulePath,
		goDirective:  goDirective,
		inputs:       inputHash.files,
		inputSHA:     inputSHA,
		analyzed:     analyzed,
	})
	if err != nil {
		return err
	}

	// --- Emit JSON artifact.
	c := topo.counts()
	artifact := artifactBlock{
		Meta:                   topo.meta(c),
		Entrypoints:            topo.entrypoints,
		RunFuzzSites:           topo.sites,
		NonTestingRunFuzzCalls: topo.nonTesting,
		UnresolvedFacts:        topo.unresolved,
	}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, topo); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-e11: %d input test files, %d entrypoints (%d test, %d benchmark, %d fuzz, %d example), "+
		"%d Run/Fuzz sites (%d literal, %d dynamic), %d non-testing Run/Fuzz calls -> %s (sha256 %s)\n",
		inputHash.count, c.TotalEntrypoints, c.Test, c.Benchmark, c.Fuzz, c.Example,
		len(topo.sites), c.Literal, c.Dynamic, len(topo.nonTesting), *out, jsonSum)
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

// ----------------------------- Input files -----------------------------

// testFiles enumerates git-tracked *_test.go files at the verified commit.
// Every tracked test file is an input; nothing is excluded. Paths are
// repo-relative and sorted.
func testFiles(repo, commit string) ([]string, error) {
	out, err := gitText(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, fmt.Errorf("ls-tree: %w", err)
	}
	var all []string
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" {
			continue
		}
		if !strings.HasSuffix(p, "_test.go") {
			continue
		}
		all = append(all, p)
	}
	sort.Strings(all)
	if len(all) == 0 {
		return nil, fmt.Errorf("no tracked *_test.go inputs found at %s", commit)
	}
	return all, nil
}

type inputHashResult struct {
	count int
	files []inputFile
}

type inputFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// hashInputFiles computes the per-file content hashes and the stable aggregate
// input hash: sha256 over the concatenation of "relpath\n<file-sha256>\n" for
// every input file (sorted).
func hashInputFiles(absSource string, files []string) (inputHashResult, string, error) {
	list := make([]inputFile, 0, len(files))
	var buf bytes.Buffer
	for _, p := range files {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return inputHashResult{}, "", fmt.Errorf("read %s: %w", p, err)
		}
		sum := sha256.Sum256(content)
		hexSum := hex.EncodeToString(sum[:])
		list = append(list, inputFile{Path: p, SHA256: hexSum})
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(hexSum)
		buf.WriteByte('\n')
	}
	all := sha256.Sum256(buf.Bytes())
	return inputHashResult{count: len(list), files: list}, hex.EncodeToString(all[:]), nil
}

// ----------------------------- Package loading -----------------------------

type analyzedFile struct {
	rel     string // repo-relative path
	content []byte
	pkg     *packages.Package
	file    *ast.File
	parents map[ast.Node]ast.Node // child -> parent within this file's AST
}

func loadPackages(absSource string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo |
			packages.NeedSyntax | packages.NeedFiles | packages.NeedDeps |
			packages.NeedImports | packages.NeedModule,
		Dir:        absSource,
		Tests:      true,
		BuildFlags: []string{"-mod=readonly"},
		Fset:       token.NewFileSet(),
	}
	return packages.Load(cfg, "./...")
}

func isModulePath(pkgPath, modulePath string) bool {
	return pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
}

// verifyPackages checks that every loaded package (including test variants)
// type-checked cleanly, and that the union of analyzed test files equals the
// input set exactly.
func verifyPackages(pkgs []*packages.Package, modulePath, absSource string, inputFiles []string) ([]*analyzedFile, error) {
	// 1. Any error in any loaded module package is a hard stop (no degradation).
	var errs []string
	for _, p := range pkgs {
		if p.Types == nil || p.TypesInfo == nil {
			errs = append(errs, p.ID+": missing type info")
			continue
		}
		if !isModulePath(p.PkgPath, modulePath) {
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
		return nil, fmt.Errorf("type-check/load errors in %d package(s) (stop, no artifact):\n%s", len(errs), strings.Join(head, "\n"))
	}

	// 2. Map every input test file to the (unique) package variant that
	// compiles it, and build the analyzed-file records.
	inputSet := map[string]bool{}
	for _, p := range inputFiles {
		inputSet[p] = true
	}
	byRel := map[string]*analyzedFile{}
	extra := map[string]bool{}
	for _, p := range pkgs {
		if !isModulePath(p.PkgPath, modulePath) {
			continue
		}
		fset := p.Fset
		for _, file := range p.Syntax {
			absFile := fset.Position(file.Pos()).Filename
			rel, err := filepath.Rel(absSource, absFile)
			if err != nil {
				return nil, fmt.Errorf("rel path %s: %w", absFile, err)
			}
			rel = filepath.ToSlash(rel)
			if !strings.HasSuffix(rel, "_test.go") {
				continue
			}
			if !inputSet[rel] {
				extra[rel] = true
				continue
			}
			if prev, dup := byRel[rel]; dup && prev.pkg != p {
				return nil, fmt.Errorf("input test file compiled by multiple package variants: %s", rel)
			}
			content, err := os.ReadFile(absFile)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", absFile, err)
			}
			byRel[rel] = &analyzedFile{
				rel:     rel,
				content: content,
				pkg:     p,
				file:    file,
				parents: parentMap(file),
			}
		}
	}

	// 3. Exact coverage: every input file analyzed, nothing extra analyzed.
	for _, p := range inputFiles {
		if _, ok := byRel[p]; !ok {
			return nil, fmt.Errorf("input test file not analyzed by any package variant: %s — stop, no artifact", p)
		}
	}
	if len(extra) > 0 {
		list := make([]string, 0, len(extra))
		for p := range extra {
			list = append(list, p)
		}
		sort.Strings(list)
		return nil, fmt.Errorf("analyzed test file not in input set: %s — stop, no artifact", strings.Join(list, ", "))
	}

	out := make([]*analyzedFile, 0, len(byRel))
	for _, af := range byRel {
		out = append(out, af)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].rel < out[j].rel })
	return out, nil
}

// parentMap builds the child -> parent map of a file's AST in one pass.
func parentMap(file *ast.File) map[ast.Node]ast.Node {
	parents := make(map[ast.Node]ast.Node)
	var stack []ast.Node
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			return false
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	return parents
}

// ----------------------------- Topology building -----------------------------

const (
	testingTName = "T"
	testingBName = "B"
	testingFName = "F"
)

type functionRec struct {
	key        string // package_path + "." + receiver + "." + name (receiver may be empty)
	pkgPath    string
	name       string
	receiver   string
	isEntry    bool
	entryKind  string // test | benchmark | fuzz | example (empty for helpers)
	paramCount int
	paramType  string
	signature  bool // matches the mechanical go-test signature rule
	file       string
	line, col  int
	runSites   int // Run/Fuzz sites lexically inside this function
}

func (r *functionRec) displayName() string {
	if r.receiver != "" {
		return r.receiver + "." + r.name
	}
	return r.name
}

type siteSegment struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Method   string `json:"method"`
	NameKind string `json:"name_kind"`
	Name     string `json:"name,omitempty"`
	NameExpr string `json:"name_expr,omitempty"`
}

func (s siteSegment) pathString() string {
	switch s.NameKind {
	case "literal":
		return s.Name
	case "dynamic":
		return "<dynamic:" + s.NameExpr + ">"
	case "missing":
		return "<missing>"
	case "not_applicable":
		return "<fuzz>"
	}
	return "<?>" // unreachable
}

type enclosingFunction struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver,omitempty"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // entrypoint | helper
	File        string `json:"file"`
	Line        int    `json:"line"`
}

func (e enclosingFunction) displayName() string {
	if e.Receiver != "" {
		return e.Receiver + "." + e.Name
	}
	return e.Name
}

type rangeLoopPos struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

type runFuzzSite struct {
	File                 string            `json:"file"`
	Line                 int               `json:"line"`
	Column               int               `json:"column"`
	Method               string            `json:"method"`        // Run | Fuzz
	ReceiverType         string            `json:"receiver_type"` // *testing.T | *testing.B | *testing.F
	NameKind             string            `json:"name_kind"`     // literal | dynamic | missing | not_applicable
	Name                 string            `json:"name,omitempty"`
	NameExpr             string            `json:"name_expr,omitempty"`
	EnclosingFunction    enclosingFunction `json:"enclosing_function"`
	LexicalAncestors     []siteSegment     `json:"lexical_ancestor_sites,omitempty"`
	NestingDepth         int               `json:"nesting_depth"`
	NestingPaths         [][]string        `json:"nesting_paths"`
	Entrypoints          []string          `json:"entrypoints"`
	EntrypointUnresolved bool              `json:"entrypoint_unresolved"`
	InsideRangeLoop      bool              `json:"inside_range_loop"`
	RangeLoop            *rangeLoopPos     `json:"range_loop,omitempty"`
}

func (s runFuzzSite) selfSegment() siteSegment {
	return siteSegment{
		File:     s.File,
		Line:     s.Line,
		Method:   s.Method,
		NameKind: s.NameKind,
		Name:     s.Name,
		NameExpr: s.NameExpr,
	}
}

type entrypointFact struct {
	PackagePath            string `json:"package_path"`
	PackageName            string `json:"package_name"`
	TestPackageKind        string `json:"test_package_kind"` // internal | external
	Name                   string `json:"name"`
	Kind                   string `json:"kind"` // test | benchmark | fuzz | example
	File                   string `json:"file"`
	Line                   int    `json:"line"`
	Column                 int    `json:"column"`
	ParameterCount         int    `json:"parameter_count"`
	ParameterType          string `json:"parameter_type,omitempty"`
	MatchesGoTestSignature bool   `json:"matches_go_test_signature"`
	RunFuzzSiteCount       int    `json:"run_fuzz_site_count"`
}

type nonTestingCall struct {
	File         string `json:"file"`
	Line         int    `json:"line"`
	Column       int    `json:"column"`
	Method       string `json:"method"`
	ReceiverType string `json:"receiver_type"`
}

type unresolvedFact struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Method string `json:"method"`
	Reason string `json:"reason"`
}

type buildInput struct {
	absSource    string
	sourceCommit string
	modulePath   string
	goDirective  string
	inputs       []inputFile
	inputSHA     string
	analyzed     []*analyzedFile
}

type topology struct {
	entrypoints []entrypointFact
	sites       []runFuzzSite
	nonTesting  []nonTestingCall
	unresolved  []unresolvedFact

	funcByObj map[types.Object]*functionRec
	funcByKey map[string]*functionRec
	reachFrom map[string][]string // function key -> sorted entrypoint keys reaching it

	maxDepth    int
	helperFuncs int
	totalFuncs  int

	fileCount    int
	modulePath   string
	goDirective  string
	sourceCommit string
	inputSHA     string
	inputs       []inputFile
}

// counts aggregates deterministic summary counters.
type counts struct {
	Test, Benchmark, Fuzz, Example, TotalEntrypoints int
	Literal, Dynamic, Missing, NotApplicable         int
}

func (t *topology) counts() counts {
	var c counts
	for _, e := range t.entrypoints {
		switch e.Kind {
		case "test":
			c.Test++
		case "benchmark":
			c.Benchmark++
		case "fuzz":
			c.Fuzz++
		case "example":
			c.Example++
		}
	}
	c.TotalEntrypoints = len(t.entrypoints)
	for _, s := range t.sites {
		switch s.NameKind {
		case "literal":
			c.Literal++
		case "dynamic":
			c.Dynamic++
		case "missing":
			c.Missing++
		case "not_applicable":
			c.NotApplicable++
		}
	}
	return c
}

func buildTopology(in buildInput) (*topology, error) {
	t := &topology{
		entrypoints:  []entrypointFact{},
		sites:        []runFuzzSite{},
		nonTesting:   []nonTestingCall{},
		unresolved:   []unresolvedFact{},
		funcByObj:    map[types.Object]*functionRec{},
		funcByKey:    map[string]*functionRec{},
		reachFrom:    map[string][]string{},
		fileCount:    len(in.analyzed),
		modulePath:   in.modulePath,
		goDirective:  in.goDirective,
		sourceCommit: in.sourceCommit,
		inputSHA:     in.inputSHA,
		inputs:       in.inputs,
	}

	// ---- Pass 1: index every top-level function declaration in the input set.
	var order []*functionRec
	for _, af := range in.analyzed {
		info := af.pkg.TypesInfo
		fset := af.pkg.Fset
		pkgPath := af.pkg.Types.Path()
		for _, d := range af.file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			obj := info.Defs[fd.Name]
			if obj == nil {
				return nil, fmt.Errorf("no go/types object for function %s in %s", fd.Name.Name, af.rel)
			}
			receiver := ""
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				receiver = receiverBaseName(fd.Recv.List[0].Type)
			}
			key := pkgPath + "." + fd.Name.Name
			if receiver != "" {
				key = pkgPath + "." + receiver + "." + fd.Name.Name
			}
			rec := &functionRec{
				key:      key,
				pkgPath:  pkgPath,
				name:     fd.Name.Name,
				receiver: receiver,
				file:     af.rel,
				line:     fset.Position(fd.Name.Pos()).Line,
				col:      fset.Position(fd.Name.Pos()).Column,
			}
			rec.isEntry, rec.entryKind = entryKindOf(fd.Name.Name)
			if fd.Type.Params != nil {
				for _, f := range fd.Type.Params.List {
					n := len(f.Names)
					if n == 0 {
						n = 1
					}
					rec.paramCount += n
				}
			}
			if rec.paramCount == 1 && fd.Type.Params != nil && len(fd.Type.Params.List) == 1 &&
				len(fd.Type.Params.List[0].Names) == 1 {
				rec.paramType = types.ExprString(fd.Type.Params.List[0].Type)
			}
			rec.signature = matchesGoTestSignature(rec)
			t.funcByObj[obj] = rec
			t.funcByKey[rec.key] = rec
			order = append(order, rec)
		}
	}
	sort.Slice(order, func(i, j int) bool {
		a, b := order[i], order[j]
		if a.file != b.file {
			return a.file < b.file
		}
		return a.line < b.line
	})
	t.totalFuncs = len(order)
	for _, r := range order {
		if !r.isEntry {
			t.helperFuncs++
		}
	}

	// ---- Pass 2: call-graph edges resolved by go/types object identity.
	callees := map[string]map[string]bool{} // function key -> callee keys
	for _, af := range in.analyzed {
		info := af.pkg.TypesInfo
		for _, d := range af.file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			caller := t.funcByObj[info.Defs[fd.Name]]
			if caller == nil || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				var id *ast.Ident
				switch fun := call.Fun.(type) {
				case *ast.Ident:
					id = fun
				case *ast.SelectorExpr:
					id = fun.Sel
				default:
					return true
				}
				obj := info.Uses[id]
				if obj == nil {
					return true
				}
				if callee := t.funcByObj[obj]; callee != nil && callee.key != caller.key {
					if callees[caller.key] == nil {
						callees[caller.key] = map[string]bool{}
					}
					callees[caller.key][callee.key] = true
				}
				return true
			})
		}
	}

	// ---- Pass 3: entrypoint reachability over the call graph (object-identity
	// edges only; indirect/dynamic dispatch that does not resolve to an indexed
	// function object is excluded by construction).
	var entryKeys []string
	for _, r := range order {
		if r.isEntry {
			entryKeys = append(entryKeys, r.key)
		}
	}
	sort.Strings(entryKeys)
	reachSet := map[string]map[string]bool{} // function key -> entrypoint keys
	for _, e := range entryKeys {
		visited := map[string]bool{e: true}
		queue := []string{e}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for next := range callees[cur] {
				if !visited[next] {
					visited[next] = true
					queue = append(queue, next)
				}
			}
		}
		for k := range visited {
			if reachSet[k] == nil {
				reachSet[k] = map[string]bool{}
			}
			reachSet[k][e] = true
		}
	}
	for k, es := range reachSet {
		list := make([]string, 0, len(es))
		for e := range es {
			list = append(list, e)
		}
		sort.Strings(list)
		t.reachFrom[k] = list
	}

	// ---- Pass 4: Run/Fuzz sites, non-testing selector calls, unresolved facts.
	for _, af := range in.analyzed {
		if err := t.scanFile(af); err != nil {
			return nil, err
		}
	}
	sort.Slice(t.entrypoints, func(i, j int) bool {
		a, b := t.entrypoints[i], t.entrypoints[j]
		if a.PackagePath != b.PackagePath {
			return a.PackagePath < b.PackagePath
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	sort.Slice(t.sites, func(i, j int) bool {
		a, b := t.sites[i], t.sites[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	sort.Slice(t.nonTesting, func(i, j int) bool {
		a, b := t.nonTesting[i], t.nonTesting[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	sort.Slice(t.unresolved, func(i, j int) bool {
		a, b := t.unresolved[i], t.unresolved[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	return t, nil
}

// entryKindOf classifies a function name by the go test entrypoint prefixes.
func entryKindOf(name string) (bool, string) {
	switch {
	case strings.HasPrefix(name, "Test"):
		return true, "test"
	case strings.HasPrefix(name, "Benchmark"):
		return true, "benchmark"
	case strings.HasPrefix(name, "Fuzz"):
		return true, "fuzz"
	case strings.HasPrefix(name, "Example"):
		return true, "example"
	}
	return false, ""
}

// matchesGoTestSignature is the mechanical go-test signature rule:
// Test/Benchmark/Fuzz take exactly one *testing.T / *testing.B / *testing.F
// parameter; Example takes no parameters. It is recorded as a fact, never used
// to drop a declaration.
func matchesGoTestSignature(r *functionRec) bool {
	switch r.entryKind {
	case "test":
		return r.paramCount == 1 && r.paramType == "*testing."+testingTName
	case "benchmark":
		return r.paramCount == 1 && r.paramType == "*testing."+testingBName
	case "fuzz":
		return r.paramCount == 1 && r.paramType == "*testing."+testingFName
	case "example":
		return r.paramCount == 0
	}
	return false
}

// testingReceiver resolves the testing pointer type of an expression by
// go/types identity: "*testing.T", "*testing.B", "*testing.F", or "".
func testingReceiver(info *types.Info, expr ast.Expr) string {
	tv, ok := info.Types[expr]
	if !ok || tv.Type == nil {
		return ""
	}
	ptr, ok := tv.Type.(*types.Pointer)
	if !ok {
		return ""
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj() == nil || named.Obj().Pkg() == nil {
		return ""
	}
	if named.Obj().Pkg().Path() != testingPkgPath {
		return ""
	}
	switch named.Obj().Name() {
	case testingTName, testingBName, testingFName:
		return "*testing." + named.Obj().Name()
	}
	return ""
}

// qualifiedTypeString renders a type deterministically with full import paths.
func qualifiedTypeString(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Path() })
}

func (t *topology) scanFile(af *analyzedFile) error {
	info := af.pkg.TypesInfo
	fset := af.pkg.Fset

	// Every CallExpr with a selector named Run/Fuzz, in deterministic AST order.
	var candidates []*ast.CallExpr
	ast.Inspect(af.file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				if sel.Sel.Name == "Run" || sel.Sel.Name == "Fuzz" {
					candidates = append(candidates, call)
				}
			}
		}
		return true
	})

	siteByCall := map[*ast.CallExpr]*runFuzzSite{}
	var siteOrder []*ast.CallExpr
	for _, call := range candidates {
		sel := call.Fun.(*ast.SelectorExpr)
		pos := fset.Position(call.Pos())
		recv := testingReceiver(info, sel.X)

		isTestingSite := (recv == "*testing.T" && sel.Sel.Name == "Run") ||
			(recv == "*testing.B" && sel.Sel.Name == "Run") ||
			(recv == "*testing.F" && sel.Sel.Name == "Fuzz")
		if !isTestingSite {
			if recv == "" {
				tv, ok := info.Types[sel.X]
				if !ok || tv.Type == nil {
					t.unresolved = append(t.unresolved, unresolvedFact{
						File: af.rel, Line: pos.Line, Column: pos.Column,
						Method: sel.Sel.Name, Reason: "receiver_type_unresolved",
					})
				} else {
					t.nonTesting = append(t.nonTesting, nonTestingCall{
						File: af.rel, Line: pos.Line, Column: pos.Column,
						Method: sel.Sel.Name, ReceiverType: qualifiedTypeString(tv.Type),
					})
				}
			} else {
				// A Run/Fuzz selector on a testing type the checker does not
				// accept for that receiver (impossible in type-correct code).
				t.nonTesting = append(t.nonTesting, nonTestingCall{
					File: af.rel, Line: pos.Line, Column: pos.Column,
					Method: sel.Sel.Name, ReceiverType: recv,
				})
			}
			continue
		}

		site := &runFuzzSite{
			File:         af.rel,
			Line:         pos.Line,
			Column:       pos.Column,
			Method:       sel.Sel.Name,
			ReceiverType: recv,
		}
		if sel.Sel.Name == "Fuzz" {
			// f.Fuzz takes a fuzz function, not a name.
			site.NameKind = "not_applicable"
		} else if len(call.Args) == 0 {
			site.NameKind = "missing"
		} else if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if v, err := strconv.Unquote(lit.Value); err == nil {
				site.NameKind = "literal"
				site.Name = v // exact interpreted spelling
			} else {
				site.NameKind = "dynamic"
				site.NameExpr = srcText(af, fset, lit.Pos(), lit.End())
			}
		} else {
			site.NameKind = "dynamic"
			site.NameExpr = srcText(af, fset, call.Args[0].Pos(), call.Args[0].End())
		}
		siteByCall[call] = site
		siteOrder = append(siteOrder, call)
	}

	// Materialize per-site context from the deterministic AST parent chain.
	for _, call := range siteOrder {
		site := siteByCall[call]

		// Enclosing top-level function (nearest FuncDecl ancestor).
		var enclosing *ast.FuncDecl
		for n := af.parents[call]; n != nil; n = af.parents[n] {
			if fd, ok := n.(*ast.FuncDecl); ok {
				enclosing = fd
				break
			}
		}
		encRec := t.funcByObj[info.Defs[enclosing.Name]]
		if encRec == nil {
			return fmt.Errorf("Run/Fuzz site at %s:%d has no enclosing indexed top-level function", af.rel, site.Line)
		}
		encRec.runSites++
		kind := "helper"
		if encRec.isEntry {
			kind = "entrypoint"
		}
		site.EnclosingFunction = enclosingFunction{
			PackagePath: encRec.pkgPath,
			Receiver:    encRec.receiver,
			Name:        encRec.name,
			Kind:        kind,
			File:        encRec.file,
			Line:        encRec.line,
		}

		// Lexical Run/Fuzz ancestors (outermost first) and innermost range
		// loop, walking the parent chain up to the enclosing FuncDecl.
		var chainRev []*ast.CallExpr
		var rangeLoop *ast.RangeStmt
		for n := af.parents[call]; n != nil; n = af.parents[n] {
			if _, ok := n.(*ast.FuncDecl); ok {
				break
			}
			if c, ok := n.(*ast.CallExpr); ok {
				if _, isTesting := siteByCall[c]; isTesting {
					chainRev = append(chainRev, c)
				}
			}
			if rs, ok := n.(*ast.RangeStmt); ok && rangeLoop == nil {
				rangeLoop = rs
			}
		}
		for i := len(chainRev) - 1; i >= 0; i-- {
			anc := siteByCall[chainRev[i]]
			site.LexicalAncestors = append(site.LexicalAncestors, anc.selfSegment())
		}
		site.NestingDepth = len(site.LexicalAncestors) + 1
		if site.NestingDepth > t.maxDepth {
			t.maxDepth = site.NestingDepth
		}
		if rangeLoop != nil {
			site.InsideRangeLoop = true
			site.RangeLoop = &rangeLoopPos{File: af.rel, Line: fset.Position(rangeLoop.Pos()).Line}
		}

		// Entrypoint attribution by object-identity call-graph reachability.
		roots := t.reachFrom[encRec.key]
		site.Entrypoints = make([]string, 0, len(roots))
		site.Entrypoints = append(site.Entrypoints, roots...)
		site.NestingPaths = make([][]string, 0, len(roots))
		site.EntrypointUnresolved = len(roots) == 0
		for _, root := range roots {
			rootRec := t.funcByKey[root]
			if rootRec == nil {
				return fmt.Errorf("entrypoint key %q missing from function index", root)
			}
			path := []string{rootRec.displayName()}
			for _, seg := range site.LexicalAncestors {
				path = append(path, seg.pathString())
			}
			path = append(path, site.selfSegment().pathString())
			site.NestingPaths = append(site.NestingPaths, path)
		}

		t.sites = append(t.sites, *site)
	}

	// Entrypoint facts for this file.
	pkgName := af.file.Name.Name
	testPkgKind := "internal"
	if strings.HasSuffix(pkgName, "_test") {
		testPkgKind = "external"
	}
	for _, d := range af.file.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		rec := t.funcByObj[info.Defs[fd.Name]]
		if rec == nil || !rec.isEntry {
			continue
		}
		t.entrypoints = append(t.entrypoints, entrypointFact{
			PackagePath:            rec.pkgPath,
			PackageName:            pkgName,
			TestPackageKind:        testPkgKind,
			Name:                   rec.name,
			Kind:                   rec.entryKind,
			File:                   af.rel,
			Line:                   rec.line,
			Column:                 rec.col,
			ParameterCount:         rec.paramCount,
			ParameterType:          rec.paramType,
			MatchesGoTestSignature: rec.signature,
			RunFuzzSiteCount:       rec.runSites,
		})
	}
	return nil
}

func srcText(af *analyzedFile, fset *token.FileSet, start, end token.Pos) string {
	s := fset.Position(start).Offset
	e := fset.Position(end).Offset
	if s < 0 || e > len(af.content) || s > e {
		return ""
	}
	return strings.TrimSpace(string(af.content[s:e]))
}

// receiverBaseName extracts the base receiver type name, stripping pointer and
// type-argument syntax (e.g. *T -> T, T[A] -> T).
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

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID                     string         `json:"task_id"`
	SourceBaseCommit           string         `json:"source_base_commit"`
	ModulePath                 string         `json:"module_path"`
	GoDirective                string         `json:"go_directive"`
	Generator                  string         `json:"generator"`
	TestGoFileCount            int            `json:"test_go_file_count"`
	TestGoFilesSHA256          string         `json:"test_go_files_sha256"`
	InputFiles                 []inputFile    `json:"input_files"`
	EntrypointCounts           map[string]int `json:"entrypoint_counts"`
	TopLevelFunctionCount      int            `json:"top_level_function_count"`
	HelperFunctionCount        int            `json:"helper_function_count"`
	RunFuzzSiteCount           int            `json:"run_fuzz_site_count"`
	RunSiteCount               int            `json:"run_site_count"`
	FuzzSiteCount              int            `json:"fuzz_site_count"`
	SiteNameKindCounts         map[string]int `json:"site_name_kind_counts"`
	NonTestingRunFuzzCallCount int            `json:"non_testing_run_fuzz_call_count"`
	UnresolvedFactCount        int            `json:"unresolved_fact_count"`
	MaxNestingDepth            int            `json:"max_nesting_depth"`
	HelperEnclosedSiteCount    int            `json:"helper_enclosed_site_count"`
	SitesInsideRangeLoopCount  int            `json:"sites_inside_range_loop_count"`
	InputModel                 string         `json:"input_model"`
	TopologyModel              string         `json:"topology_model"`
	NamingModel                string         `json:"naming_model"`
	ResolutionModel            string         `json:"resolution_model"`
	Exclusions                 exclusions     `json:"exclusions"`
}

type exclusions struct {
	Inputs                 string `json:"inputs"`
	NonTestingRunFuzzCalls string `json:"non_testing_run_fuzz_calls"`
	InferredNames          string `json:"inferred_names"`
}

type artifactBlock struct {
	Meta                   metaBlock        `json:"meta"`
	Entrypoints            []entrypointFact `json:"entrypoints"`
	RunFuzzSites           []runFuzzSite    `json:"run_fuzz_sites"`
	NonTestingRunFuzzCalls []nonTestingCall `json:"non_testing_run_fuzz_calls"`
	UnresolvedFacts        []unresolvedFact `json:"unresolved_facts"`
}

func (t *topology) meta(c counts) metaBlock {
	runCount, fuzzCount := 0, 0
	helperEnclosed, inLoop := 0, 0
	for _, s := range t.sites {
		if s.Method == "Run" {
			runCount++
		} else {
			fuzzCount++
		}
		if s.EnclosingFunction.Kind == "helper" {
			helperEnclosed++
		}
		if s.InsideRangeLoop {
			inLoop++
		}
	}
	return metaBlock{
		TaskID:            "ZSB-E11",
		SourceBaseCommit:  t.sourceCommit,
		ModulePath:        t.modulePath,
		GoDirective:       t.goDirective,
		Generator:         generatorPath,
		TestGoFileCount:   t.fileCount,
		TestGoFilesSHA256: t.inputSHA,
		InputFiles:        t.inputs,
		EntrypointCounts: map[string]int{
			"test":      c.Test,
			"benchmark": c.Benchmark,
			"fuzz":      c.Fuzz,
			"example":   c.Example,
			"total":     c.TotalEntrypoints,
		},
		TopLevelFunctionCount: t.totalFuncs,
		HelperFunctionCount:   t.helperFuncs,
		RunFuzzSiteCount:      len(t.sites),
		RunSiteCount:          runCount,
		FuzzSiteCount:         fuzzCount,
		SiteNameKindCounts: map[string]int{
			"literal":        c.Literal,
			"dynamic":        c.Dynamic,
			"missing":        c.Missing,
			"not_applicable": c.NotApplicable,
		},
		NonTestingRunFuzzCallCount: len(t.nonTesting),
		UnresolvedFactCount:        len(t.unresolved),
		MaxNestingDepth:            t.maxDepth,
		HelperEnclosedSiteCount:    helperEnclosed,
		SitesInsideRangeLoopCount:  inLoop,
		InputModel: "every git-tracked *_test.go file at the source base commit " +
			"(nothing excluded; authoritative list from git ls-tree, content from the clean checkout)",
		TopologyModel: "Test*/Benchmark*/Fuzz*/Example* top-level declarations by name prefix, plus every " +
			"t.Run/b.Run/f.Fuzz call site whose receiver resolves by go/types identity to " +
			"*testing.T/*testing.B/*testing.F; lexical Run/Fuzz nesting is computed from AST parent " +
			"chains; table-driven range loops are recorded as facts",
		NamingModel: "literal names are recorded with their exact interpreted spelling; dynamic names are " +
			"recorded as the verbatim source expression of the first call argument and never guessed; " +
			"f.Fuzz sites have no name argument (not_applicable); Run calls without arguments are 'missing'",
		ResolutionModel: "enclosing functions and call-graph edges are resolved by go/types object identity " +
			"(Info.Defs / Info.Uses); entrypoint attribution is the set of entrypoints reaching the " +
			"enclosing function through those edges (a function is reachable from itself when it is an " +
			"entrypoint); indirect/dynamic dispatch that does not resolve to an indexed function object " +
			"is excluded by construction and surfaces via entrypoint_unresolved on affected sites",
		Exclusions: exclusions{
			Inputs: "none — every git-tracked *_test.go file at the source base is an input",
			NonTestingRunFuzzCalls: "selector calls named Run/Fuzz whose receiver does not resolve to " +
				"*testing.T/*testing.B/*testing.F (e.g. exec.Cmd.Run) are recorded separately in " +
				"non_testing_run_fuzz_calls and never counted as subtests",
			InferredNames: "none — dynamic names are recorded as expressions, never guessed",
		},
	}
}

func writeJSON(path string, a artifactBlock) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(a); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

var tsvHeader = strings.Join([]string{
	"record_type", "package_path", "package_name", "test_package_kind", "kind", "name",
	"file", "line", "column", "parameter_count", "parameter_type", "matches_go_test_signature",
	"run_fuzz_site_count", "method", "receiver_type", "name_kind", "name", "name_expr",
	"enclosing_function", "enclosing_kind", "nesting_depth", "nesting_paths", "entrypoints",
	"entrypoint_unresolved", "inside_range_loop", "range_loop_line",
}, "\t")

// tsvColumns is the fixed column layout of the TSV artifact.
var tsvColumns = strings.Split(tsvHeader, "\t")

// joinRow joins a TSV row, trimming trailing empty fields so lines carry no
// trailing-tab whitespace.
func joinRow(row []string) string {
	end := len(row)
	for end > 0 && row[end-1] == "" {
		end--
	}
	return strings.Join(row[:end], "\t")
}

func writeTSV(path string, t *topology) error {
	var buf bytes.Buffer
	buf.WriteString(tsvHeader + "\n")
	for _, e := range t.entrypoints {
		row := make([]string, len(tsvColumns))
		row[0] = "entrypoint"
		row[1] = e.PackagePath
		row[2] = e.PackageName
		row[3] = e.TestPackageKind
		row[4] = e.Kind
		row[5] = e.Name
		row[6] = e.File
		row[7] = strconv.Itoa(e.Line)
		row[8] = strconv.Itoa(e.Column)
		row[9] = strconv.Itoa(e.ParameterCount)
		row[10] = e.ParameterType
		row[11] = strconv.FormatBool(e.MatchesGoTestSignature)
		row[12] = strconv.Itoa(e.RunFuzzSiteCount)
		buf.WriteString(joinRow(row) + "\n")
	}
	for _, s := range t.sites {
		row := make([]string, len(tsvColumns))
		if s.Method == "Fuzz" {
			row[0] = "fuzz_site"
		} else {
			row[0] = "run_site"
		}
		row[6] = s.File
		row[7] = strconv.Itoa(s.Line)
		row[8] = strconv.Itoa(s.Column)
		row[13] = s.Method
		row[14] = s.ReceiverType
		row[15] = s.NameKind
		row[16] = tsvSafe(s.Name)
		row[17] = tsvSafe(s.NameExpr)
		row[18] = s.EnclosingFunction.displayName()
		row[19] = s.EnclosingFunction.Kind
		row[20] = strconv.Itoa(s.NestingDepth)
		row[21] = tsvSafe(joinPaths(s.NestingPaths))
		row[22] = strings.Join(s.Entrypoints, ",")
		row[23] = strconv.FormatBool(s.EntrypointUnresolved)
		row[24] = strconv.FormatBool(s.InsideRangeLoop)
		if s.RangeLoop != nil {
			row[25] = strconv.Itoa(s.RangeLoop.Line)
		}
		buf.WriteString(joinRow(row) + "\n")
	}
	for _, n := range t.nonTesting {
		row := make([]string, len(tsvColumns))
		row[0] = "non_testing_run_fuzz_call"
		row[6] = n.File
		row[7] = strconv.Itoa(n.Line)
		row[8] = strconv.Itoa(n.Column)
		row[13] = n.Method
		row[14] = n.ReceiverType
		buf.WriteString(joinRow(row) + "\n")
	}
	for _, u := range t.unresolved {
		row := make([]string, len(tsvColumns))
		row[0] = "unresolved_fact"
		row[6] = u.File
		row[7] = strconv.Itoa(u.Line)
		row[8] = strconv.Itoa(u.Column)
		row[13] = u.Method
		row[17] = u.Reason
		buf.WriteString(joinRow(row) + "\n")
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func joinPaths(paths [][]string) string {
	parts := make([]string, 0, len(paths))
	for _, p := range paths {
		parts = append(parts, strings.Join(p, "/"))
	}
	return strings.Join(parts, " | ")
}

func tsvSafe(s string) string {
	return strings.NewReplacer("\t", "\\t", "\n", "\\n", "\r", "\\r").Replace(s)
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
