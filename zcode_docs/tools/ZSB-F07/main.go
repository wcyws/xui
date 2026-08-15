// Command ZSB-F07 builds an exact, offline inventory of every Go composite
// literal in every XUI-owned PRODUCTION Go file, together with the enclosing
// callable, the static type resolved by go/types, the repo-relative position,
// and the keyed/positional element form.
//
// Classification is mechanical and exhaustive:
//
//   - class = type_class + "_" + type_kind, where type_kind is the go/types
//     underlying category (struct | map | slice | array — the only categories
//     Go permits to be constructed by a composite literal) and type_class is
//     named_xui (a named/alias type declared in the XUI module), named_external
//     (a named type declared outside the module) or anonymous (an unnamed
//     type).
//   - Named XUI struct literals are first-class records: each carries the
//     canonical named-type identity block (package_path + receiver("") + name +
//     kind + repo-relative declaration file/line/column) matching the
//     ZSB-E02/ZSB-E04 convention so later joins stay exact.
//   - Map/slice/array/anonymous/external literals remain separately classified
//     facts (named external types carry package_path + name + kind; anonymous
//     types carry only the static type string).
//
// NOTHING is inferred: no defaults, no completeness, no constructor preference;
// unknowns are never guessed (any unresolved literal or named type is a hard
// stop).
//
// Provenance: the generator takes -source <checkout>, a mandatory
// -source-commit <sha> and a mandatory -mailbox-commit <sha> (the accepted
// mailbox base the resulting PR targets) and BEFORE any analysis verifies the
// checkout is a git work tree whose HEAD exactly equals the declared source
// commit, whose working tree is clean, and that the mailbox commit object
// exists in the repo object database (git cat-file -e <sha>^{commit} — the
// same input-existence proof class as the source base). On any mismatch it
// exits 1 and writes NO artifact. Both commits are recorded in every
// artifact's provenance.
//
// All production packages must load and type-check cleanly (go/packages +
// go/types), otherwise the generator stops and writes no artifact. A separate,
// independent go/parser pass recounts composite literals and elements per file
// and must reconcile exactly with the enumeration, otherwise the generator
// stops and writes no artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -out-dir <dir>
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

// commitSHARe requires a full 40-char lowercase hex commit SHA so recorded
// provenance commits are exact object names (never abbreviated).
var commitSHARe = regexp.MustCompile(`^[0-9a-f]{40}$`)

