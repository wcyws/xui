# ZSB-H09 receipt — Web props-flow navigation bundle (exact identity join)

- **Issue:** wcyws/xui #531 (ZSB-H09) — Web props-flow navigation bundle
- **Task ID:** `ZSB-H09`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-H09-web-props-flow`
- **Worktree:** `/work/zcode-wt/ZSB-H09`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):** `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
- **Read-only source base (frozen contract):** `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** accepted ZSB-F12 and ZSB-G07 artifacts (both present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline props-flow navigation lookup joining component prop definitions
and JSX attribute assignments to exact component / module / export / route
records, across the two accepted web navigation bundles. Pure mechanical
join of frozen producer facts (python3 stdlib only, no JS build/compilation)
— no requiredness, correctness, coverage, ownership, contract,
provider/consumer readiness or architecture conclusion is drawn.

## Frozen inputs (both gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-F12 | `zcode_docs/artifacts/ZSB-F12/props_index.json` | `f2e46f985591a434048d3c37eecf90508e9b954085abf9393883ec9d579308d2` |
| ZSB-G07 | `zcode_docs/artifacts/ZSB-G07/web-navigation-bundle.json` | `9eb3971d6d74797b92987c22c6a9a97db47116868dbc102d9699f0798499dde1` |

Producer-declared provenance (recorded verbatim in all outputs'
`meta.inputs`): ZSB-F12 producer source base
`147231777d3e84e2519df8f27f4166bd506cc8be`, mailbox base `3ec596f1…`;
ZSB-G07 declared source base `64499dfa…` (= the ZSB-H09 read-only source
base), mailbox base `ca797b86…`.

Cross-base fact verified before any join:

```
git merge-base --is-ancestor 147231777d3e84e2519df8f27f4166bd506cc8be \
  64499dfa7abd49c73d9ecd6303c161071d4614cb   # exit 0 (ancestor)
git diff --name-only 1472317… 64499df…      # only docs/core/STATUS.md,
                                             # docs/user/SUPERVISOR_REMINDER.md,
                                             # docs/user/USER_DIALOGUE.md
