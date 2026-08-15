# ZSB-H08 receipt — Web async-surface navigation bundle

- **Issue:** wcyws/xui #532 (ZSB-H08) — Web async-surface navigation bundle
- **Task ID:** `ZSB-H08`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H08-web-async-surface`
- **Worktree:** `/work/zcode-wt/ZSB-H08`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F11 and ZSB-G07 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline navigation bundle that attaches every ZSB-F11 Promise/timer/
async fact to exact modules, exports, components, hooks and routes using
stable source identities taken from ZSB-G07, with lookalikes and unknowns
preserved. Pure mechanical join of frozen producer facts (python3 stdlib
only, no JS build or compilation) — no behavior, latency, ordering, retry,
leak, ownership, architecture, correctness, coverage, quality, priority or
currentness conclusion is drawn.

## Frozen inputs (both gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F11 | `zcode_docs/artifacts/ZSB-F11/async_surface.json` | `450a040b6799b3da2a7be7bad94f0f09bfc70336de102bb71b14954e93509234` |
| ZSB-G07 | `zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json` | `9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1` |

Cross-base fact re-verified before emission:
`git merge-base --is-ancestor 147231777d3e84e2519df8f27f4166bd506cc8be
64499dfa7abd49c73d9ecd6303c161071d4614cb` exits 0, and
`git diff --name-only 1472317 64499df` lists only
`docs/core/STATUS.md`, `docs/user/SUPERVISOR_REMINDER.md`,
`docs/user/USER_DIALOGUE.md` — no production Go or Web files — so every
ZSB-F11 position resolves identically at the ZSB-H08 read-only source base
(proven for 100% of the 32 facts below). Cross-input hash agreement also
verified by the gate: every ZSB-F11 `meta.input_files` hash equals the
ZSB-G07 `shared_web_tree` and `module_facts` hashes on overlap.

## Fixed rules (mechanical; exact identities only)

- module: F11 `src/...` == G07 `web/src/...` by the exact `web/` prefix
  rule declared by ZSB-G07; F11 input hash must equal G07 `module_facts`
  hash for every fact-bearing module.
- export / hook_definition / component / type: exact (module, name) on the
  F11 `enclosing.name`; container fallback on the exact `Container.` prefix
  of an F11 qualified name (e.g. `MockApiClient.getDashboardSummary`);
  more-than-one match of a kind in a module = hard stop (none occurred).
- hook_call: F11 `argument_of` == the unique G07 hook call with the same
  (module, call_name, enclosing name); the call's verbatim
  `linked_definition_key` (`web/src/hooks/useAsync.ts::useAsync`) is
  preserved inside the attachment.
- position_line_export: module-level fact == the unique same-module G07
  export at the exact same (module, line).
- enclosing_async_callable: await == the unique F11 async callable of the
  same (module, enclosing name).
- same_line_facts: exact (module, line) equality across F11 families;
  positions only, no semantics.
- No name-only cross-module joins, no fuzzy matching, no transitive
  consumer chains. Unjoined symbols stay module-only and are listed under
  `unmatched` with evidence; never a drop, never a guess.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H08/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-H08/web_async.json`
    sha256 `35f2a6b3e5721d0293c40ac8a9163799df7d082970a9e375d923e9f9ced6c31e`
  - `zcode_docs/artifacts/ZSB-H08/unmatched.json`
    sha256 `5016eefcb2fb50012f631663269b79b043a0f485b2e6eea8a4400f5bb21fe8ba`
  - `zcode_docs/artifacts/ZSB-H08/summary.json`
    sha256 `7674194e99f26acb45ed4c637e7db5c9e3dc054d1390dc2d87997d2d7c819973`

## Result facts (joined from the frozen inputs)

- F11 facts attached: **32/32** (async_callables 9, awaits 7, promise_ops
  1, promise_type_references 14, timers 1); every record carried verbatim
  with its attachments; every F11 exclusion section reconciled
  (lookalike_exclusions 0, local_lookalike_declarations 0,
  unresolved_facts 0, diagnostics 0 — preserved verbatim).
- identity attachments by kind: module **32**; type **29** (7 async
  methods + 7 awaits -> E12 class `MockApiClient`, 6 interface
  method-signature references -> E12/C03 `ApiClient`, 7 mock-method
  references -> E12 `MockApiClient`, 2 arrows -> E12 `useNode`/
  `useXrayConfig`); export **8** (2 arrows -> C03 `useNode`/
  `useXrayConfig`, 6 interface references -> C03 `ApiClient`);
  hook_definition **2** (`useNode`, `useXrayConfig`); hook_call **2**
  (`useAsync` at useApiData.ts:28/:42 with linked definition
  `web/src/hooks/useAsync.ts::useAsync`); position_line_export **1**
  (`useAsync.ts:17:54` -> `type_alias AsyncFetcher`);
  enclosing_async_callable **7**; same_line_facts on **16** facts;
  component **0**; route **0**.
- modules with async facts: **4** (`web/src/api/ApiClient.ts`,
  `web/src/api/mockApiClient.ts`, `web/src/hooks/useApiData.ts`,
  `web/src/hooks/useAsync.ts`); each blob hash at `64499df` equals the
  F11 input hash and the G07 `module_facts` hash.
