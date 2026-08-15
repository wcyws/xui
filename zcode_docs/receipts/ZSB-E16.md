# ZSB-E16 receipt — CSS selector to literal class consumer cross-index

- **Issue:** wcyws/xui #453 (ZSB-E16) — CSS selector to literal class consumer cross-index
- **Task ID:** `ZSB-E16`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no PR opened/merged, no `gh`)
- **Branch:** `zcode/ZSB-E16-css-selector-literal-class-crossindex`
- **Worktree:** `/work/zcode-wt/E16`
- **Mailbox base (worktree HEAD / PR target):** `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` -> `zcode/docs-mirror`
- **Read-only frozen SOURCE base (analyzed):** `772d0bb93401e62d52b9eaa272c89b810f413de6`
- **blocked_by:** none

## Value

An exact offline cross-index from CSS class selectors defined in the tracked
`web/src` stylesheet to the literal class tokens consumed by `className`
attributes in the tracked `web/src` `.ts`/`.tsx` files. Pure navigation
facts — matching is exact class-name string equality; dynamic expressions,
glued template fragments and unmatched names (either side) are kept as
**factual separate lists** and are never labeled unused, dead or erroneous,
and no architecture/ownership/schema/migration/contract conclusion is drawn.

## Frozen inputs

| input | value |
|---|---|
| source base (analyzed, read-only checkout `/work/zcode-wt/src-E`) | `772d0bb93401e62d52b9eaa272c89b810f413de6` |
| mailbox base (PR target / worktree HEAD) | `fd5eacae5c1bae9cd1002fca32a75e4f70656ef1` |
| input scope | git-tracked `web/src` files with extensions `.css`/`.ts`/`.tsx` (git ls-tree at the source base) |
| CSS input files | `1` — `web/src/styles.css` (the only tracked CSS file under `web/src`, verified via `git ls-tree`) |
| TS/TSX input files | `25` (`14` `.tsx`, `11` `.ts`) |
| total input files | `26` |
| input_sha256 (aggregate over sorted `relpath\n<file-sha256>\n`) | `44984375e0421cfdd66d232d10db0333d85b2e86155f5c556d4caa53920cf941` |
| `web/src/styles.css` sha-256 | `884d93d3179e1461a88dae7412e2c106f216a13a35d939d01e2ae57aca825ee5` |
| dependencies | Node built-ins + read-only `git` + the **frozen real TypeScript parser** (`typescript` 5.6.3, exactly the version+registry sha512 pinned by `web/package-lock.json` at the source base commit; installed into a scratch cache outside the repository and **never committed**; no product dependency added) |

The aggregate hash was independently recomputed with shell
(`git ls-tree` + `git show | sha256sum`) and matches the artifact exactly
(see Verification below). Per-file hashes for all 26 inputs are recorded in
`meta.input_files`.

## Tool

`zcode_docs/tools/ZSB-E16/` — `analyze.mjs` (Node scanner; **every `.ts`/
`.tsx` input is syntax-gated FIRST by the frozen real TypeScript parser**
`typescript@5.6.3` — a `ts.Program` built over the git-object-store texts
with a custom CompilerHost (`noResolve`/`noLib`, nothing read from disk),
queried with `program.getSyntacticDiagnostics(sourceFile)` per file; any
syntactic diagnostic exits `1` with no artifact — then CSS comment/string
masking + rule-tree walk and JS/TS comment/string/template/regex masking +
`className` attribute extraction), `run.sh` (two-run byte-identical
determinism proof against the frozen checkout and an independent fresh clone
of the same commit, `cmp`, then copy to the final out-dir),
`gate-mismatch-test.sh` (provenance + parser-availability rejection proof),
`invalid-syntax-reject.sh` (balanced-invalid-syntax rejection proof),
`ts-parser.sh` (shared helper providing the frozen parser in a scratch cache
outside the repo, version+sha512 verified against the frozen lockfile),
`README.md`.

```
./run.sh <source-checkout> <source-commit> <out-dir>
# defaults: /work/zcode-wt/src-E 772d0bb93401e62d52b9eaa272c89b810f413de6
#           <repo>/zcode_docs/artifacts/ZSB-E16
node analyze.mjs <source-checkout> <source-commit> <out-dir> [typescript-path]
./gate-mismatch-test.sh                                        # gate proof
./invalid-syntax-reject.sh                          # invalid-syntax proof
```

Recognition model (mechanical, recorded in `meta.recognition_model`):
string-literal values; template-literal static chunks delimited by template
edges or whitespace; ternary/logical branches that are exactly one
string/template literal (recursively, including `${...}` interpolations);
everything else (interpolations, glued chunks, arrow-function values,
non-literal values) stays in the dynamic/factual separate lists.

