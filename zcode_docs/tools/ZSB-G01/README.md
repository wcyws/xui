# ZSB-G01 — Go declaration lookup (exact canonical-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the two accepted navigation bundles into ONE declaration lookup keyed by
canonical `package_path | receiver | name | kind | file:line:column`:

| producer | records brought into the lookup |
|---|---|
| `ZSB-F13` (`callables.json`) | 422 `func`/`method` callable declarations, 413 non-callable declarations (`const`/`type`/`var`), 6 synthetic `<package-init>` pseudo-records (classified, never keyed) |
| `ZSB-F14` (`types.json`) | 163 named type dossiers (`alias`/`basic`/`interface`/`signature`/`struct`) with preserved source classifications |

The lookup is navigation data only. No ownership, contract, provider,
consumer, layering, architecture, correctness or coverage conclusion is
drawn; nothing is inferred that the producers did not already state.

## Identity and join rules

- Canonical key: `package_path|receiver|name|kind|file:line:column`
  (Go token positions; 1-based line and byte column of the declared name).
  The position component makes the two ZSB-F13 blank-identifier `_` var
  records (same package/name/kind, different lines) distinct keys.
- The kind of a type declaration joined across both bundles is the ZSB-F14
  fine-grained kind (`alias`/`basic`/`interface`/`signature`/`struct`);
  the ZSB-F13 coarse classification `kind=type` is preserved inside the
  entry (`classifications.zsb_f13_kind`). `func`/`method`/`const`/`var`
  records keep their ZSB-F13 kind (ZSB-F14 contains no such records).
- **No join is ever made by name alone**: a ZSB-F13 `kind=type` record
  joins a ZSB-F14 type dossier only on exact canonical identity —
  `package_path` + `receiver('')` + `name` AND exact position agreement
  (`file`, `line`, `column`).
- Same `package_path`+`name` with a differing position is a hard stop
  (inconsistent frozen inputs ⇒ exit 1, no output). A duplicate canonical
  declaration key is a hard stop.
- An input record with no exact counterpart on the other side is keyed
  standalone from its single source AND listed verbatim under `unmatched`
  with evidence — nothing is dropped, nothing is guessed. Current frozen
  facts: 162 joined; 0 ZSB-F13-only type records; 1 ZSB-F14-only type
  (`internal/node/install.testingT`, a `*_test.go` interface outside the
  ZSB-F13/E02 production scope).
- Preserved source classifications (never keyed): ZSB-F13 synthetic
  `<package-init>` init-callers (6), ZSB-F14 "signature nodes are not named
  types" classification (422 = 305 func + 117 method, count-reconciled with
  the keyed callables — ZSB-F14 emits no per-node list), ZSB-F14 anonymous
  structs (13, no package-level name).

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo` is a git work tree; the pinned mailbox commit
   `ca797b86661a501ec52a2206d69280186d3ec42c` exists (an explicit
   `--mailbox` argument is checked against the same rules).
2. If the checkout sits exactly at the mailbox commit, every frozen input
   path in the working tree must hash to its pin (refuses uncommitted
   tampering of a plain checkout).
3. Both frozen inputs are extracted from the mailbox commit's **blobs**
   (`git show <commit>:<path>`, never a mutable working tree) into a
   task-private `mktemp` scratch dir (removed on exit) and their SHA-256
   must equal the frozen pins; both must parse as JSON.
4. Structural integrity (from the frozen bytes only): canonical vs
   declaration field agreement, record-key rebuild from canonical identity
   (including the ZSB-F13 `#N` duplicate disambiguation suffix), full
   identity uniqueness inside every keyed section, and ZSB-F14 declared
   count reconciliation (`canonical_type_count`, `by_kind`,
   signature-node classification counts).

Stop conditions: any gate failure, a position disagreement between joined
producers, or a duplicate canonical declaration key ⇒ exit 1, no output
written or replaced.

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
- `source-check.sh` — verifies EVERY keyed declaration position (plus the
  unmatched record) against the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs and prints a
  representative func/method/interface/struct/alias/const/var table.
- `../../artifacts/ZSB-G01/declarations.json` — the lookup: `meta`,
  `counts`, `declarations` (keyed), `unmatched`, `classifications`.
- `../../artifacts/ZSB-G01/summary.json` — provenance + reconciliation
  counts (every input record accounted for exactly once; no silent drops;
  no duplicate keys).
- `../../receipts/ZSB-G01.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-G01
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." ca797b86661a501ec52a2206d69280186d3ec42c "$A" >/dev/null
./run.sh "$PWD/../../.." ca797b86661a501ec52a2206d69280186d3ec42c "$B" >/dev/null
cmp "$A/declarations.json" "$B/declarations.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
