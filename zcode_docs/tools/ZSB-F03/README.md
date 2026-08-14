# ZSB-F03 — Go interface implementer-use dossier (pure join)

Deterministic join of the two accepted upstream artifacts — **no new source
analysis, no re-type-checking, no name-only matching**:

- **ZSB-C01** `zcode_docs/artifacts/ZSB-C01/references.json` — production Go
  declaration → production reference-site reverse index (go/types object
  identity, production files only).
- **ZSB-C02** `zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json` —
  `(interface, named type, form)` satisfaction matrix decided by the canonical
  `go/types` method-set predicates (`types.Implements(T, I)` /
  `types.Implements(*T, I)`).

The join reads both inputs **as git blobs at the frozen mailbox base**
(`3ec596f13d83687e4157691b767dabb9d5fd3dee`), never from the mutable working
tree, and pins the F-batch frozen source base
`147231777d3e84e2519df8f27f4166bd506cc8be`.

## What it emits

`zcode_docs/artifacts/ZSB-F03/interfaces.json`:

- `meta` — task id, frozen source/mailbox bases, input artifact paths with
  SHA-256 hashes of the mailbox-base blobs, the declared-and-recomputed scoped
  production Go input hash, the join/symbol/pair key models, resolution model,
  preservation and labeling-prohibition statements, and full counts.
- `symbols[]` — every distinct named symbol occurring as a satisfaction
  endpoint (95): symbol key `<package import path>|<name>`, the ZSB-C02
  declaration facts (kind, file, line, `test_only`), endpoint occurrence
  counts, and the C01 resolution:
  - `matched` — exact C01 `kind=type` production declaration record exists;
    carries the C01 declaration key/column, a `position_agrees_with_c02` flag
    (verified, run stops on disagreement), `reference_count` and the verbatim
    sorted `reference_sites` (`{file, line, column, how}`).
  - `unmatched` — explicit `reason_code` (every unmatched symbol is flagged
    `test_only` by ZSB-C02, i.e. declared in a `*_test.go` file), zero
    reference sites, never guessed.
- `interfaces[]` — the 26 production interface declarations: declaration
  facts, C01 resolution, exact production reference sites, satisfaction pair
  count/keys, per-form split, distinct endpoint-type count, and
  production/test context split.
- `satisfaction_pairs[]` — all 126 ZSB-C02-verified pairs: interface and type
  symbol keys, `form` (value/pointer) and `test_only` preserved verbatim, the
  verbatim endpoint objects and `required`/`provided` method-set renderings
  (the go/types identities), plus both endpoints' C01 resolution.

`zcode_docs/artifacts/ZSB-F03/summary.json` — the same provenance `meta`
(inputs + hashes) and counts, the 26 production-interface satisfaction
summaries, the 50 unmatched symbols, and the verified facts.

No provider / implementer-of-record / required-implementation classification
is emitted anywhere. The value/pointer distinction is the producer's `form`
field, preserved verbatim on every pair.

## Join key

The only join key is the exact pair (**package import path, declared name**)
from ZSB-C02 endpoint objects, resolved against ZSB-C01 declaration records
keyed `(package_path, receiver="", name, kind="type")`. Reflexive interface
pairs (`I` satisfies `I`) resolve to a single symbol. When both artifacts
record a declaration position for the same symbol the positions must agree or
the run stops. `TxRunner` is declared in two packages and therefore yields two
distinct symbols. Name-only matching across packages is never performed; a
duplicate key under the join is an ambiguity that stops the run.

## Provenance gate (mandatory, before any output exists)

`join.py -source <checkout> -mailbox-base <sha> -source-base <sha> -out <dir>`
verifies, in order:

1. `-source` is inside a git work tree;
2. `git rev-parse HEAD` exactly equals `-mailbox-base`;
3. `git status --porcelain` is empty;
4. both input artifacts exist **as blobs at the mailbox base** (`git show`);
5. both parse as JSON and declare the expected producer meta fields
   (task ids, source base, module, directive, scoped Go input hash/count);
6. both declare the **same** `source_base_commit` and the **same**
   `prod_go_files_sha256` over the same file count;
7. that shared hash is **independently recomputed from git blobs at
   `-source-base`** using ZSB-C01's production selection (tracked `*.go`,
   excluding `*_test.go`, `vendor/`, `zcode_docs/`, generated files) and must
   match with the same count (83 files).

Additionally the join stops (exit 1, no output) if the production interface
count is not 26 or the pair count is not 126 (the Issue's frozen totals), if a
symbol key is ambiguous, or if ZSB-C02 records are not in their documented
sort order.

On any failure it exits nonzero and writes **no** output directory.

## Determinism

Pure function of the two input blobs plus frozen constants. All lists are
explicitly sorted (symbols and interfaces by package path then name; pairs in
ZSB-C02's own record order, asserted equal; sites verbatim in C01 order).
Python 3 stdlib only. Stable 2-space JSON indent, LF endings, trailing
newline; no timestamps, absolute paths, host names or environment-derived
values.

## Files

- `join.py` — the gated deterministic join (python3 stdlib only).
- `run.sh` — two independent clean clones at the mailbox base, join in each,
  `cmp` both outputs byte-identical, copy into `artifacts/ZSB-F03/`, print
  SHA-256s.
- `gate-test.sh` — six mismatch-rejection cases (wrong HEAD, missing input,
  dirty tree, incompatible declared hash, malformed JSON, missing args), each
  proving nonzero exit with no output.

## Usage

```sh
cd zcode_docs/tools/ZSB-F03
./run.sh                      # two-run byte-identity + write artifacts
./gate-test.sh                # rejection proofs
python3 join.py -source <clean-checkout-at-mailbox-base> \
                -mailbox-base 3ec596f13d83687e4157691b767dabb9d5fd3dee \
                -source-base  147231777d3e84e2519df8f27f4166bd506cc8be \
                -out /tmp/f03-out
```
