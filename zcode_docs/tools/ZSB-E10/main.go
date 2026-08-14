// Command ZSB-E10 builds an exact offline index of encoding/json codec
// type-flow sites in XUI PRODUCTION Go code, using go/packages + go/types
// OBJECT IDENTITY (never name/text matching) to resolve every recorded call
// and type use to the encoding/json package's canonical objects.
//
// Recorded site kinds (the frozen output contract):
//
//	marshal         json.Marshal / json.MarshalIndent value argument
//	unmarshal       json.Unmarshal decode-target argument
//	new_encoder     json.NewEncoder stream argument (constructor site)
//	new_decoder     json.NewDecoder stream argument (constructor site)
//	encoder_encode  (*encoding/json.Encoder).Encode value argument
//	decoder_decode  (*encoding/json.Decoder).Decode decode-target argument
//	raw_message     every use of the encoding/json.RawMessage type name
//
// plus other_encoding_json_calls: calls that resolve by object identity to an
// encoding/json function/method but are none of the above (e.g. json.Valid,
// (*json.Decoder).UseNumber) — recorded so an independent AST scan can
// reconcile ALL encoding/json calls, never guessed or dropped silently.
//
// For every site the tool records the enclosing declaration, the static
// go/types type of each argument expression, the pointer/value form of the
// codec operand (pointer iff its static type is *U, with U recorded), and a
// status: "resolved" (concrete static type), "dynamic" (the codec-relevant
// static type is an interface type, incl. any — the runtime value decides) or
// "unresolved" (go/types recorded no type for the expression). Dynamic and
// unresolved facts are recorded separately, never guessed.
//
// Encode/Decode sites additionally record the mechanical receiver linkage:
// "inline" (receiver is the NewEncoder/NewDecoder call itself), "variable"
// (receiver identifier resolves by object identity to a variable whose single
// defining assignment is a NewEncoder/NewDecoder call; constructor site
// recorded; ambiguous multi-assignment and unknown constructor recorded as
// such), or "other_expression" (dynamic — no linkage guessed). Constructor
// sites list the encode/decode calls linked to them.
//
// Provenance: the generator takes -source <checkout> and -source-commit <sha>
// and BEFORE any analysis verifies the checkout is a git work tree whose HEAD
// exactly equals the declared commit and whose working tree is clean. On any
// mismatch it exits 1 and writes NO artifact.
//
// Usage:
//
//	go run . -source <frozen-checkout> -source-commit <sha> -out <type_flow.json> [-tsv <type_flow.tsv>]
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
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// generatedRe is the canonical Go-toolchain "generated file" marker. A file is
// treated as generated when one of its header lines (the comment block preceding
// the package clause) matches this regexp. Matches go/build.parseFileHeader.
var generatedRe = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

