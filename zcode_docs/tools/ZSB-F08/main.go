// Command ZSB-F08 builds an exact offline index of Go error OBSERVATION and
// WRAPPING call sites in the XUI module: errors.Is, errors.As, errors.Join,
// errors.Unwrap, and fmt.Errorf (split into %w-wrapping, non-%w, and
// dynamic-format buckets). Recognition is IMPORT-AWARE and uses go/types
// IDENTITY: a call is recognized only when its callee identifier resolves via
// Info.Uses to the function object of package path "errors" (Is/As/Join/Unwrap)
// or "fmt" (Errorf), so aliased imports (e.g. stderrors "errors"), renamed
// packages and same-name methods/fields on unrelated types are handled exactly;
// text/name matching is never used.
//
// Inputs: all git-tracked production and *_test.go files plus go.mod/go.sum at
// the frozen source base (vendor/ and the zcode_docs/ sidecar excluded;
// generated files excluded). ONE go/packages load with Tests enabled, so each
// *_test.go file is type-checked exactly once in its compiled variant and each
// production file exactly once in its plain package.
//
// For every recognized call the tool emits: the enclosing declaration/test
// (file class production|internal_test|external_test from the package clause
// and asserted against the compiled variant, package paths, enclosing top-level
// function with a mechanical kind), repo-relative file/line/column, the
// operation, and — where the go/types constant/type information determines it
// statically — the resolved sentinel (errors.Is target), target type
// (errors.As), or wrapped expressions (errors.Join args, the %w-mapped
// arguments of fmt.Errorf, the errors.Unwrap operand). Anything not statically
// determinable (variable targets, call results, spread arguments, non-constant
// format strings) carries an explicit dynamic/unresolved status and is never
// guessed. Non-%w fmt.Errorf is counted separately and NEVER guessed as
// wrapping. No error contracts, correctness, or quality judgments are made.
//
// fmt.Errorf %w mapping: the format string is taken from the go/types constant
// value of the first argument (so literals and constant-folded concatenations
// both resolve; non-constant formats land in the dynamic_format bucket and are
// never classified either way). A mechanical verb scanner assigns arguments to
// verbs mirroring fmt's argument consumption (%% none; every other verb one;
// '*' width/precision one each before the verb's own argument; %[n]v explicit
// indexing with subsequent plain verbs continuing after the last explicit
// index); the expressions mapped to %w verbs are recorded as the wrapped
// expressions. A %w verb with no corresponding argument is recorded with
// status arg_missing, never guessed.
//
// Provenance: the generator takes -source <checkout>, mandatory
// -source-commit <sha> and mandatory -mailbox-commit <sha> (the accepted
// mailbox base / PR-target commit) and BEFORE any analysis verifies the
// checkout is a git work tree whose HEAD exactly equals the declared source
// commit, whose working tree is clean, and that the declared mailbox commit
// object exists in the same repository (rev-parse --verify <sha>^{commit}
// resolving exactly to the full SHA). The mailbox base is recorded in every
// artifact's provenance. On any mismatch it exits 1 and writes NO artifact.
//
// Reconciliation: after building the records an INDEPENDENT second pass
// (separately coded ast.Walk traversal over the same type-checked syntax,
// re-deriving every bucket) counts recognized candidates per file and bucket;
// any disagreement with the emitted records is a hard stop with no artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> -out <error_observations.json> [-tsv <error_observations.tsv>] [-summary <summary.json>]
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// generatedRe is the canonical Go-toolchain "generated file" marker (matches
// go/build.parseFileHeader).
var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

const generatorPath = "zcode_docs/tools/ZSB-F08"

// Stable operation and status names used across JSON/TSV/summary.
const (
	opErrorsIs       = "errors.Is"
	opErrorsAs       = "errors.As"
	opErrorsJoin     = "errors.Join"
	opErrorsUnwrap   = "errors.Unwrap"
	opFmtErrorf      = "fmt.Errorf"
	wrapW            = "w"              // constant format containing >=1 %w verb
	wrapNonW         = "non_w"          // constant format containing no %w verb
	wrapDynamicFmt   = "dynamic_format" // non-constant format string
	statusResolved   = "resolved"
	statusDynamic    = "dynamic"
	statusSpread     = "spread"
	statusArgMissing = "arg_missing"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-f08:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	mailboxCommit := flag.String("mailbox-commit", "", "accepted mailbox-base (PR-target) commit SHA, recorded in artifact provenance and verified to exist in the repository (required, mandatory)")
	out := flag.String("out", "", "output JSON artifact path (required)")
	tsv := flag.String("tsv", "", "optional output TSV artifact path")
	summary := flag.String("summary", "", "optional output summary JSON path")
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
	if strings.TrimSpace(*out) == "" {
		return fmt.Errorf("-out is required")
	}

	// --- Provenance gate: run BEFORE any analysis and write NO artifact on failure.
	if err := provenanceGate(*source, *sourceCommit, *mailboxCommit); err != nil {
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
	if err := verifyPackages(pkgs, modulePath, absSource, prodFiles, testFiles); err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}

	// --- Build the observation index.
	observations, fileSummaries, err := buildIndex(pkgs, modulePath, absSource)
	if err != nil {
		return err
	}

	// --- Independent second-pass candidate reconciliation (hard stop on drift).
	if err := reconcileSecondPass(pkgs, modulePath, absSource, observations); err != nil {
		return fmt.Errorf("second-pass reconciliation: %w", err)
	}

	// --- Emit artifacts.
	meta, summaryBlock := summarize(observations, fileSummaries, metaInputs{
		TaskID:         "ZSB-F08",
		SourceCommit:   *sourceCommit,
		MailboxCommit:  *mailboxCommit,
		ModulePath:     modulePath,
		GoDirective:    goDirective,
		ProdGoFiles:    prodFiles,
		ProdFilesSHA:   prodFilesSHA,
		TestGoFiles:    testFiles,
		TestFilesSHA:   testFilesSHA,
		GoModSHA:       goModSHA,
		GoSumSHA:       goSumSHA,
		GeneratedFiles: generatedCount,
	})

	artifact := artifactBlock{Meta: meta, Observations: observations, Files: fileSummaries}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, observations); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}
	if *summary != "" {
		if err := writeJSON(*summary, summaryBlock); err != nil {
			return fmt.Errorf("write summary: %w", err)
		}
	}

	fmt.Printf("zsb-f08: %d observations (%s) across %d files -> %s (sha256 %s)\n",
		len(observations), summaryBlock.OperationCounts.String(), len(fileSummaries), *out, jsonSum)
	return nil
}

