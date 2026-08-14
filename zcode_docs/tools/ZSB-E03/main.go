// Command ZSB-E03 builds an exact offline index from XUI-owned PRODUCTION Go
// declarations to their TEST reference sites, using ONE go/packages load with
// tests enabled and go/types OBJECT IDENTITY (go/types Object via Info.Uses),
// never text/name matching. It complements ZSB-C01 (the production-only
// reference index).
//
// Inputs: all git-tracked production and *_test.go files plus go.mod/go.sum at
// the frozen source base.
//
// Declaration set (XUI-owned production): every package-level top-level Go
// declaration in a production file whose package import path is rooted at the
// module path. Kinds: func, method, type, var, const.
//
// Stable declaration key: package import path + receiver (empty for
// func/type/var/const; base receiver type name for methods) + name + kind
// (plus the declaration position as a uniqueness tiebreaker, which only ever
// separates distinct blank-identifier declarations).
//
// For every declaration the tool records its TEST reference sites: exact
// repo-relative file + line + column + how referenced (call|conversion|
// selector|address|assign|type|read), the containing test package with
// internal/external attribution, and the enclosing top-level function with a
// mechanical Test/Benchmark/Fuzz/Example/helper/package_top_level kind.
// Because the load enables Tests, each *_test.go file is type-checked exactly
// once — in its compiled variant: internal test files inside the
// "path [path.test]" variant, external (package foo_test) files inside the
// "path_test [path.test]" variant. Production declaration objects are
// enumerated from the production files of every variant in the SAME single
// load, so every test-file use resolves to exactly one production declaration
// object by pointer identity. References not resolvable this way (reflection,
// //go:linkname, runtime string lookup, dynamic dispatch recorded only in
// Info.Selections, and uses of test-local/stdlib/third-party objects) are
// never guessed; they are counted separately as unresolved facts.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <test_references.json> [-tsv <test_references.tsv>]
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

