# ZSB-E16 — CSS selector to literal class consumer cross-index

Offline navigation map from **CSS class selectors** defined in the tracked
`web/src` CSS file(s) to the **literal class tokens** consumed by `className`
attributes in the tracked `web/src` `.ts`/`.tsx` files, at the frozen
read-only source base `772d0bb93401e62d52b9eaa272c89b810f413de6`
(issue wcyws/xui #453, task ZSB-E16).

Dependency-free: pure Node built-ins + read-only `git`. No `node_modules`, no
npm install, no package.json.

## What it does

- CSS: masks comments/strings, walks the rule tree (top level, grouping
  at-rules, `@keyframes`), and records every `.class` occurrence of every
  comma-separated selector with exact `file:line:column` positions
  (compound selectors like `.a.b .c` contribute each class; functional
  pseudo arguments such as `:not(.x)` count; `@keyframes` preludes are
  recorded as `keyframes_selector` rules).
- TS/TSX: masks comments/strings/templates/regex, finds `className`
  attributes (identifier not preceded by `.`, followed by `=`), and extracts
  literal consumers:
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

On any failure it exits `1` and writes **no** artifact.

## Stop conditions honored

An unterminated CSS comment/string, CSS brace underflow/leftover braces, or
an unterminated TS comment/string/template/interpolation/regex makes the
analyzer exit `1` with **no artifact written**. Unmatched entries are never
labeled unused, dead or erroneous.

## Files

- `analyze.mjs` — the analyzer (also renders the deterministic markdown view).
- `run.sh` — runs the analyzer twice (once against the read-only frozen
  checkout `/work/zcode-wt/src-E`, once against an independent fresh
  `git clone` of the same commit) into two fresh temp out-dirs, `cmp`s both
  outputs byte-for-byte, and only then copies them into the final out-dir.
- `gate-mismatch-test.sh` — provenance mismatch-rejection proof (wrong HEAD,
  dirty tree, non-git dir; each must exit 1 and write no artifact).

## Usage

```sh
./run.sh [<source-checkout> [<source-commit> [<out-dir>]]]
# defaults: /work/zcode-wt/src-E  772d0bb…  ../../artifacts/ZSB-E16

./gate-mismatch-test.sh        # provenance rejection proof

node analyze.mjs <source> <source-commit> <out-dir>   # direct single run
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
