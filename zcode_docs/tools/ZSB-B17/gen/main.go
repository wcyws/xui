// Command gen builds the ZSB-B17 xnode static command and flag index.
//
// It parses the cmd/xnode Go source with go/parser + go/ast and records the
// literal command dispatch table, flag registrations, defaults, usage strings
// and help text with repo-relative file:line anchors. It executes nothing and
// reads source files read-only; output is deterministic (sorted, no timestamps,
// no absolute paths). Dynamic (non-literal) values are recorded explicitly
// rather than guessed.
//
// Usage:
//
//	gen -src <cmd/xnode dir> -repo-root <repo root> -out <artifacts dir>
//
// It writes index.json and index.md into -out.
package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// flagMethods are flag.FlagSet methods that register a typed flag value.
var flagMethods = map[string]string{
	"String": "string", "Bool": "bool", "Int": "int", "Int64": "int64",
	"Uint": "uint", "Uint64": "uint64", "Float64": "float64",
	"Duration": "duration", "Var": "var",
}

type sourceFile struct {
	Path     string `json:"path"`
	BlobSHA1 string `json:"blob_sha1"`
	Lines    int    `json:"lines"`
}

type dispatchCase struct {
	CaseLiterals []string `json:"case_literals"`
	Canonical    string   `json:"canonical"`
	Aliases      []string `json:"aliases"`
	HandlerExpr  string   `json:"handler_expr"`
	HandlerKind  string   `json:"handler_kind"`
	File         string   `json:"file"`
	Line         int      `json:"line"`
}

type flagRecord struct {
	FlagSet  string `json:"flagset"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Default  string `json:"default"`
	Usage    string `json:"usage"`
	Required bool   `json:"required,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Notes    string `json:"notes,omitempty"`
}

type commandRecord struct {
	Name         string       `json:"name"`
	Aliases      []string     `json:"aliases,omitempty"`
	Handler      string       `json:"handler"`
	DispatchFile string       `json:"dispatch_file"`
	DispatchLine int          `json:"dispatch_line"`
	FlagSet      *flagSetRef  `json:"flagset,omitempty"`
	Flags        []flagRecord `json:"flags,omitempty"`
	Source       string       `json:"source"`
}

type flagSetRef struct {
	Name     string `json:"name"`
	NameKind string `json:"name_kind"` // literal | dynamic
	NameExpr string `json:"name_expr,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Runtime  string `json:"runtime_names,omitempty"` // for dynamic-named sets
	Notes    string `json:"notes,omitempty"`
}

type helpRecord struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type versionRecord struct {
	Var     string `json:"var"`
	Default string `json:"default"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Notes   string `json:"notes,omitempty"`
}

type index struct {
	Meta struct {
		Task        string       `json:"task"`
		SourceBase  string       `json:"source_base"`
		Package     string       `json:"package"`
		SourceFiles []sourceFile `json:"source_files"`
	} `json:"meta"`
	Dispatch   []dispatchCase  `json:"dispatch"`
	Commands   []commandRecord `json:"commands"`
	FlagSets   []flagSetRef    `json:"flagsets"`
	Flags      []flagRecord    `json:"flags"`
	Help       helpRecord      `json:"help"`
	Version    versionRecord   `json:"version"`
	PackageDoc string          `json:"package_doc,omitempty"`
}