const generatorPath = "zcode_docs/tools/ZSB-E03"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e03:", err)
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

	// --- Module metadata + exact input hashes.
	modContent, err := os.ReadFile(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("read go.mod: %w", err)
	}
	sumContent, err := os.ReadFile(filepath.Join(absSource, "go.sum"))
	if err != nil {
		return fmt.Errorf("read go.sum: %w", err)
	}
	modulePath, goDirective := parseGoMod(string(modContent))
	goModSHA := sha256Hex(modContent)
	goSumSHA := sha256Hex(sumContent)

	// --- Production + test file sets (authoritative tracked list from git at the
	// verified commit; content read from the clean checkout which the gate
	// guarantees equals the commit blobs).
	prodFiles, testFiles, generatedCount, err := inputFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}
	prodFilesSHA, err := hashFiles(absSource, prodFiles)
	if err != nil {
		return err
	}
	testFilesSHA, err := hashFiles(absSource, testFiles)
	if err != nil {
		return err
	}

	// --- ONE go/packages load with tests and go/types info.
	pkgs, err := loadPackages(absSource)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}

	// --- Verify every production and test package/variant loaded and
	// type-checked cleanly, and that the analyzed file sets equal the inputs.
	prodPaths, err := verifyPackages(pkgs, modulePath, absSource, prodFiles, testFiles)
	if err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}

	// --- Build the production-declaration -> test-reference index.
	index, fileSummaries, declCount, refCount, intRefCount, extRefCount, unresolvedCount, err :=
		buildIndex(pkgs, modulePath, absSource, prodPaths)
	if err != nil {
		return err
	}

	// --- Emit JSON artifact.
	pkgPaths := make([]string, 0, len(prodPaths))
	for p := range prodPaths {
		pkgPaths = append(pkgPaths, p)
	}
	sort.Strings(pkgPaths)

	internalFiles, externalFiles := 0, 0
	for _, fs := range fileSummaries {
		if fs.TestKind == "internal" {
			internalFiles++
		} else {
			externalFiles++
		}
	}

	meta := metaBlock{
		TaskID:                "ZSB-E03",
		SourceBaseCommit:      *sourceCommit,
		ModulePath:            modulePath,
		GoDirective:           goDirective,
		Generator:             generatorPath,
		ProdGoFileCount:       len(prodFiles),
		ProdGoFilesSHA256:     prodFilesSHA,
		TestGoFileCount:       len(testFiles),
		TestGoFilesSHA256:     testFilesSHA,
		GoModSHA256:           goModSHA,
		GoSumSHA256:           goSumSHA,
		InternalTestFileCount: internalFiles,
		ExternalTestFileCount: externalFiles,
		PackageCount:          len(pkgPaths),
		Packages:              pkgPaths,
		DeclarationCount:      declCount,
		TestReferenceCount:    refCount,
		InternalTestRefCount:  intRefCount,
		ExternalTestRefCount:  extRefCount,
		UnresolvedUseCount:    unresolvedCount,
		DeclarationModel: "package-level top-level Go declarations (func, method, type, var, " +
			"const) in production files whose package import path is rooted at the module path; " +
			"methods are concrete methods declared with a receiver (FuncDecl.Recv != nil); " +
			"interface methods are part of their interface type declaration and are not indexed " +
			"as standalone declarations",
		DeclarationKey: "package_path + receiver + name + kind; receiver is the base receiver " +
			"type name (pointer and type-argument syntax stripped) for methods, empty for " +
			"func/type/var/const; kind in {func,method,type,var,const}; the declaration " +
			"file/line/column is kept alongside the key and uniquely separates distinct " +
			"blank-identifier declarations",
		ResolutionModel: "ONE go/packages load with Tests enabled; each *_test.go file is " +
			"type-checked exactly once in its compiled variant (internal test files in the " +
			"\"path [path.test]\" variant, external package foo_test files in the " +
			"\"path_test [path.test]\" variant); production declaration objects are enumerated " +
			"from the production files of every variant in the same single load, and every " +
			"emitted test reference site is resolved by go/types object identity (Info.Uses) " +
			"to exactly one production declaration object; references not resolvable this way " +
			"(reflection, //go:linkname, runtime string lookup, dynamic dispatch recorded only " +
			"in Info.Selections, and uses of test-local/stdlib/third-party objects) are never " +
			"guessed and are counted separately as unresolved facts",
		TestAttributionModel: "test_kind is derived mechanically from the test file's package " +
			"clause (name ending in _test => external, otherwise internal) and is asserted " +
			"against the compiled variant: an internal test file must sit in a variant whose " +
			"PkgPath is a loaded production package path, an external test file must sit in a " +
			"package whose PkgPath is that production path + \"_test\"; package_under_test is " +
			"that production path; enclosing_function is the innermost top-level function of " +
			"the test file containing the site, classified only by name prefix: Test* => test, " +
			"Benchmark* => benchmark, Fuzz* => fuzz, Example* => example, otherwise helper " +
			"(\"\" + package_top_level when the site is outside every top-level function); no " +
			"signature, call-graph or name-similarity inference is used",
		RoleClassification: "call|conversion|selector|address|assign|type|read, derived " +
			"mechanically from the identifier's immediate AST parent and the object kind; never guessed",
	}
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)
	meta.Exclusions.Unresolved = "test-file identifier uses whose Info.Uses object is not a " +
		"production declaration of the module (test-local declarations, stdlib and " +
		"third-party objects, blank identifier, fields/methods recorded only in " +
		"Info.Selections) are excluded from the index by construction, counted per file " +
		"in test_files[].unresolved_use_count, and never guessed"
	meta.RoleTags = map[string]string{
		"call":       "identifier is the function/method invoked (CallExpr.Fun, direct or via selector)",
		"conversion": "TypeName used in a type conversion, direct T(...) or qualified pkg.T(...)",
		"selector":   "identifier is the Sel of a SelectorExpr (field/method/package-member access via '.') and is not invoked",
		"address":    "identifier is the operand of unary '&' (address-of)",
		"assign":     "identifier is an assignment target (AssignStmt.Lhs or IncDecStmt.X)",
		"type":       "TypeName referenced in any other (type) position (annotation, composite literal, assertion, index, etc.)",
		"read":       "value referenced in any other expression position (argument, operand, RHS)",
	}

	artifact := artifactBlock{Meta: meta, Declarations: index, TestFiles: fileSummaries}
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

	fmt.Printf("zsb-e03: %d packages, %d declarations, %d test reference sites (%d internal, %d external, %d unresolved uses) -> %s (sha256 %s)\n",
		len(pkgPaths), declCount, refCount, intRefCount, extRefCount, unresolvedCount, *out, jsonSum)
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