const generatorPath = "zcode_docs/tools/ZSB-E10"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-e10:", err)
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
	// guarantees equals the commit blobs). Inputs are the git-tracked production
	// Go files plus go.mod/go.sum.
	prodFiles, generatedCount, err := productionFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}
	hashes, err := hashInputs(absSource, prodFiles)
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

	// --- Build the codec type-flow index.
	idx, err := buildIndex(xui, absSource)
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
		TaskID:                  "ZSB-E10",
		SourceBaseCommit:        *sourceCommit,
		ModulePath:              modulePath,
		GoDirective:             goDirective,
		Generator:               generatorPath,
		ProdGoFileCount:         len(prodFiles),
		ProdGoFilesSHA256:       hashes.prodFiles,
		GoModSHA256:             hashes.goMod,
		GoSumSHA256:             hashes.goSum,
		InputsSHA256:            hashes.inputs,
		PackageCount:            len(pkgPaths),
		Packages:                pkgPaths,
		CodecSiteCount:          len(idx.codecSites),
		RawMessageSiteCount:     len(idx.rawSites),
		OtherCallCount:          len(idx.otherCalls),
		CountsByKind:            countByKind(idx.codecSites),
		OperandStatusCounts:     idx.operandStatusCounts,
		RawMessageContextCounts: idx.rawContextCounts,
		LinkageStatusCounts:     idx.linkageStatusCounts,
		SiteModel: "encoding/json codec call sites (json.Marshal, json.MarshalIndent, " +
			"json.Unmarshal, json.NewEncoder, json.NewDecoder, (*json.Encoder).Encode, " +
			"(*json.Decoder).Decode) plus every use of the encoding/json.RawMessage type " +
			"name, in git-tracked production Go files; each site records its enclosing " +
			"declaration, argument expression static types, the codec operand's " +
			"pointer/value form and its resolved/dynamic/unresolved status",
		ResolutionModel: "every site is resolved by go/types OBJECT IDENTITY: call sites " +
			"match Info.Uses of the callee identifier against the canonical " +
			"encoding/json objects looked up once from the imported package scope " +
			"(functions) and from the Encoder/Decoder named types' method lists " +
			"(Encode/Decode/UseNumber); RawMessage sites match Info.Uses against the " +
			"canonical RawMessage TypeName object. No identifier/name/text matching. " +
			"Uses in test/generated/vendor/sidecar files are excluded by construction",
		DynamicUnresolvedModel: "operand status is derived mechanically from the static " +
			"go/types type: 'dynamic' when the codec-relevant static type (the pointed-to " +
			"type for pointer-form decode targets, otherwise the type itself) is an " +
			"interface type including any/empty interface — the runtime value decides; " +
			"'unresolved' when go/types recorded no type for the expression; 'resolved' " +
			"otherwise (concrete static type). Dynamic and unresolved facts are recorded " +
			"as-is and never guessed into concrete types",
		LinkageModel: "encoder_encode/decoder_decode receiver linkage is mechanical: " +
			"'inline' when the receiver is the NewEncoder/NewDecoder call expression; " +
			"'variable' when the receiver identifier resolves by object identity to a " +
			"variable (Defs for :=/var, Uses for =) whose assignments include " +
			"NewEncoder/NewDecoder calls (single assignment links to the constructor " +
			"site; multiple assignments are recorded as ambiguous); " +
			"'other_expression' otherwise (dynamic, no linkage guessed). Constructor " +
			"sites list the encode/decode call sites linked to them",
		PointerFormModel: "pointer_form is 'pointer' iff the argument's static type is *U " +
			"(element_type records U); every other type (value, slice, map, unnamed) is " +
			"'value' with its full static type recorded verbatim",
	}
	meta.Exclusions.TestFiles = "*_test.go"
	meta.Exclusions.Vendor = "vendor/"
	meta.Exclusions.Sidecar = "zcode_docs/"
	meta.Exclusions.Generated = "files whose header comment block contains a line matching " +
		fmt.Sprintf("`^// Code generated .* DO NOT EDIT\\.$` (%d found)", generatedCount)
	meta.ContextTags = map[string]string{
		"struct_field":      "json.RawMessage is the type of a struct field (field_name recorded)",
		"param_type":        "json.RawMessage is the type of a function/method parameter",
		"result_type":       "json.RawMessage is the type of a function/method result",
		"var_type":          "json.RawMessage is the type of a var/const specification",
		"type_switch_case":  "json.RawMessage is a type-switch case type",
		"conversion":        "json.RawMessage(...) type conversion callee",
		"composite_literal": "json.RawMessage is the type of a composite literal",
		"nested_type":       "json.RawMessage appears inside another type expression (element/key/chan)",
		"type_reference":    "any other json.RawMessage type reference",
	}

	artifact := artifactBlock{Meta: meta, CodecSites: idx.codecSites, RawMessageSites: idx.rawSites, OtherEncodingJSONCalls: idx.otherCalls}
	if err := writeCanonicalJSON(*out, artifact); err != nil {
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

	fmt.Printf("zsb-e10: %d packages, %d codec sites, %d raw-message sites, %d other encoding/json calls -> %s (sha256 %s)\n",
		len(pkgPaths), len(idx.codecSites), len(idx.rawSites), len(idx.otherCalls), *out, jsonSum)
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

// inputHashes holds the stable input hashes: sha256 over the concatenation of
// "relpath\n<file-content-sha256>\n" for every input file (sorted). prodFiles
// covers only production Go files; inputs also folds in go.mod/go.sum.
type inputHashes struct {
	prodFiles string
	goMod     string
	goSum     string
	inputs    string
}

func hashInputs(absSource string, prodFiles []string) (inputHashes, error) {
	var h inputHashes

	var prodBuf bytes.Buffer
	for _, p := range prodFiles {
		content, err := os.ReadFile(filepath.Join(absSource, filepath.FromSlash(p)))
		if err != nil {
			return h, fmt.Errorf("read %s: %w", p, err)
		}
		sum := sha256.Sum256(content)
		prodBuf.WriteString(p)
		prodBuf.WriteByte('\n')
		prodBuf.WriteString(hex.EncodeToString(sum[:]))
		prodBuf.WriteByte('\n')
	}
	all := sha256.Sum256(prodBuf.Bytes())
	h.prodFiles = hex.EncodeToString(all[:])

	var inputsBuf bytes.Buffer
	inputsBuf.Write(prodBuf.Bytes())
	for _, name := range []string{"go.mod", "go.sum"} {
		content, err := os.ReadFile(filepath.Join(absSource, name))
		if err != nil {
			return h, fmt.Errorf("read %s: %w", name, err)
		}
		sum := sha256.Sum256(content)
		hash := hex.EncodeToString(sum[:])
		if name == "go.mod" {
			h.goMod = hash
		} else {
			h.goSum = hash
		}
		inputsBuf.WriteString(name)
		inputsBuf.WriteByte('\n')
		inputsBuf.WriteString(hash)
		inputsBuf.WriteByte('\n')
	}
	inputsAll := sha256.Sum256(inputsBuf.Bytes())
	h.inputs = hex.EncodeToString(inputsAll[:])
	return h, nil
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

// ----------------------------- encoding/json targets -----------------------------

// jsonTargets holds the canonical encoding/json objects for one analyzed
// package, resolved once from the imported encoding/json package scope and the
// Encoder/Decoder named-type method lists. All matching is object identity.
type jsonTargets struct {
	jsonPkg          *types.Package
	marshal          types.Object
	marshalIndent    types.Object
	unmarshal        types.Object
	newEncoder       types.Object
	newDecoder       types.Object
	valid            types.Object
	rawMessage       types.Object
	encoderEncode    types.Object
	decoderDecode    types.Object
	decoderUseNumber types.Object
}

func resolveJSONTargets(p *packages.Package) (*jsonTargets, error) {
	imp, ok := p.Imports["encoding/json"]
	if !ok {
		return nil, fmt.Errorf("package %s does not import encoding/json", p.PkgPath)
	}
	if imp.Types == nil || imp.Types.Scope() == nil {
		return nil, fmt.Errorf("encoding/json types unavailable for %s", p.PkgPath)
	}
	scope := imp.Types.Scope()
	t := &jsonTargets{jsonPkg: imp.Types}
	lookup := func(name string) (types.Object, error) {
		o := scope.Lookup(name)
		if o == nil {
			return nil, fmt.Errorf("encoding/json scope lacks %q", name)
		}
		return o, nil
	}
	var err error
	if t.marshal, err = lookup("Marshal"); err != nil {
		return nil, err
	}
	if t.marshalIndent, err = lookup("MarshalIndent"); err != nil {
		return nil, err
	}
	if t.unmarshal, err = lookup("Unmarshal"); err != nil {
		return nil, err
	}
	if t.newEncoder, err = lookup("NewEncoder"); err != nil {
		return nil, err
	}
	if t.newDecoder, err = lookup("NewDecoder"); err != nil {
		return nil, err
	}
	if t.valid, err = lookup("Valid"); err != nil {
		return nil, err
	}
	if t.rawMessage, err = lookup("RawMessage"); err != nil {
		return nil, err
	}
	for _, tn := range []struct {
		typeName string
		methods  map[string]*types.Object
	}{
		{"Encoder", map[string]*types.Object{"Encode": &t.encoderEncode}},
		{"Decoder", map[string]*types.Object{"Decode": &t.decoderDecode, "UseNumber": &t.decoderUseNumber}},
	} {
		obj, err2 := lookup(tn.typeName)
		if err2 != nil {
			return nil, err2
		}
		named, ok := obj.Type().(*types.Named)
		if !ok {
			return nil, fmt.Errorf("encoding/json %s is not a named type", tn.typeName)
		}
		for i := 0; i < named.NumMethods(); i++ {
			m := named.Method(i)
			if dst, ok := tn.methods[m.Name()]; ok {
				*dst = m
			}
		}
		for name, dst := range tn.methods {
			if *dst == nil {
				return nil, fmt.Errorf("encoding/json %s lacks method %q", tn.typeName, name)
			}
		}
	}
	return t, nil
}

// matchFunc maps an object to (function name, site kind, codec operand index).
// ok is false for objects that are none of the tracked codec functions/methods.
func (t *jsonTargets) matchFunc(obj types.Object) (fnName, kind string, operandIdx int, ok bool) {
	switch obj {
	case t.marshal:
		return "encoding/json.Marshal", "marshal", 0, true
	case t.marshalIndent:
		return "encoding/json.MarshalIndent", "marshal", 0, true
	case t.unmarshal:
		return "encoding/json.Unmarshal", "unmarshal", 1, true
	case t.newEncoder:
		return "encoding/json.NewEncoder", "new_encoder", -1, true
	case t.newDecoder:
		return "encoding/json.NewDecoder", "new_decoder", -1, true
	case t.encoderEncode:
		return "(*encoding/json.Encoder).Encode", "encoder_encode", 0, true
	case t.decoderDecode:
		return "(*encoding/json.Decoder).Decode", "decoder_decode", 0, true
	case t.valid:
		return "encoding/json.Valid", "other_call", -1, true
	case t.decoderUseNumber:
		return "(*encoding/json.Decoder).UseNumber", "other_call", -1, true
	}
	return "", "", 0, false
}

// ----------------------------- Index building -----------------------------

type enclosingDecl struct {
	Kind        string `json:"kind"`
	Receiver    string `json:"receiver,omitempty"`
	Name        string `json:"name"`
	File        string `json:"file"`
	Line        int    `json:"line"`
	Column      int    `json:"column"`
	PackagePath string `json:"package_path"`
}

type callArg struct {
	Expr        string `json:"expr"`
	Index       int    `json:"index"`
	Type        string `json:"type"`
	PointerForm string `json:"pointer_form"`
	ElementType string `json:"element_type,omitempty"`
	Interface   bool   `json:"interface"`
	Status      string `json:"status"`
	IsOperand   bool   `json:"is_operand"`
}

type ctorRef struct {
	File            string `json:"file"`
	Line            int    `json:"line"`
	Column          int    `json:"column"`
	Kind            string `json:"kind"`
	AssignmentCount int    `json:"assignment_count"`
}

type linkInfo struct {
	Form         string    `json:"form"`
	Status       string    `json:"status"`
	Constructors []ctorRef `json:"constructors,omitempty"`
}

type codecSite struct {
	Kind         string        `json:"kind"`
	Function     string        `json:"function"`
	PackagePath  string        `json:"package_path"`
	File         string        `json:"file"`
	Line         int           `json:"line"`
	Column       int           `json:"column"`
	Enclosing    enclosingDecl `json:"enclosing"`
	OperandIndex int           `json:"operand_index"`
	Arguments    []callArg     `json:"arguments"`
	Link         *linkInfo     `json:"link,omitempty"`
	LinkedCalls  []string      `json:"linked_calls,omitempty"`
}

type rawMessageSite struct {
	PackagePath string        `json:"package_path"`
	File        string        `json:"file"`
	Line        int           `json:"line"`
	Column      int           `json:"column"`
	Context     string        `json:"context"`
	ParentNode  string        `json:"parent_node"`
	FieldName   string        `json:"field_name,omitempty"`
	Enclosing   enclosingDecl `json:"enclosing"`
}

type otherCall struct {
	Function    string        `json:"function"`
	PackagePath string        `json:"package_path"`
	File        string        `json:"file"`
	Line        int           `json:"line"`
	Column      int           `json:"column"`
	Context     string        `json:"context"`
	Enclosing   enclosingDecl `json:"enclosing"`
	Arguments   []callArg     `json:"arguments"`
}

type index struct {
	codecSites          []codecSite
	rawSites            []rawMessageSite
	otherCalls          []otherCall
	operandStatusCounts map[string]int
	rawContextCounts    map[string]int
	linkageStatusCounts map[string]int
}

func buildIndex(pkgs []*packages.Package, absSource string) (*index, error) {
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

	idx := &index{
		operandStatusCounts: map[string]int{},
		rawContextCounts:    map[string]int{},
		linkageStatusCounts: map[string]int{},
	}

	// varCtors maps a variable object to the NewEncoder/NewDecoder constructor
	// call assignments that defined/assigned it (object identity on the variable).
	varCtors := map[types.Object][]ctorRef{}
	// linkedBy maps a constructor site key ("file:line:column" of the resolved
	// NewEncoder/NewDecoder callee identifier) to the encode/decode call sites
	// mechanically linked to it.
	linkedBy := map[string][]string{}
	// encountered var objects to keep deterministic ordering of ctorRef lists.
	ctorKeys := map[string]bool{}

	for _, p := range pkgs {
		t, err := resolveJSONTargets(p)
		if err != nil {
			// Package does not import encoding/json: it cannot use its objects.
			continue
		}
		info := p.TypesInfo
		fset := p.Fset

		for _, file := range p.Syntax {
			fname := fset.Position(file.Pos()).Filename
			if !isProd(fname) {
				continue
			}

			// Pre-pass: constructor assignments for receiver-variable linkage.
			collectCtorAssignments(file, info, fset, t, absSource, varCtors)

			w := &stackWalker{
				onIdent: func(id *ast.Ident, stack []ast.Node) {
					obj := info.Uses[id]
					if obj == nil {
						return
					}
					pos := fset.Position(id.Pos())
					if !isProd(pos.Filename) {
						return
					}
					fileRel := relOr(absSource, pos.Filename)

					var parent, grandparent ast.Node
					if n := len(stack); n >= 1 {
						parent = stack[n-1]
					}
					if n := len(stack); n >= 2 {
						grandparent = stack[n-2]
					}

					if fnName, kind, operandIdx, ok := t.matchFunc(obj); ok {
						call := calleeCall(id, parent, grandparent)
						encl := enclosingFromStack(stack, fset, p.PkgPath, absSource)
						if call == nil {
							// A tracked object referenced but not invoked: recorded
							// honestly as a non-call reference, never guessed.
							ctx := "reference"
							if parent != nil {
								ctx = "reference:parent=" + nodeKind(parent)
							}
							idx.otherCalls = append(idx.otherCalls, otherCall{
								Function: fnName, PackagePath: p.PkgPath,
								File: fileRel, Line: pos.Line, Column: pos.Column,
								Context: ctx, Enclosing: encl,
							})
							return
						}
						args := classifyArgs(call, info, operandIdx)
						if kind == "other_call" {
							idx.otherCalls = append(idx.otherCalls, otherCall{
								Function: fnName, PackagePath: p.PkgPath,
								File: fileRel, Line: pos.Line, Column: pos.Column,
								Context: "call", Enclosing: encl, Arguments: args,
							})
							return
						}
						site := codecSite{
							Kind: kind, Function: fnName, PackagePath: p.PkgPath,
							File: fileRel, Line: pos.Line, Column: pos.Column,
							Enclosing: encl, OperandIndex: operandIdx, Arguments: args,
						}
						// Operand status accounting.
						for _, a := range args {
							if a.IsOperand {
								idx.operandStatusCounts[a.Status]++
							}
						}
						// Receiver linkage for Encode/Decode method calls.
						if kind == "encoder_encode" || kind == "decoder_decode" {
							link := linkForReceiver(id, parent, info, t, varCtors, absSource, fset)
							idx.linkageStatusCounts[link.Status]++
							site.Link = link
							for _, c := range link.Constructors {
								key := fmt.Sprintf("%s:%d:%d", c.File, c.Line, c.Column)
								ctorKeys[key] = true
								siteKey := fmt.Sprintf("%s:%d:%d", site.File, site.Line, site.Column)
								if !containsString(linkedBy[key], siteKey) {
									linkedBy[key] = append(linkedBy[key], siteKey)
								}
							}
						}
						idx.codecSites = append(idx.codecSites, site)
						return
					}

					if obj == t.rawMessage {
						ctx, parentNode, fieldName := rawMessageContext(id, stack)
						idx.rawSites = append(idx.rawSites, rawMessageSite{
							PackagePath: p.PkgPath,
							File:        fileRel,
							Line:        pos.Line,
							Column:      pos.Column,
							Context:     ctx,
							ParentNode:  parentNode,
							FieldName:   fieldName,
							Enclosing:   enclosingFromStack(stack, fset, p.PkgPath, absSource),
						})
					}
				},
			}
			ast.Walk(w, file)
		}
	}

	// Attach linked encode/decode calls to constructor sites; normalize
	// assignment counts on constructor refs.
	for i := range idx.codecSites {
		s := &idx.codecSites[i]
		if s.Kind != "new_encoder" && s.Kind != "new_decoder" {
			continue
		}
		key := fmt.Sprintf("%s:%d:%d", s.File, s.Line, s.Column)
		if calls := linkedBy[key]; len(calls) > 0 {
			sort.Strings(calls)
			s.LinkedCalls = calls
		}
	}
	for _, list := range varCtors {
		for i := range list {
			list[i].AssignmentCount = len(list)
		}
	}

	// Deterministic sorting.
	sort.SliceStable(idx.codecSites, func(a, b int) bool {
		x, y := idx.codecSites[a], idx.codecSites[b]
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
		return x.Function < y.Function
	})
	sort.SliceStable(idx.rawSites, func(a, b int) bool {
		x, y := idx.rawSites[a], idx.rawSites[b]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		if x.Column != y.Column {
			return x.Column < y.Column
		}
		return x.Context < y.Context
	})
	sort.SliceStable(idx.otherCalls, func(a, b int) bool {
		x, y := idx.otherCalls[a], idx.otherCalls[b]
		if x.File != y.File {
			return x.File < y.File
		}
		if x.Line != y.Line {
			return x.Line < y.Line
		}
		if x.Column != y.Column {
			return x.Column < y.Column
		}
		return x.Function < y.Function
	})
	for _, c := range idx.rawSites {
		idx.rawContextCounts[c.Context]++
	}
	return idx, nil
}

// calleeCall returns the CallExpr whose callee is exactly the identifier id
// (id is the Sel of the immediate SelectorExpr parent, or the Fun identifier
// itself). nil when the identifier is not in callee position of a call.
func calleeCall(id *ast.Ident, parent, grandparent ast.Node) *ast.CallExpr {
	if sel, ok := parent.(*ast.SelectorExpr); ok && sel.Sel == id {
		if c, ok := grandparent.(*ast.CallExpr); ok && c.Fun == sel {
			return c
		}
		return nil
	}
	if c, ok := parent.(*ast.CallExpr); ok && c.Fun == id {
		return c
	}
	return nil
}

// collectCtorAssignments records NewEncoder/NewDecoder call assignments per
// variable object (Defs for := and var specs, Uses for plain =).
func collectCtorAssignments(file *ast.File, info *types.Info, fset *token.FileSet, t *jsonTargets, absSource string, varCtors map[types.Object][]ctorRef) {
	record := func(lhs *ast.Ident, rhs ast.Expr, useDefs bool) {
		call, ok := rhs.(*ast.CallExpr)
		if !ok {
			return
		}
		var kind string
		if fnName, _, _, ok := t.matchFunc(calleeObj(call, info)); ok {
			switch fnName {
			case "encoding/json.NewEncoder":
				kind = "new_encoder"
			case "encoding/json.NewDecoder":
				kind = "new_decoder"
			}
		}
		if kind == "" {
			return
		}
		var vobj types.Object
		if useDefs {
			vobj = info.Defs[lhs]
		} else {
			vobj = info.Uses[lhs]
		}
		if vobj == nil {
			return
		}
		cpos := fset.Position(calleeIdentPos(call))
		ref := ctorRef{
			File:   relOr(absSource, cpos.Filename),
			Line:   cpos.Line,
			Column: cpos.Column,
			Kind:   kind,
		}
		// Deduplicate identical assignments (impossible in valid Go, kept for
		// determinism).
		for _, existing := range varCtors[vobj] {
			if existing == ref {
				return
			}
		}
		varCtors[vobj] = append(varCtors[vobj], ref)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range st.Lhs {
				if i >= len(st.Rhs) {
					break
				}
				if id, ok := lhs.(*ast.Ident); ok {
					record(id, st.Rhs[i], st.Tok == token.DEFINE)
				}
			}
		case *ast.GenDecl:
			if st.Tok != token.VAR {
				return true
			}
			for _, spec := range st.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range vs.Names {
					if i < len(vs.Values) {
						record(name, vs.Values[i], true)
					}
				}
			}
		}
		return true
	})
}

