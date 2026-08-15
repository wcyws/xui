// Command independent_check is the SECOND, independent pass for ZSB-F05. It
// reconciles the analyzer's artifacts against the frozen source WITHOUT using
// go/packages or go/types: it parses the production files with go/parser
// (stdlib only), independently counts const declarations/blocks/names, and
// re-computes constant values from the AST with go/constant using its own
// mini-evaluator (BasicLit / ident refs / iota-as-spec-index / unary+binary
// operators / basic-type conversions). It then compares against
// constants.json/summary.json and exits non-zero on any mismatch.
//
// Anything the evaluator cannot resolve from source alone (e.g. references to
// constants of other modules such as time.Second) is reported as an explicit
// skip with a reason — never guessed.
//
// Usage:
//
//	go run ./independent_check -source <frozen-checkout> -source-commit <sha> -artifacts <dir>
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type checkResult struct {
	ProvenanceVerified bool           `json:"provenance_verified"`
	FilesParsed        int            `json:"files_parsed"`
	ConstBlockCount    int            `json:"const_block_count"`
	GroupedBlockCount  int            `json:"grouped_block_count"`
	SingleBlockCount   int            `json:"single_decl_block_count"`
	SpecCount          int            `json:"value_spec_count"`
	NameCount          int            `json:"name_count"`
	BlankNameCount     int            `json:"blank_name_count"`
	NamedDeclCount     int            `json:"named_declaration_count"`
	IotaBlockCount     int            `json:"iota_block_count"`
	EvaluatedCount     int            `json:"evaluated_count"`
	ValueMatchCount    int            `json:"value_match_count"`
	ValueMismatchCount int            `json:"value_mismatch_count"`
	SkippedCount       int            `json:"skipped_count"`
	SkipReasons        map[string]int `json:"skip_reasons"`
	PositionSetMatch   bool           `json:"position_set_match"`
	DeclarationCountOK bool           `json:"declaration_count_match"`
	BlockCountOK       bool           `json:"block_count_match"`
	Mismatches         []string       `json:"mismatches"`
}

// declKey identifies one declared constant name by its source position.
type declKey struct {
	file      string
	line, col int
	name      string
}

// declInfo is one declared constant name in the parsed AST (parser-only facts).
type declInfo struct {
	key       declKey
	gd        *ast.GenDecl
	specIdx   int
	nameIdx   int
	value     constant.Value
	evaluated bool
	skip      string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zsb-f05-check:", err)
		os.Exit(1)
	}
}

