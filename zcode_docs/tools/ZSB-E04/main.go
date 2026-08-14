// Command ZSB-E04 builds an exact, offline, searchable inventory of Go struct
// types and their fields together with the raw, mechanically-parsed struct tags
// present on each field, for every XUI-owned PRODUCTION Go file.
//
// It records each named and anonymous struct literal (*ast.StructType node),
// every field (expanded one record per declared name; embedded fields get a
// single record whose name is the embedded type's right-most identifier), the
// field's source-rendered type, exported/embedded status, repo-relative
// position, and the field's struct tag — both the exact tag literal and a
// mechanical, key-by-key breakdown that preserves exact values and
// comma-separated options (omitempty-like) verbatim. No tag value is
// interpreted, normalised or corrected: malformed tag chunks are recorded raw.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// All production packages must load and type-check cleanly (go/packages +
// go/types), otherwise the generator stops and writes no artifact. A separate,
// independent go/parser pass recounts structs and fields and must reconcile
// exactly with the enumeration, otherwise the generator stops and writes no
// artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <structs.json> [-tsv <fields.tsv>]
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
	"go/printer"
	"go/token"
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

const generatorPath = "zcode_docs/tools/ZSB-E04"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e04:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	out := flag.String("out", "", "output JSON artifact path (required)")
	tsv := flag.String("tsv", "", "optional output TSV artifact path (flat field view)")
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

	// --- Build the struct/field/tag inventory.
	structs, structCount, fieldCount, taggedFieldCount, tagKeyStats, err := buildIndex(xui, absSource)
	if err != nil {
		return err
	}

	// --- Independent go/parser reconciliation (hard gate).
	if err := reconcile(absSource, prodFiles, structCount, fieldCount); err != nil {
		return fmt.Errorf("independent AST reconciliation: %w", err)
	}

	// --- Emit JSON artifact.
	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	tagKeys := make([]string, 0, len(tagKeyStats))
	for k := range tagKeyStats {
		tagKeys = append(tagKeys, k)
	}
	sort.Strings(tagKeys)

	meta := metaBlock{
		TaskID:            "ZSB-E04",
		SourceBaseCommit:  *sourceCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		StructCount:       structCount,
		FieldCount:        fieldCount,
		TaggedFieldCount:  taggedFieldCount,
		StructModel: "every *ast.StructType node in a production file, whether named " +
			"(declared via a type spec: 'type T struct{...}') or anonymous (a struct " +
			"literal appearing inline, e.g. as a field/param/map/array/chan type, a " +
			"composite-literal type, or a conversion/type-assertion operand); interface " +
			"types are not structs and are not recorded",
		StructKey: "repo-relative file + line + column of the StructType node " +
			"(unique within a file); structs are sorted by package_path, file, line, column",
		FieldModel: "each struct field expanded to one record per declared name " +
			"('A, B int' yields two field records sharing type and tag); a field with no " +
			"names is an embedded field and yields one record whose name is the embedded " +
			"type's right-most identifier; records preserve source declaration order",
		FieldKey: "repo-relative file + line + column of the field's first token; " +
			"fields are sorted by line then column (source declaration order)",
		TagModel: "the field's *ast.Field.Tag literal is recorded verbatim " +
			"(tag_literal, with surrounding backticks) and its strconv.Unquote form " +
			"(tag_string); the tag_string is split mechanically into key:\"value\" " +
			"entries preserving the exact quoted value and the comma-separated options " +
			"(the part before the first comma as name, the parts after as options); " +
			"chunks that are not well-formed key:\"value\" pairs are recorded raw in " +
			"the entry's malformed list — no value is interpreted, normalised or corrected",
		TagKeyStats: tagKeyStats,
		TagKeys:     tagKeys,
		ResolutionModel: "structs and fields are enumerated directly from the parsed " +
			"production AST (packages.Syntax) — never from text matching; the AST is the " +
			"authoritative source for positions and tag literals. A separate independent " +
			"go/parser.ParseFile pass recounts every StructType node and every expanded " +
			"field and must reconcile exactly with the enumeration (hard gate, else stop " +
			"and write no artifact)",
	}
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)

	artifact := artifactBlock{Meta: meta, Structs: structs}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, structs); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-e04: %d packages, %d structs, %d fields (%d tagged) -> %s (sha256 %s)\n",
		len(pkgPaths), structCount, fieldCount, taggedFieldCount, *out, jsonSum)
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

// ----------------------------- Inventory building -----------------------------