const generatorPath = "zcode_docs/tools/ZSB-F07"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-f07:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	mailboxCommit := flag.String("mailbox-commit", "", "accepted mailbox-base commit SHA recorded in provenance; must exist in the repo object database (required, mandatory)")
	outDir := flag.String("out-dir", "", "output directory for the artifacts (required)")
	flag.Parse()

	if strings.TrimSpace(*source) == "" {
		return fmt.Errorf("-source is required")
	}
	if strings.TrimSpace(*sourceCommit) == "" {
		return fmt.Errorf("-source-commit is required (mandatory)")
	}
	mailboxBase := strings.TrimSpace(*mailboxCommit)
	if mailboxBase == "" {
		return fmt.Errorf("-mailbox-commit is required (mandatory)")
	}
	if strings.TrimSpace(*outDir) == "" {
		return fmt.Errorf("-out-dir is required")
	}

	// --- Provenance gate: run BEFORE any analysis and write NO artifact on failure.
	if err := provenanceGate(*source, *sourceCommit, mailboxBase); err != nil {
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
	goModSHA, err := sha256File(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("hash go.mod: %w", err)
	}
	goSumSHA, err := sha256File(filepath.Join(absSource, "go.sum"))
	if err != nil {
		return fmt.Errorf("hash go.sum: %w", err)
	}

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
	prodSet := map[string]bool{}
	for _, p := range prodFiles {
		prodSet[p] = true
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

	// --- Build the composite-literal index.
	literals, unresolved, err := buildIndex(xui, modulePath, absSource, prodSet)
	if err != nil {
		return err
	}

	// --- Independent go/parser reconciliation (hard gate).
	recon, err := reconcile(absSource, prodFiles, literals)
	if err != nil {
		return fmt.Errorf("independent AST reconciliation: %w", err)
	}
	if len(unresolved) > 0 {
		sort.Strings(unresolved)
		return fmt.Errorf("unresolved named XUI types (%d) — stop, no artifact:\n%s",
			len(unresolved), strings.Join(unresolved, "\n"))
	}

	// --- Emit artifacts.
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return fmt.Errorf("create out dir: %w", err)
	}

	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	meta := metaBlock{
		TaskID:            "ZSB-F07",
		SourceBaseCommit:  *sourceCommit,
		MailboxBaseCommit: mailboxBase,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		GoModSHA256:       goModSHA,
		GoSumSHA256:       goSumSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		LiteralModel: "every *ast.CompositeLit node in a production file, including " +
			"nested literals and literals written without an explicit type (elided " +
			"type, e.g. the inner braces of [][]int{{1}} or a keyed map value); " +
			"positioned at the literal's type expression (or at the '{' when the " +
			"type is elided)",
		LiteralKey: "repo-relative file + line + column of the CompositeLit node " +
			"(unique within a file); literals are sorted by package_path, file, line, column",
		CallableModel: "the innermost enclosing callable: a FuncDecl (kind func, or " +
			"method with the base receiver type name, positioned at the function " +
			"name — ZSB-E02 node convention), a FuncLit (kind func_lit, name empty, " +
			"positioned at its 'func' keyword), or — only for literals outside any " +
			"function — the enclosing package-level ValueSpec (kind package_init, " +
			"name empty); literals inside a func literal nested in a function are " +
			"attributed to the func literal",
		TypeModel: "static type is Info.Types[CompositeLit].Type resolved by " +
			"go/types identity (never text/name matching); type_kind is the " +
			"underlying category (struct|map|slice|array — the only categories Go " +
			"permits as composite-literal types); type_class is named_xui (named or " +
			"alias type declared in the XUI module), named_external (named type " +
			"declared outside the module), or anonymous (unnamed type); class = " +
			"type_class + \"_\" + type_kind; named XUI types carry the canonical " +
			"identity block (package_path, receiver \"\", name, kind alias|struct|" +
			"map|slice|array, declaration file/line/column — ZSB-E02/ZSB-E04 " +
			"convention) so later joins stay exact; static_type is the " +
			"types.TypeString rendering with a package-NAME qualifier (e.g. " +
			"install.InitNodeConfig, time.Time), matching ZSB-E02's type_text",
		FormModel: "form is derived mechanically from the elements only: keyed " +
			"(every element is a KeyValueExpr), positional (no element is), mixed " +
			"(both — legal only for slice/array literals), or empty (no elements); " +
			"keyed_elements/positional_elements count the elements; for struct-kind " +
			"literals in keyed form the field names are listed in source order " +
			"(struct_fields); nothing about defaults, completeness or missing " +
			"fields is inferred",
		ResolutionModel: "literals are enumerated from the parsed production AST " +
			"(packages.Syntax) and typed via Info.Types by node identity; a missing " +
			"type record, a non-composite underlying type, or a named XUI type whose " +
			"declaration does not resolve to a production file is a hard stop with " +
			"NO artifact (never name-only resolution, never guessed); a separate " +
			"independent go/parser.ParseFile pass recounts composite literals and " +
			"keyed/positional elements per file and must reconcile exactly (hard gate)",
	}
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)

	counts := buildCounts(literals)
	reconBlock := buildRecon(recon, counts)

	summary := summaryBlock{Meta: meta, Counts: counts, Reconciliation: reconBlock}
	jsonPath := filepath.Join(*outDir, "composite_literals.json")
	tsvPath := filepath.Join(*outDir, "by_type.tsv")
	summaryPath := filepath.Join(*outDir, "summary.json")

	prov := provenanceBlock{
		TaskID:            meta.TaskID,
		SourceBaseCommit:  meta.SourceBaseCommit,
		MailboxBaseCommit: meta.MailboxBaseCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		GoModSHA256:       goModSHA,
		GoSumSHA256:       goSumSHA,
		PackageCount:      len(pkgPaths),
	}
	litArtifact := literalsArtifact{
		Provenance:   prov,
		MetaRef:      "summary.json#meta",
		LiteralCount: len(literals),
		Literals:     literals,
	}
	if err := writeJSON(jsonPath, litArtifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	if err := writeTSV(tsvPath, literals); err != nil {
		return fmt.Errorf("write tsv: %w", err)
	}
	if err := writeJSON(summaryPath, summary); err != nil {
		return fmt.Errorf("write summary: %w", err)
	}

	jsonSum, err := sha256File(jsonPath)
	if err != nil {
		return err
	}
	fmt.Printf("zsb-f07: %d packages, %d composite literals (%d named_xui_struct, %d keyed / %d positional / %d mixed / %d empty) -> %s (sha256 %s)\n",
		len(pkgPaths), counts.TotalLiteralCount, counts.ClassCounts["named_xui_struct"],
		counts.FormCounts["keyed"], counts.FormCounts["positional"], counts.FormCounts["mixed"], counts.FormCounts["empty"],
		jsonPath, jsonSum)
	return nil
}

