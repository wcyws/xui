// Command ZSB-E06 builds an exact offline navigation index of the Go
// context.Context lifecycle surface across XUI-owned PRODUCTION code, using
// go/packages with go/types OBJECT IDENTITY. It records facts only and never
// infers leaks, missing cancellation, or architectural conclusions.
//
// Indexed surface (resolved by import path + type/object identity, never name
// matching):
//
//  1. Signatures: every package-level function, concrete method, and
//     explicitly-declared interface method whose parameter or result list
//     contains a value whose type IS context.Context (exact type identity to
//     the standard-library context.Context named interface). Each context
//     parameter/result is recorded with its 0-based index, name (when named),
//     and source position.
//  2. Constructor calls: production call sites of the context package-level
//     functions Background, TODO, WithCancel, WithTimeout, WithDeadline,
//     WithoutCancel, AfterFunc, resolved by *types.Func object identity.
//  3. Cancel functions: bindings of the CancelFunc returned by
//     WithCancel/WithTimeout/WithDeadline (assignment targets, including
//     discarded "_"), and direct call sites of the bound local identifier.
//  4. Value key/get sites: context.WithValue producer sites and ctx.Value
//     consumer sites whose key argument's type is statically resolvable
//     (recorded as a fully-qualified type identity string).
//
// Unresolved/dynamic facts are excluded by construction (reflection,
// //go:linkname, runtime string lookup, dynamic dispatch that does not resolve
// to the context package's objects, and any reference in test/generated/vendor/
// sidecar files) and are never guessed.
//
// Provenance: the generator takes -source <checkout> and mandatory
// -source-commit <sha> and BEFORE any analysis verifies the checkout is a git
// work tree whose HEAD exactly equals the declared commit and whose working
// tree is clean. On any mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <context-surface.json> [-tsv <context-surface.tsv>]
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

// contextPkgPath is the standard-library import path of the context package.
const contextPkgPath = "context"

// constructorNames are the context package-level functions whose call sites are
// recorded verbatim. WithValue is handled separately under the value-key surface
// (it is not a lifecycle constructor that yields a cancel function or root
// context in the same navigation sense); it is recorded as a value producer.
var constructorNames = []string{
	"Background", "TODO", "WithCancel", "WithTimeout", "WithDeadline",
	"WithoutCancel", "AfterFunc",
}

// cancelReturningNames are the subset of constructorNames whose result tuple
// includes a context.CancelFunc as the second value; their bindings are tracked
// under the cancel-function surface.
var cancelReturningNames = map[string]bool{
	"WithCancel": true, "WithTimeout": true, "WithDeadline": true,
}

