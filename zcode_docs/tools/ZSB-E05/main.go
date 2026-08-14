// Command ZSB-E05 builds the exact offline catalog of named Go interfaces
// declared in the frozen XUI checkout: declaration positions, test-only flag,
// explicit methods, embedded interface/type elements and the fully expanded
// method sets, using go/packages + go/types OBJECT IDENTITY (go/types Object
// pointers), never text/name matching.
//
// Inputs: every git-tracked production AND *_test.go file plus go.mod/go.sum
// at the frozen source base. Interfaces are keyed by package import path +
// name, so duplicate interface names in different packages remain distinct
// catalog entries. Interfaces declared in *_test.go files carry
// test_only=true. Implementers/usage are deliberately NOT recorded (no
// ownership, provider or consumer inference); the catalog is complete on its
// own and includes interfaces with zero discovered implementers.
//
// Method-set expansion uses types.NewMethodSet on the named interface type and
// is cross-checked against types.Interface.Complete(). Each expanded method's
// origin (explicit on this interface vs inherited through an embedded
// interface) and declarer are attributed by *types.Func object identity.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Stop conditions: any package/type error in an XUI-owned package, any input
// file not analyzed, or any embedded interface element that cannot be resolved
// exactly by go/types object identity stops the run with no artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <interfaces.json> [-tsv <interfaces.tsv>]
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

const generatorPath = "zcode_docs/tools/ZSB-E05"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e05:", err)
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

	// --- Input file set + input hashes (authoritative tracked list from git at
	// the verified commit; content read from the clean checkout which the gate
	// guarantees equals the commit blobs). Inputs include *_test.go files.
	inputs, generatedCount, err := inputFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}
	inputSet := map[string]bool{}
	var prodCount, testCount int
	for _, f := range inputs {
		inputSet[f] = true
		if strings.HasSuffix(f, "_test.go") {
			testCount++
		} else {
			prodCount++
		}
	}
	goFilesSHA, err := hashFiles(absSource, inputs)
	if err != nil {
		return err
	}
	goModSHA, err := sha256File(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("hash go.mod: %w", err)
	}
	goSumSHA, err := sha256File(filepath.Join(absSource, "go.sum"))
	if err != nil {
		return fmt.Errorf("hash go.sum: %w", err)
	}

	// --- Load all packages INCLUDING test variants with go/types info.
	pkgs, err := loadPackages(absSource)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}

	// --- Verify every XUI package variant type-checked cleanly and that the
	// union of analyzed repo files equals the input file set.
	if err := verifyPackages(pkgs, modulePath, absSource, inputs); err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}

	// --- Pick one representative variant per package path (the fullest, i.e.
	// the internal-test variant when present) so every interface is enumerated
	// exactly once per package path.
	reps := representativePackages(pkgs, modulePath)

	// --- Build the interface catalog.
	catalog, stats, err := buildCatalog(reps, absSource, inputSet, modulePath)
	if err != nil {
		return err
	}

	// --- Emit JSON artifact.
	pkgPaths := make([]string, 0, len(reps))
	for _, p := range reps {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	meta := map[string]interface{}{
		"task_id":                    "ZSB-E05",
		"source_base_commit":         *sourceCommit,
		"module_path":                modulePath,
		"go_directive":               goDirective,
		"generator":                  generatorPath,
		"input_go_file_count":        len(inputs),
		"production_go_file_count":   prodCount,
		"test_go_file_count":         testCount,
		"generated_files_excluded":   generatedCount,
		"input_go_files_sha256":      goFilesSHA,
		"go_mod_sha256":              goModSHA,
		"go_sum_sha256":              goSumSHA,
		"package_count":              len(pkgPaths),
		"packages":                   pkgPaths,
		"interface_count":            stats.interfaceCount,
		"production_interface_count": stats.prodCount,
		"test_only_interface_count":  stats.testOnlyCount,
		"embedded_element_count":     stats.embeddedCount,
		"explicit_method_count":      stats.explicitCount,
		"expanded_method_count":      stats.expandedCount,
		"interface_model": "named, non-alias interface type declarations " +
			"(ast.TypeSpec with *ast.InterfaceType underlying, no `=` alias) in " +
			"git-tracked input files (production and *_test.go) whose package " +
			"import path is rooted at the module path; keyed by package_path + " +
			"name so duplicate interface names in different packages remain distinct",
		"identity_model": "all resolution is go/types object identity: interface " +
			"TypeName objects from Info.Defs, embedded element TypeName objects from " +
			"Info.Uses, and expanded-method origin/declarer attribution by *types.Func " +
			"object identity — never text or name matching",
		"method_set_model": "expanded method sets computed with types.NewMethodSet " +
			"on the named interface type and cross-checked against " +
			"types.Interface.Complete().NumMethods(); every expanded method records " +
			"origin (explicit on this interface | embedded) and the declaring " +
			"interface found by deterministic depth-first traversal of embedded " +
			"elements in declaration order",
		"test_only_model": "test_only is true iff the interface's declaring file " +
			"ends in _test.go; production and test-declared interfaces are keyed in " +
			"the same catalog",
		"not_recorded": "implementers, usage sites, ownership and providers are " +
			"intentionally not recorded; the catalog is complete on its own, " +
			"including interfaces with zero discovered implementers",
	}
	meta["exclusions"] = map[string]interface{}{
		"vendor":  "vendor/",
		"sidecar": "zcode_docs/",
		"generated": "files whose header comment block contains a line matching " +
			fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount),
		"aliases":   "type aliases (`type X = ...`) are not named interface declarations and are not cataloged",
		"untracked": "files not git-tracked at the source base",
	}

	artifact := map[string]interface{}{"meta": meta, "interfaces": catalog}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, catalog); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-e05: %d packages, %d interfaces (%d production, %d test-only), "+
		"%d explicit methods, %d embedded elements, %d expanded methods -> %s (sha256 %s)\n",
		len(pkgPaths), stats.interfaceCount, stats.prodCount, stats.testOnlyCount,
		stats.explicitCount, stats.embeddedCount, stats.expandedCount, *out, jsonSum)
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

