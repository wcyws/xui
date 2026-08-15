// Command ZSB-F06 builds the complete CATALOG OF Go CALLABLE SIGNATURES for
// XUI-owned PRODUCTION Go code, using golang.org/x/tools/go/packages +
// go/types (object identity via Info.Defs, never text/name matching).
//
// It emits EVERY production function/method declaration — exported AND
// unexported — with its canonical key, package, repo-relative path/line,
// exported flag, receiver value/pointer form, type parameters, ordered
// parameters/results (including unnamed fields), variadic flag, and a full
// stable signature string.
//
// Canonical key (single string, joins exactly with the mailbox declaration
// model of ZSB-E01/ZSB-C01, which key declarations by package_path +
// receiver(base name, pointer/type-argument syntax stripped) + name + kind):
//
//	func (no receiver):    <package_path>.<Name>
//	method, value recv:    <package_path>.(<RecvBase>).<Name>
//	method, pointer recv:  <package_path>.(*<RecvBase>).<Name>
//
// i.e. package.Symbol / (T).Method / (*T).Method, with type-argument syntax
// stripped from <RecvBase> exactly like the E01/C01 receiver field.
//
// Signature string: rendered from the go/types *types.Signature of the
// declaration, with every named type qualified by its FULL PACKAGE PATH
// (unambiguous, stable). Variadic parameters are rendered as "...T".
//
// Interface methods are part of their interface type declaration and are NOT
// indexed as callable declarations (same convention as ZSB-E01/ZSB-C01).
//
// Provenance: the generator takes -source <checkout>, -source-commit <sha> and
// -mailbox-commit <sha> (ALL mandatory) and BEFORE any analysis verifies that
// the checkout is a git work tree whose HEAD exactly equals the declared
// source commit, that its working tree is clean, and that the declared
// MAILBOX BASE commit exists as a commit object in the same repository's
// object database (same input-existence proof class as the source base). On
// any mismatch — including a missing/unknown mailbox commit — it exits 1 and
// writes NO artifact. Both the source-base and the mailbox-base commits are
// recorded in the provenance block of every JSON artifact.
//
// A second, INDEPENDENT pass (-mode astcount) reconciles the emitted rows
// against a pure go/parser AST func-declaration count (no go/types, no shared
// enumeration code) — per file and in total. It re-checks the artifact
// provenance (source AND mailbox base) against the declared commits.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -out <dir>
//	go run . -mode astcount -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -artifacts <dir>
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

const generatorPath = "zcode_docs/tools/ZSB-F06"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-f06:", err)
		os.Exit(1)
	}
}

func run() error {
	mode := flag.String("mode", "catalog", "catalog (default) emits artifacts; astcount runs the independent go/parser reconciliation pass")
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	mailboxCommit := flag.String("mailbox-commit", "", "frozen mailbox-base commit SHA (PR target); must exist as a commit object in the repository (required, mandatory)")
	out := flag.String("out", "", "output artifact DIRECTORY (required for -mode catalog)")
	artifacts := flag.String("artifacts", "", "artifact DIRECTORY to reconcile against (required for -mode astcount)")
	flag.Parse()

	if strings.TrimSpace(*source) == "" {
		return fmt.Errorf("-source is required")
	}
	if strings.TrimSpace(*sourceCommit) == "" {
		return fmt.Errorf("-source-commit is required (mandatory)")
	}
	if strings.TrimSpace(*mailboxCommit) == "" {
		return fmt.Errorf("-mailbox-commit is required (mandatory)")
	}

	// --- Provenance gate: run BEFORE any analysis and write NO artifact on failure.
	if err := provenanceGate(*source, *sourceCommit, *mailboxCommit); err != nil {
		return fmt.Errorf("provenance gate: %w", err)
	}

	absSource, err := filepath.Abs(*source)
	if err != nil {
		return fmt.Errorf("resolve source path: %w", err)
	}

	switch *mode {
	case "catalog":
		if strings.TrimSpace(*out) == "" {
			return fmt.Errorf("-out is required for -mode catalog")
		}
		absOut, err := filepath.Abs(*out)
		if err != nil {
			return fmt.Errorf("resolve out path: %w", err)
		}
		return runCatalog(absSource, *sourceCommit, *mailboxCommit, absOut)
	case "astcount":
		if strings.TrimSpace(*artifacts) == "" {
			return fmt.Errorf("-artifacts is required for -mode astcount")
		}
		absArt, err := filepath.Abs(*artifacts)
		if err != nil {
			return fmt.Errorf("resolve artifacts path: %w", err)
		}
		return runASTCount(absSource, *sourceCommit, *mailboxCommit, absArt)
	default:
		return fmt.Errorf("unknown -mode %q (want catalog|astcount)", *mode)
	}
}

