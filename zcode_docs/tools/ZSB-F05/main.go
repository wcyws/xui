// Command ZSB-F05 builds the CONSTANT + RESOLVED-USE INDEX of XUI-owned
// PRODUCTION Go constants, using golang.org/x/tools/go/packages + go/types
// OBJECT IDENTITY (go/types Object), never text/name matching.
//
// It records every production constant declaration (package-level AND
// function-local): package, name, repo-relative position, scope, const-block
// position (group/single, spec index = iota value, uses_iota), type facts
// (untyped/typed, type string, basic kind) and exact value (go/constant) plus
// the verbatim expression classified as literal/computed/implicit_repeat, and
// every resolved production use site of the constant with its context (func /
// const_init / var_init / type_expr).
//
// Constant-object identifier uses that do NOT resolve to a declared production
// constant are recorded SEPARATELY in the unresolved/dynamic artifact:
// universe (true/false/iota, identified by pointer identity against
// types.Universe) and external (stdlib / other-module constants). Never guessed.
//
// Resolution is by object identity only within a single packages.Load call:
//   - declarations come from types.Info.Defs[ValueSpec.Name] (*types.Const);
//   - uses come from types.Info.Uses[Ident] and are matched against the
//     declared set by POINTER IDENTITY;
//   - iota is detected by pointer identity to types.Universe.Lookup("iota").
//
// Provenance: the generator takes -source <checkout>, -source-commit <sha> and
// -mailbox-base <sha> and BEFORE any analysis verifies the checkout is a git
// work tree whose HEAD exactly equals the declared commit and whose working
// tree is clean. On any mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -mailbox-base <sha> -out <dir>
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