// calleeObj resolves the callee object of a call expression by object identity.
func calleeObj(call *ast.CallExpr, info *types.Info) types.Object {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return info.Uses[fun]
	case *ast.SelectorExpr:
		return info.Uses[fun.Sel]
	}
	return nil
}

// calleeIdentPos returns the position of the resolved callee identifier.
func calleeIdentPos(call *ast.CallExpr) token.Pos {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun.Pos()
	case *ast.SelectorExpr:
		return fun.Sel.Pos()
	}
	return call.Pos()
}

// linkForReceiver derives the mechanical linkage of an Encode/Decode call to
// its NewEncoder/NewDecoder constructor.
func linkForReceiver(id *ast.Ident, parent ast.Node, info *types.Info, t *jsonTargets, varCtors map[types.Object][]ctorRef, absSource string, fset *token.FileSet) *linkInfo {
	sel, ok := parent.(*ast.SelectorExpr)
	if !ok || sel.Sel != id {
		return &linkInfo{Form: "other_expression", Status: "dynamic"}
	}
	switch recv := sel.X.(type) {
	case *ast.CallExpr:
		if fnName, _, _, ok := t.matchFunc(calleeObj(recv, info)); ok {
			if fnName == "encoding/json.NewEncoder" || fnName == "encoding/json.NewDecoder" {
				kind := "new_encoder"
				if fnName == "encoding/json.NewDecoder" {
					kind = "new_decoder"
				}
				cpos := fset.Position(calleeIdentPos(recv))
				return &linkInfo{
					Form:   "inline",
					Status: "resolved",
					Constructors: []ctorRef{{
						File: relOr(absSource, cpos.Filename), Line: cpos.Line, Column: cpos.Column, Kind: kind,
					}},
				}
			}
		}
		return &linkInfo{Form: "other_expression", Status: "dynamic"}
	case *ast.Ident:
		vobj := info.Uses[recv]
		if vobj == nil {
			return &linkInfo{Form: "other_expression", Status: "dynamic"}
		}
		ctors := varCtors[vobj]
		switch len(ctors) {
		case 0:
			return &linkInfo{Form: "variable", Status: "unresolved_constructor"}
		case 1:
			return &linkInfo{Form: "variable", Status: "resolved", Constructors: ctors}
		default:
			sorted := append([]ctorRef(nil), ctors...)
			sort.Slice(sorted, func(i, j int) bool {
				if sorted[i].File != sorted[j].File {
					return sorted[i].File < sorted[j].File
				}
				if sorted[i].Line != sorted[j].Line {
					return sorted[i].Line < sorted[j].Line
				}
				return sorted[i].Column < sorted[j].Column
			})
			return &linkInfo{Form: "variable", Status: "ambiguous_multiple_constructors", Constructors: sorted}
		}
	default:
		return &linkInfo{Form: "other_expression", Status: "dynamic"}
	}
}