// ----------------------------- Provenance gate -----------------------------

func provenanceGate(source, expectedSource, expectedMailbox string) error {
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
	if head != strings.TrimSpace(expectedSource) {
		return fmt.Errorf("HEAD mismatch: checkout HEAD=%s != -source-commit=%s", head, strings.TrimSpace(expectedSource))
	}
	status, err := gitText(source, "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("status --porcelain: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return fmt.Errorf("working tree not clean (git status --porcelain non-empty)")
	}
	// Mailbox-base input-existence proof (same exactness class as the source
	// base): the declared mailbox commit object must exist in this repository
	// and resolve to exactly the declared full SHA.
	mailbox := strings.TrimSpace(expectedMailbox)
	resolved, err := gitText(source, "rev-parse", "--verify", mailbox+"^{commit}")
	if err != nil {
		return fmt.Errorf("mailbox commit %s does not exist in repository (rev-parse --verify %s^{commit}): %w", mailbox, mailbox, err)
	}
	if strings.TrimSpace(resolved) != mailbox {
		return fmt.Errorf("mailbox commit mismatch: rev-parse --verify %s^{commit} resolved to %s", mailbox, strings.TrimSpace(resolved))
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
// are excluded from both; generated files are excluded from the production set.
// Paths are repo-relative. Returns the count of generated files excluded.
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
// the input production file set, and (4) every *_test.go syntax file appears
// in exactly one loaded package/variant.
func verifyPackages(pkgs []*packages.Package, modulePath, absSource string, prodFiles, testFiles []string) error {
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
		return fmt.Errorf("type-check/load errors in %d XUI package(s)/variant(s) (stop, no artifact):\n%s",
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
			return fmt.Errorf("production package not loaded: %s (%s) — stop, no artifact", dir, wantPath)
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
				return fmt.Errorf("rel path %s: %w", f, err)
			}
			analyzed[filepath.ToSlash(rel)] = true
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

	// 4. Every input test file must be type-checked in exactly one variant.
	testSet := map[string]int{}
	for _, p := range testFiles {
		testSet[p] = 0
	}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) || p.Syntax == nil {
			continue
		}
		for _, file := range p.Syntax {
			rel := relOr(absSource, p.Fset.Position(file.Pos()).Filename)
			if !strings.HasSuffix(rel, "_test.go") {
				continue
			}
			if strings.HasPrefix(rel, "../") {
				return fmt.Errorf("test syntax file outside source tree: %s — stop, no artifact", rel)
			}
			if _, ok := testSet[rel]; !ok {
				return fmt.Errorf("test file not in input set: %s — stop, no artifact", rel)
			}
			testSet[rel]++
		}
	}
	for f, n := range testSet {
		if n == 0 {
			return fmt.Errorf("test file not type-checked in any variant: %s — stop, no artifact", f)
		}
		if n > 1 {
			return fmt.Errorf("test file type-checked %d times: %s — stop, no artifact", n, f)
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

type wrappedExpr struct {
	Expr           string `json:"expr"`            // exact source text of the expression
	Status         string `json:"status"`          // resolved | dynamic | spread | arg_missing
	ResolvedObject string `json:"resolved_object"` // pkgpath.Name ("" unless status==resolved)
	ObjectKind     string `json:"object_kind"`     // var | const | func | type | other
	Scope          string `json:"scope"`           // package | local
	StaticType     string `json:"static_type"`     // go/types static type string
}

type observation struct {
	Operation                string        `json:"operation"`
	Wrap                     string        `json:"wrap,omitempty"` // fmt.Errorf only: w | non_w | dynamic_format
	File                     string        `json:"file"`
	Line                     int           `json:"line"`
	Column                   int           `json:"column"`     // 1-based column of the callee expression start
	FileClass                string        `json:"file_class"` // production | internal_test | external_test
	TestKind                 string        `json:"test_kind,omitempty"`
	CompiledPackage          string        `json:"compiled_package"`
	PackageUnderTest         string        `json:"package_under_test,omitempty"`
	EnclosingDeclaration     string        `json:"enclosing_declaration"` // "" at package top level
	EnclosingDeclarationKind string        `json:"enclosing_declaration_kind"`
	EnclosingTestFunction    string        `json:"enclosing_test_function,omitempty"`
	ErrExpr                  string        `json:"err_expr,omitempty"`      // observed-error (first) argument source text
	TargetExpr               string        `json:"target_expr,omitempty"`   // errors.Is / errors.As target source text
	TargetStatus             string        `json:"target_status,omitempty"` // resolved | dynamic
	TargetResolvedObject     string        `json:"target_resolved_object,omitempty"`
	TargetObjectKind         string        `json:"target_object_kind,omitempty"`
	TargetScope              string        `json:"target_scope,omitempty"`
	TargetStaticType         string        `json:"target_static_type,omitempty"`
	AsBaseType               string        `json:"as_base_type,omitempty"` // errors.As target base type (pointers peeled)
	AsBaseKind               string        `json:"as_base_kind,omitempty"` // named_type | alias | interface | basic | type_param | other | non_pointer
	AsPointerDepth           int           `json:"as_pointer_depth,omitempty"`
	AsResolvedTypeObject     string        `json:"as_resolved_type_object,omitempty"` // pkgpath.Name for named_type
	AsTypeOwner              string        `json:"as_type_owner,omitempty"`           // module | stdlib | external
	Format                   string        `json:"format,omitempty"`                  // fmt.Errorf constant format string (verbatim)
	VerbCount                int           `json:"verb_count,omitempty"`              // fmt.Errorf: argument-consuming verbs found
	WrappedCount             int           `json:"wrapped_count,omitempty"`           // Join arg count / Errorf %w count / 1 for Unwrap
	Spread                   bool          `json:"spread,omitempty"`                  // errors.Join variadic spread call f(x...)
	Wrapped                  []wrappedExpr `json:"wrapped,omitempty"`
}

type fileSummary struct {
	File                        string `json:"file"`
	FileClass                   string `json:"file_class"`
	TestKind                    string `json:"test_kind,omitempty"`
	CompiledPackage             string `json:"compiled_package"`
	PackageUnderTest            string `json:"package_under_test,omitempty"`
	ObservationCount            int    `json:"observation_count"`
	ErrorsIsCount               int    `json:"errors_is_count"`
	ErrorsAsCount               int    `json:"errors_as_count"`
	ErrorsJoinCount             int    `json:"errors_join_count"`
	ErrorsUnwrapCount           int    `json:"errors_unwrap_count"`
	FmtErrorfWCount             int    `json:"fmt_errorf_w_count"`
	FmtErrorfNonWCount          int    `json:"fmt_errorf_non_w_count"`
	FmtErrorfDynamicFormatCount int    `json:"fmt_errorf_dynamic_format_count"`
}

// recognize answers whether a callee identifier's go/types object is one of the
// recognized error-observation functions, and which operation it is. This is
// the ONLY recognition rule: go/types object identity (a *types.Func) plus the
// exact defining package path and name.
func recognize(obj types.Object) (op string, ok bool) {
	fn, isFn := obj.(*types.Func)
	if !isFn || fn.Pkg() == nil {
		return "", false
	}
	switch fn.Pkg().Path() {
	case "errors":
		switch fn.Name() {
		case "Is":
			return opErrorsIs, true
		case "As":
			return opErrorsAs, true
		case "Join":
			return opErrorsJoin, true
		case "Unwrap":
			return opErrorsUnwrap, true
		}
	case "fmt":
		if fn.Name() == "Errorf" {
			return opFmtErrorf, true
		}
	}
	return "", false
}

// calleeIdent returns the identifier that names the invoked function: the
// SelectorExpr.Sel for qualified calls, the identifier itself for bare calls.
func calleeIdent(fun ast.Expr) *ast.Ident {
	switch e := fun.(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}
	return nil
}

// watchNames are the bare callee names the stop-condition watches: if an
// invoked identifier carries one of these names but has no resolvable Uses
// object, callee identity is ambiguous and the run stops without an artifact.
var watchNames = map[string]bool{"Is": true, "As": true, "Join": true, "Unwrap": true, "Errorf": true}

func buildIndex(pkgs []*packages.Package, modulePath, absSource string) ([]observation, []fileSummary, error) {
	// File-content cache for exact source-text extraction.
	contentCache := map[string]string{}
	srcText := func(fset *token.FileSet, e ast.Expr) string {
		if e == nil {
			return ""
		}
		p0, p1 := fset.Position(e.Pos()), fset.Position(e.End())
		if p0.Filename == "" || p0.Filename != p1.Filename {
			return ""
		}
		content, ok := contentCache[p0.Filename]
		if !ok {
			b, err := os.ReadFile(p0.Filename)
			if err != nil {
				content = ""
			} else {
				content = string(b)
			}
			contentCache[p0.Filename] = content
		}
		off0, off1 := offsetOf(content, p0), offsetOf(content, p1)
		if off0 < 0 || off1 < off0 || off1 > len(content) {
			return ""
		}
		return oneLine(content[off0:off1])
	}

	observations := []observation{}
	summaries := map[string]*fileSummary{}
	walked := map[string]bool{}
	var ambiguous []string

	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		info, fset := p.TypesInfo, p.Fset
		if info == nil {
			continue
		}
		plain := p.ID == p.PkgPath && !strings.HasSuffix(p.PkgPath, ".test")

		for _, file := range p.Syntax {
			rel := relOr(absSource, fset.Position(file.Pos()).Filename)
			isTest := strings.HasSuffix(rel, "_test.go")
			if strings.HasPrefix(rel, "../") {
				if isTest {
					return nil, nil, fmt.Errorf("test file outside source tree: %s — stop, no artifact", rel)
				}
				// Synthesized test-main files (build cache) and any other
				// non-input syntax are not inputs; skip.
				continue
			}
			// Walk production files only in their plain package; walk each test
			// file exactly once in its compiled variant.
			if !isTest && !plain {
				continue
			}
			if walked[rel] {
				return nil, nil, fmt.Errorf("file walked twice: %s — stop, no artifact", rel)
			}
			walked[rel] = true

			// File class + package attribution, asserted against the compiled
			// variant exactly as in ZSB-E03.
			fileClass, testKind, put := "production", "", ""
			compiled := p.PkgPath
			switch {
			case !isTest:
				if !plain || strings.HasSuffix(compiled, "_test") {
					return nil, nil, fmt.Errorf("production file %s in unexpected variant %q — stop, no artifact", rel, p.ID)
				}
			case strings.HasSuffix(file.Name.Name, "_test"):
				fileClass, testKind = "external_test", "external"
				put = strings.TrimSuffix(p.PkgPath, "_test")
			default:
				fileClass, testKind, put = "internal_test", "internal", p.PkgPath
			}
			if isTest {
				plainOK := false
				for _, q := range pkgs {
					if q.ID == q.PkgPath && q.PkgPath == put && isXUI(put, modulePath) {
						plainOK = true
						break
					}
				}
				if !plainOK {
					return nil, nil, fmt.Errorf(
						"test file %s: package under test %q (variant PkgPath %q) is not a loaded production package — stop, no artifact",
						rel, put, p.PkgPath)
				}
			}

			// Enclosing top-level function spans for this file.
			type fnSpan struct {
				name      string
				declLabel string
				declKind  string // func | method
				pos, end  token.Pos
			}
			var spans []fnSpan
			for _, d := range file.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				label, kind := fd.Name.Name, "func"
				if fd.Recv != nil && len(fd.Recv.List) > 0 {
					kind = "method"
					label = receiverBaseName(fd.Recv.List[0].Type) + "." + fd.Name.Name
				}
				spans = append(spans, fnSpan{fd.Name.Name, label, kind, fd.Pos(), fd.End()})
			}

			sum := &fileSummary{
				File:             rel,
				FileClass:        fileClass,
				TestKind:         testKind,
				CompiledPackage:  compiled,
				PackageUnderTest: put,
			}
			summaries[rel] = sum

			add := func(o observation) {
				observations = append(observations, o)
				sum.ObservationCount++
				switch {
				case o.Operation == opErrorsIs:
					sum.ErrorsIsCount++
				case o.Operation == opErrorsAs:
					sum.ErrorsAsCount++
				case o.Operation == opErrorsJoin:
					sum.ErrorsJoinCount++
				case o.Operation == opErrorsUnwrap:
					sum.ErrorsUnwrapCount++
				case o.Operation == opFmtErrorf && o.Wrap == wrapW:
					sum.FmtErrorfWCount++
				case o.Operation == opFmtErrorf && o.Wrap == wrapNonW:
					sum.FmtErrorfNonWCount++
				case o.Operation == opFmtErrorf && o.Wrap == wrapDynamicFmt:
					sum.FmtErrorfDynamicFormatCount++
				}
			}

			enclosing := func(pos token.Pos) (declLabel, declKind, encTestFn string) {
				for _, sp := range spans {
					if sp.pos <= pos && pos <= sp.end {
						if isTest {
							// Test files: mechanical name-prefix classification.
							return sp.declLabel, funcKindByName(sp.name), sp.name
						}
						return sp.declLabel, sp.declKind, ""
					}
				}
				return "", "package_top_level", ""
			}

			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				id := calleeIdent(call.Fun)
				if id == nil {
					return true
				}
				obj := info.Uses[id]
				if obj == nil {
					if watchNames[id.Name] {
						// Ambiguous callee identity: an invoked identifier named
						// like a watched operation that did not resolve. Cannot
						// happen in fully type-checked code; stop rather than guess.
						pos := fset.Position(id.Pos())
						ambiguous = append(ambiguous, fmt.Sprintf("%s:%d:%d callee %q has no resolvable object",
							rel, pos.Line, pos.Column, id.Name))
						return false
					}
					return true
				}
				op, ok := recognize(obj)
				if !ok {
					return true
				}
				pos := fset.Position(call.Pos())
				declLabel, declKind, encTestFn := enclosing(call.Pos())
				o := observation{
					Operation:                op,
					File:                     rel,
					Line:                     pos.Line,
					Column:                   pos.Column,
					FileClass:                fileClass,
					TestKind:                 testKind,
					CompiledPackage:          compiled,
					PackageUnderTest:         put,
					EnclosingDeclaration:     declLabel,
					EnclosingDeclarationKind: declKind,
					EnclosingTestFunction:    encTestFn,
				}

				switch op {
				case opErrorsIs:
					o.ErrExpr = srcText(fset, argAt(call, 0))
					o.TargetExpr = srcText(fset, argAt(call, 1))
					o.TargetStatus, o.TargetResolvedObject, o.TargetObjectKind, o.TargetScope =
						resolveExpr(info, argAt(call, 1))
					if t := typeOf(info, argAt(call, 1)); t != nil {
						o.TargetStaticType = t.String()
					}
				case opErrorsAs:
					o.ErrExpr = srcText(fset, argAt(call, 0))
					o.TargetExpr = srcText(fset, argAt(call, 1))
					o.TargetStatus, o.TargetResolvedObject, o.TargetObjectKind, o.TargetScope =
						resolveExpr(info, argAt(call, 1))
					if t := typeOf(info, argAt(call, 1)); t != nil {
						o.TargetStaticType = t.String()
						base, depth, kind, namedObj := peelPointer(t)
						o.AsBaseType = base.String()
						o.AsBaseKind = kind
						o.AsPointerDepth = depth
						if namedObj != nil {
							o.AsResolvedTypeObject = namedObj.Pkg().Path() + "." + namedObj.Name()
							o.AsTypeOwner = ownerOf(namedObj.Pkg().Path(), modulePath)
						} else if path := pkgPathOfType(base); path != "" {
							o.AsTypeOwner = ownerOf(path, modulePath)
						}
					} else {
						o.AsBaseKind = "non_pointer"
					}
				case opErrorsUnwrap:
					o.ErrExpr = srcText(fset, argAt(call, 0))
					o.Wrapped = []wrappedExpr{resolveWrapped(info, fset, argAt(call, 0), srcText)}
					o.WrappedCount = 1
				case opErrorsJoin:
					for i, expr := range call.Args {
						w := resolveWrapped(info, fset, expr, srcText)
						if call.Ellipsis.IsValid() && i == len(call.Args)-1 {
							// Variadic spread f(xs...): the individual wrapped
							// errors are not statically enumerable.
							w.Status = statusSpread
							w.ResolvedObject, w.ObjectKind, w.Scope = "", "", ""
							o.Spread = true
						}
						o.Wrapped = append(o.Wrapped, w)
					}
					o.WrappedCount = len(o.Wrapped)
				case opFmtErrorf:
					formatArg := argAt(call, 0)
					if cv := constStringValue(info, formatArg); cv == nil {
						o.Wrap = wrapDynamicFmt
						o.ErrExpr = srcText(fset, formatArg)
					} else {
						o.Format = *cv
						args := call.Args[1:]
						wIdxs, verbCount := mapFormatVerbs(*cv)
						o.VerbCount = verbCount
						o.WrappedCount = len(wIdxs)
						if len(wIdxs) > 0 {
							o.Wrap = wrapW
						} else {
							o.Wrap = wrapNonW
						}
						for _, idx := range wIdxs {
							if idx < 0 || idx >= len(args) {
								o.Wrapped = append(o.Wrapped, wrappedExpr{Status: statusArgMissing})
								continue
							}
							o.Wrapped = append(o.Wrapped, resolveWrapped(info, fset, args[idx], srcText))
						}
					}
				}
				add(o)
				return true
			})
		}
	}

	if len(ambiguous) > 0 {
		sort.Strings(ambiguous)
		return nil, nil, fmt.Errorf("ambiguous callee identity at %d site(s) (stop, no artifact):\n%s",
			len(ambiguous), strings.Join(ambiguous, "\n"))
	}
	if len(walked) == 0 {
		return nil, nil, fmt.Errorf("no files walked — stop, no artifact")
	}

	sort.SliceStable(observations, func(i, j int) bool {
		a, b := observations[i], observations[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.Operation != b.Operation {
			return a.Operation < b.Operation
		}
		if a.Wrap != b.Wrap {
			return a.Wrap < b.Wrap
		}
		return a.ErrExpr < b.ErrExpr
	})

	sums := make([]fileSummary, 0, len(summaries))
	for _, fs := range summaries {
		sums = append(sums, *fs)
	}
	sort.SliceStable(sums, func(i, j int) bool { return sums[i].File < sums[j].File })

	return observations, sums, nil
}