type structRec struct {
	PackagePath string     `json:"package_path"`
	File        string     `json:"file"`
	Line        int        `json:"line"`
	Column      int        `json:"column"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`     // "named" | "anonymous"
	Context     string     `json:"context"`  // where the struct appears (parent AST type); "type_declaration" for named
	Alias       bool       `json:"is_alias"` // named via a type alias (type T = struct{...})
	FieldCount  int        `json:"field_count"`
	Fields      []fieldRec `json:"fields"`
}

type fieldRec struct {
	Name       string     `json:"name"`
	File       string     `json:"file"`
	Line       int        `json:"line"`
	Column     int        `json:"column"`
	Type       string     `json:"type"`
	Exported   bool       `json:"exported"`
	Embedded   bool       `json:"embedded"`
	TagPresent bool       `json:"tag_present"`
	TagLiteral string     `json:"tag_literal,omitempty"` // raw source incl. backticks
	TagString  string     `json:"tag_string,omitempty"`  // strconv.Unquote form
	TagKeys    []string   `json:"tag_keys,omitempty"`    // sorted distinct keys present
	Tags       []tagEntry `json:"tags,omitempty"`        // mechanical key-by-key breakdown
}

type tagEntry struct {
	Key       string   `json:"key"`
	Value     string   `json:"value"`               // exact content between quotes (incl. options)
	Name      string   `json:"name"`                // part of value before the first comma
	Options   []string `json:"options"`             // parts of value after the first comma
	Raw       string   `json:"raw"`                 // the exact key:"value" segment
	Malformed []string `json:"malformed,omitempty"` // raw chunks that were not well-formed
}

func buildIndex(pkgs []*packages.Package, absSource string) ([]structRec, int, int, int, map[string]int, error) {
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

	var out []structRec
	structCount, fieldCount, taggedFieldCount := 0, 0, 0
	tagKeyStats := map[string]int{}

	printerCfg := printer.Config{Mode: printer.UseSpaces, Tabwidth: 4}

	for _, p := range pkgs {
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}

			// Walk with parent tracking so each StructType knows its immediate parent
			// (used to classify named vs anonymous and the anonymous context).
			w := &parentWalker{}
			ast.Walk(w, file)

			for _, occ := range w.occurrences {
				st := occ.st
				parent := occ.parent

				spos := fset.Position(st.Pos())
				rec := structRec{
					PackagePath: p.PkgPath,
					File:        relOr(absSource, spos.Filename),
					Line:        spos.Line,
					Column:      spos.Column,
					Fields:      []fieldRec{},
				}

				// Named iff the immediate parent is a TypeSpec whose Type is this struct.
				if ts, ok := parent.(*ast.TypeSpec); ok && ts.Type == st {
					rec.Kind = "named"
					rec.Context = "type_declaration"
					rec.Name = ts.Name.Name
					if ts.Assign != token.NoPos {
						rec.Alias = true
					}
				} else {
					rec.Kind = "anonymous"
					rec.Context = contextOf(parent)
				}

				if st.Fields != nil {
					for _, fld := range st.Fields.List {
						typeStr := renderType(printerCfg, fset, fld.Type)
						var tagLit, tagStr string
						var tagPresent bool
						var entries []tagEntry
						var keys []string
						if fld.Tag != nil {
							tagPresent = true
							tagLit = fld.Tag.Value
							if us, err := unquoteGoString(fld.Tag.Value); err == nil {
								tagStr = us
								entries, keys = parseStructTag(us)
							} else {
								// Unquote should never fail for clean Go (parser guarantees a
								// valid string literal); record the raw literal defensively.
								entries = []tagEntry{{Malformed: []string{tagLit}}}
							}
						}

						names := fld.Names
						isEmbedded := len(names) == 0
						if isEmbedded {
							// Embedded field: derive the name from the type's right-most ident.
							names = []*ast.Ident{{Name: embeddedName(fld.Type)}}
						}
						for _, nm := range names {
							if nm.Name == "" && !isEmbedded {
								continue // blank or missing; skip (should not happen for named)
							}
							fpos := fset.Position(fld.Pos())
							frec := fieldRec{
								Name:       nm.Name,
								File:       relOr(absSource, fpos.Filename),
								Line:       fpos.Line,
								Column:     fpos.Column,
								Type:       typeStr,
								Exported:   ast.IsExported(nm.Name),
								Embedded:   isEmbedded,
								TagPresent: tagPresent,
							}
							if tagPresent {
								frec.TagLiteral = tagLit
								frec.TagString = tagStr
								frec.Tags = entries
								frec.TagKeys = keys
								taggedFieldCount++
								for _, k := range keys {
									tagKeyStats[k]++
								}
							}
							rec.Fields = append(rec.Fields, frec)
							fieldCount++
						}
					}
				}
				rec.FieldCount = len(rec.Fields)
				out = append(out, rec)
				structCount++
			}
		}
	}

	// Sort structs by package_path, file, line, column; fields by line, column.
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.PackagePath != b.PackagePath {
			return a.PackagePath < b.PackagePath
		}
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})
	for s := range out {
		fs := out[s].Fields
		sort.SliceStable(fs, func(i, j int) bool {
			if fs[i].Line != fs[j].Line {
				return fs[i].Line < fs[j].Line
			}
			return fs[i].Column < fs[j].Column
		})
		out[s].Fields = fs
	}
	return out, structCount, fieldCount, taggedFieldCount, tagKeyStats, nil
}

