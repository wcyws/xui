# ZSB-G02 — Go constant navigation bundle (join)

Pure deterministic join of four accepted frozen artifacts into one
**constant navigation bundle**: every ZSB-F05 constant declaration and
resolved use, and every unresolved-dynamic reference, attached to the exact
ZSB-F13 callable / ZSB-F14 type navigation identities. **No Go compilation,
no source re-analysis for facts, no name-only matching, no correctness or
completion conclusion** — a join with full provenance only.

## Inputs (frozen, read from the pinned mailbox blobs)

| artifact | role |
|---|---|
| `zcode_docs/artifacts/ZSB-F05/constants.json` | constant declarations (kind, value text, block/iota facts) + resolved uses |
| `zcode_docs/artifacts/ZSB-F05/unresolved_dynamic.json` | unresolved/dynamic constant reference sites (external / universe) |
| `zcode_docs/artifacts/ZSB-F13/callables.json` | callable universe + non-callable declaration identities |
| `zcode_docs/artifacts/ZSB-F14/types.json` | canonical named-type universe |

SHA-256 pins for all four inputs and the mailbox base commit
`ca797b86661a501ec52a2206d69280186d3ec42c` are frozen in `run.sh`/`join.py`.

## Usage

```
./run.sh <repo-checkout> <mailbox-commit> <out-dir>
```

`<repo-checkout>` is any git work tree whose object store contains the
mailbox commit and the producers' declared source bases; inputs are always
read from the pinned blobs of `<mailbox-commit>` (which must equal the frozen
pin), never from a mutable working tree — so the tool re-runs byte-identically
even after this task's commit lands on top of the mailbox base. Working from
a plain clone is fine (`git clone --no-local` + `git checkout <mailbox>`).

`./gate-test.sh [<repo-root>]` proves the negative side: tampered extracted
input, missing extracted input and a non-pinned mailbox commit each fail with
no artifact written, while working-tree junk at the pinned base still yields
byte-identical artifacts.

## Provenance gate (no output on any failure)

1. repo is a git work tree; mailbox commit exists and equals the frozen pin;
2. if `HEAD` is the mailbox commit, the tree must be clean;
3. each input is extracted from the pinned blob and its SHA-256 must match;
4. producer scope compatibility is **recomputed, not trusted**: the scoped
   production-Go hash (sha256 over `relpath\n<file-sha256>\n` records of the
   83 non-test, non-vendor, non-sidecar, non-generated `.go` files — the
   producers' own recipe) is recomputed from the git object store at **every**
   distinct declared producer source base **and at the batch source base**
   `64499df…`; all must reproduce the identical declared hash
   `400464d5f4995e2e46a75434d085d494750fe64db3116f50ad78fd1d15a016e8`
   (this is what licenses reading qualifier-resolution evidence at the batch
   source base);
5. ZSB-F05 internal reconciliation (declared vs observed counts, per-constant
   `use_count`, scope/`enclosing_function` consistency, external/universe
   category counts);
6. join gates (all hard): the joined package-level constants must be exactly
   the ZSB-F13 const universe (219, set equality both directions); for every
   joined constant the ZSB-F05 use-site set must equal the ZSB-F13
   `production_references` site set of that declaration exactly
   (bidirectional); every untyped constant must carry an `untyped *`
   basic kind; every typed constant resolves uniquely or is explicitly
   unmatched;
7. frozen-source position checks: sampled package-level / typed / untyped /
   local declarations, a resolved use site, the joined ZSB-F13 callable
   declaration line, the joined ZSB-F14 type declaration line and two
   unresolved sites (external + universe) are re-verified line-by-line
   against the blobs of the batch source base; any mismatch is a hard stop.

## Join rule (exact stable identifiers only)

| edge | identity |
|---|---|
| constant declaration → ZSB-F13 `non_callable_declarations` const record | exact tuple `package_path + name + file + line + column` |
| enclosing/use-site function → ZSB-F13 `callables` | canonical `package_path + receiver + name + kind` **and** exact declaration position agreement |
| typed constant type text → ZSB-F14 type | canonical `package_path + "." + name` after exact qualifier resolution (declaring package's own declared name, or a package imported by the declaring file matched by declared package name; unique ZSB-F14 hit required) |

Name-only matching is never used. Function-local constants (no package-level
ZSB-F13 identity) join through their enclosing callable instead. Constant
sites outside every top-level function (`var_init`/`const_init` contexts)
have no callable identity and stay explicitly unmatched (a ZSB-F13 synthetic
`<package-init>` caller is recorded as evidence only, never joined).
External (`flag.ContinueOnError`, …) and universe (`true`/`false`/`iota`)
referenced constants have no XUI identity by scope and stay explicitly
unmatched.

## Output (`artifacts/ZSB-G02/`)

* `constants.json` — `meta` (inputs with hashes + declared bases, recomputed
  source-base compatibility evidence, join model), `counts`, `constants`
  (one dossier per ZSB-F05 constant: declaration, preserved F05 facts, F13
  declaration identity, F14 type identity, enclosing callable, per-use
  navigation), `unresolved_dynamic` (all 166 entries preserved verbatim with
  site navigation + referenced-constant identity disposition).
* `unmatched.json` — explicit records with machine-readable reasons for every
  identity that did not join (8 local declarations, 8 typed-constant types,
  23 use sites, 8 unresolved sites, 166 referenced-constant identities).
* `summary.json` — same `meta`, `counts`, full `reconciliation`
  (including the disposition table proving every record is joined or
  explicitly unmatched) and the 9 frozen-source `checks`.

Deterministic: all JSON keys sorted, lists sorted by canonical key or site
position, indent 2, trailing newline; no timestamps, host paths or
environment ordering. Two runs produce byte-identical files.

## Runtime

Python 3 stdlib only (`json`, `hashlib`, `re`, `subprocess`, `os`, `sys`);
git is used read-only to read frozen blobs.
