# ZSB-G02 receipt — Go constant navigation

- **Issue:** wcyws/xui #505 (ZSB-G02) — Go constant navigation
- **Task ID:** `ZSB-G02`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no GitHub writes)
- **Branch:** `wt/zcode/ZSB-G02-go-constant-navigation`
- **Worktree:** `/work/zcode-wt/G02`
- **Mailbox base (worktree starting HEAD):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Frozen read-only source base (source checks):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** none

## Value

One deterministic **constant navigation bundle** attaching every accepted
ZSB-F05 constant declaration and resolved use (and every unresolved-dynamic
reference) to the exact ZSB-F13 callable / ZSB-F14 type navigation identities:

| navigation edge | producer of the identity |
|---|---|
| constant declaration identity (`package_path+name+file+line+column`) | ZSB-F13 `non_callable_declarations` |
| enclosing/use-site callable identity (`package_path+receiver+name+kind` + exact declaration position) | ZSB-F13 `callables` |
| typed-constant type identity (canonical `package_path.Name`) | ZSB-F14 `types` |

Constant kind, value text (`value_kind`/`value_exact`/`expr_kind`/`expr_text`),
iota/block facts, declaration/use provenance and all 166 unresolved-dynamic
entries are preserved verbatim from ZSB-F05. Pure join: **no Go compilation,
no source re-analysis for facts, no name-only matching, no correctness or
completion conclusion.** The frozen source base is read only for (a) the
recomputed scoped-input compatibility hash and (b) exact type-qualifier
resolution evidence and the position checks below.

## Frozen inputs (verified at mailbox base BEFORE any output)

| input | sha-256 (pinned, verified as blob of `ca797b8…`) |
|---|---|
| `zcode_docs/artifacts/ZSB-F05/constants.json` | `3365bea69a51b38561cbb1717c1f2fbff5bce043fa4f511746d4b9b3c1fb6071` |
| `zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json` | `6105022d96e03c086c39bc4e64e03f1b67d2a0405fb8dc7de4f9f4509f4db66f` |
| `zcode_docs/artifacts/ZSB-F13/callables.json` | `0535cf9162864f3dec588219d395624fc8e7ae2ac051c073c18f38353d5c73e4` |
| `zcode_docs/artifacts/ZSB-F14/types.json` | `7b9f246660f0b3a89a298b85f683c013b38d715d477a14e6435bb16c156beed2` |

`gh issue view 505` pins exactly these four hashes; all four were re-verified
with `sha256sum` against the mailbox blobs before any output byte existed.

## Source-base / scoped-input compatibility (Issue stop condition) — COMPATIBLE

The four inputs declare distinct producer source bases
(ZSB-F05 `14723177…`; ZSB-F13/F14 upstream producers `772d0bb…` and
`7eb2280…`). The join is permitted because compatibility is **recomputed,
not trusted**: `join.py` independently recomputes the scoped production-Go
hash (the producers' own recipe: sha256 over `relpath\n<file-sha256>\n` for
the 83 non-test/non-vendor/non-sidecar/non-generated `.go` files) from the
frozen git object store **at every declared base and at the batch source
base**:

| base | declaring tasks | recomputed hash (83 files) | result |
|---|---|---|---|
| `1472317…` | ZSB-F05, ZSB-F13, ZSB-F14 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH |
| `772d0bb…` | ZSB-E01, ZSB-E02, ZSB-E03, ZSB-E04, ZSB-E05 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH |
| `7eb2280…` | ZSB-C01, ZSB-C02 | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH |
| `64499df…` (batch base) | — | `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8` | MATCH |

Shared scope (gate-enforced): `module_path github.com/wcyws/xui`,
`go_directive 1.25.0`, 83 production Go files, 26 packages. This identical
scoped content is what licenses reading qualifier-resolution evidence at the
batch source base. Also independently confirmed with plain shell
(`git ls-tree`/`git show` + `sha256sum`, no producer code). Any hash or meta
disagreement is a hard stop with no output (mismatch proofs below).