// structOccurrence pairs a StructType with its immediate AST parent.
type structOccurrence struct {
	st     *ast.StructType
	parent ast.Node
}

// parentWalker walks an AST maintaining an ancestor stack and collects every
// *ast.StructType node together with its immediate parent node.
type parentWalker struct {
	stack       []ast.Node
	occurrences []structOccurrence
}

func (w *parentWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	if st, ok := node.(*ast.StructType); ok {
		var parent ast.Node
		if n := len(w.stack); n >= 1 {
			parent = w.stack[n-1]
		}
		w.occurrences = append(w.occurrences, structOccurrence{st: st, parent: parent})
	}
	w.stack = append(w.stack, node)
	return w
}

// contextOf returns a short, mechanical description of where an anonymous struct
// appears, derived solely from its immediate parent's concrete AST type.
func contextOf(parent ast.Node) string {
	switch parent.(type) {
	case *ast.CompositeLit:
		return "composite_literal"
	case *ast.Field:
		return "field_type"
	case *ast.ValueSpec:
		return "value_spec"
	case *ast.ArrayType:
		return "array_element"
	case *ast.MapType:
		return "map_value"
	case *ast.ChanType:
		return "chan_value"
	case *ast.CallExpr:
		return "call_or_conversion"
	case *ast.ParenExpr:
		return "paren"
	case *ast.StarExpr:
		return "pointer"
	case *ast.TypeAssertExpr:
		return "type_assertion"
	case *ast.FuncType:
		return "func_type"
	case *ast.BinaryExpr:
		return "binary_expr"
	case *ast.IndexExpr:
		return "index_expr"
	case *ast.IndexListExpr:
		return "index_list_expr"
	case *ast.Ellipsis:
		return "ellipsis"
	case nil:
		return "top_level"
	default:
		return fmt.Sprintf("ast:%T", parent)
	}
}

// renderType renders a field's type expression back to source text using a fixed
// printer config (deterministic).
func renderType(cfg printer.Config, fset *token.FileSet, expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	var buf bytes.Buffer
	if err := cfg.Fprint(&buf, fset, expr); err != nil {
		// Printing a valid type expression never fails; fall back to a plain
		// identifier rendering to keep the record well-formed.
		return ""
	}
	return buf.String()
}

