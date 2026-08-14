// Command ZSB-F09 builds an exact offline index of Go test resource-lifecycle
// helper usage: Test/Benchmark/Fuzz/helper enclosures and the resolved
// testing.T/B/F calls to Helper, Cleanup, TempDir, Setenv and Parallel, using
// ONE go/packages load with tests enabled and go/types OBJECT IDENTITY
// (Info.Selections / Info.Uses), never text/name matching.
//
// For every selector expression whose Sel names one of the five methods in a
// git-tracked *_test.go file of the frozen source base, the tool records:
//
//   - the enclosure: enclosing top-level function with a mechanical kind
//     (Test* => test, Benchmark* => benchmark, Fuzz* => fuzz, Example* =>
//     example, otherwise helper; package_top_level outside every top-level
//     function), whether the IMMEDIATE enclosing function is that top-level
//     function or a func literal, and whether that immediate func literal is
//     an argument of a `.Run(` call (subtest closure);
//   - the classification, resolved purely by go/types:
//     resolved            — the selection resolves to a method of
//     testing.T / *testing.T / testing.B / testing.F /
//     testing.TB (the testing package);
//     dynamic_receiver    — the selection resolves to a method of a
//     NON-testing interface (static dispatch target
//     unknown; never guessed whether it is a testing.T
//     at runtime);
//     non_testing_lookalike — the selection resolves to a concrete
//     non-testing type's method, a field, a package
//     member or other object with the same name;
//   - the receiver binding (identifier receiver resolving to the enclosing
//     function's parameter / method receiver / local var / package var / field,
//     or non-identifier receiver) and the receiver's static type;
//   - the callback/binding shape of the argument for Cleanup (func literal /
//     named func / method value / func variable / call result / conversion /
//     other, with the resolved target's declaration position when it is
//     inside the frozen checkout), plus the call's argument count.
//
// A second, INDEPENDENT import-aware AST pass (go/parser only, no type
// information) re-counts every selector of the five names per file and must
// reconcile exactly with the typed classification multiset, or the generator
// stops and writes no artifact.
//
// Provenance: the generator takes -source <checkout>, -source-commit <sha> and
// -mailbox-commit <sha> and BEFORE any analysis verifies the checkout is a git
// work tree whose HEAD exactly equals the declared source commit and whose
// working tree is clean. On any mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> \
//	         -out <test_lifecycle.json> [-tsv <test_lifecycle.tsv>] [-summary <summary.json>]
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
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

const generatorPath = "zcode_docs/tools/ZSB-F09"

// helperMethods is the frozen set of test resource-lifecycle helper methods in
// scope. helperMethodList is its deterministic iteration order.
var helperMethods = map[string]bool{
	"Helper":   true,
	"Cleanup":  true,
	"TempDir":  true,
	"Setenv":   true,
	"Parallel": true,
}

var helperMethodList = []string{"Cleanup", "Helper", "Parallel", "Setenv", "TempDir"}

// testingTypes are the named types of the standard testing package whose
// (pointer) receivers expose the five helper methods.
var testingTypes = map[string]bool{
	"T":  true,
	"B":  true,
	"F":  true,
	"TB": true,
	"PB": true,
	"M":  true,
}

