// Command ZSB-E08 builds an exact offline index of Go time-behavior facts for
// the XUI production module: resolved time-package calls (timers, tickers,
// sleeps, clocks, conversions, ...) and time.Duration declarations/usages.
//
// Resolution is by go/types OBJECT IDENTITY, never text/name matching:
//
//   - the canonical *types.Package instance for the standard library "time"
//     package is located once from the same packages.Load call that type-checks
//     the module, and exactly one such instance is required (asserted);
//   - a call is a "time call" iff the object bound to the callee identifier by
//     Info.Uses belongs to that exact *types.Package (pointer equality of the
//     object's package);
//   - a declaration/use is a Duration fact iff its go/types type is identical
//     to the canonical time.Duration type object obtained from that package's
//     scope (types.Identical against timePkg.Scope().Lookup("Duration").Type());
//   - constant values come from go/constant (Info.Types[x].Value, or the
//     authoritative *types.Const.Val() for declarations), never from evaluation
//     guesses;
//   - anything without a constant value is recorded as "dynamic", and anything
//     that cannot be resolved at all is recorded in a separate "unresolved"
//     section — dynamic/unresolved facts are never guessed.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <time-index.json> [-tsv <time-index.tsv>]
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
	"time" // imported only to render constant Duration values mechanically

	"golang.org/x/tools/go/packages"
)

// generatedRe is the canonical Go-toolchain "generated file" marker. A file is
// treated as generated when one of its header lines (the comment block preceding
// the package clause) matches this regexp. Matches go/build.parseFileHeader.
var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

const generatorPath = "zcode_docs/tools/ZSB-E08"

// maxTextRunes bounds every recorded expression-text field so artifacts stay
// reviewable; truncation is always marked with "...".
const maxTextRunes = 200

// behaviorByName maps a RESOLVED time-package object name to a mechanical
// behavior tag. Resolution itself is by object identity; this map only labels
// the already-resolved object. Names absent from the map are tagged "other".
var behaviorByName = map[string]string{
	"NewTimer":        "timer",
	"AfterFunc":       "timer",
	"NewTicker":       "ticker",
	"Tick":            "ticker",
	"Sleep":           "sleep",
	"Now":             "clock",
	"Since":           "clock",
	"Until":           "clock",
	"Date":            "construct",
	"Unix":            "construct",
	"Parse":           "parse",
	"ParseInLocation": "parse",
	"Format":          "format",
	"AppendFormat":    "format",
	"ParseDuration":   "duration_parse",
	"Duration":        "duration_conversion",
}