// argAt safely returns the i-th argument of a call (nil when out of range).
func argAt(call *ast.CallExpr, i int) ast.Expr {
	if call == nil || i < 0 || i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

// resolveExpr resolves an expression to a named object via Info.Uses when the
// expression is exactly an identifier or a package-qualified selector; every
// other shape is dynamic (never guessed).
func resolveExpr(info *types.Info, e ast.Expr) (status, resolvedObject, objectKind, scope string) {
	if e == nil {
		return statusDynamic, "", "", ""
	}
	e = ast.Unparen(e)
	var id *ast.Ident
	switch x := e.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return statusDynamic, "", "", ""
	}
	obj := info.Uses[id]
	if obj == nil {
		return statusDynamic, "", "", ""
	}
	kind := "other"
	scope = "package"
	switch obj.(type) {
	case *types.Var:
		kind = "var"
	case *types.Const:
		kind = "const"
	case *types.Func:
		kind = "func"
	case *types.TypeName:
		kind = "type"
	}
	if v, ok := obj.(*types.Var); ok {
		// A var is package-level exactly when its declaring scope is its
		// package's package scope; everything else is function-local.
		if v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
			scope = "package"
		} else {
			scope = "local"
		}
	}
	if obj.Pkg() != nil {
		resolvedObject = obj.Pkg().Path() + "." + obj.Name()
	} else {
		resolvedObject = obj.Name()
	}
	return statusResolved, resolvedObject, kind, scope
}

