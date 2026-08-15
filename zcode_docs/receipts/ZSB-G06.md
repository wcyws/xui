# ZSB-G06 receipt — Accepted artifact lineage delta

- **Issue:** wcyws/xui #507 (ZSB-G06) — Accepted artifact lineage delta
- **Task ID:** `ZSB-G06`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh`)
- **Branch:** `wt/zcode/ZSB-G06-artifact-lineage-delta`
- **Worktree:** `/work/zcode-wt/G06`
- **Mailbox commit (worktree base / PR target tree):** `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Frozen read-only source base:** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted `zcode_docs/artifacts/ZSB-F01/registry.json` +
  `freshness.json` only (read-only; nothing under ZSB-F01 was modified)

## Value

A mechanical lineage view of the exact accepted mailbox tree after Batch F
review: every git-tracked `zcode_docs/artifacts/**` and
`zcode_docs/receipts/**` path at `ca797b8` reconciled against the accepted
ZSB-F01 snapshot, with producer task IDs, declared inputs (forward), a
reverse consumer index, and the accepted delta in which Batch F additions
are mechanically distinguishable. Pure data processing (python3 stdlib
only); no ownership, contract, provider/consumer, architecture, security,
coverage or currentness conclusion is drawn anywhere.

## Frozen inputs (hash-verified at the mailbox commit before any output)

| input | declared sha256 | mailbox blob sha1 | status |
|---|---|---|---|
| `zcode_docs/artifacts/ZSB-F01/registry.json` | `1a903e483020b60aed477cbe2614da8be21f52d56e70375deafbf342d8fb4ba1` | `698d58586ec5d99834e4ac2c28787124a04807c8` | present, hash verified |
| `zcode_docs/artifacts/ZSB-F01/freshness.json` | `c9fe4174b1eb9e393858d9d46ffdc1c2a816bda689b8c22ec69a3d9471115579` | `98c841d426179d211e0b044930023b874e7ba34a` | present, hash verified |

Third input: the exact mailbox tree itself (`git ls-tree -r` at
`ca797b8`, blobs read from the object store; all git operations read-only —
`ls-tree`/`cat-file`/`rev-parse`/`merge-base`/`diff`/`status`; no checkout
into the repo, no ref writes).

## Fixed rules (mechanical; no name-only joins)

- Producer task ID parsed from the path only
  (`zcode_docs/artifacts/(ZSB-Xnn)/…`, `zcode_docs/receipts/(ZSB-Xnn).md`);
  non-matching -> `unknown` (exactly one: `zcode_docs/receipts/README.md`).
- Delta per path: `added`/`removed`/`unchanged`/`changed` by set membership
  (mailbox tree vs F01 `meta.input_files`) + sha256 equality;
  `batch_f_addition` = added AND producer matches `ZSB-Fnn`.
- Lineage edges from exactly two labelled sources: F01 registry rows taken
  verbatim (only where the mailbox sha256 equals the row's sha256 — F01 is
  never re-interpreted), and the same fixed F01 allow-list provenance rules
  re-applied to artifact files that are not in the F01 snapshot. Every
  parsed edge resolves against its declared frozen base by root candidates
  `''`/`web/`/`zcode_docs/` (`web/` only for `webRel`) and hash-verifies
  there; mismatch/missing fails the gate, several verifying roots are
  preserved unresolved (`ambiguous`; 0 occur).
- Recognised declared-input containers with no recognised base key (the
  ZSB-F01 registry/freshness `meta.input_files` themselves) are preserved
  verbatim as `declared_unresolved` (594 declarations); containers outside
  the allow-list (`inputs`/`meta.inputs` shapes in F02–F14 files) are not
  parsed — recorded honestly `none`/`base_only`; receipts have no
  mechanical declared-input rule. A base is never guessed; intent is never
  derived.
