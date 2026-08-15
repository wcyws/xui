# ZSB-G08 — Documentation and Function evidence navigation (mechanical join)

Pure mechanical join (python3 stdlib only, no network) of the seventeen
accepted documentation-structure and Function-evidence artifacts into ONE
direct navigation index keyed by exact repo-relative path:

| producer | records brought into the index |
|---|---|
| `ZSB-A06` (`links.json`, `missing.json`, `ambiguous.json`) | 275 markdown link records (63 ok / 1 missing / 211 external), missing + ambiguous preserved verbatim |
| `ZSB-A07` (`reverse_index.json`) | 17852 Function-ID mentions across all 541 canonical IDs (`docs` + `source-comment` origins) |
| `ZSB-B29` (`headings.json`) | 2409 headings with rendered anchors |
| `ZSB-B31` (`fenced.json`, `inline.json`) | 197 fenced code blocks, 12710 inline code spans |
| `ZSB-B32` (`tables.json`, `failures.json`) | 808 GFM tables, 0 parse failures |
| `ZSB-B33` (`refs.json`, `reverse_index.json`) | 252 GitHub reference mentions in 113 normalized `<repository|->:<kind>:<id>` tokens |
| `ZSB-B34` (`by_function.json`, `manifest.json`) | 52 worker documents grouping 89 Function IDs |
| `ZSB-B35` (`assets.json`, `images.json`, `missing.json`) | 1 repo-tracked image asset, 0 image references, 0 missing targets |
| `ZSB-F02` (`functions.json`) | 541 canonical Function entries (reconciled 1:1 against ZSB-A07) |

The index is navigation data only. No ownership, contract, correctness,
coverage, quality, completeness or currentness conclusion is drawn;
nothing is inferred that the producers did not already state.

## Identity and join rules

- Path identity: every documentation fact is keyed under its exact
  repo-relative path `docs/<producer-relative path>`; ZSB-A07
  `origin=source-comment` mentions are keyed under their bare repo-relative
  path (e.g. `internal/…`). No path is rewritten, normalized away or
  guessed.
- Function identity: the ZSB-F02 canonical `function_id`
  (`^[A-Z][0-9]{2}-F[0-9]{2}$`, 541 unique). ZSB-A07 keys and ZSB-B34
  Function IDs must equal that set exactly (subset/unknown ID = hard stop).
- Reference identity: the ZSB-B33 normalized token
  `<repository|->:<kind>:<id>`, rebuilt and checked for every reverse-index
  record.
- **No join is ever made by name alone**: every cross-producer equality is
  verified exactly before any output byte is written — F02 mentions ==
  A07 mentions per Function, B34 by_function == regroup(B34 manifest),
  B33 reverse-index mentions == B33 refs records (multiset), A06
  missing.json == links[status=missing] and ambiguous.json ==
  links[status=ambiguous].
- Every documentation path referenced by any producer must exist in the
  frozen source-base tree `64499df…` (`docs/` tree for documentation
  facts; repo root for `source-comment` mentions and assets). The ONLY
  allowed absent path is the target of an A06 `status=missing` link —
  that absence is the preserved missing fact itself.
- Missing/ambiguous/failure facts (A06 missing/ambiguous, B32 failures,
  B35 images/missing, F02 unresolved records) are preserved verbatim in
  `unresolved.json`; Functions with zero `origin=docs` mentions are listed
  explicitly (currently 0). Nothing is dropped, nothing is judged.

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo` is a git work tree; the pinned mailbox commit
   `ca797b86661a501ec52a2206d69280186d3ec42c` exists; if the checkout sits
   exactly at the mailbox commit, every frozen input on disk must hash to
   its pin.
2. All seventeen frozen inputs are extracted from the mailbox commit's
   **blobs** (`git show <commit>:<path>`, never a mutable working tree)
   into a task-private `mktemp` scratch dir (removed on exit); every
   SHA-256 must equal its frozen pin and every input must parse as JSON.
3. Structural integrity per input (field presence/types, Function-ID
   shape, B33 token-key rebuild, B31 fence arithmetic, B34 regroup, B29
   per-file anchor uniqueness).
4. Cross-producer reconciliation and source-base path existence
   (see above); any disagreement is a hard stop.

Stop conditions: any gate failure or non-joinable record without an exact
stable identifier ⇒ exit 1, no output written or replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array, indent 2, UTF-8, trailing newline.
No timestamps, no host paths, no environment data, no runtime versions.
Two fresh isolated runs are byte-identical to each other and to the
committed artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--source-repo`, `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk,
  committed-tampered, missing and unknown-mailbox inputs (exit 1, no
  output).
- `source-check.sh` — verifies EVERY indexed record (heading, fenced and
  inline code, table, link, reference, Function mention, asset) against
  the frozen read-only source base `64499df…` git blobs, reports
  per-category verified/line-drift counts and prints a representative
  table; drift (documentation files changed between the producers' own
  pinned source bases and the ZSB-G08 source base) is a preserved
  mechanical fact, not a failure.
- `../../artifacts/ZSB-G08/docs_navigation.json` — the index: `meta`,
  `counts`, `paths` (repo-relative), `functions` (541 reverse entries),
  `reference_tokens` (113 normalized tokens), `repo_assets`.
- `../../artifacts/ZSB-G08/unresolved.json` — preserved
  missing/ambiguous/failure/unresolved facts, verbatim.
- `../../artifacts/ZSB-G08/summary.json` — provenance + reconciliation
  counts (every producer record accounted for exactly once; path/anchor/
  Function reverse-count proofs).
- `../../receipts/ZSB-G08.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-G08
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full record source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." ca797b86661a501ec52a2206d69280186d3ec42c "$A" >/dev/null
./run.sh "$PWD/../../.." ca797b86661a501ec52a2206d69280186d3ec42c "$B" >/dev/null
cmp "$A/docs_navigation.json" "$B/docs_navigation.json"
cmp "$A/unresolved.json" "$B/unresolved.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