// resolveWrapped resolves a wrapped/target error expression the same way
// resolveExpr does, additionally recording its static type and exact text.
func resolveWrapped(info *types.Info, fset *token.FileSet, e ast.Expr, srcText func(*token.FileSet, ast.Expr) string) wrappedExpr {
	w := wrappedExpr{Expr: srcText(fset, e)}
	w.Status, w.ResolvedObject, w.ObjectKind, w.Scope = resolveExpr(info, e)
	if t := typeOf(info, e); t != nil {
		w.StaticType = t.String()
	}
	return w
}

func typeOf(info *types.Info, e ast.Expr) types.Type {
	if e == nil {
		return nil
	}
	for _, x := range []ast.Expr{e, ast.Unparen(e)} {
		if tv, ok := info.Types[x]; ok && tv.Type != nil && !tv.IsType() {
			return tv.Type
		}
	}
	return nil
}

// constStringValue returns the exact constant string value of an expression
// via go/types constant folding (literals, concatenations, named constants).
func constStringValue(info *types.Info, e ast.Expr) *string {
	if e == nil {
		return nil
	}
	for _, x := range []ast.Expr{e, ast.Unparen(e)} {
		if tv, ok := info.Types[x]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
			s := exactString(tv.Value.ExactString())
			return &s
		}
	}
	return nil
}