| tool file | sha-256 |
|---|---|
| `tools/ZSB-E16/analyze.mjs` | `ed0781dff71e777b3cdb9dfb237bea55f3829c098de14e4cd18318e9113e81fc` |
| `tools/ZSB-E16/run.sh` | `cb12b3dff6ad7fbdba925a2a3a96c4123ed7c8f00dfa6c73ac6cb1e52069aaad` |
| `tools/ZSB-E16/gate-mismatch-test.sh` | `42e93d9053a308fb820057dcfdd87fe1f0fac1ca02a376fe99b1b5a59bde72d7` |
| `tools/ZSB-E16/invalid-syntax-reject.sh` | `6f47bd617a56d46e6ff2140242fe1294e37955f3866152268130e1ef9954c370` |
| `tools/ZSB-E16/ts-parser.sh` | `bdf9a36366af7170ff80c35636c54a56c5e5b3d0c5db2832679a04c6fa82c286` |
| `tools/ZSB-E16/README.md` | `3bb50eb141e53681e1d342066acce40efef3ff3e9af9cb4e060f328d7f1695ce` |

## Artifact

| file | bytes | sha-256 |
|---|---|---|
| `artifacts/ZSB-E16/css-class-crossindex.json` | 100822 | `0f6fa14d587105c2636f1ee97a8cb46dbb06a30de7a831b02c63e5cc50ebd88e` |
| `artifacts/ZSB-E16/css-class-crossindex.md` | 13878 | `5f77d165155c36251f021687b29e1204c7cc28d667cdaa436d6f913496fd6216` |

Schema note (repair): compared to the previous audited artifact, the JSON
differs ONLY in factual parser metadata — `meta.analyzer` now states the
real-parser syntax gate, and the new `meta.ts_tsx_syntax_gate` block records
parser name/version/pin/check/on-diagnostic — verified by direct diff; every
count, list and the `.md` view are byte-identical.

JSON shape: stable `meta` block (task id, source base commit, input scope,
recognition + matching model, determinism note, input counts, `input_sha256`,
per-file hashes, parse status, counts + arithmetic reconciliation flags,
all `true`) plus sorted arrays: `selectors` (per class: definition sites +
literal consumers), `literal_tokens` (every token instance with kind and
matched flag), `unmatched_literal_tokens`,
`css_classes_without_literal_consumer`, `dynamic_expressions`,
`template_glued_fragments`, `conditional_branch_sites`,
`classname_attributes` (with `value_form`),
`non_attribute_classname_identifiers`, `non_literal_values`, `css_rules`,
`css_at_statements`. The `.md` is a deterministic human-readable view of the
same data. Object keys are deep-sorted; JSON is indent 2 + trailing newline;
all paths repo-relative; no timestamps or host paths.

## Counts and count reconciliation

| metric | value |
|---|---|
| css selector rules | `96` (95 style selectors + 1 `@keyframes` selector `to`) |
| css class occurrences | `97` |
| unique css class names | `73` |
| className attributes | `89` (`82` string_literal, `6` template_literal, `1` arrow_function) |
| literal token instances | `90` (`83` string_literal + `6` template_static_token + `1` conditional_literal_branch) |
| matched token instances | `81` |
| unmatched token instances / unique names | `9` / `8` |
| css classes with / without literal consumers | `56` / `17` |
| dynamic expressions (template interpolations) | `7` |
| template glued fragments | `6` |
| conditional literal branch sites | `2` |

Reconciliation (recorded in `meta.counts.reconciliation`, all `true`):
`literal tokens == matched + unmatched` (90 = 81 + 9);
`unique token names == unique matched + unique unmatched`;
`token instances == sum of kind counts` (90 = 83 + 6 + 1);
`attributes == sum of value-form counts` (89 = 82 + 6 + 1).
Cross-checks: an independent string/comment-stripped count of `className`
identifiers across the 25 TS/TSX inputs gives `89` (equal); an independent
naive CSS scanner gives unique classes `73` and class occurrences `97`
(equal) and 95 rules (the delta of 1 is the `@keyframes` `to` selector the
artifact additionally records as `keyframes_selector`). A position self-check
asserted that **every** recorded token, glued fragment, `className`
identifier and CSS class definition occurs verbatim at its recorded
`file:line:column` in the frozen source: **379 checks, 0 failures**.

## Representative source-checked sites (verbatim from the frozen base)