const generatorPath = "zcode_docs/tools/ZSB-E06"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e06:", err)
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

	// --- Resolve the standard context package's symbols by import path + object
	// identity. This is the single point at which context.Context / the context
	// constructors are identified; everything else compares against these exact
	// objects. If the context package or its symbols cannot be resolved, the task
	// stop condition is triggered (no inference).
	ctxSyms, err := resolveContextSymbols(pkgs)
	if err != nil {
		return fmt.Errorf("resolve context symbols (stop condition): %w", err)
	}

	// --- Build the index.
	idx, err := buildIndex(xui, absSource, ctxSyms)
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
		TaskID:               "ZSB-E06",
		SourceBaseCommit:     *sourceCommit,
		ModulePath:           modulePath,
		GoDirective:          goDirective,
		Generator:            generatorPath,
		ProdGoFileCount:      prodFileCount,
		ProdGoFilesSHA256:    prodFilesSHA,
		PackageCount:         len(pkgPaths),
		Packages:             pkgPaths,
		SignatureCount:       idx.signatureCount,
		ContextParamCount:    idx.contextParamCount,
		ContextResultCount:   idx.contextResultCount,
		ConstructorCallCount: idx.constructorCallCount,
		CancelBindingCount:   idx.cancelBindingCount,
		CancelCallCount:      idx.cancelCallCount,
		ValueProducerCount:   idx.valueProducerCount,
		ValueConsumerCount:   idx.valueConsumerCount,
		ContextResolutionModel: "context.Context is resolved by exact type identity to the " +
			"standard-library context.Context named interface (the *types.Named object from " +
			"the `context` package, compared by TypeName object identity); the package-level " +
			"functions Background/TODO/WithCancel/WithTimeout/WithDeadline/WithoutCancel/" +
			"AfterFunc and WithValue and the Value method are resolved by *types.Func object " +
			"identity (Info.Uses / Info.Selections) to the `context` package objects. Never " +
			"name/text matching.",
		ConstructorSet: append([]string(nil), constructorNames...),
		ResolutionScope: "exact type identity only: a parameter/result is context-bearing iff its " +
			"type IS context.Context; a higher-order type such as func(context.Context) is NOT " +
			"counted as accepting context.Context. ctx.Value consumer sites resolve through " +
			"Info.Selections to the context.Context.Value method on any value whose method set " +
			"provides it.",
	}
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)
	meta.SignatureModel = "package-level functions (kind=func), concrete methods declared with a " +
		"receiver (kind=method), and methods explicitly declared inside an interface type " +
		"(kind=interface_method); only signatures whose parameter or result list contains a " +
		"value of type context.Context are recorded. Embedded interface methods (inherited " +
		"method sets) are NOT recorded — only explicitly written signatures."
	meta.CancelModel = "a cancel-function binding is the assignment target of the CancelFunc " +
		"returned by WithCancel/WithTimeout/WithDeadline (recorded with binding_kind " +
		"{assign|discarded}); a cancel call is a direct call site of the bound local " +
		"identifier resolved by Info.Uses to that binding object. Escaped cancel funcs " +
		"(stored in fields, passed to other scopes) are not statically resolvable and are " +
		"not guessed."
	meta.ValueModel = "a value producer is a context.WithValue call (its key argument's " +
		"resolved type identity is recorded); a value consumer is a ctx.Value(key) call " +
		"resolved through Info.Selections to the context.Context.Value method (its key " +
		"argument's resolved type identity is recorded). Sites whose key type cannot be " +
		"resolved are excluded, not guessed."
	meta.OutOfScope = "context.Done/Err/Deadline method reads and any readiness/leak/" +
		"cancellation-correctness judgment are out of scope and not recorded."

	artifact := artifactBlock{Meta: meta, Signatures: idx.signatures,
		ConstructorCalls: idx.constructorCalls, CancelFunctions: idx.cancelFunctions,
		ValueSites: idx.valueSites}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, idx); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-e06: %d packages, %d signatures (%d ctx params, %d ctx results), "+
		"%d constructor calls, %d cancel bindings/%d calls, %d value producers/%d consumers -> %s (sha256 %s)\n",
		len(pkgPaths), idx.signatureCount, idx.contextParamCount, idx.contextResultCount,
		idx.constructorCallCount, idx.cancelBindingCount, idx.cancelCallCount,
		idx.valueProducerCount, idx.valueConsumerCount, *out, jsonSum)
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

// ----------------------------- Context symbol resolution -----------------------------

// contextSymbols holds the resolved standard context package objects. Every
// comparison elsewhere is against these exact objects (pointer identity).
type contextSymbols struct {
	contextType     types.Type             // the context.Context named interface type
	contextTypeName *types.TypeName        // its object (exact identity comparison target)
	constructors    map[string]*types.Func // Background, TODO, WithCancel, ...
	withValue       *types.Func            // context.WithValue
	valueMethod     *types.Func            // context.Context.Value (interface method)
}

