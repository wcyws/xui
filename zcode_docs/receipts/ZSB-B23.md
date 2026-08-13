# ZSB-B23 receipt — Web exported declaration index

```text
ZCODE_STATUS state=codex-review issue=363 branch=zcode/ZSB-B23-web-export-index pr=<see-PR> head=<see-PR-tip> blocked_by=none
```

> The exact PR number and exact head SHA are recorded in the PR description and
> the completion `ZCODE_STATUS` comment on issue #363 (GitHub is the
> authoritative handoff). A commit cannot embed its own SHA.

## Task

- Issue: #363
- Task ID: `ZSB-B23`
- Value: Exported symbol to file/line/kind lookup.
- Batch: #339

## Frozen execution

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Inputs: export declarations in tracked `web/**` `.ts/.tsx/.js/.jsx` modules
  (read byte-exact from the source base via the shared git object store).
- Allowed paths (written): `zcode_docs/tools/ZSB-B23/**`,
  `zcode_docs/artifacts/ZSB-B23/**`, `zcode_docs/receipts/ZSB-B23.md`.
- Dependencies: none. No other sidecar artifact is consumed.

## Tool

- `zcode_docs/tools/ZSB-B23/generate.mjs` — self-contained, dependency-free
  Node script. Comments stripped (length/newlines preserved); exports detected
  at line start. Determinism: sorted output, stable key order, no timestamps,
  no absolute paths, no environment data.

## Artifact

- `zcode_docs/artifacts/ZSB-B23/exports.json`
- `zcode_docs/artifacts/ZSB-B23/exports.md`

Each export records `file`, `line`, `category`, `kind`, and the relevant
name(s)/bindings:
- `named_declaration` — `type|interface|enum|class|function|async_function|const|let|var` (+ generator/abstract/part/destructuring markers where applicable).
- `default` — `default|default_function|default_async_function|default_class` (name if named; `expr_hint` for expression defaults like `defineConfig(...)`).
- `reexport` — `named_from|type_from|namespace_from` with `from` specifier and per-binding `{source_name, exported_name, type_only}`.
- `local_export_list` — `export { ... }` without `from`, with the exported names.

## Minimum proof

- Counts: `total=91`; by category `named_declaration=68, reexport=22, default=1`; by kind `interface=21, function=25, const=14, type=8, type_from=8, named_from=14, default=1`.
- Completeness cross-check: per-file line-start `export` statement count in the source equals the parsed record count for all 26 files (91 == 91, zero mismatches).
- Distinction verified: named declarations vs default (`web/vite.config.ts:5 default(defineConfig)`) vs re-exports (`web/src/api/index.ts` 7 statements) vs local export lists.
- `const` name extraction verified on `web/src/api/mockData.ts` (9 exports, generics like `Record<string, NodeDetail>` and arrow-initializer objects like `mockDashboardSummary` parsed without false names).
- Determinism: two consecutive runs produced byte-identical JSON and Markdown.
- Parse failures: none.
- Task path allowlist: PASS.
- Artifact parse/hash: JSON valid and re-parses; hashes below.
- `git diff --check`: clean (verified at commit time).

## Parser notes / supported forms

- Named declarations: `export type|interface|enum|class|abstract class|function|function*|async function|const|let|var`.
- `const`/`let`/`var` may declare multiple comma-separated bindings; type annotations (with generic `<>`) and initializers (with `()[]{}` and arrow `=>`) are skipped correctly so only binding names are recorded.
- Default exports: named/anonymous function/class/async-function, or expression (with a simple callee `expr_hint`).
- Re-exports: `export {…} from`, `export type {…} from`, `export * from`, `export * as N from`, `export type * as N from`.
- Local export lists: `export {…}` (no `from`) record exported names.
- `export declare …` ambient declarations are supported via `declare` skip.

## Hashes

- source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- artifact `exports.json`: `24e8cf1aab04443bb13fb85c0b72c8f221e6b7b9ce2ce9c4ae77a012efe75f34`
- artifact `exports.md`: `e778ef68477437ed185e05d0971efdb7901bbd117918bd4529250e7443052681`
- tool `generate.mjs`: `48face288e01c2d455942f38c867d87354dc5081c7652b3352d653005f4b6ed5`

## Permanent exclusions honored

No modification of `main`, `docs/**`, product code, migrations, dependencies,
GitHub workflows, Codex/PM branches, or another task directory. No architecture,
ownership, schema, contract, readiness, product-completion, security,
compliance, legal, coverage, or mainline-priority conclusions. Not a Codex
prerequisite; may be dropped without blocking anything.
