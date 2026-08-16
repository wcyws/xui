# ZSB-J05 receipt — Repository path history and accepted-lineage neighborhood

- **Issue:** wcyws/xui #569 (ZSB-J05) — Repository path history and
  accepted-lineage neighborhood
- **Task ID:** `ZSB-J05`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched,
  no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-J05-path-lineage`
- **Worktree:** `/work/zsb-j05` (verified `HEAD` = frozen mailbox/input
  base `f1bb635d31e3da06173821511014686e59c4bbea` at start and at commit)
- **Read-only source base (frozen contract):**
  `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** the five accepted frozen inputs below (nothing else
  consumed)

## Value

One offline, disposable navigation join over already accepted immutable
facts: exact repo-relative path evidence (ZSB-I04 dossiers), accepted
last-touch/PR history (ZSB-G09 file/commit snapshot) and accepted mailbox
artifact lineage (ZSB-I05) are joined into a path-centric neighborhood
plus its commit→path and input→consumer inversions. Path joins are
byte-for-byte repo-relative equality only; every absence is explicit.
Provenance navigation only — no ownership, blame, quality, freshness or
completion claim anywhere in tool or outputs.

## Frozen inputs (gate-verified as worktree files AND as input-base git blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-I04 | `zcode_docs/artifacts/ZSB-I04/repo_path_dossiers.json` | `3b53374767ee8772069e43e865cb1317ff38e35d254ba43b78f8d5f08f671a30` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/files.json` | `117f172bc75ce4d47676bb301d856f580e30a2ab348241697f84a02a6495794c` |
| ZSB-G09 | `zcode_docs/artifacts/ZSB-G09/commits.json` | `612a07fc5262248d19e4bfaef925e78d5ee5620b80edfe2b07a8ce5d2b98652c` |
| ZSB-I05 | `zcode_docs/artifacts/ZSB-I05/accepted_lineage_refresh.json` | `4868ecd239f15a3679a73481e847ad86b3458ade496c6b29ed3c2dd56a8806c7` |
| ZSB-I05 | `zcode_docs/artifacts/ZSB-I05/reverse_consumers.json` | `fdbce273bd4dadb8f0ee3c7e512f1cd9dae622ad0e339b7d8b25cec9e82cdc2f` |

Producer bases preserved verbatim and re-verified: I04 (source
`64499dfa`, mailbox `4c1132bb`); G09 (source `64499dfa`, mailbox
`ca797b86`, B07-declared snapshot anchor `f6f51dc6`); I05 (source
`64499dfa`, mailbox `4c1132bb`, H12 baseline `bb32a11`).

### Earlier producer base — recomputed, not trusted

Issue #569 spells the earlier producer base as
`772d0bb93401e62d52b9aa272c89b810f413de6` — **39 hex characters (one
character dropped); it does not resolve as a git object**. The 40-hex
identity is fixed unambiguously by the frozen I05 input bytes, which
carry it verbatim as `source_base` on 215 declared-input consumer edges:
`772d0bb93401e62d52b9eaa272c89b810f413de6` ("Merge pull request #432
from wcyws/supervisor/zcode-batch-d-handoff", tree
`1a6f356da01a10c33273f8bda920e18193897bc7`). Recomputed on every build
run:

- `git merge-base --is-ancestor 772d0bb9…eaa2… 64499dfa…` → exit 0
  (ancestor of the source base; chain 64499dfa → 147231777 → 772d0bb9);
