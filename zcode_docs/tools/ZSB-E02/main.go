// Command ZSB-E02 builds the exact NAMED-TYPE DEPENDENCY GRAPH of XUI-owned
// PRODUCTION Go declarations, using golang.org/x/tools/go/packages + go/types
// OBJECT IDENTITY (go/types Object), never text/name matching.
//
// Nodes are (a) every package-level named type declaration in a production
// file whose package import path is rooted at the module path (structs,
// interfaces, aliases, named function-signature types, and any other named
// type: map/slice/array/pointer/chan/basic-underlying), and (b) every
// function SIGNATURE declared at package level (funcs and concrete methods —
// interface methods are part of their interface type declaration and are not
// separate nodes). For every node the tool records the XUI-owned named types
// its declaration-level type structure references, with the exact repo-relative
// reference site (file + line + column) and a mechanically derived ROLE:
// field, embedded, parameter, result, receiver, constraint, element, key or
// underlying.
//
// Only declaration-level type positions are walked: a TypeSpec's type
// parameters (constraints) and RHS, and a FuncDecl's receiver, type-parameter
// constraints, parameters and results. Function BODIES, package-level var/const
// declarations and struct tags are NOT part of a type's structural dependency
// surface and are excluded by construction (they belong to the ZSB-C01
// reference index and the ZSB-E01 call graph).
//
// Resolution is by pointer identity within a single packages.Load("./...")
// call: nodes come from Info.Defs; referenced named types come from
// Info.Uses[Ident] / Info.Uses[SelectorExpr.Sel], matched against the declared
// node registry by POINTER IDENTITY. Every emitted edge endpoint is verified
// against the registry; an XUI-owned TypeName that is NOT in the registry is a
// hard stop (incomplete resolution — never guessed, never name-matched).
// References to named types that are not XUI-owned package-level declarations
// (stdlib/external packages, predeclared universe types such as error/any,
// type parameters) are recorded SEPARATELY in non_xui_type_references.json as
// facts, never as edges.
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