// exactString converts a go/constant string representation ("...") to its
// exact content using strconv.
func exactString(quoted string) string {
	if s, err := strconv.Unquote(quoted); err == nil {
		return s
	}
	return quoted
}

// peelPointer peels pointer layers off t, returning the base type, the depth,
// a mechanical kind (named_type | alias | interface | basic | type_param |
// other; "alias" = a Go type alias as statically written, kept distinct from
// its target) and the named/alias type object when the base has one.
func peelPointer(t types.Type) (base types.Type, depth int, kind string, named *types.TypeName) {
	for {
		ptr, ok := t.(*types.Pointer)
		if !ok {
			break
		}
		t = ptr.Elem()
		depth++
	}
	switch b := t.(type) {
	case *types.Named:
		return b, depth, "named_type", b.Obj()
	case *types.Alias:
		return b, depth, "alias", b.Obj()
	case *types.Interface:
		return b, depth, "interface", nil
	case *types.Basic:
		return b, depth, "basic", nil
	case *types.TypeParam:
		return b, depth, "type_param", nil
	default:
		return t, depth, "other", nil
	}
}

func pkgPathOfType(t types.Type) string {
	switch n := t.(type) {
	case *types.Named:
		if n.Obj().Pkg() != nil {
			return n.Obj().Pkg().Path()
		}
	case *types.Alias:
		if n.Obj().Pkg() != nil {
			return n.Obj().Pkg().Path()
		}
	}
	return ""
}

// ownerOf classifies a package path mechanically against the module path.
func ownerOf(pkgPath, modulePath string) string {
	switch {
	case pkgPath == "":
		return ""
	case isXUI(pkgPath, modulePath):
		return "module"
	case isStdlibPath(pkgPath):
		return "stdlib"
	default:
		return "external"
	}
}

// isStdlibPath reports whether an import path is a standard-library path (no
// first path element containing a dot, per Go module rules).
func isStdlibPath(path string) bool {
	first := path
	if i := strings.Index(path, "/"); i >= 0 {
		first = path[:i]
	}
	return !strings.Contains(first, ".")
}

