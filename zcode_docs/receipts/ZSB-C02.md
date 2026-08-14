# ZSB-C02 receipt — Go interface satisfaction fact matrix

- Issue: #428 (ZSB-C02)
- Task ID: ZSB-C02
- Branch: `zcode/ZSB-C02-go-interface-satisfaction-matrix`
- Mailbox base: `2da78db4712b14041600a23247e79417f6281da1`

> A committed file cannot embed its own commit SHA, so the reviewed delivery
> head and PR are recorded by the Batch Controller in the Issue
> `state=check-pending` line (per protocol: the GitHub Issue is the real-time
> authority). This receipt records only deterministic data. There is no
> `pr=<pending> head=<pending>` block here.

## What was produced

A mechanical, `go/types`-verified matrix of XUI-owned named interfaces and the
local named types whose exact Go method sets satisfy them, in value form `(T)`
and pointer form `(*T)`. Pure navigation facts — no architecture, ownership,
contract, readiness, or composition finding.

## Frozen bases

- Read-only source base analyzed: `7eb22808a8b23309b3a0672a36fb3e179f7bdccf`
  (module `github.com/wcyws/xui`, go directive `1.25.0`, 26 production
  packages).
- Mailbox base / branch HEAD before this commit: `2da78db4712b14041600a23247e79417f6281da1`.
- Analysis was performed on a CLEAN DETACHED checkout at the source base, never
  on the branch worktree.

## Inputs (frozen)

- Production Go files (non-`*_test.go`, XUI-owned): **83**
- Production Go files SHA-256 (over sorted `relpath\n<file-sha256>\n`):
  `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8`
- Production named interface declarations: **26** (the Issue states 26;
  verified — `TxRunner` is declared in two packages, so there are 26
  declarations and 25 distinct production interface names).
- Test-only named interface declarations discovered: 1 (`testingT` in
  `internal/node/install/fakes_test.go`), included and flagged `test_only`.
- Named types scanned (production + test, non-alias): 266.

The `meta.inputs` block of the artifact records `prod_go_file_count`,
`prod_go_files_sha256`, and `named_interface_count`.

## Artifact

- `zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json`
- Valid JSON (`jq -e .` parses); stable 2-space indent, LF endings, sorted
  records, repo-relative paths, no timestamps / absolute paths / host names.
- Records emitted: **126** `(interface, type, form)` triples, each decided by
  `go/types` method-set satisfaction.
  - value form: 39, pointer form: 87.
  - production records (`test_only == false`): 63; test-only records: 63.
- Artifact SHA-256:
  `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337`

## How each pair is verified (no name-based inference)

Every emitted pair is decided by the canonical `go/types` predicates applied
per pair:

- value form: `types.Implements(T, I)`
- pointer form: `types.Implements(types.NewPointer(T), I)`

where `I` is the interface's `*types.Interface` underlying type and `T` is the
named type. Method sets are rendered with `types.NewMethodSet`; signatures use
`types.ObjectString` with a package-path qualifier. Loading is via
`golang.org/x/tools/go/packages` (`NeedTypes`, `Tests: true`) in a single load
so the whole universe shares one importer; any package reporting a load error
aborts the run without writing an artifact (the frozen base vets cleanly).

Interface types are included as providers (they are named types with method
sets), so the matrix also records interface subtyping (e.g.
`CredentialUpdaterRepository` satisfies `CredentialGetter` — it embeds it;
`nodeMetaRepository` satisfies `MetaReader`) and reflexive self-satisfaction
(`I` implements `I` in value form). A pointer-to-interface value is correctly
NOT reported (`*I` does not implement `I`).

Spot-checks confirmed against source:
- `Clock` (value-receiver `Now`) → `RealClock` and the `fixedClock` fake satisfy
  in both value and pointer form.
- `CommandRunner` → `ExecRunner` (value receivers) in both forms; the
  `fakeRunner` fake (pointer receivers) in pointer form only.
- `Filesystem` (value receivers) → `OSFilesystem` in both forms.

## Provenance gate

The generator takes `-source <checkout>` and a mandatory `-source-commit`. It
runs the following checks via git plumbing BEFORE any analysis and before
creating the output directory; on any failure it exits `1` writing NO artifact:

1. `-source` is inside a git work tree (`git rev-parse --is-inside-work-tree`).
2. `git rev-parse HEAD` exactly equals `-source-commit`.
3. `git status --porcelain` is empty.

### Mismatch-rejection proof (no artifact written)

| case | invocation | result |
|---|---|---|
| wrong `-source-commit` | `-source-commit 2da78db4…` against HEAD `7eb22808…` | exit 1; `HEAD … != declared -source-commit …`; no artifact |
| dirty tree | touch + append in checkout at `7eb22808…` | exit 1; `working tree not clean`; no artifact |
| missing `-source-commit` | omit flag | exit 1; `-source-commit is required`; no artifact |

In all three cases the output directory's `interface_satisfaction.json` was
confirmed absent after the run.

## Two clean runs (byte-identical)

Two independent clean detached checkouts of `7eb22808…` were analyzed with temp
`GOCACHE`/`GOMODCACHE` outside the repo and `-mod=readonly`:

- run 1: `/tmp/c02-frozen` → `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337`
- run 2: `/tmp/c02-frozen2` → `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337`
- `diff` of the two artifacts: empty (identical).
- A third reproduction via `./run.sh` (builds the generator, materializes a
  fresh detached checkout, runs the generator) produced the same SHA-256.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-C02/go.mod`
- `zcode_docs/tools/ZSB-C02/go.sum`
- `zcode_docs/tools/ZSB-C02/main.go`
- `zcode_docs/tools/ZSB-C02/run.sh`
- `zcode_docs/tools/ZSB-C02/README.md`
- `zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json`
- `zcode_docs/receipts/ZSB-C02.md`

No path outside the issue allowlist is touched. No production code, `main`,
`docs/**`, `.github/**`, or other task directories are modified.

## Minimum proof

| check | result |
|---|---|
| mailbox base HEAD == `2da78db4…` | true |
| analysis on clean detached checkout at `7eb22808…` | true |
| production Go file count | 83 |
| production Go files SHA-256 | `400464d5…` (independently recomputed, matches) |
| production named interface declarations | 26 (Issue claim verified) |
| named types scanned | 266 |
| pairs emitted (go/types-verified) | 126 |
| `jq -e .` parses artifact | true |
| two independent runs byte-identical | true (sha256 equal) |
| provenance mismatch/dirty/missing → exit 1, no artifact | true (3 cases) |
| `git diff --check` clean | true |
| changed paths ⊆ allowlist | true |

## Determinism

- No timestamps, absolute paths, host names or environment-derived data in the
  artifact or generator output.
- Records sorted by interface (package, file, line, name) then type (package,
  file, line, name) then form; method sets sorted by method name.
- All paths repo-relative; empty method sets rendered as `[]` (never `null`).

## Stop condition

Complete: all 26 production named interface declarations discovered and
verified; every emitted pair verified by `go/types` method-set satisfaction;
artifact deterministic across two clean runs; provenance gate proven to reject
mismatched/dirty/missing inputs without writing an artifact; changed paths
within the allowlist; `git diff --check` clean. No blocker remains.