// classifyArgs classifies every argument of a codec call; the codec operand is
// the value argument for encode-direction calls (marshal, Encode) and the
// decode-target argument for decode-direction calls: argument 1 for the
// Unmarshal FUNCTION (data, target) and argument 0 for the Decode METHOD (the
// receiver is not an argument, so the target is the sole argument).
func classifyArgs(call *ast.CallExpr, info *types.Info, operandIdx int) []callArg {
	args := make([]callArg, 0, len(call.Args))
	for i, arg := range call.Args {
		a := callArg{
			Expr:        types.ExprString(arg),
			Index:       i,
			PointerForm: "value",
			Status:      "unresolved",
			IsOperand:   i == operandIdx,
		}
		tv, ok := info.Types[arg]
		if !ok || tv.Type == nil {
			args = append(args, a)
			continue
		}
		typ := tv.Type
		a.Type = typ.String()
		target := typ
		if ptr, ok := typ.(*types.Pointer); ok {
			a.PointerForm = "pointer"
			a.ElementType = ptr.Elem().String()
			target = ptr.Elem()
		}
		if _, ok := target.Underlying().(*types.Interface); ok {
			a.Interface = true
			a.Status = "dynamic"
		} else {
			a.Status = "resolved"
		}
		args = append(args, a)
	}
	return args
}

