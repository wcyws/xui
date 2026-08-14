// Command ZSB-C01 builds an exact offline reverse index from XUI-owned
// PRODUCTION Go declarations to their production reference sites, using Go
// parser + go/types OBJECT IDENTITY (go/types Object), never text/name matching.
//
// Declaration set (XUI-owned production): every package-level top-level Go
// declaration in a production file whose package import path is rooted at the
// module path. Kinds: func, method, type, var, const.
//
// Stable declaration key: package import path + receiver (empty for
// func/type/var/const; base receiver type name for methods) + name + kind.
//
// For every declaration the tool records its production reference sites: exact
// repo-relative file + line + column + how referenced (call|conversion|
// selector|address|assign|type|read, derived mechanically from the
// identifier's immediate AST parent and the object kind). Every emitted site is
// resolved by go/types object identity (Info.Uses) to exactly one indexed
// declaration object; references not resolvable this way (reflection,
// //go:linkname, runtime string lookup, dynamic dispatch to non-indexed
// interface methods, references in test/generated/vendor/sidecar files) are
// excluded by construction and never guessed.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <references.json> [-tsv <references.tsv>]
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
	"strings"

	"golang.org/x/tools/go/packages"
)

// generatedRe is the canonical Go-toolchain "generated file" marker. A file is
// treated as generated when one of its header lines (the comment block preceding
// the package clause) matches this regexp. Matches go/build.parseFileHeader.
var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

const generatorPath = "zcode_docs/tools/ZSB-C01"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-c01:", err)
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

	// --- Build the reverse index.
	index, declCount, siteCount, err := buildIndex(xui, absSource)
	if err != nil {
		return err
	}

	// --- Emit JSON artifact.
	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	meta := metaBlock{
		TaskID:            "ZSB-C01",
		SourceBaseCommit:  *sourceCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		DeclarationCount:  declCount,
		ReferenceSiteCount: siteCount,
		DeclarationModel: "package-level top-level Go declarations (func, method, type, var, " +
			"const) in production files whose package import path is rooted at the module path; " +
			"methods are concrete methods declared with a receiver (FuncDecl.Recv != nil); " +
			"interface methods are part of their interface type declaration and are not indexed " +
			"as standalone declarations",
		DeclarationKey: "package_path + receiver + name + kind; receiver is the base receiver " +
			"type name (pointer and type-argument syntax stripped) for methods, empty for " +
			"func/type/var/const; kind in {func,method,type,var,const}",
		ResolutionModel: "every reference site is resolved by go/types object identity (Info.Uses) " +
			"to exactly one indexed declaration object; references not resolvable this way " +
			"(reflection, //go:linkname, runtime string lookup, dynamic dispatch to non-indexed " +
			"interface methods, references in test/generated/vendor/sidecar files) are excluded by " +
			"construction and are never guessed or inferred",
	}
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)
	meta.HowClassification = "call|conversion|selector|address|assign|type|read, derived " +
		"mechanically from the identifier's immediate AST parent and the object kind; never guessed"
	meta.HowTags = map[string]string{
		"call":       "identifier is the function/method invoked (CallExpr.Fun, direct or via selector)",
		"conversion": "TypeName used in a type conversion, direct T(...) or qualified pkg.T(...)",
		"selector":   "identifier is the Sel of a SelectorExpr (field/method/package-member access via '.') and is not invoked",
		"address":    "identifier is the operand of unary '&' (address-of)",
		"assign":     "identifier is an assignment target (AssignStmt.Lhs or IncDecStmt.X)",
		"type":       "TypeName referenced in any other (type) position (annotation, composite literal, assertion, index, etc.)",
		"read":       "value referenced in any other expression position (argument, operand, RHS)",
	}

	artifact := artifactBlock{Meta: meta, Declarations: index}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, index); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-c01: %d packages, %d declarations, %d reference sites -> %s (sha256 %s)\n",
		len(pkgPaths), declCount, siteCount, *out, jsonSum)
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

// ----------------------------- Index building -----------------------------

type declaration struct {
	PackagePath       string `json:"package_path"`
	Receiver          string `json:"receiver"`
	Name              string `json:"name"`
	Kind              string `json:"kind"`
	DeclarationFile   string `json:"declaration_file"`
	DeclarationLine   int    `json:"declaration_line"`
	DeclarationColumn int    `json:"declaration_column"`
	ReferenceCount    int    `json:"reference_count"`
	ReferenceSites    []site `json:"reference_sites"`
}