// embeddedName returns the right-most identifier of an embedded field's type
// expression (e.g. *pkg.Foo -> Foo, Foo -> Foo), matching how Go names embedded
// fields. Pointer, generic index and selector syntax are stripped mechanically.
func embeddedName(t ast.Expr) string {
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	if idx, ok := t.(*ast.IndexExpr); ok {
		t = idx.X
	}
	if idx, ok := t.(*ast.IndexListExpr); ok {
		t = idx.X
	}
	if sel, ok := t.(*ast.SelectorExpr); ok {
		if sel.Sel != nil {
			return sel.Sel.Name
		}
		return ""
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

// unquoteGoString unquotes a Go string literal (backtick or double-quoted),
// returning the underlying string value. Returns an error for a malformed
// literal (which cannot occur for clean Go source but is handled defensively).
func unquoteGoString(lit string) (string, error) {
	return strconv.Unquote(lit)
}

// parseStructTag mechanically splits a (backtick-unquoted) struct tag string
// into its key:"value" entries, preserving the exact quoted value verbatim and
// separating the part before the first comma (name) from the comma-separated
// parts after it (options). Chunks that are not well-formed key:"value" pairs
// are recorded raw in the last entry's malformed list; nothing is dropped,
// interpreted or corrected. Returns the entries and the sorted distinct keys.
func parseStructTag(tag string) ([]tagEntry, []string) {
	var entries []tagEntry
	keySet := map[string]bool{}
	s := tag
	for s != "" {
		// Skip leading spaces / tabs.
		i := 0
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\r' || s[i] == '\n') {
			i++
		}
		s = s[i:]
		if s == "" {
			break
		}
		// Find the next double quote — everything before it (minus a trailing
		// colon) is the key.
		q := strings.IndexByte(s, '"')
		if q < 0 {
			// No quote at all: the whole remainder is malformed.
			entries = appendMalformed(entries, s)
			break
		}
		keyPart := s[:q]
		key := keyPart
		if strings.HasSuffix(key, ":") {
			key = key[:len(key)-1]
		}
		// Find the closing quote.
		rest := s[q+1:]
		end := strings.IndexByte(rest, '"')
		if end < 0 {
			// Unterminated quote: record the remainder raw.
			entries = appendMalformed(entries, s)
			break
		}
		value := rest[:end]
		raw := keyPart + "\"" + value + "\""
		name := value
		opts := []string{}
		if comma := strings.IndexByte(value, ','); comma >= 0 {
			name = value[:comma]
			opts = strings.Split(value[comma+1:], ",")
		}
		entries = append(entries, tagEntry{
			Key:     key,
			Value:   value,
			Name:    name,
			Options: opts,
			Raw:     raw,
		})
		if key != "" {
			keySet[key] = true
		}
		s = rest[end+1:]
	}
	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return entries, keys
}

// appendMalformed records a raw malformed chunk as a new empty-key entry. This
// keeps malformed text attached without inventing or guessing a key.
func appendMalformed(entries []tagEntry, raw string) []tagEntry {
	return append(entries, tagEntry{Malformed: []string{raw}})
}

// ----------------------------- Independent reconciliation -----------------------------

// reconcile performs an INDEPENDENT recount of StructType nodes and expanded
// fields using a fresh go/parser.ParseFile pass (separate fset, lighter parse)
// over the same production file set. The counts must match the enumeration
// exactly; otherwise the generator stops and writes no artifact.
func reconcile(absSource string, prodFiles []string, wantStructs, wantFields int) error {
	fset := token.NewFileSet()
	structs, fields := 0, 0
	for _, rel := range prodFiles {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(rel)))
		if err != nil {
			return fmt.Errorf("read %s: %w", rel, err)
		}
		f, err := parser.ParseFile(fset, rel, content, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w (stop, no artifact)", rel, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok {
				return true
			}
			structs++
			if st.Fields != nil {
				for _, fld := range st.Fields.List {
					if n := len(fld.Names); n > 0 {
						fields += n
					} else {
						fields++ // embedded
					}
				}
			}
			return true
		})
	}
	if structs != wantStructs || fields != wantFields {
		return fmt.Errorf("counts differ: structs %d != %d, fields %d != %d (stop, no artifact)",
			structs, wantStructs, fields, wantFields)
	}
	return nil
}

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID            string         `json:"task_id"`
	SourceBaseCommit  string         `json:"source_base_commit"`
	ModulePath        string         `json:"module_path"`
	GoDirective       string         `json:"go_directive"`
	Generator         string         `json:"generator"`
	ProdGoFileCount   int            `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string         `json:"prod_go_files_sha256"`
	PackageCount      int            `json:"package_count"`
	Packages          []string       `json:"packages"`
	StructCount       int            `json:"struct_count"`
	FieldCount        int            `json:"field_count"`
	TaggedFieldCount  int            `json:"tagged_field_count"`
	StructModel       string         `json:"struct_model"`
	StructKey         string         `json:"struct_key"`
	FieldModel        string         `json:"field_model"`
	FieldKey          string         `json:"field_key"`
	TagModel          string         `json:"tag_model"`
	TagKeyStats       map[string]int `json:"tag_key_stats"`
	TagKeys           []string       `json:"tag_keys"`
	ResolutionModel   string         `json:"resolution_model"`
	Exclusions        exclusions     `json:"exclusions"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type artifactBlock struct {
	Meta    metaBlock   `json:"meta"`
	Structs []structRec `json:"structs"`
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

func writeTSV(path string, structs []structRec) error {
	var buf bytes.Buffer
	// Column order ends with the always-populated tag_present bool so that empty
	// tag_keys/tag_literal cells sit in the middle of the row (no trailing
	// whitespace, which would trip `git diff --check`).
	buf.WriteString("package_path\tstruct_file\tstruct_line\tstruct_name\tstruct_kind\t" +
		"field_name\tfield_line\ttype\texported\tembedded\ttag_keys\ttag_literal\ttag_present\n")
	for _, s := range structs {
		for _, f := range s.Fields {
			keys := strings.Join(f.TagKeys, ",")
			fmt.Fprintf(&buf, "%s\t%s\t%d\t%s\t%s\t%s\t%d\t%s\t%t\t%t\t%s\t%s\t%t\n",
				s.PackagePath, s.File, s.Line, s.Name, s.Kind,
				f.Name, f.Line, f.Type, f.Exported, f.Embedded, keys, f.TagLiteral, f.TagPresent)
		}
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// ----------------------------- git + misc helpers -----------------------------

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

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}
