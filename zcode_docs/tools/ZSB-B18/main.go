// Command zsb-b18-gen builds the Go source-test pairing map (ZSB-B18) by static
// AST analysis only. For each production (non _test.go) file it lists the
// nearby test files (same directory) and, for each top-level symbol declared in
// the production file, whether the symbol's name token appears as an identifier
// reference in any nearby test file.
//
// This is mechanical name-token navigation: "empty stays empty", no coverage
// judgment is made.
//
// Determinism: input .go files walked in sorted order; all maps/slices sorted
// before marshalling; no timestamps or absolute paths are written.
//
// Provenance: before scanning, the source root must be a clean git checkout
// whose HEAD exactly equals -source-commit. The declared commit and the scanned
// tree are therefore never independent; any mismatch, dirty tree, or missing
// commit is a hard error and no artifact is produced.
//
// Usage:
//
//	zsb-b18-gen -source <source-root> -out <artifact.json> -source-commit <sha>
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
	"sort"
	"strings"
)

type symbol struct {
	Name               string   `json:"name"`
	Kind               string   `json:"kind"`
	Line               int      `json:"line"`
	Exported           bool     `json:"exported"`
	ReceiverType       string   `json:"receiver_type,omitempty"`
	ReferencedInTest   bool     `json:"referenced_in_any_test"`
	ReferencingTests   []string `json:"referencing_test_files,omitempty"`
}

type pairing struct {
	ProductionFile      string   `json:"production_file"`
	ProductionPackage   string   `json:"production_package"`
	NearbyTestFiles     []string `json:"nearby_test_files"`
	Symbols             []symbol `json:"symbols"`
	SymbolsTotal        int      `json:"symbols_total"`
	SymbolsReferenced   int      `json:"symbols_referenced"`
}

type testFileInfo struct {
	File    string `json:"file"`
	Package string `json:"package"`
}

type pkgGroup struct {
	Dir              string         `json:"dir"`
	ProductionPkgs   []string       `json:"production_package_names"`
	ProductionFiles  []string       `json:"production_files"`
	TestFiles        []testFileInfo `json:"test_files"`
	Pairings         []pairing      `json:"pairings"`
}

type summary struct {
	Packages                int `json:"packages"`
	ProductionFiles         int `json:"production_files"`
	TestFiles               int `json:"test_files"`
	ProductionSymbols       int `json:"production_symbols"`
	SymbolsReferencedInTest int `json:"symbols_referenced_in_test"`
	ProductionFilesNoTests  int `json:"production_files_without_tests"`
	TestOnlyFiles           int `json:"test_only_files"`
}

type artifact struct {
	Meta struct {
		TaskID           string `json:"task_id"`
		Generator        string `json:"generator"`
		SourceBaseCommit string `json:"source_base_commit"`
		ModulePath       string `json:"module_path"`
		GoDirective      string `json:"go_directive"`
		Input            struct {
			GoFileCount int      `json:"go_file_count"`
			GoFilesSHA  string   `json:"go_files_sha256"`
			Exclusions  []string `json:"exclusions"`
			ScopeRule   string   `json:"scope_rule"`
		} `json:"input"`
		DetectionRules struct {
			PairingRule   string `json:"pairing_rule"`
			SymbolRule    string `json:"symbol_rule"`
			ReferenceRule string `json:"reference_rule"`
		} `json:"detection_rules"`
		Note string `json:"note"`
	} `json:"meta"`
	Packages                []pkgGroup `json:"packages"`
	ProductionFilesNoTests  []string   `json:"production_files_without_tests"`
	TestOnlyFiles           []string   `json:"test_only_files"`
	Summary                 summary    `json:"summary"`
}