- `git diff --name-only 772d0bb9… 64499dfa…` → exactly 3 paths
  (`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
  `docs/user/USER_DIALOGUE.md`) — docs-only, 0 product files;
- byte-scope compatibility: 0 of the 215 I05 edges declared at that base
  resolve into any of those 3 diff paths, and the J05 join never reads
  an object at that base (edges are copied verbatim from I05);
- representative blob checks at that base pass like at every other
  declared edge base (2 edges sampled per base, hash-verified).

## Fixed rules (mechanical; no name-only joins)

- Path equality: byte-for-byte repo-relative string equality only; no
  basename, case-folding, prefix, similarity or nearest-node join.
- Union of path sets rebuilt independently: I04 236 ∪ G09 348 ∪
  I05-input 336 = **585 union paths** (I04∩G09 234, I04∩I05 10,
  G09∩I05 101, all-three 10). G09 product-tree paths and I05 mailbox
  artifact/receipt paths remain explicit disjoint namespaces
  (`present=false`), never conflated.
- Commit→path inversion: all 220 G09 B08 commit records (identity copied
  only from G09 exact records) + 161 last-touch-only commits (identity
  copied only from the G09 b07 rows; PR explicitly
  `unknown_no_b08_commit_record`); every one of the 348 G09 file records
  assigned exactly once.
- Input→consumer inversion: 336 input entries / 569 edges rebuilt
  independently from the I05 forward records and gated **byte-equal** to
  the declared I05 `reverse_consumers.json` inputs; 451 I05 lineage
  records and 594 unresolved declared inputs each accounted exactly once.
- Cross-producer negative gates (all fire on tampering, see gate-test):
  duplicate/colliding exact paths; I04-vs-G09 last-touch tuple
  disagreement (75 checked / 75 agree, incl. per-declaration consistency
  over 836 H10 declarations); blob-identity disagreement (4/4); PR-join
  disagreement (4/4); b07-vs-b08 commit subject disagreement on
  exact-sha matches (39/39); forward/reverse imbalance; unaccounted
  records; declared-base mismatch.
- Representative git-object checks at each producer's declared base: all
  236 I04 paths exist at `64499dfa`; I04's three producer artifacts
  hash-verify at `4c1132bb`; G09's b01 tree facts fully reconstructed
  (348/348) via `ls-tree -r -l` at the B07 anchor `f6f51dc6`; 12
  last-touch rows reproduced via `git log -1` at the anchor; 8 B08
  commit identities verified; G09's five declared inputs hash-verify at
  `ca797b86`; I05's two declared H12 inputs hash-verify at `4c1132bb`;
  10 lineage-record blob identities verified; 10 declared-input edges
  blob-verified across all 5 declared source bases.
- Determinism: sorted JSON keys, explicit stable sorts, indent 2 +
  trailing newline; no timestamps, host paths or environment reads.

## Outputs

- Tool: `zcode_docs/tools/ZSB-J05/{build.py, run.sh, gate-test.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts (`zcode_docs/artifacts/ZSB-J05/`), all byte-identical across
  two isolated rebuilds and the committed build:
  - `path_history_lineage.json` (585 union-path neighborhoods)
    sha256 `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a`
  - `commit_reverse_paths.json` (220 + 161 commit entries, 348 assignments)
    sha256 `9fdaa333f93906ed52869766a18714897df003734eb9212d5a7d3bd06686420b`
  - `artifact_consumers.json` (336 inputs / 569 edges / 451 consumers / 594 unresolved)
    sha256 `ae5baa18b86d761fd9b893bbcac4ad523499dc3309963342a2b9e3df7105ee5c`
  - `unmatched.json` (all explicit absences)
    sha256 `09cce0ae82ab768233acf331b65e5494ff88a492adb94474eb584460fead5257`
  - `summary.json` (counts + 28-check ledger, all pass)
    sha256 `68c249d2cc62df4fa6d71576c6fdacfa1cf44cdc01b7d1eb5f7a90428a78fab8`

## Result facts (mechanically derived from the frozen inputs)

- Union 585 = I04-only 2 + G09-only 23 + I05-only 235 + I04|G09 224 +
  G09|I05 91 + all-three 10.
- I04 accounting: 236 path dossiers once each; per-producer presence
  G08 183 / H10 75 / H11 4 equals I04's own path accounting; record
  ledger total 1736 carried.
- G09 accounting: 348 file records once in the union view and once in
  the commit view; 220 B08 records once; 163 distinct last-touch commits
  (2 in B08, 161 without a B08 record; 39 exact-sha subject matches, 0
  disagreements).
- I05 accounting: 451 lineage records once (statuses: none 288,
  base_only 149, parsed 12, declared_unresolved 2, ambiguous 0);
  569 consumer edges once (forward = reverse); 594 unresolved
  declarations once (resolution `no_recognized_source_base`, 2 distinct
  consumers).
- The 2 I04 paths without a G09 file record
  (`internal/controller/store/nodes/delete.go`,
  `internal/xraymodel/transport/validation.go`) exist at the I04-declared
  source base `64499dfa` and carry an explicit `null` I04 file-level
  last-touch; they are outside the G09 snapshot scope because the G09
  B01 manifest is anchored at `f6f51dc6` (6 tracked paths were added
  between that anchor and `64499dfa`) — recorded as explicit absence, no
  currentness inference.

## Gates run (all pass; every check runs before any output byte is written)

`./gate-test.sh` additionally proves rejection (exit 1, no output) on:
hash-mismatch, duplicate exact path, commit subject disagreement,
inversion imbalance, unaccounted commit record, declared-base mismatch —
plus a clean control build. Two isolated `mktemp` rebuilds
(`/tmp/j05-iso1.*`, `/tmp/j05-iso2.*`) and the committed build are
byte-identical (`cmp` + equal sha256 on all five outputs). `git status`
shows only the allowlist paths; `git diff --check` clean.

## Blockers / remains

None. (Issue-body note only: the earlier-producer-base sha is spelled
with one hex character dropped in #569's text; the 40-hex identity was
recovered from the frozen input bytes and every base fact recomputed —
see above. No stop condition was hit.)