func run() error {
	source := flag.String("source", "", "frozen git checkout directory (required)")
	sourceCommit := flag.String("source-commit", "", "frozen source-base commit SHA (required)")
	artifacts := flag.String("artifacts", "", "artifact directory holding constants.json + summary.json (required)")
	flag.Parse()
	if strings.TrimSpace(*source) == "" || strings.TrimSpace(*sourceCommit) == "" || strings.TrimSpace(*artifacts) == "" {
		return fmt.Errorf("-source, -source-commit and -artifacts are required")
	}

	// Same provenance gate as the analyzer (independently re-verified).
	if err := provenanceGate(*source, *sourceCommit); err != nil {
		return fmt.Errorf("provenance gate: %w", err)
	}
	absSource, err := filepath.Abs(*source)
	if err != nil {
		return err
	}

	prodFiles, err := productionFiles(*source, *sourceCommit, absSource)
	if err != nil {
		return err
	}

	res := &checkResult{ProvenanceVerified: true, SkipReasons: map[string]int{}}
	fset := token.NewFileSet()
	type parsedFile struct {
		rel  string
		file *ast.File
	}
	files := make([]parsedFile, 0, len(prodFiles))
	for _, p := range prodFiles {
		f, err := parser.ParseFile(fset, filepath.Join(absSource, filepath.FromSlash(p)), nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		files = append(files, parsedFile{rel: p, file: f})
	}
	res.FilesParsed = len(files)

	// Independent declaration enumeration (parser-only, any nesting).
	var decls []*declInfo
	seenBlocks := 0
	grouped := 0
	iotaBlocks := 0

	// Package-level const tables per directory (for cross-file references).
	pkgLevel := map[string]map[string]*declInfo{} // dir -> name -> decl

	countBlock := func(gd *ast.GenDecl) {
		seenBlocks++
		if gd.Lparen.IsValid() {
			grouped++
		}
	}
	// pass1: enumerate blocks + names.
	for _, pf := range files {
		ast.Inspect(pf.file, func(n ast.Node) bool {
			gd, ok := n.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				return true
			}
			countBlock(gd)
			specsUseIota := false
			for i, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				res.SpecCount++
				for _, v := range vs.Values {
					if identUsesIotaName(v) {
						specsUseIota = true
					}
				}
				for j, name := range vs.Names {
					res.NameCount++
					if name.Name == "_" {
						res.BlankNameCount++
						continue
					}
					pos := fset.Position(name.Pos())
					d := &declInfo{
						key: declKey{file: pf.rel, line: pos.Line, col: pos.Column, name: name.Name},
						gd:  gd, specIdx: i, nameIdx: j,
					}
					decls = append(decls, d)
				}
			}
			if specsUseIota {
				iotaBlocks++
			}
			return true
		})
	}
	res.ConstBlockCount = seenBlocks
	res.GroupedBlockCount = grouped
	res.SingleBlockCount = seenBlocks - grouped
	res.IotaBlockCount = iotaBlocks
	res.NamedDeclCount = len(decls)

	// Which of these are package-level (needed for env lookup)?
	// A decl is package-level iff it is among the top-level file.Decls.
	pkgLevelDecls := map[*ast.GenDecl]bool{}
	declsByBlock := map[*ast.GenDecl][]*declInfo{}
	for _, pf := range files {
		for _, d := range pf.file.Decls {
			if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.CONST {
				pkgLevelDecls[gd] = true
			}
		}
	}
	dirOf := map[*ast.GenDecl]string{}
	for _, pf := range files {
		ast.Inspect(pf.file, func(n ast.Node) bool {
			if gd, ok := n.(*ast.GenDecl); ok && gd.Tok == token.CONST {
				dirOf[gd] = filepath.Dir(pf.rel)
			}
			return true
		})
	}
	for _, d := range decls {
		declsByBlock[d.gd] = append(declsByBlock[d.gd], d)
		if pkgLevelDecls[d.gd] {
			dir := dirOf[d.gd]
			if pkgLevel[dir] == nil {
				pkgLevel[dir] = map[string]*declInfo{}
			}
			if _, dup := pkgLevel[dir][d.key.name]; !dup {
				pkgLevel[dir][d.key.name] = d
			}
		}
	}

	// Independent value evaluation with go/constant.
	ev := &evaluator{
		pkgLevel:     pkgLevel,
		dirOf:        dirOf,
		declsByBlock: declsByBlock,
		cache:        map[*declInfo]constant.Value{},
		visiting:     map[*declInfo]bool{},
	}
	// Package-level: evaluate lazily (any order, cross-file).
	for _, d := range decls {
		if pkgLevelDecls[d.gd] {
			ev.evalDecl(d, nil)
		}
	}
	// Local: evaluate in source order per function scope, writing results back
	// onto the block's decls.
	for _, pf := range files {
		for _, dec := range pf.file.Decls {
			fd, ok := dec.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			scope := map[string]constant.Value{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				gd, ok := n.(*ast.GenDecl)
				if !ok || gd.Tok != token.CONST {
					return true
				}
				ev.evalBlock(gd, scope, dirOf[gd], declsByBlock[gd])
				return true
			})
		}
	}
	// Default skip reason for anything still unevaluated.
	for _, d := range decls {
		if !d.evaluated && d.skip == "" {
			d.skip = "skip: not evaluated"
		}
	}

	// Load artifacts and reconcile.
	cj, err := os.ReadFile(filepath.Join(*artifacts, "constants.json"))
	if err != nil {
		return fmt.Errorf("read constants.json: %w", err)
	}
	var payload struct {
		ConstantCount int `json:"constant_count"`
		Constants     []struct {
			PackagePath string `json:"package_path"`
			Name        string `json:"name"`
			File        string `json:"file"`
			Line        int    `json:"line"`
			Column      int    `json:"column"`
			ValueExact  string `json:"value_exact"`
		} `json:"constants"`
	}
	if err := json.Unmarshal(cj, &payload); err != nil {
		return fmt.Errorf("parse constants.json: %w", err)
	}
	sj, err := os.ReadFile(filepath.Join(*artifacts, "summary.json"))
	if err != nil {
		return fmt.Errorf("read summary.json: %w", err)
	}
	var summary struct {
		Counts struct {
			DeclarationCount int `json:"declaration_count"`
			ConstBlockCount  int `json:"const_block_count"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(sj, &summary); err != nil {
		return fmt.Errorf("parse summary.json: %w", err)
	}

	res.DeclarationCountOK = summary.Counts.DeclarationCount == res.NamedDeclCount && payload.ConstantCount == res.NamedDeclCount
	res.BlockCountOK = summary.Counts.ConstBlockCount == res.ConstBlockCount

	artifactByKey := map[declKey]string{}
	var artifactKeys []string
	for _, c := range payload.Constants {
		k := declKey{file: c.File, line: c.Line, col: c.Column, name: c.Name}
		artifactByKey[k] = c.ValueExact
		artifactKeys = append(artifactKeys, fmt.Sprintf("%s:%d:%d:%s", k.file, k.line, k.col, k.name))
	}
	var checkKeys []string
	for _, d := range decls {
		checkKeys = append(checkKeys, fmt.Sprintf("%s:%d:%d:%s", d.key.file, d.key.line, d.key.col, d.key.name))
	}
	sort.Strings(artifactKeys)
	sort.Strings(checkKeys)
	res.PositionSetMatch = strings.Join(artifactKeys, "\n") == strings.Join(checkKeys, "\n")

	for _, d := range decls {
		switch {
		case d.evaluated:
			res.EvaluatedCount++
			want, ok := artifactByKey[d.key]
			if !ok {
				res.ValueMismatchCount++
				res.Mismatches = append(res.Mismatches, fmt.Sprintf("evaluated const missing from artifact: %s:%d:%d:%s", d.key.file, d.key.line, d.key.col, d.key.name))
				continue
			}
			if d.value.ExactString() != want {
				res.ValueMismatchCount++
				res.Mismatches = append(res.Mismatches, fmt.Sprintf("value mismatch %s:%d:%d:%s: independent=%s artifact=%s", d.key.file, d.key.line, d.key.col, d.key.name, d.value.ExactString(), want))
			} else {
				res.ValueMatchCount++
			}
		default:
			res.SkippedCount++
			res.SkipReasons[d.skip]++
		}
	}
	sort.Strings(res.Mismatches)

	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))

	if !res.DeclarationCountOK || !res.BlockCountOK || !res.PositionSetMatch || res.ValueMismatchCount != 0 {
		return fmt.Errorf("independent check FAILED (see mismatches above)")
	}
	fmt.Println("zsb-f05-check: independent reconciliation OK")
	return nil
}

// identUsesIotaName reports whether the expression contains the identifier
// "iota" (parser-only heuristic for block classification; value reconciliation
// below is what actually proves the analyzer's object-identity iota facts).
func identUsesIotaName(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == "iota" {
			found = true
			return false
		}
		return !found
	})
	return found
}

// ----------------------------- evaluator -----------------------------

// evaluator computes constant values from the parsed AST with go/constant.
// It resolves identifier references against function-local scopes and, for
// package-level constants, against the lazy per-directory package scope
// (cross-file). Anything else (external packages, non-basic conversions,
// unsupported forms) is an explicit skip.
type evaluator struct {
	pkgLevel     map[string]map[string]*declInfo
	dirOf        map[*ast.GenDecl]string
	declsByBlock map[*ast.GenDecl][]*declInfo
	cache        map[*declInfo]constant.Value
	visiting     map[*declInfo]bool
}

// basicKindByName are the basic types a constant conversion may name; anything
// else (named types such as derrors.Code) is a skip in this pass.
var basicKindByName = map[string]typesKind{}

type typesKind = int

const (
	kindBool = iota
	kindInt
	kindInt8
	kindInt16
	kindInt32
	kindInt64
	kindUint
	kindUint8
	kindUint16
	kindUint32
	kindUint64
	kindUintptr
	kindFloat32
	kindFloat64
	kindComplex64
	kindComplex128
	kindString
)

func init() {
	basicKindByName = map[string]typesKind{
		"bool": kindBool, "int": kindInt, "int8": kindInt8, "int16": kindInt16,
		"int32": kindInt32, "int64": kindInt64, "uint": kindUint, "uint8": kindUint8,
		"uint16": kindUint16, "uint32": kindUint32, "uint64": kindUint64,
		"uintptr": kindUintptr, "float32": kindFloat32, "float64": kindFloat64,
		"complex64": kindComplex64, "complex128": kindComplex128, "string": kindString,
		"byte": kindUint8, "rune": kindInt32,
	}
}

// evalBlock evaluates all specs of one const GenDecl into the function-local
// scope and writes the results back onto the block's decls (local blocks;
// package-level blocks go through evalDecl lazily).
func (ev *evaluator) evalBlock(gd *ast.GenDecl, scope map[string]constant.Value, dir string, blockDecls []*declInfo) {
	byPos := map[int][]*declInfo{} // specIdx -> decls of that spec
	for _, d := range blockDecls {
		byPos[d.specIdx] = append(byPos[d.specIdx], d)
	}
	for i, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		var val constant.Value
		var err error
		switch {
		case len(vs.Values) == 0:
			// Implicit repeat: textual substitution of the preceding non-empty
			// expression list, re-evaluated with the CURRENT spec's iota.
			val, err = ev.repeatValue(gd, i, 0, scope, dir)
		case len(vs.Values) != len(vs.Names):
			err = fmt.Errorf("skip: multi-name spec with %d values for %d names", len(vs.Values), len(vs.Names))
		default:
			val, err = ev.eval(vs.Values[0], scope, dir, i)
		}
		for _, d := range byPos[i] {
			if err != nil {
				d.skip = err.Error()
				continue
			}
			if val == nil {
				d.skip = "skip: implicit repeat without previous value"
				continue
			}
			d.value = val
			d.evaluated = true
		}
		if err == nil && val != nil {
			for _, name := range vs.Names {
				if name.Name != "_" {
					scope[name.Name] = val
				}
			}
		}
	}
}

// repeatValue implements Go's implicit-repeat rule for const specs that omit
// the expression list: the text of the preceding non-empty expression list is
// substituted and re-evaluated with the CURRENT spec's iota value.
func (ev *evaluator) repeatValue(gd *ast.GenDecl, specIdx, nameIdx int, scope map[string]constant.Value, dir string) (constant.Value, error) {
	for k := specIdx - 1; k >= 0; k-- {
		pvs, ok := gd.Specs[k].(*ast.ValueSpec)
		if !ok || len(pvs.Values) == 0 {
			continue
		}
		if nameIdx >= len(pvs.Values) {
			return nil, fmt.Errorf("skip: implicit repeat name index out of range")
		}
		return ev.eval(pvs.Values[nameIdx], scope, dir, specIdx)
	}
	return nil, fmt.Errorf("skip: implicit repeat without previous expression list")
}

// evalDecl lazily evaluates one package-level declaration (cross-file safe).
func (ev *evaluator) evalDecl(d *declInfo, _ []map[string]constant.Value) {
	if _, ok := ev.cache[d]; ok {
		return
	}
	if ev.visiting[d] {
		return
	}
	ev.visiting[d] = true
	defer delete(ev.visiting, d)

	vs, ok := d.gd.Specs[d.specIdx].(*ast.ValueSpec)
	if !ok {
		return
	}
	if d.nameIdx >= len(vs.Values) {
		// implicit repeat: re-evaluate the preceding non-empty expression list
		// with THIS spec's iota value
		v, err := ev.repeatValue(d.gd, d.specIdx, d.nameIdx, nil, ev.dirOf[d.gd])
		if err != nil {
			d.skip = err.Error()
			return
		}
		ev.cache[d] = v
		d.value = v
		d.evaluated = true
		return
	}
	v, err := ev.eval(vs.Values[d.nameIdx], nil, ev.dirOf[d.gd], d.specIdx)
	if err != nil {
		d.skip = err.Error()
		return
	}
	ev.cache[d] = v
	d.value = v
	d.evaluated = true
}

// envLookup resolves an identifier: function-local scopes, then the lazy
// package scope of dir.
func (ev *evaluator) envLookup(name, dir string, scopes []map[string]constant.Value) constant.Value {
	for i := len(scopes) - 1; i >= 0; i-- {
		if v, ok := scopes[i][name]; ok {
			return v
		}
	}
	if d, ok := ev.pkgLevel[dir][name]; ok {
		ev.evalDecl(d, scopes)
		if v, ok := ev.cache[d]; ok {
			return v
		}
	}
	return nil
}

// eval evaluates one constant expression with go/constant. dir is the package
// directory for package-level identifier resolution; iotaValue is the spec
// index within the enclosing const GenDecl (the Go iota).
func (ev *evaluator) eval(e ast.Expr, scope map[string]constant.Value, dir string, iotaValue int) (constant.Value, error) {
	scopes := []map[string]constant.Value{}
	if scope != nil {
		scopes = append(scopes, scope)
	}
	var rec func(e ast.Expr) (constant.Value, error)
	rec = func(e ast.Expr) (constant.Value, error) {
		switch x := e.(type) {
		case *ast.ParenExpr:
			return rec(x.X)
		case *ast.BasicLit:
			v := constant.MakeFromLiteral(x.Value, x.Kind, 0)
			if v.Kind() == constant.Unknown {
				return nil, fmt.Errorf("skip: unsupported literal %q", x.Value)
			}
			return v, nil
		case *ast.Ident:
			switch x.Name {
			case "iota":
				return constant.MakeInt64(int64(iotaValue)), nil
			case "true":
				return constant.MakeBool(true), nil
			case "false":
				return constant.MakeBool(false), nil
			}
			if v := ev.envLookup(x.Name, dir, scopes); v != nil {
				return v, nil
			}
			return nil, fmt.Errorf("skip: unresolvable identifier %q", x.Name)
		case *ast.SelectorExpr:
			return nil, fmt.Errorf("skip: qualified reference %s", selectorText(x))
		case *ast.UnaryExpr:
			v, err := rec(x.X)
			if err != nil {
				return nil, err
			}
			return constant.UnaryOp(x.Op, v, 0), nil
		case *ast.BinaryExpr:
			a, err := rec(x.X)
			if err != nil {
				return nil, err
			}
			b, err := rec(x.Y)
			if err != nil {
				return nil, err
			}
			switch x.Op {
			case token.LAND, token.LOR:
				if a.Kind() != constant.Bool || b.Kind() != constant.Bool {
					return nil, fmt.Errorf("skip: non-bool operand of %v", x.Op)
				}
				ab := constant.BoolVal(a)
				bb := constant.BoolVal(b)
				if x.Op == token.LAND {
					return constant.MakeBool(ab && bb), nil
				}
				return constant.MakeBool(ab || bb), nil
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				return constant.MakeBool(constant.Compare(a, x.Op, b)), nil
			case token.SHL, token.SHR:
				if b.Kind() != constant.Int || constant.Sign(b) < 0 {
					return nil, fmt.Errorf("skip: non-integer/negative shift count")
				}
				s, ok := constant.Uint64Val(b)
				if !ok || s > 1<<16 {
					return nil, fmt.Errorf("skip: shift count out of range")
				}
				return constant.Shift(a, x.Op, uint(s)), nil
			}
			return constant.BinaryOp(a, x.Op, b), nil
		case *ast.CallExpr:
			id, ok := x.Fun.(*ast.Ident)
			if !ok {
				return nil, fmt.Errorf("skip: non-identifier conversion")
			}
			kind, ok := basicKindByName[id.Name]
			if !ok {
				return nil, fmt.Errorf("skip: conversion to non-basic type %q", id.Name)
			}
			v, err := rec(x.Args[0])
			if err != nil {
				return nil, err
			}
			conv := convertBasic(v, kind)
			if conv.Kind() == constant.Unknown {
				return nil, fmt.Errorf("skip: conversion %s not representable", id.Name)
			}
			return conv, nil
		}
		return nil, fmt.Errorf("skip: unsupported expression %T", e)
	}
	return rec(e)
}

// convertBasic applies basic-type conversion semantics via go/constant.
func convertBasic(v constant.Value, kind typesKind) constant.Value {
	switch kind {
	case kindBool:
		return v
	case kindString:
		if v.Kind() == constant.String {
			return v
		}
		return constant.MakeUnknown()
	case kindInt:
		return constant.ToInt(v)
	case kindInt8, kindInt16, kindInt32, kindInt64:
		i := constant.ToInt(v)
		if i.Kind() == constant.Int && representableInt(i, kind) {
			return i
		}
		return constant.MakeUnknown()
	case kindUint, kindUint8, kindUint16, kindUint32, kindUint64, kindUintptr:
		i := constant.ToInt(v)
		if i.Kind() == constant.Int && representableInt(i, kind) {
			return i
		}
		return constant.MakeUnknown()
	case kindFloat32, kindFloat64:
		f := constant.ToFloat(v)
		if f.Kind() == constant.Float {
			return f
		}
		return constant.MakeUnknown()
	case kindComplex64, kindComplex128:
		c := constant.ToComplex(v)
		if c.Kind() == constant.Complex {
			return c
		}
		return constant.MakeUnknown()
	}
	return constant.MakeUnknown()
}

func representableInt(v constant.Value, kind typesKind) bool {
	n, ok := constant.Int64Val(v)
	if !ok {
		if u, uok := constant.Uint64Val(v); uok {
			return uintKindOK(u, kind)
		}
		return false
	}
	switch kind {
	case kindInt8:
		return n >= -128 && n <= 127
	case kindInt16:
		return n >= -32768 && n <= 32767
	case kindInt32:
		return n >= -2147483648 && n <= 2147483647
	case kindInt64:
		return true
	case kindUint, kindUint64, kindUintptr:
		return n >= 0
	case kindUint8:
		return n >= 0 && n <= 255
	case kindUint16:
		return n >= 0 && n <= 65535
	case kindUint32:
		return n >= 0 && n <= 4294967295
	}
	return false
}

func uintKindOK(u uint64, kind typesKind) bool {
	switch kind {
	case kindUint, kindUint64, kindUintptr:
		return true
	case kindUint8:
		return u <= 255
	case kindUint16:
		return u <= 65535
	case kindUint32:
		return u <= 4294967295
	}
	return false
}

func selectorText(sel *ast.SelectorExpr) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "%s.%s", exprText(sel.X), sel.Sel.Name)
	return b.String()
}

func exprText(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return selectorText(x)
	}
	return "?"
}

// ----------------------------- shared helpers (duplicated on purpose:
// this check is independent of the analyzer binary) -----------------------------

func provenanceGate(source, expected string) error {
	inside, err := gitText(source, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		return fmt.Errorf("is-inside-work-tree: %w", err)
	}
	if strings.TrimSpace(inside) != "true" {
		return fmt.Errorf("not inside a git work tree")
	}
	head, err := gitText(source, "rev-parse", "HEAD")
	if err != nil {
		return fmt.Errorf("rev-parse HEAD: %w", err)
	}
	if strings.TrimSpace(head) != strings.TrimSpace(expected) {
		return fmt.Errorf("HEAD mismatch: checkout HEAD=%s != -source-commit=%s", strings.TrimSpace(head), strings.TrimSpace(expected))
	}
	status, err := gitText(source, "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("status --porcelain: %w", err)
	}
	if strings.TrimSpace(status) != "" {
		return fmt.Errorf("working tree not clean")
	}
	return nil
}

func productionFiles(repo, commit, absSource string) ([]string, error) {
	out, err := gitText(repo, "ls-tree", "-r", "--name-only", commit)
	if err != nil {
		return nil, fmt.Errorf("ls-tree: %w", err)
	}
	var all []string
	for _, line := range strings.Split(out, "\n") {
		p := strings.TrimSpace(line)
		if p == "" || !strings.HasSuffix(p, ".go") {
			continue
		}
		all = append(all, p)
	}
	sort.Strings(all)
	var prod []string
	for _, p := range all {
		if strings.HasSuffix(p, "_test.go") || strings.HasPrefix(p, "vendor/") || strings.HasPrefix(p, "zcode_docs/") {
			continue
		}
		// Generated files: none exist at the frozen commit (the analyzer
		// enforces the same exclusion set; 0 found there, 0 expected here).
		prod = append(prod, p)
	}
	return prod, nil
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