type site struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	How    string `json:"how"`
}

func buildIndex(pkgs []*packages.Package, absSource string) ([]declaration, int, int, error) {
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

	type declRec struct {
		d   declaration
		obj types.Object
	}
	byObj := map[types.Object]*declRec{}

	// Pass 1: enumerate package-level declarations from top-level AST decls.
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
				case *ast.FuncDecl:
					obj := info.Defs[dd.Name]
					if obj == nil {
						continue
					}
					kind := "func"
					receiver := ""
					if dd.Recv != nil && len(dd.Recv.List) > 0 {
						kind = "method"
						receiver = receiverBaseName(dd.Recv.List[0].Type)
					}
					pos := fset.Position(dd.Name.Pos())
					rec := &declRec{obj: obj, d: declaration{
						PackagePath:       p.PkgPath,
						Receiver:          receiver,
						Name:              dd.Name.Name,
						Kind:              kind,
						DeclarationFile:   relOr(absSource, pos.Filename),
						DeclarationLine:   pos.Line,
						DeclarationColumn: pos.Column,
						ReferenceSites:    []site{},
					}}
					byObj[obj] = rec
				case *ast.GenDecl:
					for _, spec := range dd.Specs {
						switch sp := spec.(type) {
						case *ast.TypeSpec:
							obj := info.Defs[sp.Name]
							if obj == nil {
								continue
							}
							pos := fset.Position(sp.Name.Pos())
							byObj[obj] = &declRec{obj: obj, d: declaration{
								PackagePath:       p.PkgPath,
								Receiver:          "",
								Name:              sp.Name.Name,
								Kind:              "type",
								DeclarationFile:   relOr(absSource, pos.Filename),
								DeclarationLine:   pos.Line,
								DeclarationColumn: pos.Column,
								ReferenceSites:    []site{},
							}}
						case *ast.ValueSpec:
							kind := "var"
							if dd.Tok == token.CONST {
								kind = "const"
							}
							for _, name := range sp.Names {
								obj := info.Defs[name]
								if obj == nil {
									continue
								}
								pos := fset.Position(name.Pos())
								byObj[obj] = &declRec{obj: obj, d: declaration{
									PackagePath:       p.PkgPath,
									Receiver:          "",
									Name:              name.Name,
									Kind:              kind,
									DeclarationFile:   relOr(absSource, pos.Filename),
									DeclarationLine:   pos.Line,
									DeclarationColumn: pos.Column,
									ReferenceSites:    []site{},
								}}
							}
						}
					}
				}
			}
		}
	}

	// Pass 2: enumerate reference sites by walking each production AST file with
	// parent tracking; classify each use of an indexed object.
	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			w := &parentWalker{
				onIdent: func(id *ast.Ident, parent, grandparent ast.Node) {
					obj := info.Uses[id]
					if obj == nil {
						return
					}
					rec, ok := byObj[obj]
					if !ok {
						return
					}
					pos := fset.Position(id.Pos())
					if !isProd(pos.Filename) {
						return
					}
					rec.d.ReferenceSites = append(rec.d.ReferenceSites, site{
						File:   relOr(absSource, pos.Filename),
						Line:   pos.Line,
						Column: pos.Column,
						How:    classify(id, parent, grandparent, obj),
					})
				},
			}
			ast.Walk(w, file)
		}
	}

	// Sort reference sites and assemble sorted declaration list.
	out := make([]declaration, 0, len(byObj))
	siteCount := 0
	for _, rec := range byObj {
		sites := rec.d.ReferenceSites
		sort.SliceStable(sites, func(i, j int) bool {
			if sites[i].File != sites[j].File {
				return sites[i].File < sites[j].File
			}
			if sites[i].Line != sites[j].Line {
				return sites[i].Line < sites[j].Line
			}
			if sites[i].Column != sites[j].Column {
				return sites[i].Column < sites[j].Column
			}
			return sites[i].How < sites[j].How
		})
		rec.d.ReferenceSites = sites
		rec.d.ReferenceCount = len(sites)
		siteCount += len(sites)
		out = append(out, rec.d)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.PackagePath != b.PackagePath {
			return a.PackagePath < b.PackagePath
		}
		if a.Receiver != b.Receiver {
			return a.Receiver < b.Receiver
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		// Deterministic tiebreaker for declarations that share the stable key
		// (only blank-identifier "_" declarations can collide within a package).
		// Two declarations cannot share file+line+column, so this fully removes
		// any dependence on map iteration order.
		if a.DeclarationFile != b.DeclarationFile {
			return a.DeclarationFile < b.DeclarationFile
		}
		if a.DeclarationLine != b.DeclarationLine {
			return a.DeclarationLine < b.DeclarationLine
		}
		return a.DeclarationColumn < b.DeclarationColumn
	})
	return out, len(out), siteCount, nil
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

