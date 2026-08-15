# ZSB-H05 — Go interface method signature navigation (exact-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the four accepted navigation bundles into ONE interface-method navigation
bundle:

| producer | records brought into the join |
|---|---|
| `ZSB-G03` (`interfaces.json`) | 27 interface pair records (26 production + 1 test-only `testingT`), 126 satisfaction pairs (63 production + 63 test-only context) |
| `ZSB-G03` (`test_only.json`) | 63 test-only satisfaction pair items carrying the ZSB-F14 `required` (interface side) and `provided` (type side) method identities verbatim |
| `ZSB-F06` (`callables.json`) | 422 callable identities with full signatures (117 methods — 73 pointer / 44 value receiver form, 7 generic receivers — plus 305 funcs, accounted out of method scope) |
| `ZSB-G01` (`declarations.json`) | 836 keyed declarations; 27 interface declarations, 117 method declarations and 64 pair type-side declarations are joined by exact identity |

The bundle is navigation data only. No substitutability, satisfaction,
completeness, coverage, ownership or architecture conclusion is drawn;
satisfaction pairs are ZSB-G03 facts restated with joined identities,
nothing more.

## Outputs

- `interfaces.json` — 27 interface records keyed by the ZSB-G03/F14 canonical
  key `package_path.Name`: the declaration joined to the ZSB-G01 declaration
  on EXACT identity (`package_path||name|interface|file:line:column`),
  per-interface method counts (explicit/expanded/embedded) preserved
  verbatim from ZSB-F14, and every satisfaction pair with its type side.
- `methods.json` — 117 method records keyed by the ZSB-G01 canonical key
  `package_path|receiver|name|method|file:line:column`: the full ZSB-F06
  signature facts (signature, params, results, variadic, exported,
  receiver name/type/form/type-params), the receiver-type ZSB-G01
  declaration, and the interface links derived mechanically from
  satisfaction pairs whose type side equals the receiver identity.
- `unmatched.json` — every non-joined or excluded identity, explicitly.
- `summary.json` — provenance + full input/output reconciliation.

## Identity and join rules

- Interface join: a ZSB-G03 interface record joins a ZSB-G01 declaration
  only on exact identity — `package_path` + `name` AND exact
  file/line/column agreement. A position disagreement at equal
  package+name is a hard stop (inconsistent frozen inputs ⇒ exit 1, no
  output). Current frozen facts: 27/27 joined, 0 disagreements.
- Method join: a ZSB-F06 record joins a ZSB-G01 declaration only on the
  full seven-field canonical identity (package, receiver, name, kind,
  file, line, column). Current frozen facts: 117/117 methods and 305/305
  funcs join exactly (funcs are then classified out of method scope,
  never keyed in methods.json); 0 misses.
- Satisfaction pair type side: resolves to a ZSB-G01 declaration only on
  exact (`package_path`, `name`) identity among declarations with an empty
  receiver. Zero candidates = explicit unmatched record; more than one
  candidate = hard stop. Current frozen facts: 64 resolved (31 interface,
  29 struct, 4 basic kind), 62 unresolved — every unresolved side is a
  test-only-context type declared in a `*_test.go` file, recorded with the
  verbatim ZSB-G03 test-only declaration position.
- Interface-side method identities exist in the frozen inputs ONLY for
  test-only-context pairs (ZSB-F14 implemented_by items inside
  `ZSB-G03/test_only.json`); they are preserved verbatim
  (`required_methods_interface_side` / `provided_methods_type_side`) and
  NEVER inferred: all 63 production-context pairs are listed explicitly
  under `unmatched.json` as having no interface-side method identity list
  in any frozen input (counts only).
- Interface links: a method links to a satisfaction pair only when the
  pair type-side identity equals the method (`package_path`, `receiver`)
  identity. Current frozen facts: 38 methods carry 83 links; 79 methods
  have no link and are listed explicitly.
- No name-only joins, no fallbacks, no drops: every input record is
  accounted for exactly once in `summary.json` reconciliation.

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
   must equal the frozen pins; all must parse as JSON.
4. Structural integrity (from the frozen bytes only): task ids, section
   presence, record-key rebuilds (ZSB-G03 symbol/canonical and pair keys,
   ZSB-F06 `pkg.(Recv).Name` keys incl. the pointer `(*Recv)` form,
   ZSB-G01 canonical keys), per-interface pair-count agreement, pair
   universe reconciliation with `counts.pairs_total`, declared-count
   reconciliation and full-identity uniqueness.

Stop conditions: any gate failure, a position disagreement between joined
producers, an ambiguous (multi-candidate) exact identity, or a duplicate
canonical key ⇒ exit 1, no output written or replaced.

## Cross-base fact (verified live before the join; recorded in every meta)

`147231777d3e84e2519df8f27f4166bd506cc8be` (ZSB-F06/ZSB-G03 producer
source base) is an ancestor of the read-only source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb`, and their diff touches only
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md` — no production Go or frozen Web file — so
every producer-recorded position resolves identically at the ZSB-H05
source base (proven for 100% of recorded positions by `source-check.sh`).

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh isolated runs are byte-identical to each other and to the committed
artifacts (also proven from a plain `git clone --no-local` checkout).

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk,
  committed-tampered, missing and unknown-mailbox inputs (exit 1, no
  output).
- `source-check.sh` — verifies the cross-base fact and EVERY recorded
  position (interface declarations, resolved type sides, receiver-type
  declarations, method declarations with pointer/value/generic receiver
  line-shape checks, test-only `*_test.go` type declarations, func
  positions) against the frozen source base `64499df` git blobs, and
  prints a representative table (embedded interface, pointer/value/
  generic receiver methods, interface-valued type side, test-only
  interface, test-only fake type side).
- `../../artifacts/ZSB-H05/{interfaces,methods,unmatched,summary}.json` —
  the navigation bundle.
- `../../receipts/ZSB-H05.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H05
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh <repo-with-64499df> 64499dfa7abd49c73d9ecd6303c161071d4614cb \
    "$PWD/../../artifacts/ZSB-H05"         # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
for f in interfaces.json methods.json unmatched.json summary.json; do
  cmp "$A/$f" "$B/$f" && cmp "$A/$f" "../../artifacts/ZSB-H05/$f"
done
rm -rf "$A" "$B"
```