// runASTCount is the SECOND, INDEPENDENT reconciliation pass: it counts
// FuncDecls with the plain go/parser (no go/types, no shared enumeration
// code with the catalog pass) and compares per-file and total counts against
// the rows emitted in callables.json. Blank-named funcs (func _), which the
// catalog excludes by documented rule, are counted separately and excluded on
// both sides. Any mismatch exits 1.
func runASTCount(absSource, sourceCommit, mailboxCommit, absArt string) error {
	prodFiles, _, err := productionFiles(absSource, sourceCommit, absSource)
	if err != nil {
		return err
	}

	fset := token.NewFileSet()
	astPerFile := map[string]int{}
	blankPerFile := map[string]int{}
	astTotal := 0
	blankTotal := 0
	for _, p := range prodFiles {
		f, err := parser.ParseFile(fset, filepath.Join(absSource, filepath.FromSlash(p)), nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("astcount: parse %s: %w", p, err)
		}
		n, b := 0, 0
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fd.Name.Name == "_" {
				b++
				continue
			}
			n++
		}
		astPerFile[p] = n
		astTotal += n
		blankPerFile[p] = b
		blankTotal += b
	}

	// Read emitted rows.
	data, err := os.ReadFile(filepath.Join(absArt, "callables.json"))
	if err != nil {
		return fmt.Errorf("astcount: read callables.json: %w", err)
	}
	var payload callablesPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("astcount: parse callables.json: %w", err)
	}
	if payload.Provenance.SourceBaseCommit != sourceCommit {
		return fmt.Errorf("astcount: artifact provenance source_base_commit %s != %s (artifact from a different source base)", payload.Provenance.SourceBaseCommit, sourceCommit)
	}
	if payload.Provenance.MailboxBaseCommit != mailboxCommit {
		return fmt.Errorf("astcount: artifact provenance mailbox_base_commit %s != %s (artifact from a different mailbox base)", payload.Provenance.MailboxBaseCommit, mailboxCommit)
	}
	rowsPerFile := map[string]int{}
	for _, c := range payload.Callables {
		rowsPerFile[c.File]++
	}

	var mismatch []string
	if astTotal != len(payload.Callables) {
		mismatch = append(mismatch, fmt.Sprintf("total: AST FuncDecl count %d != callables.json rows %d", astTotal, len(payload.Callables)))
	}
	files := map[string]bool{}
	for p := range astPerFile {
		files[p] = true
	}
	for p := range rowsPerFile {
		files[p] = true
	}
	var fileList []string
	for p := range files {
		fileList = append(fileList, p)
	}
	sort.Strings(fileList)
	for _, p := range fileList {
		if astPerFile[p] != rowsPerFile[p] {
			mismatch = append(mismatch, fmt.Sprintf("%s: AST %d != rows %d", p, astPerFile[p], rowsPerFile[p]))
		}
	}
	if len(mismatch) > 0 {
		return fmt.Errorf("astcount: RECONCILIATION FAILED (stop):\n%s", strings.Join(mismatch, "\n"))
	}
	fmt.Printf("zsb-f06: astcount reconciled: %d AST FuncDecls (in %d files) == %d callables.json rows; blank 'func _' excluded: %d\n",
		astTotal, len(astPerFile), len(payload.Callables), blankTotal)
	return nil
}

