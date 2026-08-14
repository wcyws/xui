// Command zsb-c02 mechanically lists, for the frozen XUI source base, every
// XUI-owned named interface and every XUI-owned named type whose EXACT Go
// method set satisfies that interface — in both value form (T) and pointer
// form (*T) — using go/types method-set satisfaction (types.Implements), never
// name-based inference.
//
// The output is a stable JSON artifact: a `meta` block (task id, source base
// commit, module path, go directive, input hashes) and a sorted `records`
// array. Each record gives the interface package/file/line, the type
// package/file/line, the form (value|pointer), the test_only classification,
// and the required (interface) and provided (type, in that form) method
// signatures. Test-derived endpoints are explicitly flagged test_only.
//
// Provenance gate: before any analysis the tool verifies that -source is a git
// work tree whose HEAD exactly equals -source-commit and whose working tree is
// clean; otherwise it exits 1 WITHOUT writing any artifact.
//
// Usage:
//
//	go run . -source <checkout-dir> -source-commit <sha> -out <dir>
//
// Reproducibility: output contains no timestamps, absolute paths, host names or
// environment-derived values. All paths are repo-relative; records are sorted.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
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

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-c02:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required)")
	out := flag.String("out", "", "output directory for the artifact (required)")
	flag.Parse()

	if strings.TrimSpace(*source) == "" {
		return fmt.Errorf("-source is required")
	}
	if strings.TrimSpace(*sourceCommit) == "" {
		return fmt.Errorf("-source-commit is required")
	}
	if strings.TrimSpace(*out) == "" {
		return fmt.Errorf("-out is required")
	}

	// PROVENANCE GATE. Performed before any analysis and before creating the
	// output directory. Any failure exits non-zero writing NO artifact.
	if err := provenanceGate(*source, *sourceCommit); err != nil {
		return fmt.Errorf("provenance gate: %w", err)
	}

	modulePath, goDirective, err := readGoMod(*source)
	if err != nil {
		return err
	}

	fset := token.NewFileSet()
	pkgs, err := loadPackages(fset, *source)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}
	if len(pkgs) == 0 {
		return fmt.Errorf("no packages loaded")
	}

	// Fail loudly on hard load errors. Type-check diagnostics (soft) do not
	// prevent analysis — the frozen base vets cleanly, but we surface anything
	// unexpected rather than silently dropping a package.
	var loadErrs []string
	for _, p := range pkgs {
		for _, e := range p.Errors {
			loadErrs = append(loadErrs, fmt.Sprintf("%s: %v", p.PkgPath, e))
		}
	}
	if len(loadErrs) > 0 {
		return fmt.Errorf("packages reported errors (aborting; not writing artifact):\n  %s", strings.Join(loadErrs, "\n  "))
	}

	prodFiles, err := productionFiles(pkgs, *source)
	if err != nil {
		return err
	}

	interfaces, namedTypes, err := collect(fset, pkgs, *source, modulePath)
	if err != nil {
		return err
	}

	// Re-derive the production interface count from the collected set: only
	// named interfaces declared in non-_test.go files count as production.
	prodInterfaceCount := 0
	for _, in := range interfaces {
		if !in.TestOnly {
			prodInterfaceCount++
		}
	}

	records := satisfaction(interfaces, namedTypes)
	sortRecords(records)

	prodFileHash, err := hashProdFiles(*source, prodFiles)
	if err != nil {
		return err
	}

	meta := metaBlock{
		TaskID:          "ZSB-C02",
		SourceBaseCommit: *sourceCommit,
		ModulePath:      modulePath,
		GoDirective:     goDirective,
		Generator:       "zcode_docs/tools/ZSB-C02",
		Inputs: inputsBlock{
			ProdGoFileCount:   len(prodFiles),
			ProdGoFilesSHA256: prodFileHash,
			NamedInterfaceCount: prodInterfaceCount,
		},
	}

	artifact := artifact{Meta: meta, Records: records}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fmt.Errorf("create out dir: %w", err)
	}
	data, err := encodeArtifact(artifact)
	if err != nil {
		return err
	}
	path := filepath.Join(*out, "interface_satisfaction.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write artifact: %w", err)
	}
	h := sha256.Sum256(data)
	fmt.Printf("zsb-c02: %d interfaces (%d prod), %d named types, %d pairs -> %s (sha256 %s)\n",
		len(interfaces), prodInterfaceCount, len(namedTypes), len(records), path, hex.EncodeToString(h[:]))
	return nil
}