// inputFiles enumerates git-tracked *.go files at the verified commit, split
// into the production set and the test set. vendor/ and sidecar (zcode_docs/)
// are excluded from both; generated files are excluded from the production set
// (the frozen base contains none). Paths are repo-relative. Returns the count
// of generated files that were excluded.
func inputFiles(repo, commit, absSource string) (prod []string, tests []string, generatedCount int, err error) {
	out, err := gitText(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("ls-tree: %w", err)
	}
	var all []string
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" || !strings.HasSuffix(p, ".go") {
			continue
		}
		if strings.HasPrefix(p, "vendor/") || strings.HasPrefix(p, "zcode_docs/") {
			continue
		}
		all = append(all, p)
	}
	sort.Strings(all)

	for _, p := range all {
		if strings.HasSuffix(p, "_test.go") {
			tests = append(tests, p)
			continue
		}
		content, rerr := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if rerr != nil {
			return nil, nil, 0, fmt.Errorf("read %s: %w", p, rerr)
		}
		if isGenerated(content) {
			generatedCount++
			continue
		}
		prod = append(prod, p)
	}
	sort.Strings(prod)
	sort.Strings(tests)
	return prod, tests, generatedCount, nil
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

// hashFiles computes the stable input hash: sha256 over the concatenation of
// "relpath\n<file-content-sha256>\n" for every file (sorted).
func hashFiles(absSource string, files []string) (string, error) {
	var buf bytes.Buffer
	for _, p := range files {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", p, err)
		}
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(sha256Hex(content))
		buf.WriteByte('\n')
	}
	return sha256Hex(buf.Bytes()), nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// ----------------------------- Package loading -----------------------------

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

func isXUI(pkgPath, modulePath string) bool {
	return pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
}