const testingImportPath = "testing"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-f09:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory to analyze (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA the checkout HEAD must equal (required, mandatory)")
	mailboxCommit := flag.String("mailbox-commit", "", "mailbox base commit SHA recorded in the artifact meta (required, recorded verbatim)")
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

	// --- Test file set (authoritative tracked list from git at the verified
	// commit; content read from the clean checkout which the gate guarantees
	// equals the commit blobs).
	testFiles, err := inputFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}
	filesSHA, err := hashFiles(absSource, testFiles)
	if err != nil {
		return err
	}

	// --- ONE go/packages load with tests and go/types info.
	pkgs, err := loadPackages(absSource)
	if err != nil {
		return fmt.Errorf("load packages: %w", err)
	}

	// --- Verify every package and test variant loaded and type-checked
	// cleanly, and that the analyzed test-file multiset equals the inputs.
	prodPaths, err := verifyPackages(pkgs, modulePath, absSource, testFiles)
	if err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}

	// --- Build the site index (typed pass).
	idx, err := buildIndex(pkgs, modulePath, absSource, testFiles, filesSHA, prodPaths)
	if err != nil {
		return err
	}

	// --- Second pass: independent import-aware AST-only reconciliation.
	typedImports := make(map[string]bool, len(idx.TestFiles))
	for _, fs := range idx.TestFiles {
		typedImports[fs.File] = fs.ImportsTesting
	}
	if err := astReconcile(absSource, testFiles, idx.Sites, typedImports); err != nil {
		return fmt.Errorf("ast reconciliation: %w", err)
	}

	// --- Assemble meta.
	pkgPaths := make([]string, 0, len(prodPaths))
	for p := range prodPaths {
		pkgPaths = append(pkgPaths, p)
	}
	sort.Strings(pkgPaths)

	internalFiles, externalFiles := 0, 0
	for _, fs := range idx.TestFiles {
		if fs.TestKind == "internal" {
			internalFiles++
		} else {
			externalFiles++
		}
	}

	methodCounts := map[string]map[string]int{}
	for _, m := range helperMethodList {
		methodCounts[m] = map[string]int{"resolved": 0, "dynamic_receiver": 0, "non_testing_lookalike": 0, "total": 0}
	}
	classCounts := map[string]int{"resolved": 0, "dynamic_receiver": 0, "non_testing_lookalike": 0}
	formCounts := map[string]int{}
	bindingCounts := map[string]int{}
	callbackShapeCounts := map[string]int{}
	for _, s := range idx.Sites {
		methodCounts[s.Method][s.Classification]++
		methodCounts[s.Method]["total"]++
		classCounts[s.Classification]++
		formCounts[s.SiteForm]++
		bindingCounts[s.ReceiverBinding]++
		if s.Callback != nil {
			callbackShapeCounts[s.Callback.Shape]++
		}
	}
	enclosureKindCounts := map[string]int{}
	entrypointCounts := map[string]int{}
	for _, e := range idx.Enclosures {
		enclosureKindCounts[e.Kind]++
	}
	for _, fs := range idx.TestFiles {
		entrypointCounts["entrypoint_functions"] += fs.TestFunctionCount
	}

	meta := metaBlock{
		TaskID:                    "ZSB-F09",
		SourceBaseCommit:          strings.TrimSpace(*sourceCommit),
		MailboxBaseCommit:         strings.TrimSpace(*mailboxCommit),
		ModulePath:                modulePath,
		GoDirective:               goDirective,
		Generator:                 generatorPath,
		TestGoFileCount:           len(testFiles),
		TestGoFilesSHA256:         filesSHA.Aggregate,
		GoModSHA256:               sha256Hex(modContent),
		GoSumSHA256:               sha256Hex(sumContent),
		InternalTestFileCount:     internalFiles,
		ExternalTestFileCount:     externalFiles,
		PackageCount:              len(pkgPaths),
		Packages:                  pkgPaths,
		EnclosureCount:            len(idx.Enclosures),
		EnclosureKindCounts:       enclosureKindCounts,
		TestEntrypointCount:       entrypointCounts["entrypoint_functions"],
		SiteCount:                 len(idx.Sites),
		ClassificationCounts:      classCounts,
		MethodCounts:              methodCounts,
		SiteFormCounts:            formCounts,
		ReceiverBindingCounts:     bindingCounts,
		CallbackShapeCounts:       callbackShapeCounts,
		LookalikeDeclarationCount: len(idx.LookalikeDeclarations),
		HelperMethodScope: "the five testing.T/B resource-lifecycle helpers Helper, Cleanup, " +
			"TempDir, Setenv, Parallel; any selector expression with that Sel name in a " +
			"tracked *_test.go file is a candidate site (call, method value or other " +
			"reference); no other method names are in scope",
		ClassificationModel: "go/types object identity inside ONE packages.Load with Tests " +
			"enabled: resolved = Info.Selections resolves the selector to a method whose " +
			"receiver base named type is declared in package testing (T, B, F, TB, PB, M), " +
			"recorded in testing_receiver; dynamic_receiver = the selection resolves to a " +
			"method of a NON-testing interface (static receiver is that interface; the " +
			"runtime target is unknown and never guessed); non_testing_lookalike = the " +
			"selection resolves to a concrete non-testing type's method, a field, a " +
			"package member or another same-named object (recorded in lookalike_kind / " +
			"lookalike_object); a selector that neither resolves nor names a package " +
			"member is a hard stop (ambiguous receiver identity), never guessed",
		EnclosureModel: "enclosing_function is the innermost top-level function declaration " +
			"of the test file containing the site, classified only by name prefix: Test* " +
			"=> test, Benchmark* => benchmark, Fuzz* => fuzz, Example* => example, " +
			"otherwise helper (\"\" + package_top_level outside every top-level function); " +
			"immediate_function_kind reports whether the site's immediate enclosing " +
			"function is that top-level function (top_level) or a func literal " +
			"(func_literal); subtest_closure is true iff the immediate enclosing func " +
			"literal is a direct argument of a call whose Fun is a selector named Run; " +
			"no signature, call-graph or name-similarity inference is used",
		BindingModel: "receiver_binding is resolved by go/types object identity: parameter " +
			"(the receiver identifier is a parameter of the immediately enclosing " +
			"function, with its 0-based position), method_receiver (a method's receiver " +
			"parameter), local_var, package_var, field, non_identifier (selector/call/... " +
			"receiver expression) or other; for Cleanup calls the argument binding shape " +
			"is func_literal, named_func, method_value, func_variable, call_result, " +
			"conversion, generic_instantiation or other, with the resolved target's " +
			"declaration position when it lies inside the frozen checkout; arg_count is " +
			"recorded for every call site",
		ReconciliationModel: "an independent import-aware AST pass (go/parser only, no type " +
			"information) re-enumerates every selector expression with one of the five Sel " +
			"names in the tracked test files and re-resolves each file's import list " +
			"(whether the testing package is imported must agree with the typed pass); the " +
			"pass must classify every site present in the typed pass (resolved + " +
			"dynamic_receiver + non_testing_lookalike == AST multiset, per file and in " +
			"total) or the generator stops and writes no artifact",
		Determinism: "all arrays explicitly sorted (sites by file, line, column, method, " +
			"classification, site_form; enclosures by file, name; test_files by file; " +
			"lookalike_declarations by file, line, column, name); maps are key-sorted by " +
			"encoding/json; no timestamps, host paths, absolute paths or environment " +
			"ordering appear in any artifact; paths are repo-relative",
	}
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.NonTest = "production (non-_test.go) files: sites are emitted only for " +
		"tracked *_test.go files; the five method names are additionally surveyed in test " +
		"files only for declared lookalike types (lookalike_declarations)"

	artifact := artifactBlock{Meta: meta, Sites: idx.Sites, Enclosures: idx.Enclosures,
		TestFiles: idx.TestFiles, LookalikeDeclarations: idx.LookalikeDeclarations}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, idx.Sites); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	if *summary != "" {
		sum := summaryBlock{
			TaskID:                    meta.TaskID,
			SourceBaseCommit:          meta.SourceBaseCommit,
			MailboxBaseCommit:         meta.MailboxBaseCommit,
			TestGoFileCount:           meta.TestGoFileCount,
			TestGoFilesSHA256:         meta.TestGoFilesSHA256,
			GoModSHA256:               meta.GoModSHA256,
			GoSumSHA256:               meta.GoSumSHA256,
			EnclosureCount:            meta.EnclosureCount,
			EnclosureKindCounts:       meta.EnclosureKindCounts,
			TestEntrypointCount:       meta.TestEntrypointCount,
			SiteCount:                 meta.SiteCount,
			ClassificationCounts:      meta.ClassificationCounts,
			MethodCounts:              meta.MethodCounts,
			SiteFormCounts:            meta.SiteFormCounts,
			ReceiverBindingCounts:     meta.ReceiverBindingCounts,
			CallbackShapeCounts:       meta.CallbackShapeCounts,
			LookalikeDeclarationCount: meta.LookalikeDeclarationCount,
		}
		if err := writeJSON(*summary, sum); err != nil {
			return fmt.Errorf("write summary: %w", err)
		}
	}

	fmt.Printf("zsb-f09: %d test files (%d internal, %d external), %d enclosures, %d sites "+
		"(resolved %d, dynamic_receiver %d, non_testing_lookalike %d), %d lookalike declarations -> %s (sha256 %s)\n",
		len(testFiles), internalFiles, externalFiles, len(idx.Enclosures), len(idx.Sites),
		classCounts["resolved"], classCounts["dynamic_receiver"], classCounts["non_testing_lookalike"],
		len(idx.LookalikeDeclarations), *out, jsonSum)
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

