# ZSB-H01 receipt — Go callable signature navigation (exact canonical-identity join)

- **Issue:** wcyws/xui #525 (ZSB-H01) — Go callable signature navigation
- **Task ID:** `ZSB-H01`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H01-callable-signatures`
- **Worktree:** `/work/zcode-wt/ZSB-H01`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F06 and ZSB-G01 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline callable-signature lookup keyed by the ZSB-G01 canonical key
`package_path|receiver|name|kind|file:line:column`: every ZSB-F06 callable
(identity + declaration position + structured signature) joined to the
ZSB-G01 callable declaration subset (classifications + navigation + upstream
record keys) on exact canonical identity only, with every unmatched record
and every out-of-scope declaration listed explicitly. Pure mechanical join
of frozen producer facts (python3 stdlib only, no Go compilation) — no API
quality, compatibility, ownership, correctness or architecture conclusion
is drawn.

## Frozen inputs (both gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F06 | `zcode_docs/artifacts/ZSB-F06/callables.json` | `d9654ca40e3ab62e4edc3c75bd5e590b071b54668b21016c56520a2a236c8987` |
| ZSB-G01 | `zcode_docs/artifacts/ZSB-G01/declarations.json` | `68c0cd8a3fc687d8ef00312d64a1578593f88b55397092b678e0954721139ff2` |

Cross-base fact re-verified before the join: `147231777d3e84e2519df8f27f4166bd506cc8be`
is an ancestor of `64499df` (`git merge-base --is-ancestor` OK) and
`git diff --name-only 1472317 64499df` touches only `docs/core/STATUS.md`,
`docs/user/SUPERVISOR_REMINDER.md`, `docs/user/USER_DIALOGUE.md` — no
production Go files, no frozen Web inputs — so every recorded position
resolves identically at `64499df` (proven for 100% of referenced positions
below). Producer-declared provenance is recorded verbatim in every output's
`meta.inputs` (ZSB-F06 source base `1472317…`, mailbox `3ec596f…`; ZSB-G01
source base `64499df…`, mailbox `ca797b8…`).

## Fixed rules (mechanical; no name-only joins)

- Canonical key = ZSB-G01 key style
  `package_path|receiver|name|kind|file:line:column`, rebuilt independently
  from the ZSB-F06 flattened identity fields; the ZSB-F06 record key
  (`pkg.Symbol` / `pkg.(T).Method` / `pkg.(*T).Method`) is gate-rebuilt and
  preserved as `record_keys.zsb_f06`.
- Join rule: a ZSB-F06 callable joins a ZSB-G01 declaration ONLY on exact
  canonical identity — `package_path` + `receiver` + `name` + `kind` AND
  exact `file`/`line`/`column` agreement. Position disagreement at equal
  package+receiver+name+kind = hard stop (exit 1, no output). Duplicate
  canonical key = hard stop.
- Non-joined records are keyed standalone from their single source AND
  listed verbatim under `unmatched` with evidence; never a name fallback,
  never a drop. A ZSB-G01-only callable entry carries `signature=null`
  (signature facts are never invented).
- ZSB-G01 non-callable declarations (414) are outside the callable universe
  by construction (ZSB-F06 indexes production func/method declarations
  only): never keyed, never called unmatched, preserved verbatim under
  `out_of_scope_by_construction` in unmatched.json.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H01/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-H01/callable_signatures.json`
    sha256 `6f15e3b79e633611ad2fababfc0d107a9363c137b30ba6438c94eababd0feb61`
  - `zcode_docs/artifacts/ZSB-H01/unmatched.json`
    sha256 `cfa52ae331f9b20e819b5bd63a905c4863521f521a32f69fbdd68e3392342503`
  - `zcode_docs/artifacts/ZSB-H01/summary.json`
    sha256 `80b2c1e69fe49e1570bff2442a4085e6f7f16c8e4edfdfd053cf6e74b46096cc`

## Result facts (joined from the frozen inputs)

- callable signatures keyed: **422** (func 305, method 117); by source:
  **422** `ZSB-F06+ZSB-G01` (exact-identity joins), 0 single-source.
- reconciliation (recorded in `summary.json`, recomputed by the tool):
  - ZSB-F06: 422/422 callable records keyed exactly once; receiver forms
    none 305 / pointer 73 / value 44; variadic 14; generic 17 (own type
    params 10, generic receivers 7); exported 173; unnamed param fields 0;
    unnamed result fields 458 — all equal to the ZSB-F06 summary's own
    declared counts.
  - ZSB-G01: 836/836 declarations accounted — 422 callable declarations
    (func 305 + method 117) joined 1:1 by canonical identity, **0 position
    disagreements, 0 name-only joins**; 414 non-callable declarations
    (const 219, struct 117, var 32, interface 27, basic 10, signature 7,
    alias 2) preserved verbatim as out-of-scope; G01's own unmatched counts
    (0/1) and classifications (6 init callers, 422 signature nodes, 13
    anonymous structs) preserved verbatim.
  - cross-input: F06 callable count 422 == G01 callable subset 422, and the
    two canonical key SETS are identical (1:1, no residual).
