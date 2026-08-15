# ZSB-H07 receipt — Web static-call navigation bundle (exact identity join)

- **Issue:** wcyws/xui #535 (ZSB-H07) — Web static-call navigation bundle
- **Task ID:** `ZSB-H07`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H07-web-static-calls`
- **Worktree:** `/work/zcode-wt/ZSB-H07`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F10 and ZSB-G07 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One disposable offline navigation bundle in which every direct static call
declaration and call site from the accepted ZSB-F10 TypeScript call graph
carries its exact ZSB-G07 module / C03 export / E12 exported-declaration /
E13 component / E14 hook / E15 route records. Pure mechanical join of
frozen producer facts (python3 stdlib only, no JS/TS toolchain, no build) —
external, intrinsic, dynamic, indirect and JSX-only facts preserved
verbatim; no runtime reachability, product semantics, dead-code, coverage,
quality or currentness conclusion drawn.

## Frozen inputs (gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F10 | `zcode_docs/artifacts/ZSB-F10/call_graph.json` | `71d486ce4b975b56d6ac951f3731c71f073f5053caa7c2a7e22ba74cd19c3281` |
| ZSB-G07 | `zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json` | `9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1` |

Producer-declared provenance (recorded in every output `meta.inputs`):
ZSB-F10 generator source base `147231777d3e84e2519df8f27f4166bd506cc8be`,
mailbox base `3ec596f1…`; ZSB-G07 generator `zcode_docs/tools/ZSB-G07`,
declared source base `64499dfa…` (== the frozen read-only source base),
mailbox base `ca797b86…`.

Cross-base fact re-verified before the join:
`git -C /work/xui merge-base --is-ancestor 1472317 64499df` → OK, and
`git -C /work/xui diff --name-only 1472317 64499df` lists ONLY
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md` — no production Go files, no `web/` files
(`git diff --stat 1472317 64499df -- web/` empty), so F10 web positions
resolve identically at `64499df`.

## Fixed rules (mechanical; no name-only joins)

- Symbol identity `<web-relative module>::<name>` (F10 `key` == G07 C03
  `canonical_key` / E12 `key` / E13 `component_key` / E14 definition
  `key`), normalized variant `web/<module>::<name>` (G07 `normalized_key`,
  E15 `linked_component_key`); module identity = F10 `file` == G07
  `modules[].path` minus the exact `web/` prefix.
- A joined symbol must agree on the declaration line (hard stop on
  disagreement). Call sites join ONLY at the exact
  `(module, name, line, column)`: F10 external calls ↔ G07 E14 hook calls
  (G07 `resolved.package` == F10 `module`) / E15 route tables; F10 edge
  occurrences ↔ G07 `local_custom` hook calls (F10 `callee_key` == G07
  `linked_definition_key` minus `web/`). JSX sites join on exact
  `(file, line, tag)` with the verified relation `G07 column == F10 column
  + 1` (F10 anchors the opening `<`; G07 the tag identifier) enforced as a
  hard gate on all 217 joined sites.
- Unjoined records keep every producer fact AND are listed verbatim under
  `unmatched.json` with a reason; nothing dropped, nothing guessed.

## Reconciliation results (summary.json, all gates PASS)

- F10 declared counts re-verified for every section; call-site classes sum:
  93 local direct + 11 external + 66 intrinsic + 8 dynamic == 178 ==
  `call_sites_total`; per-declaration in/out edge counts re-derived (60/60).
- Declarations: 122 = 25 `<module>` pseudo (all with G07 module identity) +
  97 symbols, of which 32 join a G07 identity (line agreement) and 65 stay
  unmatched (40 anonymous function expressions, container members of
  `ApiClient`/`TaskObserver`/`MockApiClient`, module locals like
  `nowIso`/`findRunningTaskForNode`).
- External calls: 7 exact E14 hook-call site joins + 1 E15 route-table site
  join (`createBrowserRouter` at `src/App.tsx:10:16`) + 10 C03
  `(module, name)` import joins; 1 unmatched (`render`,
  `web/src/main.tsx:11:1`, property call on the `createRoot` result).
- Local direct sites: 18/93 carry an E14 `local_custom` hook-call join at
  the identical site (all `linked_definition_key` checks pass).
- JSX: 217/217 joined — 53 local + 10 external + 154 intrinsic G07 site
  classes; column relation verified on every joined pair.
- Route elements: 13/13 E15 route declarations resolve to E13 components,
  F10 declarations and C03 exports (`all_linked_components_resolve…` true).
- Modules: 25 F10 files == 25 G07 modules; 1 G07 module without F10
  records (`web/vite.config.ts`, outside the F10 `src/` scope).

## Verification evidence (commands run in the worktree)

```sh
git -C /work/zcode-wt/ZSB-H07 rev-parse HEAD        # bb32a11bc4c29a29c67a3d7b8e388519db60f804
cd /work/zcode-wt/ZSB-H07/zcode_docs/tools/ZSB-H07
./run.sh                       # regenerates committed artifacts (hashes below)
./gate-test.sh                 # 4/4 PASS: tampered-on-disk, committed-tampered,
                               # missing input, unknown mailbox -> exit 1, no output
./source-check.sh              # SOURCE-CHECK PASS: 25 files from 64499df blobs;
                               # 122 declarations + 93+11+66+8+2 sites + 217 JSX
                               # + 13 routes verified; forms: 104 exact-column
                               # identifiers, 9 'new' keywords, 67 property/chain
                               # forms, 217 JSX tag offsets, 0 failures
A=$(mktemp -d); B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/web_calls.json"  "$B/web_calls.json"   # byte-identical
cmp "$A/unmatched.json"  "$B/unmatched.json"   # byte-identical
cmp "$A/summary.json"    "$B/summary.json"     # byte-identical
# ... and each cmp'd equal to the committed artifact bytes (run1==run2==committed)
```

## Committed outputs (allowlist paths only)

| path | sha256 |
|---|---|
| `zcode_docs/artifacts/ZSB-H07/web_calls.json` | `45130008b3cd1b0c727b5b918a307d002a6b01e0c9601d4fab5d90c8d75717c9` |
| `zcode_docs/artifacts/ZSB-H07/unmatched.json` | `34487d8b876c231202c73b4087e6e29e232951724dd47257ce8f2d5fae2aaa44` |
| `zcode_docs/artifacts/ZSB-H07/summary.json` | `8fcddece53af3a3f4ab395806bcd0899334cc95e769e2b895a9fe7f8943a8e34` |

Tools: `zcode_docs/tools/ZSB-H07/{README.md,join.py,run.sh,gate-test.sh,source-check.sh}`.

Representative source-check rows (from `./source-check.sh`):
component `src/App.tsx::App` (32:1, g07 sections c03+e12+e13); hook
`src/hooks/useAsync.ts::useAsync` (24:1, c03+e12+e14) with its joined call
site `src/hooks/useApiData.ts:18:10` (`linked_definition_key
web/src/hooks/useAsync.ts::useAsync`); route `/` →
`web/src/AppShell.tsx::AppShell` with the F10 JSX site `src/App.tsx:13:14`;
utility `src/api/mockApiClient.ts::nowIso` (60:7, module-only);
external `createBrowserRouter` (`src/App.tsx:10:16`, E15 route-table join);
JSX `<AppShell>` (F10 col 14 == G07 col 15 − 1).

No product code, `main`, `docs/**`, `.github/**`, other task directories or
Codex assets were touched. Nothing was pushed; no PR was opened.
