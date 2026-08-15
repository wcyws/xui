# ZSB-H10 — Go declaration repository-provenance navigation

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the accepted navigation bundles into ONE declaration repository-provenance
lookup attaching every exact declaration file path to the mechanical file
last-touch commit/PR facts:

| producer | records brought into the lookup |
|---|---|
| `ZSB-G01` (`declarations.json`) | 836 keyed declarations, each with its exact repo-relative declaration file path (the 1 unmatched type item cross-references a keyed declaration and is preserved verbatim) |
| `ZSB-G09` (`files.json`) | 348 tracked paths with B07 last-touch commit facts and B08 commit/PR join facts |
| `ZSB-G09` (`commits.json`) | 220 B08 first-parent-log commit records with verbatim PR mappings |

The lookup is navigation data only. No ownership, freshness, blame,
priority, authorship-responsibility or currentness conclusion is drawn;
nothing is inferred that the producers did not already state.

## Identity and join rules

- declaration -> file: exact repo-relative path string equality between the
  ZSB-G01 `canonical.position.file` and the ZSB-G09 `files.json` path.
- file -> last-touch commit: the ZSB-G09 `b07_last_touch` block copied
  verbatim (sha, author_date, commit_date, subject).
- commit -> B08 record/PR: exact 40-hex sha lookup in the ZSB-G09
  `commits.json` records; `pr`/`pr_source` are copied verbatim (JSON null is
  the producer's explicit unknown).
- **No join is ever made by name, similarity or fallback.** A declaration
  file absent from the G09 snapshot is preserved with the explicit unknown
  `no_g09_file_record` (current frozen facts: 2 files,
  `internal/controller/store/nodes/delete.go` and
  `internal/xraymodel/transport/validation.go`; every declaration inside
  them is still carried keyed with the explicit unknown).
- Cross-input disagreements are hard stops: files.json vs commits.json
  `pr`/`pr_source`/subject disagreement on an exact-sha join, a
  `no_b08_commit_record` whose sha exists in commits.json (or the reverse),
  differing author/commit dates or subject for one sha across files.json,
  or a file->commit vs commit->file reverse-count violation ⇒ exit 1, no
  output.
- Current frozen join facts: 836 declaration records carried (809 in files
  with a G09 record, 27 with the explicit file unknown); 75 distinct
  declaration files, 73 joined; 348 G09 tracked files, 275 carry no
  declaration; 45 distinct last-touch commits, none in the B08 log (the
  B08 first-parent log indexes no declaration-file last-touch commit), so
  0 declarations resolve to a PR and all 220 B08 commits are preserved as
  never a declaration-file last-touch.

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo` is a git work tree; the pinned mailbox commit
   `bb32a11bc4c29a29c67a3d7b8e388519db60f804` exists (an explicit
   `--mailbox` argument is checked against the same rules).
2. If the checkout sits exactly at the mailbox commit, every frozen input
   path in the working tree must hash to its pin (refuses uncommitted
   tampering of a plain checkout).
3. All three frozen inputs are extracted from the mailbox commit's
   **blobs** (`git show <commit>:<path>`, never a mutable working tree)
   into a task-private `mktemp` scratch dir (removed on exit) and their
   SHA-256 must equal the frozen pins; all must parse as JSON.
4. Structural integrity (from the frozen bytes only): ZSB-G01 canonical-key
   rebuild and count reconciliation; ZSB-G09 path/sha uniqueness and
   declared-count reconciliation; the cross-input exact-identity
   joinability invariants listed above.

Stop conditions: any gate failure or join disagreement ⇒ exit 1, no output
written or replaced; unresolved records are preserved, never guessed.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array (canonical key, repo-relative path or
commit sha order), indent 2, trailing newline. No timestamps, no host
paths, no environment data, no runtime versions. Two fresh isolated runs
are byte-identical to each other and to the committed artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk,
  committed-tampered, missing and unknown-mailbox inputs (exit 1, no
  output).
- `source-check.sh` — verifies the issue #533 cross-base fact
  (1472317… ancestor of 64499df…, diff touches no production Go/Web file),
  every distinct declaration file at the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb`, and an INDEPENDENT re-join
  of the frozen inputs reconciling every declaration/file/commit edge in
  the committed artifacts; prints a representative
  declaration -> file -> commit -> PR table.
- `../../artifacts/ZSB-H10/declarations_provenance.json` — every G01
  declaration record (canonical identity, sources, record keys,
  classifications, G01 navigation) with the attached provenance block:
  `meta`, `counts`, `declarations`.
- `../../artifacts/ZSB-H10/commits.json` — the commit-side navigation:
  every distinct last-touch commit of a declaration-bearing file with its
  verbatim B08 record/PR facts and declaration-file lists.
- `../../artifacts/ZSB-H10/unmatched.json` — every absent mapping made
  explicit: declaration files/declarations without a G09 record, G09
  tracked files carrying no declaration, last-touch commits absent from
  the B08 log, B08 commits never a declaration-file last-touch.
- `../../artifacts/ZSB-H10/summary.json` — provenance + reconciliation
  counts (every input declaration record accounted for exactly once; no
  silent drops; reverse-count invariant).
- `../../receipts/ZSB-H10.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H10
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # independent re-join + source checks
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
for f in declarations_provenance.json commits.json unmatched.json summary.json; do
  cmp "$A/$f" "$B/$f"
done
rm -rf "$A" "$B"
```