// provenanceGate verifies (1) -source is inside a git work tree, (2) HEAD
// exactly equals the declared source commit, (3) the working tree is clean.
func provenanceGate(source, declared string) error {
	inside, err := gitAt(source, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return fmt.Errorf("not a git work tree: %w", err)
	}
	if strings.TrimSpace(inside) != "true" {
		return fmt.Errorf("not inside a git work tree (got %q)", strings.TrimSpace(inside))
	}
	head, err := gitAt(source, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("read HEAD: %w", err)
	}
	head = strings.TrimSpace(head)
	if head != declared {
		return fmt.Errorf("HEAD %q != declared -source-commit %q", head, declared)
	}
	status, err := gitAt(source, "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("read status: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return fmt.Errorf("working tree not clean:\n%s", status)
	}
	return nil
}

// readGoMod parses the module path and go directive from <source>/go.mod. The
// frozen base is fixed, but parsing (not hardcoding) keeps the tool honest.
func readGoMod(source string) (modulePath, goDirective string, err error) {
	data, err := os.ReadFile(filepath.Join(source, "go.mod"))
	if err != nil {
		return "", "", fmt.Errorf("read go.mod: %w", err)
	}
	moduleRE := regexp.MustCompile(`(?m)^module\s+(\S+)`)
	goRE := regexp.MustCompile(`(?m)^go\s+(\S+)`)
	m := moduleRE.FindSubmatch(data)
	if m == nil {
		return "", "", fmt.Errorf("go.mod: no module directive")
	}
	g := goRE.FindSubmatch(data)
	if g == nil {
		return "", "", fmt.Errorf("go.mod: no go directive")
	}
	return string(m[1]), string(g[1]), nil
}

func loadPackages(fset *token.FileSet, source string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedFiles | packages.NeedImports | packages.NeedDeps,
		Dir:  source,
		// Tests:true so test-only named interfaces/types are also discovered
		// and classified test_only. Production variants are still returned.
		Tests: true,
		Fset:  fset,
		Env:   append(os.Environ(), "GOFLAGS=-mod=readonly"),
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, err
	}
	return pkgs, nil
}

type namedInterface struct {
	Obj      *types.TypeName // named type whose underlying is *types.Interface
	Name     string
	PkgPath  string
	File     string // repo-relative
	Line     int
	TestOnly bool
}

type namedType struct {
	Obj      *types.TypeName
	Name     string
	PkgPath  string
	File     string
	Line     int
	TestOnly bool
	Kind     string
}

func collect(fset *token.FileSet, pkgs []*packages.Package, source, modulePath string) (interfaces []namedInterface, allTypes []namedType, err error) {
	seenIface := map[string]bool{}
	seenType := map[string]bool{}
	for _, p := range pkgs {
		if !isOwned(p.PkgPath, modulePath) {
			continue
		}
		// Skip synthesized test-binary packages ("<pkg>.test"): go/packages
		// emits one per test variant holding a generated _testmain.go in the
		// build cache. It owns no user-declared named types.
		if strings.HasSuffix(p.PkgPath, ".test") {
			continue
		}
		if p.Types == nil {
			continue
		}
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			tn, ok := obj.(*types.TypeName)
			if !ok {
				continue
			}
			// Skip type aliases: they do not introduce a distinct named type
			// with its own method set, only another spelling of an existing
			// type. Counting them would double-count the same declaration.
			if tn.IsAlias() {
				continue
			}
			named, ok := tn.Type().(*types.Named)
			if !ok {
				continue
			}
			file, line, err := posOf(fset, tn.Pos(), source)
			if err != nil {
				return nil, nil, err
			}
			testOnly := strings.HasSuffix(file, "_test.go")
			key := file + ":" + name
			underlying := named.Underlying()
			if _, ok := underlying.(*types.Interface); ok {
				if !seenIface[key] {
					seenIface[key] = true
					interfaces = append(interfaces, namedInterface{
						Obj: tn, Name: name, PkgPath: p.PkgPath, File: file, Line: line, TestOnly: testOnly,
					})
				}
			}
			if !seenType[key] {
				seenType[key] = true
				allTypes = append(allTypes, namedType{
					Obj: tn, Name: name, PkgPath: p.PkgPath, File: file, Line: line,
					TestOnly: testOnly, Kind: kindOf(underlying),
				})
			}
		}
	}
	sort.Slice(interfaces, func(i, j int) bool { return lessIface(interfaces[i], interfaces[j]) })
	sort.Slice(allTypes, func(i, j int) bool { return lessType(allTypes[i], allTypes[j]) })
	return interfaces, allTypes, nil
}

func isOwned(pkgPath, modulePath string) bool {
	return pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
}

