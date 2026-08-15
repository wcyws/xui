# ZSB-F13 — Go callable navigation bundle (join)

Pure deterministic join of three accepted frozen artifacts into one
navigation bundle keyed by canonical production callable. **No Go
compilation, no source re-analysis, no name-only matching, no correctness
or completion conclusion** — a join with full provenance only.

## Inputs (frozen, read from the pinned mailbox blobs)

| artifact | role |
|---|---|
| `zcode_docs/artifacts/ZSB-E01/caller_to_callee.json` | declaration facts, outgoing edges (callers view) |
| `zcode_docs/artifacts/ZSB-E01/callee_to_caller.json` | incoming edges (reverse view) |
| `zcode_docs/artifacts/ZSB-E01/summary.json` | declaration model + count anchors |
| `zcode_docs/artifacts/ZSB-E01/unresolved_dynamic.json` | unresolved/dynamic call sites per caller |
| `zcode_docs/artifacts/ZSB-C01/references.json` | production reference sites |
| `zcode_docs/artifacts/ZSB-E03/test_references.json` | test reference sites + per-test-file counts |

SHA-256 pins for all six inputs (and the mailbox base commit
`3ec596f13d83687e4157691b767dabb9d5fd3dee`) are frozen in `run.sh`/`join.py`.

## Usage

```
./run.sh <repo-checkout> <mailbox-commit> <out-dir>
```

`<repo-checkout>` is any git work tree whose object store contains the
mailbox commit and the producers' declared source bases; inputs are always
read from the pinned blobs of `<mailbox-commit>`, never from a mutable
working tree (so the tool re-runs byte-identically even after this task's
commit lands on top of the mailbox base).

## Provenance gate (no output on any failure)

1. repo is a git work tree; mailbox commit exists and equals the frozen pin;
2. if `HEAD` is the mailbox commit, the tree must be clean;
3. each input is extracted from the pinned blob and its SHA-256 must match;
4. producer metas must agree on `module_path`, `go_directive`,
   `prod_go_file_count`, `prod_go_files_sha256`, `package_count` and the
   package list;
5. source-base compatibility is **recomputed, not trusted**: the scoped
   production-Go hash (`sha256` over `relpath\n<file-sha256>\n` records of
   the non-test, non-vendor, non-sidecar, non-generated `.go` files — the
   producers' own `hashProdFiles` recipe) is recomputed from the git object
   store at **every** distinct declared source base and at the batch source
   base; all must reproduce the identical shared hash. E03's extra scopes
   (test files, `go.mod`, `go.sum`) are recomputed at its base too. Any
   mismatch is a hard stop with no output (Issue stop condition).
6. count reconciliation gates (all hard): universe size == E01
   `declaration_count`; C01/E03 func/method key sets identical with no
   duplicate func/method keys; every E01 caller/callee/unresolved-caller
   key inside the universe; E01 vs C01/E03 declaration positions agree;
   forward and reverse edge maps identical (edges, kinds, site counts,
   sites; totals 984 sites / 676 distinct edges); unresolved category
   counts == summary; C01/E03 site and declaration totals == metas;
   E03 per-test-file sums == meta totals.

## Join rule

Canonical identity is `package_path + receiver + name + kind` (the shared
`declaration_key` model of all three producers). The callable universe is
the func/method declaration key set (C01 and E03 enumerate it identically;
its size equals E01's `declaration_count`). Anything without an exact
identity match stays in `summary.json#unmatched` — it is never joined by
name. Synthetic `<package-init>` callers are preserved under
`init_callers`, not as callable keys. C01/E03 non-callable declarations
(type/var/const) are preserved record-for-record under
`non_callable_declarations` (occurrence suffix `#n` only for the one
duplicated blank-identifier key).

## Output (`artifacts/ZSB-F13/`)

* `callables.json` — `meta` (inputs with hashes + declared bases, source
  base compatibility evidence), `callables` (one dossier per canonical
  callable: `declaration` facts, `callers`, `callees`, `unresolved_calls`,
  `production_references`, `test_references`, each section carrying its
  producer artifact path + SHA-256 + source base), `init_callers`,
  `non_callable_declarations`.
* `summary.json` — same `meta`, `counts`, full per-input `reconciliation`,
  `unmatched` (gate-enforced empty lists for func/method keys) and the 70
  E03 `test_file` records.

Deterministic: all JSON keys sorted, lists sorted by canonical key or site
position, indent 2, trailing newline; no timestamps, host paths or
environment ordering. Two runs produce byte-identical files.

## Runtime

Python 3 stdlib only (`json`, `hashlib`, `re`, `subprocess`, `os`); git is
used read-only to read frozen blobs.