Matching (string literal): `.task-card` defined `web/src/styles.css:348`
(`.task-card {`) ↔ consumer `web/src/components/TaskCard.tsx:34`
(`<article className="task-card">`), kind `string_literal`.

Matching (conditional literal branch): `.app__nav-link--active` defined
`web/src/styles.css:97` (`.app__nav-link--active {`) ↔ consumer
`web/src/AppShell.tsx:39`, kind `conditional_literal_branch`
(`` `app__nav-link${isActive ? ' app__nav-link--active' : ''}` `` — the
ternary consequent inside the NavLink arrow-function value; the empty-string
alternate is recorded as a branch site with 0 tokens; the static chunk
`app__nav-link` glued to `${` is a `template_glued_fragments` fact).

Matching (template static token): `.log` defined `web/src/styles.css:395` ↔
`web/src/components/Logs.tsx:30` and `web/src/components/TaskCard.tsx:53`,
kind `template_static_token`.

Dynamic (separate factual list): `web/src/components/TaskCard.tsx:53`
interpolation `entry.level` (expression recorded verbatim) composes classes
like `.log--info` (`web/src/styles.css:412`) — the CSS-only list
`css_classes_without_literal_consumer` holds `log--info|warn|error`,
`stat-card--good|warn|bad`, `pill--good|warn|bad`, `phase--*`,
`phase__status--*` and `app__nav-link` **without any unused/dead labeling**;
`web/src/components/Logs.tsx:30` interpolation `LEVEL_CLASS[entry.level]`
recorded likewise.

Unmatched (separate factual list, no erroneous labeling): literal tokens
`error-block__phase` (`web/src/components/Errors.tsx:41`), `pill--neutral`
(`web/src/AppShell.tsx:47`), `error-block__message`, `error-block__sep`,
`error-list__title`, `log__message` (2 sites), `page-header__actions`,
`phase__body` have no `.name` selector in `web/src/styles.css`.

## Provenance gate + mismatch-rejection proof

The analyzer takes `<source-checkout> <source-commit> <out-dir>` and, before
any analysis or output, verifies (1) inside a git work tree; (2)
`git rev-parse HEAD` == declared commit (exact, resolved via the same object
database); (3) `git status --porcelain` empty. On any failure it exits `1`
and writes **no artifact**. Immediately after the provenance gate (still
before any analysis or output) the frozen real TypeScript parser is loaded
and its version verified against the frozen lockfile pin — a missing parser
or a different version also exits `1` with no artifact. Verified before
generation: `git -C /work/zcode-wt/src-E rev-parse HEAD` == `772d0bb…` and
`git status --porcelain` empty. Mismatch cases (fresh temp clones, `./gate-mismatch-test.sh`):

| case | result |
|---|---|
| wrong HEAD (parent `7eb22808…` checked out, declared `772d0bb…`) | exit 1, `provenance gate: HEAD … != declared …`, no artifact |
| dirty tree (untracked `DIRTY_MARKER`) | exit 1, `working tree not clean`, no artifact |
| not a git repository | exit 1, no artifact |
| valid provenance, frozen TS parser not provided | exit 1, `frozen TS parser not provided/loadable`, no artifact |

## Balanced-invalid-syntax rejection proof (repair)

Codex review found (P1) that the original tokenizer-only gate accepted the
lexically balanced but syntactically invalid statement `const = ;`
(analyzer rc=0, `ts_tsx_parse_failures=0`). Repaired by gating every `.ts`/
`.tsx` input with the frozen real TypeScript parser (see Tool). Focused
repeatable proof `./invalid-syntax-reject.sh` (scratch clones under `/tmp`,
injection committed so the provenance gate passes; victims chosen
deterministically: first sorted `.tsx` = `web/src/App.tsx`, first sorted
`.ts` = `web/src/api/ApiClient.ts`):

| case | result |
|---|---|
| baseline clone at untouched `772d0bb…` | exit 0, artifact written |
| `const = ;` appended to `web/src/App.tsx` (committed) | exit 1, `TSX parse failure` + `TS1134 Variable declaration expected.`, no artifact |
| `const = ;` appended to `web/src/api/ApiClient.ts` (committed) | exit 1, `TSX parse failure` + `TS1134 Variable declaration expected.`, no artifact |

## Determinism / byte-identical proof

`./run.sh` ran the analyzer twice — run A against the read-only frozen
checkout `/work/zcode-wt/src-E`, run B against an independent fresh
`git clone` at the same commit — each into a fresh temp out-dir:

