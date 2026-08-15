# ZSB-E16 — CSS selector to literal class consumer cross-index

Offline navigation map from **CSS class selectors** defined in the tracked
`web/src` CSS file(s) to the **literal class tokens** consumed by `className`
attributes in the tracked `web/src` `.ts`/`.tsx` files, at the frozen
read-only source base `772d0bb93401e62d52b9eaa272c89b810f413de6`
(issue wcyws/xui #453, task ZSB-E16).

Dependencies: Node built-ins + read-only `git` + the **frozen real TypeScript
parser** (`typescript` 5.6.3 — exactly the version+integrity pinned by
`web/package-lock.json` at the frozen source base commit). The parser package
is installed into a scratch cache **outside** the repository by
`ts-parser.sh` (tarball sha512 verified against the frozen lockfile) and is
**never committed**; no `package.json`/`node_modules` is added to the repo and
no product dependency is introduced. The analyzer verifies the loaded version
at startup and refuses to run with anything else.

## What it does

- CSS: masks comments/strings, walks the rule tree (top level, grouping
  at-rules, `@keyframes`), and records every `.class` occurrence of every
  comma-separated selector with exact `file:line:column` positions
  (compound selectors like `.a.b .c` contribute each class; functional
  pseudo arguments such as `:not(.x)` count; `@keyframes` preludes are
  recorded as `keyframes_selector` rules).
- TS/TSX: **first, every `.ts`/`.tsx` input is syntax-gated with the frozen
  real TypeScript parser** (`typescript` 5.6.3): a `ts.Program` is built over
  the git-object-store texts with a custom CompilerHost (`noResolve`/`noLib`,
  nothing read from disk) and `program.getSyntacticDiagnostics(sourceFile)` is
  queried per file — any syntactic diagnostic (e.g. the lexically balanced
  but syntactically invalid statement `const = ;` → TS1134) is a parse
  failure: exit 1, no artifact. Then comments/strings/templates/regex are
  masked, `className` attributes are found (identifier not preceded by `.`,
  followed by `=`), and literal consumers are extracted:
  - `className="a b"` → `string_literal` tokens;
  - `` className={`a ${x}`} `` → `template_static_token` for static chunks
    delimited by template edges or whitespace; chunks glued to an
    interpolation edge become `template_glued_fragments` (never matched,
    because the interpolation may continue the token);
  - **recognized simple conditional literal branches**: a string/template
    literal that is the only token of a ternary consequent, a ternary
    alternate, or a logical (`&&`/`||`) right operand anywhere inside the
    className value expression (recursively, including template
    interpolations) → `conditional_literal_branch`.
- Matching is **exact class-name string equality**. Consumer sites are
  attached to the CSS class selectors they match.
- Everything not resolvable to a literal stays in **factual separate
  lists** and is never interpreted:
  `dynamic_expressions` (`${...}` interpolation expressions),
  `template_glued_fragments`, `unmatched_literal_tokens` (literal tokens
  with no CSS selector — **never labeled erroneous**),
  `css_classes_without_literal_consumer` (CSS classes with no literal
  consumer — **never labeled unused or dead**),
  `non_attribute_classname_identifiers`, `non_literal_values`.
- No architecture/ownership/schema/migration/contract conclusions.

## Provenance gate (mandatory, BEFORE any analysis or output)

`analyze.mjs <source> <source-commit> <out-dir>` verifies, before touching
any input or writing anything:

1. `<source>` is inside a git work tree;
2. `git -C <source> rev-parse HEAD` equals `<source-commit>` (resolved via
   the same object database);
3. `git -C <source> status --porcelain` is empty.

On any failure it exits `1` and writes **no** artifact. Immediately after the
provenance gate (and still before any input analysis or output) the frozen
real TypeScript parser is loaded and its version verified against the frozen
lockfile pin — a missing parser or a different version also exits `1` with no
artifact, so the syntax gate never silently degrades.

## Stop conditions honored

Any syntactic diagnostic from the frozen real TypeScript parser on a
`.ts`/`.tsx` input (stop: TSX parse failure), an unterminated CSS
comment/string, CSS brace underflow/leftover braces, or an unterminated TS
comment/string/template/interpolation/regex makes the analyzer exit `1` with
**no artifact written**. Unmatched entries are never labeled unused, dead or
erroneous.

## Files

- `analyze.mjs` — the analyzer (also renders the deterministic markdown view).
  TS/TSX inputs are syntax-gated with the frozen real TypeScript parser
  before any extraction.
- `ts-parser.sh` — shared helper: provides the frozen `typescript` parser
  (version+sha512 verified against the frozen `web/package-lock.json`) in a
  scratch cache outside the repository; never committed.
- `run.sh` — sets up the frozen parser, then runs the analyzer twice (once
  against the read-only frozen checkout `/work/zcode-wt/src-E`, once against
  an independent fresh `git clone` of the same commit) into two fresh temp
  out-dirs, `cmp`s both outputs byte-for-byte, and only then copies them into
  the final out-dir.
- `gate-mismatch-test.sh` — provenance mismatch-rejection proof (wrong HEAD,
  dirty tree, non-git dir, valid-provenance-but-no-parser; each must exit 1
  and write no artifact).
- `invalid-syntax-reject.sh` — focused real-parser rejection proof: on a
  scratch clone of the frozen base with the balanced-invalid statement
  `const = ;` injected (committed, so provenance passes) into a `.ts` and a
  `.tsx` file, the analyzer must exit nonzero with the TS diagnostic
  reported and write no artifact; a pre-injection baseline run must succeed.

## Usage

```sh
./run.sh [<source-checkout> [<source-commit> [<out-dir>]]]
# defaults: /work/zcode-wt/src-E  772d0bb…  ../../artifacts/ZSB-E16

./gate-mismatch-test.sh        # provenance rejection proof (4 cases)

./invalid-syntax-reject.sh     # balanced-invalid-syntax rejection proof

node analyze.mjs <source> <source-commit> <out-dir> [typescript-path]
# direct single run; typescript-path: the frozen typescript package dir, its
# lib/typescript.js, or a node_modules root (or env ZSB_E16_TYPESCRIPT)
```

## Output shape (`css-class-crossindex.json`)

```
meta                  task/source base commit, input scope, recognition and
                      matching model, input counts, input_sha256 (aggregate
                      over sorted "relpath\n<file-sha256>\n"), per-file
                      hashes, parse status, counts + reconciliation flags.
selectors[]           sorted by class name; definitions[] (file/line/column/
                      selector/rule_kind/in_at) + literal_consumers[].
literal_tokens[]      every literal token instance with kind + matched flag.
unmatched_literal_tokens[]          factual separate list (no labeling).
css_classes_without_literal_consumer[] factual separate list (no labeling).
dynamic_expressions[] template ${...} expressions with normalized text.
template_glued_fragments[]          static chunks adjacent to interpolations.
conditional_branch_sites[]          ternary/logical literal branch sites.
classname_attributes[]              every className site + value_form.
non_attribute_classname_identifiers[] / non_literal_values[]  edge facts.
css_rules[] / css_at_statements[]   full CSS rule inventory for navigation.
```

All paths are repo-relative (`web/src/...`); arrays sorted, object keys
deep-sorted, JSON indent 2 + trailing newline; no timestamps or host paths —
the two-run `cmp` in `run.sh` proves byte-identical determinism.
`css-class-crossindex.md` is a deterministic human-readable view of the same
data.
