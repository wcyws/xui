# ZSB-H01 — Go callable signature navigation (exact canonical-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the two accepted navigation bundles into ONE callable-signature lookup keyed
by the ZSB-G01 canonical key
`package_path | receiver | name | kind | file:line:column`:

| producer | records brought into the lookup |
|---|---|
| `ZSB-F06` (`callables.json`) | 422 production callable signature records (305 `func`, 117 `method`) with structured params/results/type params/receiver/variadic/exported facts |
| `ZSB-G01` (`declarations.json`) | the callable subset (canonical kind `func`/`method`) of the 836 keyed declarations, with declaration classifications and navigation facts |

The lookup is navigation data only. No API quality, compatibility, ownership,
contract, provider, consumer, layering, architecture, correctness or
coverage conclusion is drawn; nothing is inferred that the producers did not
already state.

## Identity and join rules

- Canonical key: `package_path|receiver|name|kind|file:line:column`
  (Go token positions; 1-based line and byte column of the declared name) —
  the ZSB-G01 key style, rebuilt independently from the ZSB-F06 flattened
  identity fields.
- **No join is ever made by name alone**: a ZSB-F06 callable joins a ZSB-G01
  declaration only on exact canonical identity — `package_path` +
  `receiver` + `name` + `kind` AND exact position agreement (`file`, `line`,
  `column`).
- Same `package_path`+`receiver`+`name`+`kind` with a differing position is a
  hard stop (inconsistent frozen inputs ⇒ exit 1, no output). A duplicate
  canonical key is a hard stop.
- An input record with no exact counterpart on the other side is keyed
  standalone from its single source AND listed verbatim under `unmatched`
  with evidence — nothing is dropped, nothing is guessed. A ZSB-G01-only
  callable entry carries `signature=null` (signature facts are never
  invented). Current frozen facts: 422 joined, 0 unmatched on either side.
- ZSB-G01 non-callable declarations (414: const/var and the fine-grained
  type kinds) are outside the callable universe by construction (ZSB-F06
  indexes production func/method declarations only): never keyed, never
  called unmatched, and accounted verbatim under
  `out_of_scope_by_construction` in unmatched.json so no input record is
  silently dropped.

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
4. Structural integrity (from the frozen bytes only): identity field
   validation, ZSB-F06 record-key rebuild from its documented canonical key
   model (`pkg.Symbol` / `pkg.(T).Method` / `pkg.(*T).Method`), full-identity
   uniqueness, ZSB-F06 `callable_count` reconciliation, ZSB-G01 canonical
   key rebuild, and ZSB-G01 `counts` reconciliation (`declarations_keyed`,
   `by_kind`, `by_source`, unmatched counts).

Stop conditions: any gate failure, a position disagreement between the two
inputs, or a duplicate canonical key ⇒ exit 1, no output written or replaced.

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
- `source-check.sh` — verifies EVERY position referenced by the artifacts
  (keyed + unmatched + out-of-scope = 836) and every keyed declaration
  shape (func/method form, pointer/value receiver, generic brackets,
  variadic parameter span) against the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs, and prints a
  representative table covering funcs, value receivers, pointer receivers,
  generics, variadics and unnamed result fields.
- `../../artifacts/ZSB-H01/callable_signatures.json` — the lookup: `meta`,
  `counts`, `callable_signatures` (keyed: canonical identity + position +
  structured signature + preserved ZSB-G01 declaration facts).
- `../../artifacts/ZSB-H01/unmatched.json` — explicit unmatched records
  plus the out-of-scope-by-construction ZSB-G01 non-callable declarations.
- `../../artifacts/ZSB-H01/summary.json` — provenance + reconciliation
  counts (every input record accounted for exactly once; no silent drops;
  no duplicate keys).
- `../../receipts/ZSB-H01.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H01
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position + shape source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/callable_signatures.json" "$B/callable_signatures.json"
cmp "$A/unmatched.json" "$B/unmatched.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
