# ZSB-H11 — Executable repository-provenance navigation (exact-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no npm, no
network) of the four accepted navigation bundles into ONE provenance lookup
that answers, for every CLI command / file script / npm script / package bin
record declared by ZSB-G10, which mechanical file (tree blob identity),
commit (last-touch sha) and PR (producer-declared mapping) provenance the
accepted ZSB-G09 facts carry for the exact repo-relative source paths the
record references:

| producer | records brought into the lookup |
|---|---|
| `ZSB-G10` (`commands.json`) | 6 `xnode` CLI commands (dispatch/flagset/flag positions, 4 alias bindings, 3 flagsets, 17 flag entries), 2 CLI source files, 2 path-index entries, 6 preserved ZSB-R05 runtime invocations |
| `ZSB-G10` (`scripts.json`) | 2 file scripts (shebang/interpreter/mode), 4 npm scripts (5 resolved programs), 14 package bin records (2 used, 12 unused) |
| `ZSB-G09` (`files.json`) | 348 per-path dossiers (B01 tree blob identity, B07 last-touch commit, B08 commit/PR join) — only the 4 paths referenced by exact identity from ZSB-G10 are joined |
| `ZSB-G09` (`commits.json`) | 220 per-commit records with PR mapping — only last-touch shas of joined paths are looked up by exact sha |

The lookup is navigation data only. No command, script, bin, interpreter or
executable is executed, and no support, security, ownership, correctness or
currentness conclusion is drawn; nothing is inferred that the producers did
not already state.

## Identity and join rules

- **File identity**: exact repo-relative path string equality between a
  ZSB-G10-declared source path and a ZSB-G09 file record. Where both
  producers declare a git blob sha1 for the same exact path (all 4 do), a
  disagreement is a hard stop (inconsistent frozen inputs ⇒ exit 1, no
  output). Current frozen facts: 4/4 paths join; 4/4 blob identities agree.
- **Commit identity**: exact 40-hex sha equality between the joined file's
  `b07_last_touch.commit_sha` and a ZSB-G09 commit record. An absent sha is
  recorded explicitly under `unmatched` (the B08 index covers the
  first-parent chain only; B07 follows full history); it is never guessed.
  Current frozen facts: 3 distinct last-touch shas — 1 joins a commit
  record, 2 are absent.
- **PR provenance**: carried verbatim from the ZSB-G09 records (path-level
  `b08_commit_join` and the joined commit record). JSON null is the
  producers' explicit unknown; no PR is ever inferred from subjects,
  branches or any other field. Current frozen facts: 0 known PRs, 4 paths
  with the producers' explicit unknown.
- **npm records**: ZSB-G10 declares no repo source path for npm scripts,
  and every package bin references a `node_modules/...` package path that is
  not a tracked git path; each exact-path lookup result is recorded per
  record (`no_g09_file_record`) and every failure is preserved under
  `unmatched.json`. Current frozen facts: 4 npm scripts without a declared
  repo path; 14/14 bin package paths without a G09 file record.
- **No join is ever made by name, prefix, basename, similarity or
  case-insensitivity**; nothing is dropped, nothing is guessed.
- Preserved classifications (never joined to provenance): 6 ZSB-R05 runtime
  invocations (recorded observations of the frozen binary, no repo path);
  the 344 G09 file records and 219 G09 commit records no ZSB-G10 record
  references (out of ZSB-H11 scope; no fact about them is added or judged).

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo` is a git work tree; the pinned mailbox commit
   `bb32a11bc4c29a29c67a3d7b8e388519db60f804` exists (an explicit
   `--mailbox` argument is checked against the same rules).
2. If the checkout sits exactly at the mailbox commit, every frozen input
   path in the working tree must hash to its pin (refuses uncommitted
   tampering of a plain checkout).
3. All four frozen inputs are extracted from the mailbox commit's **blobs**
   (`git show <commit>:<path>`, never a mutable working tree) into a
   task-private `mktemp` scratch dir (removed on exit) and their SHA-256
   must equal the frozen pins; all four must parse as JSON.
4. Structural integrity (from the frozen bytes only): section presence,
   unique stable identities (command names, alias identities, flagset
   positions, source paths, script names, bin names, G09 paths/shas),
   producer count reconciliation for every declared count, G10 path-index
   role re-derivation, G10 bin usage/`used_by_scripts` re-derivation, and
   G09 count agreement between both bundles.
5. Cross-base fact re-verification (before any join):
   `147231777d3e84e2519df8f27f4166bd506cc8be` is an ancestor of the
   read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb` and
   their diff touches no production Go (`*.go`) or frozen Web (`web/**`)
   path (the diff is docs markdown only; the changed path list is recorded
   verbatim in every artifact's `meta.cross_base_fact`).

Stop conditions: any gate failure, or a blob sha1 disagreement between the
producers at the same exact path ⇒ exit 1, no output written or replaced.

## Determinism

Output depends only on the frozen input bytes and the frozen
commit-relationship facts: JSON with sorted keys, explicit stable sorts for
every array, indent 2, trailing newline. No timestamps, no host paths, no
environment data, no runtime versions. Two fresh isolated runs are
byte-identical to each other and to the committed artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, missing and unknown-mailbox inputs (exit 1, no output).
- `source-check.sh` — verifies every joined path dossier (existence + blob
  sha1 identity) and every CLI dispatch/flagset/flag position and file-script
  shebang against the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs, proves every npm
  package-bin `node_modules` path is absent from that tree, and prints a
  representative CLI/npm-script/package-bin/file-script table.
- `../../artifacts/ZSB-H11/commands_provenance.json` — the lookup: `meta`,
  `counts`, `cli`, `file_scripts`, `npm_scripts`, `files` (joined path
  dossiers), `classifications`.
- `../../artifacts/ZSB-H11/unmatched.json` — every record that failed an
  exact join, with evidence (24 current: 14 bin packages, 4 npm scripts,
  2 absent last-touch commits, 4 unknown-PR paths, 0 paths).
- `../../artifacts/ZSB-H11/summary.json` — provenance + reconciliation
  counts (every input record accounted for exactly once; no silent drops).
- `../../receipts/ZSB-H11.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H11
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/commands_provenance.json" "$B/commands_provenance.json"
cmp "$A/unmatched.json"          "$B/unmatched.json"
cmp "$A/summary.json"            "$B/summary.json"
rm -rf "$A" "$B"
```