// methodBehaviorByName labels resolved time-package METHOD objects, keyed by
// "<RecvBase>.<Name>".
var methodBehaviorByName = map[string]string{
	"Timer.Reset":  "timer",
	"Timer.Stop":   "timer",
	"Ticker.Reset": "ticker",
	"Ticker.Stop":  "ticker",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e08:", err)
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

	// --- Module metadata + exact input hashes (go.mod, go.sum, production .go).
	modContent, err := os.ReadFile(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("read go.mod: %w", err)
	}
	modulePath, goDirective := parseGoMod(string(modContent))
	modSum, err := sha256File(filepath.Join(absSource, "go.mod"))
	if err != nil {
		return fmt.Errorf("hash go.mod: %w", err)
	}
	sumSum, err := sha256File(filepath.Join(absSource, "go.sum"))
	if err != nil {
		return fmt.Errorf("hash go.sum: %w", err)
	}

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
	if err := verifyPackages(pkgs, modulePath, absSource, prodFiles); err != nil {
		return fmt.Errorf("verify packages: %w", err)
	}
	xui := xuiPackages(pkgs, modulePath)

	// --- Locate the single canonical time package instance (object identity base).
	timePkg, err := findTimePackage(pkgs)
	if err != nil {
		return fmt.Errorf("locate time package: %w", err)
	}
	durationType, err := canonicalDurationType(timePkg)
	if err != nil {
		return fmt.Errorf("canonical time.Duration type: %w", err)
	}

	// --- Build the index.
	res, err := analyze(xui, absSource, timePkg, durationType)
	if err != nil {
		return err
	}

	// --- Internal reconciliation: every maximal Duration-typed expression is
	// either a time call (recorded there with duration_typed=true) or a value
	// site; the two counts must add up exactly.
	if res.maximalDurationSites != res.valueSiteCount+res.durationTypedCallCount {
		return fmt.Errorf("internal reconciliation failed: maximal duration sites %d != value sites %d + duration-typed time calls %d",
			res.maximalDurationSites, res.valueSiteCount, res.durationTypedCallCount)
	}

	pkgPaths := make([]string, 0, len(xui))
	for _, p := range xui {
		pkgPaths = append(pkgPaths, p.PkgPath)
	}
	sort.Strings(pkgPaths)

	meta := metaBlock{
		TaskID:           "ZSB-E08",
		SourceBaseCommit: *sourceCommit,
		ModulePath:       modulePath,
		GoDirective:      goDirective,
		Generator:        generatorPath,
		ProdGoFileCount:  prodFileCount,
		PackageCount:     len(pkgPaths),
		Packages:         pkgPaths,

		TimeCallCount:            len(res.timeCalls),
		TimeCallBehaviorCounts:   res.behaviorCounts,
		TimeCallCalleeCounts:     res.calleeCounts,
		DurationDeclarationCount: len(res.durationDecls),
		DurationDeclKindCounts:   res.declKindCounts,
		DurationUseCount:         len(res.durationUses),
		DurationUseKindCounts:    res.useKindCounts,
		UnresolvedCount:          len(res.unresolved),

		TimeResolutionModel: "the canonical *types.Package instance for stdlib \"time\" is located once " +
			"from the same packages.Load call that type-checks the module (exactly one instance is " +
			"asserted); a call site is a time call iff Info.Uses binds the callee identifier to an " +
			"object whose Pkg() is that exact package instance (pointer equality) — never text or name matching",
		DurationResolutionModel: "a declaration or use is a Duration fact iff its go/types type is " +
			"types.Identical to the canonical time.Duration object obtained from " +
			"timePkg.Scope().Lookup(\"Duration\").Type(); named types defined FROM time.Duration are " +
			"distinct types and are therefore not Duration facts",
		ConstantValueModel: "constant values are taken from go/constant only (Info.Types[expr].Value for " +
			"expressions, the authoritative *types.Const.Val() for const declarations); expressions " +
			"without a constant value are recorded as kind=dynamic and are never evaluated by guessing",
		DurationUseKinds: map[string]string{
			"object_use": "identifier/selector resolves by object identity (Info.Uses) to a declared object " +
				"whose type is exactly time.Duration, or to a time-package constant of type time.Duration",
			"value": "maximal expression site of static type exactly time.Duration, i.e. one whose " +
				"immediate AST parent is not itself an expression of type time.Duration",
			"type_ref": "identifier resolves by object identity to the canonical time.Duration TypeName " +
				"(a reference to the type itself)",
		},
		DeclKinds: map[string]string{
			"const":  "package-level or local const declared with type time.Duration",
			"var":    "package-level or local var declared with type time.Duration",
			"field":  "struct field of type time.Duration",
			"param":  "function/method parameter of type time.Duration",
			"result": "function/method result of type time.Duration",
		},
		BehaviorModel: "behavior is a mechanical label derived from the already-resolved callee object " +
			"name (see behavior_tags); it carries no suitability or correctness judgment",
		BehaviorTags: map[string]string{
			"timer":               "time.NewTimer / time.AfterFunc (+ resolved Timer methods)",
			"ticker":              "time.NewTicker / time.Tick (+ resolved Ticker methods)",
			"sleep":               "time.Sleep",
			"clock":               "time.Now / time.Since / time.Until",
			"duration_parse":      "time.ParseDuration",
			"duration_conversion": "conversion to time.Duration",
			"construct":           "constructs a time value (time.Date, time.Unix, ...)",
			"parse":               "parses a time value from text",
			"format":              "formats a time value to text",
			"other":               "any other resolved time-package call",
		},
		EnclosingModel: "enclosing_decl is the innermost enclosing *ast.FuncDecl or *ast.TypeSpec by AST " +
			"position, falling back to package scope",
		Reconciliation: fmt.Sprintf("maximal Duration-typed expression sites (%d) == duration_use kind=value (%d) + time calls whose result type is time.Duration (%d)",
			res.maximalDurationSites, res.valueSiteCount, res.durationTypedCallCount),
	}
	meta.InputHashes.GoMod = modSum
	meta.InputHashes.GoSum = sumSum
	meta.InputHashes.ProdGoFiles = prodFilesSHA
	meta.InputHashes.Model = "sha256 of go.mod and go.sum as tracked at the source base, plus the sha256 " +
		"over the concatenation of \"relpath\\n<file-content-sha256>\\n\" for every production .go file (sorted)"
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)

	artifact := artifactBlock{Meta: meta, TimeCalls: res.timeCalls,
		DurationDeclarations: res.durationDecls, DurationUses: res.durationUses, Unresolved: res.unresolved}
	if err := writeJSON(*out, artifact); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	jsonSum, err := sha256File(*out)
	if err != nil {
		return err
	}

	if *tsv != "" {
		if err := writeTSV(*tsv, res); err != nil {
			return fmt.Errorf("write tsv: %w", err)
		}
	}

	fmt.Printf("zsb-e08: %d packages, %d time calls, %d duration declarations, %d duration uses, %d unresolved -> %s (sha256 %s)\n",
		len(pkgPaths), len(res.timeCalls), len(res.durationDecls), len(res.durationUses), len(res.unresolved), *out, jsonSum)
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
		return fmt.Errorf("type-check errors in %d production package(s) (stop, no artifact):\n%s", len(errs), strings.Join(head, "\n"))
	}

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

// findTimePackage returns the single canonical *types.Package instance for the
// standard library "time" package reachable from the loaded module packages.
// Object-identity resolution requires exactly one instance; more than one means
// the load is not internally consistent and the run stops.
func findTimePackage(pkgs []*packages.Package) (*types.Package, error) {
	var found []*types.Package
	seen := map[*packages.Package]bool{}
	queue := append([]*packages.Package(nil), pkgs...)
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == nil || seen[p] {
			continue
		}
		seen[p] = true
		if p.PkgPath == "time" && p.Types != nil {
			dup := false
			for _, f := range found {
				if f == p.Types {
					dup = true
					break
				}
			}
			if !dup {
				found = append(found, p.Types)
			}
		}
		for _, imp := range p.Imports {
			queue = append(queue, imp)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return nil, fmt.Errorf("stdlib \"time\" package not present in the load result — stop, no artifact")
	default:
		return nil, fmt.Errorf("multiple distinct *types.Package instances for \"time\" (%d) — object identity cannot be guaranteed, stop", len(found))
	}
}