func runCatalog(absSource, sourceCommit, mailboxCommit, absOut string) error {
	// --- Module metadata.
	modContent, err := os.ReadFile(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("read go.mod: %w", err)
	}
	modulePath, goDirective := parseGoMod(string(modContent))

	// --- Production file set + input hashes (authoritative tracked list from git
	// at the verified commit; content read from the clean checkout which the gate
	// guarantees equals the commit blobs).
	prodFiles, generatedCount, err := productionFiles(absSource, sourceCommit, absSource)
	if err != nil {
		return err
	}
	prodFileCount := len(prodFiles)
	prodFilesSHA, inputs, err := hashInputs(absSource, prodFiles)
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

	// --- Build the catalog.
	cat, err := buildCatalog(xui, absSource, modulePath)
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
		TaskID:            "ZSB-F06",
		SourceBaseCommit:  sourceCommit,
		MailboxBaseCommit: mailboxCommit,
		ModulePath:        modulePath,
		GoDirective:       goDirective,
		Generator:         generatorPath,
		ProdGoFileCount:   prodFileCount,
		ProdGoFilesSHA256: prodFilesSHA,
		PackageCount:      len(pkgPaths),
		Packages:          pkgPaths,
		Inputs:            inputs,
		DeclarationModel: "production function/method declarations (top-level FuncDecl): package-level funcs " +
			"and concrete methods declared with a receiver, exported AND unexported (complete production catalog). " +
			"Interface methods are part of their interface type declaration and are NOT indexed as callable " +
			"declarations (same convention as ZSB-E01/ZSB-C01). Blank declarations 'func _' are not callables and " +
			"are excluded by documented rule (counted in counts.blank_func_decls_excluded).",
		CanonicalKey: "single string: <package_path>.<Name> for funcs; <package_path>.(<RecvBase>).<Name> for " +
			"value-receiver methods; <package_path>.(*<RecvBase>).<Name> for pointer-receiver methods (i.e. " +
			"package.Symbol / (T).Method / (*T).Method). <RecvBase> is the base receiver type name with pointer " +
			"and type-argument syntax stripped, matching the receiver field of the ZSB-E01/ZSB-C01 declaration " +
			"key (package_path + receiver + name + kind); the flattened fields receiver/kind/name reproduce that " +
			"composite key exactly, so joins stay exact. Duplicate canonical keys are a hard stop.",
		SignatureModel: "the signature string is rendered from the go/types *types.Signature of the declaration " +
			"(Info.Defs[FuncDecl.Name]): 'func' [receiver '(name *pkg.Type)' | '(pkg.Type)'] Name[TypeParams](params) results. " +
			"Every named type is qualified by its FULL PACKAGE PATH (types.TypeString with a full-path qualifier); " +
			"the receiver name is omitted when absent/blank; the variadic last parameter is rendered '...T'; " +
			"single unnamed results are rendered unparenthesized, everything else parenthesized; unnamed " +
			"parameters/results render as the bare type. Structured params[]/results[] fields carry the same " +
			"facts (name empty string = unnamed) without parsing the string.",
		ReceiverModel: "receiver form is none|value|pointer from the declared receiver syntax " +
			"(*ast.StarExpr on the receiver type = pointer); receiver_type is the full go/types receiver type " +
			"string; receiver_type_params lists the receiver type-parameter names (empty for non-generic " +
			"receivers). Every receiver resolves via go/types: a declaration whose receiver or object does not " +
			"resolve is a hard stop (unresolved_receivers must be empty in the final output).",
		Exclusions: exclusions{
			TestFiles: "*_test.go",
			Vendor:    "vendor/",
			Sidecar:   "zcode_docs/",
			Generated: "files whose header comment block contains a line matching " +
				fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount),
			BlankDecls: "top-level 'func _' declarations (not callables; counted in counts.blank_func_decls_excluded)",
		},
		StopConditions: "any production package type-check failure; any receiver/type not resolving via go/types " +
			"(unresolved_receivers non-empty); any duplicate canonical key; any production file not analyzed. " +
			"On any stop condition the generator exits 1 and writes NO artifact.",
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

	// callables.json
	cj := callablesPayload{Provenance: prov, MetaRef: "summary.json#meta", CallableCount: len(cat.callables), Callables: cat.callables}
	if err := writeJSON(filepath.Join(absOut, "callables.json"), cj); err != nil {
		return fmt.Errorf("write callables.json: %w", err)
	}
	// callables.tsv
	if err := writeTSV(filepath.Join(absOut, "callables.tsv"), cat.callables); err != nil {
		return fmt.Errorf("write callables.tsv: %w", err)
	}
	// summary.json (canonical full meta + reconciled counts)
	summary := summaryPayload{Meta: meta, Counts: cat.counts}
	if err := writeJSON(filepath.Join(absOut, "summary.json"), summary); err != nil {
		return fmt.Errorf("write summary.json: %w", err)
	}

	names := []string{"callables.json", "callables.tsv", "summary.json"}
	fmt.Printf("zsb-f06: %d packages, %d callables (%d funcs, %d methods; %d exported / %d unexported; %d variadic; %d generic) -> %s\n",
		len(pkgPaths), len(cat.callables), cat.counts.FunctionCount, cat.counts.MethodCount,
		cat.counts.ExportedCount, cat.counts.UnexportedCount, cat.counts.VariadicCount, cat.counts.GenericCount, absOut)
	for _, n := range names {
		sum, err := sha256File(filepath.Join(absOut, n))
		if err != nil {
			return err
		}
		fmt.Printf("zsb-f06:   %s  sha256 %s\n", n, sum)
	}
	return nil
}

