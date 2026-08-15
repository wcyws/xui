// Command ZSB-G05/astscan computes exact declaration extents for the frozen
// production Go scope of the XUI repository at a pinned commit, using only
// the Go standard library (go/parser + go/token; no type checking, no
// network, no golang.org/x/tools).
//
// It is the containment half of the ZSB-G05 join: ZSB-F13 callables.json
// carries each callable's declaration name position but no body extent, so
// "exact file/position containment" of producer facet sites (ZSB-E06..E10)
// needs the [start, end] byte-range of every top-level declaration, expressed
// in go/token line/column coordinates — the SAME coordinate model every
// producer used via packages.Load.
//
// Emitted declaration kinds (all top-level, production files only):
//
//	func_and_method_decls  FuncDecl: canonical identity (import path +
//	                        bare receiver type name + name + kind), the NAME
//	                        position (line/column of the identifier — the same
//	                        position semantics as ZSB-E01/ZSB-F13), and the
//	                        declaration extent [FuncDecl.Pos(), FuncDecl.End()]
//	                        (the `func` keyword through the closing brace).
//	type_decls              TypeSpec (incl. grouped `type (...)` members): name
//	                        position + extent + interface/struct/other kind.
//	value_decls             ValueSpec var/const (incl. grouped declarations):
//	                        names + extent.
//	interface_methods       every explicitly named method of an interface
//	                        TypeSpec: name position + extent (method Field).
//
// Determinism: the scanned file set is the exact extracted frozen scope
// (sorted), every output array is sorted by (file, start line, start column,
// name, import path), and JSON is written with sorted keys. The scan also
// recomputes the ZSB-E06/E07/E08/E10 production-scope digest
// (sha256 over "relpath\n<content sha256>\n" for every production file,
// sorted) and refuses to run when it does not match the expected value.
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
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type extent struct {
	StartLine   int `json:"start_line"`
	StartColumn int `json:"start_column"`
	EndLine     int `json:"end_line"`
	EndColumn   int `json:"end_column"`
}

type funcDeclRec struct {
	DeclKind    string `json:"decl_kind"` // "func" | "method"
	File        string `json:"file"`
	ImportPath  string `json:"import_path"`
	PackageName string `json:"package_name"`
	Receiver    string `json:"receiver"` // bare type name, pointer/generic stripped
	Name        string `json:"name"`
	NameLine    int    `json:"name_line"`
	NameColumn  int    `json:"name_column"`
	Extent      extent `json:"extent"`
}

type typeDeclRec struct {
	File        string `json:"file"`
	ImportPath  string `json:"import_path"`
	PackageName string `json:"package_name"`
	Name        string `json:"name"`
	TypeKind    string `json:"type_kind"` // "interface" | "struct" | "other"
	NameLine    int     `json:"name_line"`
	NameColumn  int     `json:"name_column"`
	Extent      extent  `json:"extent"`
}

type valueDeclRec struct {
	File        string   `json:"file"`
	ImportPath  string   `json:"import_path"`
	PackageName string   `json:"package_name"`
	Kind        string   `json:"kind"` // "var" | "const"
	Names       []string `json:"names"`
	NameLine    int      `json:"first_name_line"`
	NameColumn  int      `json:"first_name_column"`
	Extent      extent   `json:"extent"`
}

type ifaceMethodRec struct {
	File           string `json:"file"`
	ImportPath     string `json:"import_path"`
	PackageName    string `json:"package_name"`
	InterfaceName  string `json:"interface_name"`
	Name           string `json:"name"`
	NameLine       int    `json:"name_line"`
	NameColumn     int    `json:"name_column"`
	InterfaceLine  int    `json:"interface_line"`
	InterfaceColumn int   `json:"interface_column"`
	Extent         extent `json:"extent"`
}

func posOf(fset *token.FileSet, p token.Pos) (int, int) {
	pos := fset.Position(p)
	return pos.Line, pos.Column
}

func extentOf(fset *token.FileSet, from, to token.Pos) extent {
	sl, sc := posOf(fset, from)
	el, ec := posOf(fset, to)
	return extent{StartLine: sl, StartColumn: sc, EndLine: el, EndColumn: ec}
}