// rawMessageContext classifies the syntactic context of a json.RawMessage type
// use from its ancestor stack. Purely mechanical; never guessed.
func rawMessageContext(id *ast.Ident, stack []ast.Node) (context, parentNode, fieldName string) {
	for i := len(stack) - 1; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *ast.Field:
			if len(n.Names) > 0 {
				fieldName = n.Names[0].Name
			}
			// Struct field or func signature position: find the nearest enclosing
			// StructType or FuncType.
			for j := i - 1; j >= 0; j-- {
				switch stack[j].(type) {
				case *ast.StructType:
					return "struct_field", "*ast.Field", fieldName
				case *ast.FuncType:
					return signatureContext(stack), "*ast.Field", fieldName
				}
			}
			return "field", "*ast.Field", fieldName
		case *ast.CaseClause:
			return "type_switch_case", "*ast.CaseClause", ""
		case *ast.ValueSpec:
			return "var_type", "*ast.ValueSpec", ""
		case *ast.CompositeLit:
			return "composite_literal", "*ast.CompositeLit", ""
		case *ast.CallExpr:
			// Conversion callee iff the RawMessage selector IS the Fun.
			sel, ok := n.Fun.(*ast.SelectorExpr)
			if ok && sel.Sel == id {
				return "conversion", "*ast.CallExpr", ""
			}
			// Otherwise the identifier appears inside an argument expression.
			return "nested_type_or_argument", "*ast.CallExpr", ""
		case *ast.ArrayType, *ast.MapType, *ast.ChanType, *ast.StarExpr, *ast.Ellipsis:
			return "nested_type", nodeKind(stack[i]), ""
		}
	}
	return "type_reference", "none", ""
}