const generatorPath = "zcode_docs/tools/ZSB-E02"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e02:", err)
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
	sumContent, err := os.ReadFile(filepath.Join(absSource, "go.sum"))
	if err != nil {
		return fmt.Errorf("read go.sum: %w", err)
	}
	goModSHA := sha256Sum(modContent)
	goSumSHA := sha256Sum(sumContent)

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

	// --- Build the named-type dependency graph.
	graph, err := buildGraph(xui, absSource, modulePath)
	if err != nil {
		return err
	}

	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	// --- Prepare output directory (only after analysis fully succeeded).
	if err := os.MkdirAll(absOut, 0o755); err != nil {
		return fmt.Errorf("mkdir out: %w", err)
	}

	meta := fullMeta{
		TaskID:            "ZSB-E02",
		SourceBaseCommit:  *sourceCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		GoModSHA256:       goModSHA,
		GoSumSHA256:       goSumSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		NodeModel: "nodes are (a) every package-level named type declaration in a production " +
			"XUI file — structs, interfaces, aliases, named function-signature types, and any " +
			"other named type (map/slice/array/pointer/chan/basic underlying) — and (b) every " +
			"package-level function SIGNATURE (funcs and concrete methods with a receiver). " +
			"Interface methods are part of their interface type declaration and are NOT separate " +
			"nodes; references inside their signatures are attributed to the interface type node.",
		NodeKey: "package_path + receiver (base receiver type name for methods, empty otherwise) + " +
			"name + kind; named-type kind in {alias, struct, interface, signature, map, slice, " +
			"array, pointer, chan, basic}; signature kind in {func, method}; plus repo-relative " +
			"file/line/column so nodes sharing a stable key stay unambiguous",
		EdgeModel: "an edge is one reference, inside a node's declaration-level type structure, " +
			"to an XUI-owned package-level named type, carrying the exact reference site " +
			"(file/line/column of the referenced type identifier) and a ROLE. Walked positions: " +
			"TypeSpec type-parameter constraints (role constraint) and RHS (initial role " +
			"underlying); FuncDecl receiver (receiver), type-parameter constraints (constraint), " +
			"parameters (parameter) and results (result). Function bodies, package-level " +
			"var/const declarations and struct tags are NOT walked (they are not structural " +
			"type dependencies; see zcode_docs/tools/ZSB-C01 and ZSB-E01).",
		RoleModel: "role = the immediate structural relationship at the reference site, assigned " +
			"mechanically from the enclosing type constructors: field (struct field type), " +
			"embedded (struct or interface embedded element), parameter / result (innermost " +
			"func signature parameter / result, including func-typed fields, named " +
			"function-signature types and interface methods), receiver (method receiver base " +
			"type), constraint (type-parameter constraint expression, including union terms), " +
			"element (go/types Elem() of slice/array/chan/pointer/map-value), key (go/types " +
			"Map.Key()), underlying (TypeSpec RHS used directly as the definition/alias target). " +
			"Transparent constructs keep the outer role: ParenExpr, Ellipsis (variadic " +
			"parameter), pointer in the two pointer-permitted positions (embedded field and " +
			"method receiver), and generic instantiation (the instantiated type and its type " +
			"arguments all inherit the surrounding role).",
		ResolutionModel: "nodes come from Info.Defs[TypeSpec.Name] (*types.TypeName) and " +
			"Info.Defs[FuncDecl.Name] (*types.Func); referenced types come from Info.Uses[Ident] " +
			"and Info.Uses[SelectorExpr.Sel], matched against the node registry by POINTER " +
			"IDENTENTITY (never text/name). Every emitted edge endpoint is verified against the " +
			"registry; an XUI-owned TypeName outside the registry, or a nil resolution, is a hard " +
			"stop with NO artifact (incomplete resolution is never guessed and never " +
			"name-matched). References to non-XUI-owned named types (external/stdlib packages, " +
			"predeclared universe types, type parameters) are recorded SEPARATELY in " +
			"non_xui_type_references.json, never as edges.",
		CycleModel: "cycles are FACTS only: the graph records exactly the direct structural " +
			"references observed, makes no acyclicity assumption, performs no transitive " +
			"closure or reduction, and draws no layering/architecture conclusion. Self edges " +
			"(a named type referencing itself, e.g. a linked node) are counted in summary.counts.",
		Exclusions: exclusions{
			TestFiles: "*_test.go",
			Vendor:    "vendor/",
			Sidecar:   "zcode_docs/",
			Generated: "files whose header comment block contains a line matching " +
				fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount),
			NotWalked: "function bodies, package-level var/const declarations and struct tags " +
				"(not structural type-dependency positions); non-TypeName identifiers appearing " +
				"in walked expressions (e.g. array-length constants) are skipped mechanically",
		},
	}

	prov := provenance{
		TaskID:            meta.TaskID,
		SourceBaseCommit:  meta.SourceBaseCommit,
		ModulePath:        meta.ModulePath,
		GoDirective:       meta.GoDirective,
		Generator:         meta.Generator,
		ProdGoFileCount:   meta.ProdGoFileCount,
		ProdGoFilesSHA256: meta.ProdGoFilesSHA256,
		GoModSHA256:       meta.GoModSHA256,
		GoSumSHA256:       meta.GoSumSHA256,
		PackageCount:      meta.PackageCount,
	}

	// nodes.json — the complete node inventory.
	np := nodesPayload{Provenance: prov, MetaRef: "summary.json#meta", NodeCount: len(graph.nodes), Nodes: graph.nodes}
	if err := writeJSON(filepath.Join(absOut, "nodes.json"), np); err != nil {
		return fmt.Errorf("write nodes.json: %w", err)
	}
	// type_to_referenced.json — forward direction.
	fwd := forwardPayload{Provenance: prov, MetaRef: "summary.json#meta", NodeCount: len(graph.forward), Edges: graph.forward}
	if err := writeJSON(filepath.Join(absOut, "type_to_referenced.json"), fwd); err != nil {
		return fmt.Errorf("write type_to_referenced.json: %w", err)
	}
	// referenced_to_type.json — reverse direction.
	rev := reversePayload{Provenance: prov, MetaRef: "summary.json#meta", ReferencedTypeCount: len(graph.reverse), Types: graph.reverse}
	if err := writeJSON(filepath.Join(absOut, "referenced_to_type.json"), rev); err != nil {
		return fmt.Errorf("write referenced_to_type.json: %w", err)
	}
	// non_xui_type_references.json — separate non-edge facts.
	nx := nonXuiPayload{Provenance: prov, MetaRef: "summary.json#meta", ReferenceCount: len(graph.nonXui), Items: graph.nonXui}
	if err := writeJSON(filepath.Join(absOut, "non_xui_type_references.json"), nx); err != nil {
		return fmt.Errorf("write non_xui_type_references.json: %w", err)
	}
	// summary.json — canonical full meta + reconciled counts + reconciliation proof.
	summary := summaryPayload{Meta: meta, Counts: graph.counts, Reconciliation: graph.recon}
	if err := writeJSON(filepath.Join(absOut, "summary.json"), summary); err != nil {
		return fmt.Errorf("write summary.json: %w", err)
	}

	names := []string{"nodes.json", "type_to_referenced.json", "referenced_to_type.json", "non_xui_type_references.json", "summary.json"}
	fmt.Printf("zsb-e02: %d packages, %d nodes (%d named types, %d func/method signatures), %d edge sites (%d distinct edges), %d non-XUI type references -> %s\n",
		len(pkgPaths), graph.counts.NodeCount, graph.counts.NamedTypeCount, graph.counts.FunctionSignatureCount,
		graph.counts.EdgeSiteCount, graph.counts.DistinctEdgeCount, graph.counts.NonXuiReferenceCount, absOut)
	for _, n := range names {
		sum, err := sha256File(filepath.Join(absOut, n))
		if err != nil {
			return err
		}
		fmt.Printf("zsb-e02:   %s  sha256 %s\n", n, sum)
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

func sha256Sum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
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

// ----------------------------- Dependency graph -----------------------------

// nodeRef is the stable, position-disambiguated reference to a node (named
// type or function signature).
type nodeRef struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"` // base receiver type name for methods, "" otherwise
	Name        string `json:"name"`
	Kind        string `json:"kind"` // alias|struct|interface|signature|map|slice|array|pointer|chan|basic | func|method
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
}

