# ZSB-C02 — Go interface satisfaction matrix

Mechanical, `go/types`-verified fact matrix of XUI-owned named interfaces and
the local named types whose exact Go method sets satisfy them, in value form
`(T)` and pointer form `(*T)`.

## What it emits

For the frozen XUI source base, `interface_satisfaction.json` contains:

- `meta` — `task_id`, `source_base_commit`, `module_path`, `go_directive`,
  `generator`, and `inputs` (`prod_go_file_count`, `prod_go_files_sha256`,
  `named_interface_count`).
- `records` — one entry per `(interface, type, form)` triple where `go/types`
  confirms method-set satisfaction. Each record carries:
  - `interface` — name, package import path, repo-relative file, line,
    `test_only`.
  - `type` — name, package import path, repo-relative file, line, underlying
    `kind` (struct/interface/...), `test_only`.
  - `form` — `value` (method set of `T`) or `pointer` (method set of `*T`).
  - `test_only` — true if either endpoint is declared in a `*_test.go` file.
  - `required` — the interface's full method set (sorted by method name).
  - `provided` — the type's method set in that form (sorted by method name).

Records are sorted by interface package/file/line/name, then type
package/file/line/name, then form. Paths are repo-relative. No timestamps,
absolute paths, host names, or environment-derived values appear anywhere.

## How it decides

Every emitted pair is decided by the canonical `go/types` predicates, never by
name matching:

- value form: `types.Implements(T, I)`
- pointer form: `types.Implements(types.NewPointer(T), I)`

where `I` is the interface's `*types.Interface` underlying type and `T` is the
named type. Method sets are rendered with `types.NewMethodSet`; signatures use
`types.ObjectString` with a package-path qualifier. Interface types are
included as providers (they are named types with method sets), so the matrix
also records interface subtyping (e.g. `CredentialUpdaterRepository` satisfies
`CredentialGetter` because it embeds it) and reflexive self-satisfaction.

## Provenance gate

Before any analysis the tool verifies, via git plumbing against `-source`:

1. `-source` is inside a git work tree,
2. `git rev-parse HEAD` exactly equals `-source-commit`,
3. `git status --porcelain` is empty.

On any failure it exits `1` **without writing any artifact**. `-source-commit`
is mandatory. Mismatched or missing provenance therefore cannot produce an
artifact.

## Reproduce

```
cd zcode_docs/tools/ZSB-C02
./run.sh /path/to/xui 7eb22808a8b23309b3a0672a36fb3e179f7bdccf /tmp/c02-out
```

`run.sh` builds the generator, materializes a clean detached checkout at the
commit (temp caches outside the repo, `-mod=readonly`), runs the generator, and
prints the artifact sha256. Run it twice on independent checkouts to confirm
byte-identical output.

Direct invocation:

```
go run . -source <clean-checkout> \
         -source-commit 7eb22808a8b23309b3a0672a36fb3e179f7bdccf \
         -out <dir>
```

## Scope notes

- Production named interfaces: 26 declarations across 26 production packages
  (one name, `TxRunner`, is declared in two packages).
- Test-only endpoints are included and flagged `test_only`; they are never
  classified as production providers.
- This tool emits pure navigation facts only. It draws no architecture,
  ownership, contract, readiness, or composition conclusions.
