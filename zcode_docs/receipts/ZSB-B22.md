# ZSB-B22 receipt — Web import graph

```text
ZCODE_STATUS state=codex-review issue=362 branch=zcode/ZSB-B22-web-import-graph pr=<see-PR> head=<see-PR-tip> blocked_by=none
```

> The exact PR number and exact head SHA are recorded in the PR description and
> the completion `ZCODE_STATUS` comment on issue #362 (GitHub is the
> authoritative handoff). A commit cannot embed its own SHA.

## Task

- Issue: #362
- Task ID: `ZSB-B22`
- Value: Mechanical frontend module dependency navigation.
- Batch: #339

## Frozen execution

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Inputs: import declarations and export-from (re-export) declarations in
  tracked `web/**` `.ts/.tsx/.js/.jsx` modules (read byte-exact from the source
  base via the shared git object store).
- Allowed paths (written): `zcode_docs/tools/ZSB-B22/**`,
  `zcode_docs/artifacts/ZSB-B22/**`, `zcode_docs/receipts/ZSB-B22.md`.
- Dependencies: none. No other sidecar artifact is consumed.

## Tool

- `zcode_docs/tools/ZSB-B22/generate.mjs` — self-contained, dependency-free
  Node script. Comments are stripped (length/newlines preserved) so statement
  specifiers stay intact at source offsets; statements are detected at line
  start. Determinism: sorted output, stable key order, no timestamps, no
  absolute paths, no environment data.

## Artifact

- `zcode_docs/artifacts/ZSB-B22/import_graph.json`
- `zcode_docs/artifacts/ZSB-B22/import_graph.md`

Each edge records `file`, `line`, `form`, `statement_type` (import|reexport),
`specifier`, `specifier_kind` (local|package|builtin), `type_only`
(statement-level), `bindings` (name/kind/type_only per binding), and
`resolution` (for local edges: resolved target or dangling reason). A
`dangling_edges` list preserves unresolved local facts.

## Minimum proof

- Counts: `{"edges":73,"imports":51,"reexports":22,"local":60,"package":13,"builtin":0,"type_only":23,"resolved":59,"dangling":1}`
- By form: `import_named=49, import_default=1, import_side_effect=1, reexport_named=14, reexport_type=8`
- Dangling: 1 — `web/src/main.tsx:3 import './styles.css'` → `web/src/styles.css` (non_module_asset; CSS, not a JS/TS module).
- Every other local edge (59) resolves to a tracked module via TS-style
  resolution (`<path>+ext` then `<path>/index+ext`).
- Classification verified by spot-check: inline `import { a, type b }` marks `b`
  type-only per binding; `import type {…}` marks the statement type-only;
  `export type {…} from` is `reexport_type`.
- Determinism: two consecutive runs produced byte-identical JSON and Markdown.
- Parse failures: none.
- Task path allowlist: PASS.
- Artifact parse/hash: JSON valid and re-parses; hashes below.
- `git diff --check`: clean (verified at commit time).

## Hashes

- source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- artifact `import_graph.json`: `09d54830d5d564c30e57bb2a134a85332a1b32e122917bea775498aba6d63e4f`
- artifact `import_graph.md`: `76d5c8b08be292771f5165967756a6d0b5b6bf8da7beff1b0769cb230515672a`
- tool `generate.mjs`: `7eda5a4ffc9b16b2c335bea8a6598de1b7c8d2fba22d65b4c3e0bbe6dd2d0abc`

## Resolution rules

- local specifier (starts with `.` or `/`): resolved against tracked web
  `.ts/.tsx/.js/.jsx` modules using extension candidates
  `[.ts,.tsx,.js,.jsx,.mjs,.cjs,.json]` first as `<path>+ext`, then
  `<path>/index+ext`; otherwise categorized dangling
  (`non_module_asset` for other extensions like `.css`, `not_tracked_module`,
  or `unresolved`).
- package specifier (bare, e.g. `react`, `react-dom/client`, `@vitejs/plugin-react`): recorded, no module-target resolution (not applicable).
- builtin (`node:`): none in this base.

## Permanent exclusions honored

No modification of `main`, `docs/**`, product code, migrations, dependencies,
GitHub workflows, Codex/PM branches, or another task directory. No architecture,
ownership, schema, contract, readiness, product-completion, security,
compliance, legal, coverage, or mainline-priority conclusions. Not a Codex
prerequisite; may be dropped without blocking anything.