// ----------------------------- Provenance gate -----------------------------

func provenanceGate(source, expected, mailboxCommit string) error {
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
	// Mailbox-base input-existence proof (same proof class as the source
	// base): the checkout sits at the source base, so HEAD cannot be compared;
	// instead the mailbox commit object itself must resolve as a commit in the
	// repo object database. A full 40-hex SHA is required so the recorded
	// provenance is exact (never an abbreviated name).
	if !commitSHARe.MatchString(mailboxCommit) {
		return fmt.Errorf("mailbox commit must be a full 40-char lowercase hex SHA-1 (got %q)", mailboxCommit)
	}
	if _, err := gitText(source, "cat-file", "-e", mailboxCommit+"^{commit}"); err != nil {
		return fmt.Errorf("mailbox commit %s does not exist in the repo object database (cat-file -e): %w", mailboxCommit, err)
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

// callableRef is the enclosing callable identity, following the ZSB-E02 node
// convention (package_path + receiver + name + kind + declaration position).
type callableRef struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"` // base receiver type name for methods, "" otherwise
	Name        string `json:"name"`     // "" for func_lit / package_init
	Kind        string `json:"kind"`     // func|method|func_lit|package_init
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
}

// namedTypeRef is the canonical named-type identity block, matching the
// ZSB-E02 type / ZSB-E04 struct convention (receiver is always "" for a type).
type namedTypeRef struct {
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"` // always "" (types have no receiver)
	Name        string `json:"name"`
	Kind        string `json:"kind"` // alias|struct|map|slice|array
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
}

// externalTypeRef identifies a named type declared outside the XUI module.
// No file/line is recorded (the declaration is not a repo file; never guessed).
type externalTypeRef struct {
	PackagePath string `json:"package_path"`
	Name        string `json:"name"`
	Kind        string `json:"kind"` // alias|struct|map|slice|array
}

// literalRec is one composite literal occurrence.
type literalRec struct {
	PackagePath        string           `json:"package_path"`
	File               string           `json:"file"`
	Line               int              `json:"line"`
	Column             int              `json:"column"`
	Callable           callableRef      `json:"callable"`
	Class              string           `json:"class"`      // type_class + "_" + type_kind
	TypeClass          string           `json:"type_class"` // named_xui|named_external|anonymous
	TypeKind           string           `json:"type_kind"`  // struct|map|slice|array
	StaticType         string           `json:"static_type"`
	TypeElided         bool             `json:"type_elided"` // literal written without an explicit type
	NamedType          *namedTypeRef    `json:"named_type,omitempty"`
	ExternalType       *externalTypeRef `json:"external_type,omitempty"`
	ElementCount       int              `json:"element_count"`
	KeyedElements      int              `json:"keyed_elements"`
	PositionalElements int              `json:"positional_elements"`
	Form               string           `json:"form"`                    // keyed|positional|mixed|empty
	StructFields       []string         `json:"struct_fields,omitempty"` // struct-kind, keyed form, source order
}

func buildIndex(pkgs []*packages.Package, modulePath, absSource string, prodSet map[string]bool) ([]literalRec, []string, error) {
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

	var out []literalRec
	var unresolved []string

	for _, p := range pkgs {
		fset := p.Fset
		info := p.TypesInfo
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}

			// Walk with ancestor tracking so each CompositeLit knows its full
			// ancestor chain (used to derive the enclosing callable).
			w := &ancestorWalker{}
			ast.Walk(w, file)

			for i, cl := range w.lits {
				pos := fset.Position(cl.Pos())
				where := fmt.Sprintf("%s:%d:%d", relOr(absSource, pos.Filename), pos.Line, pos.Column)

				callable, err := callableFor(p.PkgPath, fset, absSource, w.chains[i])
				if err != nil {
					return nil, nil, fmt.Errorf("%s: %w (stop, no artifact)", where, err)
				}

				tv, ok := info.Types[cl]
				if !ok || tv.Type == nil {
					return nil, nil, fmt.Errorf("composite literal at %s has no go/types record (stop, no artifact)", where)
				}
				rec, err := classify(cl, tv.Type, pos, p.PkgPath, absSource, fset, modulePath, prodSet, &unresolved)
				if err != nil {
					return nil, nil, fmt.Errorf("%s: %w", where, err)
				}
				rec.Callable = callable
				out = append(out, rec)
			}
		}
	}

	// Sort literals by package_path, file, line, column.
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
	return out, unresolved, nil
}