// bareReceiverName strips pointer/generic wrappers from a method receiver
// type expression and returns the bare type identifier (the ZSB-E01/F13
// receiver model: "ApplyResult", never "*ApplyResult").
func bareReceiverName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return bareReceiverName(t.X)
	case *ast.IndexExpr:
		return bareReceiverName(t.X)
	case *ast.IndexListExpr:
		return bareReceiverName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.ParenExpr:
		return bareReceiverName(t.X)
	}
	return ""
}

func typeKindOf(spec *ast.TypeSpec) string {
	switch spec.Type.(type) {
	case *ast.InterfaceType:
		return "interface"
	case *ast.StructType:
		return "struct"
	}
	return "other"
}

func main() {
	src := flag.String("src", "", "extracted frozen source tree root (production .go files at repo-relative paths)")
	modulePath := flag.String("module-path", "", "module path from the frozen go.mod")
	sourceCommit := flag.String("source-commit", "", "frozen read-only source base commit (recorded, never resolved live)")
	expectProdDigest := flag.String("expect-prod-digest", "", "required sha256 over relpath\\n<content sha256>\\n lines of the scanned set")
	out := flag.String("out", "", "output extents.json path")
	flag.Parse()
	if *src == "" || *modulePath == "" || *sourceCommit == "" || *expectProdDigest == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "astscan: required flag missing")
		os.Exit(1)
	}

	var files []string
	err := filepath.Walk(*src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			rel, rerr := filepath.Rel(*src, path)
			if rerr != nil {
				return rerr
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "astscan: walk %s: %v\n", *src, err)
		os.Exit(1)
	}
	sort.Strings(files)

	// Recompute the production-scope digest and hard-fail on any drift.
	var prodBuf bytes.Buffer
	for _, rel := range files {
		content, err := os.ReadFile(filepath.Join(*src, filepath.FromSlash(rel)))
		if err != nil {
			fmt.Fprintf(os.Stderr, "astscan: read %s: %v\n", rel, err)
			os.Exit(1)
		}
		sum := sha256.Sum256(content)
		prodBuf.WriteString(rel)
		prodBuf.WriteByte('\n')
		prodBuf.WriteString(hex.EncodeToString(sum[:]))
		prodBuf.WriteByte('\n')
	}
	digestAll := sha256.Sum256(prodBuf.Bytes())
	digest := hex.EncodeToString(digestAll[:])
	if digest != *expectProdDigest {
		fmt.Fprintf(os.Stderr, "astscan: GATE FAIL: production scope digest %s != expected %s\n", digest, *expectProdDigest)
		os.Exit(1)
	}

	fset := token.NewFileSet()
	var funcDecls []funcDeclRec
	var typeDecls []typeDeclRec
	var valueDecls []valueDeclRec
	var ifaceMethods []ifaceMethodRec

	for _, rel := range files {
		full := filepath.Join(*src, filepath.FromSlash(rel))
		dir := filepath.ToSlash(filepath.Dir(rel))
		importPath := *modulePath
		if dir != "." && dir != "" {
			importPath = *modulePath + "/" + dir
		}
	_af, err := parser.ParseFile(fset, full, nil, 0)
		if err != nil {
			fmt.Fprintf(os.Stderr, "astscan: parse %s: %v\n", rel, err)
			os.Exit(1)
		}
		af := _af
		pkgName := af.Name.Name

		for _, decl := range af.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				kind := "func"
				recv := ""
				if d.Recv != nil && len(d.Recv.List) > 0 {
					kind = "method"
					recv = bareReceiverName(d.Recv.List[0].Type)
				}
				nl, nc := posOf(fset, d.Name.Pos())
				funcDecls = append(funcDecls, funcDeclRec{
					DeclKind: kind, File: rel, ImportPath: importPath,
					PackageName: pkgName, Receiver: recv, Name: d.Name.Name,
					NameLine: nl, NameColumn: nc,
					Extent: extentOf(fset, d.Pos(), d.End()),
				})
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						nl, nc := posOf(fset, s.Name.Pos())
						tk := typeKindOf(s)
						td := typeDeclRec{
							File: rel, ImportPath: importPath, PackageName: pkgName,
							Name: s.Name.Name, TypeKind: tk, NameLine: nl, NameColumn: nc,
							Extent: extentOf(fset, s.Pos(), s.End()),
						}
						typeDecls = append(typeDecls, td)
						if it, ok := s.Type.(*ast.InterfaceType); ok {
							for _, fld := range it.Methods.List {
								for _, id := range fld.Names {
									if id.Name == "" || id.Name == "_" {
										continue
									}
									ml, mc := posOf(fset, id.Pos())
									il, ic := posOf(fset, s.Name.Pos())
									ifaceMethods = append(ifaceMethods, ifaceMethodRec{
										File: rel, ImportPath: importPath, PackageName: pkgName,
										InterfaceName: s.Name.Name, Name: id.Name,
										NameLine: ml, NameColumn: mc,
										InterfaceLine: il, InterfaceColumn: ic,
										Extent: extentOf(fset, fld.Pos(), fld.End()),
									})
								}
							}
						}
					case *ast.ValueSpec:
						kind := "var"
						if d.Tok == token.CONST {
							kind = "const"
						}
						var names []string
						for _, id := range s.Names {
							names = append(names, id.Name)
						}
						nl, nc := posOf(fset, s.Names[0].Pos())
						valueDecls = append(valueDecls, valueDeclRec{
							File: rel, ImportPath: importPath, PackageName: pkgName,
							Kind: kind, Names: names, NameLine: nl, NameColumn: nc,
							Extent: extentOf(fset, s.Pos(), s.End()),
						})
					}
				}
			}
		}
	}

	sort.Slice(funcDecls, func(i, j int) bool {
		a, b := funcDecls[i], funcDecls[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Extent.StartLine != b.Extent.StartLine {
			return a.Extent.StartLine < b.Extent.StartLine
		}
		if a.Extent.StartColumn != b.Extent.StartColumn {
			return a.Extent.StartColumn < b.Extent.StartColumn
		}
		return a.Name < b.Name
	})
	sort.Slice(typeDecls, func(i, j int) bool {
		a, b := typeDecls[i], typeDecls[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Extent.StartLine != b.Extent.StartLine {
			return a.Extent.StartLine < b.Extent.StartLine
		}
		if a.Extent.StartColumn != b.Extent.StartColumn {
			return a.Extent.StartColumn < b.Extent.StartColumn
		}
		return a.Name < b.Name
	})
	sort.Slice(valueDecls, func(i, j int) bool {
		a, b := valueDecls[i], valueDecls[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Extent.StartLine != b.Extent.StartLine {
			return a.Extent.StartLine < b.Extent.StartLine
		}
		if a.Extent.StartColumn != b.Extent.StartColumn {
			return a.Extent.StartColumn < b.Extent.StartColumn
		}
		return a.Names[0] < b.Names[0]
	})
	sort.Slice(ifaceMethods, func(i, j int) bool {
		a, b := ifaceMethods[i], ifaceMethods[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.NameLine != b.NameLine {
			return a.NameLine < b.NameLine
		}
		if a.NameColumn != b.NameColumn {
			return a.NameColumn < b.NameColumn
		}
		return a.Name < b.Name
	})

	doc := map[string]interface{}{
		"meta": map[string]interface{}{
			"tool":                "zcode_docs/tools/ZSB-G05/astscan.go",
			"source_base_commit":  *sourceCommit,
			"module_path":         *modulePath,
			"prod_go_file_count":  len(files),
			"prod_go_files_sha256": digest,
			"coordinate_model":    "go/token line/column of the parsed frozen files; name positions are identifier positions (the ZSB-E01/F13 declaration-position semantics); extents are [Decl.Pos(), Decl.End()]",
			"determinism":         "frozen extracted file set (sorted), stdlib go/parser only, all arrays sorted by (file, start line, start column, name); JSON keys sorted",
		},
		"func_and_method_decls": funcDecls,
		"type_decls":            typeDecls,
		"value_decls":           valueDecls,
		"interface_methods":     ifaceMethods,
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "astscan: marshal: %v\n", err)
		os.Exit(1)
	}
	data = append(data, '\n')
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "astscan: write %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "astscan: %d files, %d func/method decls, %d type decls, %d value decls, %d interface methods, digest %s\n",
		len(files), len(funcDecls), len(typeDecls), len(valueDecls), len(ifaceMethods), digest)
}