const generatorPath = "zcode_docs/tools/ZSB-F05"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-f05:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	mailboxBase := flag.String("mailbox-base", "", "mailbox base commit the analysis branch sits on (required, recorded for provenance)")
	out := flag.String("out", "", "output artifact DIRECTORY (required)")
	flag.Parse()

	if strings.TrimSpace(*source) == "" {
		return fmt.Errorf("-source is required")
	}
	if strings.TrimSpace(*sourceCommit) == "" {
		return fmt.Errorf("-source-commit is required (mandatory)")
	}
	if strings.TrimSpace(*mailboxBase) == "" {
		return fmt.Errorf("-mailbox-base is required (mandatory)")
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
	prodFilesSHA, inputs, err := hashProdFiles(absSource, prodFiles)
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

	// --- Build the constant + use index.
	idx, err := buildIndex(xui, absSource, modulePath)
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
		TaskID:            "ZSB-F05",
		SourceBaseCommit:  *sourceCommit,
		MailboxBaseCommit: strings.TrimSpace(*mailboxBase),
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		Inputs:            inputs,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		DeclarationCount:  idx.counts.DeclarationCount,
		DeclarationModel: "every *types.Const defined by a production constant declaration " +
			"(types.Info.Defs over each ValueSpec name of a const GenDecl): package-level AND " +
			"function-local constants. Blank names define no object and are not counted.",
		DeclarationKey: "package_path + name + file:line:column (position-disambiguated); " +
			"use_count/uses are the resolved production use sites of that exact object",
		BlockModel: "each const GenDecl is a block: \"group\" (parenthesized, possibly several " +
			"specs) or \"single\" (unparenthesized). The iota value of a spec equals its 0-based " +
			"spec_index within the GenDecl (recorded as iota_value). uses_iota is detected by " +
			"pointer identity between types.Info.Uses[ident] and the types.Universe iota " +
			"constant — never by the identifier text.",
		ValueModel: "value_exact is go/constant ExactString of the go/types-computed " +
			"types.Const.Val(); value_kind is the go/constant Kind. typed=false iff the " +
			"constant's underlying basic type has the IsUntyped bit (untyped constants); type is " +
			"the declared type rendered with package-NAME qualifiers; basic_kind is the " +
			"underlying basic kind.",
		ExprKindModel: "expr_kind classifies the value expression AST: literal = exactly one " +
			"BasicLit (parentheses unwrapped); implicit_repeat = the spec omits the expression " +
			"and inherits the previous spec of the block; computed = anything else (identifiers, " +
			"operators, conversions, iota). expr_text is the verbatim AST-rendered source.",
		UseModel: "every production Ident whose types.Info.Uses entry is a *types.Const is " +
			"classified exactly once: a resolved use site when the object is pointer-identical " +
			"to a declared production constant, otherwise unresolved (see unresolved_model). " +
			"Each use records its site position and context: func (inside a top-level FuncDecl; " +
			"function literals attribute to the enclosing named function), const_init (value " +
			"expression of a package-level const spec), var_init (package-level var initializer), " +
			"type_expr (package-level type declaration), other (none expected).",
		UnresolvedModel: "constant-object identifier uses that do NOT resolve to a declared " +
			"production constant, categorized mechanically and disjointly: universe (object " +
			"pointer-identical to types.Universe true/false/iota) and external (a *types.Const " +
			"of a non-production package, e.g. stdlib time.Second). Recorded SEPARATELY, never " +
			"guessed.",
		Exclusions: exclusions{
			TestFiles: "*_test.go",
			Vendor:    "vendor/",
			Sidecar:   "zcode_docs/",
			Generated: "files whose header comment block contains a line matching " +
				fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount),
		},
	}

	prov := provenance{
		TaskID:            meta.TaskID,
		SourceBaseCommit:  meta.SourceBaseCommit,
		MailboxBaseCommit: meta.MailboxBaseCommit,
		ModulePath:        meta.ModulePath,
		GoDirective:       meta.GoDirective,
		Generator:         meta.Generator,
		ProdGoFileCount:   meta.ProdGoFileCount,
		ProdGoFilesSHA256: meta.ProdGoFilesSHA256,
		PackageCount:      meta.PackageCount,
	}

	// constants.json
	cp := constantsPayload{Provenance: prov, MetaRef: "summary.json#meta", ConstantCount: len(idx.constants), Constants: idx.constants}
	if err := writeJSON(filepath.Join(absOut, "constants.json"), cp); err != nil {
		return fmt.Errorf("write constants.json: %w", err)
	}
	// constants.tsv
	if err := writeTSV(filepath.Join(absOut, "constants.tsv"), idx.constants); err != nil {
		return fmt.Errorf("write constants.tsv: %w", err)
	}
	// unresolved_dynamic.json
	ud := unresolvedPayload{
		Provenance:    prov,
		MetaRef:       "summary.json#meta",
		ExternalCount: idx.counts.ExternalUseCount,
		UniverseCount: idx.counts.UniverseUseCount,
		Items:         idx.unresolved,
	}
	if err := writeJSON(filepath.Join(absOut, "unresolved_dynamic.json"), ud); err != nil {
		return fmt.Errorf("write unresolved_dynamic.json: %w", err)
	}
	// summary.json (canonical full meta + reconciled counts)
	summary := summaryPayload{Meta: meta, Counts: idx.counts}
	if err := writeJSON(filepath.Join(absOut, "summary.json"), summary); err != nil {
		return fmt.Errorf("write summary.json: %w", err)
	}

	// Report hashes.
	names := []string{"constants.json", "constants.tsv", "unresolved_dynamic.json", "summary.json"}
	fmt.Printf("zsb-f05: %d packages, %d constant declarations (%d package-level, %d local), %d resolved use sites, %d unresolved constant-object uses (%d external, %d universe) -> %s\n",
		len(pkgPaths), idx.counts.DeclarationCount, idx.counts.PackageLevelCount, idx.counts.LocalCount,
		idx.counts.ResolvedUseSiteCount, idx.counts.ExternalUseCount+idx.counts.UniverseUseCount,
		idx.counts.ExternalUseCount, idx.counts.UniverseUseCount, absOut)
	for _, n := range names {
		sum, err := sha256File(filepath.Join(absOut, n))
		if err != nil {
			return err
		}
		fmt.Printf("zsb-f05:   %s  sha256 %s\n", n, sum)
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

// inputHash is one production input file with its content sha256.
type inputHash struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// hashProdFiles computes the stable input hash: sha256 over the concatenation
// of "relpath\n<file-content-sha256>\n" for every production file (sorted),
// plus the full input list (production files + go.mod + go.sum) with hashes.
func hashProdFiles(absSource string, prodFiles []string) (string, []inputHash, error) {
	var buf bytes.Buffer
	inputs := make([]inputHash, 0, len(prodFiles)+2)
	hashOne := func(p string) (string, error) {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", p, err)
		}
		sum := sha256.Sum256(content)
		return hex.EncodeToString(sum[:]), nil
	}
	for _, p := range prodFiles {
		sum, err := hashOne(p)
		if err != nil {
			return "", nil, err
		}
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(sum)
		buf.WriteByte('\n')
		inputs = append(inputs, inputHash{Path: p, SHA256: sum})
	}
	for _, p := range []string{"go.mod", "go.sum"} {
		sum, err := hashOne(p)
		if err != nil {
			return "", nil, err
		}
		inputs = append(inputs, inputHash{Path: p, SHA256: sum})
	}
	all := sha256.Sum256(buf.Bytes())
	return hex.EncodeToString(all[:]), inputs, nil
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

// ----------------------------- Index building -----------------------------

// funcRef is the stable, position-disambiguated reference to a top-level
// function or method (used as the enclosing function of local constants and of
// use sites with context "func").
type funcRef struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // func | method
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
}

