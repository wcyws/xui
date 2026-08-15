# ZSB-F13 receipt — Go callable navigation bundle

- **Issue:** wcyws/xui #486 (ZSB-F13) — Go callable navigation bundle
- **Task ID:** `ZSB-F13`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no GitHub writes)
- **Branch:** `zcode/ZSB-F13-go-callable-nav-bundle`
- **Worktree:** `/work/zcode-wt/F13`
- **Mailbox base (worktree starting HEAD):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`
- **Declared batch source base (recorded in artifacts):** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **blocked_by:** none

## Value

One deterministic **navigation bundle** (`callables.json`) keyed by canonical
production callable (`package_path:receiver:name:kind`), joining three
accepted frozen artifacts by **exact canonical identity** (the shared
`declaration_key` model of ZSB-E01/C01/E03 — never name-only matching):

| dossier section | producer |
|---|---|
| `declaration` facts (+ `e01_observed` flag) | ZSB-E01 |
| `callers` (reverse view, sites verbatim) | ZSB-E01 `callee_to_caller.json` |
| `callees` (forward view, edge kind + sites verbatim) | ZSB-E01 `caller_to_callee.json` |
| `unresolved_calls` (category/fun_text/callee_pkg verbatim) | ZSB-E01 `unresolved_dynamic.json` |
| `production_references` (`how` sites verbatim) | ZSB-C01 |
| `test_references` (role/test_kind/enclosing sites verbatim) | ZSB-E03 |

Every joined fact carries its producer artifact path + SHA-256 + declared
source base (per-section `provenance` objects). Synthetic `<package-init>`
callers are preserved under `init_callers` (not callable keys); C01/E03
non-callable declarations (type/var/const) are preserved record-for-record
under `non_callable_declarations`; the 70 E03 `test_file` records are
preserved in `summary.json`. Pure join: **no Go compilation, no source
re-analysis, no correctness/completion conclusion added.**

## Frozen inputs (verified at mailbox base BEFORE any output)

| input | sha-256 (pinned, verified as blob of `3ec596f…`) |
|---|---|
| `zcode_docs/artifacts/ZSB-E01/caller_to_callee.json` | `85c614f0c1100d2de5f2f9c4cd370494aaac419c87b0c52f5b834d9ac9c88cad` |
| `zcode_docs/artifacts/ZSB-E01/callee_to_caller.json` | `c474a68be37700708844eee9b288f64c02fc62976b15a20d36bac5b7547feb49` |
| `zcode_docs/artifacts/ZSB-E01/summary.json` | `16e2f2f7459ef83454fb4527303124cb672b40d9e871aa32b8bd195cf317193d` |
| `zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json` | `0616b555116b0cb5fb2d87f8c0cccb6302c2ff88e86a71c28c4d7792d210a5a5` |
| `zcode_docs/artifacts/ZSB-E03/test_references.json` | `efd12c6f707cba14b8fb03e085e4a3c1f4dc95b5640057c58ae70edc085b615b` |
| `zcode_docs/artifacts/ZSB-C01/references.json` | `58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162` |

## Source-base / scoped-input compatibility (Issue stop condition) — COMPATIBLE

The three producers declare **two distinct** source base commits
(ZSB-E01/ZSB-E03 `772d0bb93401e62d52b9eaa272c89b810f413de6`,
ZSB-C01 `7eb22808a8b23309b3a0672a36fb3e179f7bdccf`). The join is permitted
because compatibility is **recomputed, not trusted**: all three declare the
identical scoped production-Go inputs, and `join.py` independently
recomputes the scoped hash (the producers' own recipe: sha256 over
`relpath\n<file-sha256>\n` for the 83 non-test/non-vendor/non-sidecar/
non-generated `.go` files) **from the frozen git object store at every
declared base and at the batch source base**:

| base | recomputed prod-Go hash (83 files) | result |
|---|---|---|
| `772d0bb…` (E01, E03) | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH (== shared declared) |
| `7eb2280…` (C01) | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH (== shared declared) |
| `1472317…` (batch base) | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH |

`module_path`, `go_directive`, `prod_go_file_count` (83), `package_count`
(26) and the package list are identical across all three metas (gate-
enforced). E03-only scopes verified at its base: 70 test files
`5e0adc4443b4cdc9bde81420807b3428513e9de501a0ae7bb7345454bb2ce4e5`,
`go.mod` `57017f61…`, `go.sum` `774c268f…`. Also independently confirmed
with plain shell (`git ls-tree`/`git show` + `sha256sum`, no producer
code). The analyzed bases are separate commits (not ancestors of the
mailbox base, which carries the frozen artifacts themselves); any hash or
meta disagreement is a hard stop with no output (see mismatch proofs).

## Tool

`zcode_docs/tools/ZSB-F13/` — `run.sh <repo> <mailbox-commit> <out-dir>`
(gate: work tree; mailbox commit == frozen pin; clean tree when
`HEAD` == mailbox; six inputs extracted **from the pinned blobs** and
hash-checked), `join.py` (python3 stdlib only; all meta-compatibility,
identity and count gates; writes only after every gate passes),
`README.md`. Inputs are always read from the pinned mailbox blobs, so the
tool re-runs byte-identically even after this task's commit lands on top
of the mailbox base. Proof runs execute from a fresh shared-alternate
clone in `/tmp` checked out clean at the mailbox base (nothing registered
in or written to the task worktree or the main checkout).

```
./zcode_docs/tools/ZSB-F13/run.sh /tmp/f13-clone 3ec596f13d83687e4157691b767dabb9d5fd3dee <out-dir>
```

| tool file | sha-256 |
|---|---|
| `tools/ZSB-F13/join.py` | `d9f663600ecceb0221d1a836e8ca5ad2676da98d7c770e0e81efe03c18f7e68f` |
| `tools/ZSB-F13/run.sh` | `6b1b228f00bab73029cc05d55a147dee4486b6577ed99a149d0aeaa3698b4532` |
| `tools/ZSB-F13/README.md` | `131e9c2fec62c0966058ef8c3bf01b961e580386d7bfd1d4a8662c645d5a827f` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-F13/callables.json` | 6054872 | `0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4` |
| `artifacts/ZSB-F13/summary.json` | 38448 | `e78c6087e68cf7c4b1e288f206be7f05d6bd5b563929c18631038f7e075b9d06` |

