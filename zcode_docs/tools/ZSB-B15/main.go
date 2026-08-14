// Command zsb-b15-gen builds the Go error-surface index (ZSB-B15) by static AST
// analysis only. It records syntax facts (no error-contract judgment): call
// sites of errors.New-like constructors, fmt.Errorf calls with %w detection,
// exported error declarations (types and sentinel vars), and Unwrap methods.
//
// Determinism: input .go files are walked in sorted order; all output paths are
// repo-relative; output slices are sorted before marshalling; no timestamps or
// absolute paths are written.
//
// Provenance: -source must be a clean git checkout whose HEAD exactly equals
// -source-commit. The two are verified against each other before generation, so
// the scanned tree can never differ from the declared frozen base. A missing,
// mismatched, or dirty source fails hard.
//
// Usage:
//
//	zsb-b15-gen -source <source-root> -out <artifact.json> -source-commit <sha>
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

type lit struct {
	Kind  string `json:"kind"`
	Value string `json:"value,omitempty"`
}

type errorsNewCall struct {
	File       string `json:"file"`
	Line       int    `json:"line"`
	Package    string `json:"package"`
	Callee     string `json:"callee"`
	ImportPath string `json:"import_path"`
	Args       []lit  `json:"args"`
}

type fmtErrorfCall struct {
	File           string `json:"file"`
	Line           int    `json:"line"`
	Package        string `json:"package"`
	Callee         string `json:"callee"`
	ImportPath     string `json:"import_path"`
	Format         lit    `json:"format"`
	HasWrapPercent *bool  `json:"has_wrap_percent_w"`
	WrapCount      int    `json:"wrap_count_when_literal"`
	ArgCount       int    `json:"arg_count"`
}

type unwrapMethod struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Package   string `json:"package"`
	Name      string `json:"name"`
	Receiver  string `json:"receiver,omitempty"`
	Signature string `json:"signature"`
}

type exportedType struct {
	Name                  string `json:"name"`
	File                  string `json:"file"`
	Line                  int    `json:"line"`
	DeclKind              string `json:"decl_kind"`
	TypeText              string `json:"type_text"`
	NameHasErrorSuffix  bool `json:"name_has_error_suffix"`
	TypeIsBuiltinError  bool `json:"type_is_builtin_error"`
}

