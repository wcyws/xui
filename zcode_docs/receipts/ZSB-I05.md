# ZSB-I05 receipt — Current accepted mailbox lineage refresh

- **Issue:** wcyws/xui #555 (ZSB-I05) — Current accepted mailbox lineage refresh
- **Task ID:** `ZSB-I05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-I05-lineage-refresh`
- **Worktree:** `/work/xui-zsb-i05` (verified `HEAD` = mailbox base `4c1132bb` at start)
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `4c1132bbde7e53c1d1a878986e899f23442e7c33`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-H12 lineage bundle (both files present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline, disposable navigation refresh over already accepted immutable
facts: the exact accepted mailbox tree at the frozen post-H/G08 head
`4c1132bb` is rescanned, the prior ZSB-H12 lineage is retained verbatim as
baseline, and a mechanical added/changed/unchanged path + producer/consumer
refresh is emitted for all accepted post-H12 H01–H12/G08 merges. "Changed"
is a byte/hash comparison against the H12 baseline facts, never a judgment.
No product build, test, PM, provider, consumer, Wave, contract or merge
waits on it; no ownership, architecture, correctness or currentness
conclusion is drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-H12 | `zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json` | `4a3d1630679e433a6dde12867896fd5f58c81ab9554f6003f12ff673942dcde6` |
| ZSB-H12 | `zcode_docs/artifacts/ZSB-H12/reverse_consumers.json` | `930dfe4c5e599629e6db98e78c74a55ff0cf41d967e7df1b8ab7f69a1a4e1a83` |

Cross-base fact (inherited verbatim from the accepted H12 baseline and
re-verified before any cross-base join of retained edges):
`147231777d3e84e2519df8f27f4166bd506cc8be` IS an ancestor of `64499df`
(`git merge-base --is-ancestor` exit 0) and their diff touches exactly 3
files (`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md`) — 0 production `.go` files (outside
`zcode_docs/`), 0 `web/**` files.

## Fixed rules (mechanical; no name-only joins)

- Scan = every git-tracked path under `zcode_docs/artifacts/**` and
  `zcode_docs/receipts/**` at the mailbox commit (`git ls-tree -r`, content
  from the object store): 451 paths (344 artifact + 107 receipt files).
- Baseline = the 396 ZSB-H12 lineage records; re-verified at H12's own
  declared mailbox base `bb32a11` (every record path exists there with the
  recorded blob sha1 + sha256, and the record set equals the `ls-tree` scan
  of that commit); the two H12 inputs agree mechanically (equal meta/counts;
  record/edge/unresolved reconciliation; the baseline's own forward/reverse
  inversion re-proves).
- Delta per path (union): `added`/`removed`/`unchanged`/`changed` by set
  membership + sha256 equality vs the H12 baseline. The sets are
  independently re-derived via `git diff --name-status bb32a11 4c1132bb`
  and must agree exactly. `batch_hg_addition` = added path whose producer
  task ID (parsed from the path) matches `ZSB-Hnn`/`ZSB-Gnn`.
- Lineage edges: `zsb-h12-baseline-row` = H12 record's declared inputs
  verbatim (only for identical blobs; original H12 edge source preserved as
  `h12_lineage_source` and H12's own `g06_lineage_source` chain carried
  through; input presence refreshed at `4c1132bb`);
  `zsb-i05-mailbox-parse` = the same fixed ZSB-F01 allow-list rules
  re-applied to artifacts not in the baseline. Unresolved/ambiguous
  declarations preserved verbatim; receipts have no parse rule (`none`);
  a base is never guessed.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-I05/{refresh.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-I05/`):
  - `accepted_lineage_refresh.json`
    sha256 `4868ecd239f15a3679a73481e847ad86b3458ade496c6b29ed3c2dd56a8806c7`
  - `reverse_consumers.json`
    sha256 `fdbce273bd4dadb8f0ee3c7e512f1cd9dae622ad0e339b7d8b25cec9e82cdc2f`
  - `summary.json`
    sha256 `005861d3b94d7b312843e719b514437640a313577106508470db7b4d18cfc5bc`

## Result facts (mechanically derived from the frozen inputs)

- delta vs the ZSB-H12 baseline: **55 added, 0 changed, 0 removed, 396
  unchanged** (451 scanned = 396 baseline + 55 additions); all 55 additions
  are post-H12 H/G merges (`batch_hg_additions` = 55: G08 and H01–H12
  artifact + receipt paths; per-producer table in `counts.added_by_producer`);
  0 producers outside the path rule except the pre-existing
  `zcode_docs/receipts/README.md` → `unknown` (same as H12).
- forward resolved edges **569**, all retained verbatim from H12 baseline
  rows (unchanged blobs; `resolved_input_edges_by_lineage_source`:
  `zsb-h12-baseline-row` 569, `zsb-i05-mailbox-parse` 0 — none of the 55
  added paths declares an allow-listed input container; the 42 added
  artifacts each pin base `64499df` → `base_only`, the 13 added receipts
  have no parse rule → `none`); unresolved declarations preserved verbatim:
  **594** (identical set to H12's); reverse edges **569** across **336**
  input repo paths — `forward_equals_reverse: true` (asserted in-build).
- lineage statuses over the 451 records: parsed 12, base_only 149,
  declared_unresolved 2, ambiguous 0, none 288 (retained H12 statuses for
  the 396 unchanged paths: 12/107/2/0/275; new: 42 base_only, 13 none).
- gate checks: all 11 `pass` (see `summary.json` `checks`).

## Source-check (every resolved edge re-verified at its frozen base)

`zcode_docs/tools/ZSB-I05/source-check.sh` re-resolves **569/569** resolved
edges from the committed artifact against the git object store: declared
base exists, resolved repo path exists there, blob hash equals the declared
`sha256`/`blob_sha1`, and the recorded mailbox-commit presence recomputes —
**0 failures**. The cross-base fact is re-proven there too.

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| unknown mailbox commit | `--mailbox-commit 0000…0000` | exit 1, `mailbox commit … missing from object store`, no output |
| tampered frozen input (committed) | throwaway `git clone --shared --no-checkout` detached at `4c1132bb`, one byte appended to `ZSB-H12/accepted_lineage_refresh.json`, committed | exit 1, `frozen input hash mismatch … 73065757… != declared 4a3d1630…`, no output |
| missing frozen input | `git rm zcode_docs/artifacts/ZSB-H12/reverse_consumers.json`, committed | exit 1, `frozen input missing at mailbox commit`, no output |
| dirty worktree (non-self path) | uncommitted append to `ZSB-A01/summary.json` | exit 1, `working tree dirty outside self outputs`, no output |
| accepted-input drift mailbox→HEAD | `ZSB-A01/summary.json` modified and committed on top of `4c1132bb` | exit 1, `accepted inputs modified between mailbox commit … and HEAD`, no output |
| determinism | two fresh isolated runs | byte-identical (`cmp` PASS) |

All clones/scratch dirs are task-private `mktemp -d` with EXIT-trap
cleanup; the real worktree is never modified.

## Determinism / byte-identical proof

| run | `accepted_lineage_refresh.json` / `reverse_consumers.json` / `summary.json` sha256 |
|---|---|
| fresh isolated run A (`mktemp -d` target `/tmp/i05-runA`) | `4868ecd2…806c7` / `fdbce273…cdc2f` / `005861d3…fc5bc` |
| fresh isolated run B (`/tmp/i05-runB`, after run A) | identical (`cmp` PASS) |
| committed artifacts (written by `run.sh` into the worktree) | `4868ecd2…806c7` / `fdbce273…cdc2f` / `005861d3…fc5bc` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed and hash-identical to the pins on
disk and as `4c1132bb` blobs; the H12 baseline rescanned exactly at its
declared base `bb32a11`; the cross-base fact held; the delta derived by the
baseline-record route and the independent `git diff --name-status` route
agree exactly; forward/reverse edges balance (569 = 569); every re-parsed
declaration base resolved (`64499df`, 0 missing, 0 hash-mismatched,
0 ambiguous) — so no blocker was hit and every artifact was written. Had
any gate failed, `refresh.py` exits 1 and writes nothing (proven by the
five negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-I05/README.md
zcode_docs/tools/ZSB-I05/refresh.py
zcode_docs/tools/ZSB-I05/run.sh
zcode_docs/tools/ZSB-I05/gate-test.sh
zcode_docs/tools/ZSB-I05/source-check.sh
zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json
zcode_docs/artifacts/ZSB-I05/reverse_consumers.json
zcode_docs/artifacts/ZSB-I05/summary.json
zcode_docs/receipts/ZSB-I05.md
```

`git diff --name-only 4c1132bb…HEAD` ⊆ allowlist; `git diff --check`
clean. No prior artifact (including the H12 inputs) was rewritten; no
`main`, `docs/**`, product code (`cmd/**`, `internal/**`, `migrations/**`,
`web/**`, repo-root `go.mod`/`go.sum`), `.github/**`, another task
directory, or Codex HOME touched. No product dependencies added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-I05/*.json >/dev/null   # all parse
sha256sum zcode_docs/artifacts/ZSB-I05/*.json
git diff --check
git diff --name-only 4c1132bbde7e53c1d1a878986e899f23442e7c33..HEAD
zcode_docs/tools/ZSB-I05/run.sh            # regenerates committed artifacts (same sha256s)
zcode_docs/tools/ZSB-I05/gate-test.sh      # 5 negative provenance cases + determinism, all PASS
zcode_docs/tools/ZSB-I05/source-check.sh   # 569/569 edges re-verified, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the refresh states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