type site struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// nodeInfo pairs a node's stable ref with its go/types object.
type nodeInfo struct {
	ref nodeRef
	obj types.Object
}

// nonXuiItem is a named-type reference in a walked type position that does NOT
// resolve to an XUI-owned package-level named type (separate fact, never an edge).
type nonXuiItem struct {
	Site          site    `json:"site"`
	Source        nodeRef `json:"source"`
	Category      string  `json:"category"` // external|predeclared|type_param
	TypeText      string  `json:"type_text"`
	ReferencedPkg string  `json:"referenced_pkg,omitempty"`
}

type nodeEntry struct {
	Node              nodeRef `json:"node"`
	OutgoingSiteCount int     `json:"outgoing_site_count"`
}

type edgeGroup struct {
	Type      nodeRef `json:"type"`
	Role      string  `json:"role"`
	SiteCount int     `json:"site_count"`
	Sites     []site  `json:"sites"`
}

type forwardEntry struct {
	Node          nodeRef     `json:"node"`
	OutgoingCount int         `json:"outgoing_count"`
	Referenced    []edgeGroup `json:"referenced"`
}

type sourceGroup struct {
	Source    nodeRef `json:"source"`
	Role      string  `json:"role"`
	SiteCount int     `json:"site_count"`
	Sites     []site  `json:"sites"`
}

type reverseEntry struct {
	Type          nodeRef       `json:"type"`
	IncomingCount int           `json:"incoming_count"`
	ReferencedBy  []sourceGroup `json:"referenced_by"`
}

type graphCounts struct {
	NamedTypeCount          int            `json:"named_type_count"`
	NamedTypeKindCounts     map[string]int `json:"named_type_kind_counts"`
	FunctionSignatureCount  int            `json:"function_signature_count"`
	FunctionCount           int            `json:"function_count"`
	MethodCount             int            `json:"method_count"`
	NodeCount               int            `json:"node_count"`
	NodeWithOutgoingCount   int            `json:"node_with_outgoing_count"`
	ReferencedTypeCount     int            `json:"referenced_type_count"`
	EdgeSiteCount           int            `json:"edge_site_count"`
	DistinctEdgeCount       int            `json:"distinct_edge_count"`
	DistinctNodePairCount   int            `json:"distinct_node_pair_count"`
	RoleSiteCounts          map[string]int `json:"role_site_counts"`
	SelfEdgeSiteCount       int            `json:"self_edge_site_count"`
	NonXuiReferenceCount    int            `json:"non_xui_reference_count"`
	NonXuiCategoryCounts    map[string]int `json:"non_xui_category_counts"`
	TotalTypeReferenceCount int            `json:"total_type_reference_count"`
}

type reconciliation struct {
	ForwardEdgeSiteSum           int  `json:"forward_edge_site_sum"`
	ReverseEdgeSiteSum           int  `json:"reverse_edge_site_sum"`
	ForwardEqualsReverse         bool `json:"forward_equals_reverse"`
	RoleCountsSum                int  `json:"role_counts_sum"`
	RoleCountsSumEqualsEdgeSites bool `json:"role_counts_sum_equals_edge_sites"`
	TotalEqualsEdgesPlusNonXui   bool `json:"total_equals_edges_plus_non_xui"`
	AllEndpointsResolved         bool `json:"all_endpoints_resolved"`
}