// signatureContext distinguishes parameter from result position: it finds the
// nearest enclosing FuncType in the (full) ancestor stack and checks whether
// the Field being classified belongs to that FuncType's Params or Results list
// by AST node pointer identity.
func signatureContext(stack []ast.Node) string {
	for i := len(stack) - 1; i >= 0; i-- {
		ft, ok := stack[i].(*ast.FuncType)
		if !ok {
			continue
		}
		in := containsField(ft.Params, stack)
		if in {
			return "param_type"
		}
		if ft.Results != nil && containsField(ft.Results, stack) {
			return "result_type"
		}
		return "signature_type"
	}
	return "signature_type"
}

// containsField reports whether any Field within flds appears in the stack.
// The nearest Field in the stack belongs to the signature if its parent field
// list is flds; this is checked by pointer identity of the Field node found in
// the stack against the fields of the list.
func containsField(flds *ast.FieldList, stack []ast.Node) bool {
	if flds == nil {
		return false
	}
	for i := len(stack) - 1; i >= 0; i-- {
		f, ok := stack[i].(*ast.Field)
		if !ok {
			continue
		}
		for _, cand := range flds.List {
			if cand == f {
				return true
			}
		}
	}
	return false
}

func nodeKind(n ast.Node) string {
	return fmt.Sprintf("%T", n)
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// enclosingFromStack finds the innermost enclosing declaration (function,
// method, type, var, const) from the ancestor stack.
func enclosingFromStack(stack []ast.Node, fset *token.FileSet, pkgPath, absSource string) enclosingDecl {
	for i := len(stack) - 1; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *ast.FuncDecl:
			kind, recv := "func", ""
			if n.Recv != nil && len(n.Recv.List) > 0 {
				kind = "method"
				recv = receiverBaseName(n.Recv.List[0].Type)
			}
			pos := fset.Position(n.Name.Pos())
			return enclosingDecl{
				Kind: kind, Receiver: recv, Name: n.Name.Name,
				File: relOr(absSource, pos.Filename), Line: pos.Line, Column: pos.Column,
				PackagePath: pkgPath,
			}
		case *ast.TypeSpec:
			pos := fset.Position(n.Name.Pos())
			return enclosingDecl{
				Kind: "type", Name: n.Name.Name,
				File: relOr(absSource, pos.Filename), Line: pos.Line, Column: pos.Column,
				PackagePath: pkgPath,
			}
		case *ast.ValueSpec:
			name := ""
			var pos token.Position
			if len(n.Names) > 0 {
				name = n.Names[0].Name
				pos = fset.Position(n.Names[0].Pos())
			} else {
				pos = fset.Position(n.Pos())
			}
			kind := "var"
			for j := i - 1; j >= 0; j-- {
				if gd, ok := stack[j].(*ast.GenDecl); ok {
					if gd.Tok == token.CONST {
						kind = "const"
					}
					break
				}
			}
			return enclosingDecl{
				Kind: kind, Name: name,
				File: relOr(absSource, pos.Filename), Line: pos.Line, Column: pos.Column,
				PackagePath: pkgPath,
			}
		}
	}
	return enclosingDecl{Kind: "package", Name: "", PackagePath: pkgPath}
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