// classify derives the "how referenced" tag from the identifier's immediate AST
// parent and grandparent plus the object kind. Mechanically deterministic;
// never guesses.
func classify(id *ast.Ident, parent, grandparent ast.Node, obj types.Object) string {
	if sel, ok := parent.(*ast.SelectorExpr); ok && id == sel.Sel {
		if call, ok := grandparent.(*ast.CallExpr); ok && call.Fun == sel {
			// Qualified type conversion pkg.T(x): the selector names a type and is
			// the function position of a call.
			if _, ok := obj.(*types.TypeName); ok {
				return "conversion"
			}
			return "call"
		}
		return "selector"
	}
	if call, ok := parent.(*ast.CallExpr); ok && call.Fun == id {
		if _, ok := obj.(*types.TypeName); ok {
			return "conversion"
		}
		return "call"
	}
	if u, ok := parent.(*ast.UnaryExpr); ok && u.Op == token.AND && u.X == id {
		return "address"
	}
	if a, ok := parent.(*ast.AssignStmt); ok {
		for _, lhs := range a.Lhs {
			if lhs == id {
				return "assign"
			}
		}
	}
	if inc, ok := parent.(*ast.IncDecStmt); ok && inc.X == id {
		return "assign"
	}
	if _, ok := obj.(*types.TypeName); ok {
		return "type"
	}
	return "read"
}

// parentWalker walks an AST maintaining an ancestor stack so each Ident knows
// its immediate parent and grandparent node.
type parentWalker struct {
	stack  []ast.Node
	onIdent func(id *ast.Ident, parent, grandparent ast.Node)
}

func (w *parentWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	if id, ok := node.(*ast.Ident); ok {
		var parent, grandparent ast.Node
		if n := len(w.stack); n >= 1 {
			parent = w.stack[n-1]
		}
		if n := len(w.stack); n >= 2 {
			grandparent = w.stack[n-2]
		}
		w.onIdent(id, parent, grandparent)
	}
	w.stack = append(w.stack, node)
	return w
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
	TaskID             string            `json:"task_id"`
	SourceBaseCommit   string            `json:"source_base_commit"`
	ModulePath         string            `json:"module_path"`
	GoDirective        string            `json:"go_directive"`
	Generator          string            `json:"generator"`
	ProdGoFileCount    int               `json:"prod_go_file_count"`
	ProdGoFilesSHA256  string            `json:"prod_go_files_sha256"`
	PackageCount       int               `json:"package_count"`
	Packages           []string          `json:"packages"`
	DeclarationCount   int               `json:"declaration_count"`
	ReferenceSiteCount int               `json:"reference_site_count"`
	DeclarationModel   string            `json:"declaration_model"`
	DeclarationKey     string            `json:"declaration_key"`
	ResolutionModel    string            `json:"resolution_model"`
	Exclusions         exclusions        `json:"exclusions"`
	HowClassification  string            `json:"how_classification"`
	HowTags            map[string]string `json:"how_tags"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type artifactBlock struct {
	Meta         metaBlock     `json:"meta"`
	Declarations []declaration `json:"declarations"`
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

func writeTSV(path string, decls []declaration) error {
	var buf bytes.Buffer
	buf.WriteString("package_path\treceiver\tname\tkind\tdeclaration_file\tdeclaration_line\treference_file\treference_line\treference_column\thow\n")
	for _, d := range decls {
		for _, s := range d.ReferenceSites {
			fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%s\t%d\t%s\t%d\t%d\t%s\n",
				d.PackagePath, d.Receiver, d.Name, d.Kind, d.DeclarationFile, d.DeclarationLine,
				s.File, s.Line, s.Column, s.How)
		}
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