type blockInfo struct {
	Kind      string `json:"kind"` // group | single
	File      string `json:"file"`
	Line      int    `json:"line"` // line of the const keyword
	SpecIndex int    `json:"spec_index"`
	SpecCount int    `json:"spec_count"`
}

type useSite struct {
	File     string   `json:"file"`
	Line     int      `json:"line"`
	Column   int      `json:"column"`
	Context  string   `json:"context"` // func | const_init | var_init | type_expr | other
	Function *funcRef `json:"function"`
}

type constRecord struct {
	PackagePath       string    `json:"package_path"`
	Name              string    `json:"name"`
	File              string    `json:"file"`
	Line              int       `json:"line"`
	Column            int       `json:"column"`
	Scope             string    `json:"scope"` // package_level | local
	EnclosingFunction *funcRef  `json:"enclosing_function"`
	Block             blockInfo `json:"block"`
	IotaValue         int       `json:"iota_value"` // == block.spec_index (the spec's iota)
	UsesIota          bool      `json:"uses_iota"`
	Typed             bool      `json:"typed"`
	Type              string    `json:"type"`
	BasicKind         string    `json:"basic_kind"`
	ValueKind         string    `json:"value_kind"`  // go/constant Kind
	ValueExact        string    `json:"value_exact"` // go/constant ExactString
	ExprKind          string    `json:"expr_kind"`   // literal | computed | implicit_repeat
	ExprText          string    `json:"expr_text"`
	UseCount          int       `json:"use_count"`
	Uses              []useSite `json:"uses"`
}

type unresolvedItem struct {
	Site      useSite `json:"site"`
	Category  string  `json:"category"` // external | universe
	NameText  string  `json:"name_text"`
	ConstPkg  string  `json:"const_pkg,omitempty"`
	ConstName string  `json:"const_name"`
}

