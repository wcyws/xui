# ZSB-B21 receipt — TypeScript/JavaScript module inventory

```text
ZCODE_STATUS state=codex-review issue=360 branch=zcode/ZSB-B21-web-module-inventory pr=<see-PR> head=<see-PR-tip> blocked_by=none
```

> The exact PR number and exact head SHA are recorded in the PR description and
> the completion `ZCODE_STATUS` comment on issue #360 (GitHub is the
> authoritative handoff). They are omitted from this committed receipt because a
> commit cannot embed its own SHA.

## Task

- Issue: #360
- Task ID: `ZSB-B21`
- Value: Frontend module/file/role navigation.
- Batch: #339

## Frozen execution

- Read-only source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- Mailbox base / PR target: `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- Inputs: tracked `web/**` files with extensions `.ts/.tsx/.js/.jsx` (read
  byte-exact from the source base via the shared git object store:
  `git show f6f51dc:<path>`).
- Allowed paths (written): `zcode_docs/tools/ZSB-B21/**`,
  `zcode_docs/artifacts/ZSB-B21/**`, `zcode_docs/receipts/ZSB-B21.md`.
- Dependencies: none. No other sidecar artifact is consumed.

## Tool

- `zcode_docs/tools/ZSB-B21/generate.mjs` — self-contained, dependency-free
  Node script. Self-locates its worktree root from `import.meta.url`; reads the
  frozen base via `git ls-tree`/`git show`. Determinism: sorted output, stable
  key order, no timestamps, no absolute paths, no environment data.

## Artifact

- `zcode_docs/artifacts/ZSB-B21/module_inventory.json`
- `zcode_docs/artifacts/ZSB-B21/module_inventory.md`

Each module records `path`, `kind` (ts/tsx/js/jsx), `bytes` (UTF-8 byte length),
`sha256` (of the raw bytes), and `parser_status`. A `parse_failures` list
preserves exact failures (none for this base).

## Minimum proof

- Counts: `{"total":26,"ts":12,"tsx":14,"js":0,"jsx":0,"parsed":26,"failed":0}`
- Determinism: two consecutive runs produced byte-identical JSON and Markdown.
- Parse failures: none (all 26 modules parsed).
- Parser: lightweight tokenizer mask; this source base contains no regex
  literals (verified), so a conservative regex heuristic avoids false
  unterminated-regex failures on `.tsx`/JSX.
- Task path allowlist: PASS (all changed paths within `zcode_docs/{tools,artifacts}/ZSB-B21/**` and `zcode_docs/receipts/ZSB-B21.md`).
- Artifact parse/hash: JSON is valid and re-parses; hashes recorded below.
- `git diff --check`: clean (recorded below at commit time).

## Hashes

- source base: `f6f51dc66ed19dd08b32d64231741a7752e895d3`
- web tracked-set tree hash (sorted `git ls-tree` names, ts/tsx/js/jsx): `0c5f94e313e2c4a0364b769fd429142abdcbdd55642b85710fe2a5cd96d7183f`
- artifact `module_inventory.json`: `aec8cc190d16bb33187fcfa3c75727c64bcfc2f85eb952686a5870460d6f711c`
- artifact `module_inventory.md`: `9ee7b42dd7f17b184707d89beb4ffb34256ec9acd60ea5fed60cd27a1019bc0c`
- tool `generate.mjs`: `1c36d9a33719709abd0ec12e7ebbed7984943ecfae8696d6e47c9ee887aa7b06`

## Permanent exclusions honored

No modification of `main`, `docs/**`, product code, migrations, dependencies,
GitHub workflows, Codex/PM branches, or another task directory. No architecture,
ownership, schema, contract, readiness, product-completion, security,
compliance, legal, coverage, or mainline-priority conclusions. Not a Codex
prerequisite; may be dropped without blocking anything.