// mapFormatVerbs mechanically maps fmt verbs to argument indexes, mirroring
// fmt's argument consumption: %% consumes none; every other verb consumes one;
// each '*' in width or precision consumes one argument before the verb's own;
// an explicit %[n]verb selects argument n and subsequent plain verbs continue
// after it. Returns the argument indexes (0-based, may exceed the real argc)
// of the %w verbs in order, and the count of argument-consuming verbs.
func mapFormatVerbs(format string) (wIdxs []int, verbCount int) {
	wIdxs = []int{}
	runes := []rune(format)
	i := 0
	next := func() (rune, bool) {
		if i >= len(runes) {
			return 0, false
		}
		c := runes[i]
		i++
		return c, true
	}
	implicit := 0 // next implicit (non-indexed) argument, 0-based

	// handle applies argument consumption for one verb and records %w.
	handle := func(verb rune, stars, indexed int) {
		if verb == '%' {
			return // literal percent: consumes no argument
		}
		verbCount++
		idx := indexed
		if idx < 0 {
			idx = implicit + stars // '*' width/precision args come first
		}
		implicit = idx + 1
		if verb == 'w' {
			wIdxs = append(wIdxs, idx)
		}
	}

	// scanPrec parses the precision tail after '.'; returns the verb rune.
	scanPrec := func(stars *int) (rune, bool) {
		p, ok := next()
		if !ok {
			return 0, false
		}
		if p == '*' {
			*stars++
			v, ok := next()
			return v, ok
		}
		if p >= '0' && p <= '9' {
			for {
				d, ok := next()
				if !ok {
					return 0, false
				}
				if d >= '0' && d <= '9' {
					continue
				}
				return d, true
			}
		}
		return p, true // "%.v": precision omitted, p is the verb
	}

scan:
	for {
		c, ok := next()
		if !ok {
			return wIdxs, verbCount
		}
		if c != '%' {
			continue
		}
		stars := 0
		indexed := -1
		for {
			f, ok := next()
			if !ok {
				return wIdxs, verbCount
			}
			switch {
			case strings.ContainsRune("+-# 0", f):
				continue
			case f == '[':
				num := ""
				for {
					d, ok := next()
					if !ok {
						return wIdxs, verbCount
					}
					if d == ']' {
						break
					}
					num += string(d)
				}
				if n, err := strconv.Atoi(num); err == nil && n >= 1 {
					indexed = n - 1
				}
				continue
			case f == '*':
				stars++
				continue
			case f >= '0' && f <= '9':
				for {
					d, ok := next()
					if !ok {
						return wIdxs, verbCount
					}
					if d >= '0' && d <= '9' {
						continue
					}
					if d == '.' {
						if v, ok := scanPrec(&stars); ok {
							handle(v, stars, indexed)
						}
						continue scan
					}
					handle(d, stars, indexed)
					continue scan
				}
			case f == '.':
				if v, ok := scanPrec(&stars); ok {
					handle(v, stars, indexed)
				}
				continue scan
			default:
				handle(f, stars, indexed)
				continue scan
			}
		}
	}
}

// ----------------------------- Second-pass reconciliation -----------------------------

// reconcileSecondPass re-counts recognized candidates with an INDEPENDENT,
// separately coded traversal (ast.Walk over a visitor struct, plain package
// selection and bucket derivation all re-implemented) and compares the per-file
// per-bucket counts with the emitted records. Any disagreement is a hard stop.
func reconcileSecondPass(pkgs []*packages.Package, modulePath, absSource string, observations []observation) error {
	emitted := map[string]int{}
	for _, o := range observations {
		emitted[bucketKey(o.File, o.Operation, o.Wrap)]++
	}

	counted := map[string]int{}
	walked := map[string]bool{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) || p.TypesInfo == nil || p.Syntax == nil {
			continue
		}
		plain := p.ID == p.PkgPath && !strings.HasSuffix(p.PkgPath, ".test")
		for _, file := range p.Syntax {
			rel := relOr(absSource, p.Fset.Position(file.Pos()).Filename)
			isTest := strings.HasSuffix(rel, "_test.go")
			if !isTest && (strings.HasPrefix(rel, "../") || !plain) {
				continue // production files only in their plain package, inside the tree
			}
			if walked[rel] {
				continue // mirrors the walk-once rule; drift is caught below
			}
			walked[rel] = true
			ast.Walk(&recountVisitor{info: p.TypesInfo, file: rel, counted: counted}, file)
		}
	}

	keys := map[string]bool{}
	for k := range emitted {
		keys[k] = true
	}
	for k := range counted {
		keys[k] = true
	}
	var drift []string
	for k := range keys {
		if emitted[k] != counted[k] {
			drift = append(drift, fmt.Sprintf("%s: emitted=%d recounted=%d", k, emitted[k], counted[k]))
		}
	}
	if len(drift) > 0 {
		sort.Strings(drift)
		return fmt.Errorf("candidate counts drift between emitted records and independent second pass (stop, no artifact):\n%s",
			strings.Join(drift, "\n"))
	}
	return nil
}

type recountVisitor struct {
	info    *types.Info
	file    string
	counted map[string]int
}

func (v *recountVisitor) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		return nil
	}
	if call, ok := n.(*ast.CallExpr); ok {
		if id := calleeIdent(call.Fun); id != nil {
			if obj := v.info.Uses[id]; obj != nil {
				if op, ok := recognize(obj); ok {
					wrap := ""
					if op == opFmtErrorf {
						if cv := constStringValue(v.info, argAt(call, 0)); cv == nil {
							wrap = wrapDynamicFmt
						} else if wIdxs, _ := mapFormatVerbs(*cv); len(wIdxs) > 0 {
							wrap = wrapW
						} else {
							wrap = wrapNonW
						}
					}
					v.counted[bucketKey(v.file, op, wrap)]++
				}
			}
		}
	}
	return v
}

func bucketKey(file, op, wrap string) string {
	return file + "|" + op + "|" + wrap
}

// ----------------------------- Summaries / output -----------------------------

type metaInputs struct {
	TaskID         string
	SourceCommit   string
	MailboxCommit  string
	ModulePath     string
	GoDirective    string
	ProdGoFiles    []string
	ProdFilesSHA   string
	TestGoFiles    []string
	TestFilesSHA   string
	GoModSHA       string
	GoSumSHA       string
	GeneratedFiles int
}