- unmatched / unknowns (listed explicitly with evidence in
  `unmatched.json`):
  - module-only facts: **2** — `src/api/mockApiClient.ts:39:31:new` and
    `src/api/mockApiClient.ts:39:62:setTimeout` (enclosing local arrow
    `delay` is not a G07 export/hook/component/type; only the exact
    module identity joins; preserved verbatim)
  - unknown awaited callees: **7** — every `await delay(...)` callee
    identifier `delay` resolves to no G07 named identity in its module
  - G07 unmatched sections preserved verbatim (b22_dangling_edges 1,
    b22_package_bindings_without_c03_record 2,
    b23_default_export_without_c03_record 1, e12_external_references 21,
    e13_components_not_exported 2, e15_dynamic_facts 3,
    e16_css_classes_without_literal_consumer 17, e16_dynamic_expressions
    7, e16_template_glued_fragments 6, e16_unmatched_literal_tokens 9,
    e16_conditional_branch_sites 2, e12_declarations_not_exported 2,
    e12_dynamic_facts 1, e14_external_package_use_calls 1, and the
    non-list `css_file_outside_b21_universe` note)
- routes: the 13 G07 route identities are preserved verbatim in
  `web_async.json` for navigation; **0** async facts attach to a route or
  component identity (all 19 component identities and all 13 route
  identities live in modules without F11 async facts; no transitive
  consumer-chain join is performed by rule) — recorded explicitly in
  `summary.json.identity_attachment_notes`, never padded.

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H08/source-check.sh` fetches each referenced file
once from the `64499df` git blobs and verifies:

- all **32 fact positions** (await keyword at the recorded column for the
  7 awaits; callee name for the timer; `new Promise` for the promise op;
  the exact verbatim type text for the 14 promise type references; the
  `async` modifier in the declaration header carrying the recorded name
  for the 7 methods and at the column for the 2 anonymous arrows),
- all **49 attached identity positions** (export/hook-definition/hook-call/
  position-line-export/type names at their recorded module:line),
- **32 module blob hash checks** (source-base blob sha256 == the
  F11/G07-recorded hash),
- **0 local lookalike declarations** under `web/src` at `64499df`
  (reconciles the empty F11 `local_lookalike_declarations` /
  `lookalike_exclusions`),
- token census in the fact-bearing modules (comment lines excluded):
  `async`=9/9, `await`=7/7, `new Promise`=1/1, timer calls=1/1 — all
  MATCH the F11 family counts.

Result: **4 files fetched, 32 fact positions, 49 identity positions, 32
hash checks, 0 failures, 0 lookalikes, census 4/4 MATCH — SOURCE-CHECK
PASS**. Representative entries (first per family in sorted key order):

| family | fact key (abridged) | joined identities | source line at `64499df` |
|---|---|---|---|
| async_callables | `src/api/mockApiClient.ts:145:3:method` | type `MockApiClient` | `async getDashboardSummary(): Promise<Result<DashboardSummary>> {` |
| awaits | `src/api/mockApiClient.ts:146:5` | enclosing_async_callable + type | `await delay(READ_LATENCY_MS);` |
| promise_ops | `src/api/mockApiClient.ts:39:31:new` | module-only (unmatched, evidence) | `const delay = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));` |
| promise_type_references | `src/api/ApiClient.ts:38:26` | export + type `ApiClient` | `getDashboardSummary(): Promise<Result<DashboardSummary>>;` |
| timers | `src/api/mockApiClient.ts:39:62:setTimeout` | module-only (unmatched, evidence) | same line 39 |

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, `async_callables[0].module` byte-modified | exit 1, `GATE FAIL: working-tree input … hashes to …, pinned 450a040b…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/async_surface.json` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified; no fixed/global
scratch paths are created or removed.

## Determinism / byte-identical proof

| run | `web_async.json` / `unmatched.json` / `summary.json` sha-256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `35f2a6b3…6c31e` / `5016eefc…8ba` / `7674194e…973` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = the clone) | identical (`cmp` PASS — proves the documented commands work from a plain clone, not just this worktree) |
| committed artifacts | `35f2a6b3…6c31e` / `5016eefc…8ba` / `7674194e…973` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed, and hash-identical to the pins on
disk and as `bb32a11` blobs; every F11 fact module reached a G07 module
identity with agreeing hashes; every identity join was exact (no ambiguous
name matches, no duplicate keys arose) — so no blocker was hit and every
artifact was written. Had any gate failed, `join.py` exits 1 and writes
nothing (proven by the four negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H08/README.md
zcode_docs/tools/ZSB-H08/gate-test.sh
zcode_docs/tools/ZSB-H08/join.py
zcode_docs/tools/ZSB-H08/run.sh
zcode_docs/tools/ZSB-H08/source-check.sh
zcode_docs/artifacts/ZSB-H08/web_async.json
zcode_docs/artifacts/ZSB-H08/unmatched.json
zcode_docs/artifacts/ZSB-H08/summary.json
zcode_docs/receipts/ZSB-H08.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H08/web_async.json  > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H08/unmatched.json  > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H08/summary.json    > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H08/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H08/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H08/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H08/source-check.sh   # 32/32 facts + 49 identities verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the bundle states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