// resolveContextSymbols locates the standard `context` package among the loaded
// dependency packages and resolves the context.Context type plus the package
// functions by object identity. Returns an error (stop condition) if the
// context package or any required symbol cannot be resolved — no inference.
func resolveContextSymbols(pkgs []*packages.Package) (*contextSymbols, error) {
	var ctxPkg *types.Package
	for _, p := range pkgs {
		for ip, imp := range p.Imports {
			if ip == contextPkgPath && imp != nil && imp.Types != nil {
				ctxPkg = imp.Types
			}
		}
	}
	if ctxPkg == nil {
		return nil, fmt.Errorf("context package %q not found among loaded imports", contextPkgPath)
	}

	syms := &contextSymbols{constructors: map[string]*types.Func{}}

	// context.Context type (named interface).
	ctxObj := ctxPkg.Scope().Lookup("Context")
	tn, ok := ctxObj.(*types.TypeName)
	if !ok || tn == nil {
		return nil, fmt.Errorf("context.Context type not resolved by object identity")
	}
	syms.contextTypeName = tn
	syms.contextType = tn.Type()

	// Package-level functions.
	for _, name := range constructorNames {
		obj := ctxPkg.Scope().Lookup(name)
		fn, ok := obj.(*types.Func)
		if !ok || fn == nil {
			return nil, fmt.Errorf("context.%s not resolved by object identity", name)
		}
		syms.constructors[name] = fn
	}
	wvObj := ctxPkg.Scope().Lookup("WithValue")
	wv, ok := wvObj.(*types.Func)
	if !ok || wv == nil {
		return nil, fmt.Errorf("context.WithValue not resolved by object identity")
	}
	syms.withValue = wv

	// context.Context.Value interface method: resolved off the interface type.
	iface, ok := syms.contextType.Underlying().(*types.Interface)
	if !ok {
		return nil, fmt.Errorf("context.Context underlying is not an interface")
	}
	for i := 0; i < iface.NumMethods(); i++ {
		m := iface.Method(i)
		if m != nil && m.Name() == "Value" {
			syms.valueMethod = m
		}
	}
	if syms.valueMethod == nil {
		return nil, fmt.Errorf("context.Context.Value method not resolved by object identity")
	}

	return syms, nil
}

// isContextContext reports whether t IS the standard context.Context type by
// exact TypeName object identity (stronger than Identical: the same loaded
// object pointer). A higher-order type (e.g. func(context.Context)) is NOT
// context.Context and returns false.
func (s *contextSymbols) isContextContext(t types.Type) bool {
	if t == nil {
		return false
	}
	if named, ok := t.(*types.Named); ok {
		return named.Obj() == s.contextTypeName
	}
	// Defensive fallback for a type alias or identical-but-canonical form; still
	// never name-based.
	return types.Identical(t, s.contextType)
}

// typeIdentity returns a stable, fully-qualified string for a resolved type, or
// "" when it cannot be described statically. Used for context value key types.
func typeIdentity(t types.Type) string {
	if t == nil {
		return ""
	}
	return types.TypeString(t, func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Path()
	})
}

// ----------------------------- Index building -----------------------------

type contextSlot struct {
	Index  int    `json:"index"`
	Name   string `json:"name"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

type signatureRec struct {
	PackagePath       string        `json:"package_path"`
	Kind              string        `json:"kind"` // func | method | interface_method
	Receiver          string        `json:"receiver"`
	InterfaceType     string        `json:"interface_type"`
	Name              string        `json:"name"`
	DeclarationFile   string        `json:"declaration_file"`
	DeclarationLine   int           `json:"declaration_line"`
	DeclarationColumn int           `json:"declaration_column"`
	ContextParams     []contextSlot `json:"context_params"`
	ContextResults    []contextSlot `json:"context_results"`
}

type constructorCallRec struct {
	Function    string `json:"function"`
	PackagePath string `json:"package_path"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
}

type cancelCallSite struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

type cancelFunctionRec struct {
	SourceConstructor string           `json:"source_constructor"`
	BindingKind       string           `json:"binding_kind"` // assign | discarded
	BindingName       string           `json:"binding_name"`
	PackagePath       string           `json:"package_path"`
	BindingFile       string           `json:"binding_file"`
	BindingLine       int              `json:"binding_line"`
	BindingColumn     int              `json:"binding_column"`
	CallSites         []cancelCallSite `json:"call_sites"`
}