// ----------------------------- Provenance gate -----------------------------

// provenanceGate verifies, BEFORE any analysis and before writing any output:
// (1) the source path is inside a git work tree; (2) its HEAD exactly equals
// the declared source-base commit; (3) its working tree is clean; (4) the
// declared MAILBOX BASE commit exists as a commit object in the repository's
// object database (input-existence proof, same proof class as the source
// base; it is NOT checked out — the mailbox base is only recorded and proven
// to exist).
func provenanceGate(source, expected, mailbox string) error {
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
	mb := strings.TrimSpace(mailbox)
	resolved, err := gitText(source, "rev-parse", "--verify", mb+"^{commit}")
	if err != nil {
		return fmt.Errorf("mailbox base commit %s does not exist as a commit in this repository (rev-parse --verify failed): %w", mb, err)
	}
	if got := strings.TrimSpace(resolved); got != mb {
		return fmt.Errorf("mailbox base commit mismatch: %q resolves to %s", mb, got)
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

// hashInputs computes the stable input hash over the production Go files and
// returns the per-file input list (production *.go + go.mod + go.sum, sorted
// by repo-relative path) with each file's sha256.
func hashInputs(absSource string, prodFiles []string) (string, []inputFile, error) {
	paths := append([]string{}, prodFiles...)
	for _, extra := range []string{"go.mod", "go.sum"} {
		if _, err := os.Stat(filepath.Join(absSource, extra)); err == nil {
			paths = append(paths, extra)
		}
	}
	sort.Strings(paths)

	var buf bytes.Buffer
	inputs := make([]inputFile, 0, len(paths))
	for _, p := range paths {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return "", nil, fmt.Errorf("read %s: %w", p, err)
		}
		sum := sha256.Sum256(content)
		sha := hex.EncodeToString(sum[:])
		inputs = append(inputs, inputFile{Path: p, SHA256: sha})
		if !strings.HasSuffix(p, ".go") {
			continue // prod_go_files_sha256 covers the production Go files only
		}
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(sha)
		buf.WriteByte('\n')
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

// ----------------------------- Catalog -----------------------------

// field is one parameter or result in declaration order.
type field struct {
	Name string `json:"name"` // "" when unnamed
	Type string `json:"type"` // full-path qualified go/types string
}

// typeParam is one type-parameter declaration in declaration order.
type typeParam struct {
	Name       string `json:"name"`
	Constraint string `json:"constraint"` // full-path qualified go/types string
}

// callable is one production function/method declaration.
type callable struct {
	Key                string      `json:"key"`
	PackagePath        string      `json:"package_path"`
	Receiver           string      `json:"receiver"` // base receiver type name (pointer/type-arg syntax stripped), "" for funcs (E01/C01 convention)
	Name               string      `json:"name"`
	Kind               string      `json:"kind"` // func | method
	File               string      `json:"file"`
	Line               int         `json:"line"`
	Column             int         `json:"column"`
	Exported           bool        `json:"exported"`
	ReceiverForm       string      `json:"receiver_form"` // none | value | pointer
	ReceiverName       string      `json:"receiver_name"`
	ReceiverType       string      `json:"receiver_type"` // "" for funcs
	ReceiverTypeParams []string    `json:"receiver_type_params"`
	TypeParams         []typeParam `json:"type_params"`
	Params             []field     `json:"params"`
	Results            []field     `json:"results"`
	Variadic           bool        `json:"variadic"`
	Signature          string      `json:"signature"`
}

// receiverInfo is the receiver syntactic information straight from the AST,
// used to derive form/base and kept separate from go/types rendering.
type receiverInfo struct {
	form string // value | pointer
	base string // base type name, pointer + type-argument syntax stripped
	name string // receiver variable name ("" when unnamed)
}

type catalog struct {
	callables []callable
	counts    catalogCounts
}

func buildCatalog(pkgs []*packages.Package, absSource, modulePath string) (*catalog, error) {
	q := func(p *types.Package) string { return p.Path() }
	typeString := func(t types.Type) string { return types.TypeString(t, q) }

	var out []callable
	var unresolvedReceivers []string
	keySeen := map[string]string{}
	blankFuncs := 0

	counts := catalogCounts{
		ReceiverFormCounts:  map[string]int{"value": 0, "pointer": 0},
		UnresolvedReceivers: []string{},
		DuplicateKeys:       []string{},
	}

	for _, p := range pkgs {
		info := p.TypesInfo
		fset := p.Fset
		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			relFile := relOr(absSource, fname)
			for _, d := range file.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if fd.Name.Name == "_" {
					blankFuncs++ // not a callable; excluded by documented rule
					continue
				}

				obj, ok := info.Defs[fd.Name].(*types.Func)
				if !ok || obj == nil {
					pos := fset.Position(fd.Pos())
					unresolvedReceivers = append(unresolvedReceivers,
						fmt.Sprintf("%s:%d: %s does not resolve to a *types.Func via Info.Defs", relFile, pos.Line, fd.Name.Name))
					continue
				}
				sig, ok := obj.Type().(*types.Signature)
				if !ok || sig == nil {
					pos := fset.Position(fd.Pos())
					unresolvedReceivers = append(unresolvedReceivers,
						fmt.Sprintf("%s:%d: %s object type is not a *types.Signature", relFile, pos.Line, fd.Name.Name))
					continue
				}

				c := callable{
					PackagePath:        p.PkgPath,
					Name:               fd.Name.Name,
					Exported:           fd.Name.IsExported(),
					Kind:               "func",
					ReceiverForm:       "none",
					ReceiverTypeParams: []string{}, // explicit empty (filled for generic receivers)
					TypeParams:         []typeParam{},
					Params:             []field{},
					Results:            []field{},
				}

				if fd.Recv != nil && len(fd.Recv.List) > 0 {
					// Method: receiver must resolve via go/types.
					if sig.Recv() == nil {
						pos := fset.Position(fd.Pos())
						unresolvedReceivers = append(unresolvedReceivers,
							fmt.Sprintf("%s:%d: method %s has no go/types receiver", relFile, pos.Line, fd.Name.Name))
						continue
					}
					ri := receiverInfoOf(fd.Recv.List[0])
					c.Kind = "method"
					c.Receiver = ri.base
					c.ReceiverForm = ri.form
					c.ReceiverName = ri.name
					c.ReceiverType = typeString(sig.Recv().Type())
					for i := 0; i < sig.RecvTypeParams().Len(); i++ {
						c.ReceiverTypeParams = append(c.ReceiverTypeParams, sig.RecvTypeParams().At(i).Obj().Name())
					}
				}

				pos := fset.Position(fd.Name.Pos())
				c.File = relFile
				c.Line = pos.Line
				c.Column = pos.Column

				// Canonical key.
				c.Key = canonicalKey(p.PkgPath, c.Receiver, c.ReceiverForm, c.Name)

				// Own type parameters (method type params; receiver params are on the receiver).
				for i := 0; i < sig.TypeParams().Len(); i++ {
					tp := sig.TypeParams().At(i)
					c.TypeParams = append(c.TypeParams, typeParam{
						Name:       tp.Obj().Name(),
						Constraint: typeString(tp.Constraint()),
					})
				}

				// Parameters (declaration order; variadic last param rendered "...T").
				params := sig.Params()
				c.Variadic = sig.Variadic()
				for i := 0; i < params.Len(); i++ {
					v := params.At(i)
					ts := typeString(v.Type())
					if c.Variadic && i == params.Len()-1 {
						if sl, ok := v.Type().(*types.Slice); ok {
							ts = "..." + typeString(sl.Elem())
						}
					}
					c.Params = append(c.Params, field{Name: v.Name(), Type: ts})
				}
				// Results (declaration order).
				results := sig.Results()
				for i := 0; i < results.Len(); i++ {
					v := results.At(i)
					c.Results = append(c.Results, field{Name: v.Name(), Type: typeString(v.Type())})
				}

				// Full stable signature string.
				c.Signature = renderSignature(&c, sig, typeString)

				if prev, dup := keySeen[c.Key]; dup {
					counts.DuplicateKeys = append(counts.DuplicateKeys, c.Key+" (also declared at "+prev+")")
				} else {
					keySeen[c.Key] = relFile + ":" + itoa(pos.Line)
				}
				out = append(out, c)
			}
		}
	}

	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Column < b.Column
	})

	sort.Strings(unresolvedReceivers)
	sort.Strings(counts.DuplicateKeys)
	counts.UnresolvedReceivers = unresolvedReceivers
	if counts.UnresolvedReceivers == nil {
		counts.UnresolvedReceivers = []string{} // explicit empty: none unresolved
	}
	counts.BlankFuncDeclsExcluded = blankFuncs

	// STOP conditions: unresolved receivers or duplicate keys.
	if len(unresolvedReceivers) > 0 {
		head := unresolvedReceivers
		if len(head) > 12 {
			head = head[:12]
		}
		return nil, fmt.Errorf("%d unresolved receiver(s)/declaration(s) via go/types (stop, no artifact):\n%s",
			len(unresolvedReceivers), strings.Join(head, "\n"))
	}
	if len(counts.DuplicateKeys) > 0 {
		return nil, fmt.Errorf("%d duplicate canonical key(s) (stop, no artifact):\n%s",
			len(counts.DuplicateKeys), strings.Join(counts.DuplicateKeys, "\n"))
	}

	// Reconciled counts.
	counts.CallableCount = len(out)
	for _, c := range out {
		if c.Kind == "func" {
			counts.FunctionCount++
		} else {
			counts.MethodCount++
			counts.ReceiverFormCounts[c.ReceiverForm]++
		}
		if c.Exported {
			counts.ExportedCount++
		} else {
			counts.UnexportedCount++
		}
		if c.Variadic {
			counts.VariadicCount++
		}
		if len(c.TypeParams) > 0 || len(c.ReceiverTypeParams) > 0 {
			counts.GenericCount++
			if c.Kind == "func" {
				counts.GenericFunctionCount++
			} else {
				counts.GenericMethodCount++
			}
		}
		for _, f := range c.Params {
			if f.Name == "" {
				counts.UnnamedParamCount++
			}
		}
		for _, f := range c.Results {
			if f.Name == "" {
				counts.UnnamedResultCount++
			}
		}
		if len(c.TypeParams) > 0 {
			counts.OwnTypeParamCallableCount++
		}
		if len(c.ReceiverTypeParams) > 0 {
			counts.GenericReceiverCallableCount++
		}
	}

	return &catalog{callables: out, counts: counts}, nil
}

