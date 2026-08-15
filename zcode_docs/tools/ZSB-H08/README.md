# ZSB-H08 — Web async-surface navigation bundle (exact identity attachment)

Pure mechanical join (python3 stdlib only, no JS build or compilation, no
network) of the two accepted frozen bundles into ONE navigation bundle that
attaches every ZSB-F11 Promise/timer/async fact to exact modules, exports,
components, hooks and routes using stable source identities:

| producer | records brought into the bundle |
|---|---|
| `ZSB-F11` (`async_surface.json`) | 32 emitted facts (9 async callables, 7 await expressions, 1 promise op, 14 promise type references, 1 timer) plus its 4 exclusion sections (all empty in the frozen input) preserved verbatim |
| `ZSB-G07` (`web-navigation-bundle.json`) | module identities (ZSB-B21), export identities (ZSB-C03), component identities (ZSB-E13), hook definition/call identities (ZSB-E14), type identities (ZSB-E12), route identities (ZSB-E15), and every G07 `unmatched` section preserved verbatim |

The bundle is navigation data only. No behavior, latency, ordering, retry,
leak, ownership, architecture, correctness, coverage, quality, priority or
currentness conclusion is drawn; nothing is inferred that the producers did
not already state.

## Identity and attachment rules

- module: a ZSB-F11 web-relative module `src/...` joins the ZSB-G07 module
  `web/src/...` by the exact `web/` prefix rule declared by ZSB-G07 (26
  modules; 4 carry async facts). The F11-declared input hash for every
  fact-bearing module must equal the G07 `module_facts.sha256` and the G07
  `shared_web_tree` hash (cross-input gate precondition).
- export / hook_definition / component / type: the F11 `enclosing.name`
  joins a same-module G07 named identity only on exact (module, name);
  at most one identity of each kind may match per module (more than one is
  a hard stop).
- qualified container: when the enclosing name itself has no same-module
  identity and the F11 qualified name is `Container.name` (e.g.
  `MockApiClient.getDashboardSummary`), the exact `Container` string
  prefix joins a same-module G07 named identity.
- hook_call: an F11 async callable with `argument_of='<hook>'` (the two
  `useAsync` arrows) joins the unique G07 hook call with the same
  (module, call_name, enclosing name); the call's own
  `linked_definition_key` (`web/src/hooks/useAsync.ts::useAsync`) is
  preserved verbatim inside the attachment.
- position_line_export: a module-level F11 fact joins the unique
  same-module G07 export declared at the exact same (module, line)
  (`src/hooks/useAsync.ts:17:54` -> `type_alias AsyncFetcher`).
- enclosing_async_callable: an F11 await joins the unique F11 async
  callable with the same (module, enclosing name) — 7/7.
- same_line_facts: exact (module, line) equality across F11 fact families
  (positions only, no semantics; e.g. the `new Promise` and `setTimeout`
  facts share line 39, each async method shares its line with its
  `Promise<...>` return-type reference).
- **No join is ever made by name across modules, by fuzzy matching, or by
  transitive consumer chains.** Facts whose enclosing symbol has no
  same-module G07 identity keep ONLY the module attachment and are listed
  verbatim under `unmatched` with evidence — nothing is dropped, nothing
  is guessed. Current frozen facts: the two line-39 facts inside the
  local (unexported) `delay` arrow; the 7 awaited callees `delay(...)`
  also resolve to no G07 named identity and are recorded as unknowns.
- Components (19 identities) and routes (13 identities) exist only in
  modules without F11 async facts, so 0 facts attach to a component or
  route identity; this is recorded explicitly, never padded, and the 13
  route identities are preserved verbatim for navigation.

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
4. Structural integrity (from the frozen bytes only): F11 section/count/key
   reconciliation (including every `*_by_kind` bucket and
   `meta.input_files` coverage of every record module), G07 module
   uniqueness and required sections, F11-module -> G07-module reachability
   by the `web/` prefix rule, and F11-input-hash == G07
   module/shared-tree hash agreement on overlap.

Stop conditions: any gate failure, an ambiguous (more-than-one) identity
match, or a duplicate F11 record key ⇒ exit 1, no output written or
replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every fact/evidence array (F11 record key, then
canonical JSON), producer-preserved arrays kept in their frozen input
order, indent 2, trailing newline. No timestamps, no host paths, no
environment data, no runtime versions. Two fresh isolated runs are
byte-identical to each other and to the committed artifacts.

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, missing and unknown-mailbox inputs (exit 1, no output).
- `source-check.sh` — verifies EVERY fact position and every attached
  G07 identity position against the frozen read-only source base
  `64499dfa7abd49c73d9ecd6303c161071d4614cb` git blobs (plus module-hash,
  local-lookalike and token-census reconciliation) and prints a
  representative per-family table.
- `../../artifacts/ZSB-H08/web_async.json` — the bundle: `meta`,
  `counts`, `modules_with_async_facts`, `facts` (5 families, producer
  records verbatim + attachments), `hooks_crossed_by_async_facts`,
  `routes`.
- `../../artifacts/ZSB-H08/unmatched.json` — module-only facts with
  evidence, unknown awaited callees, F11 exclusion sections and every G07
  unmatched section preserved verbatim.
- `../../artifacts/ZSB-H08/summary.json` — provenance + reconciliation
  counts (every input record and exclusion accounted for exactly once).
- `../../receipts/ZSB-H08.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H08
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/web_async.json" "$B/web_async.json"
cmp "$A/unmatched.json" "$B/unmatched.json"
cmp "$A/summary.json"   "$B/summary.json"
rm -rf "$A" "$B"
```