## Tool

`zcode_docs/tools/ZSB-G02/` — `README.md`; `run.sh <repo> <mailbox-commit>
<out-dir>` (gate: work tree; mailbox commit == frozen pin `ca797b8…`; clean
tree when `HEAD` == mailbox; four inputs extracted **from the pinned blobs**
into a task-private `mktemp -d` scratch with an EXIT-trap cleanup and
hash-checked); `join.py` (python3 stdlib only; all compatibility,
reconciliation and source-position gates); `gate-test.sh` (negative proofs).
No product dependencies; nothing outside the allowlist touched.

## Provenance gate + commands and results

```
# inputs verified at the mailbox base (before any output)
sha256sum zcode_docs/artifacts/ZSB-F05/constants.json \
          zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json \
          zcode_docs/artifacts/ZSB-F13/callables.json \
          zcode_docs/artifacts/ZSB-F14/types.json
# -> all four equal the Issue pins (table above)

# documented repro from a plain clone (no worktree, no local refs):
git clone --no-local /work/zcode-wt/G02 $S/repo
git -C $S/repo checkout --detach ca797b86661a501ec52a2206d69280186d3ec42c
cp -r zcode_docs/tools/ZSB-G02 $S/tool
bash $S/tool/run.sh $S/repo ca797b8… $S/out
# -> zsb-g02: constants.json: 227 constants, 433 use sites;
#    unmatched.json: 213 explicit records; summary.json: 9 source checks passed

# first run in the task worktree refused correctly (tree dirty at the
# mailbox base because this task's files were present):
bash zcode_docs/tools/ZSB-G02/run.sh /work/zcode-wt/G02 ca797b8… $OUT
# -> zsb-g02: GATE FAIL: working tree dirty at mailbox commit   (exit 1, no output)

# negative gate proofs (fresh throwaway clone, task-private mktemp scratch):
bash zcode_docs/tools/ZSB-G02/gate-test.sh
# == case 1: extracted input tampered after extraction ==  PASS (exit 1, no artifact)
# == case 2: extracted input missing ==                   PASS (exit 1, no artifact)
# == case 3: wrong mailbox commit (tampered input committed) == PASS (exit 1, no artifact)
# == case 4 (positive control): working-tree junk, pinned mailbox == PASS (byte-identical)
# ALL GATE CASES PASS
```

## Determinism (two fresh isolated runs + committed artifacts)

Three independent `git clone --no-local` runs (two throwaway proofs + the
final artifact-writing run) produced byte-identical files, verified with
`cmp` and `sha256sum`:

| artifact | sha-256 |
|---|---|
| `zcode_docs/artifacts/ZSB-G02/constants.json` | `f582e07483e34c5a44f15de1fe6c646c2a77303cde7736b2443354f9b3212b5e` |
| `zcode_docs/artifacts/ZSB-G02/unmatched.json` | `c4c18e0731b06f6ea2bdd3a0f195696573367fe0cbd73874bc3f0aa4e57dcff7` |
| `zcode_docs/artifacts/ZSB-G02/summary.json` | `183180ccb9109a9c11e7d320bdd8be7a97edc80931ceaf17078442eeb29aeffb` |

Stable JSON: sorted object keys, explicit sort rule per array, indent 2,
trailing newline; no timestamps, host paths or environment data. Inputs are
always read from the **pinned mailbox blobs**, so re-running after this
commit lands (HEAD beyond the mailbox base) reproduces the same bytes —
proven by gate-test case 4.

## Minimum proof — every F05 record reconciled (join or explicit unmatched)

