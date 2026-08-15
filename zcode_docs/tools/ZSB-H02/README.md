# ZSB-H02 — Go construction-site declaration navigation (exact-identity join)

Pure mechanical join (python3 stdlib only, no Go compilation, no network) of
the two accepted navigation bundles into ONE construction-site lookup that
attaches every ZSB-F07 composite literal to the exact named-type declaration
and the exact enclosing callable declaration, keyed by the ZSB-F07 literal
position `file:line:column` (unique per file):

| producer | records brought into the lookup |
|---|---|
| `ZSB-F07` (`composite_literals.json`) | 329 composite-literal construction sites (named_xui 291, named_external 3, anonymous 35; keyed 173, empty 141, positional 15) |
| `ZSB-G01` (`declarations.json`) | 836 canonical declarations (`package_path\|receiver\|name\|kind\|file:line:column`) serving as the join target for the literal's `named_type` and `callable` identity blocks |

The lookup is navigation data only. No ownership, contract, provider,
consumer, layering, architecture, correctness or coverage conclusion is
drawn; nothing is inferred that the producers did not already state.

## Identity and join rules

- Site key: repo-relative `file:line:column` of the ZSB-F07 CompositeLit
  node (the producer's `literal_key` convention). Duplicate site keys are a
  hard stop.
- A ZSB-F07 `named_type` identity block (type_class=named_xui) joins a
  ZSB-G01 declaration ONLY on exact canonical identity: `package_path` +
  `receiver('')` + `name` + `kind` AND exact position agreement
  (`file`, `line`, `column`) — i.e. the full ZSB-G01 canonical key.
- A ZSB-F07 `callable` identity block of kind `func`/`method` joins under
  the same exact-identity rule (the innermost enclosing callable, per the
  ZSB-F07 callable model).
- **No join is ever made by name or package alone**: same
  package/receiver/name in ZSB-G01 with a differing kind or position is a
  hard stop (inconsistent frozen inputs ⇒ exit 1, no output).
- Records with no stable declaration identity are kept explicit — never
  joined, never guessed, never dropped — with `null` references in the
  site entry and a verbatim `unmatched.json` listing with evidence:
  - `named_external` types (3): declared outside the XUI module; ZSB-G01
    holds no such declaration (frozen facts: `ssh.ClientConfig` literals).
  - `anonymous` types (35): unnamed map/slice/struct types carry no
    named-type identity at all.
  - `package_init` enclosing callables (14): package initialization is
    not a Go declaration; ZSB-F13/ZSB-G01 classify `<package-init>` as a
    synthetic never-keyed record (none of the three F07 package_init
    packages even has an F13 init-caller record).
  - `func_lit` enclosing callables (1): a function literal has no
    package-level declaration identity.
  - unresolved sections (exact-identity lookup found no ZSB-G01 record):
    0 on both axes in the frozen facts; the sections exist and stay
    explicit should that ever change.
- The two join axes are orthogonal and each reconciles to the full site
  count (329): named-type axis 291 joined + 35 anonymous + 3 external;
  enclosing-callable axis 314 joined + 14 package_init + 1 func_lit.

## Provenance gate (runs before any output byte; failure = exit 1, no output)

1. `--repo` is a git work tree; the pinned mailbox commit
   `bb32a11bc4c29a29c67a3d7b8e388519db60f804` exists (an explicit
   `--mailbox` argument is checked against the same rules).
2. If the checkout sits exactly at the mailbox commit, every frozen input
   path in the working tree must hash to its pin (refuses uncommitted
   tampering of a plain checkout).
3. Both frozen inputs are extracted from the mailbox commit's **blobs**
   (`git show <commit>:<path>`, never a mutable working tree) into a
   task-private `mktemp` scratch dir (removed on exit) and their SHA-256
   must equal the frozen pins; both must parse as JSON.
4. Structural integrity (from the frozen bytes only): ZSB-F07 literal-model
   self-consistency (class rebuild from type_class+type_kind, form rebuild
   from element counts, keyed+positional=element_count, named/external/
   anonymous block presence rules, struct_fields presence rule, callable
   kind/name rules, site-key uniqueness, declared sort order,
   `literal_count` reconciliation) and ZSB-G01 canonical-key rebuild plus
   declared-count reconciliation.

Stop conditions: any gate failure, an identity disagreement between the
producers, or a duplicate site key ⇒ exit 1, no output written or replaced.

## Determinism

Output depends only on the frozen input bytes: JSON with sorted keys,
explicit stable sorts for every array, indent 2, trailing newline. No
timestamps, no host paths, no environment data, no runtime versions. Two
fresh isolated runs are byte-identical to each other and to the committed
artifacts (also proven from a plain `git clone --no-local` checkout).

## Files

- `join.py` — the gated deterministic joiner (`--repo`, `--mailbox`,
  `--out-dir`).
- `run.sh` — reproducer wrapper; prints output sha256s.
- `gate-test.sh` — proves the gate refuses tampered-on-disk, committed-
  tampered, missing and unknown-mailbox inputs (exit 1, no output).
- `source-check.sh` — verifies EVERY site position (329) and every
  referenced declaration position (217 distinct) against the frozen
  read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb` git
  blobs (elided literals must sit on `{`; spelled type expressions must
  token-match `static_type` modulo package qualifiers; declaration names
  must match with identifier boundaries), recomputes literal nesting from
  the source by brace matching, and prints a representative
  keyed/positional/empty/nested/external/anonymous/package_init/func_lit/
  elided table.
- `../../artifacts/ZSB-H02/construction_sites.json` — the lookup: `meta`,
  `counts`, `construction_sites` (329 keyed sites).
- `../../artifacts/ZSB-H02/unmatched.json` — every explicit non-join
  (anonymous, external, package-init, func-lit, unresolved) with evidence.
- `../../artifacts/ZSB-H02/summary.json` — provenance + reconciliation
  counts (every input record accounted for exactly once; no silent drops;
  no duplicate keys; no guessed joins).
- `../../receipts/ZSB-H02.md` — frozen inputs, verification commands and
  raw evidence.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H02
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # negative provenance proofs
./source-check.sh                          # full position source-check
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/construction_sites.json" "$B/construction_sites.json"
cmp "$A/unmatched.json" "$B/unmatched.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