type stringMap map[string]int

// String renders the map deterministically (sorted keys) for stdout only.
func (m stringMap) String() string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, m[k]))
	}
	return strings.Join(parts, ", ")
}

type metaBlock struct {
	TaskID             string     `json:"task_id"`
	SourceBaseCommit   string     `json:"source_base_commit"`
	MailboxBaseCommit  string     `json:"mailbox_base_commit"`
	ModulePath         string     `json:"module_path"`
	GoDirective        string     `json:"go_directive"`
	Generator          string     `json:"generator"`
	ProdGoFileCount    int        `json:"prod_go_file_count"`
	ProdGoFilesSHA256  string     `json:"prod_go_files_sha256"`
	TestGoFileCount    int        `json:"test_go_file_count"`
	TestGoFilesSHA256  string     `json:"test_go_files_sha256"`
	GoModSHA256        string     `json:"go_mod_sha256"`
	GoSumSHA256        string     `json:"go_sum_sha256"`
	GeneratedFilesExcl int        `json:"generated_files_excluded"`
	PackageCount       int        `json:"package_count"`
	FileCount          int        `json:"file_count"`
	ObservationCount   int        `json:"observation_count"`
	OperationCounts    stringMap  `json:"operation_counts"`
	FileClassCounts    stringMap  `json:"file_class_counts"`
	ResolutionModel    string     `json:"resolution_model"`
	AttributionModel   string     `json:"attribution_model"`
	FormatModel        string     `json:"format_model"`
	Exclusions         exclusions `json:"exclusions"`
	NoJudgment         string     `json:"no_judgment"`
}

type exclusions struct {
	Vendor        string `json:"vendor"`
	Sidecar       string `json:"sidecar"`
	Generated     string `json:"generated"`
	NonWrappingFm string `json:"non_wrapping_fmt_errorf"`
}

type artifactBlock struct {
	Meta         metaBlock     `json:"meta"`
	Observations []observation `json:"observations"`
	Files        []fileSummary `json:"files"`
}

type summaryBlock struct {
	TaskID                  string               `json:"task_id"`
	SourceBaseCommit        string               `json:"source_base_commit"`
	MailboxBaseCommit       string               `json:"mailbox_base_commit"`
	ObservationCount        int                  `json:"observation_count"`
	OperationCounts         stringMap            `json:"operation_counts"`
	OperationByFileClass    map[string]stringMap `json:"operation_by_file_class"`
	FileClassCounts         stringMap            `json:"file_class_counts"`
	ProductionFileCount     int                  `json:"production_file_count"`
	InternalTestFileCount   int                  `json:"internal_test_file_count"`
	ExternalTestFileCount   int                  `json:"external_test_file_count"`
	TargetResolutionCounts  map[string]stringMap `json:"target_resolution_counts"`
	WrappedExprStatusCounts map[string]stringMap `json:"wrapped_expr_status_counts"`
	AsBaseKindCounts        stringMap            `json:"errors_as_base_kind_counts"`
	AsTypeOwnerCounts       stringMap            `json:"errors_as_type_owner_counts"`
	TargetScopeCounts       stringMap            `json:"errors_is_target_scope_counts"`
}