type typeGraph struct {
	nodes   []nodeEntry
	forward []forwardEntry
	reverse []reverseEntry
	nonXui  []nonXuiItem
	counts  graphCounts
	recon   reconciliation
}

// rawEdge is one resolved reference before grouping.
type rawEdge struct {
	src  nodeRef
	dst  nodeRef
	role string
	site site
}

func buildGraph(pkgs []*packages.Package, absSource, modulePath string) (*typeGraph, error) {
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

	// Pass 1: enumerate nodes (package-level named types + function signatures)
	// keyed by object identity.
	registry := map[types.Object]*nodeInfo{}
	typeKindCounts := map[string]int{}
	funcCount, methodCount := 0, 0
	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			for _, d := range file.Decls {
				switch dd := d.(type) {
				case *ast.GenDecl:
					if dd.Tok != token.TYPE {
						continue // var/const are not walked (see EdgeModel)
					}
					for _, spec := range dd.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						obj, ok := info.Defs[ts.Name].(*types.TypeName)
						if !ok || obj == nil {
							return nil, fmt.Errorf("type declaration %q in %s did not resolve to a *types.TypeName — stop, no artifact",
								ts.Name.Name, p.PkgPath)
						}
						kind, err := namedTypeKind(obj)
						if err != nil {
							return nil, fmt.Errorf("type %s.%s: %w", p.PkgPath, ts.Name.Name, err)
						}
						pos := fset.Position(ts.Name.Pos())
						ni := &nodeInfo{
							obj: obj,
							ref: nodeRef{
								PackagePath: p.PkgPath,
								Name:        ts.Name.Name,
								Kind:        kind,
								File:        relOr(absSource, pos.Filename),
								Line:        pos.Line,
								Column:      pos.Column,
							},
						}
						registry[obj] = ni
						typeKindCounts[kind]++
					}
				case *ast.FuncDecl:
					obj, ok := info.Defs[dd.Name].(*types.Func)
					if !ok || obj == nil {
						return nil, fmt.Errorf("function declaration %q in %s did not resolve to a *types.Func — stop, no artifact",
							dd.Name.Name, p.PkgPath)
					}
					kind := "func"
					receiver := ""
					if dd.Recv != nil && len(dd.Recv.List) > 0 {
						kind = "method"
						receiver = receiverBaseName(dd.Recv.List[0].Type)
					}
					pos := fset.Position(dd.Name.Pos())
					ni := &nodeInfo{
						obj: obj,
						ref: nodeRef{
							PackagePath: p.PkgPath,
							Receiver:    receiver,
							Name:        dd.Name.Name,
							Kind:        kind,
							File:        relOr(absSource, pos.Filename),
							Line:        pos.Line,
							Column:      pos.Column,
						},
					}
					registry[obj] = ni
					if kind == "func" {
						funcCount++
					} else {
						methodCount++
					}
				}
			}
		}
	}

	// Pass 2: walk each node's declaration-level type positions.
	w := &walker{
		registry:   registry,
		modulePath: modulePath,
		absSource:  absSource,
	}
	for _, p := range pkgs {
		w.info = p.TypesInfo
		w.fset = p.Fset
		for _, file := range p.Syntax {
			fname := w.fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			for _, d := range file.Decls {
				switch dd := d.(type) {
				case *ast.GenDecl:
					if dd.Tok != token.TYPE {
						continue
					}
					for _, spec := range dd.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						src, ok := registry[w.info.Defs[ts.Name]]
						if !ok {
							return nil, fmt.Errorf("unregistered type node %s.%s — stop, no artifact", p.PkgPath, ts.Name.Name)
						}
						if ts.TypeParams != nil {
							for _, f := range ts.TypeParams.List {
								w.walk(f.Type, src, "constraint")
							}
						}
						w.walk(ts.Type, src, "underlying")
					}
				case *ast.FuncDecl:
					src, ok := registry[w.info.Defs[dd.Name]]
					if !ok {
						return nil, fmt.Errorf("unregistered signature node %s.%s — stop, no artifact", p.PkgPath, dd.Name.Name)
					}
					if dd.Recv != nil && len(dd.Recv.List) > 0 {
						w.walk(dd.Recv.List[0].Type, src, "receiver")
					}
					if dd.Type.TypeParams != nil {
						for _, f := range dd.Type.TypeParams.List {
							w.walk(f.Type, src, "constraint")
						}
					}
					w.walkSignature(dd.Type, src)
				}
				if w.err != nil {
					return nil, w.err
				}
			}
		}
	}
	if w.err != nil {
		return nil, w.err
	}

	g := &typeGraph{}

	// Sort edges deterministically: by source, target, role, site.
	edges := w.edges
	sort.SliceStable(edges, func(i, j int) bool {
		if c := compareNodeRef(edges[i].src, edges[j].src); c != 0 {
			return c < 0
		}
		if c := compareNodeRef(edges[i].dst, edges[j].dst); c != 0 {
			return c < 0
		}
		if edges[i].role != edges[j].role {
			return edges[i].role < edges[j].role
		}
		return compareSite(edges[i].site, edges[j].site) < 0
	})
	facts := w.nonXui
	sort.SliceStable(facts, func(i, j int) bool {
		if c := compareSite(facts[i].Site, facts[j].Site); c != 0 {
			return c < 0
		}
		if facts[i].Category != facts[j].Category {
			return facts[i].Category < facts[j].Category
		}
		return compareNodeRef(facts[i].Source, facts[j].Source) < 0
	})

	// Group forward and reverse.
	g.forward = groupForward(edges)
	g.reverse = groupReverse(edges)
	g.nonXui = facts

	// Node inventory with outgoing site counts.
	g.nodes = buildNodeInventory(registry, edges)

	// Counts + reconciliation.
	roleCounts := map[string]int{}
	for _, r := range []string{"field", "embedded", "parameter", "result", "receiver", "constraint", "element", "key", "underlying"} {
		roleCounts[r] = 0
	}
	catCounts := map[string]int{"external": 0, "predeclared": 0, "type_param": 0}
	distinct := map[string]bool{}
	distinctPair := map[string]bool{}
	selfEdges := 0
	for _, e := range edges {
		roleCounts[e.role]++
		distinct[edgeKey(e.src, e.dst, e.role)] = true
		distinctPair[pairKey(e.src, e.dst)] = true
		if compareNodeRef(e.src, e.dst) == 0 {
			selfEdges++
		}
	}
	for _, f := range facts {
		catCounts[f.Category]++
	}
	namedCount := 0
	for _, v := range typeKindCounts {
		namedCount += v
	}
	g.counts = graphCounts{
		NamedTypeCount:          namedCount,
		NamedTypeKindCounts:     typeKindCounts,
		FunctionSignatureCount:  funcCount + methodCount,
		FunctionCount:           funcCount,
		MethodCount:             methodCount,
		NodeCount:               len(registry),
		NodeWithOutgoingCount:   len(g.forward),
		ReferencedTypeCount:     len(g.reverse),
		EdgeSiteCount:           len(edges),
		DistinctEdgeCount:       len(distinct),
		DistinctNodePairCount:   len(distinctPair),
		RoleSiteCounts:          roleCounts,
		SelfEdgeSiteCount:       selfEdges,
		NonXuiReferenceCount:    len(facts),
		NonXuiCategoryCounts:    catCounts,
		TotalTypeReferenceCount: len(edges) + len(facts),
	}

	// Reconciliation (hard-checked; recorded as explicit booleans).
	fwdSum := 0
	for _, e := range g.forward {
		fwdSum += e.OutgoingCount
	}
	revSum := 0
	for _, e := range g.reverse {
		revSum += e.IncomingCount
	}
	roleSum := 0
	for _, v := range roleCounts {
		roleSum += v
	}
	g.recon = reconciliation{
		ForwardEdgeSiteSum:           fwdSum,
		ReverseEdgeSiteSum:           revSum,
		ForwardEqualsReverse:         fwdSum == revSum && fwdSum == len(edges),
		RoleCountsSum:                roleSum,
		RoleCountsSumEqualsEdgeSites: roleSum == len(edges),
		TotalEqualsEdgesPlusNonXui:   g.counts.TotalTypeReferenceCount == len(edges)+len(facts),
		AllEndpointsResolved:         true, // proven during the walk (any gap is a hard stop)
	}
	if !g.recon.ForwardEqualsReverse {
		return nil, fmt.Errorf("reconciliation failed: forward %d != reverse %d — stop, no artifact", fwdSum, revSum)
	}
	if !g.recon.RoleCountsSumEqualsEdgeSites {
		return nil, fmt.Errorf("reconciliation failed: role counts sum %d != edge sites %d — stop, no artifact", roleSum, len(edges))
	}
	return g, nil
}

