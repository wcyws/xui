# ZSB-H03 — Go error-observation callable navigation (exact-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the two accepted navigation bundles into ONE error-site lookup that attaches
every mechanical error observation to its exact enclosing callable
declaration:

| producer | records brought into the lookup |
|---|---|
| `ZSB-F08` (`error_observations.json`) | 338 mechanical error observations (`errors.Is`, `errors.As`, `errors.Join`, `errors.Unwrap`, `fmt.Errorf` wrapping/non-wrapping sites) |
| `ZSB-G01` (`declarations.json`) | 836 declarations keyed by canonical `package_path\|receiver\|name\|kind\|file:line:column`; 422 callable `func`/`method` declarations form the join-target universe |

The lookup is navigation data only. No error-contract, correctness,
handling-quality, coverage, ownership or architecture conclusion is drawn or
implied; nothing is inferred that the producers did not already state.

## Identity and join rules

- Site key: `file|line|column|operation` (Go token position of the
  call-expression start). It is unique over all 338 observations, so every
  observation keeps exactly one record.
- Join target universe: ZSB-G01 **callable** declarations only
  (`func`/`method`). Non-callable declarations (const/var/type) and the
  synthetic `<package-init>` pseudo-records are never join targets by
  construction.
- **No join is ever made by name alone.** An observation is attached only
  when the position span permits an exact identity agreement between the two
  independent producers: the innermost (greatest start position) ZSB-G01
  callable in the **same file** whose start position precedes the observation
  position, AND ZSB-F08's producer-recorded `enclosing_declaration` label
  equals that declaration's canonical `receiver.name`, AND the kind agrees,
  AND the compiled package equals the canonical `package_path`.
- Test scope: ZSB-G01 keys production-scope callables only (its producer
  ZSB-F13 emits no `*_test.go` callable), so every `*_test.go` observation
  is preserved **verbatim** under `unmatched` together with the ZSB-F08
  mechanical enclosing identity (Test/Benchmark/Fuzz/Example/helper
  classification by name prefix) — never guessed, never dropped.
- A production observation failing any identity check would be listed
  verbatim under `unmatched` with evidence. Current frozen facts: 0.
- Preserved source classifications (never keyed): the 6 ZSB-G01 synthetic
  `<package-init>` init-callers (not declarations, cannot enclose a call
  site) and the 271 ZSB-F08 test-scope observations (count-only here; full
  records in `unmatched.json`).

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo` is a git work tree; the pinned mailbox commit
   `bb32a11bc4c29a29c67a3d7b8e388519db60f804` exists (an explicit
   `--mailbox` argument is checked against the same rules).
2. If the checkout sits exactly at the mailbox commit, every frozen input
   path in the working tree must hash to its pin (refuses uncommitted
   tampering of a plain checkout).
3. Both frozen inputs are extracted from the mailbox commit's **blobs**
   (`git show <commit>:<path>`, never a mutable working tree) into a
   task-private `mktemp` scratch dir (removed on exit) and their SHA-256
   must equal the frozen pins; both must parse as JSON.
4. Cross-base verification (issue #527 frozen fact): the ZSB-F08 producer
   source base `147231777d3e84e2519df8f27f4166bd506cc8be` must be an
   ancestor of `64499dfa7abd49c73d9ecd6303c161071d4614cb` and their diff
   must touch no `.go` file and no frozen `web/` input, so every recorded
   position resolves identically at the source base.
5. Structural integrity (from the frozen bytes only): site-key rebuild and
   uniqueness, ZSB-F08 declared-count reconciliation
   (`observation_count`, `file_count`, `operation_counts`,
   `file_class_counts`, per-file counts), ZSB-G01 canonical-key rebuild,
   full-identity uniqueness and `counts.by_kind` reconciliation.

Stop conditions: any gate failure, a duplicate site key, or an internal
reconciliation imbalance (attached + unmatched != observations in) ⇒ exit 1,
no output written or replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh isolated runs are byte-identical to each other and to the committed
artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, missing and unknown-mailbox inputs (exit 1, no output).
- `source-check.sh` — verifies EVERY observation position (all 338,
  attached and unmatched alike) plus every attached enclosing callable's
  declared identifier against the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs, and prints a
  representative `errors.Is`/`errors.As`/`errors.Join`/`errors.Unwrap`/
  wrapping+non-wrapping `fmt.Errorf` table.
- `../../artifacts/ZSB-H03/error_sites.json` — the lookup: `meta`,
  `counts`, `error_sites` (keyed), `classifications`.
- `../../artifacts/ZSB-H03/unmatched.json` — every observation with no exact
  ZSB-G01 canonical callable counterpart, verbatim with evidence.
- `../../artifacts/ZSB-H03/summary.json` — provenance + full 338-observation
  reconciliation (every input record accounted for exactly once; no silent
  drops; no duplicate keys).
- `../../receipts/ZSB-H03.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H03
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/error_sites.json" "$B/error_sites.json"
cmp "$A/unmatched.json"  "$B/unmatched.json"
cmp "$A/summary.json"    "$B/summary.json"
rm -rf "$A" "$B"
```