func main() {
	var srcDir, repoRoot, outDir, sourceBase string
	flag.StringVar(&srcDir, "src", "", "cmd/xnode source directory (read-only)")
	flag.StringVar(&repoRoot, "repo-root", "", "repository root for relative paths")
	flag.StringVar(&outDir, "out", "", "artifacts output directory")
	flag.StringVar(&sourceBase, "source-base", "", "frozen source base commit (recorded verbatim)")
	flag.Parse()
	if srcDir == "" || outDir == "" {
		fmt.Fprintln(os.Stderr, "gen: -src and -out are required")
		os.Exit(2)
	}
	if sourceBase == "" {
		// Provenance must be bound: refuse to emit an artifact whose source
		// commit is unknown. run.sh verifies HEAD == frozen base and passes it.
		fmt.Fprintln(os.Stderr, "gen: -source-base is required (provenance must be bound to the scanned tree)")
		os.Exit(2)
	}

	idx, err := build(srcDir, repoRoot, sourceBase)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(idx); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	jb := buf.Bytes()
	if err := os.WriteFile(filepath.Join(outDir, "index.json"), jb, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	md := renderMarkdown(idx)
	if err := os.WriteFile(filepath.Join(outDir, "index.md"), []byte(md), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %d commands, %d flags, %d dispatch cases\n", len(idx.Commands), len(idx.Flags), len(idx.Dispatch))
}

func build(srcDir, repoRoot, sourceBase string) (*index, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, srcDir, func(fi os.FileInfo) bool {
		// exclude _test.go
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	pkg, ok := pkgs["main"]
	if !ok {
		for _, p := range pkgs {
			pkg = p
			break
		}
	}

	rel := func(absPath string) string {
		if repoRoot == "" {
			return absPath
		}
		r, err := filepath.Rel(repoRoot, absPath)
		if err != nil {
			return absPath
		}
		return filepath.ToSlash(r)
	}
	posInfo := func(pos token.Pos) (string, int) {
		p := fset.Position(pos)
		return rel(p.Filename), p.Line
	}

	idx := &index{}
	idx.Meta.Task = "ZSB-B17"
	idx.Meta.SourceBase = sourceBase
	idx.Meta.Package = "cmd/xnode"

	// Source files + git blob sha1 (deterministic anchor to frozen source base).
	var srcFiles []string
	for fname := range pkg.Files {
		srcFiles = append(srcFiles, fname)
	}
	sort.Strings(srcFiles)
	for _, fname := range srcFiles {
		data, err := os.ReadFile(fname)
		if err != nil {
			return nil, err
		}
		sf := sourceFile{Path: rel(fname), BlobSHA1: gitBlobSHA1(data), Lines: lineCount(data)}
		idx.Meta.SourceFiles = append(idx.Meta.SourceFiles, sf)
	}

	// Package doc: prefer the file whose package doc comment lists Commands:.
	for _, fname := range srcFiles {
		file := pkg.Files[fname]
		if file.Doc != nil {
			txt := file.Doc.Text()
			if strings.Contains(txt, "Commands:") {
				idx.PackageDoc = strings.TrimRight(txt, "\n")
				break
			}
		}
	}

	// Collect flagset definitions: var -> flagSetRef per file/function.
	// flagsetByName maps a flagset runtime name -> ref (for literal-named sets).
	flagsetByName := map[string]*flagSetRef{}
	// flagsetsByVar: function-scoped var name -> ref (resolved within function).
	// We store refs centrally and resolve var->ref while walking each function.
	var allFlagSets []*flagSetRef
	collectFlagSet := func(ref *flagSetRef) {
		allFlagSets = append(allFlagSets, ref)
		if ref.NameKind == "literal" {
			flagsetByName[ref.Name] = ref
		}
	}

	// Runtime names for the shared init flagset, from cmdInitNamed("<lit>",...) calls.
	runtimeInitNames := map[string]bool{}
	for _, fname := range srcFiles {
		file := pkg.Files[fname]
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.Ident); ok && sel.Name == "cmdInitNamed" && len(call.Args) > 0 {
				if lit, ok := call.Args[0].(*ast.BasicLit); ok {
					runtimeInitNames[strLitValue(lit)] = true
				}
			}
			return true
		})
	}

	// Walk each function; bind flagsets + flags by receiver variable in a
	// single in-order pass. NewFlagSet assignments precede flag registrations
	// in every cmd/xnode function body, so varFlagSet is populated in time.
	for _, fname := range srcFiles {
		file := pkg.Files[fname]
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			varFlagSet := map[string]*flagSetRef{}
			ast.Inspect(fn, func(n ast.Node) bool {
				// NewFlagSet assignment -> register flagset + remember receiver var.
				if asgn, ok := n.(*ast.AssignStmt); ok && len(asgn.Rhs) > 0 {
					if call, ok := asgn.Rhs[0].(*ast.CallExpr); ok && isFlagSetCall(call) {
						file2, line2 := posInfo(asgn.TokPos)
						ref := &flagSetRef{File: file2, Line: line2}
						if len(call.Args) > 0 {
							switch a := call.Args[0].(type) {
							case *ast.BasicLit:
								ref.Name = strLitValue(a)
								ref.NameKind = "literal"
							default:
								ref.NameKind = "dynamic"
								ref.NameExpr = exprText(fset, a)
							}
						}
						collectFlagSet(ref)
						for _, s := range asgn.Lhs {
							if id, ok := s.(*ast.Ident); ok {
								varFlagSet[id.Name] = ref
							}
						}
					}
					return true
				}
				// Flag registration call on a receiver var.
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				typeName, ok := flagMethods[sel.Sel.Name]
				if !ok {
					return true
				}
				recvID, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				file2, line2 := posInfo(call.Lparen)
				fr := flagRecord{Type: typeName, File: file2, Line: line2}
				if len(call.Args) >= 1 {
					if lit, ok := call.Args[0].(*ast.BasicLit); ok {
						fr.Name = strLitValue(lit)
					} else {
						fr.Name = "<dynamic:" + exprText(fset, call.Args[0]) + ">"
					}
				}
				if len(call.Args) >= 2 {
					fr.Default = exprText(fset, call.Args[1])
				}
				if len(call.Args) >= 3 {
					if lit, ok := call.Args[2].(*ast.BasicLit); ok {
						fr.Usage = strLitValue(lit)
					} else {
						fr.Usage = "<dynamic>"
					}
				}
				if ref, ok := varFlagSet[recvID.Name]; ok {
					fr.FlagSet = flagSetDisplayName(ref, runtimeInitNames)
				} else {
					fr.FlagSet = "<unresolved:" + recvID.Name + ">"
				}
				idx.Flags = append(idx.Flags, fr)
				return true
			})
		}
	}
	sort.Slice(idx.Flags, func(i, j int) bool {
		if idx.Flags[i].File != idx.Flags[j].File {
			return idx.Flags[i].File < idx.Flags[j].File
		}
		return idx.Flags[i].Line < idx.Flags[j].Line
	})

	// Annotate dynamic-named flagset (init/bootstrap) with runtime names.
	var names []string
	for n := range runtimeInitNames {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, r := range allFlagSets {
		if r.NameKind == "dynamic" {
			r.Runtime = strings.Join(names, "|")
			r.Notes = "flagset name is a function parameter; runtime values are the cmdInitNamed call literals listed in runtime_names"
		}
	}
	sort.Slice(allFlagSets, func(i, j int) bool {
		if allFlagSets[i].File != allFlagSets[j].File {
			return allFlagSets[i].File < allFlagSets[j].File
		}
		return allFlagSets[i].Line < allFlagSets[j].Line
	})
	for _, r := range allFlagSets {
		idx.FlagSets = append(idx.FlagSets, *r)
	}

	// Dispatch table from the run() switch.
	idx.Dispatch = extractDispatch(fset, pkg, posInfo, srcFiles)

	// Help text (printUsage raw literal) and version default.
	idx.Help, idx.Version = extractHelpAndVersion(fset, pkg, posInfo, srcFiles)

	// Build command records by joining dispatch canonical names to flagsets/flags.
	idx.Commands = buildCommands(idx.Dispatch, flagsetByName, allFlagSets, idx.Flags, runtimeInitNames)

	return idx, nil
}