// namedTypeKind derives the mechanical kind of a package-level named type from
// go/types: alias, or the category of the defined type's underlying type.
func namedTypeKind(obj *types.TypeName) (string, error) {
	if obj.IsAlias() {
		return "alias", nil
	}
	named, ok := obj.Type().(*types.Named)
	if !ok {
		return "", fmt.Errorf("defined type %q is not *types.Named (got %T) — stop, no artifact", obj.Name(), obj.Type())
	}
	switch named.Underlying().(type) {
	case *types.Struct:
		return "struct", nil
	case *types.Interface:
		return "interface", nil
	case *types.Signature:
		return "signature", nil
	case *types.Map:
		return "map", nil
	case *types.Slice:
		return "slice", nil
	case *types.Array:
		return "array", nil
	case *types.Pointer:
		return "pointer", nil
	case *types.Chan:
		return "chan", nil
	case *types.Basic:
		return "basic", nil
	}
	return "", fmt.Errorf("unexpected underlying type %T for %q — stop, no artifact", named.Underlying(), obj.Name())
}

// walker walks declaration-level type expressions and resolves every named
// type reference by object identity.
type walker struct {
	fset       *token.FileSet
	info       *types.Info
	registry   map[types.Object]*nodeInfo
	modulePath string
	absSource  string

	edges  []rawEdge
	nonXui []nonXuiItem
	err    error
}

