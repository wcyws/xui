# ZSB-H09 — Web props-flow navigation bundle (exact identity join)

Pure mechanical join (python3 stdlib only, no JS build/compilation, no
network) of the two accepted web navigation bundles into ONE props-flow
lookup (issue #531 frozen output contract):

| producer | records brought into the lookup |
|---|---|
| `ZSB-F12` (`props_index.json`) | 19 component prop definitions (25 prop fields), 76 local JSX attribute assignment sites, 102 intrinsic sites, 14 external sites, 0 unresolved-tag / 0 dynamic-tag sites |
| `ZSB-G07` (`web-navigation-bundle.json`) | 26 module records, 19 component identities, 217 JSX element records, C03 export records, B22 resolved import bindings, 13 route declarations |

The lookup is navigation data only. No requiredness, correctness, coverage,
ownership, contract, provider/consumer readiness or architecture conclusion
is drawn; nothing is inferred that the producers did not already state.

## Identity and join rules

- Site paths are web-relative (`web/` is the root), exactly as declared by
  ZSB-F12 and the ZSB-G07 web-relative fields; repo-relative identities are
  the ZSB-G07 normalized forms (`web/<path>`, `web/<module>::<name>`).
  Positions are 1-based line + 1-based UTF-8 character column.
- **No join is ever made by name alone**:
  - F12 component ↔ G07 module component on the exact shared
    `component_key` `<module>::<name>` with full identity agreement
    (module, name, kind, line, column, exported, returns_jsx,
    used_as_jsx_tag, JSX use counts).
  - F12 component ↔ G07 ZSB-C03 local export record on the same
    `component_key` with kind/line/module/name and
    `joined_b23_named_declaration` agreement.
  - F12 assignment site ↔ G07 JSX element record on the exact element
    position (file, element_line, element_column) with bucket, tag and
    shared-field agreement.
  - F12 local site import ↔ G07 ZSB-B22 resolved local binding on the exact
    (consumer module, canonical module, name); the binding's
    `canonical_export` must equal `web/` + component_key. `same_file`
    bindings have no import statement by construction.
  - route declarations join components on exact
    `linked_component_key == web/ + component_key`.
- Any identity disagreement, an unknown join target, or a duplicate key is a
  hard stop (inconsistent frozen inputs ⇒ exit 1, no output).
- A record with no exact counterpart is keyed standalone from its own
  source(s) AND listed verbatim under `unmatched` with evidence — nothing is
  dropped, nothing is guessed. Current frozen facts: 0 components without a
  G07/F12 counterpart; 0 sites without an element record; **2** components
  without a C03 local export record (`PhaseRow`, `StatCard` — recorded
  file-local by BOTH producers); **2** local sites with
  `prop_field_match=no_matching_field` (the React `key` attributes,
  preserved verbatim); **1** external tag base name without a C03 external
  import (`ApiClientContext.Provider`, a local context's member tag).
- Preserved classes (never interpreted): spread (0), dynamic (0),
  unresolved (0), shorthand (2, intrinsic `aria-hidden`), and every other
  `assignment_kind` is carried verbatim. Requiredness/correctness is never
  inferred; `optional` flags are producer facts preserved verbatim.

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
4. Structural integrity (from the frozen bytes only): section presence,
   `component_key`/site-key rebuild from identity, position uniqueness,
   declared-count reconciliation against `meta.counts`, and the ZSB-F12
   reconciliation checks must all be `equal: true`.

Cross-base fact verified before any join: the ZSB-F12 producer source base
`147231777d3e84e2519df8f27f4166bd506cc8be` is an ancestor of the frozen
read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb` and their
diff touches no production Go or Web files, so every recorded position
resolves identically at `64499df` (proven for 100% of recorded positions by
`source-check.sh`).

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
- `source-check.sh` — verifies EVERY recorded position (component
  declarations, prop fields, props types, all 192 attribute sites incl. the
  shorthand class, all 217 element records, all 13 route declarations)
  against the frozen read-only source base `64499df` git blobs and prints a
  representative direct/shorthand/spread/intrinsic/unresolved table.
- `../../artifacts/ZSB-H09/web_props.json` — the joined lookup: `meta`,
  `counts`, `components`, `assignment_sites`, `intrinsic_sites`,
  `external_sites`, `unresolved_tag_sites`, `dynamic_tag_sites`,
  `classifications`.
- `../../artifacts/ZSB-H09/unmatched.json` — every explicit unmatched /
  preserved-verbatim section with evidence.
- `../../artifacts/ZSB-H09/summary.json` — provenance + reconciliation
  counts (every input record accounted for exactly once; no silent drops;
  no duplicate keys).
- `../../receipts/ZSB-H09.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H09
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/web_props.json" "$B/web_props.json"
cmp "$A/unmatched.json" "$B/unmatched.json"
cmp "$A/summary.json"  "$B/summary.json"
rm -rf "$A" "$B"
```