// ancestorWalker walks an AST maintaining an ancestor stack and collects every
// *ast.CompositeLit node together with a snapshot of its ancestor chain.
type ancestorWalker struct {
	stack  []ast.Node
	lits   []*ast.CompositeLit
	chains [][]ast.Node
}

func (w *ancestorWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	if cl, ok := node.(*ast.CompositeLit); ok {
		snap := make([]ast.Node, len(w.stack))
		copy(snap, w.stack)
		w.lits = append(w.lits, cl)
		w.chains = append(w.chains, snap)
	}
	w.stack = append(w.stack, node)
	return w
}

// callableFor derives the enclosing callable from the innermost FuncDecl /
// FuncLit in the ancestor chain; when there is none, the nearest package-level
// ValueSpec (kind package_init).
func callableFor(pkgPath string, fset *token.FileSet, absSource string, chain []ast.Node) (callableRef, error) {
	for i := len(chain) - 1; i >= 0; i-- {
		switch n := chain[i].(type) {
		case *ast.FuncDecl:
			kind, recv := "func", ""
			if n.Recv != nil && len(n.Recv.List) > 0 {
				kind = "method"
				recv = receiverBaseName(n.Recv.List[0].Type)
			}
			pos := fset.Position(n.Name.Pos())
			return callableRef{
				PackagePath: pkgPath,
				Receiver:    recv,
				Name:        n.Name.Name,
				Kind:        kind,
				File:        relOr(absSource, pos.Filename),
				Line:        pos.Line,
				Column:      pos.Column,
			}, nil
		case *ast.FuncLit:
			pos := fset.Position(n.Pos())
			return callableRef{
				PackagePath: pkgPath,
				Kind:        "func_lit",
				File:        relOr(absSource, pos.Filename),
				Line:        pos.Line,
				Column:      pos.Column,
			}, nil
		}
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if vs, ok := chain[i].(*ast.ValueSpec); ok {
			pos := fset.Position(vs.Pos())
			return callableRef{
				PackagePath: pkgPath,
				Kind:        "package_init",
				File:        relOr(absSource, pos.Filename),
				Line:        pos.Line,
				Column:      pos.Column,
			}, nil
		}
	}
	return callableRef{}, fmt.Errorf("composite literal with no enclosing callable and no package-level value spec")
}