func posOf(fset *token.FileSet, pos token.Pos, source string) (file string, line int, err error) {
	if pos == token.NoPos {
		return "", 0, fmt.Errorf("no position for object")
	}
	posn := fset.Position(pos)
	abs, err := filepath.Abs(source)
	if err != nil {
		return "", 0, err
	}
	rel, err := filepath.Rel(abs, posn.Filename)
	if err != nil {
		return "", 0, err
	}
	// Guard against escaping the repo root.
	rel = filepath.ToSlash(rel)
	if strings.HasPrefix(rel, "../") {
		return "", 0, fmt.Errorf("position outside source tree: %s", posn.Filename)
	}
	return rel, posn.Line, nil
}

func kindOf(t types.Type) string {
	switch t.(type) {
	case *types.Struct:
		return "struct"
	case *types.Interface:
		return "interface"
	case *types.Signature:
		return "func"
	case *types.Pointer:
		return "pointer"
	case *types.Slice:
		return "slice"
	case *types.Array:
		return "array"
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	case *types.Basic:
		return "basic"
	default:
		return "other"
	}
}

// satisfaction computes the exact method-set satisfaction matrix. For every
// (interface, type) pair it asks go/types whether the type's method set (value
// form) and the pointer-to-type method set (pointer form) implement the
// interface, emitting a record per true form. Every emitted pair is therefore
// independently re-checked by go/types — not inferred from names.
func satisfaction(interfaces []namedInterface, types_ []namedType) []record {
	qual := func(p *types.Package) string {
		if p == nil {
			return ""
		}
		return p.Path()
	}
	var recs []record
	for _, in := range interfaces {
		ifaceNamed := in.Obj.Type().(*types.Named)
		iface := ifaceNamed.Underlying().(*types.Interface)
		required := methodSet(iface, qual) // interface's full method set
		for _, nt := range types_ {
			named, ok := nt.Obj.Type().(*types.Named)
			if !ok {
				continue
			}
			// Value form: method set of T (value-receiver methods).
			if types.Implements(named, iface) {
				provided := methodSet(named, qual)
				recs = append(recs, newRecord(in, nt, "value", required, provided))
			}
			// Pointer form: method set of *T (value- and pointer-receiver methods).
			if types.Implements(types.NewPointer(named), iface) {
				providedPtr := methodSet(types.NewPointer(named), qual)
				recs = append(recs, newRecord(in, nt, "pointer", required, providedPtr))
			}
		}
	}
	return recs
}

