# ZSB-C03 receipt — TypeScript exported-symbol consumer index

- **Issue:** <https://github.com/wcyws/xui/issues/429> · **Task:** `ZSB-C03`
- **Branch:** `zcode/ZSB-C03-ts-exported-symbol-consumer-index`
- **Read-only frozen source base:** `7eb22808a8b23309b3a0672a36fb3e179f7bdccf`
- **Mailbox base (worktree HEAD):** `2da78db4712b14041600a23247e79417f6281da1`

## Value

Symbol-level offline map, built with the `typescript` compiler API
(Program + TypeChecker), from every **EXPORTED declaration under `web/src`** to
its value usage, type-only usage, re-exports and resolved consumer references.
A consumer is emitted **only** when the checker resolves the reference
(`getSymbolAtLocation` → `getAliasedSymbol` → canonical declaration) to the
**same declaration symbol** as the export. Value/type usage, re-exports, and
unresolved/dynamic imports are separated; diagnostics are recorded **raw**; no
DTO/route/product contracts are inferred.

## Tool

- `zcode_docs/tools/ZSB-C03/analyze.js` — provenance-gated analyzer (CommonJS;
  uses the externally installed `typescript`, never writes `node_modules` into
  the repo).
- `zcode_docs/tools/ZSB-C03/run.sh` — installs frozen deps externally, runs the
  analyzer **twice** on independent clean detached frozen checkouts and proves
  byte-identical output before copying one copy to the artifact path.
- `zcode_docs/tools/ZSB-C03/analyze-mismatch-test.sh` — provenance
  mismatch-rejection proof.
- `zcode_docs/tools/ZSB-C03/README.md`.

The `typescript` compiler (and the full frozen `web` lockfile) is installed via
`npm ci` into an **external** temp dir `/tmp/c03-deps` against
`web/package-lock.json`; `web/package*.json` and `node_modules` are never written
into the repo. Analysis runs on a clean **detached** frozen checkout
(`git worktree add --detach <tmp> 7eb22808`), never on the branch worktree.

## Frozen inputs (at `7eb22808`)

- `web/src/**/*.ts` = 11, `web/src/**/*.tsx` = 14, `web/tsconfig*.json` = 3,
  `web/package.json` + `web/package-lock.json` = 2 → **30 inputs**.
- **Aggregate `input_sha256`** (sha256 over sorted `relpath\n<file-sha256>\n`,
  relpath relative to `web/`):
  `c29d86c6fd16f1fe897e6a72a7382b5aa072c59f71a7343d02514774c8c2a780`
  (per-file hashes recorded in `consumers.json` → `meta.input_files`).
- **TypeScript version (installed lockfile):** `5.6.3` (locked in
  `web/package-lock.json` → `node_modules/typescript`).

## Provenance gate

`analyze.js -source <checkout> -source-commit 7eb22808...` verifies, before any
analysis or artifact: (1) inside a git work tree, (2) `git rev-parse HEAD` ==
declared commit, (3) `git status --porcelain` empty; else exit 1, **no artifact**.

## Minimum proof

1. **Two clean runs, byte-identical.** Independent detached checkouts at
   `7eb22808`, external `typescript@5.6.3`:
   - run1 sha256 `5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc`
   - run2 sha256 `5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc`
   - **MATCH** (sha256 equal). Artifact committed from run1.
2. **Resolved symbol identity (independent sample-check).**
   `export function useApiClient` lives in `src/api/context.tsx`.
   `src/hooks/useApiData.ts` writes `import { useApiClient } from '../api'`
   (through the barrel `src/api/index.ts`, which `export { useApiClient } from
   './context'`). The checker resolves that import — via the barrel alias — to
   the **same** canonical declaration `src/api/context.tsx::useApiClient`, so it
   is emitted as a `usage:"value"` consumer on the canonical (not on the barrel).
   The barrel re-export is emitted separately as `usage:"reexport"` on the same
   canonical. `isOk` (`src/api/ApiClient.ts::const::isOk`) resolves its only
   consumer (the barrel re-export) to `src/api/ApiClient.ts::isOk`.
3. **Separation.** value consumers 47 / type consumers 44 / re-export consumers
   46; `external_imports` 20 (react, react-dom/client, react-router-dom — value
   vs `type_only` split, e.g. `ReactNode`, `DependencyList`);
   `unresolved_imports` 0; `dynamic_imports` 0; `wildcard_reexports` 0;
   `namespace_imports` 0; `diagnostics` 0 (raw).
4. **Provenance mismatch rejection.**
   `analyze-mismatch-test.sh`: a checkout at the **wrong** commit
   (`2da78db`, mailbox base) with `-source-commit 7eb22808` → gate prints
   `HEAD 2da78db... != declared 7eb22808...`, exit **1**, **no artifact**. A
   checkout at the right commit with a dirtied working tree (`>>` to
   `web/src/main.tsx`) → `working tree not clean`, exit **1**, **no artifact**.
5. **No product writes / allowlist only.** `git diff --name-status` touches only
   `zcode_docs/{tools,artifacts,receipts}/ZSB-C03/**`; `web/**`,
   `tsconfig`/`package` files, `main`, `docs/**`, `.github/**` untouched.
   `git diff --check` clean; `jq -e .` parses.

## Artifact

| path | sha256 |
| --- | --- |
| `zcode_docs/artifacts/ZSB-C03/consumers.json` | `5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc` |

Summary counts (`meta.counts`): exports 114 (local 68 / re-export records 46).

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-C03/analyze.js`
- `zcode_docs/tools/ZSB-C03/run.sh`
- `zcode_docs/tools/ZSB-C03/analyze-mismatch-test.sh`
- `zcode_docs/tools/ZSB-C03/README.md`
- `zcode_docs/artifacts/ZSB-C03/consumers.json`
- `zcode_docs/receipts/ZSB-C03.md`

## Stop condition

Task complete: tool + artifact + receipt delivered, single commit, no push, no
`gh`. Delivery head / PR recorded by the Batch Controller in the Issue
`state=check-pending` line (no `pr=<pending> head=<pending>` block here).

```
ZCODE_STATUS state=check-pending issue=429 branch=zcode/ZSB-C03-ts-exported-symbol-consumer-index blocked_by=none
```
