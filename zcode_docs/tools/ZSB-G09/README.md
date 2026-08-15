# ZSB-G09 — Repository provenance navigation (pure read-only join)

Deterministic read-only navigator over the three accepted upstream snapshots
— **exact-identity joins only, no new source analysis, no ownership or
currentness judgment**:

- **ZSB-B01** `zcode_docs/artifacts/ZSB-B01/tracked-tree-manifest.tsv` —
  full recursive tracked-tree snapshot (`git ls-tree -r -l`, sorted by path):
  mode / type / object SHA / size for every tracked path.
- **ZSB-B07** `zcode_docs/artifacts/ZSB-B07/file_last_touch_provenance.tsv` —
  per-path last-touch provenance: the single most recent commit (`git log -1`
  anchored at the producer's declared source base) for every tracked path.
- **ZSB-B08** `zcode_docs/artifacts/ZSB-B08/commit_pr_map.json` +
  `pr_to_commits.json` + `verification.json` — first-parent commit→PR map
  anchored at the same commit (newest-first) with its reverse PR→commits
  index and the producer's own artifact verification flags.

The join reads all five inputs **as git blobs at the frozen mailbox base**
(`ca797b86661a501ec52a2206d69280186d3ec42c`), never from the mutable working
tree, and records the G09 frozen source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb` verbatim.

## Join keys (never guessed)

| join | key |
|---|---|
| B01 ↔ B07 | exact repo-relative path string |
| B07 ↔ B08 | exact 40-hex commit SHA |
| B08 ↔ B08 | exact integer PR number (edge/date/short/per-PR-set cross-check) |

For every exact-sha match the B07 and B08 subjects of the same commit must be
identical strings or the run stops. A B07 last-touch SHA absent from the B08
log is recorded explicitly (the B08 map indexes the first-parent chain only,
B07 follows full history) — never inferred. `pr`/`pr_source` JSON null is the
producer's explicit unknown, preserved verbatim. No live GitHub state is used.

## What it emits

`zcode_docs/artifacts/ZSB-G09/`:

- `files.json` — one record per tracked path (sorted by path byte order):
  verbatim B01 tree facts, verbatim B07 last-touch facts, and the exact-sha
  B08 resolution (`pr`, `pr_source`, `pr_resolution`:
  `b08_commit_pr` / `unknown_b08_commit_record_pr_null` /
  `unknown_no_b08_commit_record`, plus the verified subject identity).
- `commits.json` — one record per B08 commit, **order preserved verbatim**
  (the producer's frozen newest-first first-parent log order): the verbatim
  B08 record plus the `pr_to_commits` cross-check result and the reverse
  navigation (which tracked paths have this commit as last-touch).
- `unmatched.json` — every absent mapping, explicit: B01-only / B07-only
  paths, the distinct B07 last-touch commits absent from the B08 log (with
  affected paths), B08 commits without a PR, B08 commits never a last-touch,
  and (empty, cross-checked) B08 map edge-discrepancy categories.
- `summary.json` — the shared provenance `meta`, all counts and the
  reconciliation proofs.

Every artifact's `meta` records: task id, the G09 source base, the mailbox
base, all five input paths with their verified SHA-256 digests, the
producer-declared snapshot facts (anchor, counts, method, the verbatim B08
`verification.json`), the join models and the judgment prohibition.

## Provenance gate (mandatory, before any output exists)

`join.py -source <checkout> -mailbox-base <sha> -source-base <sha> -out <dir>`
verifies, in order:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` exactly equals `-mailbox-base`;
3. `git status --porcelain` is empty;
4. all five inputs exist **as blobs at the mailbox base**;
5. SHA-256 of each blob equals the frozen Issue #512 constant;
6. every input parses and satisfies its producer's structure (B01 header /
   field count / unique sorted paths; B07 comment header, declared
   `path_count` and `distinct_last_touch_commits` equal to the actual
   values; B08 record field sets, `short == sha[:12]`,
   `len(parents) == parent_count`, `merge == (parent_count == 2)`,
   non-increasing dates; `pr_to_commits` numeric keys and well-formed
   entries; `verification.json` flags `true`);
7. cross-input exact identities: `commit_pr_map[0].sha` (the log anchor) ==
   B07's declared `source_base`; the B01 manifest **reconstructs exactly**
   from `git ls-tree -r -l` at that anchor; every `pr_to_commits` entry is
   cross-checked against `commit_pr_map` (sha↔PR edge, date, short, per-PR
   commit sets, PR key sets);
8. the in-memory build must satisfy the reconciliation invariants (every B01
   path and B07 row accounted exactly once; file→commit and commit→file
   reverse totals equal) or the run stops.

On any failure it exits nonzero and writes **no** output directory.

## Determinism

Pure function of the five input blobs plus frozen constants. All lists are
explicitly sorted (files and unmatched paths by path byte order, unmatched
commit lists by SHA) or preserve the producer's frozen order (B08 commits).
Python 3 stdlib only. Stable 2-space JSON indent, LF endings, trailing
newline; no timestamps, host paths or environment-derived values.

## Files

- `join.py` — the gated deterministic join (python3 stdlib only).
- `run.sh` — two independent clean clones at the mailbox base, join in each,
  `cmp` all four outputs byte-identical, copy into `artifacts/ZSB-G09/`,
  print SHA-256s. Task-private `mktemp -d` scratch with an EXIT trap.
- `gate-test.sh` — eight rejection cases (wrong HEAD, missing input, dirty
  tree, hash mismatch, malformed JSON, malformed TSV, doctored PR edge,
  missing args), each proving nonzero exit with no output.

## Usage

```sh
cd zcode_docs/tools/ZSB-G09
./run.sh                      # two-run byte-identity + write artifacts
./gate-test.sh                # rejection proofs
python3 join.py -source <clean-checkout-at-mailbox-base> \
                -mailbox-base ca797b86661a501ec52a2206d69280186d3ec42c \
                -source-base  64499dfa7abd49c73d9ecd6303c161071d4614cb \
                -out <throwaway-dir>
```

Both scripts take an optional repo-root argument and work from any clone or
worktree that contains the frozen commits (verified with a plain
`git clone --no-local` checkout of the mailbox base).