// classify resolves a composite literal's static type via go/types and builds
// the record. Never guesses: any failure is returned as an error (hard stop).
func classify(cl *ast.CompositeLit, t types.Type, pos token.Position, pkgPath, absSource string,
	fset *token.FileSet, modulePath string, prodSet map[string]bool, unresolved *[]string) (literalRec, error) {

	var typeKind string
	switch t.Underlying().(type) {
	case *types.Struct:
		typeKind = "struct"
	case *types.Map:
		typeKind = "map"
	case *types.Slice:
		typeKind = "slice"
	case *types.Array:
		typeKind = "array"
	default:
		return literalRec{}, fmt.Errorf("composite literal has non-composite underlying type %s (stop, no artifact)", t.String())
	}

	// Named-ness by go/types identity.
	kind := typeKind
	if _, isAlias := t.(*types.Alias); isAlias {
		kind = "alias"
	}
	var namedObj *types.TypeName
	switch n := t.(type) {
	case *types.Named:
		namedObj = n.Obj()
	case *types.Alias:
		namedObj = n.Obj()
	}

	rec := literalRec{
		PackagePath: pkgPath,
		File:        relOr(absSource, pos.Filename),
		Line:        pos.Line,
		Column:      pos.Column,
		TypeClass:   "anonymous",
		TypeKind:    typeKind,
		StaticType:  types.TypeString(t, pkgNameQualifier),
		TypeElided:  cl.Type == nil,
	}

	if namedObj != nil {
		p := namedObj.Pkg()
		if p == nil {
			return literalRec{}, fmt.Errorf("named composite-literal type %s has no declaring package (stop, no artifact)", namedObj.Name())
		}
		if isXUI(p.Path(), modulePath) {
			rec.TypeClass = "named_xui"
			dpos := fset.Position(namedObj.Pos())
			dfile := relOr(absSource, dpos.Filename)
			if !prodSet[dfile] {
				*unresolved = append(*unresolved,
					fmt.Sprintf("%s.%s declared at %s:%d:%d (not a production file)", p.Path(), namedObj.Name(), dfile, dpos.Line, dpos.Column))
				// Still classify by module ownership; the caller stops on any
				// unresolved entry before writing artifacts.
			}
			rec.NamedType = &namedTypeRef{
				PackagePath: p.Path(),
				Name:        namedObj.Name(),
				Kind:        kind,
				File:        dfile,
				Line:        dpos.Line,
				Column:      dpos.Column,
			}
		} else {
			rec.TypeClass = "named_external"
			rec.ExternalType = &externalTypeRef{
				PackagePath: p.Path(),
				Name:        namedObj.Name(),
				Kind:        kind,
			}
		}
	}
	rec.Class = rec.TypeClass + "_" + rec.TypeKind

	// Element form (mechanical; nothing inferred).
	keyed, positional := 0, 0
	var fields []string
	for _, e := range cl.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			keyed++
			if typeKind == "struct" {
				if id, ok := kv.Key.(*ast.Ident); ok {
					fields = append(fields, id.Name)
				} else {
					// Valid Go requires struct keys to be field-name
					// identifiers; record defensively without interpretation.
					fields = append(fields, renderExpr(kv.Key))
				}
			}
		} else {
			positional++
		}
	}
	rec.ElementCount = len(cl.Elts)
	rec.KeyedElements = keyed
	rec.PositionalElements = positional
	switch {
	case len(cl.Elts) == 0:
		rec.Form = "empty"
	case keyed == len(cl.Elts):
		rec.Form = "keyed"
	case positional == len(cl.Elts):
		rec.Form = "positional"
	default:
		rec.Form = "mixed"
	}
	if typeKind == "struct" && rec.Form == "keyed" {
		rec.StructFields = fields
	}
	return rec, nil
}

// pkgNameQualifier renders named types package-NAME qualified (time.Time,
// install.InitNodeConfig), matching ZSB-E02's type_text convention.
func pkgNameQualifier(p *types.Package) string {
	if p == nil {
		return ""
	}
	return p.Name()
}

// receiverBaseName extracts the base receiver type name, stripping pointer and
// type-argument syntax (e.g. *T -> T, T[A] -> T, T[A,B] -> T) — ZSB-E02
// convention.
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

// renderExpr renders an expression back to source text using a fixed printer
// config (defensive only: valid Go requires struct-literal keys to be
// field-name identifiers).
func renderExpr(e ast.Expr) string {
	if e == nil {
		return ""
	}
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces, Tabwidth: 4}
	if err := cfg.Fprint(&buf, token.NewFileSet(), e); err != nil {
		return ""
	}
	return buf.String()
}

// ----------------------------- Independent reconciliation -----------------------------

// fileCounters are the per-file counts both passes must agree on.
type fileCounters struct {
	Literals   int
	Elements   int
	KeyedElems int
}

// reconcile performs an INDEPENDENT recount using a fresh go/parser.ParseFile
// pass (separate fset, lighter parse) over the same production file set:
// composite literals, total elements and keyed elements per file (every
// *ast.KeyValueExpr in valid Go is a composite-literal element). The per-file
// maps and totals must match the enumeration exactly; otherwise the generator
// stops and writes no artifact.
func reconcile(absSource string, prodFiles []string, literals []literalRec) (map[string]fileCounters, error) {
	fset := token.NewFileSet()
	got := map[string]fileCounters{}
	for _, rel := range prodFiles {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(rel)))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", rel, err)
		}
		f, err := parser.ParseFile(fset, rel, content, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w (stop, no artifact)", rel, err)
		}
		c := fileCounters{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				c.Literals++
				c.Elements += len(n.Elts)
			case *ast.KeyValueExpr:
				c.KeyedElems++
			}
			return true
		})
		got[rel] = c
	}

	want := map[string]fileCounters{}
	for _, r := range literals {
		c := want[r.File]
		c.Literals++
		c.Elements += r.ElementCount
		c.KeyedElems += r.KeyedElements
		want[r.File] = c
	}

	// Every enumerated file must match the independent recount exactly...
	files := make([]string, 0, len(want))
	for f := range want {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		g, ok := got[f]
		if !ok {
			return nil, fmt.Errorf("enumerated file %s missing from independent pass (stop, no artifact)", f)
		}
		if g != want[f] {
			return nil, fmt.Errorf("counts differ for %s: independent %+v != enumeration %+v (stop, no artifact)", f, g, want[f])
		}
	}
	// ...and every production file with no enumerated literals must count zero.
	for f, g := range got {
		if _, ok := want[f]; ok {
			continue
		}
		if g != (fileCounters{}) {
			return nil, fmt.Errorf("independent pass found literals in %s (%+v) that the enumeration missed (stop, no artifact)", f, g)
		}
	}
	return got, nil
}