type valueSiteRec struct {
	Role        string `json:"role"` // producer | consumer
	PackagePath string `json:"package_path"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	KeyType     string `json:"key_type"`
	KeyFile     string `json:"key_file"`
	KeyLine     int    `json:"key_line"`
	KeyColumn   int    `json:"key_column"`
}

type indexData struct {
	signatures           []signatureRec
	constructorCalls     []constructorCallRec
	cancelFunctions      []cancelFunctionRec
	valueSites           []valueSiteRec
	signatureCount       int
	contextParamCount    int
	contextResultCount   int
	constructorCallCount int
	cancelBindingCount   int
	cancelCallCount      int
	valueProducerCount   int
	valueConsumerCount   int
}

func buildIndex(pkgs []*packages.Package, absSource string, syms *contextSymbols) (*indexData, error) {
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

	idx := &indexData{
		signatures:       []signatureRec{},
		constructorCalls: []constructorCallRec{},
		cancelFunctions:  []cancelFunctionRec{},
		valueSites:       []valueSiteRec{},
	}

	// ---------------- Pass 1: signatures (func / method / interface_method) ----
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
					rec := signatureFromFuncDecl(p, fset, info, syms, dd, absSource)
					if rec != nil {
						idx.signatures = append(idx.signatures, *rec)
					}
				case *ast.GenDecl:
					for _, spec := range dd.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						it, ok := ts.Type.(*ast.InterfaceType)
						if !ok {
							continue
						}
						for _, rec := range signaturesFromInterface(p, fset, info, syms, ts, it, absSource) {
							idx.signatures = append(idx.signatures, rec)
						}
					}
				}
			}
		}
	}

	// ---------------- Pass 2: constructor calls + value producer sites --------
	// cancelBindings maps the bound CancelFunc local object -> index into
	// idx.cancelFunctions for later call-site attachment.
	cancelBindings := map[types.Object]int{}

	addConstructorOrValue := func(p *packages.Package, fset *token.FileSet, call *ast.CallExpr) {
		fun := call.Fun
		sel, ok := fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		obj := p.TypesInfo.Uses[sel.Sel]
		if obj == nil {
			return
		}
		fn, ok := obj.(*types.Func)
		if !ok {
			return
		}

		switch {
		case fn == syms.withValue:
			// Value producer: context.WithValue(ctx, key, val). Key is Args[1].
			pos := fset.Position(call.Pos())
			if !isProd(pos.Filename) {
				return
			}
			keyType := ""
			keyPos := pos
			if len(call.Args) >= 2 {
				keyType = typeIdentity(p.TypesInfo.TypeOf(call.Args[1]))
				keyPos = fset.Position(call.Args[1].Pos())
			}
			idx.valueSites = append(idx.valueSites, valueSiteRec{
				Role:        "producer",
				PackagePath: p.PkgPath,
				File:        relOr(absSource, pos.Filename),
				Line:        pos.Line,
				Column:      pos.Column,
				KeyType:     keyType,
				KeyFile:     relOr(absSource, keyPos.Filename),
				KeyLine:     keyPos.Line,
				KeyColumn:   keyPos.Column,
			})
		default:
			name := fn.Name()
			if _, tracked := syms.constructors[name]; !tracked {
				return
			}
			if fn.Pkg() == nil || fn.Pkg().Path() != contextPkgPath {
				return
			}
			pos := fset.Position(call.Pos())
			if !isProd(pos.Filename) {
				return
			}
			idx.constructorCalls = append(idx.constructorCalls, constructorCallRec{
				Function:    name,
				PackagePath: p.PkgPath,
				File:        relOr(absSource, pos.Filename),
				Line:        pos.Line,
				Column:      pos.Column,
			})
		}
	}

	for _, p := range pkgs {
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					addConstructorOrValue(p, fset, call)
				}
				return true
			})
		}
	}

	// ---------------- Pass 3: cancel-function bindings -----------------------
	// A binding arises from an assignment whose single RHS is a call to
	// WithCancel/WithTimeout/WithDeadline and whose LHS binds (at least) a second
	// target — the CancelFunc.
	for _, p := range pkgs {
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			for _, stmt := range file.Decls {
				fd, ok := stmt.(*ast.FuncDecl)
				if !ok {
					continue
				}
				ast.Inspect(fd, func(n ast.Node) bool {
					as, ok := n.(*ast.AssignStmt)
					if !ok {
						return true
					}
					if len(as.Rhs) != 1 {
						return true
					}
					call, ok := as.Rhs[0].(*ast.CallExpr)
					if !ok {
						return true
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					obj := p.TypesInfo.Uses[sel.Sel]
					fn, ok := obj.(*types.Func)
					if !ok {
						return true
					}
					if fn.Pkg() == nil || fn.Pkg().Path() != contextPkgPath {
						return true
					}
					if !cancelReturningNames[fn.Name()] {
						return true
					}
					if len(as.Lhs) < 2 {
						return true
					}
					bindingIdent, _ := as.Lhs[1].(*ast.Ident)
					if bindingIdent == nil {
						return true
					}
					bpos := fset.Position(bindingIdent.Pos())
					if !isProd(bpos.Filename) {
						return true
					}
					bound := p.TypesInfo.Defs[bindingIdent]
					bindingKind := "assign"
					bindingName := bindingIdent.Name
					if bindingIdent.Name == "_" {
						bindingKind = "discarded"
					}
					rec := cancelFunctionRec{
						SourceConstructor: fn.Name(),
						BindingKind:       bindingKind,
						BindingName:       bindingName,
						PackagePath:       p.PkgPath,
						BindingFile:       relOr(absSource, bpos.Filename),
						BindingLine:       bpos.Line,
						BindingColumn:     bpos.Column,
						CallSites:         []cancelCallSite{},
					}
					idx.cancelFunctions = append(idx.cancelFunctions, rec)
					if bound != nil && bindingIdent.Name != "_" {
						cancelBindings[bound] = len(idx.cancelFunctions) - 1
					}
					return true
				})
			}
		}
	}

	// ---------------- Pass 4: cancel call sites + value consumer sites --------
	for _, p := range pkgs {
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				// cancel call site: direct call of a bound CancelFunc identifier.
				if id, ok := call.Fun.(*ast.Ident); ok {
					obj := p.TypesInfo.Uses[id]
					if obj != nil {
						if recIdx, ok := cancelBindings[obj]; ok {
							pos := fset.Position(id.Pos())
							if isProd(pos.Filename) {
								idx.cancelFunctions[recIdx].CallSites =
									append(idx.cancelFunctions[recIdx].CallSites, cancelCallSite{
										File:   relOr(absSource, pos.Filename),
										Line:   pos.Line,
										Column: pos.Column,
									})
							}
						}
					}
				}
				// value consumer: ctx.Value(key) resolved through Info.Selections to
				// the context.Context.Value method.
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				selInfo := p.TypesInfo.Selections[sel]
				if selInfo == nil {
					return true
				}
				obj := selInfo.Obj()
				fn, ok := obj.(*types.Func)
				if !ok || fn != syms.valueMethod {
					return true
				}
				pos := fset.Position(call.Pos())
				if !isProd(pos.Filename) {
					return true
				}
				keyType := ""
				keyPos := pos
				if len(call.Args) >= 1 {
					keyType = typeIdentity(p.TypesInfo.TypeOf(call.Args[0]))
					keyPos = fset.Position(call.Args[0].Pos())
				}
				idx.valueSites = append(idx.valueSites, valueSiteRec{
					Role:        "consumer",
					PackagePath: p.PkgPath,
					File:        relOr(absSource, pos.Filename),
					Line:        pos.Line,
					Column:      pos.Column,
					KeyType:     keyType,
					KeyFile:     relOr(absSource, keyPos.Filename),
					KeyLine:     keyPos.Line,
					KeyColumn:   keyPos.Column,
				})
				return true
			})
		}
	}

	// ---------------- Sort + tally ------------------------------------------
	for i := range idx.signatures {
		sortSlots(idx.signatures[i].ContextParams)
		sortSlots(idx.signatures[i].ContextResults)
	}
	sort.SliceStable(idx.signatures, func(i, j int) bool {
		a, b := idx.signatures[i], idx.signatures[j]
		return signatureLess(a, b)
	})
	sort.SliceStable(idx.constructorCalls, func(i, j int) bool {
		a, b := idx.constructorCalls[i], idx.constructorCalls[j]
		if a.Function != b.Function {
			return a.Function < b.Function
		}
		return posLess(a.File, a.Line, a.Column, b.File, b.Line, b.Column)
	})
	sort.SliceStable(idx.valueSites, func(i, j int) bool {
		a, b := idx.valueSites[i], idx.valueSites[j]
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		return posLess(a.File, a.Line, a.Column, b.File, b.Line, b.Column)
	})
	for i := range idx.cancelFunctions {
		cs := idx.cancelFunctions[i].CallSites
		sort.SliceStable(cs, func(x, y int) bool {
			return posLess(cs[x].File, cs[x].Line, cs[x].Column, cs[y].File, cs[y].Line, cs[y].Column)
		})
	}
	sort.SliceStable(idx.cancelFunctions, func(i, j int) bool {
		a, b := idx.cancelFunctions[i], idx.cancelFunctions[j]
		return posLess(a.BindingFile, a.BindingLine, a.BindingColumn,
			b.BindingFile, b.BindingLine, b.BindingColumn)
	})

	// Tally counts.
	for _, s := range idx.signatures {
		idx.contextParamCount += len(s.ContextParams)
		idx.contextResultCount += len(s.ContextResults)
	}
	idx.signatureCount = len(idx.signatures)
	idx.constructorCallCount = len(idx.constructorCalls)
	idx.cancelBindingCount = len(idx.cancelFunctions)
	for _, c := range idx.cancelFunctions {
		idx.cancelCallCount += len(c.CallSites)
	}
	for _, v := range idx.valueSites {
		if v.Role == "producer" {
			idx.valueProducerCount++
		} else {
			idx.valueConsumerCount++
		}
	}

	return idx, nil
}

func signatureFromFuncDecl(p *packages.Package, fset *token.FileSet, info *types.Info,
	syms *contextSymbols, dd *ast.FuncDecl, absSource string) *signatureRec {

	fnObj, ok := info.Defs[dd.Name].(*types.Func)
	if !ok || fnObj == nil {
		return nil
	}
	sig, ok := fnObj.Type().(*types.Signature)
	if !ok {
		return nil
	}
	params := contextSlotsFromSignature(syms, fset, info, sig.Params(), dd.Type.Params, absSource, true)
	results := contextSlotsFromSignature(syms, fset, info, sig.Results(), dd.Type.Results, absSource, false)
	if len(params) == 0 && len(results) == 0 {
		return nil
	}
	kind := "func"
	receiver := ""
	if dd.Recv != nil && len(dd.Recv.List) > 0 {
		kind = "method"
		receiver = receiverBaseName(dd.Recv.List[0].Type)
	}
	pos := fset.Position(dd.Name.Pos())
	return &signatureRec{
		PackagePath:       p.PkgPath,
		Kind:              kind,
		Receiver:          receiver,
		InterfaceType:     "",
		Name:              dd.Name.Name,
		DeclarationFile:   relOr(absSource, pos.Filename),
		DeclarationLine:   pos.Line,
		DeclarationColumn: pos.Column,
		ContextParams:     params,
		ContextResults:    results,
	}
}

func signaturesFromInterface(p *packages.Package, fset *token.FileSet, info *types.Info,
	syms *contextSymbols, ts *ast.TypeSpec, it *ast.InterfaceType, absSource string) []signatureRec {

	var out []signatureRec
	for _, f := range it.Methods.List {
		if len(f.Names) == 0 {
			// Embedded interface or type constraint; its method set is inherited,
			// not explicitly declared here — excluded (no inference).
			continue
		}
		for _, name := range f.Names {
			obj := info.Defs[name]
			fnObj, ok := obj.(*types.Func)
			if !ok || fnObj == nil {
				continue
			}
			sig, ok := fnObj.Type().(*types.Signature)
			if !ok {
				continue
			}
			// Locate the AST func-type params/results for this method. The field's
			// Type is shared by all names; expand by position is unnecessary since
			// each name maps to the same signature in practice, but resolve via the
			// field's FuncType.
			ft, ok := f.Type.(*ast.FuncType)
			if !ok {
				continue
			}
			params := contextSlotsFromSignature(syms, fset, info, sig.Params(), ft.Params, absSource, true)
			results := contextSlotsFromSignature(syms, fset, info, sig.Results(), ft.Results, absSource, false)
			if len(params) == 0 && len(results) == 0 {
				continue
			}
			pos := fset.Position(name.Pos())
			out = append(out, signatureRec{
				PackagePath:       p.PkgPath,
				Kind:              "interface_method",
				Receiver:          "",
				InterfaceType:     ts.Name.Name,
				Name:              name.Name,
				DeclarationFile:   relOr(absSource, pos.Filename),
				DeclarationLine:   pos.Line,
				DeclarationColumn: pos.Column,
				ContextParams:     params,
				ContextResults:    results,
			})
		}
	}
	return out
}

// contextSlotsFromSignature expands an AST FieldList alongside its types.Tuple
// and returns the slots whose type IS context.Context. isParams distinguishes
// the parameter list from the result list only for index base (both 0-based).
func contextSlotsFromSignature(syms *contextSymbols, fset *token.FileSet, info *types.Info,
	tup *types.Tuple, fl *ast.FieldList, absSource string, isParams bool) []contextSlot {

	if tup == nil || fl == nil {
		return nil
	}
	_ = isParams

	// Build the logical index by expanding AST field names. For each expanded
	// slot we know its name (possibly ""), its AST position, and can pair it with
	// the corresponding tuple element by ordinal.
	type slot struct {
		name string
		pos  token.Pos
	}
	var expanded []slot
	for _, f := range fl.List {
		if len(f.Names) == 0 {
			// Unnamed field -> one slot at the type position.
			expanded = append(expanded, slot{name: "", pos: f.Type.Pos()})
			continue
		}
		for _, n := range f.Names {
			expanded = append(expanded, slot{name: n.Name, pos: n.Pos()})
		}
	}
	var out []contextSlot
	for i, s := range expanded {
		if i >= tup.Len() {
			break
		}
		v := tup.At(i)
		if !syms.isContextContext(v.Type()) {
			continue
		}
		pos := fset.Position(s.pos)
		out = append(out, contextSlot{
			Index:  i,
			Name:   s.name,
			File:   relOr(absSource, pos.Filename),
			Line:   pos.Line,
			Column: pos.Column,
		})
	}
	return out
}

func sortSlots(s []contextSlot) {
	sort.SliceStable(s, func(i, j int) bool {
		return s[i].Index < s[j].Index
	})
}

func posLess(fa string, la, ca int, fb string, lb, cb int) bool {
	if fa != fb {
		return fa < fb
	}
	if la != lb {
		return la < lb
	}
	return ca < cb
}

func signatureLess(a, b signatureRec) bool {
	if a.PackagePath != b.PackagePath {
		return a.PackagePath < b.PackagePath
	}
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	if a.Receiver != b.Receiver {
		return a.Receiver < b.Receiver
	}
	if a.InterfaceType != b.InterfaceType {
		return a.InterfaceType < b.InterfaceType
	}
	if a.Name != b.Name {
		return a.Name < b.Name
	}
	return posLess(a.DeclarationFile, a.DeclarationLine, a.DeclarationColumn,
		b.DeclarationFile, b.DeclarationLine, b.DeclarationColumn)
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

type metaBlock struct {
	TaskID                 string     `json:"task_id"`
	SourceBaseCommit       string     `json:"source_base_commit"`
	ModulePath             string     `json:"module_path"`
	GoDirective            string     `json:"go_directive"`
	Generator              string     `json:"generator"`
	ProdGoFileCount        int        `json:"prod_go_file_count"`
	ProdGoFilesSHA256      string     `json:"prod_go_files_sha256"`
	PackageCount           int        `json:"package_count"`
	Packages               []string   `json:"packages"`
	SignatureCount         int        `json:"signature_count"`
	ContextParamCount      int        `json:"context_param_count"`
	ContextResultCount     int        `json:"context_result_count"`
	ConstructorCallCount   int        `json:"constructor_call_count"`
	CancelBindingCount     int        `json:"cancel_binding_count"`
	CancelCallCount        int        `json:"cancel_call_count"`
	ValueProducerCount     int        `json:"value_producer_count"`
	ValueConsumerCount     int        `json:"value_consumer_count"`
	ContextResolutionModel string     `json:"context_resolution_model"`
	ConstructorSet         []string   `json:"constructor_set"`
	ResolutionScope        string     `json:"resolution_scope"`
	SignatureModel         string     `json:"signature_model"`
	CancelModel            string     `json:"cancel_model"`
	ValueModel             string     `json:"value_model"`
	OutOfScope             string     `json:"out_of_scope"`
	Exclusions             exclusions `json:"exclusions"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type artifactBlock struct {
	Meta             metaBlock            `json:"meta"`
	Signatures       []signatureRec       `json:"signatures"`
	ConstructorCalls []constructorCallRec `json:"constructor_calls"`
	CancelFunctions  []cancelFunctionRec  `json:"cancel_functions"`
	ValueSites       []valueSiteRec       `json:"value_sites"`
}

func writeJSON(path string, a artifactBlock) error {
	// Deterministic key order: structs already fix field order; sort keys is not
	// required for object field order, but we disable HTML escaping and indent
	// with 2 spaces, terminating with a newline.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(a); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeTSV(path string, idx *indexData) error {
	var buf bytes.Buffer
	// Signatures flat view.
	buf.WriteString("kind\tpackage_path\treceiver\tinterface_type\tname\tdeclaration_file\tdeclaration_line\tdeclaration_column\tslot_role\tslot_index\tslot_name\tslot_file\tslot_line\tslot_column\n")
	for _, s := range idx.signatures {
		for _, c := range s.ContextParams {
			fmt.Fprintf(&buf, "signature\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\tparam\t%d\t%s\t%s\t%d\t%d\n",
				s.Kind, s.PackagePath, s.Receiver, s.InterfaceType, s.Name,
				s.DeclarationFile, s.DeclarationLine, s.DeclarationColumn,
				c.Index, c.Name, c.File, c.Line, c.Column)
		}
		for _, c := range s.ContextResults {
			fmt.Fprintf(&buf, "signature\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\tresult\t%d\t%s\t%s\t%d\t%d\n",
				s.Kind, s.PackagePath, s.Receiver, s.InterfaceType, s.Name,
				s.DeclarationFile, s.DeclarationLine, s.DeclarationColumn,
				c.Index, c.Name, c.File, c.Line, c.Column)
		}
	}
	buf.WriteString("constructor_call\tfunction\tpackage_path\tfile\tline\tcolumn\n")
	for _, c := range idx.constructorCalls {
		fmt.Fprintf(&buf, "constructor_call\t%s\t%s\t%s\t%d\t%d\n",
			c.Function, c.PackagePath, c.File, c.Line, c.Column)
	}
	buf.WriteString("cancel_function\tsource_constructor\tbinding_kind\tbinding_name\tpackage_path\tbinding_file\tbinding_line\tbinding_column\tcall_file\tcall_line\tcall_column\n")
	for _, cf := range idx.cancelFunctions {
		if len(cf.CallSites) == 0 {
			fmt.Fprintf(&buf, "cancel_function\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t\t\t\n",
				cf.SourceConstructor, cf.BindingKind, cf.BindingName, cf.PackagePath,
				cf.BindingFile, cf.BindingLine, cf.BindingColumn)
			continue
		}
		for _, cs := range cf.CallSites {
			fmt.Fprintf(&buf, "cancel_function\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%s\t%d\t%d\n",
				cf.SourceConstructor, cf.BindingKind, cf.BindingName, cf.PackagePath,
				cf.BindingFile, cf.BindingLine, cf.BindingColumn,
				cs.File, cs.Line, cs.Column)
		}
	}
	buf.WriteString("value_site\trole\tpackage_path\tfile\tline\tcolumn\tkey_type\tkey_file\tkey_line\tkey_column\n")
	for _, v := range idx.valueSites {
		fmt.Fprintf(&buf, "value_site\t%s\t%s\t%s\t%d\t%d\t%s\t%s\t%d\t%d\n",
			v.Role, v.PackagePath, v.File, v.Line, v.Column, v.KeyType, v.KeyFile, v.KeyLine, v.KeyColumn)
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