// verifyPackages checks that (1) every loaded XUI package or test variant
// type-checked cleanly, (2) every production package dir is present as a plain
// (non-variant) XUI package, (3) the union of analyzed production files equals
// the input production file set, and (4) the union of *_test.go syntax files
// equals the input test file set with each file appearing exactly once.
// Returns the set of plain production package paths.
func verifyPackages(pkgs []*packages.Package, modulePath, absSource string, prodFiles, testFiles []string) (map[string]bool, error) {
	// 1. Any error in any XUI package or test variant is a hard stop (do not degrade).
	var errs []string
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		if p.Types == nil || p.TypesInfo == nil {
			errs = append(errs, p.ID+": missing types info")
			continue
		}
		for _, e := range p.Errors {
			errs = append(errs, p.ID+": "+e.Error())
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		head := errs
		if len(head) > 12 {
			head = head[:12]
		}
		return nil, fmt.Errorf("type-check/load errors in %d XUI package(s)/variant(s) (stop, no artifact):\n%s",
			len(errs), strings.Join(head, "\n"))
	}

	// 2. Plain (non-variant) production packages: ID == PkgPath, not the
	// synthesized test main ("<path>.test").
	prodPaths := map[string]bool{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		if p.ID == p.PkgPath && !strings.HasSuffix(p.PkgPath, ".test") {
			prodPaths[p.PkgPath] = true
		}
	}
	wantDirs := map[string]bool{}
	for _, p := range prodFiles {
		wantDirs[filepath.Dir(p)] = true
	}
	for dir := range wantDirs {
		wantPath := importPath(modulePath, dir)
		if !prodPaths[wantPath] {
			return nil, fmt.Errorf("production package not loaded: %s (%s) — stop, no artifact", dir, wantPath)
		}
	}

	// 3. The union of analyzed production files (plain XUI packages' GoFiles)
	// must equal the input production file set.
	analyzed := map[string]bool{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) || p.ID != p.PkgPath || !prodPaths[p.PkgPath] {
			continue
		}
		for _, f := range p.GoFiles {
			rel, err := filepath.Rel(absSource, f)
			if err != nil {
				return nil, fmt.Errorf("rel path %s: %w", f, err)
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
			return nil, fmt.Errorf("production file not analyzed: %s — stop, no artifact", p)
		}
	}
	for p := range analyzed {
		if !prodSet[p] {
			return nil, fmt.Errorf("analyzed file not in production set: %s — stop, no artifact", p)
		}
	}

	// 4. Every input test file must be walked exactly once (buildIndex performs
	// the walk); pre-check that each test file's syntax tree exists in exactly
	// one loaded package/variant.
	testSet := map[string]int{}
	for _, p := range testFiles {
		testSet[p] = 0
	}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) || p.Syntax == nil {
			continue
		}
		for _, file := range p.Syntax {
			fname := p.Fset.Position(file.Pos()).Filename
			rel := relOr(absSource, fname)
			if !strings.HasSuffix(rel, "_test.go") {
				continue
			}
			if strings.HasPrefix(rel, "../") {
				return nil, fmt.Errorf("test syntax file outside source tree: %s — stop, no artifact", fname)
			}
			if _, ok := testSet[rel]; !ok {
				return nil, fmt.Errorf("test file not in input set: %s — stop, no artifact", rel)
			}
			testSet[rel]++
		}
	}
	for f, n := range testSet {
		if n == 0 {
			return nil, fmt.Errorf("test file not type-checked in any variant: %s — stop, no artifact", f)
		}
		if n > 1 {
			return nil, fmt.Errorf("test file type-checked %d times: %s — stop, no artifact", n, f)
		}
	}
	return prodPaths, nil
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
	PackagePath        string      `json:"package_path"`
	Receiver           string      `json:"receiver"`
	Name               string      `json:"name"`
	Kind               string      `json:"kind"`
	DeclarationFile    string      `json:"declaration_file"`
	DeclarationLine    int         `json:"declaration_line"`
	DeclarationColumn  int         `json:"declaration_column"`
	TestReferenceCount int         `json:"test_reference_count"`
	References         []reference `json:"references"`
}

type reference struct {
	TestKind              string `json:"test_kind"` // internal | external
	TestPackage           string `json:"test_package"`
	PackageUnderTest      string `json:"package_under_test"`
	File                  string `json:"file"`
	Line                  int    `json:"line"`
	Column                int    `json:"column"`
	Role                  string `json:"role"`
	EnclosingFunction     string `json:"enclosing_function"`
	EnclosingFunctionKind string `json:"enclosing_function_kind"` // test|benchmark|fuzz|example|helper|package_top_level
}

type testFileSummary struct {
	File                     string `json:"file"`
	TestKind                 string `json:"test_kind"`
	TestPackage              string `json:"test_package"`
	PackageUnderTest         string `json:"package_under_test"`
	TestFunctionCount        int    `json:"test_function_count"`
	ResolvedUseCount         int    `json:"resolved_use_count"`
	ProductionReferenceCount int    `json:"production_reference_count"`
	UnresolvedUseCount       int    `json:"unresolved_use_count"`
}