func main() {
	var sourceRoot, outPath, sourceCommit string
	flag.StringVar(&sourceRoot, "source", "", "source root (frozen checkout)")
	flag.StringVar(&outPath, "out", "", "output artifact json path")
	flag.StringVar(&sourceCommit, "source-commit", "", "frozen source base commit sha")
	flag.Parse()
	if sourceRoot == "" || outPath == "" {
		fmt.Fprintln(os.Stderr, "usage: zsb-b18-gen -source <root> -out <json> -source-commit <sha>")
		os.Exit(2)
	}

	// Provenance binding: the scanned tree MUST be a clean git checkout whose
	// HEAD exactly equals the declared frozen source commit, so the .go files
	// read from disk are identical to the declared source base. The declared
	// commit and the scanned tree are never independent. Fail hard otherwise.
	verifyProvenance(sourceRoot, sourceCommit)

	modulePath, goDirective := readGoMod(filepath.Join(sourceRoot, "go.mod"))

	// Collect .go files grouped by directory (repo-relative).
	dirFiles := map[string][]string{} // dir -> sorted relpaths
	var allGo []string
	_ = filepath.Walk(sourceRoot, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, rerr := filepath.Rel(sourceRoot, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		dirFiles[filepath.ToSlash(filepath.Dir(rel))] = append(dirFiles[filepath.ToSlash(filepath.Dir(rel))], rel)
		allGo = append(allGo, rel)
		return nil
	})
	sort.Strings(allGo)

	// Aggregate input hash (sorted relpath + file sha).
	h := sha256.New()
	for _, rel := range allGo {
		b, err := os.ReadFile(filepath.Join(sourceRoot, rel))
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", rel, err)
			os.Exit(1)
		}
		sh := sha256.Sum256(b)
		h.Write([]byte(rel + "\n" + hex.EncodeToString(sh[:]) + "\n"))
	}
	goFilesSHA := hex.EncodeToString(h.Sum(nil))

	fset := token.NewFileSet()
	var dirs []string
	for d := range dirFiles {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	packages := []pkgGroup{}
	prodFilesNoTests, testOnlyFiles := []string{}, []string{}
	var totalProdFiles, totalTestFiles, totalSyms, totalRef, prodNoTestCount int

	for _, dir := range dirs {
		files := dirFiles[dir]
		sort.Strings(files)
		var prodRels, testRels []string
		for _, rel := range files {
			if strings.HasSuffix(rel, "_test.go") {
				testRels = append(testRels, rel)
			} else {
				prodRels = append(prodRels, rel)
			}
		}
		gr := pkgGroup{
			Dir:             dir,
			ProductionPkgs:  []string{},
			ProductionFiles: []string{},
			TestFiles:       []testFileInfo{},
			Pairings:        []pairing{},
		}

		// Test reference sets per test file.
		testRefSets := map[string]map[string]bool{} // testRel -> set of ident names
		var testInfos []testFileInfo
		for _, trel := range testRels {
			tf, err := parseFile(fset, sourceRoot, trel)
			if err != nil {
				fmt.Fprintf(os.Stderr, "parse %s: %v\n", trel, err)
				continue
			}
			testInfos = append(testInfos, testFileInfo{File: trel, Package: tf.pkgName})
			testRefSets[trel] = tf.refSet
			gr.TestFiles = append(gr.TestFiles, testFileInfo{File: trel, Package: tf.pkgName})
		}
		sort.Slice(gr.TestFiles, func(i, j int) bool { return gr.TestFiles[i].File < gr.TestFiles[j].File })

		nearby := make([]string, 0, len(testRels))
		for _, t := range gr.TestFiles {
			nearby = append(nearby, t.File)
		}

		// Production package names.
		prodPkgs := map[string]bool{}
		for _, prel := range prodRels {
			pf, err := parseFile(fset, sourceRoot, prel)
			if err != nil {
				fmt.Fprintf(os.Stderr, "parse %s: %v\n", prel, err)
				continue
			}
			prodPkgs[pf.pkgName] = true
			gr.ProductionFiles = append(gr.ProductionFiles, prel)
			totalProdFiles++

			p := pairing{ProductionFile: prel, ProductionPackage: pf.pkgName, NearbyTestFiles: nearby, Symbols: []symbol{}}
			for _, s := range pf.syms {
				s.ReferencingTests = []string{}
				for _, trel := range nearby {
					if set, ok := testRefSets[trel]; ok && set[s.Name] {
						s.ReferencedInTest = true
						s.ReferencingTests = append(s.ReferencingTests, trel)
					}
				}
				sort.Strings(s.ReferencingTests)
				p.SymbolsTotal++
				if s.ReferencedInTest {
					p.SymbolsReferenced++
				}
				p.Symbols = append(p.Symbols, s)
				totalSyms++
			}
			// Sort symbols by line then name for determinism.
			sort.SliceStable(p.Symbols, func(i, j int) bool {
				if p.Symbols[i].Line != p.Symbols[j].Line {
					return p.Symbols[i].Line < p.Symbols[j].Line
				}
				return p.Symbols[i].Name < p.Symbols[j].Name
			})
			totalRef += p.SymbolsReferenced
			gr.Pairings = append(gr.Pairings, p)

			if len(nearby) == 0 {
				prodFilesNoTests = append(prodFilesNoTests, prel)
				prodNoTestCount++
			}
		}
		for pk := range prodPkgs {
			gr.ProductionPkgs = append(gr.ProductionPkgs, pk)
		}
		sort.Strings(gr.ProductionPkgs)
		sort.Strings(gr.ProductionFiles)

		// Test-only files: test files in a dir with no production files.
		if len(prodRels) == 0 {
			for _, trel := range testRels {
				testOnlyFiles = append(testOnlyFiles, trel)
			}
		}
		totalTestFiles += len(testRels)

		packages = append(packages, gr)
	}
	sort.Strings(prodFilesNoTests)
	sort.Strings(testOnlyFiles)

	art := artifact{}
	art.Meta.TaskID = "ZSB-B18"
	art.Meta.Generator = "zsb-b18-gen (static Go source-test pairing map)"
	art.Meta.SourceBaseCommit = sourceCommit
	art.Meta.ModulePath = modulePath
	art.Meta.GoDirective = goDirective
	art.Meta.Input.GoFileCount = len(allGo)
	art.Meta.Input.GoFilesSHA = goFilesSHA
	art.Meta.Input.Exclusions = []string{"none (no vendor/ at frozen base; reference_projects has no .go files)"}
	art.Meta.Input.ScopeRule = "all *.go under module root at frozen source base"
	art.Meta.DetectionRules.PairingRule = "a production file's nearby tests = all *_test.go files in the same directory (white-box and black-box)"
	art.Meta.DetectionRules.SymbolRule = "top-level declarations: funcs, methods (with receiver type), types, vars, consts"
	art.Meta.DetectionRules.ReferenceRule = "a symbol is referenced in a test file iff its name token appears as any ast.Ident (incl. selector names) in that test file; incidental matches on generic names are possible and reported without coverage judgment"
	art.Meta.Note = "Mechanical name-token navigation; empty stays empty; no coverage judgment. Paths are repo-relative."

	art.Packages = packages
	art.ProductionFilesNoTests = prodFilesNoTests
	art.TestOnlyFiles = testOnlyFiles
	art.Summary = summary{
		Packages: len(packages), ProductionFiles: totalProdFiles, TestFiles: totalTestFiles,
		ProductionSymbols: totalSyms, SymbolsReferencedInTest: totalRef,
		ProductionFilesNoTests: prodNoTestCount, TestOnlyFiles: len(testOnlyFiles),
	}

	// Sort packages by dir for determinism.
	sort.SliceStable(art.Packages, func(i, j int) bool { return art.Packages[i].Dir < art.Packages[j].Dir })

	buf, err := json.MarshalIndent(art, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal: %v\n", err)
		os.Exit(1)
	}
	buf = append(buf, '\n')
	if err := os.WriteFile(outPath, buf, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", outPath, err)
		os.Exit(1)
	}
	fmt.Printf("ZSB-B18 files=%d packages=%d prod=%d test=%d symbols=%d referenced=%d prod_no_tests=%d test_only=%d input_sha256=%s\n",
		len(allGo), len(packages), totalProdFiles, totalTestFiles, totalSyms, totalRef,
		prodNoTestCount, len(testOnlyFiles), goFilesSHA)
}

