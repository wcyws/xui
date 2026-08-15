# ZSB-H04 — Go constant-use callable navigation (exact-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the three accepted frozen artifacts into ONE constant-use callable
navigation bundle, mapping every constant declaration and every use
position to the enclosing callable/type declaration of the ZSB-G01
canonical universe, plus a reverse per-callable index:

| producer | records brought into the bundle |
|---|---|
| `ZSB-G02` (`constants.json`) | 227 constant dossiers (219 package-level + 8 function-local, 110 typed / 117 untyped, 1 using `iota`) with 433 use sites and 166 unresolved-dynamic reference sites, all facts preserved verbatim |
| `ZSB-G02` (`unmatched.json`) | 213 producer-unmatched records (6 sections) preserved verbatim |
| `ZSB-G01` (`declarations.json`) | 836 canonical declarations (422 callables, 219 consts, 163 types, 32 vars) used as the exact-identity join target |

The bundle is navigation data only. No ownership, contract, provider,
consumer, layering, architecture, correctness or coverage conclusion is
drawn; nothing is inferred that the producers did not already state.

## Identity and join rules

- Constant declaration → ZSB-G01 const declaration on the exact tuple
  `package_path + receiver('') + name + kind='const'` AND exact position
  agreement (`file`, `line`, `column`); the ZSB-F13 record key carried by
  the ZSB-G01 entry must agree with the ZSB-G02 `f13_declaration_identity`
  canonical key.
- Enclosing/use-site/unresolved-site function → ZSB-G01 `func`/`method`
  declaration by canonical `package_path + receiver + name + kind` AND
  exact declaration position agreement. Two independent lookups (parsed
  identity tuple, and ZSB-F13 record key + position) must select the same
  ZSB-G01 entry.
- Typed-constant type identity (ZSB-F14 canonical `package_path.Name`)
  → the ZSB-G01 declaration carrying the same `zsb_f14` record key, with
  package/name and position agreement.
- **No join is ever made by name alone.** A ZSB-G02-joined identity that
  fails its ZSB-G01 lookup is a hard stop (inconsistent frozen inputs ⇒
  exit 1, no output).
- The package-level constants joined to ZSB-G01 const declarations must be
  exactly the ZSB-G01 const universe (bidirectional set equality, 219 =
  219, hard-gated at build time).
- Everything ZSB-G02 left unmatched stays unmatched with the producer
  reason copied verbatim: function-local constants (8), use sites outside
  every top-level function (23), unresolved sites outside every top-level
  function (8), type identities of predeclared/external types (8). Each
  ZSB-H04 join-unmatched record points at the mirroring producer-unmatched
  record; the join introduces **0** new unmatched records beyond the
  producer's own.
- Preserved verbatim, never rewritten: dynamic reference facts
  (`unresolved_dynamic`), scope classification (`package_level`/`local`)
  and all 213 producer unmatched records.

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
4. Structural integrity (from the frozen bytes only): constant-key rebuild
   from the declaration, per-constant `use_count` agreement, scope /
   enclosing-callable consistency, joined-flag consistency, callable-key
   parse round-trip, ZSB-G01 key rebuild, declared-count reconciliation,
   reverse-count equality with forward joined totals, and the
   const-universe set equality.

Stop conditions: any gate failure, a ZSB-G02-joined identity without an
exact ZSB-G01 counterpart, or a reverse/forward count disagreement ⇒
exit 1, no output written or replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array (producer arrays preserved in
producer order), indent 2, trailing newline. No timestamps, no host
paths, no environment data, no runtime versions. Two fresh isolated runs
are byte-identical to each other and to the committed artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, missing and unknown-mailbox inputs (exit 1, no output).
- `source-check.sh` — verifies EVERY recorded position (227 constant
  declarations, 433 use sites, 166 dynamic sites, 212 reverse callable
  declarations, 102 joined type declarations = 1140 positions) against
  the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs and prints a
  representative typed/untyped/iota/dynamic/reverse table.
- `../../artifacts/ZSB-H04/constant_uses.json` — the bundle: `meta`,
  `counts`, `constant_uses` (forward: one dossier per constant),
  `unresolved_dynamic` (preserved + callable join), `callables` (reverse:
  per-callable constant-use index).
- `../../artifacts/ZSB-H04/unmatched.json` — `preserved_producer_unmatched`
  (all 213 records verbatim) + `zsb_h04_join_unmatched` (47 mirrored
  dispositions, 0 new) + `mirror_reconciliation`.
- `../../artifacts/ZSB-H04/summary.json` — provenance + full
  reconciliation (every input record accounted for exactly once; forward
  and reverse counts).
- `../../receipts/ZSB-H04.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H04
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/constant_uses.json" "$B/constant_uses.json"
cmp "$A/unmatched.json" "$B/unmatched.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