// canonicalKey builds the single-string canonical key:
// pkg.Name | pkg.(Recv).Name | pkg.(*Recv).Name.
func canonicalKey(pkgPath, recvBase, recvForm, name string) string {
	if recvForm == "pointer" {
		return pkgPath + ".(*" + recvBase + ")." + name
	}
	if recvForm == "value" {
		return pkgPath + ".(" + recvBase + ")." + name
	}
	return pkgPath + "." + name
}

// receiverInfoOf extracts the receiver's syntactic form/base/name from the
// AST field (pointer and type-argument syntax stripped from the base name,
// matching the ZSB-E01/ZSB-C01 receiver convention).
func receiverInfoOf(f *ast.Field) receiverInfo {
	ri := receiverInfo{name: ""}
	if len(f.Names) > 0 {
		ri.name = f.Names[0].Name
	}
	t := f.Type
	if star, ok := t.(*ast.StarExpr); ok {
		ri.form = "pointer"
		t = star.X
	} else {
		ri.form = "value"
	}
	switch e := t.(type) {
	case *ast.IndexExpr:
		t = e.X
	case *ast.IndexListExpr:
		t = e.X
	}
	if id, ok := t.(*ast.Ident); ok {
		ri.base = id.Name
	}
	return ri
}

// renderSignature builds the full stable signature string from the go/types
// signature plus the recorded receiver/type-parameter/param/result facts.
func renderSignature(c *callable, sig *types.Signature, typeString func(types.Type) string) string {
	var b strings.Builder
	b.WriteString("func ")
	if c.Kind == "method" {
		b.WriteString("(")
		if c.ReceiverName != "" && c.ReceiverName != "_" {
			b.WriteString(c.ReceiverName)
			b.WriteString(" ")
		}
		b.WriteString(c.ReceiverType)
		b.WriteString(") ")
	}
	b.WriteString(c.Name)
	if len(c.TypeParams) > 0 {
		b.WriteString("[")
		for i, tp := range c.TypeParams {
			if i > 0 {
				b.WriteString(", ")
			}
			b.WriteString(tp.Name)
			b.WriteString(" ")
			b.WriteString(tp.Constraint)
		}
		b.WriteString("]")
	}
	b.WriteString("(")
	for i, p := range c.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		if p.Name != "" {
			b.WriteString(p.Name)
			b.WriteString(" ")
		}
		b.WriteString(p.Type)
	}
	b.WriteString(")")
	switch len(c.Results) {
	case 0:
		// no results
	case 1:
		if c.Results[0].Name == "" {
			b.WriteString(" ")
			b.WriteString(c.Results[0].Type)
		} else {
			b.WriteString(" (")
			b.WriteString(c.Results[0].Name)
			b.WriteString(" ")
			b.WriteString(c.Results[0].Type)
			b.WriteString(")")
		}
	default:
		b.WriteString(" (")
		for i, r := range c.Results {
			if i > 0 {
				b.WriteString(", ")
			}
			if r.Name != "" {
				b.WriteString(r.Name)
				b.WriteString(" ")
			}
			b.WriteString(r.Type)
		}
		b.WriteString(")")
	}
	return b.String()
}