func (w *walker) fail(format string, args ...any) {
	if w.err == nil {
		w.err = fmt.Errorf(format, args...)
	}
}

// walkSignature walks a func signature's parameters and results.
func (w *walker) walkSignature(ft *ast.FuncType, src *nodeInfo) {
	if ft.Params != nil {
		for _, f := range ft.Params.List {
			w.walk(f.Type, src, "parameter")
		}
	}
	if ft.Results != nil {
		for _, f := range ft.Results.List {
			w.walk(f.Type, src, "result")
		}
	}
}

// walk descends a type expression assigning the mechanical role. The role
// passed in is the current "direct reference" role; intervening type
// constructors refine it (see RoleModel in the artifact meta).
func (w *walker) walk(e ast.Expr, src *nodeInfo, role string) {
	if w.err != nil || e == nil {
		return
	}
	switch t := e.(type) {
	case *ast.Ident:
		w.refIdent(t, nil, src, role)
	case *ast.SelectorExpr:
		// Package-qualified type reference pkg.T: resolve the Sel identifier.
		w.refIdent(t.Sel, t, src, role)
	case *ast.StarExpr:
		// Pointer is transparent in the two positions where Go permits a pointer
		// to the "type itself": embedded fields and method receivers. Everywhere
		// else it is a constructor whose Elem() is the referenced type.
		if role == "embedded" || role == "receiver" {
			w.walk(t.X, src, role)
		} else {
			w.walk(t.X, src, "element")
		}
	case *ast.ArrayType:
		w.walk(t.Elt, src, "element") // Len is a value expression (never a type reference)
	case *ast.MapType:
		w.walk(t.Key, src, "key")
		w.walk(t.Value, src, "element")
	case *ast.ChanType:
		w.walk(t.Value, src, "element")
	case *ast.Ellipsis:
		w.walk(t.Elt, src, role) // variadic parameter: transparent
	case *ast.ParenExpr:
		w.walk(t.X, src, role) // transparent
	case *ast.IndexExpr:
		// Generic instantiation: the instantiated type and its type argument all
		// inherit the surrounding role (instantiation is transparent).
		w.walk(t.X, src, role)
		w.walk(t.Index, src, role)
	case *ast.IndexListExpr:
		w.walk(t.X, src, role)
		for _, idx := range t.Indices {
			w.walk(idx, src, role)
		}
	case *ast.FuncType:
		w.walkSignature(t, src)
	case *ast.StructType:
		if t.Fields == nil {
			return
		}
		for _, f := range t.Fields.List {
			r := "field"
			if len(f.Names) == 0 {
				r = "embedded"
			}
			w.walk(f.Type, src, r)
		}
	case *ast.InterfaceType:
		if t.Methods == nil {
			return
		}
		for _, f := range t.Methods.List {
			if len(f.Names) == 0 {
				w.walk(f.Type, src, "embedded")
				continue
			}
			if ft, ok := f.Type.(*ast.FuncType); ok {
				w.walkSignature(ft, src)
			}
		}
	case *ast.BinaryExpr:
		// Constraint union term: transparent (keeps the constraint role).
		w.walk(t.X, src, role)
		w.walk(t.Y, src, role)
	case *ast.UnaryExpr:
		if t.Op == token.TILDE {
			w.walk(t.X, src, role) // approximation term in a union: transparent
		}
	case *ast.BadExpr:
		// Unreachable after a clean type-check; nothing to record.
	}
}