// inputFiles enumerates git-tracked *_test.go files at the verified commit,
// excluding vendor/ and the sidecar (zcode_docs/). Paths are repo-relative and
// sorted.
func inputFiles(repo, commit, absSource string) ([]string, error) {
	out, err := gitText(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, fmt.Errorf("ls-tree: %w", err)
	}
	var tests []string
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" || !strings.HasSuffix(p, "_test.go") {
			continue
		}
		if strings.HasPrefix(p, "vendor/") || strings.HasPrefix(p, "zcode_docs/") {
			continue
		}
		tests = append(tests, p)
	}
	sort.Strings(tests)
	if len(tests) == 0 {
		return nil, fmt.Errorf("no tracked *_test.go inputs found at %s — stop, no artifact", commit)
	}
	for _, p := range tests {
		if _, err := os.Stat(filepath.Join(absSource, filepath.FromSlash(p))); err != nil {
			return nil, fmt.Errorf("missing input %s: %w — stop, no artifact", p, err)
		}
	}
	return tests, nil
}

// fileHashes maps repo-relative path -> per-file sha256, plus the aggregate
// sha256 over the concatenation of "relpath\n<file-content-sha256>\n" for
// every file (sorted).
type fileHashes struct {
	PerFile   map[string]string
	Aggregate string
}