// ----------------------------- Counts + reconciliation block -----------------------------

type countsBlock struct {
	TotalLiteralCount               int            `json:"total_literal_count"`
	ClassCounts                     map[string]int `json:"class_counts"`
	TypeClassCounts                 map[string]int `json:"type_class_counts"`
	TypeKindCounts                  map[string]int `json:"type_kind_counts"`
	FormCounts                      map[string]int `json:"form_counts"`
	ElementTotalCount               int            `json:"element_total_count"`
	KeyedElementCount               int            `json:"keyed_element_count"`
	PositionalElementCount          int            `json:"positional_element_count"`
	NamedXuiLiteralCount            int            `json:"named_xui_literal_count"`
	NamedXuiStructLiteralCount      int            `json:"named_xui_struct_literal_count"`
	DistinctNamedXuiTypeCount       int            `json:"distinct_named_xui_type_count"`
	DistinctNamedXuiStructTypeCount int            `json:"distinct_named_xui_struct_type_count"`
	NamedExternalLiteralCount       int            `json:"named_external_literal_count"`
	AnonymousLiteralCount           int            `json:"anonymous_literal_count"`
	TypeElidedCount                 int            `json:"type_elided_count"`
	CallableKindCounts              map[string]int `json:"callable_kind_counts"`
	LiteralFileCount                int            `json:"literal_file_count"`
}

type reconciliationBlock struct {
	IndependentTotalLiteralCount           int      `json:"independent_total_literal_count"`
	IndependentElementCount                int      `json:"independent_element_count"`
	IndependentKeyedElementCount           int      `json:"independent_keyed_element_count"`
	PerFileCountsMatch                     bool     `json:"per_file_counts_match"`
	IndependentEqualsEnumeration           bool     `json:"independent_equals_enumeration"`
	ClassSumEqualsTotal                    bool     `json:"class_sum_equals_total"`
	FormSumEqualsTotal                     bool     `json:"form_sum_equals_total"`
	CallableKindSumEqualsTotal             bool     `json:"callable_kind_sum_equals_total"`
	ElementsKeyedPlusPositionalEqualsTotal bool     `json:"elements_keyed_plus_positional_equals_total"`
	AllNamedXuiTypesResolved               bool     `json:"all_named_xui_types_resolved"`
	UnresolvedNamedTypes                   []string `json:"unresolved_named_types"`
}

func buildCounts(literals []literalRec) countsBlock {
	c := countsBlock{
		ClassCounts:        map[string]int{},
		TypeClassCounts:    map[string]int{},
		TypeKindCounts:     map[string]int{},
		FormCounts:         map[string]int{},
		CallableKindCounts: map[string]int{},
	}
	namedXui := map[string]bool{}
	namedXuiStruct := map[string]bool{}
	files := map[string]bool{}
	for _, r := range literals {
		c.TotalLiteralCount++
		c.ClassCounts[r.Class]++
		c.TypeClassCounts[r.TypeClass]++
		c.TypeKindCounts[r.TypeKind]++
		c.FormCounts[r.Form]++
		c.ElementTotalCount += r.ElementCount
		c.KeyedElementCount += r.KeyedElements
		c.PositionalElementCount += r.PositionalElements
		c.CallableKindCounts[r.Callable.Kind]++
		files[r.File] = true
		if r.TypeElided {
			c.TypeElidedCount++
		}
		switch r.TypeClass {
		case "named_xui":
			c.NamedXuiLiteralCount++
			key := fmt.Sprintf("%s.%s(%s)", r.NamedType.PackagePath, r.NamedType.Name, r.NamedType.Kind)
			namedXui[key] = true
			if r.Class == "named_xui_struct" {
				c.NamedXuiStructLiteralCount++
				namedXuiStruct[key] = true
			}
		case "named_external":
			c.NamedExternalLiteralCount++
		case "anonymous":
			c.AnonymousLiteralCount++
		}
	}
	c.DistinctNamedXuiTypeCount = len(namedXui)
	c.DistinctNamedXuiStructTypeCount = len(namedXuiStruct)
	c.LiteralFileCount = len(files)
	return c
}

