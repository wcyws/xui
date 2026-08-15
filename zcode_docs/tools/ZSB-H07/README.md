# ZSB-H07 — Web static-call navigation bundle (exact identity join)

Pure mechanical join (python3 stdlib only, no JS/TS toolchain, no build, no
network) of the two accepted web navigation artifacts into ONE disposable
offline navigation bundle in which every direct static call declaration and
call site carries its exact module / C03 export / E12 exported-declaration /
E13 component / E14 hook / E15 route records:

| producer | records brought into the bundle |
|---|---|
| `ZSB-F10` (`call_graph.json`) | 122 declarations (25 `<module>` pseudo + 97 symbols), 60 local direct edges with 93 call-site occurrences, 11 external calls, 66 intrinsic calls, 8 dynamic calls, 2 indirect references, 217 JSX references |
| `ZSB-G07` (`web-navigation-bundle.json`) | 26 modules (25 join F10 files), 68 C03 local exports, 60 E12 exported declarations, 19 E13 components, 8 E14 hook definitions + 25 hook calls, 13 E15 route declarations + 1 route table, 217 E13 jsx sites, C03 external imports |

The bundle is navigation data only. External, intrinsic, dynamic, indirect
and JSX-only facts are preserved verbatim; no runtime reachability,
execution order, product semantics, dead-code, coverage, quality,
priority or currentness conclusion is drawn; nothing is inferred that the
producers did not already state.

## Identity and join rules

- Symbol identity `<web-relative module>::<name>` (F10 `key` == G07 C03
  `canonical_key` / E12 `key` / E13 `component_key` / E14 hook-definition
  `key`); normalized variant `web/<module>::<name>` (G07 `normalized_key`,
  E15 `linked_component_key`). Module identity: F10 `file` == G07
  `modules[].path` minus the exact `web/` prefix.
- **No join is ever made by name alone.** A joined symbol must additionally
  agree on the declaration line (hard stop). Call sites join only at the
  exact `(module, name, line, column)` identity: F10 external calls ↔ G07
  E14 hook calls (with G07 `resolved.package` == F10 `module`) and E15 route
  tables; F10 edge occurrences ↔ G07 `local_custom` hook calls (with F10
  `callee_key` == G07 `linked_definition_key` minus `web/`).
- Column anchors (recorded in every artifact's `meta.identity_model`): F10
  columns are 1-based starts of the TypeScript node — callee expression for
  calls (a property call anchors the receiver start), declaration node for
  declarations, opening `<` for JSX. G07 columns are 1-based identifier
  positions, so every joined JSX pair satisfies `G07 column == F10 column +
  1` (hard gate on all joined sites).
- A record with no exact counterpart keeps all producer facts in
  `web_calls.json` AND is listed under `unmatched.json` with a reason —
  nothing is dropped, nothing is guessed. Current frozen facts: 32/97
  symbol declarations joined (65 unmatched: 40 anonymous function
  expressions, container members, module locals); 10/11 external calls
  joined (`render` unmatched); 217/217 JSX references joined; 18/93 local
  call sites additionally carry an E14 hook-call join; 13/13 route elements
  resolve to E13 components and F10 declarations; 1 G07 module
  (`web/vite.config.ts`) has no F10 records.
- Reconciliation (hard gates): every F10 declared count re-verified
  (including the 178-call-site class split 93 local + 11 external + 66
  intrinsic + 8 dynamic), F10 per-declaration in/out edge counts re-derived,
  G07 identity-set uniqueness and module-path prefix checked.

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
4. Structural integrity (from the frozen bytes only): the F10 and G07 checks
   listed above (sections, declared-count reconciliation, key rebuild,
   identity uniqueness, G07 task/source-base identity).

Stop conditions: any gate failure, a joined-symbol line disagreement, a
JSX column-relation violation, an ambiguous site/identity join, or a
cross-producer classification disagreement at one site ⇒ exit 1, no output
written or replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array (module path / symbol key / site
`file+line+column` / route `module+line+path`), indent 2, trailing newline.
No timestamps, no host paths, no environment data, no runtime versions. Two
fresh isolated runs are byte-identical to each other and to the committed
artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, missing and unknown-mailbox inputs (exit 1, no output).
- `source-check.sh` — verifies EVERY recorded call/declaration/JSX position
  against the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs and prints a
  representative component / hook / route / utility / external / JSX table.
- `../../artifacts/ZSB-H07/web_calls.json` — the joined navigation bundle:
  `meta`, `modules`, `declarations`, `local_direct_calls`,
  `external_calls`, `intrinsic_calls`, `dynamic_calls`,
  `indirect_references`, `jsx_references`, `route_elements`.
- `../../artifacts/ZSB-H07/unmatched.json` — every record without an exact
  identity join, verbatim, with reasons.
- `../../artifacts/ZSB-H07/summary.json` — provenance + reconciliation
  counts (every input record accounted for exactly once; no silent drops;
  no duplicate identities).
- `../../receipts/ZSB-H07.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H07
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/web_calls.json" "$B/web_calls.json"
cmp "$A/unmatched.json" "$B/unmatched.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