func hashFiles(absSource string, files []string) (fileHashes, error) {
	var buf bytes.Buffer
	per := make(map[string]string, len(files))
	for _, p := range files {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return fileHashes{}, fmt.Errorf("read %s: %w", p, err)
		}
		h := sha256Hex(content)
		per[p] = h
		buf.WriteString(p)
		buf.WriteByte('\n')
		buf.WriteString(h)
		buf.WriteByte('\n')
	}
	return fileHashes{PerFile: per, Aggregate: sha256Hex(buf.Bytes())}, nil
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
// type-checked cleanly, (2) every test file's package under test is present as
// a plain (non-variant) XUI package, and (3) the union of type-checked
// *_test.go syntax files equals the input test file set with each file
// appearing exactly once. Returns the set of plain production package paths.
func verifyPackages(pkgs []*packages.Package, modulePath, absSource string, testFiles []string) (map[string]bool, error) {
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

	// 2. Plain (non-variant) packages: ID == PkgPath, not the synthesized test
	// main ("<path>.test").
	prodPaths := map[string]bool{}
	for _, p := range pkgs {
		if !isXUI(p.PkgPath, modulePath) {
			continue
		}
		if p.ID == p.PkgPath && !strings.HasSuffix(p.PkgPath, ".test") {
			prodPaths[p.PkgPath] = true
		}
	}

	// 3. Every input test file must be type-checked exactly once in exactly one
	// loaded package/variant.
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

// ----------------------------- Index building -----------------------------

type site struct {
	Method                string    `json:"method"`
	Classification        string    `json:"classification"`
	SiteForm              string    `json:"site_form"`
	File                  string    `json:"file"`
	Line                  int       `json:"line"`
	Column                int       `json:"column"`
	TestKind              string    `json:"test_kind"`
	TestPackage           string    `json:"test_package"`
	PackageUnderTest      string    `json:"package_under_test"`
	EnclosingFunction     string    `json:"enclosing_function"`
	EnclosingFunctionKind string    `json:"enclosing_function_kind"`
	ImmediateFunctionKind string    `json:"immediate_function_kind"`
	SubtestClosure        bool      `json:"subtest_closure"`
	ReceiverExprKind      string    `json:"receiver_expr_kind"`
	ReceiverStaticType    string    `json:"receiver_static_type,omitempty"`
	ReceiverBinding       string    `json:"receiver_binding"`
	ReceiverBindingDetail string    `json:"receiver_binding_detail,omitempty"`
	TestingReceiver       string    `json:"testing_receiver,omitempty"`
	LookalikeKind         string    `json:"lookalike_kind,omitempty"`
	LookalikeObject       string    `json:"lookalike_object,omitempty"`
	ArgCount              int       `json:"arg_count"`
	Callback              *callback `json:"callback,omitempty"`
}

type callback struct {
	Shape      string `json:"shape"`
	Name       string `json:"name,omitempty"`
	Object     string `json:"object,omitempty"`
	DeclFile   string `json:"decl_file,omitempty"`
	DeclLine   int    `json:"decl_line,omitempty"`
	DeclColumn int    `json:"decl_column,omitempty"`
}

type enclosure struct {
	File                     string         `json:"file"`
	Name                     string         `json:"name"`
	Kind                     string         `json:"kind"`
	Line                     int            `json:"line"`
	Column                   int            `json:"column"`
	HasTestingParam          bool           `json:"has_testing_param"`
	TestingParamName         string         `json:"testing_param_name,omitempty"`
	TestingParamType         string         `json:"testing_param_type,omitempty"`
	SiteCount                int            `json:"site_count"`
	ResolvedCount            int            `json:"resolved_count"`
	DynamicReceiverCount     int            `json:"dynamic_receiver_count"`
	NonTestingLookalikeCount int            `json:"non_testing_lookalike_count"`
	ByMethod                 map[string]int `json:"by_method"`
}

type testFileSummary struct {
	File                     string         `json:"file"`
	Sha256                   string         `json:"sha256"`
	TestKind                 string         `json:"test_kind"`
	TestPackage              string         `json:"test_package"`
	PackageUnderTest         string         `json:"package_under_test"`
	ImportsTesting           bool           `json:"imports_testing"`
	TestFunctionCount        int            `json:"test_function_count"`
	SiteCount                int            `json:"site_count"`
	ResolvedCount            int            `json:"resolved_count"`
	DynamicReceiverCount     int            `json:"dynamic_receiver_count"`
	NonTestingLookalikeCount int            `json:"non_testing_lookalike_count"`
	ByMethod                 map[string]int `json:"by_method"`
}

type lookalikeDecl struct {
	File                string `json:"file"`
	Line                int    `json:"line"`
	Column              int    `json:"column"`
	Kind                string `json:"kind"` // interface_method | concrete_method
	ReceiverType        string `json:"receiver_type"`
	ReceiverTypeIsLocal bool   `json:"receiver_type_is_local"`
	Name                string `json:"name"`
	TestKind            string `json:"test_kind"`
	TestPackage         string `json:"test_package"`
	PackageUnderTest    string `json:"package_under_test"`
}

type index struct {
	Sites                 []site
	Enclosures            []enclosure
	TestFiles             []testFileSummary
	LookalikeDeclarations []lookalikeDecl
}

type fnSpan struct {
	decl *ast.FuncDecl
	name string
}

func buildIndex(pkgs []*packages.Package, modulePath, absSource string, testFiles []string,
	filesSHA fileHashes, prodPaths map[string]bool) (*index, error) {

	inSource := func(absFile string) (string, bool) {
		rel := relOr(absSource, absFile)
		if strings.HasPrefix(rel, "../") {
			return rel, false
		}
		return rel, true
	}

	var sites []site
	fileSummaries := map[string]*testFileSummary{}
	encRecs := map[string]*enclosure{}
	var lookalikes []lookalikeDecl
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
				return nil, fmt.Errorf("test file walked twice: %s", rel)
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
				return nil, fmt.Errorf(
					"test file %s: package under test %q (variant PkgPath %q) is not a loaded production package — stop, no artifact",
					rel, put, p.PkgPath)
			}

			importsTesting := false
			for _, imp := range file.Imports {
				if importPath(imp.Path.Value) == testingImportPath {
					importsTesting = true
				}
			}

			// Enclosing top-level function spans for this file.
			var spans []fnSpan
			testFnCount := 0
			for _, d := range file.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok {
					spans = append(spans, fnSpan{decl: fd, name: fd.Name.Name})
					if k := funcKindByName(fd.Name.Name); k == "test" || k == "benchmark" || k == "fuzz" || k == "example" {
						testFnCount++
					}
				}
			}

			sum := &testFileSummary{
				File:              rel,
				Sha256:            filesSHA.PerFile[rel],
				TestKind:          testKind,
				TestPackage:       p.PkgPath,
				PackageUnderTest:  put,
				ImportsTesting:    importsTesting,
				TestFunctionCount: testFnCount,
				ByMethod:          map[string]int{},
			}
			fileSummaries[rel] = sum

			// Func literals that are direct arguments of a `.Run(` call
			// (mechanical subtest-closure fact).
			runClosures := map[*ast.FuncLit]bool{}
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Run" {
					for _, a := range call.Args {
						if fl, ok := a.(*ast.FuncLit); ok {
							runClosures[fl] = true
						}
					}
				}
				return true
			})

			w := &siteWalker{
				info:        info,
				fset:        fset,
				absSource:   absSource,
				relFile:     rel,
				testKind:    testKind,
				testPkg:     p.PkgPath,
				put:         put,
				spans:       spans,
				runClosures: runClosures,
				onSite: func(s site) {
					sites = append(sites, s)
					sum.SiteCount++
					switch s.Classification {
					case "resolved":
						sum.ResolvedCount++
					case "dynamic_receiver":
						sum.DynamicReceiverCount++
					case "non_testing_lookalike":
						sum.NonTestingLookalikeCount++
					}
					sum.ByMethod[s.Method]++

					// Enclosure aggregation (top-level function containing the site).
					if s.EnclosingFunction == "" || s.EnclosingFunctionKind == "package_top_level" {
						return
					}
					key := s.File + "|" + s.EnclosingFunction
					rec, ok := encRecs[key]
					if !ok {
						var fd *ast.FuncDecl
						for _, sp := range spans {
							if sp.name == s.EnclosingFunction {
								fd = sp.decl
								break
							}
						}
						if fd == nil {
							return
						}
						pos := fset.Position(fd.Name.Pos())
						hasParam, pName, pType := testingParam(fd, info)
						rec = &enclosure{
							File:             s.File,
							Name:             fd.Name.Name,
							Kind:             funcKindByName(fd.Name.Name),
							Line:             pos.Line,
							Column:           pos.Column,
							HasTestingParam:  hasParam,
							TestingParamName: pName,
							TestingParamType: pType,
							ByMethod:         map[string]int{},
						}
						encRecs[key] = rec
					}
					rec.SiteCount++
					switch s.Classification {
					case "resolved":
						rec.ResolvedCount++
					case "dynamic_receiver":
						rec.DynamicReceiverCount++
					case "non_testing_lookalike":
						rec.NonTestingLookalikeCount++
					}
					rec.ByMethod[s.Method]++
				},
			}
			ast.Walk(w, file)
			if w.err != nil {
				return nil, w.err
			}

			// Declared lookalike types in this test file: types declaring one of
			// the five method names (non-testing receivers).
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
					obj := info.Defs[ts.Name]
					if obj == nil {
						continue
					}
					named, ok := obj.Type().(*types.Named)
					if !ok {
						continue
					}
					kind := "concrete_method"
					var methods []*types.Func
					if ifc, ok := named.Underlying().(*types.Interface); ok {
						kind = "interface_method"
						for i := 0; i < ifc.NumMethods(); i++ {
							methods = append(methods, ifc.Method(i))
						}
					} else {
						for i := 0; i < named.NumMethods(); i++ {
							methods = append(methods, named.Method(i))
						}
					}
					for _, m := range methods {
						if !helperMethods[m.Name()] {
							continue
						}
						pos := fset.Position(named.Obj().Pos())
						lookalikes = append(lookalikes, lookalikeDecl{
							File:                rel,
							Line:                pos.Line,
							Column:              pos.Column,
							Kind:                kind,
							ReceiverType:        named.Obj().Name(),
							ReceiverTypeIsLocal: true,
							Name:                m.Name(),
							TestKind:            testKind,
							TestPackage:         p.PkgPath,
							PackageUnderTest:    put,
						})
					}
				}
			}
		}
	}

	// Reconcile the walk: every input test file must have been walked.
	if len(walked) != len(testFiles) {
		return nil, fmt.Errorf("walked %d test files, input set has %d — stop, no artifact", len(walked), len(testFiles))
	}

	// Deterministic sorting.
	sort.SliceStable(sites, func(i, j int) bool {
		a, b := sites[i], sites[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		if a.Column != b.Column {
			return a.Column < b.Column
		}
		if a.Method != b.Method {
			return a.Method < b.Method
		}
		if a.Classification != b.Classification {
			return a.Classification < b.Classification
		}
		return a.SiteForm < b.SiteForm
	})

	encs := make([]enclosure, 0, len(encRecs))
	for _, rec := range encRecs {
		encs = append(encs, *rec)
	}
	sort.SliceStable(encs, func(i, j int) bool {
		if encs[i].File != encs[j].File {
			return encs[i].File < encs[j].File
		}
		return encs[i].Name < encs[j].Name
	})

	sums := make([]testFileSummary, 0, len(fileSummaries))
	for _, fs := range fileSummaries {
		sums = append(sums, *fs)
	}
	sort.SliceStable(sums, func(i, j int) bool { return sums[i].File < sums[j].File })

	sort.SliceStable(lookalikes, func(i, j int) bool {
		if lookalikes[i].File != lookalikes[j].File {
			return lookalikes[i].File < lookalikes[j].File
		}
		if lookalikes[i].Line != lookalikes[j].Line {
			return lookalikes[i].Line < lookalikes[j].Line
		}
		if lookalikes[i].Column != lookalikes[j].Column {
			return lookalikes[i].Column < lookalikes[j].Column
		}
		return lookalikes[i].Name < lookalikes[j].Name
	})

	// Count reconciliation: per-file and per-enclosure views must agree.
	sumFileSites := 0
	for _, fs := range sums {
		sumFileSites += fs.SiteCount
	}
	if sumFileSites != len(sites) {
		return nil, fmt.Errorf("count reconciliation failed: per-file sites %d != total sites %d — stop, no artifact",
			sumFileSites, len(sites))
	}
	sumEncSites := 0
	for _, e := range encs {
		sumEncSites += e.SiteCount
	}
	pkgTopLevel := 0
	for _, s := range sites {
		if s.EnclosingFunctionKind == "package_top_level" {
			pkgTopLevel++
		}
	}
	if sumEncSites+pkgTopLevel != len(sites) {
		return nil, fmt.Errorf("count reconciliation failed: enclosure sites %d + package_top_level %d != total %d — stop, no artifact",
			sumEncSites, pkgTopLevel, len(sites))
	}

	return &index{Sites: sites, Enclosures: encs, TestFiles: sums, LookalikeDeclarations: lookalikes}, nil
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

// importPath unquotes a Go import path literal.
func importPath(lit string) string {
	return strings.Trim(lit, `"`)
}

// testingParam reports whether fd has a parameter whose base named type is one
// of the testing package's T/B/F/TB/PB/M types, with its name and type string.
func testingParam(fd *ast.FuncDecl, info *types.Info) (bool, string, string) {
	if fd.Type == nil || fd.Type.Params == nil {
		return false, "", ""
	}
	for _, field := range fd.Type.Params.List {
		typ := info.TypeOf(field.Type)
		if typ == nil {
			continue
		}
		if !isTestingType(typ) {
			continue
		}
		for _, name := range field.Names {
			return true, name.Name, typ.String()
		}
	}
	return false, "", ""
}

// isTestingType reports whether typ (or its pointer base) is a named type
// declared in package testing with a name in testingTypes.
func isTestingType(typ types.Type) bool {
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	named, ok := typ.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Pkg().Path() == testingImportPath && testingTypes[obj.Name()]
}

// baseNamedType strips pointer aliases and returns the underlying named type.
func baseNamedType(typ types.Type) *types.Named {
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	for {
		named, ok := typ.(*types.Named)
		if !ok {
			return nil
		}
		under := named.Underlying()
		if _, isPtrToNamed := under.(*types.Pointer); isPtrToNamed {
			// named type whose underlying is a pointer to another named type
			if inner, ok := under.(*types.Pointer).Elem().(*types.Named); ok {
				typ = inner
				continue
			}
		}
		return named
	}
}

// siteWalker walks a test file AST keeping an ancestor stack; for every
// selector expression naming one of the five helper methods it emits a site.
type siteWalker struct {
	info        *types.Info
	fset        *token.FileSet
	absSource   string
	relFile     string
	testKind    string
	testPkg     string
	put         string
	spans       []fnSpan
	runClosures map[*ast.FuncLit]bool
	stack       []ast.Node
	err         error
	onSite      func(site)
}

func (w *siteWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	if sel, ok := node.(*ast.SelectorExpr); ok && helperMethods[sel.Sel.Name] {
		if w.err != nil {
			return nil
		}
		s, ok := w.record(sel)
		if !ok {
			pos := w.fset.Position(sel.Sel.Pos())
			w.err = fmt.Errorf("ambiguous receiver identity at %s:%d:%d (%s) — stop, no artifact",
				w.relFile, pos.Line, pos.Column, sel.Sel.Name)
			return nil
		}
		w.onSite(s)
	}
	w.stack = append(w.stack, node)
	return w
}

// record classifies one helper-method selector expression. The second result
// is false only if the selector cannot be classified at all, which is a hard
// stop handled by the caller via panic-free error return upstream.
func (w *siteWalker) record(sel *ast.SelectorExpr) (site, bool) {
	pos := w.fset.Position(sel.Sel.Pos())

	var parent ast.Node
	if n := len(w.stack); n >= 1 {
		parent = w.stack[n-1]
	}

	s := site{
		Method:           sel.Sel.Name,
		File:             w.relFile,
		Line:             pos.Line,
		Column:           pos.Column,
		TestKind:         w.testKind,
		TestPackage:      w.testPkg,
		PackageUnderTest: w.put,
		ReceiverExprKind: exprKind(sel.X),
	}

	// Site form: direct call vs non-call reference (method value / field).
	if call, ok := parent.(*ast.CallExpr); ok && call.Fun == sel {
		s.SiteForm = "call"
		s.ArgCount = len(call.Args)
		if sel.Sel.Name == "Cleanup" && len(call.Args) >= 1 {
			s.Callback = classifyCallback(call.Args[0], w.info, w.fset, w.absSource)
		}
	} else {
		s.SiteForm = "value"
	}

	// Enclosure: innermost top-level function of the file containing the site.
	s.EnclosingFunction, s.EnclosingFunctionKind = "", "package_top_level"
	for _, sp := range w.spans {
		if sp.decl.Pos() <= sel.Sel.Pos() && sel.Sel.Pos() <= sp.decl.End() {
			s.EnclosingFunction, s.EnclosingFunctionKind = sp.name, funcKindByName(sp.name)
			break
		}
	}

	// Immediate enclosing function: top-level declaration or func literal.
	s.ImmediateFunctionKind = "package_top_level"
	var nearestFn ast.Node
	for i := len(w.stack) - 1; i >= 0; i-- {
		switch w.stack[i].(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			nearestFn = w.stack[i]
		}
		if nearestFn != nil {
			break
		}
	}
	if nearestFn != nil {
		if fl, ok := nearestFn.(*ast.FuncLit); ok {
			s.ImmediateFunctionKind = "func_literal"
			s.SubtestClosure = w.runClosures[fl]
		} else {
			s.ImmediateFunctionKind = "top_level"
		}
	}

	// Receiver static type and binding.
	if tv, ok := w.info.Types[sel.X]; ok && tv.Type != nil {
		s.ReceiverStaticType = tv.Type.String()
	}
	s.ReceiverBinding, s.ReceiverBindingDetail = w.receiverBinding(sel.X, nearestFn)

	// Classification by go/types object identity.
	selection, ok := w.info.Selections[sel]
	if !ok {
		// Not a field/method selection: qualified identifier (package member) or
		// unresolvable — both are explicit facts, never guesses.
		if id, ok := sel.X.(*ast.Ident); ok {
			if obj := w.info.Uses[id]; obj != nil {
				if _, isPkg := obj.(*types.PkgName); isPkg {
					member := w.info.Uses[sel.Sel]
					s.Classification = "non_testing_lookalike"
					s.LookalikeKind = "package_member"
					if member != nil {
						s.LookalikeObject = member.String()
					} else {
						s.LookalikeObject = "unknown package member"
					}
					return s, true
				}
			}
		}
		// Ambiguous receiver identity: hard stop (never guess).
		return s, false
	}

	recv := selection.Recv()
	obj := selection.Obj()
	base := baseNamedType(recv)
	switch {
	case base != nil && isTestingType(base):
		s.Classification = "resolved"
		s.TestingReceiver = recv.String()
	case isNonTestingInterface(recv):
		s.Classification = "dynamic_receiver"
		s.LookalikeKind = "interface_method"
		s.LookalikeObject = obj.String() + " (interface " + recv.String() + "; runtime target unknown)"
	default:
		s.Classification = "non_testing_lookalike"
		switch selection.Kind() {
		case types.FieldVal:
			s.LookalikeKind = "field"
		case types.MethodExpr:
			s.LookalikeKind = "method_expression"
		default:
			s.LookalikeKind = "concrete_method"
		}
		s.LookalikeObject = obj.String() + " (receiver " + recv.String() + ")"
	}
	return s, true
}

// isNonTestingInterface reports whether typ (or its pointer base) is an
// interface NOT declared in the testing package.
func isNonTestingInterface(typ types.Type) bool {
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	if named, ok := typ.(*types.Named); ok {
		if isTestingType(named) {
			return false
		}
		_, isIface := named.Underlying().(*types.Interface)
		return isIface
	}
	_, isIface := typ.(*types.Interface)
	return isIface
}

// receiverBinding resolves how the testing-receiver value reaches the site, by
// go/types object identity only.
func (w *siteWalker) receiverBinding(recv ast.Expr, nearestFn ast.Node) (kind, detail string) {
	id, ok := recv.(*ast.Ident)
	if !ok {
		return "non_identifier", ""
	}
	obj := w.info.Uses[id]
	if obj == nil {
		obj = w.info.Defs[id]
	}
	if obj == nil {
		return "unknown", ""
	}
	v, ok := obj.(*types.Var)
	if !ok {
		return "other", obj.String()
	}
	// Parameter (or method receiver) of the immediately enclosing function?
	if nearestFn != nil {
		var fields []*ast.Field
		owner := ""
		switch fn := nearestFn.(type) {
		case *ast.FuncDecl:
			owner = fn.Name.Name
			if fn.Recv != nil {
				fields = append(fields, fn.Recv.List...)
			}
			if fn.Type != nil && fn.Type.Params != nil {
				fields = append(fields, fn.Type.Params.List...)
			}
		case *ast.FuncLit:
			owner = "<func literal>"
			if fn.Type != nil && fn.Type.Params != nil {
				fields = append(fields, fn.Type.Params.List...)
			}
		}
		idx := 0
		for _, f := range fields {
			for _, name := range f.Names {
				if name.Pos() == v.Pos() {
					kind := "parameter"
					if fn, isDecl := nearestFn.(*ast.FuncDecl); isDecl && fn.Recv != nil {
						for _, rf := range fn.Recv.List {
							for _, rn := range rf.Names {
								if rn.Pos() == v.Pos() {
									kind = "method_receiver"
								}
							}
						}
					}
					return kind, fmt.Sprintf("%s of %s (position %d)", name.Name, owner, idx)
				}
				idx++
			}
		}
	}
	if v.IsField() {
		return "field", v.Name()
	}
	// Package-level var vs function-local var: package-scope variables have the
	// package scope as their parent (its own parent is nil); any other variable
	// defined inside the nearest enclosing function's span is a local var,
	// otherwise it is captured from an enclosing function.
	if v.Parent() != nil && v.Parent().Parent() == nil {
		return "package_var", v.Name()
	}
	if nearestFn != nil && v.Pos() != token.NoPos && nearestFn.Pos() <= v.Pos() && v.Pos() <= nearestFn.End() {
		return "local_var", fmt.Sprintf("%s (defined at %s)", v.Name(), w.posString(v.Pos()))
	}
	return "local_var", fmt.Sprintf("%s (defined at %s, captured)", v.Name(), w.posString(v.Pos()))
}

func (w *siteWalker) posString(p token.Pos) string {
	pos := w.fset.Position(p)
	rel := relOr(w.absSource, pos.Filename)
	return fmt.Sprintf("%s:%d:%d", rel, pos.Line, pos.Column)
}

// classifyCallback records the binding shape of a Cleanup argument.
func classifyCallback(arg ast.Expr, info *types.Info, fset *token.FileSet, absSource string) *callback {
	cb := &callback{}
	switch a := arg.(type) {
	case *ast.ParenExpr:
		return classifyCallback(a.X, info, fset, absSource)
	case *ast.FuncLit:
		cb.Shape = "func_literal"
		pos := fset.Position(a.Pos())
		cb.DeclFile, cb.DeclLine, cb.DeclColumn = relOr(absSource, pos.Filename), pos.Line, pos.Column
		return cb
	case *ast.Ident:
		obj := info.Uses[a]
		if obj == nil {
			obj = info.Defs[a]
		}
		if obj == nil {
			cb.Shape = "other"
			cb.Name = a.Name
			return cb
		}
		switch o := obj.(type) {
		case *types.Func:
			cb.Shape = "named_func"
			cb.Name = a.Name
			cb.Object = o.String()
			setDecl(cb, o.Pos(), fset, absSource)
			return cb
		case *types.Var:
			cb.Shape = "func_variable"
			cb.Name = a.Name
			cb.Object = o.String()
			setDecl(cb, o.Pos(), fset, absSource)
			return cb
		default:
			cb.Shape = "other"
			cb.Name = a.Name
			cb.Object = obj.String()
			return cb
		}
	case *ast.SelectorExpr:
		if sel, ok := info.Selections[a]; ok {
			cb.Shape = "method_value"
			cb.Name = exprText(a)
			cb.Object = sel.Obj().String() + " (receiver " + sel.Recv().String() + ")"
			setDecl(cb, sel.Obj().Pos(), fset, absSource)
			return cb
		}
		if id, ok := a.X.(*ast.Ident); ok {
			if obj := info.Uses[id]; obj != nil {
				if _, isPkg := obj.(*types.PkgName); isPkg {
					cb.Shape = "named_func"
					cb.Name = exprText(a)
					if member := info.Uses[a.Sel]; member != nil {
						cb.Object = member.String()
						setDecl(cb, member.Pos(), fset, absSource)
					}
					return cb
				}
			}
		}
		cb.Shape = "other"
		cb.Name = exprText(a)
		return cb
	case *ast.CallExpr:
		if isConversion(a, info) {
			cb.Shape = "conversion"
		} else {
			cb.Shape = "call_result"
		}
		cb.Name = exprText(a)
		return cb
	default:
		if isConversion(arg, info) {
			cb.Shape = "conversion"
		} else if _, ok := arg.(*ast.IndexExpr); ok {
			cb.Shape = "generic_instantiation"
		} else if _, ok := arg.(*ast.IndexListExpr); ok {
			cb.Shape = "generic_instantiation"
		} else {
			cb.Shape = "other"
		}
		cb.Name = exprText(arg)
		return cb
	}
}

// isConversion reports whether e is a type conversion T(x) (the function
// position resolves to a TypeName), distinguishing it from an ordinary call
// whose result is the bound callback.
func isConversion(e ast.Expr, info *types.Info) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	if id, ok := call.Fun.(*ast.Ident); ok {
		if obj := info.Uses[id]; obj != nil {
			if _, isType := obj.(*types.TypeName); isType {
				return true
			}
		}
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if obj := info.Uses[sel.Sel]; obj != nil {
			if _, isType := obj.(*types.TypeName); isType {
				return true
			}
		}
	}
	return false
}