func buildRecon(independent map[string]fileCounters, counts countsBlock) reconciliationBlock {
	total, elems, keyed := 0, 0, 0
	files := make([]string, 0, len(independent))
	for f := range independent {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		total += independent[f].Literals
		elems += independent[f].Elements
		keyed += independent[f].KeyedElems
	}
	classSum := 0
	for _, v := range counts.ClassCounts {
		classSum += v
	}
	formSum := 0
	for _, v := range counts.FormCounts {
		formSum += v
	}
	callableSum := 0
	for _, v := range counts.CallableKindCounts {
		callableSum += v
	}
	return reconciliationBlock{
		IndependentTotalLiteralCount:           total,
		IndependentElementCount:                elems,
		IndependentKeyedElementCount:           keyed,
		PerFileCountsMatch:                     true, // set by reconcile having returned equal maps
		IndependentEqualsEnumeration:           total == counts.TotalLiteralCount,
		ClassSumEqualsTotal:                    classSum == counts.TotalLiteralCount,
		FormSumEqualsTotal:                     formSum == counts.TotalLiteralCount,
		CallableKindSumEqualsTotal:             callableSum == counts.TotalLiteralCount,
		ElementsKeyedPlusPositionalEqualsTotal: counts.KeyedElementCount+counts.PositionalElementCount == counts.ElementTotalCount,
		AllNamedXuiTypesResolved:               true, // any unresolved entry stopped the run before this
		UnresolvedNamedTypes:                   []string{},
	}
}

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID            string     `json:"task_id"`
	SourceBaseCommit  string     `json:"source_base_commit"`
	MailboxBaseCommit string     `json:"mailbox_base_commit"`
	ModulePath        string     `json:"module_path"`
	GoDirective       string     `json:"go_directive"`
	Generator         string     `json:"generator"`
	ProdGoFileCount   int        `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string     `json:"prod_go_files_sha256"`
	GoModSHA256       string     `json:"go_mod_sha256"`
	GoSumSHA256       string     `json:"go_sum_sha256"`
	PackageCount      int        `json:"package_count"`
	Packages          []string   `json:"packages"`
	LiteralModel      string     `json:"literal_model"`
	LiteralKey        string     `json:"literal_key"`
	CallableModel     string     `json:"callable_model"`
	TypeModel         string     `json:"type_model"`
	FormModel         string     `json:"form_model"`
	ResolutionModel   string     `json:"resolution_model"`
	Exclusions        exclusions `json:"exclusions"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type provenanceBlock struct {
	TaskID            string `json:"task_id"`
	SourceBaseCommit  string `json:"source_base_commit"`
	MailboxBaseCommit string `json:"mailbox_base_commit"`
	ModulePath        string `json:"module_path"`
	GoDirective       string `json:"go_directive"`
	Generator         string `json:"generator"`
	ProdGoFileCount   int    `json:"prod_go_file_count"`
	ProdGoFilesSHA256 string `json:"prod_go_files_sha256"`
	GoModSHA256       string `json:"go_mod_sha256"`
	GoSumSHA256       string `json:"go_sum_sha256"`
	PackageCount      int    `json:"package_count"`
}

type literalsArtifact struct {
	Provenance   provenanceBlock `json:"provenance"`
	MetaRef      string          `json:"meta_ref"`
	LiteralCount int             `json:"literal_count"`
	Literals     []literalRec    `json:"literals"`
}

