// ZSB-B11 — Go exported declaration index builder.
//
// Produces a deterministic exported-symbol → file/line/package/kind index of the
// Go module at a frozen read-only source-base commit, using the Go AST
// (go/parser + go/ast) over tracked production (non-test) Go files.
//
// Determinism: only import paths, module-relative file paths, line numbers,
// symbol names and kinds are written. No absolute paths, timestamps or
// environment data appear in output. Records are sorted; two runs over the same
// source commit + Go version produce byte-identical output.
//
// Usage:
//
//	go run . --repo <git-repo> --source-base <commit> --out <artifacts-dir>
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

type Decl struct {
	Package  string `json:"package"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	IsMethod bool   `json:"is_method"`
	Receiver string `json:"receiver"`
}

type Summary struct {
	TaskID              string            `json:"task_id"`
	Issue               int               `json:"issue"`
	SourceBase          string            `json:"source_base"`
	SourceTreeSHA       string            `json:"source_tree_sha"`
	ModulePath          string            `json:"module_path"`
	GoVersion           string            `json:"go_version"`
	Tool                string            `json:"tool"`
	ProductionGoFiles   int               `json:"production_go_files"`
	PackagesWithExports int               `json:"packages_with_exports"`
	DeclTotal           int               `json:"decl_total"`
	ByKind              map[string]int    `json:"by_kind"`
	ByKindDistinctName  map[string]int    `json:"by_kind_distinct_name"`
	SampleASTDocAgree   *ASTDocAgreement  `json:"sample_ast_doc_agreement"`
	Artifacts           map[string]string `json:"artifacts"`
}

type ASTDocAgreement struct {
	Package         string   `json:"package"`
	ASTExportedCount int     `json:"ast_exported_count"`
	DocSymbolCount  int      `json:"doc_symbol_count"`
	Common          int      `json:"common"`
	ASTSubsetOfDoc  bool     `json:"ast_subset_of_doc"`
	DocExtraSamples []string `json:"doc_extra_samples"` // doc names not in AST (e.g. embedded methods)
	SampleMatches   []string `json:"sample_matches"`
}

func mustRun(name string, args ...string) []byte {
	var out bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "command failed: %s %v\n", name, args)
		os.Exit(1)
	}
	return out.Bytes()
}

func sourceTreeSHA(repo, commit string) string {
	return strings.TrimSpace(string(mustRun("git", "-C", repo, "rev-parse", commit+"^{tree}")))
}

func extractTree(repo, commit, dest string) {
	cmd := exec.Command("git", "-C", repo, "archive", commit)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tar := exec.Command("tar", "-x", "-C", dest)
	tar.Stdin = stdout
	tar.Stderr = os.Stderr
	if err := tar.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := cmd.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func goVersion() string {
	return strings.TrimSpace(string(mustRun("go", "version")))
}

func readModulePath(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "read go.mod:", err)
		os.Exit(1)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module"))
		}
	}
	fmt.Fprintln(os.Stderr, "no module directive in go.mod")
	os.Exit(1)
	return ""
}

func isExported(name string) bool {
	if name == "" {
		return false
	}
	r := []rune(name)
	return unicode.IsUpper(r[0])
}

// recvType returns a short string for a method receiver type, e.g. "Server".
func recvType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return recvType(t.X)
	case *ast.IndexExpr:
		return recvType(t.X)
	case *ast.IndexListExpr:
		return recvType(t.X)
	}
	return ""
}

func importPathFor(modulePath, root, fileDir string) string {
	rel, err := filepath.Rel(root, fileDir)
	if err != nil {
		rel = ""
	}
	rel = filepath.ToSlash(rel)
	if rel == "" || rel == "." {
		return modulePath
	}
	return modulePath + "/" + rel
}

var goFileRe = regexp.MustCompile(`\.go$`)

func main() {
	repo := flag.String("repo", "", "git repo containing the source base")
	sourceBase := flag.String("source-base", "", "frozen source commit SHA")
	out := flag.String("out", "", "artifacts output directory")
	flag.Parse()
	if *repo == "" || *sourceBase == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: go run . --repo <git-repo> --source-base <commit> --out <dir>")
		os.Exit(2)
	}

	treeSHA := sourceTreeSHA(*repo, *sourceBase)
	work, err := os.MkdirTemp("", "zsb-b11-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(work)

	srcRoot := filepath.Join(work, "src")
	if err := os.MkdirAll(srcRoot, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	extractTree(*repo, *sourceBase, srcRoot)
	modulePath := readModulePath(srcRoot)

	fset := token.NewFileSet()
	var decls []Decl
	productionFiles := 0
	// per-package exported name set (for go/doc agreement).
	pkgNames := map[string]map[string]string{} // importPath -> name -> kind

	walkErr := filepath.Walk(srcRoot, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if !goFileRe.MatchString(path) {
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}
		productionFiles++

		f, perr := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if perr != nil {
			// Skip files that fail to parse (build-tag excluded etc.) but record count.
			return nil
		}
		relFile, _ := filepath.Rel(srcRoot, path)
		relFile = filepath.ToSlash(relFile)
		importPath := importPathFor(modulePath, srcRoot, filepath.Dir(path))

		for _, d := range f.Decls {
			switch dd := d.(type) {
			case *ast.GenDecl:
				for _, spec := range dd.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if isExported(s.Name.Name) {
							addDecl(&decls, pkgNames, importPath, s.Name.Name, "type", relFile, fset.Position(s.Pos()).Line, false, "")
						}
					case *ast.ValueSpec:
						kind := "var"
						if dd.Tok == token.CONST {
							kind = "const"
						}
						for _, n := range s.Names {
							if isExported(n.Name) {
								addDecl(&decls, pkgNames, importPath, n.Name, kind, relFile, fset.Position(n.Pos()).Line, false, "")
							}
						}
					}
				}
			case *ast.FuncDecl:
				if dd.Name != nil && isExported(dd.Name.Name) {
					method := dd.Recv != nil && len(dd.Recv.List) > 0
					rcv := ""
					if method {
						rcv = recvType(dd.Recv.List[0].Type)
					}
					addDecl(&decls, pkgNames, importPath, dd.Name.Name, "func", relFile, fset.Position(dd.Name.Pos()).Line, method, rcv)
				}
			}
		}
		return nil
	})
	if walkErr != nil {
		fmt.Fprintln(os.Stderr, "walk:", walkErr)
		os.Exit(1)
	}

	sort.Slice(decls, func(i, j int) bool {
		if decls[i].Package != decls[j].Package {
			return decls[i].Package < decls[j].Package
		}
		if decls[i].File != decls[j].File {
			return decls[i].File < decls[j].File
		}
		if decls[i].Line != decls[j].Line {
			return decls[i].Line < decls[j].Line
		}
		if decls[i].Name != decls[j].Name {
			return decls[i].Name < decls[j].Name
		}
		return decls[i].Kind < decls[j].Kind
	})

	byKind := map[string]int{"type": 0, "func": 0, "var": 0, "const": 0}
	byKindDistinct := map[string]map[string]struct{}{"type": {}, "func": {}, "var": {}, "const": {}}
	for _, d := range decls {
		byKind[d.Kind]++
		if m, ok := byKindDistinct[d.Kind]; ok {
			m[d.Name] = struct{}{}
		}
	}
	byKindDistinctCount := map[string]int{}
	for k, v := range byKindDistinct {
		byKindDistinctCount[k] = len(v)
	}

	pkgsWithExports := len(pkgNames)

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Sample AST/go-doc agreement: choose the package with the most exported
	// decls (tie-break by import path) and compare go/doc output to the AST set.
	agree := astDocAgreement(srcRoot, modulePath, pkgNames, decls)

	invBytes := dump(filepath.Join(*out, "exported_declarations.json"), decls)
	invSHA := sha256hex(invBytes)

	// TSV: last column numeric (line) to avoid trailing whitespace.
	var tsv strings.Builder
	tsv.WriteString("package\tname\tkind\tfile\tline\n")
	for _, d := range decls {
		fmt.Fprintf(&tsv, "%s\t%s\t%s\t%s\t%d\n", d.Package, d.Name, d.Kind, d.File, d.Line)
	}
	tsvBytes := []byte(tsv.String())
	tsvSHA := sha256hex(tsvBytes)
	if err := os.WriteFile(filepath.Join(*out, "exported_declarations.tsv"), tsvBytes, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	summary := Summary{
		TaskID:              "ZSB-B11",
		Issue:               349,
		SourceBase:          *sourceBase,
		SourceTreeSHA:       treeSHA,
		ModulePath:          modulePath,
		GoVersion:           goVersion(),
		Tool:                "go/parser AST over tracked production .go files",
		ProductionGoFiles:   productionFiles,
		PackagesWithExports: pkgsWithExports,
		DeclTotal:           len(decls),
		ByKind:              byKind,
		ByKindDistinctName:  byKindDistinctCount,
		SampleASTDocAgree:   agree,
		Artifacts: map[string]string{
			"exported_declarations.json": invSHA,
			"exported_declarations.tsv":  tsvSHA,
		},
	}
	dump(filepath.Join(*out, "summary.json"), summary)

	proof := map[string]any{
		"decl_total":             summary.DeclTotal,
		"by_kind":                summary.ByKind,
		"production_go_files":    summary.ProductionGoFiles,
		"packages_with_exports":  summary.PackagesWithExports,
		"exported_decls_sha256":  invSHA,
		"ast_subset_of_doc":      agree.ASTSubsetOfDoc,
	}
	jb, _ := json.Marshal(proof)
	fmt.Println(string(jb))
}

func addDecl(decls *[]Decl, pkgNames map[string]map[string]string, importPath, name, kind, file string, line int, method bool, rcv string) {
	*decls = append(*decls, Decl{
		Package:  importPath,
		Name:     name,
		Kind:     kind,
		File:     file,
		Line:     line,
		IsMethod: method,
		Receiver: rcv,
	})
	if m, ok := pkgNames[importPath]; ok {
		m[name] = kind
	} else {
		pkgNames[importPath] = map[string]string{name: kind}
	}
}

func astDocAgreement(srcRoot, modulePath string, pkgNames map[string]map[string]string, decls []Decl) *ASTDocAgreement {
	// Pick the package with the most exported decls; tie-break by import path.
	bestPkg := ""
	bestCount := -1
	for ip, names := range pkgNames {
		if len(names) > bestCount || (len(names) == bestCount && ip < bestPkg) {
			bestCount = len(names)
			bestPkg = ip
		}
	}
	if bestPkg == "" {
		return nil
	}
	dir := dirForImportPath(srcRoot, modulePath, bestPkg)
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil || len(pkgs) == 0 {
		return &ASTDocAgreement{Package: bestPkg, ASTExportedCount: bestCount}
	}
	var pkg *ast.Package
	for _, p := range pkgs {
		pkg = p
		break
	}
	dp := doc.New(pkg, bestPkg, doc.AllDecls)
	if dp == nil {
		return &ASTDocAgreement{Package: bestPkg, ASTExportedCount: bestCount}
	}
	docNames := map[string]struct{}{}
	for _, t := range dp.Types {
		docNames[t.Name] = struct{}{}
		for _, m := range t.Methods {
			docNames[m.Name] = struct{}{}
		}
		for _, f := range t.Funcs {
			docNames[f.Name] = struct{}{}
		}
	}
	for _, f := range dp.Funcs {
		docNames[f.Name] = struct{}{}
	}
	for _, v := range dp.Vars {
		for _, n := range v.Names {
			docNames[n] = struct{}{}
		}
	}
	for _, c := range dp.Consts {
		for _, n := range c.Names {
			docNames[n] = struct{}{}
		}
	}
	astSet := pkgNames[bestPkg]
	astSubsetOfDoc := true
	common := 0
	var matches []string
	var docExtra []string
	for n := range astSet {
		if _, ok := docNames[n]; ok {
			common++
			matches = append(matches, n)
		} else {
			astSubsetOfDoc = false
		}
	}
	for n := range docNames {
		if _, ok := astSet[n]; !ok {
			docExtra = append(docExtra, n)
		}
	}
	sort.Strings(matches)
	sort.Strings(docExtra)
	if len(matches) > 12 {
		matches = matches[:12]
	}
	if len(docExtra) > 12 {
		docExtra = docExtra[:12]
	}
	return &ASTDocAgreement{
		Package:         bestPkg,
		ASTExportedCount: len(astSet),
		DocSymbolCount:  len(docNames),
		Common:          common,
		ASTSubsetOfDoc:  astSubsetOfDoc,
		DocExtraSamples: docExtra,
		SampleMatches:   matches,
	}
}

func dirForImportPath(srcRoot, modulePath, importPath string) string {
	if importPath == modulePath {
		return srcRoot
	}
	rel := strings.TrimPrefix(importPath, modulePath+"/")
	return filepath.Join(srcRoot, filepath.FromSlash(rel))
}

// dump marshals v to deterministic JSON (Go sorts map keys; struct fields are
// in declared order; slices use their order), indented with 2 spaces and a
// trailing newline, writes it to path, and returns the bytes.
func dump(path string, v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	b := buf.Bytes()
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return b
}

func sha256hex(b []byte) string {
	h := sha256.New()
	h.Write(b)
	return fmt.Sprintf("%x", h.Sum(nil))
}