- Determinism: sorted JSON keys, explicit stable sorts, no timestamps, no
  host paths, no environment reads.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G06/{lineage.py, run.sh, selftest.sh, README.md}`
  (python3 stdlib only)
- Artifacts (`zcode_docs/artifacts/ZSB-G06/`):

| artifact | sha256 |
|---|---|
| `accepted_delta.json` | `3d03e057455c54ef7e0d10fc71ce917d3aac7f255097549964a5b24f3831ba2a` |
| `lineage.json` | `fec3800420d994b9dcedaf67382380fc5c3d9f06bae386041b80e59a22381c30` |
| `reverse_consumers.json` | `a81d4b2c0e67d402f004fefe32c5b78778778308d7f3b0b7dd8c02cac1d8dd38` |
| `summary.json` | `4e39e6e55740f98580700cab58162b5199fba716518862ca57c845bd2ccc275f` |

## Result facts (from the frozen inputs)

- Mailbox tree at `ca797b8`: **334** tracked paths (255 artifact files,
  79 receipt files), 79 producer IDs (78 `ZSB-*` + `unknown`).
- Delta vs the F01 snapshot (297 paths at F01's declared mailbox base
  `3ec596f13d83687e4157691b767dabb9d5fd3dee`, itself re-verified path-by-
  path and digest-recomputed at that base): **added 37, removed 0,
  changed 0, unchanged 297**; every one of the 297 snapshot paths is
  byte-identical (same sha256) at `ca797b8`.
- Accepted Batch F additions mechanically distinguished: **32** added paths
  with producer `ZSB-Fnn` (F01 4, F02 4, F03 3, F04 6, F05 5, F09 4, F13 3,
  F14 3); the other 5 additions are late Batch E (ZSB-E13 2, ZSB-E16 3).
- Forward lineage: **480** resolved declared-input edges (424 verbatim from
  F01 registry rows + 56 from the G06 parse of the two added Batch E
  artifacts E13/E16, each hash-verified at its declared base
  `772d0bb93401e62d52b9eaa272c89b810f413de6`), **594** preserved unresolved
  declarations (F01 registry.json + freshness.json `meta.input_files`,
  297 each, no recognised base key), statuses: parsed 9, base_only 76,
  declared_unresolved 2, none 247, ambiguous 0.
- Reverse lineage: **336** distinct input repo paths, **480** consumer
  edges — forward and reverse edge counts agree exactly (asserted in-build
  and re-asserted on the emitted JSON).

## Minimum proof (fresh on the final tree)

- Provenance gate BEFORE output: mailbox commit exists, is an ancestor of
  HEAD, no accepted-input drift mailbox→HEAD outside this task's own
  paths, worktree clean outside them, both frozen inputs present + parsed +
  hash-exact at `ca797b8`, F01 inputs agree mechanically (equal meta
  blocks; rows=228=counts, comparisons=424=declared-input ledger identical
  in both files; `main_head_compared` == the frozen source base
  `64499df`), F01 snapshot re-verified at `3ec596f` incl. `inputs_sha256`
  digest recompute, delta classification one-to-one, forward==reverse.
  All 8 checks `pass` in `summary.json`.
- Negative proof (`selftest.sh`, task-private `mktemp -d` scratch + EXIT
  trap, throwaway `git clone --shared --no-checkout` — read-only for the
  source): unit fixtures reject meta disagreement, count disagreement,
  registry-vs-freshness ledger disagreement, wrong compared main head,
  frozen-input hash mismatch, missing frozen input; repo-level cases reject
  wrong mailbox commit (the mailbox commit's parent: non-self drift),
  tampered frozen input committed at HEAD, missing frozen input at HEAD,
  dirty worktree — each exit 1 with **zero output files**. **6/6 PASS**.
- Determinism: `run.sh` run fresh three ways — committed location + two
  task-private scratch dirs (`cmp`: 4/4 byte-identical) — plus a plain
  `git clone --no-local` checked out detached at exactly `ca797b8`
  (4/4 byte-identical to the committed artifacts). **PASS**.
- Artifact checks: all four artifacts round-trip `python3 -m json.tool`;
  record counts reconcile exactly with raw `git ls-tree -r` at `ca797b8`
  (334; 255 artifacts + 79 receipts); no host paths (`/work`, `/tmp`,
  `/root`) in any artifact. **PASS**.
- Path allowlist: `git diff --name-only ca797b8..HEAD` contains only
  `zcode_docs/tools/ZSB-G06/**`, `zcode_docs/artifacts/ZSB-G06/**`,
  `zcode_docs/receipts/ZSB-G06.md`. **PASS**.
- `git diff --check` clean; worktree clean after commit. **PASS**.

## Exclusions honored

No changes to main, docs/**, cmd/**, internal/**, migrations/**, web/**,
go.mod, go.sum, .github/**, another zcode_docs task dir (ZSB-F01 strictly
read-only), Codex HOME/config/auth/token. No GitHub labels, PRs, pushes or
comments. No product dependencies added. No architecture, ownership,
schema, migration, contract, provider/consumer readiness,
product-completion, security, compliance, legal, coverage, dead-code,
quality, priority or currentness conclusions.