func extractDispatch(fset *token.FileSet, pkg *ast.Package, posInfo func(token.Pos) (string, int), srcFiles []string) []dispatchCase {
	var out []dispatchCase
	for _, fname := range srcFiles {
		file := pkg.Files[fname]
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name == nil || fn.Name.Name != "run" {
				continue
			}
			ast.Inspect(fn, func(n ast.Node) bool {
				sw, ok := n.(*ast.SwitchStmt)
				if !ok {
					return true
				}
				for _, stmt := range sw.Body.List {
					cc, ok := stmt.(*ast.CaseClause)
					if !ok {
						continue
					}
					var lits []string
					for _, expr := range cc.List {
						if lit, ok := expr.(*ast.BasicLit); ok {
							lits = append(lits, strLitValue(lit))
						} else {
							lits = append(lits, "<dynamic:"+exprText(fset, expr)+">")
						}
					}
					if len(lits) == 0 {
						continue // default clause
					}
					file2, line2 := posInfo(cc.Case)
					dc := dispatchCase{CaseLiterals: lits, Canonical: lits[0], Aliases: lits[1:], File: file2, Line: line2}
					dc.HandlerExpr, dc.HandlerKind = describeHandler(fset, cc)
					out = append(out, dc)
				}
				return true
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Line < out[j].Line
	})
	return out
}

func describeHandler(fset *token.FileSet, cc *ast.CaseClause) (string, string) {
	if len(cc.Body) == 0 {
		return "", "empty"
	}
	first := cc.Body[0]
	switch s := first.(type) {
	case *ast.ReturnStmt:
		if len(s.Results) > 0 {
			if call, ok := s.Results[0].(*ast.CallExpr); ok {
				return exprText(fset, call), "return-call"
			}
			return exprText(fset, s.Results[0]), "return-expr"
		}
		return "return nil", "return-nil"
	case *ast.ExprStmt:
		return exprText(fset, s.X), "expr"
	}
	return exprText(fset, first), "stmt"
}

func extractHelpAndVersion(fset *token.FileSet, pkg *ast.Package, posInfo func(token.Pos) (string, int), srcFiles []string) (helpRecord, versionRecord) {
	var help helpRecord
	var ver versionRecord
	for _, fname := range srcFiles {
		file := pkg.Files[fname]
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Name != nil && fn.Name.Name == "printUsage" {
				ast.Inspect(fn, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					for _, a := range call.Args {
						if lit, ok := a.(*ast.BasicLit); ok && lit.Kind == token.STRING && strings.Contains(lit.Value, "commands:") {
							f, l := posInfo(lit.Pos())
							help = helpRecord{File: f, Line: l, Text: strLitValue(lit)}
						}
					}
					return true
				})
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			gd, ok := n.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				return true
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range vs.Names {
					if name.Name == "xnodeVersion" && i < len(vs.Values) {
						if lit, ok := vs.Values[i].(*ast.BasicLit); ok {
							f, l := posInfo(vs.Pos())
							ver = versionRecord{Var: "xnodeVersion", Default: strLitValue(lit), File: f, Line: l, Notes: "build-time constant overridden via -ldflags; default carries dev marker"}
						}
					}
				}
			}
			return true
		})
	}
	return help, ver
}

