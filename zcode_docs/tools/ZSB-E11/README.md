# ZSB-E11 — Go test and subtest topology index

Exact offline index of the Go **test topology** of a frozen checkout:
Test/Benchmark/Fuzz/Example declarations in git-tracked `*_test.go` files plus
every nested `t.Run` / `b.Run` / `f.Fuzz` call site, built with the Go parser +
`go/types` using **object identity** (`Info.Types` / `Info.Uses` / `Info.Defs`),
never text/name matching.

## What it indexes

- **Inputs:** every git-tracked `*_test.go` file at the frozen source-base
  commit (`git ls-tree`, nothing excluded; internal and external `x_test`
  packages, all loaded with `go/packages` `Tests:true`).
- **Entrypoints:** every top-level function whose name has a go-test prefix —
  `Test*` (test), `Benchmark*` (benchmark), `Fuzz*` (fuzz), `Example*`
  (example) — with package path/name, internal/external test-package kind,
  file/line/column, parameter count and resolved parameter type, the mechanical
  `matches_go_test_signature` fact, and the number of Run/Fuzz sites lexically
  inside it.
- **Run/Fuzz sites:** every call `X.Run(...)` / `X.Fuzz(...)` whose receiver
  resolves **by go/types identity** to `*testing.T` / `*testing.B` /
  `*testing.F`. Each site records repo-relative `file`/`line`/`column`,
  `method`, `receiver_type`, `name_kind` (`literal` | `dynamic` | `missing` |
  `not_applicable`), the exact interpreted spelling for literal names, the
  verbatim source expression (`name_expr`) for dynamic names, the enclosing
  top-level function (entrypoint or helper), the chain of lexically enclosing
  Run/Fuzz sites, `nesting_depth`, `nesting_paths` (one per reaching
  entrypoint, dynamic segments rendered as `<dynamic:expr>`, never guessed),
  the reaching `entrypoints` (object-identity call graph), and the
  table-driven `range_loop` fact when the site sits inside a range loop.
- **Separate facts, never guessed:** selector calls named `Run`/`Fuzz` whose
  receiver is NOT a testing pointer type (e.g. `exec.Cmd.Run`) are recorded in
  `non_testing_run_fuzz_calls`; sites whose receiver type cannot be resolved
  are recorded in `unresolved_facts`; sites whose enclosing function has no
  statically reachable entrypoint carry `entrypoint_unresolved: true`.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**. It also stops (exit 1,
no artifact) if any package fails to load/type-check, or if the analyzed test
files do not equal the input set exactly.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> topology.json topology.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E11_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out topology.json -tsv topology.tsv
```

## Output

`topology.json`: stable `meta` block (task id, source commit, module path,
input file list + per-file sha256, aggregate `test_go_files_sha256`, entrypoint
and name-kind counts, nesting facts, models) plus sorted `entrypoints`,
`run_fuzz_sites`, `non_testing_run_fuzz_calls` and `unresolved_facts` arrays.
All paths are repo-relative; sorting is explicit; no timestamps, host paths or
map iteration order leak into the artifact. `topology.tsv` is a flat
grep-friendly view of the same facts.
