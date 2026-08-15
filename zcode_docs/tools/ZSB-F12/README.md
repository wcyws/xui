# ZSB-F12 — React component props definition-to-JSX assignment index

Offline navigation index from **local React component props definitions** to
the **JSX prop assignment sites** that consume them, at the frozen read-only
source base `147231777d3e84e2519df8f27f4166bd506cc8be` (mailbox base
`3ec596f13d83687e4157691b767dabb9d5fd3dee`; issue wcyws/xui #485, task
ZSB-F12).

Dependencies: Node built-ins + read-only `git` + the **frozen TypeScript
TypeChecker** (`typescript` 5.6.3 — exactly the version pinned by
`web/package-lock.json` at the frozen source base commit, together with the
other frozen web deps needed for module resolution). Everything is installed
into a **task-private scratch workdir** (one `mktemp -d` per invocation;
`npm ci` on the frozen lock) that is removed on exit and is **never
committed**; there are no fixed/global scratch paths, so concurrent
invocations cannot collide (an external deps cache may optionally be supplied
via `ZSB_F12_DEPS_DIR`). During analysis a transient `node_modules` symlink
is placed only inside the throwaway clone, after the gate. No product
dependency is introduced. The analyzer re-verifies the loaded version against
the analyzed checkout's frozen lockfile pin at startup and refuses anything
else.

## What it does

- **Component identity (checker, never name matching):** a local
  function / const-arrow / const-function / class declaration under `web/src`
  is a component iff its canonical symbol is used as a JSX tag anywhere in the
  program OR one of its own (non-nested) returns returns JSX syntax. Every JSX
  tag is resolved via `getSymbolAtLocation` → `getAliasedSymbol` chain →
  canonical declaration, which follows direct imports **and barrel
  re-exports** (`components/index.ts`, `pages/index.ts`, `api/index.ts`).
- **Props fields (LOCAL components only):** the component's props parameter
  (or class heritage type argument) → `checker.getTypeAtLocation` →
  `type.getProperties()`. Each field records name, optionality (symbol
  flags), resolved type text (`checker.typeToString` of the field symbol's
  type) and its declaration site (e.g. the `TaskCardProps` interface member
  or an inline type-literal member). Components with no props parameter are
  recorded as such (`no_props_parameter`, zero fields) — never guessed.
- **Assignment sites:** every `JsxAttribute` / `JsxSpreadAttribute` on every
  `JsxOpeningElement` / `JsxSelfClosingElement` (including elements nested
  inside attribute expression containers such as
  `actions={<Link …/>}`) is classified mechanically:
  - `literal` — string/number/boolean/null/bigint literal or template without
    substitution (direct string initializers and `{…}`-wrapped literals);
  - `identifier` — bare identifier whose symbol resolves through the checker
    (resolved symbol + declaration recorded);
  - `expression` — any other initializer expression (syntactic
    `expression_kind` + source text recorded);
  - `shorthand` — attribute without initializer (e.g. `aria-hidden`);
  - `spread` — `JsxSpreadAttribute`;
  - `dynamic` — identifier initializer without a resolvable symbol, empty
    expression container, or namespaced attribute name — never guessed.
  Local sites additionally record which resolved prop FIELD the attribute
  name matches (`prop_field_match: field` / `no_matching_field`, e.g. React's
  `key`) plus the tag binding (`same_file` / `direct_import` /
  `reexport_import`).
- **Separation:** intrinsic (lowercase-first identifier tags, per the JSX
  name rule) and external (resolved outside `web/src`, e.g. react,
  react-router-dom) JSX sites are factual context lists with the same
  classification, **without** prop-field matching — prop definition fields
  come from local components only. Unresolved / dynamic tags get their own
  lists.
- **JSX children are not assignment sites** (only `JsxAttribute` /
  `JsxSpreadAttribute` are); JSX fragments are counted separately and are not
  element sites.
- **Reconciliation (minimum proof):** an independent second pass re-parses
  the git-blob texts with `ts.createSourceFile` (no TypeChecker, explicit
  stack walk, name-based identity) and recounts components, element buckets
  and attribute syntax classes; 11 checks must match exactly or the tool
  writes nothing. Every prop field belongs to a component record; every
  assignment site carries a canonical `component_key` or an explicit
  intrinsic/external/unresolved/dynamic bucket.
- No architecture/ownership/schema/migration/contract conclusions.

## Stop conditions (exit 1, NO artifact)

Provenance gate failure; loaded typescript ≠ frozen lockfile pin; Program
`web/src` file set ≠ frozen input set; syntactic diagnostics in any input;
module-resolution errors in `web/src`; a local component's props identity not
exactly resolvable; second-pass reconciliation mismatch.

## Provenance gate (mandatory, BEFORE any analysis or output)

`analyze.mjs` verifies, before touching any input or writing anything: the
`-source` checkout is a git work tree, its **HEAD equals the declared
`-source-commit`**, `git status --porcelain` is empty, and `-mailbox-base`
resolves to a valid commit in the same object database (it is recorded as
metadata; it is a sibling merge line of the source base, not required to be
HEAD). Any mismatch → nonzero exit, no output.

## Determinism

No timestamps, no host paths, no env-dependent ordering; site paths are
web-relative (`web/` is the root); all lists sorted by explicit stable keys;
inputs enumerated from the git object store at the declared commit with
per-file sha-256. Two fresh-clone runs must be byte-identical (`run.sh proof`
enforces it with `cmp` on both artifacts).

## Usage

```
./run.sh <source-checkout> <source-commit> <out-dir>     # single run
./run.sh proof <source> 1472317…                         # two-run byte-identity proof + artifacts
./run.sh verify <source> 1472317… <props_index.json> <summary.json>  # final-tree verification
./gate-test.sh <source>                                  # gate rejection proof
```

`<source>` is any git checkout/remote containing the frozen commit (the
documented proof uses the real repo checkout, e.g. `/work/xui`). Clones of
`<source>` are made with `git clone --no-local` into the task-private
workdir — the transport clone works uniformly from a plain checkout and from
a linked worktree, and never hardlink-shares objects with the live source.
Artifacts land in `zcode_docs/artifacts/ZSB-F12/` (`props_index.json`,
`summary.json`).

## Rework note (2026-08-15)

Codex fixed-head review found the documented direct-worktree proof path not
reliable: fixed shared scratch paths (`/tmp/f12-deps`, `/tmp/f12-runA/B`) and
local-clone behavior could fail when the proof was invoked against the real
`/work/xui` checkout. Fix: every `run.sh`/`gate-test.sh` invocation now uses
ONE task-private `mktemp -d` workdir (deps + clones + outputs, removed on
exit; `gate-test.sh` self-installs deps there unless `ZSB_F12_DEPS_DIR`
points at a cache) and clones with `git clone --no-local`. The output
contract is unchanged; artifacts stayed byte-identical, and the full
documented proof/verify/gate-test was re-run fresh from `/work/xui`
(including two concurrent proof invocations) — all PASS.

## Files

| file | role |
|---|---|
| `analyze.mjs` | provenance-gated checker analyzer + independent second pass |
| `run.sh` | orchestrator: single run / two-run proof / final-tree verify |
| `gate-test.sh` | negative tests for the provenance gate |
| `README.md` | this file |
