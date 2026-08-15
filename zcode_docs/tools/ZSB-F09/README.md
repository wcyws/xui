# ZSB-F09 — Go test resource-lifecycle helper index

Exact offline index of **test resource-lifecycle helper usage** for the frozen
XUI source base: Test/Benchmark/Fuzz/helper **enclosures** and the resolved
**testing.T/B/F** calls to `Helper`, `Cleanup`, `TempDir`, `Setenv` and
`Parallel`, built with ONE `go/packages` load with tests enabled and
`go/types` **object identity** (`Info.Selections` / `Info.Uses`), never
text/name matching. Pure navigation facts — no coverage, isolation or quality
inference.

## What it indexes

- **Inputs:** git-tracked `*_test.go` files (plus `go.mod`/`go.sum`) at the
  frozen source-base commit. **Excluded:** `vendor/` (none present) and the
  sidecar (`zcode_docs/`). Production (non-test) files are not scanned for
  sites; test-local types *declaring* one of the five method names are recorded
  separately as lookalike declarations.
- **Candidate sites:** every selector expression (`x.Helper`, `x.Cleanup`,
  `x.TempDir`, `x.Setenv`, `x.Parallel`) in a tracked test file — call, method
  value or other reference. Each is classified **only** by `go/types`:
  - `resolved` — the selection resolves to a method whose receiver base named
    type is declared in package `testing` (`T`, `B`, `F`, `TB`, `PB`, `M`);
    `testing_receiver` records the resolved receiver (e.g. `*testing.T`);
  - `dynamic_receiver` — the selection resolves to a method of a **non-testing
    interface**; the static receiver is that interface and the runtime target
    is unknown and **never guessed**;
  - `non_testing_lookalike` — the selection resolves to a concrete
    non-testing type's method, a field, a package member or another same-named
    object (`lookalike_kind` / `lookalike_object`).
  A selector that neither resolves nor names a package member is an **ambiguous
  receiver identity**: the generator stops and writes no artifact.
- **Enclosure:** the enclosing top-level function with a mechanical kind
  (`Test*` => test, `Benchmark*` => benchmark, `Fuzz*` => fuzz, `Example*` =>
  example, else `helper`; `package_top_level` outside every top-level
  function); whether the **immediate** enclosing function is that top-level
  function or a func literal; and whether that immediate func literal is a
  direct argument of a `.Run(` call (`subtest_closure`).
- **Receiver binding:** `parameter` (with name, owner and 0-based position),
  `method_receiver`, `local_var`, `package_var`, `field`, `non_identifier`,
  `other` — resolved by object identity, plus the receiver's static type.
- **Callback / binding shape:** for every `Cleanup` call the argument form
  (`func_literal` | `named_func` | `method_value` | `func_variable` |
  `call_result` | `conversion` | `generic_instantiation` | `other`) with the
  resolved target's declaration position when it lies inside the frozen
  checkout; `arg_count` is recorded for every call site.
- **Second pass (independent, import-aware, AST-only):** every input test file
  is re-parsed with `go/parser` (no type information); every selector of the
  five names must reconcile exactly with the typed classification multiset
  (per file and in total) and each file's `testing` import must agree with the
  typed pass, or the run stops with no artifact.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**. `-mailbox-commit` is
mandatory and recorded verbatim in the artifact meta (it is metadata only; the
mailbox-base worktree is never analyzed).

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <mailbox-commit-sha> \
         test_lifecycle.json test_lifecycle.tsv summary.json
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_F09_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> \
         -out test_lifecycle.json -tsv test_lifecycle.tsv -summary summary.json
```

## Determinism

All arrays are explicitly sorted (sites by file/line/column/method/
classification/site_form; enclosures by file/name; test_files by file;
lookalike_declarations by file/line/column/name); maps are key-sorted by
`encoding/json`; paths are repo-relative; no timestamps, host paths, absolute
paths or environment ordering appear in any artifact. Unknown facts are
explicit (`dynamic_receiver` objects, `lookalike_object`, empty fields) and
never guessed.

## Stop conditions

If any package or test variant fails to load or type-check, any input test file
is not type-checked exactly once in its compiled variant, the AST/typed
multiset or import reconciliation fails, a count reconciliation fails, or a
receiver identity is ambiguous, the generator stops and writes no artifact
(no degradation to regex or name-matching heuristics).