type indexCounts struct {
	DeclarationCount     int            `json:"declaration_count"`
	PackageLevelCount    int            `json:"package_level_count"`
	LocalCount           int            `json:"local_count"`
	ConstBlockCount      int            `json:"const_block_count"` // const GenDecls (group + single)
	GroupedBlockCount    int            `json:"grouped_block_count"`
	SingleDeclBlockCount int            `json:"single_decl_block_count"`
	IotaDeclCount        int            `json:"iota_using_declaration_count"`
	IotaBlockCount       int            `json:"iota_block_count"` // blocks with >=1 spec using iota
	TypedCount           int            `json:"typed_count"`
	UntypedCount         int            `json:"untyped_count"`
	ExprKindCounts       map[string]int `json:"expr_kind_counts"`
	ValueKindCounts      map[string]int `json:"value_kind_counts"`
	ResolvedUseSiteCount int            `json:"resolved_use_site_count"`
	UseSiteContextCounts map[string]int `json:"use_site_context_counts"`
	UsedConstantCount    int            `json:"used_constant_count"`   // declarations with >=1 use
	UnusedConstantCount  int            `json:"unused_constant_count"` // declarations with 0 uses
	ExternalUseCount     int            `json:"external_use_count"`
	UniverseUseCount     int            `json:"universe_use_count"`
	UniverseNameCounts   map[string]int `json:"universe_name_counts"`         // true | false | iota
	TotalConstObjectUses int            `json:"total_const_object_use_count"` // resolved + external + universe
}

type constIndex struct {
	constants  []constRecord
	unresolved []unresolvedItem
	counts     indexCounts
}

// walker performs a deterministic in-order traversal of one production file,
// maintaining (a) the enclosing top-level FuncDecl reference and (b) the
// package-level declaration context. It is run twice per file: pass A records
// constant declarations; pass B records constant-object identifier uses (so a
// use of a constant declared later in the same file still resolves).
type walker struct {
	fset      *token.FileSet
	info      *types.Info
	absSource string
	pkgPath   string
	funcRefs  map[*ast.FuncDecl]*funcRef
	declared  map[*types.Const]*constRecord
	universe  map[types.Object]string // universe const object -> name (true/false/iota)

	recordDecls bool
	recordUses  bool

	onBlock func(gd *ast.GenDecl, info *types.Info) // pass A: block bookkeeping (once per GenDecl)
	newDecl func(r *constRecord)

	curFunc *funcRef
	ctxKind string // const_init | var_init | type_expr while inside a package-level decl

	newUse        func(rec *constRecord, st useSite)
	newUnresolved func(obj *types.Const, st useSite, nameText string)

	recordedIdents map[*ast.Ident]bool // pass B double-record guard
}

func (w *walker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	switch n := node.(type) {
	case *ast.FuncDecl:
		// Push enclosing function context, walk body, restore.
		prevFunc := w.curFunc
		prevCtx := w.ctxKind
		w.curFunc = w.funcRefs[n]
		w.ctxKind = "func"
		if n.Body != nil {
			ast.Walk(w, n.Body)
		}
		w.curFunc = prevFunc
		w.ctxKind = prevCtx
		return nil // already walked children
	case *ast.GenDecl:
		if n.Tok == token.CONST && w.recordDecls {
			w.recordConstBlock(n)
		}
		prevCtx := w.ctxKind
		if w.curFunc == nil {
			switch n.Tok {
			case token.CONST:
				w.ctxKind = "const_init"
			case token.VAR:
				w.ctxKind = "var_init"
			case token.TYPE:
				w.ctxKind = "type_expr"
			}
		}
		for _, s := range n.Specs {
			ast.Walk(w, s)
		}
		w.ctxKind = prevCtx
		return nil // already walked children
	case *ast.Ident:
		if w.recordUses {
			w.handleIdent(n, nil)
		}
		return w
	case *ast.SelectorExpr:
		// Record the Sel against the full selector text (e.g. "time.Second")
		// before the generic descent reaches the Sel ident again.
		if w.recordUses {
			w.handleIdent(n.Sel, n)
		}
		return w
	}
	return w
}