type summaryBlock struct {
	Meta           metaBlock           `json:"meta"`
	Counts         countsBlock         `json:"counts"`
	Reconciliation reconciliationBlock `json:"reconciliation"`
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// byTypeRow is one aggregated row of by_type.tsv.
type byTypeRow struct {
	Class              string
	TypeClass          string
	TypeKind           string
	StaticType         string
	NamedPkg           string
	NamedName          string
	NamedKind          string
	NamedDecl          string
	ExternalPkg        string
	ExternalName       string
	LiteralCount       int
	KeyedLiterals      int
	PositionalLiterals int
	MixedLiterals      int
	EmptyLiterals      int
	KeyedElements      int
	PositionalElements int
	DistinctCallables  int
}

func writeTSV(path string, literals []literalRec) error {
	type key struct{ class, static, namedPkg, namedName, extPkg, extName string }
	rows := map[key]*byTypeRow{}
	callables := map[key]map[string]bool{}
	for _, r := range literals {
		k := key{r.Class, r.StaticType, "", "", "", ""}
		if r.NamedType != nil {
			k.namedPkg, k.namedName = r.NamedType.PackagePath, r.NamedType.Name
		}
		if r.ExternalType != nil {
			k.extPkg, k.extName = r.ExternalType.PackagePath, r.ExternalType.Name
		}
		row, ok := rows[k]
		if !ok {
			row = &byTypeRow{
				Class: r.Class, TypeClass: r.TypeClass, TypeKind: r.TypeKind, StaticType: r.StaticType,
			}
			if r.NamedType != nil {
				row.NamedPkg = r.NamedType.PackagePath
				row.NamedName = r.NamedType.Name
				row.NamedKind = r.NamedType.Kind
				row.NamedDecl = fmt.Sprintf("%s:%d:%d", r.NamedType.File, r.NamedType.Line, r.NamedType.Column)
			}
			if r.ExternalType != nil {
				row.ExternalPkg = r.ExternalType.PackagePath
				row.ExternalName = r.ExternalType.Name
			}
			rows[k] = row
			callables[k] = map[string]bool{}
		}
		row.LiteralCount++
		switch r.Form {
		case "keyed":
			row.KeyedLiterals++
		case "positional":
			row.PositionalLiterals++
		case "mixed":
			row.MixedLiterals++
		case "empty":
			row.EmptyLiterals++
		}
		row.KeyedElements += r.KeyedElements
		row.PositionalElements += r.PositionalElements
		callables[k][fmt.Sprintf("%s|%s|%s|%s:%d:%d", r.Callable.PackagePath, r.Callable.Receiver, r.Callable.Name,
			r.Callable.File, r.Callable.Line, r.Callable.Column)] = true
	}

	ordered := make([]*byTypeRow, 0, len(rows))
	for k, row := range rows {
		row.DistinctCallables = len(callables[k])
		ordered = append(ordered, row)
	}
	sort.Slice(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		if a.Class != b.Class {
			return a.Class < b.Class
		}
		if a.StaticType != b.StaticType {
			return a.StaticType < b.StaticType
		}
		if a.NamedPkg != b.NamedPkg {
			return a.NamedPkg < b.NamedPkg
		}
		if a.NamedName != b.NamedName {
			return a.NamedName < b.NamedName
		}
		if a.ExternalPkg != b.ExternalPkg {
			return a.ExternalPkg < b.ExternalPkg
		}
		if a.ExternalName != b.ExternalName {
			return a.ExternalName < b.ExternalName
		}
		if a.NamedDecl != b.NamedDecl {
			return a.NamedDecl < b.NamedDecl
		}
		return a.DistinctCallables < b.DistinctCallables
	})

	var buf bytes.Buffer
	// The last column is always populated (int) so no row ends with trailing
	// whitespace (`git diff --check` clean).
	buf.WriteString("class\ttype_class\ttype_kind\tstatic_type\tnamed_type_package_path\tnamed_type_name\t" +
		"named_type_kind\tnamed_type_decl\texternal_type_package_path\texternal_type_name\t" +
		"literal_count\tkeyed_literals\tpositional_literals\tmixed_literals\tempty_literals\t" +
		"keyed_elements\tpositional_elements\tdistinct_callables\n")
	for _, r := range ordered {
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",
			r.Class, r.TypeClass, r.TypeKind, r.StaticType, r.NamedPkg, r.NamedName, r.NamedKind, r.NamedDecl,
			r.ExternalPkg, r.ExternalName, r.LiteralCount, r.KeyedLiterals, r.PositionalLiterals, r.MixedLiterals,
			r.EmptyLiterals, r.KeyedElements, r.PositionalElements, r.DistinctCallables)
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