func summarize(observations []observation, files []fileSummary, in metaInputs) (metaBlock, summaryBlock) {
	opCounts := stringMap{}
	classCounts := stringMap{}
	opByClass := map[string]stringMap{}
	targetRes := map[string]stringMap{}
	wrappedStatus := map[string]stringMap{}
	asKinds := stringMap{}
	asOwners := stringMap{}
	targetScopes := stringMap{}

	prodFiles, intFiles, extFiles := 0, 0, 0
	prodPkgs := map[string]bool{}
	for _, f := range files {
		switch f.FileClass {
		case "production":
			prodFiles++
			prodPkgs[f.CompiledPackage] = true
		case "internal_test":
			intFiles++
		case "external_test":
			extFiles++
		}
	}

	for _, o := range observations {
		key := o.Operation
		if o.Operation == opFmtErrorf {
			key = o.Operation + "(" + o.Wrap + ")"
		}
		opCounts[key]++
		classCounts[o.FileClass]++
		if opByClass[o.FileClass] == nil {
			opByClass[o.FileClass] = stringMap{}
		}
		opByClass[o.FileClass][key]++

		if o.Operation == opErrorsIs || o.Operation == opErrorsAs {
			if targetRes[o.Operation] == nil {
				targetRes[o.Operation] = stringMap{}
			}
			targetRes[o.Operation][o.TargetStatus]++
		}
		if o.Operation == opErrorsIs && o.TargetStatus == statusResolved {
			targetScopes[o.TargetScope]++
		}
		if o.Operation == opErrorsAs && o.AsBaseKind != "" {
			asKinds[o.AsBaseKind]++
			if o.AsTypeOwner != "" {
				asOwners[o.AsTypeOwner]++
			}
		}
		for _, w := range o.Wrapped {
			if wrappedStatus[o.Operation] == nil {
				wrappedStatus[o.Operation] = stringMap{}
			}
			wrappedStatus[o.Operation][w.Status]++
		}
	}

	meta := metaBlock{
		TaskID:             in.TaskID,
		SourceBaseCommit:   in.SourceCommit,
		MailboxBaseCommit:  in.MailboxCommit,
		ModulePath:         in.ModulePath,
		GoDirective:        in.GoDirective,
		Generator:          generatorPath,
		ProdGoFileCount:    len(in.ProdGoFiles),
		ProdGoFilesSHA256:  in.ProdFilesSHA,
		TestGoFileCount:    len(in.TestGoFiles),
		TestGoFilesSHA256:  in.TestFilesSHA,
		GoModSHA256:        in.GoModSHA,
		GoSumSHA256:        in.GoSumSHA,
		GeneratedFilesExcl: in.GeneratedFiles,
		PackageCount:       len(prodPkgs),
		FileCount:          len(files),
		ObservationCount:   len(observations),
		OperationCounts:    opCounts,
		FileClassCounts:    classCounts,
		ResolutionModel: "recognition by go/types object identity (Info.Uses on the callee " +
			"identifier) restricted to package path \"errors\" functions Is/As/Join/Unwrap and " +
			"package path \"fmt\" function Errorf; covers aliased imports (e.g. stderrors \"errors\") " +
			"and rejects same-name methods/fields of other types by construction; sentinel/type/" +
			"wrapped-expression resolution is recorded only when the expression is exactly an " +
			"identifier or package-qualified selector resolving via Info.Uses (status resolved, with " +
			"pkgpath.Name identity, object kind, package/local scope and static type); every other " +
			"shape carries status dynamic (or spread for variadic spreads, arg_missing for a %w verb " +
			"without an argument) and is never guessed",
		AttributionModel: "file_class from the package clause and asserted against the compiled " +
			"variant exactly as in ZSB-E03: production files are walked only in their plain package " +
			"(PkgPath == ID, not \".test\"), internal test files in the \"path [path.test]\" variant, " +
			"external (package foo_test) files in the \"path_test [path.test]\" variant, each file " +
			"exactly once; package_under_test must be a loaded production package; " +
			"enclosing_declaration is the innermost top-level func/method (Recv.Method for methods, " +
			"\"\" + kind package_top_level outside every top-level function); for test files the " +
			"enclosing function additionally gets the mechanical Test/Benchmark/Fuzz/Example/helper " +
			"classification by name prefix only",
		FormatModel: "fmt.Errorf wrap buckets: \"w\" when the go/types constant value of the first " +
			"argument contains at least one %w verb; \"non_w\" when it is constant and contains none; " +
			"\"dynamic_format\" when the format argument is not a compile-time constant (never " +
			"classified as wrapping or non-wrapping); %w argument mapping uses a mechanical verb " +
			"scanner mirroring fmt argument consumption (%% none, other verbs one, '*' width/" +
			"precision one each before the verb's own argument, %[n] explicit indexing); non-%w " +
			"fmt.Errorf is separately counted and NEVER guessed as wrapping",
		NoJudgment: "pure navigation facts: no error-contract, correctness, quality, readiness or " +
			"ownership conclusions are drawn or implied",
	}
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = fmt.Sprintf("files whose header comment block contains a line matching "+
		"`^// Code generated .* DO NOT EDIT\\.$` (%d found)", in.GeneratedFiles)
	meta.Exclusions.NonWrappingFm = "fmt.Errorf calls with constant format strings containing no %w " +
		"verb are counted in their own bucket (fmt.Errorf(non_w)) and never guessed as wrapping; " +
		"non-constant formats are counted as fmt.Errorf(dynamic_format) and never classified either way"

	sum := summaryBlock{
		TaskID:                  in.TaskID,
		SourceBaseCommit:        in.SourceCommit,
		MailboxBaseCommit:       in.MailboxCommit,
		ObservationCount:        len(observations),
		OperationCounts:         opCounts,
		OperationByFileClass:    opByClass,
		FileClassCounts:         classCounts,
		ProductionFileCount:     prodFiles,
		InternalTestFileCount:   intFiles,
		ExternalTestFileCount:   extFiles,
		TargetResolutionCounts:  targetRes,
		WrappedExprStatusCounts: wrappedStatus,
		AsBaseKindCounts:        asKinds,
		AsTypeOwnerCounts:       asOwners,
		TargetScopeCounts:       targetScopes,
	}
	return meta, sum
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

func writeTSV(path string, observations []observation) error {
	var buf bytes.Buffer
	buf.WriteString("operation\twrap\tfile\tline\tcolumn\tfile_class\ttest_kind\tcompiled_package\tpackage_under_test\tenclosing_declaration\tenclosing_declaration_kind\tenclosing_test_function\terr_expr\ttarget_expr\ttarget_status\ttarget_resolved_object\ttarget_object_kind\ttarget_scope\tas_base_type\tas_base_kind\tas_resolved_type_object\tas_type_owner\tformat\twrapped_count\twrapped_statuses\twrapped_exprs\twrapped_resolved_objects\n")
	for _, o := range observations {
		var statuses, exprs, objects []string
		for _, w := range o.Wrapped {
			statuses = append(statuses, w.Status)
			exprs = append(exprs, w.Expr)
			objects = append(objects, w.ResolvedObject)
		}
		// Ragged rows: trailing empty fields are trimmed so the TSV carries
		// no trailing whitespace (same rule as ZSB-E10).
		row := fmt.Sprintf("%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s",
			o.Operation, o.Wrap, o.File, o.Line, o.Column, o.FileClass, o.TestKind, o.CompiledPackage,
			o.PackageUnderTest, o.EnclosingDeclaration, o.EnclosingDeclarationKind, o.EnclosingTestFunction,
			o.ErrExpr, o.TargetExpr, o.TargetStatus, o.TargetResolvedObject, o.TargetObjectKind, o.TargetScope,
			o.AsBaseType, o.AsBaseKind, o.AsResolvedTypeObject, o.AsTypeOwner,
			oneLine(o.Format), o.WrappedCount,
			strings.Join(statuses, ","), strings.Join(exprs, ","), strings.Join(objects, ","))
		buf.WriteString(strings.TrimRight(row, "\t"))
		buf.WriteByte('\n')
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// oneLine replaces tab/newline/carriage-return runs with single spaces so the
// text is safe for single-line TSV cells.
func oneLine(s string) string {
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return s
}

// offsetOf converts a token.Position (1-based byte line/column) to a byte
// offset in content by walking line starts.
func offsetOf(content string, p token.Position) int {
	if p.Line < 1 || p.Column < 1 {
		return -1
	}
	off := 0
	line := 1
	for line < p.Line {
		idx := strings.IndexByte(content[off:], '\n')
		if idx < 0 {
			return -1
		}
		off += idx + 1
		line++
	}
	off += p.Column - 1
	return off
}

// funcKindByName classifies a top-level test-file function mechanically by name
// prefix only (same rule as ZSB-E03).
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
// type-argument syntax.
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