// handleIdent records one constant-object identifier use, if the identifier
// denotes a *types.Const. sel is the enclosing SelectorExpr for a
// package-qualified reference (name_text becomes the full selector).
func (w *walker) handleIdent(id *ast.Ident, sel *ast.SelectorExpr) {
	if w.recordedIdents[id] {
		return
	}
	w.recordedIdents[id] = true
	obj := w.info.Uses[id]
	c, ok := obj.(*types.Const)
	if !ok {
		return
	}
	pos := w.fset.Position(id.Pos())
	st := useSite{
		File:     relOr(w.absSource, pos.Filename),
		Line:     pos.Line,
		Column:   pos.Column,
		Context:  w.currentContext(),
		Function: w.curFunc,
	}
	if rec, ok := w.declared[c]; ok {
		w.newUse(rec, st)
		return
	}
	nameText := id.Name
	if sel != nil {
		nameText = renderExpr(w.fset, sel)
	}
	if name, ok := w.universe[obj]; ok {
		w.newUnresolved(c, st, name)
		return
	}
	w.newUnresolved(c, st, nameText)
}

func (w *walker) currentContext() string {
	if w.curFunc != nil {
		return "func"
	}
	if w.ctxKind != "" {
		return w.ctxKind
	}
	return "other"
}

// recordConstBlock records one const GenDecl's ValueSpec names.
func (w *walker) recordConstBlock(gd *ast.GenDecl) {
	if w.onBlock != nil {
		w.onBlock(gd, w.info)
	}
	pos := w.fset.Position(gd.Pos())
	blockKind := "single"
	if gd.Lparen.IsValid() {
		blockKind = "group"
	}
	for i, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		usesIota := specUsesIota(w.info, vs)
		for j, name := range vs.Names {
			obj, ok := w.info.Defs[name].(*types.Const)
			if !ok {
				continue // blank names define no object
			}
			exprKind, exprText := classifyValueExpr(w.fset, vs, j)
			npos := w.fset.Position(name.Pos())
			typed, typeStr, basicKind := constTypeFacts(obj)
			scope := "package_level"
			var fn *funcRef
			if w.curFunc != nil {
				scope = "local"
				r := *w.curFunc
				fn = &r
			}
			rec := &constRecord{
				PackagePath:       w.pkgPath,
				Name:              name.Name,
				File:              relOr(w.absSource, npos.Filename),
				Line:              npos.Line,
				Column:            npos.Column,
				Scope:             scope,
				EnclosingFunction: fn,
				Block: blockInfo{
					Kind:      blockKind,
					File:      relOr(w.absSource, pos.Filename),
					Line:      pos.Line,
					SpecIndex: i,
					SpecCount: len(gd.Specs),
				},
				IotaValue:  i,
				UsesIota:   usesIota,
				Typed:      typed,
				Type:       typeStr,
				BasicKind:  basicKind,
				ValueKind:  obj.Val().Kind().String(),
				ValueExact: obj.Val().ExactString(),
				ExprKind:   exprKind,
				ExprText:   exprText,
			}
			w.declared[obj] = rec
			w.newDecl(rec)
		}
	}
}

// specUsesIota reports whether any identifier in the spec's value expressions
// resolves (by pointer identity) to the universe iota constant.
func specUsesIota(info *types.Info, vs *ast.ValueSpec) bool {
	iotaObj := types.Universe.Lookup("iota")
	if iotaObj == nil {
		return false
	}
	for _, v := range vs.Values {
		found := false
		ast.Inspect(v, func(n ast.Node) bool {
			if found {
				return false
			}
			if id, ok := n.(*ast.Ident); ok {
				if info.Uses[id] == iotaObj {
					found = true
					return false
				}
			}
			return true
		})
		if found {
			return true
		}
	}
	return false
}