// setDecl fills the declaration position when it lies inside the frozen
// checkout (repo-relative); outside positions are left empty and only the
// object string is recorded.
func setDecl(cb *callback, p token.Pos, fset *token.FileSet, absSource string) {
	if p == token.NoPos {
		return
	}
	pos := fset.Position(p)
	rel := relOr(absSource, pos.Filename)
	if strings.HasPrefix(rel, "../") {
		return
	}
	cb.DeclFile, cb.DeclLine, cb.DeclColumn = rel, pos.Line, pos.Column
}

// exprKind maps a receiver expression AST node to a small deterministic kind.
func exprKind(e ast.Expr) string {
	switch e.(type) {
	case *ast.Ident:
		return "identifier"
	case *ast.SelectorExpr:
		return "selector"
	case *ast.CallExpr:
		return "call"
	case *ast.IndexExpr:
		return "index"
	case *ast.IndexListExpr:
		return "index"
	case *ast.TypeAssertExpr:
		return "type_assertion"
	case *ast.CompositeLit:
		return "composite_literal"
	case *ast.UnaryExpr:
		return "unary"
	case *ast.ParenExpr:
		return "paren"
	case *ast.StarExpr:
		return "star"
	default:
		return "other"
	}
}

// exprText renders a short normalized source form for an expression via
// go/printer (bounded), so no raw file bytes or tabs leak into artifacts.
func exprText(e ast.Expr) string {
	const max = 80
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, token.NewFileSet(), e); err != nil {
		return ""
	}
	s := buf.String()
	if len(s) > max {
		s = s[:max] + "..."
	}
	return s
}