| run | source | json sha-256 | md sha-256 |
|---|---|---|---|
| A | `/work/zcode-wt/src-E` (HEAD `772d0bb…`, clean) | `0f6fa14d587105c2636f1ee97a8cb46dbb06a30de7a831b02c63e5cc50ebd88e` | `5f77d165155c36251f021687b29e1204c7cc28d667cdaa436d6f913496fd6216` |
| B | fresh clone (HEAD `772d0bb…`) | `0f6fa14d587105c2636f1ee97a8cb46dbb06a30de7a831b02c63e5cc50ebd88e` | `5f77d165155c36251f021687b29e1204c7cc28d667cdaa436d6f913496fd6216` |

`cmp` of both json and md outputs: **identical** (also across different
checkout paths, proving no host-path leakage). All arrays explicitly sorted;
object keys deep-sorted; inputs read from the git object store at the
declared commit; no timestamps.

## Stop conditions honored

All 26 inputs parsed cleanly (`meta.parse_status`: css_files_parsed `1`,
css_parse_failures `0`, ts_tsx_files_parsed `25`, ts_tsx_parse_failures
`0`); UTF-8 round-trip validated; all 25 TS/TSX inputs pass the frozen real
TypeScript `5.6.3` parser with **zero syntactic diagnostics**. Any CSS parse
failure or any TS/TSX syntactic diagnostic exits `1` with no artifact.
Unmatched entries are only in factual separate lists — never labeled unused,
dead or erroneous.

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-E16/analyze.mjs
zcode_docs/tools/ZSB-E16/run.sh
zcode_docs/tools/ZSB-E16/gate-mismatch-test.sh
zcode_docs/tools/ZSB-E16/invalid-syntax-reject.sh
zcode_docs/tools/ZSB-E16/ts-parser.sh
zcode_docs/tools/ZSB-E16/README.md
zcode_docs/artifacts/ZSB-E16/css-class-crossindex.json
zcode_docs/artifacts/ZSB-E16/css-class-crossindex.md
zcode_docs/receipts/ZSB-E16.md
```

Note: this rework commit (built on the audited review head `a4fce4f…` in the
repair worktree `/work/zcode-wt/E16fix`) changes only
`tools/ZSB-E16/*` + `artifacts/ZSB-E16/css-class-crossindex.json`
(+ the receipt); `css-class-crossindex.md` is byte-identical to the audited
version (its renderer does not print the changed meta fields).

`git diff --name-only fd5eacae…..HEAD` ⊆ allowlist
(`zcode_docs/tools/ZSB-E16/**`, `zcode_docs/artifacts/ZSB-E16/**`,
`zcode_docs/receipts/ZSB-E16.md`). No `main`, `docs/**`, `.github/**`,
product code (`cmd/**`, `internal/**`, `web/**`, root `go.mod`/`go.sum`),
migrations, another task directory, or Codex/PM/Dependabot branches touched;
the read-only source checkout `/work/zcode-wt/src-E` was never written to.

## Verification commands (re-runnable)

```
jq -e . zcode_docs/artifacts/ZSB-E16/css-class-crossindex.json   # parses
sha256sum zcode_docs/artifacts/ZSB-E16/css-class-crossindex.json # 0f6fa14d…
git diff --check                                                 # clean
git diff --name-only fd5eacae5c1bae9cd1002fca32a75e4f70656ef1..HEAD
zcode_docs/tools/ZSB-E16/run.sh                                  # two-run cmp
zcode_docs/tools/ZSB-E16/gate-mismatch-test.sh                   # 4x exit 1
zcode_docs/tools/ZSB-E16/invalid-syntax-reject.sh   # baseline ok + 2x exit 1,
                                                   # TS1134, no artifact
# independent input-hash recompute (matches meta.input_sha256):
git -C /work/zcode-wt/src-E ls-tree -r --name-only \
  772d0bb93401e62d52b9eaa272c89b810f413de6 -- web/src \
  | grep -E '\.(css|ts|tsx)$' | sort \
  | while read -r p; do printf '%s\n%s\n' "$p" \
      "$(git -C /work/zcode-wt/src-E show 772d0bb93401e62d52b9eaa272c89b810f413de6:"$p" \
        | sha256sum | cut -d' ' -f1)"; done | sha256sum
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows, Codex
HOME/config/auth/token, or another task directory. No product dependencies
added. No public-contract, readiness, ownership, provider, schema/migration,
security, compliance, coverage or priority conclusion. No labels changed, no
PR opened/merged, no `gh` (issue body fetched read-only once).

The reviewed delivery head and PR for this Issue are recorded by the Batch
Controller on this Issue in its `ZCODE_STATUS state=check-pending` line.
