# ZSB-G10 — executable / npm script / CLI navigation bundle

Pure mechanical navigator (python3 stdlib only; no node, npm, go toolchain,
no network, nothing executed) over six accepted producer artifacts:

| producer | facts navigated |
|---|---|
| `ZSB-B03` | repo-relative executable files (`executable-files.tsv`) and shebang files (`shebang-files.tsv`), joined by exact path with cross-TSV mode/`object_sha` agreement |
| `ZSB-B17` | `cmd/xnode` CLI dispatch commands: names, aliases, case literals, handlers, flagsets, flags, help/version sections |
| `ZSB-B25` | npm scripts with their exact command text, program tokens/segments and the lockfile bin index (binary → package) |
| `ZSB-R05` | vendored `xnode` binary runtime manifest: invocation argv, exit codes, output hashes |

The bundle is navigation data only. No ownership, quality, currentness,
provider/consumer or architecture conclusion is drawn; nothing is inferred
that the producers did not already state, and **no discovered command,
script, bin, interpreter or executable file is ever executed**.

## Identity and join rules

- **CLI command identity**: exact `ZSB-B17` command name / alias /
  dispatch case literal. A `ZSB-R05` invocation joins a command only when
  its `argv[1]` equals such a token exactly (`matched_via` records whether
  the token was the canonical name or an alias). `argv[0]` must be the same
  program token for every recorded invocation (that consistent token is the
  recorded `cli.binary`).
- **npm identities**: exact `ZSB-B25` script name and exact bin name. A
  program token of kind `binary` joins the bin index entry of the same
  name; a disagreement between the program's declared package and the bin
  index package is surfaced in `unmatched.json`, never silently repaired.
  Cross-script references resolve only against declared script names.
- **File identity**: exact repo-relative path strings declared by the
  producers. Producer-declared git blob sha1s (`ZSB-B17`
  `source_files[].blob_sha1`, `ZSB-B03` `object_sha`) are verified against
  the mailbox base `ca797b8` tree and the result is recorded per path; a
  disagreement is surfaced, never guessed away. `node_modules/<pkg>` bin
  package paths are **declared lockfile identities, not git paths** — that
  fact is recorded per bin and repeated in `unmatched.json` under
  `non_git_path_identities`; the identity string is never rewritten.
- No similarity, prefix, basename, case-insensitive or positional matching
  anywhere. Records that fail an exact join are emitted verbatim under
  explicit `unmatched.json` sections with the failing evidence.

## Reverse-index proofs

Both directions are built independently and must agree exactly or the run
fails with no output:

- CLI: forward pairs from the command dossiers (`dispatch_file`,
  `flagset.file`, `flags[*].file`) vs reverse pairs from the producer's own
  `dispatch` / `flagsets` / `flags` rows (6+4 = 10 pairs).
- npm: forward pairs from each script's `binaries` list vs reverse pairs
  from the per-program rows (5 pairs).

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `<repo>` is a git work tree and the mailbox base
   `ca797b86661a501ec52a2206d69280186d3ec42c` is an ancestor of `HEAD`;
2. each of the six frozen inputs exists on disk, parses (TSV: frozen
   header and column count; JSON: parses and has the required shape) and
   hashes to its frozen sha256;
3. each input's **blob at the mailbox base** hashes to the same frozen
   value (the accepted mailbox-base content itself — this keeps holding
   after the ZSB-G10 commit because ZSB-G10 never touches those paths);
4. every producer artifact is internally consistent: B17 commands ↔
   dispatch cases join 1:1 on (canonical, file, line), no duplicate
   command/flagset/bin/script identity, every B25 program binary appears
   in its script's `binaries` list and (for kind `binary`) in the bin
   index, R05 invocation labels are unique with a consistent `argv[0]`,
   and the two B03 TSVs agree on `mode`/`object_sha` for shared paths.

Stop conditions: any gate failure, a duplicate declared identity, or a
forward/reverse disagreement ⇒ exit 1, no output.

## Determinism

Output depends only on the frozen input bytes and git tree facts at the
frozen mailbox base: JSON with sorted keys, explicit stable sorts for every
array, no timestamps, no host paths, no environment or locale data. Two
fresh runs produce byte-identical files (proved in the receipt with `cmp`).

## Files

- `generate.py` — the gated deterministic navigator (`--repo`, `--out-dir`).
- `run.sh` — reproducer wrapper; prints the four output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk,
  committed-tampered, missing, TSV-tampered inputs and a clone whose HEAD
  does not descend from the mailbox base even though its inputs are
  byte-identical (5 cases, exit 1, no output), using throwaway
  `git clone --no-local` clones under a task-private `mktemp -d` scratch
  with an EXIT trap.
- `../../artifacts/ZSB-G10/commands.json` — CLI navigation: per-command
  dossiers (verbatim B17 facts + joined R05 invocations), alias index,
  path→commands reverse index, runtime manifest summary.
- `../../artifacts/ZSB-G10/scripts.json` — script navigation: B03 file
  scripts (mode/shebang/interpreter/blob verification) and B25 npm scripts
  + bin index with per-bin reverse usage.
- `../../artifacts/ZSB-G10/unmatched.json` — every explicit non-file /
  unmatched / classified record, exhaustive per rule (empty list = positive
  statement).
- `../../artifacts/ZSB-G10/summary.json` — `meta` + counts +
  per-producer reconciliation + the two reverse-index proofs.

Every artifact carries the full `meta` block: task ID, issue, read-only
source base `64499df`, mailbox base `ca797b8`, producer-declared source
bases, all six input paths with their frozen sha256, the gate statement,
the join rules, the execution policy and the sorting rules.