| records | joined | explicitly unmatched (reason) |
|---|---|---|
| 227 constant declarations | 219 → ZSB-F13 const records by exact `package_path+name+file+line+column` (sets identical both directions; 0 position mismatches) | 8 function-local constants (`function_local_constant_outside_f13_package_level_universe`) — each instead joined to its enclosing ZSB-F13 callable (8/8) |
| 433 resolved use sites | 410 → ZSB-F13 callables (canonical identity + exact declaration position; 0 mismatches) | 23 outside every top-level function (`site_outside_top_level_function`; 10 of them in packages where ZSB-F13 happens to carry a synthetic `<package-init>` caller — recorded as evidence only, never joined) |
| 110 typed-constant type identities | 102 → ZSB-F14 canonical types (10 distinct keys; 42 by declaring-package own name, 60 by imported-package declared name; unique-hit rule, 0 ambiguous) | 6 predeclared basic types (`byte`/`int64`/`uint8`), 2 stdlib external types (`os.FileMode`, `time.Duration`) |
| 117 untyped constants | n/a (no named type identity; gate-enforced `untyped *` basic kind) | 0 |
| 166 unresolved-dynamic items (preserved verbatim) | 158 site callables joined to ZSB-F13 | 8 sites outside every top-level function (`var_init`/`const_init`); all 166 referenced-constant identities explicitly outside XUI scope (91 `external_package_constant_outside_xui_scope`, 75 `predeclared_universe_constant_outside_xui_scope`) |

Extra bidirectional gate: for all 219 joined constants the ZSB-F05 use-site
set equals the ZSB-F13 `production_references` site set of that declaration
**exactly** (411 sites, zero differences in either direction).
`unmatched.json` carries every one of the 213 explicit records above with a
machine-readable reason; `summary.json#reconciliation.every_record_disposition`
proves `records_without_disposition: 0`.

## Source checks at the frozen base `64499df…` (gate-enforced, 9/9 PASS)

| check | site | observed line (frozen blob) |
|---|---|---|
| package-level untyped string const | `internal/contracts/bundle/bundle.go:15:7` | `const SchemaVersionV1 = "bundle.xui/v1"` |
| typed const (`bundle.Slot`) | `internal/contracts/bundle/bundle.go:27:2` | `SlotA Slot = "A"` |
| untyped int const | `internal/controller/credentials/codec.go:16:2` | `codecHeaderSize      = 1` |
| function-local const | `internal/node/install/agent_install.go:43:8` | `const op = "InstallAgent"` |
| resolved use site | `internal/node/deploy/bundle_target.go:110:38` | `if manifest.SchemaVersion != bundle.SchemaVersionV1 {` |
| joined F13 callable declaration | `internal/node/deploy/bundle_target.go:99:33` | `func (v *BundleTargetValidator) ValidateBundleTarget(manifest bundle.Manifest) error {` |
| joined F14 type declaration | `internal/contracts/bundle/bundle.go:23:6` | `type Slot string` |
| unresolved external const site | `cmd/xnode/bootstrap.go:18:39` | `fs := flag.NewFlagSet("detect", flag.ContinueOnError)` |
| unresolved universe const site | `cmd/xnode/bootstrap.go:63:31` | `dryRun := fs.Bool("dry-run", false, …)` |

Positions also independently confirmed with plain `git show
64499df…:file | sed -n 'Np'` (no producer code). Any failed check is a hard
stop with no artifact.

## Pre-commit checks

- `git diff --name-only ca797b8` → only `zcode_docs/tools/ZSB-G02/**`,
  `zcode_docs/artifacts/ZSB-G02/**`, `zcode_docs/receipts/ZSB-G02.md`
  (task allowlist; no `main`, `docs/**`, `cmd/**`, `internal/**`,
  `migrations/**`, `web/**`, `go.mod`/`go.sum`, `.github/**`, other task dirs).
- `git diff --check` → clean (no whitespace errors).
- Artifacts parse: `python3 -m json.tool` over all three outputs → OK.
- No secrets, no network, no product dependencies, no pushes.

## Blocker / remains

None. All four frozen inputs parsed and hash-matched; every ZSB-F05 record is
joined or explicitly unmatched; determinism and negative gates proven. (The 8
function-local constants, 23 non-function use sites, 8 typed-constant
predeclared/external types and 166 external/universe referenced constants are
**scope facts** recorded explicitly, not gaps.)
