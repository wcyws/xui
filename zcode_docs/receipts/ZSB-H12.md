# ZSB-H12 receipt — Accepted mailbox lineage refresh

- **Issue:** wcyws/xui #536 (ZSB-H12) — Accepted mailbox lineage refresh
- **Task ID:** `ZSB-H12`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H12-mailbox-lineage`
- **Worktree:** `/work/zcode-wt/ZSB-H12` (verified `HEAD` = mailbox base at start)
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-G06 lineage bundle (both files present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline, disposable navigation refresh over already accepted immutable
facts: the exact accepted mailbox tree at the frozen H base `bb32a11` is
rescanned, the prior ZSB-G06 lineage is retained verbatim as baseline, and a
mechanical added/changed/unchanged path + producer/consumer refresh is
emitted for all accepted F/G merges. "Changed" is a byte/hash comparison
against the G06 baseline facts, never a judgment. No product build, test,
PM, provider, consumer, Wave, contract or merge waits on it; no ownership,
architecture, correctness or currentness conclusion is drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-G06 | `zcode_docs/artifacts/ZSB-G06/lineage.json` | `fec3800420d994b9dcedaf67382380fc5c3d9f06bae386041b80e59a22381c30` |
| ZSB-G06 | `zcode_docs/artifacts/ZSB-G06/reverse_consumers.json` | `a81d4b2c0e67d402f004fefe32c5b78778778308d7f3b0b7dd8c02cac1d8dd38` |

Cross-base fact re-verified before any cross-base join:
`147231777d3e84e2519df8f27f4166bd506cc8be` IS an ancestor of `64499df`
(`git merge-base --is-ancestor` exit 0) and their diff touches exactly 3
files (`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md`) — 0 production `.go` files (outside
`zcode_docs/`), 0 `web/**` files — so inputs declared at the F base resolve
byte-identically at the frozen source base.

## Fixed rules (mechanical; no name-only joins)

- Scan = every git-tracked path under `zcode_docs/artifacts/**` and
  `zcode_docs/receipts/**` at the mailbox commit (`git ls-tree -r`, content
  from the object store): 396 paths (302 artifact + 94 receipt files).
- Baseline = the 334 ZSB-G06 lineage records; re-verified at G06's own
  declared mailbox base `ca797b8` (every record path exists there with the
  recorded blob sha1 + sha256, and the record set equals the `ls-tree` scan
  of that commit); the two G06 inputs agree mechanically (equal
  meta/counts; record/edge/unresolved reconciliation; the baseline's own
  forward/reverse inversion re-proves).
- Delta per path (union): `added`/`removed`/`unchanged`/`changed` by set
  membership + sha256 equality vs the G06 baseline. The sets are
  independently re-derived via `git diff --name-status ca797b8 bb32a11`
  and must agree exactly. `batch_fg_addition` = added path whose producer
  task ID (parsed from the path) matches `ZSB-Fnn`/`ZSB-Gnn`.
- Lineage edges: `zsb-g06-baseline-row` = G06 record's declared inputs
  verbatim (only for identical blobs; original G06 edge source preserved as
  `g06_lineage_source`; input presence refreshed at `bb32a11`);
  `zsb-h12-mailbox-parse` = the same fixed ZSB-F01 allow-list rules
  re-applied to artifacts not in the baseline. Unresolved/ambiguous
  declarations preserved verbatim; receipts have no parse rule (`none`);
  a base is never guessed.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H12/{refresh.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-H12/`):
  - `accepted_lineage_refresh.json`
    sha256 `4a3d1630679e433a6dde12867896fd5f58c81ab9554f6003f12ff673942dcde6`
  - `reverse_consumers.json`
    sha256 `930dfe4c5e599629e6db98e78c74a55ff0cf41d967e7df1b8ab7f69a1a4e1a83`
  - `summary.json`
    sha256 `840c8bb37fa6fec861e53378f301db6b3424a19e974292a9475134fd629e7dda`

## Result facts (mechanically derived from the frozen inputs)

- delta vs the ZSB-G06 baseline: **62 added, 0 changed, 0 removed, 334
  unchanged** (396 scanned = 334 baseline + 62 additions); all 62 additions
  are Batch F/G (`batch_fg_additions` = 62: F06/F07/F08/F10/F11/F12 and
  G01–G07/G09/G10 artifact + receipt paths; per-producer table in
  `counts.added_by_producer`); 0 producers outside the path rule except the
  pre-existing `zcode_docs/receipts/README.md` → `unknown` (same as G06).
- forward resolved edges **569** = **480** retained verbatim from G06
  baseline rows (unchanged blobs) + **89** re-parsed by the allow-list
  (ZSB-F10 call_graph 29, ZSB-F11 async_surface 30, ZSB-F12 props_index 30,
  all resolved + hash-verified at the declared F base `1472317`);
  unresolved declarations preserved verbatim: **594** (identical set to
  G06's; the 62 added paths contributed 0 new unresolved);
  reverse edges **569** across **336** input repo paths —
  `forward_equals_reverse: true` (asserted in-build).
- lineage statuses over the 396 records: parsed 12, base_only 107,
  declared_unresolved 2, ambiguous 0, none 275 (retained G06 statuses for
  the 334 unchanged paths: 9/76/2/0/247; new: 3 parsed, 31 base_only,
  28 none).
- gate checks: all 11 `pass` (see `summary.json` `checks`).

## Source-check (every resolved edge re-verified at its frozen base)

`zcode_docs/tools/ZSB-H12/source-check.sh` re-resolves **569/569** resolved
edges from the committed artifact against the git object store: declared
base exists, resolved repo path exists there, blob hash equals the declared
`sha256`/`blob_sha1`, and the recorded mailbox-commit presence recomputes —
**0 failures**. (Includes the 12 ZSB-R05 empty-`.stderr` captures whose
declared sha256 is the empty-input digest `e3b0c442…b7852b855`.) The
cross-base fact is re-proven there too.

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| unknown mailbox commit | `--mailbox-commit 0000…0000` | exit 1, `mailbox commit … missing from object store`, no output |
| tampered frozen input (committed) | throwaway `git clone --shared --no-checkout` detached at `bb32a11`, one byte appended to `ZSB-G06/lineage.json`, committed | exit 1, `frozen input hash mismatch … 35fc77da… != declared fec38004…`, no output |
| missing frozen input | `git rm zcode_docs/artifacts/ZSB-G06/reverse_consumers.json`, committed | exit 1, `frozen input missing at mailbox commit`, no output |
| dirty worktree (non-self path) | uncommitted append to `ZSB-A01/summary.json` | exit 1, `working tree dirty outside self outputs`, no output |
| accepted-input drift mailbox→HEAD | `ZSB-A01/summary.json` modified and committed on top of `bb32a11` | exit 1, `accepted inputs modified between mailbox commit … and HEAD`, no output |
| determinism | two fresh isolated runs | byte-identical (`cmp` PASS) |

All clones/scratch dirs are task-private `mktemp -d` with EXIT-trap
cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | `accepted_lineage_refresh.json` / `reverse_consumers.json` / `summary.json` sha256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `4a3d1630…42dcde6` / `930dfe4c…1a4e1a83` / `840c8bb3…29e7dda` |
| fresh isolated run B (after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout detached at `bb32a11` | identical (`cmp` PASS) |
| committed artifacts | `4a3d1630…42dcde6` / `930dfe4c…1a4e1a83` / `840c8bb3…29e7dda` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed and hash-identical to the pins on
disk and as `bb32a11` blobs; the G06 baseline rescanned exactly at its
declared base; the cross-base fact held; every re-parsed declaration
resolved uniquely at its declared frozen base (0 missing, 0 hash
mismatched, 0 ambiguous) — so no blocker was hit and every artifact was
written. Had any gate failed, `refresh.py` exits 1 and writes nothing
(proven by the five negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H12/README.md
zcode_docs/tools/ZSB-H12/refresh.py
zcode_docs/tools/ZSB-H12/run.sh
zcode_docs/tools/ZSB-H12/gate-test.sh
zcode_docs/tools/ZSB-H12/source-check.sh
zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json
zcode_docs/artifacts/ZSB-H12/reverse_consumers.json
zcode_docs/artifacts/ZSB-H12/summary.json
zcode_docs/receipts/ZSB-H12.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No prior artifact (including the G06 inputs) was rewritten; no
`main`, `docs/**`, product code (`cmd/**`, `internal/**`, `migrations/**`,
`web/**`, repo-root `go.mod`/`go.sum`), `.github/**`, another task
directory, or Codex HOME touched. No product dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H12/*.json >/dev/null   # all parse
sha256sum zcode_docs/artifacts/ZSB-H12/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H12/run.sh            # regenerates committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H12/gate-test.sh      # 5 negative provenance cases + determinism, all PASS
zcode_docs/tools/ZSB-H12/source-check.sh   # 569/569 edges re-verified, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the refresh states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
