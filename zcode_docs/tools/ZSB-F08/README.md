# ZSB-F08 — Go error observation and wrapping index

Exact offline index of Go error **observation** and **wrapping** call sites in
the XUI module: `errors.Is`, `errors.As`, `errors.Join`, `errors.Unwrap`, and
`fmt.Errorf` (split into `%w`-wrapping, non-`%w`, and dynamic-format buckets).
Recognition is **import-aware** and uses `go/types` **identity** (`Info.Uses` on
the callee identifier, restricted to the function objects of package path
`errors` / `fmt`), never text/name matching — aliased imports such as
`stderrors "errors"` are handled exactly, and same-name methods or struct fields
of other types are rejected by construction. Pure navigation facts: no
error-contract, correctness, or quality judgments.

## What it indexes

- **Inputs:** git-tracked production `*.go` and `*_test.go` files plus `go.mod`
  and `go.sum` at the frozen source-base commit. **Excluded from both:**
  `vendor/` (none present) and sidecar content (`zcode_docs/`). Generated
  files (header line matching `^// Code generated .* DO NOT EDIT\.$`) are
  excluded from the production set.
- **One `go/packages` load with `Tests:true`:** each `*_test.go` file is
  type-checked exactly once in its compiled variant (internal test files in the
  `path [path.test]` variant, external `package foo_test` files in the
  `path_test [path.test]` variant); each production file is walked exactly once
  in its plain package. Internal/external classification comes from the
  package clause and is asserted against the compiled variant.
- **Per recognized call:** operation, repo-relative `file`/`line`/`column`
  (callee expression start), `file_class` (`production` | `internal_test` |
  `external_test`), compiled package, `package_under_test`, enclosing
  top-level declaration (`Recv.Method` for methods, `""` +
  `package_top_level` outside every top-level function; test files additionally
  get the mechanical `Test`/`Benchmark`/`Fuzz`/`Example`/helper classification
  by name prefix only).
- **Statically resolved facts, where determinable:**
  - `errors.Is` — target expression; `status=resolved` with
    `pkgpath.Name` identity, object kind, package/local scope and static type
    when the target is exactly an identifier or package-qualified selector;
    otherwise `status=dynamic` (never guessed).
  - `errors.As` — target expression plus the mechanically peeled base type
    (`as_base_type`, `as_base_kind` ∈ `named_type`/`alias`/`interface`/
    `basic`/`type_param`/`other`/`non_pointer`; `alias` = a Go type alias as
    statically written, kept distinct from its target), pointer depth, the
    resolved named/alias type object when the base has one, and a mechanical
    owner tag (`module`/`stdlib`/`external`).
  - `errors.Join` — every argument as a wrapped expression (resolved/dynamic;
    a variadic spread `f(xs...)` marks the spread argument `spread`).
  - `errors.Unwrap` — the operand as one wrapped expression.
  - `fmt.Errorf` — the exact constant format string (from the `go/types`
    constant value of the first argument) and the expressions mapped to `%w`
    verbs by a mechanical verb scanner mirroring `fmt` argument consumption
    (`%%` none, other verbs one, `*` width/precision one each before the
    verb's own argument, `%[n]v` explicit indexing).
- **Never guessed:** non-`%w` `fmt.Errorf` is counted in its own
  `fmt.Errorf(non_w)` bucket and never guessed as wrapping; a non-constant
  format string lands in `fmt.Errorf(dynamic_format)` and is never classified
  either way; a `%w` verb with no corresponding argument is recorded
  `arg_missing`.

## Provenance gate

`-source-commit` and `-mailbox-commit` are **mandatory**. Before any analysis
the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty;
4. `git -C <source> rev-parse --verify <mailbox-commit>^{commit}` succeeds and
   resolves to exactly the declared mailbox-base commit SHA (input-existence
   proof, same exactness class as the source base). The mailbox base is
   recorded in the provenance of `error_observations.json` and `summary.json`.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> <mailbox-commit-sha> error_observations.json error_observations.tsv summary.json
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_F08_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> -mailbox-commit <sha> \
         -out error_observations.json -tsv error_observations.tsv -summary summary.json
```

## Stop conditions

If any production or test package/variant fails to load or type-check, any
input file is not analyzed exactly once, the internal vs external attribution
cannot be asserted against a loaded production package, an invoked callee named
`Is`/`As`/`Join`/`Unwrap`/`Errorf` fails to resolve to a `go/types` object
(ambiguous callee identity), or the independent second-pass candidate recount
disagrees with the emitted records, the generator stops and writes no artifact
(no degradation to regex or name-matching heuristics).