// ------------------- Second pass: independent AST reconciliation -------------------

// astKey identifies one candidate site syntactically.
type astKey struct {
	file   string
	line   int
	column int
	method string
}

// astReconcile re-parses every input test file with go/parser ONLY (no type
// information), collects every selector expression whose Sel names one of the
// five helper methods, resolves each file's import list import-aware (whether
// the "testing" package is imported must agree with the typed pass), and
// requires the resulting multiset to equal the typed pass's site multiset
// (every AST site classified exactly once as resolved, dynamic_receiver or
// non_testing_lookalike).
func astReconcile(absSource string, testFiles []string, sites []site, typedImports map[string]bool) error {
	fset := token.NewFileSet()
	want := map[astKey]int{}
	for _, s := range sites {
		want[astKey{s.File, s.Line, s.Column, s.Method}]++
	}
	got := map[astKey]int{}
	for _, rel := range testFiles {
		path := filepath.Join(absSource, filepath.FromSlash(rel))
		parsed, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("parse %s: %w — stop, no artifact", rel, err)
		}
		importsTesting := false
		for _, imp := range parsed.Imports {
			if importPath(imp.Path.Value) == testingImportPath {
				importsTesting = true
			}
		}
		if importsTesting != typedImports[rel] {
			return fmt.Errorf("import-aware mismatch for %s: AST pass imports_testing=%t != typed pass %t — stop, no artifact",
				rel, importsTesting, typedImports[rel])
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && helperMethods[sel.Sel.Name] {
				pos := fset.Position(sel.Sel.Pos())
				got[astKey{rel, pos.Line, pos.Column, sel.Sel.Name}]++
			}
			return true
		})
	}
	if len(got) != len(want) {
		return fmt.Errorf("AST pass found %d selector sites, typed pass classified %d — stop, no artifact", len(got), len(want))
	}
	var diffs []string
	for k, n := range got {
		if want[k] != n {
			diffs = append(diffs, fmt.Sprintf("%s:%d:%d %s: ast=%d typed=%d", k.file, k.line, k.column, k.method, n, want[k]))
		}
	}
	for k, n := range want {
		if got[k] != n {
			diffs = append(diffs, fmt.Sprintf("%s:%d:%d %s: ast=%d typed=%d", k.file, k.line, k.column, k.method, got[k], n))
		}
	}
	if len(diffs) > 0 {
		sort.Strings(diffs)
		head := diffs
		if len(head) > 12 {
			head = head[:12]
		}
		return fmt.Errorf("AST/typed selector multiset mismatch in %d place(s) — stop, no artifact:\n%s",
			len(diffs), strings.Join(head, "\n"))
	}
	return nil
}

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID                    string                    `json:"task_id"`
	SourceBaseCommit          string                    `json:"source_base_commit"`
	MailboxBaseCommit         string                    `json:"mailbox_base_commit"`
	ModulePath                string                    `json:"module_path"`
	GoDirective               string                    `json:"go_directive"`
	Generator                 string                    `json:"generator"`
	TestGoFileCount           int                       `json:"test_go_file_count"`
	TestGoFilesSHA256         string                    `json:"test_go_files_sha256"`
	GoModSHA256               string                    `json:"go_mod_sha256"`
	GoSumSHA256               string                    `json:"go_sum_sha256"`
	InternalTestFileCount     int                       `json:"internal_test_file_count"`
	ExternalTestFileCount     int                       `json:"external_test_file_count"`
	PackageCount              int                       `json:"package_count"`
	Packages                  []string                  `json:"packages"`
	EnclosureCount            int                       `json:"enclosure_count"`
	EnclosureKindCounts       map[string]int            `json:"enclosure_kind_counts"`
	TestEntrypointCount       int                       `json:"test_entrypoint_function_count"`
	SiteCount                 int                       `json:"site_count"`
	ClassificationCounts      map[string]int            `json:"classification_counts"`
	MethodCounts              map[string]map[string]int `json:"method_counts"`
	SiteFormCounts            map[string]int            `json:"site_form_counts"`
	ReceiverBindingCounts     map[string]int            `json:"receiver_binding_counts"`
	CallbackShapeCounts       map[string]int            `json:"callback_shape_counts"`
	LookalikeDeclarationCount int                       `json:"lookalike_declaration_count"`
	HelperMethodScope         string                    `json:"helper_method_scope"`
	ClassificationModel       string                    `json:"classification_model"`
	EnclosureModel            string                    `json:"enclosure_model"`
	BindingModel              string                    `json:"binding_model"`
	ReconciliationModel       string                    `json:"reconciliation_model"`
	Determinism               string                    `json:"determinism"`
	Exclusions                exclusions                `json:"exclusions"`
}