// refIdent resolves one named-type reference by object identity and either
// emits an edge (XUI-owned package-level named type) or records a separate
// non-XUI fact. Any resolution gap is a hard stop.
func (w *walker) refIdent(id *ast.Ident, qual ast.Expr, src *nodeInfo, role string) {
	obj := w.info.Uses[id]
	if obj == nil {
		obj = w.info.Defs[id]
	}
	if obj == nil {
		w.fail("type reference %q at %s did not resolve by go/types object identity — stop, no artifact",
			id.Name, w.posString(id.Pos()))
		return
	}
	tn, ok := obj.(*types.TypeName)
	if !ok {
		// Not a type reference (e.g. an array-length constant in a walked
		// expression). Mechanically excluded; never a named-type dependency.
		return
	}
	pos := w.fset.Position(id.Pos())
	st := site{File: relOr(w.absSource, pos.Filename), Line: pos.Line, Column: pos.Column}
	text := id.Name
	if qual != nil {
		text = exprText(w.fset, qual)
	}

	// Type parameters are declarations of the enclosing generic node, not
	// package-level named types: recorded as separate facts, never edges.
	if _, isTP := tn.Type().(*types.TypeParam); isTP {
		w.nonXui = append(w.nonXui, nonXuiItem{Site: st, Source: src.ref, Category: "type_param", TypeText: text})
		return
	}
	// Predeclared (universe) types: error, string, any, comparable, int, ...
	if tn.Pkg() == nil {
		w.nonXui = append(w.nonXui, nonXuiItem{Site: st, Source: src.ref, Category: "predeclared", TypeText: text})
		return
	}
	// External (non-XUI) named types: stdlib and third-party modules.
	if !isXUI(tn.Pkg().Path(), w.modulePath) {
		w.nonXui = append(w.nonXui, nonXuiItem{Site: st, Source: src.ref, Category: "external", TypeText: text, ReferencedPkg: tn.Pkg().Path()})
		return
	}
	// XUI-owned: must be in the node registry, else resolution is incomplete.
	dst, ok := w.registry[tn]
	if !ok {
		w.fail("XUI-owned type %s.%s referenced at %s is not a registered package-level node — stop, no artifact",
			tn.Pkg().Path(), tn.Name(), w.posString(id.Pos()))
		return
	}
	w.edges = append(w.edges, rawEdge{src: src.ref, dst: dst.ref, role: role, site: st})
}

func (w *walker) posString(p token.Pos) string {
	pos := w.fset.Position(p)
	return fmt.Sprintf("%s:%d:%d", relOr(w.absSource, pos.Filename), pos.Line, pos.Column)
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

func groupForward(edges []rawEdge) []forwardEntry {
	type group struct {
		sites []site
	}
	bySrc := map[nodeRef]map[nodeRef]map[string]*group{}
	for _, e := range edges {
		m, ok := bySrc[e.src]
		if !ok {
			m = map[nodeRef]map[string]*group{}
			bySrc[e.src] = m
		}
		rm, ok := m[e.dst]
		if !ok {
			rm = map[string]*group{}
			m[e.dst] = rm
		}
		g, ok := rm[e.role]
		if !ok {
			g = &group{}
			rm[e.role] = g
		}
		g.sites = append(g.sites, e.site)
	}
	out := make([]forwardEntry, 0, len(bySrc))
	for src, m := range bySrc {
		refs := make([]edgeGroup, 0, len(m))
		outgoing := 0
		for dst, rm := range m {
			for role, g := range rm {
				ss := sortedSites(g.sites)
				refs = append(refs, edgeGroup{Type: dst, Role: role, SiteCount: len(ss), Sites: ss})
				outgoing += len(ss)
			}
		}
		sort.Slice(refs, func(i, j int) bool {
			if c := compareNodeRef(refs[i].Type, refs[j].Type); c != 0 {
				return c < 0
			}
			return refs[i].Role < refs[j].Role
		})
		out = append(out, forwardEntry{Node: src, OutgoingCount: outgoing, Referenced: refs})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return compareNodeRef(out[i].Node, out[j].Node) < 0
	})
	return out
}