- duplicate canonical keys: **0** (hard-stop checked at build time)
- unmatched (listed explicitly with evidence in both outputs):
  - ZSB-F06 callables without a ZSB-G01 declaration: **0**
  - ZSB-G01 callable declarations without a ZSB-F06 record: **0**

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H01/source-check.sh` fetches each referenced file once
from the `64499df` git blobs and verifies, with **0 failures**:

- **836/836 positions** (422 keyed + 0 unmatched + 414 out-of-scope): the
  declared identifier at the recorded line:column (byte column,
  non-identifier boundaries on both sides), 75 files.
- **422/422 keyed declaration shapes**: func vs method prefix form,
  pointer vs value receiver form in the source receiver clause, generic
  brackets (own type params after the name; generic receiver inside the
  receiver clause) and the variadic flag vs the source parameter-list span.
- signature self-consistency inside the artifact bytes (starts `func `,
  contains the name, `...` iff variadic).

Representative entries (first match in sorted canonical-key order; all
`sources=["ZSB-F06","ZSB-G01"]`, exact-identity joined):

| category | canonical key (abridged) | source at `64499df` |
|---|---|---|
| func | `cmd/xnode \|\|cmdBootstrap\|func` (`bootstrap.go:32:6`) | `func cmdBootstrap(args []string) error { … }` |
| value-receiver method | `…contracts/bundle\|Slot\|String\|method` (`bundle.go:33:15`) | `func (s Slot) String() string {` |
| pointer-receiver method | `…contracts/bundle\|ApplyResult\|AddStage\|method` (`bundle.go:320:23`) | `func (r *ApplyResult) AddStage(s StageResult) *ApplyResult {` |
| generic func | `…contracts/result\|\|AndThen\|func` (`result.go:128:6`) | `func AndThen[T, U any](r Result[T], f func(T) Result[U]) Result[U] {` |
| generic-receiver method | `…contracts/result\|Result\|Err\|method` (`result.go:70:20`) | `func (r Result[T]) Err() error {` |
| variadic | `…contracts/errors\|DomainError\|WithContext\|method` (`errors.go:187:23`) | `func (e *DomainError) WithContext(pairs ...string) *DomainError {` |
| unnamed fields | first keyed entry already exhibits unnamed result fields (`error`); all 458 unnamed result fields carry `name=""` in the structured `results[]` (unnamed param fields: 0) | — |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, one callable name byte-modified in `ZSB-F06/callables.json` | exit 1, `GATE FAIL: working-tree input … hashes to 88ec91ab…, pinned d9654ca4…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/callables.json: got 88ec91ab…, pinned d9654ca4…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified; no fixed/global
scratch paths are created or removed.

## Determinism / byte-identical proof

| run | `callable_signatures.json` / `unmatched.json` / `summary.json` sha256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `6f15e3b7…eb61` / `cfa52ae3…2503` / `80b2c1e6…96cc` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = the clone) | identical (`cmp` PASS — proves the documented commands work from a plain clone, not just this worktree) |
| committed artifacts | `6f15e3b7…eb61` / `cfa52ae3…2503` / `80b2c1e6…96cc` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed, and hash-identical to the pins on
disk and as `bb32a11` blobs; the 422/422 callable join needed zero name-only
matches and produced zero position disagreements; no duplicate canonical
keys arose — so no blocker was hit and every artifact was written. Had any
gate failed, `join.py` exits 1 and writes nothing (proven by the four
negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H01/README.md
zcode_docs/tools/ZSB-H01/gate-test.sh
zcode_docs/tools/ZSB-H01/join.py
zcode_docs/tools/ZSB-H01/run.sh
zcode_docs/tools/ZSB-H01/source-check.sh
zcode_docs/artifacts/ZSB-H01/callable_signatures.json
zcode_docs/artifacts/ZSB-H01/unmatched.json
zcode_docs/artifacts/ZSB-H01/summary.json
zcode_docs/receipts/ZSB-H01.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code, `.github/**`, another task
directory, or Codex HOME touched. No product dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H01/callable_signatures.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H01/unmatched.json         > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H01/summary.json           > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H01/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H01/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H01/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H01/source-check.sh   # 836/836 positions + 422/422 shapes verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority, currentness, or API quality/compatibility
conclusion — the lookup states navigation facts only. No labels changed, no
PR opened/merged, nothing pushed.
