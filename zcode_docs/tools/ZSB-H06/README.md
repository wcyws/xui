# ZSB-H06 — Go test-to-callable navigation (exact identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network)
of the three accepted frozen artifacts into one disposable offline
test-to-callable navigation bundle:

| producer | records brought into the join |
|---|---|
| `ZSB-G04` (`tests.json`) | 418 Test/Example/Benchmark/Fuzz entrypoints + 132 typed `t.Run`/`b.Run`/`f.Fuzz` subtest sites + 91 lifecycle sites |
| `ZSB-G04` (`helpers.json`) | 145 helper enclosures with 185 lifecycle call positions |
| `ZSB-G01` (`declarations.json`) | 836 declarations keyed by canonical `package_path\|receiver\|name\|kind\|file:line:column` |

Navigation data only. No coverage, adequacy, quality, ownership,
architecture or product-completion conclusion is drawn; nothing is inferred
that the producers did not already state.

## Identity and join rules

- **Exact identity join (the Issue's link rule):** a test-side record links
  a ZSB-G01 declaration ONLY on the exact stable identity
  `(file, line, column, name)` — the recorded declared-name position for
  entrypoints/helpers, or the recorded call position plus the invoked
  method name for call positions. Name-only, package-only or similarity
  joins are never performed.
- **Frozen-input outcome:** zero exact-identity links. All 563 declared
  test-side records (418 entrypoints + 145 helpers) and all 408 call
  positions (132 run/fuzz + 91 test lifecycle + 185 helper lifecycle) sit
  in `*_test.go` files, while the ZSB-G01 lookup keys production
  declarations; its single `*_test.go` record (the `testingT` interface in
  `internal/node/install/fakes_test.go`) collides with no test-side name.
  Every record is preserved verbatim with an explicit
  `declaration_link` section (`test_only_…` status) — unmatched/test-only
  records are never dropped and never guessed.
- **Name-only collisions stay unjoined:** for example the production
  method `internal/node/install ExecRunner.Run` name-collides with `t.Run`
  subtest calls in that package's internal tests and is never joined to
  them.
- **Reverse join:** every one of the 836 declaration identities is looked
  up in the test-side identity set; forward and reverse partitions both
  universes exactly (0 matched / 836 unmatched declarations).
- **Package-scope navigation (clearly separated from the identity join):**
  each test-side record resolves its production package under test
  (internal test package → itself; external → trailing `_test` stripped;
  helper → the uniform gate-enforced `package_under_test` of its lifecycle
  sites) against ZSB-G01 declaration package_paths, preserving per-package
  declaration counts and the ZSB-F13 `test_reference_count` aggregates —
  count-level facts only (ZSB-F13 publishes no per-test edges), never
  identity links, never coverage statements.

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo`/run.sh arg is a git work tree; the mailbox commit
   `bb32a11bc4c29a29c67a3d7b8e388519db60f804` exists and equals the frozen
   pin. If HEAD sits exactly at the mailbox commit, the tree must be clean
   and every frozen input on disk must hash to its pin (refuses
   uncommitted tampering of a plain checkout).
2. All three frozen inputs are extracted from the mailbox commit's
   **blobs** (`git show <commit>:<path>`, never a mutable working tree)
   into a task-private `mktemp` scratch dir (removed on exit); SHA-256
   must equal the frozen pins; all must parse as JSON; each must declare
   `source_base_commit == 64499df…` and the expected producer task ids.
3. Source-base compatibility is **recomputed, not trusted**: the earlier F
   base `1472317…` must be an ancestor of `64499df…` with a diff touching
   no `.go`/`web` path (Issue cross-base fact); the scoped `*_test.go`
   hash (70 files) is recomputed at every declared producer base and at
   the frozen source base and must reproduce the G04 shared declared hash
   — so every emitted test-side position is source-checkable at
   `64499df…`.
4. Structural integrity (from the frozen bytes only): 418 unique
   `(file, name)` entrypoint keys and rebuilt `package_path.name` ids,
   per-entrypoint child-count and lifecycle reconciliation, 145 unique
   helper keys with recomputed `by_method`/classification counts, no
   helper/entrypoint key collision, globally unique call-position
   identities, and full ZSB-G01 reconciliation (canonical-key rebuild,
   unique declaration identities, `by_kind`/`by_source`/unmatched counts).
5. Join-time hard stops: any ambiguous declaration identity, any
   package-derivation disagreement (a site's `package_under_test`/
   `test_package` disagreeing with its carrying record's derivation), or
   any forward/reverse partition failure.

Stop conditions: any gate failure ⇒ exit 1, no output written or replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh isolated runs are byte-identical to each other and to the committed
artifacts.

## Files

- `join.py` — the gated deterministic joiner
  (`join.py <repo> <mailbox> <input-dir> <out-dir>`).
- `run.sh` — reproducer wrapper (extracts pinned blobs, hash-checks,
  runs join.py, prints output sha256s).
- `gate-test.sh` — proves the gate refuses wrong-pins, missing blobs,
  tampered bytes, non-worktrees and tampered checkouts (exit 1, no
  output).
- `source-check.sh` — verifies EVERY emitted position (418 entrypoints,
  132 subtest sites, 91 test lifecycle sites, 145 helpers, 185 helper
  call positions, 836 reverse declarations, plus every unmatched/unknown
  record) against the frozen source base `64499df…` git blobs and prints
  a representative table (table test, subtests, helper, call positions,
  unmatched cases).
- `../../artifacts/ZSB-H06/tests.json` — 418 navigation records
  (`declaration_link` + `production_package_navigation` per record and per
  call position).
- `../../artifacts/ZSB-H06/helpers.json` — 145 navigation records with
  their 185 call positions.
- `../../artifacts/ZSB-H06/unmatched.json` — explicit test-only,
  reverse-unmatched, unknown-runtime and preserved-status records.
- `../../artifacts/ZSB-H06/summary.json` — provenance + forward/reverse
  reconciliation counts.
- `../../receipts/ZSB-H06.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H06
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
for f in tests.json helpers.json unmatched.json summary.json; do
  cmp "$A/$f" "$B/$f" && cmp "$A/$f" "../../artifacts/ZSB-H06/$f"
done
rm -rf "$A" "$B"
```