git diff --name-only 1472317… 64499df… -- '*.go' 'web/**'   # empty
```

So every F12-recorded web position resolves identically at `64499df`
(proven for 100% of recorded positions below).

## Fixed rules (mechanical; no name-only joins)

- Identity: site paths web-relative (`web/` is the root) as declared by
  ZSB-F12 and the G07 web-relative fields; repo-relative identities are the
  G07 normalized forms (`web/<path>`, `web/<module>::<name>`); positions are
  1-based line + 1-based UTF-8 character column.
- Component join: F12 component ↔ G07 module component on the exact shared
  `component_key` `<module>::<name>` with FULL identity agreement (module,
  name, kind, line, column, exported, returns_jsx, used_as_jsx_tag, JSX use
  counts). Any disagreement = hard stop (exit 1, no output).
- Export join: same `component_key` against the G07 ZSB-C03 local export
  record, with kind/line/module/name and `joined_b23_named_declaration`
  agreement. Components recorded non-exported by BOTH producers stay
  standalone and are listed under `unmatched` (never a name fallback).
- Element join: F12 site ↔ G07 JSX element record on the exact element
  position (file, element_line, element_column) with bucket, tag and every
  shared field agreeing.
- Import-binding join: F12 local site import ↔ G07 ZSB-B22 resolved local
  binding on exact (consumer module, canonical module, name); the binding's
  `canonical_export` must equal `web/` + component_key. `same_file` bindings
  have no import statement by construction (canonical_export derived from
  the joined component_key, labelled as such).
- Route join: every G07 route declaration's `linked_component_key` must
  equal `web/` + a joined component_key (hard stop otherwise); sites and
  components carry the exact route keys of their component.
- Preserved verbatim, never interpreted: spread (0), dynamic (0),
  unresolved (0), shorthand (2), `no_matching_field` sites (2), `optional`
  flags (producer facts). Requiredness/correctness is never inferred.
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2 +
  trailing newline; no timestamps, host paths, environment data or runtime
  versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-H09/{join.py, run.sh, gate-test.sh, source-check.sh, README.md}`
  (python3 stdlib only; no product dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-H09/web_props.json`
    sha256 `2ae56e7de52b0e30c730b63bda42226ba24202355e1b90991abd3ba449bb3535`
  - `zcode_docs/artifacts/ZSB-H09/unmatched.json`
    sha256 `f0f3f8804991cec78b5bf1627f2f3acf3c5f072b351c453af9029e705c37e750`
  - `zcode_docs/artifacts/ZSB-H09/summary.json`
    sha256 `abe71d4b6522becee8d1e51019f75eedb4c49a496c0fcc7a73a8102b05388775`

## Result facts (joined from the frozen inputs)

- components joined on exact identity: **19/19** F12 == 19/19 G07 (0
  unmatched on either side); identity agreements 19, disagreements 0
- export identities: **17** `joined_c03_local_export` (kind/line/module/name
  + B23 declaration agreement, 0 disagreements); **2** file-local components
  with no export record (`PhaseRow`, `StatCard` — non-exported in both
  producers, keyed standalone)
- assignment sites joined: **192** (local 76, intrinsic 102, external 14);
  by kind literal 136, identifier 8, expression 46, shorthand 2
- element joins: **192/192** exact element-position matches with 0 bucket,
  tag or shared-field disagreements (18 agreement classes, 0 disagreements
  anywhere)
- import bindings: **56** exact B22 bindings (canonical_export ==
  `web/`+component_key for all 56), **20** same-file (no import statement)
- route linkage: **13** route declarations link **6** components
  (`PlaceholderPage` 7, `XrayPage` 2, `AppShell`, `DashboardPage`,
  `NodesPage`, `NotFoundPage` 1 each); every site of those components
  carries the exact route keys
- unmatched (explicit, with evidence, in `unmatched.json`; 5 items total):
  - components without a G07 component record: **0**; G07 components
    without an F12 record: **0**; sites without an element record: **0**
  - components without a C03 local export record: **2** (file-local in both
    producers)
  - local sites with `prop_field_match=no_matching_field`: **2** (the React
    `key` attributes on `PhaseRow`/`TaskCard` elements; preserved verbatim,
    no semantics inferred)
  - external tag base names without a C03 external import: **1**
    (`ApiClientContext.Provider` — local context member tag; the joined
    element record and F12 external identity stand alone)
  - preserved classes: spread **0**, unresolved-tag **0**, dynamic-tag **0**
    (frozen-input facts, recorded with evidence)

## Source-check at the frozen read-only source base `64499df`

`zcode_docs/tools/ZSB-H09/source-check.sh` fetches each referenced file
once from the `64499df` git blobs and verifies **479 positions across 25
files, 0 failures**: 19 component declarations
(`(export )?function <name>(`), 25 prop-field property signatures, 13 props
types (7 `interface` + 6 inline type literals), all 192 attribute sites
(boundary-safe identifier at the recorded UTF-8 character column; the 2
shorthand sites additionally proven followed by no `=`), all 217 G07 JSX
element records, and all 13 route declarations (`{` at the route position;
the balanced window contains the element component tag, the literal path
and the `index` property when recorded). Representative rows (issue minimum
proof: direct, shorthand, spread, intrinsic, unresolved):

| class | site | evidence at `64499df` |
|---|---|---|
| direct/literal | `src/App.tsx:20:52` `title` on `PlaceholderPage` | `{ path: 'clients', element: <PlaceholderPage title="Clients" wave="Wave 3" /> },` |
| direct/identifier | `src/components/Errors.tsx:70:25` `error` on `ErrorBlock` | `<ErrorBlock error={error} />` |
| direct/expression | `src/components/TaskCard.tsx:40:15` `tone` on `Pill` | `<Pill tone={STATE_TONE[task.state]}>{task.state}</Pill>` |
| shorthand | `src/components/Common.tsx:8:38` `aria-hidden` on `span` | `<span className="spinner__dot" aria-hidden />` |
| intrinsic | `src/AppShell.tsx:29:12` `className` on `div` | `<div className="app">` |
| external | `src/App.tsx:33:26` `router` on `RouterProvider` | `return <RouterProvider router={router} />;` |
| spread | 0 records in the frozen input | preserved verbatim; nothing to check |
| unresolved | 0 records in the frozen input | preserved verbatim; nothing to check |
| dynamic | 0 records in the frozen input | preserved verbatim; nothing to check |

Component representative `web/src/App.tsx::App` declaration verified at
`web/src/App.tsx:32:1` → `export function App() {`; route representative
`src/App.tsx:11:3` → `path='/'`, element `<AppShell />` inside the verified
balanced window.

## Negative tests (provenance gate; `gate-test.sh`, all PASS)

| case | construction | result |
|---|---|---|
| tampered input on disk (uncommitted) | throwaway clone detached at `bb32a11`, one component name byte-modified in `props_index.json` | exit 1, `GATE FAIL: working-tree input … hashes to af45202d…, pinned f2e46f98…`, no output written |
| tampered input committed | tamper committed; join invoked with `--mailbox <tampered-commit>` from a clean tree at `bb32a11` | exit 1, `GATE FAIL: hash mismatch for …/props_index.json: got af45202d…, pinned f2e46f98…` (pinned-blob path), no output |
| missing input | input `git rm`'d from the clone at `bb32a11` | exit 1, `GATE FAIL: working tree at mailbox commit is missing input …`, no output |
| unknown mailbox commit | `--mailbox 0000…0000` | exit 1, `GATE FAIL: mailbox commit … not found`, no output |

All clones/scratch dirs are task-private `mktemp -d` under `/tmp` with
EXIT-trap cleanup; the real worktree is never modified; no fixed/global
scratch paths are created or removed.

## Determinism / byte-identical proof

| run | `web_props.json` / `unmatched.json` / `summary.json` sha256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `2ae56e7d…535` / `f0f3f880…e750` / `abe71d4b…8775` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS) |
| fresh run from a plain `git clone --no-local` checkout (`--repo` = the clone) | identical (`cmp` PASS — proves the documented commands work from a plain clone, not just this worktree) |
| committed artifacts | `2ae56e7d…535` / `f0f3f880…e750` / `abe71d4b…8775` (`cmp` vs run A PASS) |

## Stop condition honored

Both frozen inputs were present, parsed, and hash-identical to the pins on
disk and as `bb32a11` blobs; every join (19 components, 192 sites, 17
exports, 56 bindings, 13 routes) resolved with exact stable identities and
zero disagreements; no duplicate keys arose — so no blocker was hit and
every artifact was written. Had any gate failed, `join.py` exits 1 and
writes nothing (proven by the four negative tests above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-H09/README.md
zcode_docs/tools/ZSB-H09/gate-test.sh
zcode_docs/tools/ZSB-H09/join.py
zcode_docs/tools/ZSB-H09/run.sh
zcode_docs/tools/ZSB-H09/source-check.sh
zcode_docs/artifacts/ZSB-H09/web_props.json
zcode_docs/artifacts/ZSB-H09/unmatched.json
zcode_docs/artifacts/ZSB-H09/summary.json
zcode_docs/receipts/ZSB-H09.md
```

`git diff --name-only bb32a11…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-H09/web_props.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H09/unmatched.json > /dev/null  # parses
python3 -m json.tool zcode_docs/artifacts/ZSB-H09/summary.json   > /dev/null  # parses
sha256sum zcode_docs/artifacts/ZSB-H09/*.json
git diff --check
git diff --name-only bb32a11bc4c29a29c67a3d7b8e388519db60f804..HEAD
zcode_docs/tools/ZSB-H09/run.sh            # regenerates the committed artifacts (same sha256s)
zcode_docs/tools/ZSB-H09/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-H09/source-check.sh   # 479/479 positions verified at 64499df, 0 failures
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex/PM/
Dependabot branches, another task directory, or Codex HOME/config/auth.
No architecture, ownership, schema, migration, contract, provider/consumer
readiness, product-completion, security, compliance, legal, coverage,
dead-code, quality, priority or currentness conclusion — the bundle states
navigation facts only. No labels changed, no PR opened/merged, nothing
pushed.