// ----------------------------- Payload shapes -----------------------------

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

type inputFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type exclusions struct {
	TestFiles  string `json:"test_files"`
	Vendor     string `json:"vendor"`
	Sidecar    string `json:"sidecar"`
	Generated  string `json:"generated"`
	BlankDecls string `json:"blank_decls"`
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
	PackageCount      int         `json:"package_count"`
	Packages          []string    `json:"packages"`
	Inputs            []inputFile `json:"inputs"`
	DeclarationModel  string      `json:"declaration_model"`
	CanonicalKey      string      `json:"canonical_key"`
	SignatureModel    string      `json:"signature_model"`
	ReceiverModel     string      `json:"receiver_model"`
	Exclusions        exclusions  `json:"exclusions"`
	StopConditions    string      `json:"stop_conditions"`
}

type catalogCounts struct {
	CallableCount                int            `json:"callable_count"`
	FunctionCount                int            `json:"function_count"`
	MethodCount                  int            `json:"method_count"`
	ReceiverFormCounts           map[string]int `json:"receiver_form_counts"`
	ExportedCount                int            `json:"exported_count"`
	UnexportedCount              int            `json:"unexported_count"`
	VariadicCount                int            `json:"variadic_count"`
	GenericCount                 int            `json:"generic_count"` // own type params OR generic receiver
	GenericFunctionCount         int            `json:"generic_function_count"`
	GenericMethodCount           int            `json:"generic_method_count"`
	OwnTypeParamCallableCount    int            `json:"own_type_param_callable_count"`
	GenericReceiverCallableCount int            `json:"generic_receiver_callable_count"`
	UnnamedParamCount            int            `json:"unnamed_param_count"`
	UnnamedResultCount           int            `json:"unnamed_result_count"`
	BlankFuncDeclsExcluded       int            `json:"blank_func_decls_excluded"`
	UnresolvedReceivers          []string       `json:"unresolved_receivers"` // must be empty (explicit)
	DuplicateKeys                []string       `json:"duplicate_keys"`       // must be empty (explicit)
}