func canonicalDurationType(timePkg *types.Package) (types.Type, error) {
	obj := timePkg.Scope().Lookup("Duration")
	if obj == nil {
		return nil, fmt.Errorf("time.Duration not found in the time package scope")
	}
	tn, ok := obj.(*types.TypeName)
	if !ok {
		return nil, fmt.Errorf("time package scope object \"Duration\" is a %T, not a TypeName", obj)
	}
	return tn.Type(), nil
}

// ----------------------------- Analysis -----------------------------

type enclosingInfo struct {
	Kind        string `json:"kind"` // func|method|type|package
	PackagePath string `json:"package_path"`
	Receiver    string `json:"receiver"`
	Name        string `json:"name"`
}

type evaluation struct {
	Kind      string `json:"kind"` // constant|dynamic
	ValueKind string `json:"value_kind,omitempty"`
	Exact     string `json:"exact,omitempty"`
	Int64     *int64 `json:"int64,omitempty"`
	Duration  string `json:"duration,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type argEval struct {
	Index      int        `json:"index"`
	Text       string     `json:"text"`
	Type       string     `json:"type"`
	Evaluation evaluation `json:"evaluation"`
}

type timeCall struct {
	Callee        string        `json:"callee"`
	CallKind      string        `json:"call_kind"` // call|conversion
	Behavior      string        `json:"behavior"`
	File          string        `json:"file"`
	Line          int           `json:"line"`
	Column        int           `json:"column"`
	Enclosing     enclosingInfo `json:"enclosing"`
	Text          string        `json:"text"`
	Args          []argEval     `json:"args"`
	ResultTypes   []string      `json:"result_types"`
	DurationTyped bool          `json:"duration_typed"`
}

type durationDecl struct {
	Kind          string        `json:"kind"`
	PackagePath   string        `json:"package_path"`
	Name          string        `json:"name"`
	File          string        `json:"file"`
	Line          int           `json:"line"`
	Column        int           `json:"column"`
	Enclosing     enclosingInfo `json:"enclosing"`
	ValueExprText string        `json:"value_expr_text"`
	Evaluation    evaluation    `json:"evaluation"`
}

type durationUse struct {
	File       string        `json:"file"`
	Line       int           `json:"line"`
	Column     int           `json:"column"`
	Kind       string        `json:"kind"` // object_use|value|type_ref
	How        string        `json:"how"`
	Target     string        `json:"target"`
	TargetKind string        `json:"target_kind"`
	Text       string        `json:"text"`
	Enclosing  enclosingInfo `json:"enclosing"`
	Evaluation evaluation    `json:"evaluation"`
}

type unresolvedFact struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Text   string `json:"text"`
	Reason string `json:"reason"`
}

type results struct {
	timeCalls              []timeCall
	durationDecls          []durationDecl
	durationUses           []durationUse
	unresolved             []unresolvedFact
	behaviorCounts         map[string]int
	calleeCounts           map[string]int
	declKindCounts         map[string]int
	useKindCounts          map[string]int
	valueSiteCount         int
	durationTypedCallCount int
	maximalDurationSites   int
}

type analysis struct {
	absSource     string
	info          *types.Info
	fset          *token.FileSet
	pkgPath       string
	timePkg       *types.Package
	durationType  types.Type
	durationTName *types.TypeName
	src           map[string][]byte

	// collectors
	timeCalls     []timeCall
	durationDecls []durationDecl
	durationUses  []durationUse
	unresolved    []unresolvedFact
	maximal       int
	valueSites    int
	durationCalls int
}

func analyze(pkgs []*packages.Package, absSource string, timePkg *types.Package, durationType types.Type) (*results, error) {
	a := &analysis{
		absSource:    absSource,
		timePkg:      timePkg,
		durationType: durationType,
		src:          map[string][]byte{},
	}
	if tn, ok := timePkg.Scope().Lookup("Duration").(*types.TypeName); ok {
		a.durationTName = tn
	}

	isProd := func(absFile string) bool {
		rel, err := filepath.Rel(absSource, absFile)
		if err != nil {
			return false
		}
		rel = filepath.ToSlash(rel)
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return false
		}
		return !strings.HasPrefix(rel, "vendor/") && !strings.HasPrefix(rel, "zcode_docs/")
	}

	for _, p := range pkgs {
		a.info = p.TypesInfo
		a.fset = p.Fset
		a.pkgPath = p.PkgPath
		for _, file := range p.Syntax {
			fname := a.fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}
			if _, ok := a.src[fname]; !ok {
				b, err := os.ReadFile(fname)
				if err != nil {
					return nil, fmt.Errorf("read %s: %w", fname, err)
				}
				a.src[fname] = b
			}
			a.walkFile(file)
		}
	}

	sort.SliceStable(a.timeCalls, func(i, j int) bool {
		x, y := a.timeCalls[i], a.timeCalls[j]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		if x.Column != y.Column {
			return x.Column < y.Column
		}
		return x.Callee < y.Callee
	})
	sort.SliceStable(a.durationDecls, func(i, j int) bool {
		x, y := a.durationDecls[i], a.durationDecls[j]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		if x.Column != y.Column {
			return x.Column < y.Column
		}
		return x.Name < y.Name
	})
	sort.SliceStable(a.durationUses, func(i, j int) bool {
		x, y := a.durationUses[i], a.durationUses[j]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		if x.Column != y.Column {
			return x.Column < y.Column
		}
		if x.Kind != y.Kind {
			return x.Kind < y.Kind
		}
		return x.Text < y.Text
	})
	sort.SliceStable(a.unresolved, func(i, j int) bool {
		x, y := a.unresolved[i], a.unresolved[j]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		return x.Column < y.Column
	})

	res := &results{
		timeCalls:              a.timeCalls,
		durationDecls:          a.durationDecls,
		durationUses:           a.durationUses,
		unresolved:             a.unresolved,
		behaviorCounts:         map[string]int{},
		calleeCounts:           map[string]int{},
		declKindCounts:         map[string]int{},
		useKindCounts:          map[string]int{},
		valueSiteCount:         a.valueSites,
		durationTypedCallCount: a.durationCalls,
		maximalDurationSites:   a.maximal,
	}
	for _, c := range a.timeCalls {
		res.behaviorCounts[c.Behavior]++
		res.calleeCounts[c.Callee]++
	}
	for _, d := range a.durationDecls {
		res.declKindCounts[d.Kind]++
	}
	for _, u := range a.durationUses {
		res.useKindCounts[u.Kind]++
	}
	return res, nil
}

// walkFile walks one production file with full ancestor tracking.
func (a *analysis) walkFile(file *ast.File) {
	w := &ctxWalker{onNode: func(n ast.Node, path []ast.Node) {
		a.onNode(n, path)
	}}
	ast.Walk(w, file)
}

type ctxWalker struct {
	stack  []ast.Node
	onNode func(n ast.Node, path []ast.Node)
}

func (w *ctxWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	w.onNode(node, w.stack)
	w.stack = append(w.stack, node)
	return w
}

func (a *analysis) onNode(n ast.Node, path []ast.Node) {
	switch node := n.(type) {
	case *ast.CallExpr:
		a.handleCall(node, path)
	case *ast.Ident:
		a.handleIdent(node, path)
	}
	a.handleDurationValue(n, path)
}

// parentOf returns the immediate parent node (last path entry) or nil.
func parentOf(path []ast.Node) ast.Node {
	if len(path) == 0 {
		return nil
	}
	return path[len(path)-1]
}

func (a *analysis) isTimeObject(obj types.Object) bool {
	return obj != nil && obj.Pkg() == a.timePkg
}

func (a *analysis) isDurationType(t types.Type) bool {
	if t == nil {
		return false
	}
	return types.Identical(t, a.durationType)
}

// ----------------------------- time calls -----------------------------

func (a *analysis) handleCall(call *ast.CallExpr, path []ast.Node) {
	calleeIdent, obj, ok := a.calleeObject(call)
	if !ok || !a.isTimeObject(obj) {
		return
	}
	pos := a.fset.Position(calleeIdent.Pos())

	c := timeCall{
		Callee:    calleeLabel(obj),
		CallKind:  "call",
		Behavior:  behaviorOf(obj),
		File:      a.rel(pos.Filename),
		Line:      pos.Line,
		Column:    pos.Column,
		Enclosing: a.enclosing(path),
		Text:      a.textOf(call.Pos(), call.End()),
		Args:      []argEval{},
	}
	if _, isType := obj.(*types.TypeName); isType {
		c.CallKind = "conversion"
	}

	for i, arg := range call.Args {
		tv := a.info.Types[arg]
		c.Args = append(c.Args, argEval{
			Index:      i,
			Text:       a.textOf(arg.Pos(), arg.End()),
			Type:       typeString(tv.Type),
			Evaluation: a.evalOf(arg, tv),
		})
	}

	if sig, ok := obj.Type().(*types.Signature); ok {
		if sig.Results() != nil {
			for i := 0; i < sig.Results().Len(); i++ {
				c.ResultTypes = append(c.ResultTypes, typeString(sig.Results().At(i).Type()))
			}
		}
	} else if tn, isType := obj.(*types.TypeName); isType {
		c.ResultTypes = []string{typeString(tn.Type())}
	}

	// A conversion/call is itself an expression; when its own static type is
	// exactly time.Duration and it is maximal, the site is accounted for in the
	// time_calls section (duration_typed=true) rather than as a duration value
	// site. Maximal sites themselves are counted exactly once, in
	// handleDurationValue.
	tv := a.info.Types[call]
	if tv.Type != nil && !tv.IsType() && a.isDurationType(tv.Type) && a.isMaximal(call, parentOf(path)) {
		a.durationCalls++
		c.DurationTyped = true
	}
	a.timeCalls = append(a.timeCalls, c)
}

// calleeObject resolves the callee of a call to the identifier that carries the
// go/types object (the Sel of a qualified selector, or the plain ident).
func (a *analysis) calleeObject(call *ast.CallExpr) (*ast.Ident, types.Object, bool) {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		obj := a.info.Uses[fun]
		if obj == nil {
			return nil, nil, false
		}
		return fun, obj, true
	case *ast.SelectorExpr:
		obj := a.info.Uses[fun.Sel]
		if obj == nil {
			return nil, nil, false
		}
		return fun.Sel, obj, true
	}
	return nil, nil, false
}

// calleeLabel renders the resolved object's canonical name.
func calleeLabel(obj types.Object) string {
	if fn, ok := obj.(*types.Func); ok {
		if sig := fn.Type().(*types.Signature); sig != nil && sig.Recv() != nil {
			return "(" + typeString(sig.Recv().Type()) + ")." + obj.Name()
		}
	}
	if obj.Pkg() != nil {
		return obj.Pkg().Name() + "." + obj.Name()
	}
	return obj.Name()
}

func behaviorOf(obj types.Object) string {
	if fn, ok := obj.(*types.Func); ok {
		if sig := fn.Type().(*types.Signature); sig != nil && sig.Recv() != nil {
			recv := typeString(sig.Recv().Type())
			recv = strings.TrimPrefix(recv, "*")
			if idx := strings.Index(recv, "["); idx >= 0 {
				recv = recv[:idx]
			}
			if b, ok := methodBehaviorByName[recv+"."+obj.Name()]; ok {
				return b
			}
			return "other"
		}
	}
	if b, ok := behaviorByName[obj.Name()]; ok {
		return b
	}
	return "other"
}

// ----------------------------- idents -----------------------------

func (a *analysis) handleIdent(id *ast.Ident, path []ast.Node) {
	if id.Name == "_" {
		return
	}
	parent := parentOf(path)

	// Declarations of objects typed exactly time.Duration.
	if obj := a.info.Defs[id]; obj != nil {
		if _, isType := obj.(*types.TypeName); !isType && a.isDurationType(obj.Type()) {
			a.recordDurationDecl(id, obj, path)
		}
		return
	}

	// Uses: object identity against duration-typed objects, and the canonical
	// time.Duration TypeName.
	obj := a.info.Uses[id]
	if obj == nil {
		// A selector into the time package whose Sel has no binding would be an
		// unresolved fact; detect that separately below.
		a.maybeUnresolvedSelector(id, path)
		return
	}

	if tn, isType := obj.(*types.TypeName); isType {
		if tn == a.durationTName {
			pos := a.fset.Position(id.Pos())
			a.durationUses = append(a.durationUses, durationUse{
				Kind:       "type_ref",
				How:        "type",
				File:       a.rel(pos.Filename),
				Line:       pos.Line,
				Column:     pos.Column,
				Target:     "time.Duration",
				TargetKind: "time_type",
				Text:       a.useText(id, parent),
				Enclosing:  a.enclosing(path),
				Evaluation: evaluation{Kind: "dynamic", Reason: "type reference"},
			})
		}
		return
	}

	if a.isTimeObject(obj) {
		if cnst, isConst := obj.(*types.Const); isConst && a.isDurationType(obj.Type()) {
			pos := a.fset.Position(id.Pos())
			a.durationUses = append(a.durationUses, durationUse{
				Kind:       "object_use",
				How:        a.howOf(id, parent),
				File:       a.rel(pos.Filename),
				Line:       pos.Line,
				Column:     pos.Column,
				Target:     "time." + obj.Name(),
				TargetKind: "time_const",
				Text:       a.useText(id, parent),
				Enclosing:  a.enclosing(path),
				// Authoritative go/constant value of the referenced constant.
				Evaluation: constEvaluation(cnst.Val()),
			})
		}
		return
	}

	if a.isDurationType(obj.Type()) {
		pos := a.fset.Position(id.Pos())
		ev := a.evalOf(id, a.info.Types[id])
		if cnst, isConst := obj.(*types.Const); isConst {
			// Authoritative go/constant value of the referenced constant.
			ev = constEvaluation(cnst.Val())
		}
		a.durationUses = append(a.durationUses, durationUse{
			Kind:       "object_use",
			How:        a.howOf(id, parent),
			File:       a.rel(pos.Filename),
			Line:       pos.Line,
			Column:     pos.Column,
			Target:     targetKey(obj),
			TargetKind: objectKind(obj),
			Text:       a.useText(id, parent),
			Enclosing:  a.enclosing(path),
			Evaluation: ev,
		})
	}
}

// useText renders the full qualified text (e.g. "time.Second") when the
// identifier is the Sel of a selector, else the identifier text.
func (a *analysis) useText(id *ast.Ident, parent ast.Node) string {
	if sel, ok := parent.(*ast.SelectorExpr); ok && sel.Sel == id {
		return a.textOf(sel.Pos(), sel.End())
	}
	return a.textOf(id.Pos(), id.End())
}

// maybeUnresolvedSelector records a selector whose base is bound to the time
// package but whose Sel identifier has no go/types binding. Such sites are
// listed separately and never guessed.
func (a *analysis) maybeUnresolvedSelector(id *ast.Ident, path []ast.Node) {
	if len(path) < 2 {
		return
	}
	sel, ok := path[len(path)-1].(*ast.SelectorExpr)
	if !ok || sel.Sel != id {
		return
	}
	base, ok := sel.X.(*ast.Ident)
	if !ok {
		return
	}
	pn, ok := a.info.Uses[base].(*types.PkgName)
	if !ok || pn.Imported() != a.timePkg {
		return
	}
	pos := a.fset.Position(id.Pos())
	a.unresolved = append(a.unresolved, unresolvedFact{
		File:   a.rel(pos.Filename),
		Line:   pos.Line,
		Column: pos.Column,
		Text:   a.textOf(sel.Pos(), sel.End()),
		Reason: "time package selector with no go/types binding in Info.Uses",
	})
}

func objectKind(obj types.Object) string {
	switch obj.(type) {
	case *types.Var:
		if obj.(*types.Var).IsField() {
			return "field"
		}
		return "var"
	case *types.Const:
		return "const"
	case *types.Func:
		return "func"
	case *types.TypeName:
		return "type"
	}
	return "object"
}

func targetKey(obj types.Object) string {
	pkg := ""
	if obj.Pkg() != nil {
		pkg = obj.Pkg().Path()
	}
	if v, ok := obj.(*types.Var); ok && v.IsField() {
		return pkg + ".<field>." + obj.Name()
	}
	return pkg + "." + obj.Name()
}

// ----------------------------- duration value sites -----------------------------

// handleDurationValue records maximal expression sites whose static type is
// exactly time.Duration.
func (a *analysis) handleDurationValue(n ast.Node, path []ast.Node) {
	expr, ok := n.(ast.Expr)
	if !ok {
		return
	}
	tv, got := a.info.Types[expr]
	if !got || tv.Type == nil || tv.IsType() {
		return
	}
	if !a.isDurationType(tv.Type) {
		return
	}
	if !a.isMaximal(expr, parentOf(path)) {
		return
	}
	a.maximal++

	// A time call whose result type is time.Duration is recorded in the
	// time_calls section (duration_typed=true) instead of here; the two sections
	// are disjoint and reconcile exactly.
	if call, isCall := expr.(*ast.CallExpr); isCall {
		if _, obj, ok := a.calleeObject(call); ok && a.isTimeObject(obj) {
			return
		}
	}

	a.valueSites++
	pos := a.fset.Position(expr.Pos())
	u := durationUse{
		Kind:       "value",
		How:        a.howOf(expr, parentOf(path)),
		File:       a.rel(pos.Filename),
		Line:       pos.Line,
		Column:     pos.Column,
		TargetKind: "expression",
		Text:       a.textOf(expr.Pos(), expr.End()),
		Enclosing:  a.enclosing(path),
		Evaluation: a.evalOf(expr, tv),
	}
	// Record the resolved root object when the maximal expression is exactly an
	// identifier or a selector that binds to one.
	switch e := expr.(type) {
	case *ast.Ident:
		if obj := a.info.Uses[e]; obj != nil {
			u.Target = targetKey(obj)
			u.TargetKind = objectKind(obj)
		}
	case *ast.SelectorExpr:
		if obj := a.info.Uses[e.Sel]; obj != nil {
			u.Target = targetKey(obj)
			u.TargetKind = objectKind(obj)
		}
	}
	a.durationUses = append(a.durationUses, u)
}

// isMaximal reports whether node's immediate AST parent is not itself an
// expression of static type exactly time.Duration.
func (a *analysis) isMaximal(node ast.Node, parent ast.Node) bool {
	if parent == nil {
		return true
	}
	pexpr, ok := parent.(ast.Expr)
	if !ok {
		return true
	}
	tv, got := a.info.Types[pexpr]
	if !got || tv.Type == nil || tv.IsType() {
		return true
	}
	return !a.isDurationType(tv.Type)
}

// ----------------------------- declarations -----------------------------

func (a *analysis) recordDurationDecl(id *ast.Ident, obj types.Object, path []ast.Node) {
	parent := parentOf(path)
	pos := a.fset.Position(id.Pos())

	kind, valueExpr := declShape(id, obj, path, parent)

	valueText := ""
	var tv types.TypeAndValue
	if valueExpr != nil {
		valueText = a.textOf(valueExpr.Pos(), valueExpr.End())
		tv = a.info.Types[valueExpr]
	}

	d := durationDecl{
		Kind:          kind,
		PackagePath:   a.pkgPath,
		Name:          id.Name,
		File:          a.rel(pos.Filename),
		Line:          pos.Line,
		Column:        pos.Column,
		Enclosing:     a.enclosing(path),
		ValueExprText: valueText,
		Evaluation:    a.evalOf(valueExpr, tv),
	}
	if cnst, ok := obj.(*types.Const); ok {
		// Authoritative go/constant value of the declared constant.
		d.Evaluation = constEvaluation(cnst.Val())
	}
	a.durationDecls = append(a.durationDecls, d)
}

// declShape derives the declaration kind and its value expression from the AST
// ancestors of the declared identifier.
func declShape(id *ast.Ident, obj types.Object, path []ast.Node, parent ast.Node) (string, ast.Expr) {
	switch p := parent.(type) {
	case *ast.ValueSpec:
		idx := -1
		for i, n := range p.Names {
			if n == id {
				idx = i
				break
			}
		}
		var val ast.Expr
		if idx >= 0 && idx < len(p.Values) {
			val = p.Values[idx]
		} else if len(p.Values) == 1 {
			val = p.Values[0]
		}
		if val == nil {
			return "var", nil
		}
		if _, isConst := obj.(*types.Const); isConst {
			return "const", val
		}
		return "var", val
	case *ast.Field:
		// Ident -> Field -> FieldList -> FuncType|StructType
		if len(path) >= 3 {
			if fl, ok := path[len(path)-2].(*ast.FieldList); ok {
				switch owner := path[len(path)-3].(type) {
				case *ast.StructType:
					_ = owner
					return "field", nil
				case *ast.FuncType:
					if owner.Params == fl {
						return "param", nil
					}
					if owner.Results == fl {
						return "result", nil
					}
				}
			}
		}
		return "field", nil
	case *ast.AssignStmt:
		if p.Tok == token.DEFINE {
			idx := -1
			for i, n := range p.Lhs {
				if n == id {
					idx = i
					break
				}
			}
			var val ast.Expr
			if idx >= 0 && idx < len(p.Rhs) {
				val = p.Rhs[idx]
			} else if len(p.Rhs) == 1 {
				val = p.Rhs[0]
			}
			return "var", val
		}
	case *ast.RangeStmt:
		return "var", nil
	}
	return "var", nil
}

// ----------------------------- evaluation -----------------------------

func (a *analysis) evalOf(expr ast.Expr, tv types.TypeAndValue) evaluation {
	if expr == nil {
		return evaluation{Kind: "dynamic", Reason: "no value expression"}
	}
	if tv.Value == nil {
		return evaluation{Kind: "dynamic", Reason: "expression has no go/constant value"}
	}
	return constEvaluation(tv.Value)
}

// constEvaluation renders a go/constant value exactly; when it is an Int
// representable as int64 it also renders the mechanical time.Duration string
// form. Non-Int constants (e.g. the string layout constants) keep their exact
// text and are never coerced.
func constEvaluation(v constant.Value) evaluation {
	e := evaluation{
		Kind:      "constant",
		ValueKind: v.Kind().String(),
		Exact:     v.ExactString(),
	}
	if v.Kind() == constant.Int {
		if i, ok := constant.Int64Val(v); ok {
			ii := i
			e.Int64 = &ii
			e.Duration = time.Duration(i).String()
		}
	}
	return e
}

// ----------------------------- enclosing -----------------------------

// enclosing resolves the innermost enclosing *ast.FuncDecl or *ast.TypeSpec in
// the ancestor path, falling back to package scope.
func (a *analysis) enclosing(path []ast.Node) enclosingInfo {
	for i := len(path) - 1; i >= 0; i-- {
		switch n := path[i].(type) {
		case *ast.FuncDecl:
			if n.Recv != nil && len(n.Recv.List) > 0 {
				return enclosingInfo{Kind: "method", PackagePath: a.pkgPath, Receiver: receiverBaseName(n.Recv.List[0].Type), Name: n.Name.Name}
			}
			return enclosingInfo{Kind: "func", PackagePath: a.pkgPath, Name: n.Name.Name}
		case *ast.TypeSpec:
			return enclosingInfo{Kind: "type", PackagePath: a.pkgPath, Name: n.Name.Name}
		}
	}
	return enclosingInfo{Kind: "package", PackagePath: a.pkgPath}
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

// ----------------------------- how classification -----------------------------

// howOf derives a mechanical "how used" tag from the immediate AST parent.
func (a *analysis) howOf(node ast.Node, parent ast.Node) string {
	if parent == nil {
		return "other"
	}
	switch p := parent.(type) {
	case *ast.KeyValueExpr:
		if p.Value == node {
			return "field_value"
		}
		return "field_key"
	case *ast.AssignStmt:
		for _, l := range p.Lhs {
			if l == node {
				return "assign_lhs"
			}
		}
		return "assign_rhs"
	case *ast.IncDecStmt:
		return "assign_lhs"
	case *ast.CallExpr:
		for _, arg := range p.Args {
			if arg == node {
				return "argument"
			}
		}
		if p.Fun == node {
			return "callee"
		}
		return "call_other"
	case *ast.ReturnStmt:
		for _, r := range p.Results {
			if r == node {
				return "return"
			}
		}
	case *ast.BinaryExpr:
		return "operand"
	case *ast.UnaryExpr:
		return "operand"
	case *ast.StarExpr:
		return "operand"
	case *ast.ParenExpr:
		return "operand"
	case *ast.SelectorExpr:
		if p.X == node {
			return "selector_base"
		}
		return "selector_sel"
	case *ast.IndexExpr:
		return "index"
	case *ast.IndexListExpr:
		return "index"
	case *ast.TypeAssertExpr:
		return "assert"
	case *ast.CompositeLit:
		return "composite"
	case *ast.SwitchStmt, *ast.CaseClause, *ast.IfStmt, *ast.ForStmt:
		return "condition"
	case *ast.ValueSpec:
		return "decl_value"
	case *ast.TypeSpec:
		return "decl_type"
	}
	return "other"
}

// ----------------------------- text helpers -----------------------------

func (a *analysis) rel(absFile string) string {
	rel, err := filepath.Rel(a.absSource, absFile)
	if err != nil {
		return absFile
	}
	return filepath.ToSlash(rel)
}

func (a *analysis) textOf(pos, end token.Pos) string {
	if end <= pos {
		return ""
	}
	tf := a.fset.File(pos)
	if tf == nil {
		return ""
	}
	content, ok := a.src[a.fset.Position(pos).Filename]
	if !ok {
		return ""
	}
	start := tf.Offset(pos)
	stop := tf.Offset(end)
	if start < 0 || stop > len(content) || start >= stop {
		return ""
	}
	s := strings.Join(strings.Fields(string(content[start:stop])), " ")
	r := []rune(s)
	if len(r) > maxTextRunes {
		return string(r[:maxTextRunes]) + "..."
	}
	return s
}

func typeString(t types.Type) string {
	if t == nil {
		return ""
	}
	return t.String()
}

// ----------------------------- Output -----------------------------

type inputHashes struct {
	GoMod       string `json:"go_mod_sha256"`
	GoSum       string `json:"go_sum_sha256"`
	ProdGoFiles string `json:"prod_go_files_sha256"`
	Model       string `json:"model"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type metaBlock struct {
	TaskID                   string            `json:"task_id"`
	SourceBaseCommit         string            `json:"source_base_commit"`
	ModulePath               string            `json:"module_path"`
	GoDirective              string            `json:"go_directive"`
	Generator                string            `json:"generator"`
	ProdGoFileCount          int               `json:"prod_go_file_count"`
	InputHashes              inputHashes       `json:"input_hashes"`
	PackageCount             int               `json:"package_count"`
	Packages                 []string          `json:"packages"`
	TimeCallCount            int               `json:"time_call_count"`
	TimeCallBehaviorCounts   map[string]int    `json:"time_call_behavior_counts"`
	TimeCallCalleeCounts     map[string]int    `json:"time_call_callee_counts"`
	DurationDeclarationCount int               `json:"duration_declaration_count"`
	DurationDeclKindCounts   map[string]int    `json:"duration_decl_kind_counts"`
	DurationUseCount         int               `json:"duration_use_count"`
	DurationUseKindCounts    map[string]int    `json:"duration_use_kind_counts"`
	UnresolvedCount          int               `json:"unresolved_count"`
	TimeResolutionModel      string            `json:"time_resolution_model"`
	DurationResolutionModel  string            `json:"duration_resolution_model"`
	ConstantValueModel       string            `json:"constant_value_model"`
	DurationUseKinds         map[string]string `json:"duration_use_kinds"`
	DeclKinds                map[string]string `json:"duration_decl_kinds"`
	BehaviorModel            string            `json:"behavior_model"`
	BehaviorTags             map[string]string `json:"behavior_tags"`
	EnclosingModel           string            `json:"enclosing_model"`
	Reconciliation           string            `json:"reconciliation"`
	Exclusions               exclusions        `json:"exclusions"`
}

type artifactBlock struct {
	Meta                 metaBlock        `json:"meta"`
	TimeCalls            []timeCall       `json:"time_calls"`
	DurationDeclarations []durationDecl   `json:"duration_declarations"`
	DurationUses         []durationUse    `json:"duration_uses"`
	Unresolved           []unresolvedFact `json:"unresolved"`
}

// writeJSON encodes the artifact with 2-space indent, alphabetically sorted
// object keys at every level, and a trailing newline. Keys are sorted by
// round-tripping through map[string]interface{} (json.Marshal sorts map keys)
// with json.Number so integer literals survive verbatim.
func writeJSON(path string, a artifactBlock) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]interface{}
	if err := dec.Decode(&m); err != nil {
		return err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func writeTSV(path string, res *results) error {
	var buf bytes.Buffer
	buf.WriteString("section\tfile\tline\tcolumn\tkind\tcallee_or_name\ttarget\thow\tenclosing\tevaluation_kind\tconstant_value\ttext\n")
	enc := func(s string) string {
		s = strings.ReplaceAll(s, "\t", " ")
		s = strings.ReplaceAll(s, "\n", " ")
		s = strings.ReplaceAll(s, "\r", " ")
		return s
	}
	// row writes one TSV line, dropping trailing empty fields so that no line
	// carries trailing whitespace (git diff --check must stay clean).
	row := func(fields ...string) {
		end := len(fields)
		for end > 0 && strings.TrimSpace(fields[end-1]) == "" {
			end--
		}
		buf.WriteString(strings.Join(fields[:end], "\t"))
		buf.WriteByte('\n')
	}
	for _, c := range res.timeCalls {
		val := ""
		if c.DurationTyped {
			val = "duration_typed"
		}
		row("time_call", enc(c.File), strconv.Itoa(c.Line), strconv.Itoa(c.Column),
			enc(c.CallKind), enc(c.Callee), val, enc(c.Behavior),
			enc(enclosingString(c.Enclosing)), "", "", enc(c.Text))
	}
	for _, d := range res.durationDecls {
		row("duration_declaration", enc(d.File), strconv.Itoa(d.Line), strconv.Itoa(d.Column),
			enc(d.Kind), enc(d.Name), enc(d.PackagePath), "",
			enc(enclosingString(d.Enclosing)), enc(d.Evaluation.Kind), enc(d.Evaluation.Exact), enc(d.ValueExprText))
	}
	for _, u := range res.durationUses {
		row("duration_use", enc(u.File), strconv.Itoa(u.Line), strconv.Itoa(u.Column),
			enc(u.Kind), "", enc(u.Target), enc(u.How),
			enc(enclosingString(u.Enclosing)), enc(u.Evaluation.Kind), enc(u.Evaluation.Exact), enc(u.Text))
	}
	for _, f := range res.unresolved {
		row("unresolved", enc(f.File), strconv.Itoa(f.Line), strconv.Itoa(f.Column),
			"", "", "", "", "", "", enc(f.Reason), enc(f.Text))
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func enclosingString(e enclosingInfo) string {
	switch e.Kind {
	case "package":
		return e.PackagePath
	case "method":
		return e.PackagePath + "." + e.Receiver + "." + e.Name
	default:
		return e.PackagePath + "." + e.Name
	}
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