Stable `meta` (task id, batch source base, mailbox base, six input
hashes + declared bases, full source-base compatibility evidence),
recursively sorted keys, indent 2, trailing newline; no timestamps, host
paths or environment ordering.

## Counts (machine-enforced gates, all PASS)

| fact | count |
|---|---|
| total callables (func/method universe = C01 == E03 set == E01 `declaration_count`) | **422** (305 func + 117 method) |
| with callers / **zero-caller (kept)** | 307 / **115** |
| with callees / zero-callee | 237 / 185 |
| with unresolved calls | 215 (1037 items total: 630 external, 251 builtin, 122 interface_dispatch, 34 func_value) |
| with test refs / **zero-test (kept)** | 133 / **289** |
| with production refs / without | 312 / 110 |
| E01-observed / E01-unobserved (flagged `e01_observed:false`) | 397 / 25 |
| zero joined activity at all (still present) | 19 |
| E01 resolved edges (forward == reverse, machine-checked) | 676 distinct / 984 sites (function 639, method 263, generic_instantiation 82) |
| synthetic `<package-init>` callers | 6 (2 with resolved edges, 4 unresolved-only) |
| joined production ref sites (callables / non-callables / total) | 989 / 1533 / 2522 (== C01 meta) |
| joined test ref sites (callables / non-callables / total) | 1371 / 1888 / 3259 (== E03 meta; 1870 internal + 1389 external) |
| non-callable declarations preserved | 412 distinct keys / 413 records each from C01 and E03 (1 duplicated `_` var key, occurrence-suffixed) |
| unmatched per input (func/method keys) | **0 everywhere** — `summary.json#unmatched` lists are gate-enforced empty; every input record appears in the bundle or an explicit non-callable/init/test-file section |

## Minimum proof — results