func buildCommands(dispatch []dispatchCase, byName map[string]*flagSetRef, allSets []*flagSetRef, flags []flagRecord, runtimeInit map[string]bool) []commandRecord {
	// handler function name regex
	handlerRe := regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\(`)
	var out []commandRecord
	for _, d := range dispatch {
		handler := ""
		if m := handlerRe.FindStringSubmatch(d.HandlerExpr); m != nil {
			handler = m[1]
		}
		// For init/bootstrap: shared flagset is dynamic-named; attach it.
		var fsRef *flagSetRef
		if d.Canonical == "init" || d.Canonical == "bootstrap" {
			for _, s := range allSets {
				if s.NameKind == "dynamic" {
					fsRef = s
					break
				}
			}
		} else if ref, ok := byName[d.Canonical]; ok {
			fsRef = ref
		}
		var cmdFlags []flagRecord
		fsLabel := flagSetDisplayName(fsRef, runtimeInit)
		if fsLabel != "" {
			for _, f := range flags {
				if f.FlagSet == fsLabel {
					cmdFlags = append(cmdFlags, f)
				}
			}
		}
		// required-flag annotation for upgrade -agent-binary
		for i := range cmdFlags {
			if cmdFlags[i].Name == "agent-binary" && d.Canonical == "upgrade" {
				cmdFlags[i].Required = true
				cmdFlags[i].Notes = "runtime-required: command returns error when empty"
			}
		}
		out = append(out, commandRecord{
			Name:         d.Canonical,
			Aliases:      d.Aliases,
			Handler:      handler,
			DispatchFile: d.File,
			DispatchLine: d.Line,
			FlagSet:      fsRef,
			Flags:        cmdFlags,
			Source:       "run() dispatch case",
		})
	}
	return out
}

func flagSetDisplayName(ref *flagSetRef, runtimeInit map[string]bool) string {
	if ref == nil {
		return ""
	}
	if ref.NameKind == "literal" {
		return ref.Name
	}
	var names []string
	for n := range runtimeInit {
		names = append(names, n)
	}
	sort.Strings(names)
	return "shared:" + strings.Join(names, "|")
}

func isFlagSetCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkgID, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkgID.Name == "flag" && sel.Sel.Name == "NewFlagSet"
}

func strLitValue(lit *ast.BasicLit) string {
	if lit == nil {
		return ""
	}
	v := lit.Value
	if len(v) >= 2 && v[0] == '`' && v[len(v)-1] == '`' {
		return v[1 : len(v)-1]
	}
	if uq, err := strconv.Unquote(v); err == nil {
		return uq
	}
	return v
}

// exprText renders an AST node back to source text for literal recording.
func exprText(fset *token.FileSet, n ast.Node) string {
	if n == nil {
		return ""
	}
	var buf bytes.Buffer
	_ = printer.Fprint(&buf, fset, n)
	return buf.String()
}

// gitBlobSHA1 computes the Git blob object id (sha1) for content, matching
// `git hash-object`. Used as a deterministic anchor to the frozen source base.
func gitBlobSHA1(content []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(content))
	h.Write(content)
	return hex.EncodeToString(h.Sum(nil))
}

// lineCount returns the number of lines, matching `wc -l` when the file ends
// with a newline (the common Go case) and counting a final unterminated line.
func lineCount(b []byte) int {
	if len(b) == 0 {
		return 0
	}
	n := bytes.Count(b, []byte("\n"))
	if b[len(b)-1] != '\n' {
		return n + 1
	}
	return n
}

func renderMarkdown(idx *index) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# ZSB-B17 — xnode static command and flag index\n\n")
	fmt.Fprintf(&b, "- **Task:** `ZSB-B17` (Issue #358)\n")
	fmt.Fprintf(&b, "- **Read-only source base:** `%s`\n", idx.Meta.SourceBase)
	fmt.Fprintf(&b, "- **Package:** `%s`\n\n", idx.Meta.Package)

	b.WriteString("## Source files (read-only, anchored to source base)\n\n")
	b.WriteString("| path | git blob sha1 | lines |\n|---|---|---|\n")
	for _, f := range idx.Meta.SourceFiles {
		fmt.Fprintf(&b, "| `%s` | `%s` | %d |\n", f.Path, f.BlobSHA1, f.Lines)
	}
	b.WriteString("\n")

	b.WriteString("## Dispatch table (`run()` switch)\n\n")
	b.WriteString("Each row is one `case` clause. The first literal is the canonical command name; the rest are aliases. Handlers are parsed from the case body (return-call / expr).\n\n")
	b.WriteString("| canonical | aliases | handler | kind | file:line |\n|---|---|---|---|---|\n")
	for _, d := range idx.Dispatch {
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | %s | `%s:%d` |\n",
			d.Canonical, inlineList(d.Aliases), truncate(d.HandlerExpr, 60), d.HandlerKind, d.File, d.Line)
	}
	b.WriteString("\n")

	b.WriteString("## Commands\n\n")
	for _, c := range idx.Commands {
		fmt.Fprintf(&b, "### `%s`\n\n", c.Name)
		fmt.Fprintf(&b, "- dispatch: `%s:%d` · handler: `%s` · source: %s\n", c.DispatchFile, c.DispatchLine, c.Handler, c.Source)
		if len(c.Aliases) > 0 {
			fmt.Fprintf(&b, "- aliases: %s\n", inlineList(c.Aliases))
		}
		if c.FlagSet != nil {
			if c.FlagSet.NameKind == "literal" {
				fmt.Fprintf(&b, "- flagset: `%s` (literal name) at `%s:%d`\n", c.FlagSet.Name, c.FlagSet.File, c.FlagSet.Line)
			} else {
				fmt.Fprintf(&b, "- flagset: dynamic-named (`%s`) at `%s:%d`; runtime names: `%s`\n", c.FlagSet.NameExpr, c.FlagSet.File, c.FlagSet.Line, c.FlagSet.Runtime)
			}
		} else {
			b.WriteString("- flagset: none (no flags registered)\n")
		}
		if len(c.Flags) > 0 {
			b.WriteString("\n| flag | type | default | required | usage | file:line |\n|---|---|---|---|---|---|\n")
			for _, f := range c.Flags {
				req := " "
				if f.Required {
					req = "yes"
				}
				fmt.Fprintf(&b, "| `-%s` | %s | `%s` | %s | %s | `%s:%d` |\n", f.Name, f.Type, f.Default, req, f.Usage, f.File, f.Line)
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("## All flag registrations (literal)\n\n")
	b.WriteString("| flagset | flag | type | default | usage | file:line |\n|---|---|---|---|---|---|\n")
	for _, f := range idx.Flags {
		fmt.Fprintf(&b, "| `%s` | `-%s` | %s | `%s` | %s | `%s:%d` |\n", f.FlagSet, f.Name, f.Type, f.Default, f.Usage, f.File, f.Line)
	}
	b.WriteString("\n")

	b.WriteString("## Flag sets\n\n")
	b.WriteString("| name | kind | file:line | runtime names |\n|---|---|---|---|\n")
	for _, fs := range idx.FlagSets {
		nm := fs.Name
		if fs.NameKind == "dynamic" {
			nm = "<" + fs.NameExpr + ">"
		}
		fmt.Fprintf(&b, "| `%s` | %s | `%s:%d` | `%s` |\n", nm, fs.NameKind, fs.File, fs.Line, fs.Runtime)
	}
	b.WriteString("\n")

	fmt.Fprintf(&b, "## Version default\n\n- `var %s = %q` at `%s:%d` — %s\n\n", idx.Version.Var, idx.Version.Default, idx.Version.File, idx.Version.Line, idx.Version.Notes)

	b.WriteString("## Help text (printUsage literal)\n\n")
	fmt.Fprintf(&b, "Raw string literal at `%s:%d`:\n\n", idx.Help.File, idx.Help.Line)
	b.WriteString("```\n" + idx.Help.Text + "\n```\n\n")

	b.WriteString("## Dynamic / non-literal values (explicit)\n\n")
	b.WriteString("- `init` and `bootstrap` share one flagset whose name is the `command` parameter of `parseInitConfig`; it is **not** a string literal. Runtime values are derived from the `cmdInitNamed(\"init\"/\"bootstrap\", ...)` call literals.\n")
	b.WriteString("- `xnodeVersion` is a build-time constant overridden via `-ldflags`; the recorded default `0.0.0-dev` is the in-source default, not a public contract.\n")
	b.WriteString("- Command output values (detected environment, generated node IDs, etc.) are dynamic and intentionally **not** indexed; this index records only static literals.\n")

	return b.String()
}

func inlineList(items []string) string {
	if len(items) == 0 {
		return "—"
	}
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = "`" + s + "`"
	}
	return strings.Join(out, ", ")
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