// classifyValueExpr returns the expr kind and verbatim text for the j-th name
// of the spec. literal = a single BasicLit (parentheses unwrapped);
// implicit_repeat = the spec omits the expression; computed = anything else.
func classifyValueExpr(fset *token.FileSet, vs *ast.ValueSpec, j int) (string, string) {
	if j >= len(vs.Values) {
		return "implicit_repeat", ""
	}
	e := vs.Values[j]
	if _, ok := unwrapParen(e).(*ast.BasicLit); ok {
		return "literal", renderExpr(fset, e)
	}
	return "computed", renderExpr(fset, e)
}

// constTypeFacts returns whether the constant has a typed (non-untyped) type,
// the declared type string (package-NAME qualified), and the underlying basic
// kind.
func constTypeFacts(obj *types.Const) (bool, string, string) {
	t := obj.Type()
	basic, ok := t.Underlying().(*types.Basic)
	basicKind := ""
	if ok {
		basicKind = basic.String() // e.g. "uint8", "untyped string"
	}
	untyped := ok && basic.Info()&types.IsUntyped != 0
	q := func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Name()
	}
	return !untyped, types.TypeString(t, q), basicKind
}

func buildIndex(pkgs []*packages.Package, absSource, modulePath string) (*constIndex, error) {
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

	universe := map[types.Object]string{}
	for _, n := range []string{"true", "false", "iota"} {
		if o := types.Universe.Lookup(n); o != nil {
			universe[o] = n
		}
	}

	idx := &constIndex{}
	declared := map[*types.Const]*constRecord{}
	var records []*constRecord

	// Block bookkeeping (each const GenDecl counted exactly once, any nesting).
	blockCount := 0
	groupedCount := 0
	iotaBlockCount := 0
	seenBlocks := map[*ast.GenDecl]bool{}
	onBlock := func(gd *ast.GenDecl, info *types.Info) {
		if seenBlocks[gd] {
			return
		}
		seenBlocks[gd] = true
		blockCount++
		if gd.Lparen.IsValid() {
			groupedCount++
		}
		for _, spec := range gd.Specs {
			if vs, ok := spec.(*ast.ValueSpec); ok && specUsesIota(info, vs) {
				iotaBlockCount++
				break
			}
		}
	}

	// fileFuncRefs returns the top-level FuncDecl refs of one file (shared by
	// both passes).
	fileFuncRefs := func(p *packages.Package, file *ast.File) map[*ast.FuncDecl]*funcRef {
		refs := map[*ast.FuncDecl]*funcRef{}
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			pos := p.Fset.Position(fd.Name.Pos())
			kind := "func"
			receiver := ""
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				kind = "method"
				receiver = receiverBaseName(fd.Recv.List[0].Type)
			}
			refs[fd] = &funcRef{
				PackagePath: p.PkgPath,
				Receiver:    receiver,
				Name:        fd.Name.Name,
				Kind:        kind,
				File:        relOr(absSource, pos.Filename),
				Line:        pos.Line,
				Column:      pos.Column,
			}
		}
		return refs
	}

	// Pass A: enumerate constant declarations (all const GenDecls, any nesting).
	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			w := &walker{
				fset:        fset,
				info:        info,
				absSource:   absSource,
				pkgPath:     p.PkgPath,
				funcRefs:    fileFuncRefs(p, file),
				declared:    declared,
				universe:    universe,
				recordDecls: true,
				onBlock:     onBlock,
				newDecl: func(r *constRecord) {
					records = append(records, r)
				},
			}
			ast.Walk(w, file)
		}
	}

	// Deterministic declaration order (stable pointers into `records`).
	sort.SliceStable(records, func(i, j int) bool {
		return compareConstRecord(records[i], records[j]) < 0
	})

	// Pass B: record every constant-object identifier use (appends mutate the
	// shared record pointers from pass A).
	recordedAll := map[*ast.Ident]bool{}
	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			w := &walker{
				fset:           fset,
				info:           info,
				absSource:      absSource,
				pkgPath:        p.PkgPath,
				funcRefs:       fileFuncRefs(p, file),
				declared:       declared,
				universe:       universe,
				recordUses:     true,
				recordedIdents: recordedAll,
				newUse: func(rec *constRecord, st useSite) {
					rec.Uses = append(rec.Uses, st)
				},
				newUnresolved: func(obj *types.Const, st useSite, nameText string) {
					pkg := ""
					if obj.Pkg() != nil {
						pkg = obj.Pkg().Path()
					}
					cat := "external"
					if _, isU := universe[obj]; isU {
						cat = "universe"
					}
					idx.unresolved = append(idx.unresolved, unresolvedItem{
						Site:      st,
						Category:  cat,
						NameText:  nameText,
						ConstPkg:  pkg,
						ConstName: obj.Name(),
					})
				},
			}
			ast.Walk(w, file)
		}
	}

	// Sort each record's uses deterministically; freeze value copies.
	idx.constants = make([]constRecord, len(records))
	for i, r := range records {
		us := r.Uses
		sort.SliceStable(us, func(a, b int) bool {
			return compareUseSite(us[a], us[b]) < 0
		})
		if us == nil {
			us = []useSite{} // emit [] rather than null for unused constants
		}
		r.Uses = us
		r.UseCount = len(us)
		idx.constants[i] = *r
	}
	sort.SliceStable(idx.unresolved, func(i, j int) bool {
		if c := compareUseSite(idx.unresolved[i].Site, idx.unresolved[j].Site); c != 0 {
			return c < 0
		}
		if idx.unresolved[i].Category != idx.unresolved[j].Category {
			return idx.unresolved[i].Category < idx.unresolved[j].Category
		}
		return idx.unresolved[i].ConstName < idx.unresolved[j].ConstName
	})

	// Counts.
	c := indexCounts{
		ExprKindCounts:       map[string]int{"literal": 0, "computed": 0, "implicit_repeat": 0},
		ValueKindCounts:      map[string]int{},
		UseSiteContextCounts: map[string]int{"func": 0, "const_init": 0, "var_init": 0, "type_expr": 0, "other": 0},
		UniverseNameCounts:   map[string]int{"true": 0, "false": 0, "iota": 0},
	}
	c.DeclarationCount = len(records)
	used := 0
	for _, r := range records {
		switch r.Scope {
		case "package_level":
			c.PackageLevelCount++
		case "local":
			c.LocalCount++
		}
		if r.UsesIota {
			c.IotaDeclCount++
		}
		if r.Typed {
			c.TypedCount++
		} else {
			c.UntypedCount++
		}
		c.ExprKindCounts[r.ExprKind]++
		c.ValueKindCounts[r.ValueKind]++
		c.ResolvedUseSiteCount += r.UseCount
		if r.UseCount > 0 {
			used++
		}
		for _, u := range r.Uses {
			c.UseSiteContextCounts[u.Context]++
		}
	}
	c.UsedConstantCount = used
	c.UnusedConstantCount = c.DeclarationCount - used
	c.ConstBlockCount = blockCount
	c.GroupedBlockCount = groupedCount
	c.SingleDeclBlockCount = blockCount - groupedCount
	c.IotaBlockCount = iotaBlockCount
	for _, u := range idx.unresolved {
		if u.Category == "external" {
			c.ExternalUseCount++
		} else {
			c.UniverseUseCount++
			c.UniverseNameCounts[u.ConstName]++
		}
	}
	c.TotalConstObjectUses = c.ResolvedUseSiteCount + c.ExternalUseCount + c.UniverseUseCount
	idx.counts = c
	return idx, nil
}