type callablesPayload struct {
	Provenance    provenance `json:"provenance"`
	MetaRef       string     `json:"meta_ref"`
	CallableCount int        `json:"callable_count"`
	Callables     []callable `json:"callables"`
}

type summaryPayload struct {
	Meta   fullMeta      `json:"meta"`
	Counts catalogCounts `json:"counts"`
}

// ----------------------------- Output helpers -----------------------------

// isProd mirrors the input-set rule: only files under the module root that are
// not test files. (The caller already restricts to XUI package syntax trees.)
func isProd(absFile string) bool {
	base := filepath.Base(absFile)
	return !strings.HasSuffix(base, "_test.go")
}

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return filepath.ToSlash(absFile)
	}
	return filepath.ToSlash(rel)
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

var tsvHeader = []string{
	"key", "package_path", "receiver", "name", "kind", "receiver_form", "exported",
	"file", "line", "column", "variadic", "type_param_count", "param_count", "result_count", "signature",
}

func writeTSV(path string, callables []callable) error {
	var b strings.Builder
	b.WriteString(strings.Join(tsvHeader, "\t"))
	b.WriteString("\n")
	for _, c := range callables {
		row := []string{
			c.Key,
			c.PackagePath,
			c.Receiver,
			c.Name,
			c.Kind,
			c.ReceiverForm,
			boolStr(c.Exported),
			c.File,
			itoa(c.Line),
			itoa(c.Column),
			boolStr(c.Variadic),
			itoa(len(c.TypeParams)),
			itoa(len(c.Params)),
			itoa(len(c.Results)),
			c.Signature,
		}
		for _, cell := range row {
			if strings.ContainsAny(cell, "\t\n\r") {
				return fmt.Errorf("tsv cell contains tab/newline: %q", cell)
			}
		}
		b.WriteString(strings.Join(row, "\t"))
		b.WriteString("\n")
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func boolStr(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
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