type exclusions struct {
	Vendor  string `json:"vendor"`
	Sidecar string `json:"sidecar"`
	NonTest string `json:"non_test"`
}

type artifactBlock struct {
	Meta                  metaBlock         `json:"meta"`
	Sites                 []site            `json:"sites"`
	Enclosures            []enclosure       `json:"enclosures"`
	TestFiles             []testFileSummary `json:"test_files"`
	LookalikeDeclarations []lookalikeDecl   `json:"lookalike_declarations"`
}

type summaryBlock struct {
	TaskID                    string                    `json:"task_id"`
	SourceBaseCommit          string                    `json:"source_base_commit"`
	MailboxBaseCommit         string                    `json:"mailbox_base_commit"`
	TestGoFileCount           int                       `json:"test_go_file_count"`
	TestGoFilesSHA256         string                    `json:"test_go_files_sha256"`
	GoModSHA256               string                    `json:"go_mod_sha256"`
	GoSumSHA256               string                    `json:"go_sum_sha256"`
	EnclosureCount            int                       `json:"enclosure_count"`
	EnclosureKindCounts       map[string]int            `json:"enclosure_kind_counts"`
	TestEntrypointCount       int                       `json:"test_entrypoint_function_count"`
	SiteCount                 int                       `json:"site_count"`
	ClassificationCounts      map[string]int            `json:"classification_counts"`
	MethodCounts              map[string]map[string]int `json:"method_counts"`
	SiteFormCounts            map[string]int            `json:"site_form_counts"`
	ReceiverBindingCounts     map[string]int            `json:"receiver_binding_counts"`
	CallbackShapeCounts       map[string]int            `json:"callback_shape_counts"`
	LookalikeDeclarationCount int                       `json:"lookalike_declaration_count"`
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

func writeTSV(path string, sites []site) error {
	var buf bytes.Buffer
	buf.WriteString("method\tclassification\tsite_form\tfile\tline\tcolumn\ttest_kind\ttest_package\t" +
		"package_under_test\tenclosing_function\tenclosing_function_kind\timmediate_function_kind\t" +
		"subtest_closure\treceiver_expr_kind\treceiver_static_type\treceiver_binding\t" +
		"receiver_binding_detail\ttesting_receiver\tlookalike_kind\tlookalike_object\targ_count\t" +
		"callback_shape\tcallback_name\tcallback_decl\n")
	for _, s := range sites {
		cbShape, cbName, cbDecl := "-", "-", "-"
		if s.Callback != nil {
			cbShape = orDash(s.Callback.Shape)
			cbName = orDash(s.Callback.Name)
			if s.Callback.DeclFile != "" {
				cbDecl = fmt.Sprintf("%s:%d:%d", s.Callback.DeclFile, s.Callback.DeclLine, s.Callback.DeclColumn)
			}
		}
		fmt.Fprintf(&buf, "%s\t%s\t%s\t%s\t%d\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%t\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s\n",
			s.Method, s.Classification, s.SiteForm, s.File, s.Line, s.Column, s.TestKind, s.TestPackage,
			s.PackageUnderTest, orDash(s.EnclosingFunction), orDash(s.EnclosingFunctionKind),
			s.ImmediateFunctionKind, s.SubtestClosure, s.ReceiverExprKind, orDash(s.ReceiverStaticType),
			s.ReceiverBinding, orDash(s.ReceiverBindingDetail), orDash(s.TestingReceiver),
			orDash(s.LookalikeKind), orDash(s.LookalikeObject), s.ArgCount,
			cbShape, cbName, cbDecl)
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// orDash renders an absent optional value as an explicit "-" placeholder so
// every TSV row keeps all 24 columns with no trailing whitespace.
func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// ----------------------------- helpers -----------------------------

func relOr(base, absFile string) string {
	rel, err := filepath.Rel(base, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}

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