// inputFiles enumerates git-tracked *.go files at the verified commit,
// INCLUDING *_test.go files, but excluding vendor/, sidecar (zcode_docs/) and
// generated files. Paths are repo-relative. Returns the input set and the count
// of generated files that were excluded.
func inputFiles(repo, commit, absSource string) ([]string, int, error) {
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

	var inputs []string
	generatedCount := 0
	for _, p := range all {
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
		inputs = append(inputs, p)
	}
	sort.Strings(inputs)
	return inputs, generatedCount, nil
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
// "relpath\n<file-content-sha256>\n" for every input file (sorted).
func hashFiles(absSource string, files []string) (string, error) {
	var buf bytes.Buffer
	for _, p := range files {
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
		Tests:      true, // inputs include *_test.go files
		BuildFlags: []string{"-mod=readonly"},
		Fset:       token.NewFileSet(),
	}
	return packages.Load(cfg, "./...")
}

func isXUI(pkgPath, modulePath string) bool {
	return pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
}

// verifyPackages checks that every XUI package variant loaded and type-checked
// cleanly, that every input package directory is present, and that the union of
// analyzed repo files equals the input file set exactly.
func verifyPackages(pkgs []*packages.Package, modulePath, absSource string, inputs []string) error {
	// 1. Any error in an XUI package variant is a hard stop (do not degrade).
	var errs []string
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		for _, e := range p.Errors {
			errs = append(errs, p.PkgPath+": "+e.Error())
		}
		if p.Types == nil || p.TypesInfo == nil {
			errs = append(errs, p.PkgPath+": missing types info")
		}
	}
	if len(errs) > 0 {
		sort.Strings(errs)
		head := errs
		if len(head) > 12 {
			head = head[:12]
		}
		return fmt.Errorf("type-check errors in %d package variant(s) (stop, no artifact):\n%s",
			len(errs), strings.Join(head, "\n"))
	}

	// 2. Every input package dir must be present among loaded XUI packages.
	wantDirs := map[string]bool{}
	for _, p := range inputs {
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
			return fmt.Errorf("input package not loaded: %s (%s) — stop, no artifact", dir, wantPath)
		}
	}

	// 3. The union of analyzed repo files (across all XUI variants, GoFiles ∪
	// CompiledGoFiles) must equal the input file set exactly. Files outside the
	// checkout (generated _testmain.go in the build cache) are not repo files
	// and are ignored.
	analyzed := map[string]bool{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		for _, f := range append(append([]string{}, p.GoFiles...), p.CompiledGoFiles...) {
			rel, err := filepath.Rel(absSource, f)
			if err != nil {
				continue // outside the checkout
			}
			rel = filepath.ToSlash(rel)
			if rel == ".." || strings.HasPrefix(rel, "../") {
				continue
			}
			analyzed[rel] = true
		}
	}
	inputSet := map[string]bool{}
	for _, p := range inputs {
		inputSet[p] = true
	}
	for p := range inputSet {
		if !analyzed[p] {
			return fmt.Errorf("input file not analyzed: %s — stop, no artifact", p)
		}
	}
	for p := range analyzed {
		if !inputSet[p] {
			return fmt.Errorf("analyzed file not in input set: %s — stop, no artifact", p)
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

// representativePackages picks, for every XUI package path, the variant with
// the most syntax files (production + internal *_test.go files when tests
// exist), tie-broken by package ID. Test-main packages ("<pkg>.test") are
// skipped: they are generated harnesses, not declarations. External test
// packages ("<pkg>_test") have their own package path and remain their own
// representative.
func representativePackages(pkgs []*packages.Package, modulePath string) []*packages.Package {
	groups := map[string][]*packages.Package{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		if strings.HasSuffix(p.PkgPath, ".test") && p.Name == "main" {
			continue // generated test-main harness
		}
		if p.Types == nil || p.TypesInfo == nil || len(p.Syntax) == 0 {
			continue
		}
		groups[p.PkgPath] = append(groups[p.PkgPath], p)
	}
	out := make([]*packages.Package, 0, len(groups))
	for _, group := range groups {
		best := group[0]
		for _, p := range group[1:] {
			switch {
			case len(p.Syntax) > len(best.Syntax):
				best = p
			case len(p.Syntax) == len(best.Syntax) && p.ID < best.ID:
				best = p
			}
		}
		out = append(out, best)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PkgPath < out[j].PkgPath })
	return out
}

// ----------------------------- Catalog building -----------------------------

type methodRec struct {
	name      string
	file      string
	line      int
	column    int
	signature string
	fn        *types.Func // object identity
}

type edgeRec struct {
	file          string
	line          int
	column        int
	elementKind   string // "interface" | "type-element" | "tilde" | "union-member"
	targetKey     string // "<pkgpath>.<Name>" ("" if unresolved — but unresolved stops the run)
	targetPkgPath string
	targetName    string
	xuiOwned      bool
	obj           types.Object // resolved TypeName object (nil never persisted; unresolved stops)
	tilde         bool
}

type expandedRec struct {
	name       string
	signature  string
	origin     string // "explicit" | "embedded"
	declaredBy string // dotted key of the declaring interface
	via        []string
}

type ifaceRec struct {
	packagePath string
	name        string
	testOnly    bool
	file        string
	line        int
	column      int
	explicit    []methodRec
	edges       []edgeRec
	expanded    []expandedRec
}

type catalogStats struct {
	interfaceCount int
	prodCount      int
	testOnlyCount  int
	explicitCount  int
	embeddedCount  int
	expandedCount  int
}

func buildCatalog(reps []*packages.Package, absSource string, inputSet map[string]bool, modulePath string) ([]ifaceRec, catalogStats, error) {
	var stats catalogStats
	var all []ifaceRec

	type pending struct {
		idx int // index into all
		tn  *types.TypeName
	}
	var pend []pending

	// Pass 1: enumerate named interface declarations from input files.
	for _, p := range reps {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			relFile := relOr(absSource, fset.Position(file.Pos()).Filename)
			if !inputSet[relFile] {
				continue
			}
			for _, d := range file.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, spec := range gd.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}
					if ts.Assign.IsValid() {
						continue // alias, not a named declaration
					}
					it, ok := ts.Type.(*ast.InterfaceType)
					if !ok {
						continue
					}
					obj := info.Defs[ts.Name]
					if obj == nil {
						return nil, stats, fmt.Errorf("interface %s in %s: no go/types object — stop, no artifact", ts.Name.Name, relFile)
					}
					tn, ok := obj.(*types.TypeName)
					if !ok {
						return nil, stats, fmt.Errorf("interface %s in %s: object is not a TypeName — stop, no artifact", ts.Name.Name, relFile)
					}
					if _, ok := tn.Type().(*types.Named); !ok {
						return nil, stats, fmt.Errorf("interface %s in %s: type is not *types.Named — stop, no artifact", ts.Name.Name, relFile)
					}
					if _, ok := tn.Type().Underlying().(*types.Interface); !ok {
						return nil, stats, fmt.Errorf("interface %s in %s: underlying type is not *types.Interface — stop, no artifact", ts.Name.Name, relFile)
					}
					pos := fset.Position(ts.Name.Pos())
					rec := ifaceRec{
						packagePath: p.PkgPath,
						name:        ts.Name.Name,
						testOnly:    strings.HasSuffix(relFile, "_test.go"),
						file:        relFile,
						line:        pos.Line,
						column:      pos.Column,
					}
					// Explicit methods and embedded elements, in declaration order.
					for _, field := range it.Methods.List {
						fpos := fset.Position(field.Pos())
						if len(field.Names) > 0 {
							id := field.Names[0]
							mobj := info.Defs[id]
							fn, ok := mobj.(*types.Func)
							if !ok || fn == nil {
								return nil, stats, fmt.Errorf("interface %s: explicit method %s at %s:%d cannot be resolved by go/types — stop, no artifact",
									rec.name, id.Name, rec.file, fpos.Line)
							}
							rec.explicit = append(rec.explicit, methodRec{
								name:      fn.Name(),
								file:      rec.file,
								line:      fpos.Line,
								column:    fpos.Column,
								signature: types.TypeString(fn.Type(), nil),
								fn:        fn,
							})
							continue
						}
						// Embedded element (no method name).
						edge, err := resolveEmbedded(info, field.Type, rec.file, fpos.Line, fpos.Column, rec.name, modulePath)
						if err != nil {
							return nil, stats, err
						}
						rec.edges = append(rec.edges, edge...)
					}
					all = append(all, rec)
					pend = append(pend, pending{idx: len(all) - 1, tn: tn})
				}
			}
		}
	}

	// Keyed access for attribution.
	byKey := map[string]*ifaceRec{}
	for i := range all {
		byKey[all[i].packagePath+"."+all[i].name] = &all[i]
	}

	// Pass 2: expand method sets with types.NewMethodSet, cross-check against
	// types.Interface.Complete(), attribute origin by object identity.
	for _, pd := range pend {
		rec := &all[pd.idx]
		key := rec.packagePath + "." + rec.name
		named, ok := pd.tn.Type().(*types.Named)
		if !ok {
			return nil, stats, fmt.Errorf("interface %s: cannot re-resolve *types.Named — stop", key)
		}
		ms := types.NewMethodSet(named)
		complete, ok := named.Underlying().(*types.Interface)
		if !ok {
			return nil, stats, fmt.Errorf("interface %s: underlying is not *types.Interface — stop", key)
		}
		completed := complete.Complete()
		if ms.Len() != completed.NumMethods() {
			return nil, stats, fmt.Errorf("interface %s: types.NewMethodSet has %d methods but types.Interface.Complete() has %d — stop, no artifact",
				key, ms.Len(), completed.NumMethods())
		}
		for i := 0; i < ms.Len(); i++ {
			sel := ms.At(i)
			fn, ok := sel.Obj().(*types.Func)
			if !ok {
				return nil, stats, fmt.Errorf("interface %s: expanded method %q object is not *types.Func — stop", key, sel.Obj().Name())
			}
			origin := "embedded"
			declaredBy := ""
			via := []string{}
			explicit := false
			for _, m := range rec.explicit {
				if m.fn == fn { // object identity
					explicit = true
					break
				}
			}
			if explicit {
				origin = "explicit"
				declaredBy = key
			} else {
				chain, declarer, found := attributeEmbedded(fn, rec.edges, byKey, []string{key})
				if !found {
					return nil, stats, fmt.Errorf("interface %s: expanded method %s cannot be attributed by object identity — stop, no artifact", key, fn.Name())
				}
				declaredBy = declarer
				via = chain
			}
			rec.expanded = append(rec.expanded, expandedRec{
				name:       fn.Name(),
				signature:  types.TypeString(fn.Type(), nil),
				origin:     origin,
				declaredBy: declaredBy,
				via:        via,
			})
		}
	}

	// Stats + stable ordering.
	for i := range all {
		r := &all[i]
		sort.SliceStable(r.explicit, func(a, b int) bool {
			if r.explicit[a].line != r.explicit[b].line {
				return r.explicit[a].line < r.explicit[b].line
			}
			if r.explicit[a].column != r.explicit[b].column {
				return r.explicit[a].column < r.explicit[b].column
			}
			return r.explicit[a].name < r.explicit[b].name
		})
		sort.SliceStable(r.edges, func(a, b int) bool {
			if r.edges[a].line != r.edges[b].line {
				return r.edges[a].line < r.edges[b].line
			}
			if r.edges[a].column != r.edges[b].column {
				return r.edges[a].column < r.edges[b].column
			}
			return r.edges[a].targetKey < r.edges[b].targetKey
		})
		sort.SliceStable(r.expanded, func(a, b int) bool {
			return r.expanded[a].name < r.expanded[b].name
		})
		stats.interfaceCount++
		if r.testOnly {
			stats.testOnlyCount++
		} else {
			stats.prodCount++
		}
		stats.explicitCount += len(r.explicit)
		stats.embeddedCount += len(r.edges)
		stats.expandedCount += len(r.expanded)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].packagePath != all[j].packagePath {
			return all[i].packagePath < all[j].packagePath
		}
		return all[i].name < all[j].name
	})
	return all, stats, nil
}