func buildIndex(pkgs []*packages.Package, modulePath, absSource string, prodPaths map[string]bool) (
	[]declaration, []testFileSummary, int, int, int, int, int, error) {

	// inSource reports whether absFile is a tracked-input Go file inside the
	// frozen checkout (repo-relative, no ".." prefix).
	inSource := func(absFile string) (string, bool) {
		rel := relOr(absSource, absFile)
		if strings.HasPrefix(rel, "../") {
			return rel, false
		}
		return rel, true
	}
	isProdFile := func(absFile string) bool {
		rel, ok := inSource(absFile)
		if !ok {
			return false
		}
		return strings.HasSuffix(rel, ".go") && !strings.HasSuffix(rel, "_test.go")
	}

	type declRec struct {
		d declaration
	}
	byKey := map[string]*declRec{}
	byObj := map[types.Object]*declRec{}

	keyOf := func(d *declaration) string {
		return fmt.Sprintf("%s|%s|%s|%s|%s|%d|%d", d.PackagePath, d.Receiver, d.Name, d.Kind,
			d.DeclarationFile, d.DeclarationLine, d.DeclarationColumn)
	}
	addDecl := func(d declaration, obj types.Object) error {
		k := keyOf(&d)
		rec, ok := byKey[k]
		if !ok {
			d.References = []reference{}
			rec = &declRec{d: d}
			byKey[k] = rec
		} else if rec.d.DeclarationFile != d.DeclarationFile || rec.d.DeclarationLine != d.DeclarationLine ||
			rec.d.DeclarationColumn != d.DeclarationColumn {
			return fmt.Errorf("declaration key collision: %+v vs %+v", rec.d, d)
		}
		if obj != nil {
			byObj[obj] = rec
		}
		return nil
	}

	// Pass 1: enumerate production declarations from the production files of
	// EVERY loaded XUI package and variant in this single load, so that each
	// variant's object pointers (used by test files compiled in that variant)
	// map to the same canonical declaration record.
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		info := p.TypesInfo
		fset := p.Fset
		if info == nil {
			continue
		}
		for _, file := range p.Syntax {
			if !isProdFile(fset.Position(file.Pos()).Filename) {
				continue
			}
			pkgPath := p.PkgPath
			if strings.HasSuffix(pkgPath, "_test") || strings.HasSuffix(pkgPath, ".test") {
				// External test / synthesized main packages contain no
				// production files; skip defensively.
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
					if err := addDecl(declaration{
						PackagePath:       pkgPath,
						Receiver:          receiver,
						Name:              dd.Name.Name,
						Kind:              kind,
						DeclarationFile:   relOr(absSource, pos.Filename),
						DeclarationLine:   pos.Line,
						DeclarationColumn: pos.Column,
					}, obj); err != nil {
						return nil, nil, 0, 0, 0, 0, 0, err
					}
				case *ast.GenDecl:
					for _, spec := range dd.Specs {
						switch sp := spec.(type) {
						case *ast.TypeSpec:
							obj := info.Defs[sp.Name]
							if obj == nil {
								continue
							}
							pos := fset.Position(sp.Name.Pos())
							if err := addDecl(declaration{
								PackagePath:       pkgPath,
								Name:              sp.Name.Name,
								Kind:              "type",
								DeclarationFile:   relOr(absSource, pos.Filename),
								DeclarationLine:   pos.Line,
								DeclarationColumn: pos.Column,
							}, obj); err != nil {
								return nil, nil, 0, 0, 0, 0, 0, err
							}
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
								if err := addDecl(declaration{
									PackagePath:       pkgPath,
									Name:              name.Name,
									Kind:              kind,
									DeclarationFile:   relOr(absSource, pos.Filename),
									DeclarationLine:   pos.Line,
									DeclarationColumn: pos.Column,
								}, obj); err != nil {
									return nil, nil, 0, 0, 0, 0, 0, err
								}
							}
						}
					}
				}
			}
		}
	}

	// Pass 2: walk every *_test.go file (each type-checked exactly once, in its
	// compiled variant) and record uses that resolve by object identity to a
	// production declaration.
	fileSummaries := map[string]*testFileSummary{}
	walked := map[string]bool{}

	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		info := p.TypesInfo
		fset := p.Fset
		if info == nil {
			continue
		}
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			rel, ok := inSource(fname)
			if !ok || !strings.HasSuffix(rel, "_test.go") {
				continue
			}
			if walked[rel] {
				return nil, nil, 0, 0, 0, 0, 0, fmt.Errorf("test file walked twice: %s", rel)
			}
			walked[rel] = true

			// Internal/external attribution from the package clause, asserted
			// against the compiled variant's package path.
			testKind := "internal"
			put := p.PkgPath
			if strings.HasSuffix(file.Name.Name, "_test") {
				testKind = "external"
				put = strings.TrimSuffix(p.PkgPath, "_test")
			}
			if !prodPaths[put] {
				return nil, nil, 0, 0, 0, 0, 0, fmt.Errorf(
					"test file %s: package under test %q (variant PkgPath %q) is not a loaded production package — stop, no artifact",
					rel, put, p.PkgPath)
			}

			// Enclosing top-level function spans for this file.
			type fnSpan struct {
				name string
				pos  token.Pos
				end  token.Pos
			}
			var spans []fnSpan
			testFnCount := 0
			for _, d := range file.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok {
					spans = append(spans, fnSpan{fd.Name.Name, fd.Pos(), fd.End()})
					if k := funcKindByName(fd.Name.Name); k == "test" || k == "benchmark" || k == "fuzz" || k == "example" {
						testFnCount++
					}
				}
			}

			sum := &testFileSummary{
				File:              rel,
				TestKind:          testKind,
				TestPackage:       p.PkgPath,
				PackageUnderTest:  put,
				TestFunctionCount: testFnCount,
			}
			fileSummaries[rel] = sum

			w := &parentWalker{
				onIdent: func(id *ast.Ident, parent, grandparent ast.Node) {
					obj := info.Uses[id]
					if obj == nil {
						return
					}
					sum.ResolvedUseCount++
					rec, ok := byObj[obj]
					if !ok {
						sum.UnresolvedUseCount++
						return
					}
					pos := fset.Position(id.Pos())
					encName, encKind := "", "package_top_level"
					for _, sp := range spans {
						if sp.pos <= id.Pos() && id.Pos() <= sp.end {
							encName, encKind = sp.name, funcKindByName(sp.name)
							break
						}
					}
					rec.d.References = append(rec.d.References, reference{
						TestKind:              testKind,
						TestPackage:           p.PkgPath,
						PackageUnderTest:      put,
						File:                  relOr(absSource, pos.Filename),
						Line:                  pos.Line,
						Column:                pos.Column,
						Role:                  classify(id, parent, grandparent, obj),
						EnclosingFunction:     encName,
						EnclosingFunctionKind: encKind,
					})
					sum.ProductionReferenceCount++
				},
			}
			ast.Walk(w, file)
		}
	}

	// Reconcile: every input test file must have been walked (verifyPackages
	// already asserted exactly-once syntax presence; this asserts the walk).
	// (Callers pass testFiles implicitly via verifyPackages; here we simply
	// rely on the equality checks already performed.)

	// Assemble sorted output.
	out := make([]declaration, 0, len(byKey))
	refCount, intRefCount, extRefCount := 0, 0, 0
	for _, rec := range byKey {
		refs := rec.d.References
		sort.SliceStable(refs, func(i, j int) bool {
			a, b := refs[i], refs[j]
			if a.File != b.File {
				return a.File < b.File
			}
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			if a.Column != b.Column {
				return a.Column < b.Column
			}
			if a.Role != b.Role {
				return a.Role < b.Role
			}
			if a.TestKind != b.TestKind {
				return a.TestKind < b.TestKind
			}
			return a.EnclosingFunction < b.EnclosingFunction
		})
		rec.d.References = refs
		rec.d.TestReferenceCount = len(refs)
		refCount += len(refs)
		for _, r := range refs {
			if r.TestKind == "internal" {
				intRefCount++
			} else {
				extRefCount++
			}
		}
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
		// Two declarations cannot share file+line+column.
		if a.DeclarationFile != b.DeclarationFile {
			return a.DeclarationFile < b.DeclarationFile
		}
		if a.DeclarationLine != b.DeclarationLine {
			return a.DeclarationLine < b.DeclarationLine
		}
		return a.DeclarationColumn < b.DeclarationColumn
	})

	sums := make([]testFileSummary, 0, len(fileSummaries))
	unresolved := 0
	for _, fs := range fileSummaries {
		sums = append(sums, *fs)
		unresolved += fs.UnresolvedUseCount
	}
	sort.SliceStable(sums, func(i, j int) bool { return sums[i].File < sums[j].File })

	// Final reconciliation: per-file production references and per-declaration
	// counts must agree.
	sumFileRefs := 0
	for _, fs := range sums {
		sumFileRefs += fs.ProductionReferenceCount
	}
	if sumFileRefs != refCount {
		return nil, nil, 0, 0, 0, 0, 0, fmt.Errorf(
			"count reconciliation failed: per-file production references %d != per-declaration references %d — stop, no artifact",
			sumFileRefs, refCount)
	}

	return out, sums, len(out), refCount, intRefCount, extRefCount, unresolved, nil
}