type parsed struct {
	pkgName string
	syms    []symbol
	refSet  map[string]bool
}

func parseFile(fset *token.FileSet, sourceRoot, rel string) (*parsed, error) {
	path := filepath.Join(sourceRoot, rel)
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	p := &parsed{pkgName: f.Name.Name, refSet: map[string]bool{}}
	isTest := strings.HasSuffix(rel, "_test.go")

	if isTest {
		// Collect all identifier names referenced in the test file.
		ast.Inspect(f, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				p.refSet[id.Name] = true
			}
			return true
		})
		return p, nil
	}

	// Production file: extract top-level symbols.
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			kind := "func"
			recv := ""
			if d.Recv != nil && len(d.Recv.List) == 1 {
				kind = "method"
				recv = renderType(fset, d.Recv.List[0].Type)
			}
			if d.Name.Name == "" {
				continue
			}
			p.syms = append(p.syms, symbol{
				Name: d.Name.Name, Kind: kind,
				Line: fset.Position(d.Name.Pos()).Line,
				Exported: d.Name.IsExported(), ReceiverType: recv,
			})
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE:
				for _, sp := range d.Specs {
					ts := sp.(*ast.TypeSpec)
					p.syms = append(p.syms, symbol{
						Name: ts.Name.Name, Kind: "type",
						Line:     fset.Position(ts.Name.Pos()).Line,
						Exported: ts.Name.IsExported(),
					})
				}
			case token.VAR:
				for _, sp := range d.Specs {
					vs := sp.(*ast.ValueSpec)
					for _, nm := range vs.Names {
						if nm.Name == "" {
							continue
						}
						p.syms = append(p.syms, symbol{
							Name: nm.Name, Kind: "var",
							Line: fset.Position(nm.Pos()).Line, Exported: nm.IsExported(),
						})
					}
				}
			case token.CONST:
				for _, sp := range d.Specs {
					vs := sp.(*ast.ValueSpec)
					for _, nm := range vs.Names {
						if nm.Name == "" {
							continue
						}
						p.syms = append(p.syms, symbol{
							Name: nm.Name, Kind: "const",
							Line: fset.Position(nm.Pos()).Line, Exported: nm.IsExported(),
						})
					}
				}
			}
		}
	}
	return p, nil
}