- **Reconciliation (independent second checker, not the tool):** every one
  of the 239 E01 caller entries, 307 callee entries, 1037 unresolved items,
  835 C01 records (2522 sites), 835 E03 records (3259 sites) and 70 E03
  test-file records is present in the bundle verbatim — PASS.
- **Forward/reverse consistency carried through:** E01 forward and reverse
  edge maps identical (676/984/kind counts == summary); inter-dossier
  symmetry: all 674 callable→callable + 2 init-caller→callable edges mirror
  exactly between `callers`/`callees` sections — PASS.
- **Representative dossiers source-checked against the producer artifacts:**
  - method `internal/controller/credentials:SecretCodec:Decode` — callers
    (incoming_count, sites), callees (outgoing_count), production refs,
    test refs and unresolved calls all byte-equal to the E01/C01/E03
    records; declaration `codec.go:104:22` observed in all three E01
    per-site artifacts — EXACT PASS.
  - cross-package `internal/contracts/bundle:Bundle:Manifest` ← caller
    `internal/node/deploy::InspectBundle` (`inspect_bundle.go:93`), edge
    kind `method`, 1 site mirrored exactly in both dossiers — PASS.
  - zero-caller/zero-test `cmd/xnode::main` and E01-unobserved
    `internal/contracts/bundle::NewBundle` (decl `bundle.go:143:6` from the
    agreeing C01/E03 records, 8 test refs) remain present — PASS.
- **Provenance gate + mismatch-rejection proofs (all exit nonzero, 0 output
  files):** mailbox commit `2a7fbed` (predates artifacts) → `!= frozen pin`;
  dirty tree at mailbox commit; `/tmp/f13-notgit` (not a work tree);
  truncated-C01 input (hash mismatch caught first); tampered-C01 input
  (hash mismatch); repo missing the declared source bases
  (`1472317… not present in the repo object store`). The base-hash-
  disagreement branch itself is unreachable by construction for pinned
  inputs (a lying artifact cannot pass the pinned-hash gate) and is
  enforced on every run for all three bases.
- **Determinism:** three fresh runs (two from the clean clone + the
  worktree-generating run) byte-identical (`cmp` PASS); post-commit rerun
  on the final tree also byte-identical (see below).

## Determinism / byte-identical proof

| run | output sha-256 (`callables.json` / `summary.json`) |
|---|---|
| proof run A (clean clone) | `0535cf91…c73e4` / `e78c6087…5b9d06` |
| proof run B (clean clone) | identical (`cmp` PASS) |
| artifact-generating run | identical (`cmp` vs run A PASS) |
| post-edit rerun (cosmetic `cid()` rename) | identical (`cmp` PASS) |
| committed artifact | `0535cf91…c73e4` / `e78c6087…5b9d06` |

## Stop condition honored

All three artifacts' scoped production-Go inputs are provably identical
(recomputed at every declared base from the frozen object store); the
func/method key sets of C01 and E03 are identical with zero duplicate
func/method keys, so the join is by exact canonical identity everywhere —
no blocker, no name-only matching, nothing fudged. Had any of those
failed, `join.py` would exit 1 and write nothing (proven above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-F13/join.py
zcode_docs/tools/ZSB-F13/run.sh
zcode_docs/tools/ZSB-F13/README.md
zcode_docs/artifacts/ZSB-F13/callables.json
zcode_docs/artifacts/ZSB-F13/summary.json
zcode_docs/receipts/ZSB-F13.md
```

`git diff --name-only 3ec596f…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, `go.mod`, `go.sum`), `.github/**`, or another
task directory touched. All clones/scratch external to the repo (`/tmp`,
removed after proof).

## Verification commands (re-runnable)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-F13/callables.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-F13/summary.json   > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-F13/*.json
git diff --check
git diff --name-only 3ec596f13d83687e4157691b767dabb9d5fd3dee..HEAD
zcode_docs/tools/ZSB-F13/run.sh /tmp/f13-clone 3ec596f13d83687e4157691b767dabb9d5fd3dee /tmp/f13-verify  # byte-identical
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, or another task directory. No architecture, ownership,
schema, migration, contract, readiness, security, compliance, coverage or
priority conclusion — the bundle states navigation facts only. No labels
changed, no PR opened/merged, nothing pushed.

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