// funcKindByName classifies a top-level test-file function mechanically by name
// prefix only: Test* => test, Benchmark* => benchmark, Fuzz* => fuzz,
// Example* => example, otherwise helper. No signature inference.
func funcKindByName(name string) string {
	switch {
	case strings.HasPrefix(name, "Test"):
		return "test"
	case strings.HasPrefix(name, "Benchmark"):
		return "benchmark"
	case strings.HasPrefix(name, "Fuzz"):
		return "fuzz"
	case strings.HasPrefix(name, "Example"):
		return "example"
	default:
		return "helper"
	}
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

// classify derives the reference-role tag from the identifier's immediate AST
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
	stack   []ast.Node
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
	TaskID                string            `json:"task_id"`
	SourceBaseCommit      string            `json:"source_base_commit"`
	ModulePath            string            `json:"module_path"`
	GoDirective           string            `json:"go_directive"`
	Generator             string            `json:"generator"`
	ProdGoFileCount       int               `json:"prod_go_file_count"`
	ProdGoFilesSHA256     string            `json:"prod_go_files_sha256"`
	TestGoFileCount       int               `json:"test_go_file_count"`
	TestGoFilesSHA256     string            `json:"test_go_files_sha256"`
	GoModSHA256           string            `json:"go_mod_sha256"`
	GoSumSHA256           string            `json:"go_sum_sha256"`
	InternalTestFileCount int               `json:"internal_test_file_count"`
	ExternalTestFileCount int               `json:"external_test_file_count"`
	PackageCount          int               `json:"package_count"`
	Packages              []string          `json:"packages"`
	DeclarationCount      int               `json:"declaration_count"`
	TestReferenceCount    int               `json:"test_reference_count"`
	InternalTestRefCount  int               `json:"internal_test_reference_count"`
	ExternalTestRefCount  int               `json:"external_test_reference_count"`
	UnresolvedUseCount    int               `json:"unresolved_use_count"`
	DeclarationModel      string            `json:"declaration_model"`
	DeclarationKey        string            `json:"declaration_key"`
	ResolutionModel       string            `json:"resolution_model"`
	TestAttributionModel  string            `json:"test_attribution_model"`
	RoleClassification    string            `json:"role_classification"`
	Exclusions            exclusions        `json:"exclusions"`
	RoleTags              map[string]string `json:"role_tags"`
}

type exclusions struct {
	Vendor     string `json:"vendor"`
	Sidecar    string `json:"sidecar"`
	Generated  string `json:"generated"`
	Unresolved string `json:"unresolved"`
}

type artifactBlock struct {
	Meta         metaBlock         `json:"meta"`
	Declarations []declaration     `json:"declarations"`
	TestFiles    []testFileSummary `json:"test_files"`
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
	buf.WriteString("package_path\treceiver\tname\tkind\tdeclaration_file\tdeclaration_line\ttest_kind\ttest_package\tpackage_under_test\treference_file\treference_line\treference_column\trole\tenclosing_function\tenclosing_function_kind\n")
	for _, d := range decls {
		for _, r := range d.References {
			fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\n",
				d.PackagePath, d.Receiver, d.Name, d.Kind, d.DeclarationFile, d.DeclarationLine,
				r.TestKind, r.TestPackage, r.PackageUnderTest, r.File, r.Line, r.Column, r.Role,
				r.EnclosingFunction, r.EnclosingFunctionKind)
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
	return sha256Hex(data), nil
}