func renderType(fset *token.FileSet, node ast.Node) string {
	var b strings.Builder
	if err := printer.Fprint(&b, fset, node); err != nil {
		return ""
	}
	return b.String()
}

// verifyProvenance binds the artifact's declared source commit to the actual
// scanned tree. The source root must be a git work tree whose HEAD equals the
// declared commit exactly and whose working tree is clean, which guarantees the
// on-disk files equal the declared source base. Any missing or mismatched
// provenance is a hard error (exit 1); it never silently scans a different tree.
func verifyProvenance(sourceRoot, declaredCommit string) {
	if declaredCommit == "" {
		die("provenance binding requires -source-commit (the frozen source commit)")
	}
	if out, err := gitOutput(sourceRoot, "rev-parse", "--is-inside-work-tree"); err != nil || strings.TrimSpace(out) != "true" {
		die("provenance: source %q is not a git work tree", sourceRoot)
	}
	head, err := gitOutput(sourceRoot, "rev-parse", "HEAD")
	if err != nil {
		die("provenance: cannot resolve HEAD in %q: %v", sourceRoot, err)
	}
	head = strings.TrimSpace(head)
	if head != declaredCommit {
		die("provenance mismatch: source HEAD %s != declared source-commit %s", head, declaredCommit)
	}
	st, err := gitOutput(sourceRoot, "status", "--porcelain")
	if err != nil {
		die("provenance: git status failed in %q: %v", sourceRoot, err)
	}
	if strings.TrimSpace(st) != "" {
		die("provenance: source tree is not clean (checkout %s cleanly before scanning)", declaredCommit)
	}
}

func gitOutput(sourceRoot string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", sourceRoot}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s", strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func die(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "zsb-b18-gen: "+format+"\n", a...)
	os.Exit(1)
}

func readGoMod(path string) (modulePath, goDirective string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "module ") {
			modulePath = strings.TrimSpace(strings.TrimPrefix(t, "module "))
		}
		if strings.HasPrefix(t, "go ") {
			goDirective = strings.TrimSpace(strings.TrimPrefix(t, "go "))
		}
	}
	return modulePath, goDirective
}