// attributeEmbedded finds, by *types.Func object identity, the chain of
// embedded elements (declaration order, depth-first) from the interface whose
// edges are given to the interface that declares fn. External (non-XUI)
// embedded interfaces are matched against their complete method set. Returns
// the chain (excluding the starting interface) and the declarer key.
func attributeEmbedded(fn *types.Func, edges []edgeRec, byKey map[string]*ifaceRec, seen []string) ([]string, string, bool) {
	for _, e := range edges {
		key := e.targetKey
		if key == "" {
			continue
		}
		// Cycle guard: Go forbids cyclic embedding, but stay defensive.
		dup := false
		for _, s := range seen {
			if s == key {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if target, ok := byKey[key]; ok && e.xuiOwned {
			for _, m := range target.explicit {
				if m.fn == fn { // object identity
					return []string{key}, key, true
				}
			}
			if chain, declarer, found := attributeEmbedded(fn, target.edges, byKey, append(seen, key)); found {
				return append([]string{key}, chain...), declarer, true
			}
			continue
		}
		// External embedded interface: match against its method set.
		if tn, ok := e.obj.(*types.TypeName); ok && tn != nil {
			if iface, ok := tn.Type().Underlying().(*types.Interface); ok {
				c := iface.Complete()
				for i := 0; i < c.NumMethods(); i++ {
					if c.Method(i) == fn { // object identity
						return []string{key}, key, true
					}
				}
			}
		}
	}
	return nil, "", false
}

// resolveEmbedded resolves one embedded interface element expression to
// TypeName objects by go/types object identity. Unions and approximation
// elements (~T) are decomposed into their leaf named-type members; each leaf
// becomes one edge. Returns an error (stop condition) when a leaf cannot be
// resolved exactly.
func resolveEmbedded(info *types.Info, expr ast.Expr, file string, line, column int, ifaceName string, modulePath string) ([]edgeRec, error) {
	switch t := expr.(type) {
	case *ast.ParenExpr:
		return resolveEmbedded(info, t.X, file, line, column, ifaceName, modulePath)
	case *ast.UnaryExpr:
		if t.Op == token.TILDE {
			edges, err := resolveEmbedded(info, t.X, file, line, column, ifaceName, modulePath)
			if err != nil {
				return nil, err
			}
			for i := range edges {
				edges[i].tilde = true
				if edges[i].elementKind == "interface" {
					edges[i].elementKind = "tilde"
				}
			}
			return edges, nil
		}
	case *ast.BinaryExpr:
		if t.Op == token.OR {
			left, err := resolveEmbedded(info, t.X, file, line, column, ifaceName, modulePath)
			if err != nil {
				return nil, err
			}
			right, err := resolveEmbedded(info, t.Y, file, line, column, ifaceName, modulePath)
			if err != nil {
				return nil, err
			}
			edges := append(left, right...)
			for i := range edges {
				if edges[i].elementKind == "interface" {
					edges[i].elementKind = "union-member"
				}
			}
			return edges, nil
		}
	case *ast.Ident:
		return embeddedEdge(info.Uses[t], "interface", file, line, column, ifaceName, false, modulePath)
	case *ast.SelectorExpr:
		return embeddedEdge(info.Uses[t.Sel], "interface", file, line, column, ifaceName, false, modulePath)
	}
	return nil, fmt.Errorf("interface %s: embedded element at %s:%d cannot be resolved exactly by go/types — stop, no artifact",
		ifaceName, file, line)
}

func embeddedEdge(obj types.Object, kind, file string, line, column int, ifaceName string, tilde bool, modulePath string) ([]edgeRec, error) {
	tn, ok := obj.(*types.TypeName)
	if !ok || tn == nil {
		return nil, fmt.Errorf("interface %s: embedded element at %s:%d does not resolve to a TypeName — stop, no artifact",
			ifaceName, file, line)
	}
	pkgPath := ""
	if tn.Pkg() != nil {
		pkgPath = tn.Pkg().Path()
	}
	_, isIface := tn.Type().Underlying().(*types.Interface)
	elementKind := kind
	if !isIface && elementKind == "interface" {
		elementKind = "type-element"
	}
	xuiOwned := pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
	return []edgeRec{{
		file:          file,
		line:          line,
		column:        column,
		elementKind:   elementKind,
		targetKey:     pkgPath + "." + tn.Name(),
		targetPkgPath: pkgPath,
		targetName:    tn.Name(),
		xuiOwned:      xuiOwned,
		obj:           tn,
		tilde:         tilde,
	}}, nil
}

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}

// ----------------------------- Output -----------------------------

func ifaceJSON(r ifaceRec) map[string]interface{} {
	explicit := make([]map[string]interface{}, 0, len(r.explicit))
	for _, m := range r.explicit {
		explicit = append(explicit, map[string]interface{}{
			"name": m.name, "file": m.file, "line": m.line, "column": m.column,
			"signature": m.signature,
		})
	}
	edges := make([]map[string]interface{}, 0, len(r.edges))
	for _, e := range r.edges {
		edges = append(edges, map[string]interface{}{
			"file": e.file, "line": e.line, "column": e.column,
			"element_kind": e.elementKind, "target_package": e.targetPkgPath,
			"target_name": e.targetName, "target_key": e.targetKey,
			"xui_owned": e.xuiOwned, "tilde": e.tilde,
		})
	}
	expanded := make([]map[string]interface{}, 0, len(r.expanded))
	for _, m := range r.expanded {
		entry := map[string]interface{}{
			"name": m.name, "signature": m.signature, "origin": m.origin,
			"declared_by": m.declaredBy,
		}
		if len(m.via) > 0 {
			entry["via"] = m.via
		} else {
			entry["via"] = []string{}
		}
		expanded = append(expanded, entry)
	}
	return map[string]interface{}{
		"package_path":           r.packagePath,
		"name":                   r.name,
		"test_only":              r.testOnly,
		"declaration_file":       r.file,
		"declaration_line":       r.line,
		"declaration_column":     r.column,
		"explicit_method_count":  len(r.explicit),
		"embedded_element_count": len(r.edges),
		"expanded_method_count":  len(r.expanded),
		"explicit_methods":       explicit,
		"embedded_elements":      edges,
		"expanded_method_set":    expanded,
	}
}

func writeJSON(path string, artifact map[string]interface{}) error {
	list, _ := artifact["interfaces"].([]ifaceRec)
	out := make([]map[string]interface{}, 0, len(list))
	for _, r := range list {
		out = append(out, ifaceJSON(r))
	}
	doc := map[string]interface{}{"meta": artifact["meta"], "interfaces": out}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func writeTSV(path string, list []ifaceRec) error {
	var buf bytes.Buffer
	buf.WriteString("package_path\tinterface\ttest_only\tdeclaration_file\tdeclaration_line\tdeclaration_column\telement\tname\tdetail\n")
	for _, r := range list {
		fmt.Fprintf(&buf, "%s\t%s\t%t\t%s\t%d\t%d\tinterface\t-\t-\n",
			r.packagePath, r.name, r.testOnly, r.file, r.line, r.column)
		for _, m := range r.explicit {
			fmt.Fprintf(&buf, "%s\t%s\t%t\t%s\t%d\t%d\texplicit_method\t%s\t%s\n",
				r.packagePath, r.name, r.testOnly, r.file, r.line, r.column, m.name, m.signature)
		}
		for _, e := range r.edges {
			fmt.Fprintf(&buf, "%s\t%s\t%t\t%s\t%d\t%d\tembedded_element\t%s\t%s\n",
				r.packagePath, r.name, r.testOnly, r.file, r.line, r.column, e.targetKey, e.elementKind)
		}
		for _, m := range r.expanded {
			detail := fmt.Sprintf("origin=%s;declared_by=%s;signature=%s", m.origin, m.declaredBy, m.signature)
			fmt.Fprintf(&buf, "%s\t%s\t%t\t%s\t%d\t%d\texpanded_method\t%s\t%s\n",
				r.packagePath, r.name, r.testOnly, r.file, r.line, r.column, m.name, detail)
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