func compareConstRecord(a, b *constRecord) int {
	if a.PackagePath != b.PackagePath {
		if a.PackagePath < b.PackagePath {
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
	if a.Name != b.Name {
		if a.Name < b.Name {
			return -1
		}
		return 1
	}
	return 0
}

func compareUseSite(a, b useSite) int {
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

func unwrapParen(e ast.Expr) ast.Expr {
	for {
		pe, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = pe.X
	}
}

// renderExpr renders a verbatim source snippet of the expression via go/format
// (AST-derived, mechanical).
func renderExpr(fset *token.FileSet, node ast.Node) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return ""
	}
	s := buf.String()
	if len(s) > 200 {
		s = s[:200] + "…"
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
	TaskID            string      `json:"task_id"`
	SourceBaseCommit  string      `json:"source_base_commit"`
	MailboxBaseCommit string      `json:"mailbox_base_commit"`
	ModulePath        string      `json:"module_path"`
	GoDirective       string      `json:"go_directive"`
	Generator         string      `json:"generator"`
	ProdGoFileCount   int         `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string      `json:"prod_go_files_sha256"`
	Inputs            []inputHash `json:"inputs"`
	PackageCount      int         `json:"package_count"`
	Packages          []string    `json:"packages"`
	DeclarationCount  int         `json:"declaration_count"`
	DeclarationModel  string      `json:"declaration_model"`
	DeclarationKey    string      `json:"declaration_key"`
	BlockModel        string      `json:"block_model"`
	ValueModel        string      `json:"value_model"`
	ExprKindModel     string      `json:"expr_kind_model"`
	UseModel          string      `json:"use_model"`
	UnresolvedModel   string      `json:"unresolved_model"`
	Exclusions        exclusions  `json:"exclusions"`
}

// provenance is the compact, per-artifact provenance block (enough to verify
// each file independently; full models live in summary.json#meta).
type provenance struct {
	TaskID            string `json:"task_id"`
	SourceBaseCommit  string `json:"source_base_commit"`
	MailboxBaseCommit string `json:"mailbox_base_commit"`
	ModulePath        string `json:"module_path"`
	GoDirective       string `json:"go_directive"`
	Generator         string `json:"generator"`
	ProdGoFileCount   int    `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string `json:"prod_go_files_sha256"`
	PackageCount      int    `json:"package_count"`
}

type constantsPayload struct {
	Provenance    provenance    `json:"provenance"`
	MetaRef       string        `json:"meta_ref"`
	ConstantCount int           `json:"constant_count"`
	Constants     []constRecord `json:"constants"`
}

type unresolvedPayload struct {
	Provenance    provenance       `json:"provenance"`
	MetaRef       string           `json:"meta_ref"`
	ExternalCount int              `json:"external_count"`
	UniverseCount int              `json:"universe_count"`
	Items         []unresolvedItem `json:"items"`
}

type summaryPayload struct {
	Meta   fullMeta    `json:"meta"`
	Counts indexCounts `json:"counts"`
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

// writeTSV writes the flat one-row-per-constant table. Backslashes, newlines
// and tabs inside free-text fields are escaped so every record is exactly one
// line.
func writeTSV(path string, constants []constRecord) error {
	var buf bytes.Buffer
	buf.WriteString("package_path\tname\tfile\tline\tcolumn\tscope\tblock_kind\tblock_line\tspec_index\tspec_count\tiota_value\tuses_iota\ttyped\ttype\tbasic_kind\tvalue_kind\tvalue_exact\texpr_kind\texpr_text\tuse_count\n")
	esc := func(s string) string {
		s = strings.ReplaceAll(s, "\\", "\\\\")
		s = strings.ReplaceAll(s, "\n", "\\n")
		s = strings.ReplaceAll(s, "\t", "\\t")
		return s
	}
	for _, r := range constants {
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%d\t%d\t%s\t%s\t%d\t%d\t%d\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\n",
			r.PackagePath, r.Name, r.File, r.Line, r.Column, r.Scope,
			r.Block.Kind, r.Block.Line, r.Block.SpecIndex, r.Block.SpecCount, r.IotaValue,
			boolStr(r.UsesIota), boolStr(r.Typed), esc(r.Type), r.BasicKind, r.ValueKind,
			esc(r.ValueExact), r.ExprKind, esc(r.ExprText), r.UseCount)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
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