func groupReverse(edges []rawEdge) []reverseEntry {
	type group struct {
		sites []site
	}
	byDst := map[nodeRef]map[nodeRef]map[string]*group{}
	for _, e := range edges {
		m, ok := byDst[e.dst]
		if !ok {
			m = map[nodeRef]map[string]*group{}
			byDst[e.dst] = m
		}
		rm, ok := m[e.src]
		if !ok {
			rm = map[string]*group{}
			m[e.src] = rm
		}
		g, ok := rm[e.role]
		if !ok {
			g = &group{}
			rm[e.role] = g
		}
		g.sites = append(g.sites, e.site)
	}
	out := make([]reverseEntry, 0, len(byDst))
	for dst, m := range byDst {
		srcs := make([]sourceGroup, 0, len(m))
		incoming := 0
		for src, rm := range m {
			for role, g := range rm {
				ss := sortedSites(g.sites)
				srcs = append(srcs, sourceGroup{Source: src, Role: role, SiteCount: len(ss), Sites: ss})
				incoming += len(ss)
			}
		}
		sort.Slice(srcs, func(i, j int) bool {
			if c := compareNodeRef(srcs[i].Source, srcs[j].Source); c != 0 {
				return c < 0
			}
			return srcs[i].Role < srcs[j].Role
		})
		out = append(out, reverseEntry{Type: dst, IncomingCount: incoming, ReferencedBy: srcs})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return compareNodeRef(out[i].Type, out[j].Type) < 0
	})
	return out
}

func buildNodeInventory(registry map[types.Object]*nodeInfo, edges []rawEdge) []nodeEntry {
	outCount := map[string]int{}
	for _, e := range edges {
		outCount[nodeKey(e.src)]++
	}
	out := make([]nodeEntry, 0, len(registry))
	for _, ni := range registry {
		out = append(out, nodeEntry{Node: ni.ref, OutgoingSiteCount: outCount[nodeKey(ni.ref)]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		return compareNodeRef(out[i].Node, out[j].Node) < 0
	})
	return out
}

func sortedSites(s []site) []site {
	sort.SliceStable(s, func(i, j int) bool { return compareSite(s[i], s[j]) < 0 })
	return s
}

func compareNodeRef(a, b nodeRef) int {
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

func nodeKey(r nodeRef) string {
	return refKey(r)
}

func edgeKey(src, dst nodeRef, role string) string {
	return refKey(src) + "\x01" + refKey(dst) + "\x01" + role
}

func pairKey(src, dst nodeRef) string {
	return refKey(src) + "\x01" + refKey(dst)
}

func refKey(r nodeRef) string {
	return fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%d", r.PackagePath, r.Receiver, r.Name, r.Kind, r.Line, r.Column)
}

// exprText renders a verbatim source snippet of a type expression via
// go/format (AST-derived, mechanical; never a guess about the type).
func exprText(fset *token.FileSet, node ast.Node) string {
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
	NotWalked string `json:"not_walked"`
}

type fullMeta struct {
	TaskID            string     `json:"task_id"`
	SourceBaseCommit  string     `json:"source_base_commit"`
	ModulePath        string     `json:"module_path"`
	GoDirective       string     `json:"go_directive"`
	Generator         string     `json:"generator"`
	ProdGoFileCount   int        `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string     `json:"prod_go_files_sha256"`
	GoModSHA256       string     `json:"go_mod_sha256"`
	GoSumSHA256       string     `json:"go_sum_sha256"`
	PackageCount      int        `json:"package_count"`
	Packages          []string   `json:"packages"`
	NodeModel         string     `json:"node_model"`
	NodeKey           string     `json:"node_key"`
	EdgeModel         string     `json:"edge_model"`
	RoleModel         string     `json:"role_model"`
	ResolutionModel   string     `json:"resolution_model"`
	CycleModel        string     `json:"cycle_model"`
	Exclusions        exclusions `json:"exclusions"`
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
	GoModSHA256       string `json:"go_mod_sha256"`
	GoSumSHA256       string `json:"go_sum_sha256"`
	PackageCount      int    `json:"package_count"`
}

type nodesPayload struct {
	Provenance provenance  `json:"provenance"`
	MetaRef    string      `json:"meta_ref"`
	NodeCount  int         `json:"node_count"`
	Nodes      []nodeEntry `json:"nodes"`
}

type forwardPayload struct {
	Provenance provenance     `json:"provenance"`
	MetaRef    string         `json:"meta_ref"`
	NodeCount  int            `json:"node_count"`
	Edges      []forwardEntry `json:"nodes"`
}

type reversePayload struct {
	Provenance          provenance     `json:"provenance"`
	MetaRef             string         `json:"meta_ref"`
	ReferencedTypeCount int            `json:"referenced_type_count"`
	Types               []reverseEntry `json:"types"`
}

type nonXuiPayload struct {
	Provenance     provenance   `json:"provenance"`
	MetaRef        string       `json:"meta_ref"`
	ReferenceCount int          `json:"reference_count"`
	Items          []nonXuiItem `json:"items"`
}

type summaryPayload struct {
	Meta           fullMeta       `json:"meta"`
	Counts         graphCounts    `json:"counts"`
	Reconciliation reconciliation `json:"reconciliation"`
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