// methodSet renders the complete method set of a type as sorted {name,signature}
// entries, in declaration-independent (name-sorted) order for stability.
func methodSet(t types.Type, qual types.Qualifier) []methodEntry {
	ms := types.NewMethodSet(t)
	out := make([]methodEntry, 0, ms.Len())
	for i := 0; i < ms.Len(); i++ {
		sel := ms.At(i)
		fn, ok := sel.Obj().(*types.Func)
		if !ok {
			continue
		}
		out = append(out, methodEntry{Name: fn.Name(), Signature: objectString(fn, qual)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// objectString renders a method object canonically. types.ObjectString already
// produces a stable, qualifier-controlled form ("func (recv).Name sig"). We
// strip a leading "func " so the entry reads as a signature body; the entry is
// still fully qualified via the qualifier (package import paths).
func objectString(fn *types.Func, qual types.Qualifier) string {
	s := types.ObjectString(fn, qual)
	return strings.TrimPrefix(s, "func ")
}

func newRecord(in namedInterface, nt namedType, form string, required, provided []methodEntry) record {
	return record{
		Interface: endpoint{
			Name: in.Name, Package: in.PkgPath, File: in.File, Line: in.Line,
			TestOnly: in.TestOnly,
		},
		Type: typeEndpoint{
			Name: nt.Name, Package: nt.PkgPath, File: nt.File, Line: nt.Line,
			TestOnly: nt.TestOnly, Kind: nt.Kind,
		},
		Form:     form,
		TestOnly: in.TestOnly || nt.TestOnly,
		Required: required,
		Provided: provided,
	}
}

func sortRecords(recs []record) {
	sort.SliceStable(recs, func(i, j int) bool {
		a, b := recs[i], recs[j]
		if a.Interface.Package != b.Interface.Package {
			return a.Interface.Package < b.Interface.Package
		}
		if a.Interface.File != b.Interface.File {
			return a.Interface.File < b.Interface.File
		}
		if a.Interface.Line != b.Interface.Line {
			return a.Interface.Line < b.Interface.Line
		}
		if a.Interface.Name != b.Interface.Name {
			return a.Interface.Name < b.Interface.Name
		}
		if a.Type.Package != b.Type.Package {
			return a.Type.Package < b.Type.Package
		}
		if a.Type.File != b.Type.File {
			return a.Type.File < b.Type.File
		}
		if a.Type.Line != b.Type.Line {
			return a.Type.Line < b.Type.Line
		}
		if a.Type.Name != b.Type.Name {
			return a.Type.Name < b.Type.Name
		}
		return a.Form < b.Form
	})
}

func lessIface(a, b namedInterface) bool {
	if a.PkgPath != b.PkgPath {
		return a.PkgPath < b.PkgPath
	}
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Name < b.Name
}

func lessType(a, b namedType) bool {
	if a.PkgPath != b.PkgPath {
		return a.PkgPath < b.PkgPath
	}
	if a.File != b.File {
		return a.File < b.File
	}
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Name < b.Name
}

// productionFiles returns the repo-relative set of production Go files (the
// GoFiles of every XUI-owned package, test variants included, deduplicated) in
// sorted order. GoFiles excludes *_test.go by definition, so this is exactly
// the production file universe that was type-checked.
func productionFiles(pkgs []*packages.Package, source string) ([]string, error) {
	abs, err := filepath.Abs(source)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range pkgs {
		if strings.HasSuffix(p.PkgPath, ".test") {
			continue
		}
		for _, f := range p.GoFiles {
			rel, err := filepath.Rel(abs, f)
			if err != nil {
				return nil, err
			}
			rel = filepath.ToSlash(rel)
			if strings.HasPrefix(rel, "../") {
				return nil, fmt.Errorf("production file outside source tree: %s", f)
			}
			// GoFiles should already exclude *_test.go, but with Tests:true some
			// go versions surface test files here; enforce the production
			// definition explicitly so the input universe is exactly non-test.
			if strings.HasSuffix(rel, "_test.go") {
				continue
			}
			if !seen[rel] {
				seen[rel] = true
				out = append(out, rel)
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

// hashProdFiles computes sha256 over the concatenation of
// "<relpath>\n<file-sha256>\n" for every production Go file (sorted by
// relpath). This pins the exact input universe.
func hashProdFiles(source string, files []string) (string, error) {
	var buf bytes.Buffer
	for _, rel := range files {
		data, err := os.ReadFile(filepath.Join(source, filepath.FromSlash(rel)))
		if err != nil {
			return "", fmt.Errorf("read %s: %w", rel, err)
		}
		h := sha256.Sum256(data)
		fmt.Fprintf(&buf, "%s\n%s\n", rel, hex.EncodeToString(h[:]))
	}
	all := sha256.Sum256(buf.Bytes())
	return hex.EncodeToString(all[:]), nil
}

// ---- JSON artifact model ----

type metaBlock struct {
	TaskID           string      `json:"task_id"`
	SourceBaseCommit string      `json:"source_base_commit"`
	ModulePath       string      `json:"module_path"`
	GoDirective      string      `json:"go_directive"`
	Generator        string      `json:"generator"`
	Inputs           inputsBlock `json:"inputs"`
}

type inputsBlock struct {
	ProdGoFileCount     int    `json:"prod_go_file_count"`
	ProdGoFilesSHA256   string `json:"prod_go_files_sha256"`
	NamedInterfaceCount int    `json:"named_interface_count"`
}

type record struct {
	Interface endpoint     `json:"interface"`
	Type      typeEndpoint `json:"type"`
	Form      string       `json:"form"`
	TestOnly  bool         `json:"test_only"`
	Required  []methodEntry `json:"required"`
	Provided  []methodEntry `json:"provided"`
}

type endpoint struct {
	Name     string `json:"name"`
	Package  string `json:"package"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	TestOnly bool   `json:"test_only"`
}

type typeEndpoint struct {
	Name     string `json:"name"`
	Package  string `json:"package"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Kind     string `json:"kind"`
	TestOnly bool   `json:"test_only"`
}

type methodEntry struct {
	Name      string `json:"name"`
	Signature string `json:"signature"`
}

type artifact struct {
	Meta    metaBlock `json:"meta"`
	Records []record  `json:"records"`
}

// encodeArtifact produces stable, human-readable JSON: 2-space indent, no
// trailing whitespace, LF endings, deterministic key order (struct fields), and
// non-nil empty arrays so the shape never flips between null/[] across runs.
func encodeArtifact(a artifact) ([]byte, error) {
	if a.Records == nil {
		a.Records = []record{}
	}
	for i := range a.Records {
		if a.Records[i].Required == nil {
			a.Records[i].Required = []methodEntry{}
		}
		if a.Records[i].Provided == nil {
			a.Records[i].Provided = []methodEntry{}
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(a); err != nil {
		return nil, err
	}
	// json.Encoder appends a trailing newline; keep exactly one LF at EOF.
	out := bytes.TrimRight(buf.Bytes(), "\n")
	out = append(out, '\n')
	// Normalize any CRLF (defensive; encoder uses \n but be explicit).
	out = bytes.ReplaceAll(out, []byte("\r\n"), []byte("\n"))
	return out, nil
}

// ---- git plumbing ----

func gitAt(repo string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
