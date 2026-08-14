# ZSB-E09 — Go OS process and filesystem mutation call index

Exact offline static index of Go standard-library **OS process** and
**filesystem-mutation** call sites in the XUI production source, built with the
Go parser + `go/types` using **object identity** (`go/types` `Object`), never
text/name matching.

## What it indexes

- **Inputs:** git-tracked production `*.go`, `go.mod`, `go.sum` at the frozen
  source-base commit. **Excluded:** `*_test.go`, `vendor/`, generated files
  (header line matching `^// Code generated .* DO NOT EDIT\.$`), and sidecar
  content (`zcode_docs/`).
- **Indexed callees** (resolved by `go/types` object identity to the exact
  standard-library `*types.Func`):
  - `os/exec`: `Command`, `CommandContext`
  - `os`: `Create`, `Mkdir`, `MkdirAll`, `MkdirTemp`, `Rename`, `Remove`,
    `RemoveAll`, `Symlink`, `Chmod`, `Chown`, `Lchown`, `Truncate`,
    `WriteFile`, `OpenFile`
  - `path/filepath`: in scope, but the standard-library package defines no
    functions that create/write/rename/remove/chmod/chown/mkdir/truncate (all
    are pure path operations or read-only traversal); 0 sites.
- **Per resolved call site:** repo-relative `file`, `line`, `column`, the
  enclosing top-level function, mutation kind(s), and every argument captured
  by position and resolved parameter name — string-literal arguments record
  their verbatim value; every other argument is marked `dynamic` with its
  verbatim source text (byte-range substring of the file, never interpreted).
  Arguments bound to a command/path parameter name are flagged
  `path_or_command`; the first such argument is surfaced as the call's
  `command_or_path`.
- **Unresolved candidates:** selector/direct calls whose callee NAME matches a
  target callee name but whose resolved object is NOT the standard-library
  target (wrapping-interface dispatch such as `fs.MkdirAll` →
  `Filesystem.MkdirAll`, or unrelated same-named methods). Recorded separately
  with their exact resolved callee identity and NEVER asserted to be mutations.

References/callees not resolvable by object identity are facts only; nothing is
guessed and no security/risk/readiness conclusion is made.

## Provenance gate

`-source-commit` is **mandatory**. Before any analysis the generator verifies:

1. `git -C <source> rev-parse --is-inside-work-tree` == `true`;
2. `git -C <source> rev-parse HEAD` exactly equals `-source-commit`;
3. `git -C <source> status --porcelain` is empty.

On any mismatch it exits `1` and writes **no artifact**.

## Usage

```sh
./run.sh <frozen-checkout> <source-commit-sha> calls.json calls.tsv
```

`run.sh` keeps all Go caches outside the repository, downloads module
dependencies once, then runs the generator offline with `GOPROXY=off
-mod=readonly`. To reuse a populated cache across runs set
`ZSB_E09_CACHE_DIR=<dir>`.

Direct invocation (caches must already be populated):

```sh
go run . -source <frozen-checkout> -source-commit <sha> \
         -out calls.json -tsv calls.tsv
```

## Output

JSON (`calls.json`) with 2-space indent, **sorted keys**, and a trailing
newline: a stable `meta` block (task id, source commit, module/go directive,
production file count + sha-256, package list, target callee/kind tables,
callee/package/kind count reconciliation, resolution/argument/dynamic models,
exclusions) plus a sorted `resolved_calls` array and a sorted
`unresolved_candidates` array. TSV (`calls.tsv`) is a flat navigation view:
`callee_package, callee, mutation_kinds, file, line, column, enclosing_package,
enclosing_func, command_or_path_kind, command_or_path_value`. No timestamps,
host paths, or map-iteration order; repo-relative paths only.

## Stop conditions

If any production package fails to type-check, any production package/file is
not loaded, or a standard-library target symbol cannot be resolved, the
generator stops and writes no artifact (no degradation to regex or source
repair). Callee identity is never guessed.