type exportedVar struct {
	Name       string `json:"name"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	TypeText   string `json:"type_text,omitempty"`
	InitText   string `json:"init_text,omitempty"`
	InitCallee string `json:"init_callee,omitempty"`
	Reason     string `json:"reason"`
}

type artifact struct {
	Meta struct {
		TaskID           string `json:"task_id"`
		Generator        string `json:"generator"`
		SourceBaseCommit string `json:"source_base_commit"`
		ModulePath       string `json:"module_path"`
		GoDirective      string `json:"go_directive"`
		Input            struct {
			GoFileCount  int      `json:"go_file_count"`
			GoFilesSHA   string   `json:"go_files_sha256"`
			Exclusions   []string `json:"exclusions"`
			ScopeRule    string   `json:"scope_rule"`
		} `json:"input"`
		DetectionRules struct {
			ErrorsNewRule   string `json:"errors_new_rule"`
			FmtErrorfRule   string `json:"fmt_errorf_rule"`
			UnwrapRule      string `json:"unwrap_rule"`
			ExportedTypeRule string `json:"exported_type_rule"`
			ExportedVarRule  string `json:"exported_var_rule"`
		} `json:"detection_rules"`
		Note string `json:"note"`
	} `json:"meta"`
	ErrorsNewCalls      []errorsNewCall   `json:"errors_new_calls"`
	FmtErrorfCalls      []fmtErrorfCall   `json:"fmt_errorf_calls"`
	UnwrapMethods       []unwrapMethod    `json:"unwrap_methods"`
	ExportedErrorDecls  struct {
		Types []exportedType `json:"types"`
		Vars  []exportedVar  `json:"vars"`
	} `json:"exported_error_decls"`
}

func main() {
	var sourceRoot, outPath, sourceCommit string
	flag.StringVar(&sourceRoot, "source", "", "source root (frozen checkout)")
	flag.StringVar(&outPath, "out", "", "output artifact json path")
	flag.StringVar(&sourceCommit, "source-commit", "", "frozen source base commit sha")
	flag.Parse()
	if sourceRoot == "" || outPath == "" || sourceCommit == "" {
		fmt.Fprintln(os.Stderr, "usage: zsb-b15-gen -source <root> -out <json> -source-commit <sha>")
		os.Exit(2)
	}

	// Bind provenance before any scan: the source directory must be a clean git
	// checkout whose HEAD exactly equals the declared frozen commit. This makes
	// -source and -source-commit non-independent; a different or dirty tree fails.
	verifyProvenance(sourceRoot, sourceCommit)

	modulePath, goDirective := readGoMod(filepath.Join(sourceRoot, "go.mod"))

	// Collect .go files (sorted, repo-relative).
	var goFiles []string
	_ = filepath.Walk(sourceRoot, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if fi.IsDir() {
			return nil
		}
		if !strings.HasSuffix(p, ".go") {
			return nil
		}
		rel, rerr := filepath.Rel(sourceRoot, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		// Scope: module source only (cmd, internal, migrations). No vendor/
		// exists at the frozen base; reference_projects has no .go files.
		goFiles = append(goFiles, rel)
		return nil
	})
	sort.Strings(goFiles)

	// Aggregate input hash: sha256 over sorted (relpath \n file-sha256 \n).
	h := sha256.New()
	fileHashes := make(map[string]string, len(goFiles))
	for _, rel := range goFiles {
		b, err := os.ReadFile(filepath.Join(sourceRoot, rel))
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", rel, err)
			os.Exit(1)
		}
		sh := sha256.Sum256(b)
		fh := hex.EncodeToString(sh[:])
		fileHashes[rel] = fh
		h.Write([]byte(rel + "\n" + fh + "\n"))
	}
	goFilesSHA := hex.EncodeToString(h.Sum(nil))

	fset := token.NewFileSet()
	art := artifact{}
	art.Meta.TaskID = "ZSB-B15"
	art.Meta.Generator = "zsb-b15-gen (static Go AST error-surface index)"
	art.Meta.SourceBaseCommit = sourceCommit
	art.Meta.ModulePath = modulePath
	art.Meta.GoDirective = goDirective
	art.Meta.Input.GoFileCount = len(goFiles)
	art.Meta.Input.GoFilesSHA = goFilesSHA
	art.Meta.Input.Exclusions = []string{"none (no vendor/ at frozen base; reference_projects has no .go files)"}
	art.Meta.Input.ScopeRule = "all *.go under module root at frozen source base"
	art.Meta.DetectionRules.ErrorsNewRule = "CallExpr with SelectorExpr Fun named .New whose package identifier resolves (via file imports) to import path == \"errors\" or ending in \"/errors\""
	art.Meta.DetectionRules.FmtErrorfRule = "CallExpr with SelectorExpr Fun named .Errorf whose package identifier resolves to import path == \"fmt\" or ending in \"/fmt\"; %w counted only when format arg is a string literal"
	art.Meta.DetectionRules.UnwrapRule = "FuncDecl (function or method) whose name is exactly \"Unwrap\""
	art.Meta.DetectionRules.ExportedTypeRule = "exported type declarations where name has suffix \"Error\" OR type expression is exactly the builtin identifier \"error\" (named alias to error)"
	art.Meta.DetectionRules.ExportedVarRule = "exported var declarations where name starts with \"Err\" OR type text is exactly \"error\" or a plain (possibly qualified) identifier ending in \"Error\" OR initializer is a .New/.Errorf call on an errors/fmt-like package"
	art.Meta.Note = "Static AST facts only; no error-contract judgment. Paths are repo-relative."

	for _, rel := range goFiles {
		path := filepath.Join(sourceRoot, rel)
		src, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", rel, err)
			os.Exit(1)
		}
		f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			// Record parse failure but do not abort the whole run; a syntax fact.
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", rel, err)
			continue
		}
		pkgName := f.Name.Name
		imports := buildImportMap(f)

		// Walk call expressions.
		ast.Inspect(f, func(n ast.Node) bool {
			ce, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ce.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkgIdent, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			imp := imports[pkgIdent.Name]
			callee := pkgIdent.Name + "." + sel.Sel.Name

			if sel.Sel.Name == "New" && isErrorPkg(imp) {
				rec := errorsNewCall{
					File: rel, Line: fset.Position(ce.Pos()).Line,
					Package: pkgName, Callee: callee, ImportPath: imp,
				}
				for _, a := range ce.Args {
					rec.Args = append(rec.Args, litInfo(a))
				}
				art.ErrorsNewCalls = append(art.ErrorsNewCalls, rec)
			}
			if sel.Sel.Name == "Errorf" && isFmtPkg(imp) {
				rec := fmtErrorfCall{
					File: rel, Line: fset.Position(ce.Pos()).Line,
					Package: pkgName, Callee: callee, ImportPath: imp,
					ArgCount: len(ce.Args),
				}
				if len(ce.Args) > 0 {
					rec.Format = litInfo(ce.Args[0])
					if rec.Format.Kind == "literal" {
						s := unquoteBasicLitString(ce.Args[0])
						wc := strings.Count(s, "%w")
						t := wc > 0
						rec.HasWrapPercent = &t
						rec.WrapCount = wc
					}
				}
				art.FmtErrorfCalls = append(art.FmtErrorfCalls, rec)
			}
			return true
		})

		// FuncDecls for Unwrap methods + exported error decls.
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if ok {
				if fd.Name.Name == "Unwrap" {
					recv := ""
					if fd.Recv != nil && len(fd.Recv.List) == 1 {
						recv = render(fset, fd.Recv.List[0].Type)
					}
					art.UnwrapMethods = append(art.UnwrapMethods, unwrapMethod{
						File:      rel,
						Line:      fset.Position(fd.Pos()).Line,
						Package:   pkgName,
						Name:      "Unwrap",
						Receiver:  recv,
						Signature: signatureOf(fset, fd),
					})
				}
				continue
			}
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			switch gd.Tok {
			case token.TYPE:
				for _, spec := range gd.Specs {
					ts := spec.(*ast.TypeSpec)
					if !ts.Name.IsExported() {
						continue
					}
					ttext := render(fset, ts.Type)
					dk := typeDeclKind(ts.Type)
					if !nameHasErrorSuffix(ts.Name.Name) && !typeIsBuiltinError(ts.Type) {
						continue
					}
					art.ExportedErrorDecls.Types = append(art.ExportedErrorDecls.Types, exportedType{
						Name:                ts.Name.Name,
						File:                rel,
						Line:                fset.Position(ts.Pos()).Line,
						DeclKind:            dk,
						TypeText:            ttext,
						NameHasErrorSuffix:  nameHasErrorSuffix(ts.Name.Name),
						TypeIsBuiltinError:  typeIsBuiltinError(ts.Type),
					})
				}
			case token.VAR:
				for _, spec := range gd.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, name := range vs.Names {
						if !name.IsExported() {
							continue
						}
						ttext := ""
						if vs.Type != nil {
							ttext = render(fset, vs.Type)
						}
						itext, icallee := "", ""
						if i < len(vs.Values) {
							itext = render(fset, vs.Values[i])
							if ce, ok := vs.Values[i].(*ast.CallExpr); ok {
								icallee = renderCallee(fset, ce.Fun)
							}
						}
						reason := varErrorReason(name.Name, ttext, icallee)
						if reason == "" {
							continue
						}
						art.ExportedErrorDecls.Vars = append(art.ExportedErrorDecls.Vars, exportedVar{
							Name: name.Name, File: rel, Line: fset.Position(name.Pos()).Line,
							TypeText: ttext, InitText: itext, InitCallee: icallee, Reason: reason,
						})
					}
				}
			}
		}
	}

	// Sort all output slices for deterministic ordering.
	sort.SliceStable(art.ErrorsNewCalls, func(i, j int) bool {
		a, b := art.ErrorsNewCalls[i], art.ErrorsNewCalls[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	sort.SliceStable(art.FmtErrorfCalls, func(i, j int) bool {
		a, b := art.FmtErrorfCalls[i], art.FmtErrorfCalls[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	sort.SliceStable(art.UnwrapMethods, func(i, j int) bool {
		a, b := art.UnwrapMethods[i], art.UnwrapMethods[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	sort.SliceStable(art.ExportedErrorDecls.Types, func(i, j int) bool {
		a, b := art.ExportedErrorDecls.Types[i], art.ExportedErrorDecls.Types[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	sort.SliceStable(art.ExportedErrorDecls.Vars, func(i, j int) bool {
		a, b := art.ExportedErrorDecls.Vars[i], art.ExportedErrorDecls.Vars[j]
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})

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
	// Emit a one-line summary to stdout for the receipt.
	fmt.Printf("ZSB-B15 files=%d errors_new=%d fmt_errorf=%d unwrap=%d types=%d vars=%d input_sha256=%s\n",
		len(goFiles), len(art.ErrorsNewCalls), len(art.FmtErrorfCalls),
		len(art.UnwrapMethods), len(art.ExportedErrorDecls.Types),
		len(art.ExportedErrorDecls.Vars), goFilesSHA)
}

func buildImportMap(f *ast.File) map[string]string {
	m := map[string]string{}
	for _, im := range f.Imports {
		path := strings.Trim(im.Path.Value, "\"")
		name := ""
		if im.Name != nil {
			name = im.Name.Name
		} else {
			name = pathBase(path)
		}
		// Dot import or blank: skip (cannot be referenced by name).
		if name == "." || name == "_" {
			continue
		}
		m[name] = path
	}
	return m
}

func pathBase(p string) string {
	idx := strings.LastIndex(p, "/")
	if idx >= 0 {
		return p[idx+1:]
	}
	return p
}

func isErrorPkg(imp string) bool {
	return imp == "errors" || strings.HasSuffix(imp, "/errors")
}
func isFmtPkg(imp string) bool {
	return imp == "fmt" || strings.HasSuffix(imp, "/fmt")
}

func litInfo(e ast.Expr) lit {
	switch v := e.(type) {
	case *ast.BasicLit:
		return lit{Kind: "literal", Value: v.Value}
	case *ast.Ident:
		return lit{Kind: "ident", Value: v.Name}
	default:
		return lit{Kind: "dynamic"}
	}
}

func unquoteBasicLitString(e ast.Expr) string {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return ""
	}
	s := bl.Value
	// Handle backtick and double-quoted forms.
	if len(s) >= 2 && s[0] == '`' && s[len(s)-1] == '`' {
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		// Best-effort: strip surrounding quotes only (escapes left intact for
		// substring counting; %w is unaffected by common escapes).
		return s[1 : len(s)-1]
	}
	return s
}

func render(fset *token.FileSet, node ast.Node) string {
	if node == nil {
		return ""
	}
	var b strings.Builder
	if err := printer.Fprint(&b, fset, node); err != nil {
		return "<render-error>"
	}
	return b.String()
}

func renderCallee(fset *token.FileSet, fun ast.Expr) string {
	return render(fset, fun)
}

func signatureOf(fset *token.FileSet, fd *ast.FuncDecl) string {
	var b strings.Builder
	b.WriteString("func ")
	if fd.Recv != nil && len(fd.Recv.List) == 1 {
		b.WriteString("(")
		b.WriteString(render(fset, fd.Recv.List[0].Type))
		b.WriteString(") ")
	}
	b.WriteString(fd.Name.Name)
	b.WriteString(" ")
	b.WriteString(render(fset, fd.Type))
	return b.String()
}

func typeDeclKind(e ast.Expr) string {
	switch e.(type) {
	case *ast.Ident:
		return "named"
	case *ast.SelectorExpr:
		return "named-qualified"
	case *ast.InterfaceType:
		return "interface"
	case *ast.StructType:
		return "struct"
	case *ast.FuncType:
		return "func"
	case *ast.ArrayType:
		return "array"
	case *ast.MapType:
		return "map"
	default:
		return "other"
	}
}

func nameHasErrorSuffix(name string) bool {
	return strings.HasSuffix(name, "Error")
}

// typeIsBuiltinError reports whether the type expression is exactly the
// predeclared identifier "error" (i.e. `type X error` or `type X = error`).
func typeIsBuiltinError(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "error"
}

// typeEndsError reports whether typeText is a plain (possibly qualified)
// identifier whose final component ends in "Error", e.g. "DomainError" or
// "derrors.DomainError". It rejects composite forms like "func() error".
func typeEndsError(typeText string) bool {
	t := strings.TrimSpace(typeText)
	if t == "" || strings.ContainsAny(t, " ()[]{}*<-,&") {
		return false
	}
	last := t
	if idx := strings.LastIndex(t, "."); idx >= 0 {
		last = t[idx+1:]
	}
	return strings.HasSuffix(last, "Error")
}

func varErrorReason(name, typeText, initCallee string) string {
	reasons := []string{}
	if strings.HasPrefix(name, "Err") {
		reasons = append(reasons, "name_prefix_Err")
	}
	if strings.TrimSpace(typeText) == "error" {
		reasons = append(reasons, "type_is_error")
	} else if typeEndsError(typeText) {
		reasons = append(reasons, "type_ends_Error")
	}
	if isErrorsOrFmtCallee(initCallee) {
		reasons = append(reasons, "init_is_error_constructor")
	}
	return strings.Join(reasons, ";")
}

func isErrorsOrFmtCallee(callee string) bool {
	// callee like "errors.New" or "derrors.New" or "fmt.Errorf".
	parts := strings.SplitN(callee, ".", 2)
	if len(parts) != 2 {
		return false
	}
	pkg, fn := parts[0], parts[1]
	if fn != "New" && fn != "Errorf" {
		return false
	}
	// Package ident heuristic: errors/fmt/derrors/errs/etc. We only treat
	// stdlib-looking names here; full resolution already handled elsewhere.
	switch pkg {
	case "errors", "fmt", "derrors", "errs":
		return true
	}
	return false
}

// verifyProvenance binds the source directory to the declared frozen commit.
// sourceRoot must be a git work tree whose HEAD exactly equals sourceCommit and
// whose working tree is clean (no modified, staged, or untracked files). This
// guarantees the bytes scanned from disk are exactly the committed frozen tree,
// so the artifact cannot claim f6f51dc while a different tree was scanned.
func verifyProvenance(sourceRoot, sourceCommit string) {
	git := func(args ...string) (string, error) {
		cmd := exec.Command("git", append([]string{"-C", sourceRoot}, args...)...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("%v: %s", err, strings.TrimSpace(stderr.String()))
		}
		return strings.TrimSpace(stdout.String()), nil
	}
	isWt, err := git("rev-parse", "--is-inside-work-tree")
	if err != nil || isWt != "true" {
		fmt.Fprintf(os.Stderr, "provenance: %s is not a git work tree: %v\n", sourceRoot, err)
		os.Exit(1)
	}
	head, err := git("rev-parse", "HEAD")
	if err != nil {
		fmt.Fprintf(os.Stderr, "provenance: cannot read HEAD in %s: %v\n", sourceRoot, err)
		os.Exit(1)
	}
	if head != sourceCommit {
		fmt.Fprintf(os.Stderr, "provenance: HEAD %s does not match declared source-commit %s\n", head, sourceCommit)
		os.Exit(1)
	}
	st, err := git("status", "--porcelain")
	if err != nil {
		fmt.Fprintf(os.Stderr, "provenance: cannot read tree status in %s: %v\n", sourceRoot, err)
		os.Exit(1)
	}
	if st != "" {
		fmt.Fprintf(os.Stderr, "provenance: working tree not clean; must exactly match commit %s:\n%s\n", sourceCommit, st)
		os.Exit(1)
	}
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