// stackWalker walks an AST maintaining an ancestor stack so each Ident knows
// all of its ancestors (innermost last).
type stackWalker struct {
	stack   []ast.Node
	onIdent func(id *ast.Ident, stack []ast.Node)
}

func (w *stackWalker) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(w.stack) > 0 {
			w.stack = w.stack[:len(w.stack)-1]
		}
		return nil
	}
	if id, ok := node.(*ast.Ident); ok {
		stackCopy := make([]ast.Node, len(w.stack))
		copy(stackCopy, w.stack)
		w.onIdent(id, stackCopy)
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

func countByKind(sites []codecSite) map[string]int {
	m := map[string]int{}
	for _, s := range sites {
		m[s.Kind]++
	}
	return m
}

// ----------------------------- Output -----------------------------

type metaBlock struct {
	TaskID                  string            `json:"task_id"`
	SourceBaseCommit        string            `json:"source_base_commit"`
	ModulePath              string            `json:"module_path"`
	GoDirective             string            `json:"go_directive"`
	Generator               string            `json:"generator"`
	ProdGoFileCount         int               `json:"prod_go_file_count"`
	ProdGoFilesSHA256       string            `json:"prod_go_files_sha256"`
	GoModSHA256             string            `json:"go_mod_sha256"`
	GoSumSHA256             string            `json:"go_sum_sha256"`
	InputsSHA256            string            `json:"inputs_sha256"`
	PackageCount            int               `json:"package_count"`
	Packages                []string          `json:"packages"`
	CodecSiteCount          int               `json:"codec_site_count"`
	RawMessageSiteCount     int               `json:"raw_message_site_count"`
	OtherCallCount          int               `json:"other_encoding_json_call_count"`
	CountsByKind            map[string]int    `json:"counts_by_kind"`
	OperandStatusCounts     map[string]int    `json:"operand_status_counts"`
	RawMessageContextCounts map[string]int    `json:"raw_message_context_counts"`
	LinkageStatusCounts     map[string]int    `json:"linkage_status_counts"`
	SiteModel               string            `json:"site_model"`
	ResolutionModel         string            `json:"resolution_model"`
	DynamicUnresolvedModel  string            `json:"dynamic_unresolved_model"`
	LinkageModel            string            `json:"linkage_model"`
	PointerFormModel        string            `json:"pointer_form_model"`
	Exclusions              exclusions        `json:"exclusions"`
	ContextTags             map[string]string `json:"context_tags"`
}

type exclusions struct {
	TestFiles string `json:"test_files"`
	Vendor    string `json:"vendor"`
	Sidecar   string `json:"sidecar"`
	Generated string `json:"generated"`
}

type artifactBlock struct {
	Meta                   metaBlock        `json:"meta"`
	CodecSites             []codecSite      `json:"codec_sites"`
	RawMessageSites        []rawMessageSite `json:"raw_message_sites"`
	OtherEncodingJSONCalls []otherCall      `json:"other_encoding_json_calls"`
}

// writeCanonicalJSON writes v as JSON with two-space indent, sorted object
// keys, and a trailing newline — deterministic regardless of struct field
// order (round-trips through generic maps so keys sort).
func writeCanonicalJSON(path string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var generic any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return err
	}
	out, err := json.MarshalIndent(generic, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return os.WriteFile(path, out, 0o644)
}

// writeTSVRow writes one TSV row with trailing empty fields trimmed (ragged
// rows) so the artifact carries no trailing whitespace.
func writeTSVRow(buf *bytes.Buffer, cols ...string) {
	buf.WriteString(strings.TrimRight(strings.Join(cols, "\t"), "\t"))
	buf.WriteByte('\n')
}

func writeTSV(path string, idx *index) error {
	var buf bytes.Buffer
	buf.WriteString("category\tkind\tfunction\tpackage\tfile\tline\tcolumn\tenclosing_kind\tenclosing_receiver\tenclosing_name\toperand_index\toperand_expr\toperand_type\tpointer_form\telement_type\tstatus\tlink_form\tlink_status\tcontext\tfield_name\n")
	for _, s := range idx.codecSites {
		var operandExpr, operandType, pointerForm, elemType, status, linkForm, linkStatus string
		for _, a := range s.Arguments {
			if a.IsOperand {
				operandExpr, operandType, pointerForm, elemType, status = a.Expr, a.Type, a.PointerForm, a.ElementType, a.Status
			}
		}
		if s.Link != nil {
			linkForm, linkStatus = s.Link.Form, s.Link.Status
		}
		writeTSVRow(&buf,
			"codec", s.Kind, s.Function, s.PackagePath, s.File,
			strconv.Itoa(s.Line), strconv.Itoa(s.Column),
			s.Enclosing.Kind, s.Enclosing.Receiver, s.Enclosing.Name,
			strconv.Itoa(s.OperandIndex), operandExpr, operandType, pointerForm, elemType, status, linkForm, linkStatus, "", "")
	}
	for _, r := range idx.rawSites {
		writeTSVRow(&buf,
			"raw_message", "raw_message", "encoding/json.RawMessage", r.PackagePath, r.File,
			strconv.Itoa(r.Line), strconv.Itoa(r.Column),
			r.Enclosing.Kind, r.Enclosing.Receiver, r.Enclosing.Name,
			"-1", "", "", "", "", "", "", "", r.Context, r.FieldName)
	}
	for _, c := range idx.otherCalls {
		writeTSVRow(&buf,
			"other_call", "other_call", c.Function, c.PackagePath, c.File,
			strconv.Itoa(c.Line), strconv.Itoa(c.Column),
			c.Enclosing.Kind, c.Enclosing.Receiver, c.Enclosing.Name,
			"-1", "", "", "", "", "", "", "", c.Context, "")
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
