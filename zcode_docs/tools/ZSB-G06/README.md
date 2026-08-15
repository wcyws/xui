# ZSB-G06 — Accepted artifact lineage delta

Pure data processing. No product code, no dependencies, one runtime
(`python3`, stdlib only). Everything is read from the git object store via
read-only plumbing (`ls-tree` / `cat-file` / `rev-parse` / `merge-base` /
`diff` / `status`); the working tree is never a source of truth, no ref is
ever modified, and nothing is ever checked out into the real repo.

```
zcode_docs/tools/ZSB-G06/run.sh [out-dir]      # default out: zcode_docs/artifacts/ZSB-G06
zcode_docs/tools/ZSB-G06/selftest.sh           # unit fixtures + gate proof + byte-identity
zcode_docs/tools/ZSB-G06/lineage.py            # implementation (importable for tests)
```

`run.sh` passes the frozen mailbox commit `ca797b86661a501ec52a2206d69280186d3ec42c`
(the PR target tree) and the frozen read-only source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb` to `lineage.py`, whose gate
re-verifies everything — so the build stays re-runnable (byte-identically)
after this task's own commit lands on top of the mailbox commit. Works from
a plain clone or a worktree; `selftest.sh` uses a throwaway
`git clone --shared --no-checkout` (read-only for the source).

## Scope

* **Accepted tree** — every git-tracked path under `zcode_docs/artifacts/**`
  and `zcode_docs/receipts/**` at the frozen mailbox commit (`git ls-tree -r`,
  content from the object store): 255 artifact files + 79 receipt files.
* **Snapshot** — the accepted ZSB-F01 registry's `meta.input_files`
  (`zcode_docs/artifacts/ZSB-F01/registry.json`, frozen sha256
  `1a903e48…d8fb4ba1`): 297 paths at F01's declared mailbox base
  `3ec596f13d83687e4157691b767dabb9d5fd3dee`, each re-verified at that base
  by this run (F01's own `inputs_sha256` digest recomputes). The F01
  freshness ledger (frozen sha256 `c9fe4174…1115579`) is the second declared
  input; both must parse, hash exactly, and agree mechanically
  (equal meta blocks; row/comparison counts; one and the same
  declared-input ledger) or nothing is written.
* **ZSB-F01 is never modified or re-interpreted** — its rows are consumed
  verbatim, and only for blobs whose mailbox sha256 equals the row's sha256.

## Delta model (mechanical, no name-only joins)

Per path (union of the two sets): `added` / `removed` / `unchanged` /
`changed` by set membership + sha256 equality. `batch_f_addition` is true
only for added paths whose producer task ID — parsed from the path by
`zcode_docs/artifacts/(ZSB-Xnn)/…` or `zcode_docs/receipts/(ZSB-Xnn).md` —
matches `ZSB-Fnn`; that is how accepted Batch F additions are mechanically
distinguishable from the F01 snapshot (plus the late Batch E additions,
which are additions but not Batch F). Non-matching producer paths are
recorded `unknown` (none occur).

## Lineage model

One record per tracked path at the mailbox commit: kind (artifact/receipt),
producer task ID, blob sha1 / sha256 / size, F01-snapshot presence, delta
status, and declared inputs. Declared-input edges come from exactly two
labelled sources:

* `zsb-f01-registry-row` — the accepted F01 registry row's declared inputs,
  taken verbatim (only for identical blobs);
* `zsb-g06-mailbox-parse` — the **same fixed F01 allow-list provenance
  rules** (base keys, containers `input_files`/`source_files`/`entries` in
  `provenance.json`, path keys `path`/`webRel`, hash keys
  `sha256`/`sha`/`blob_sha1`, root candidates `''`/`web/`/`zcode_docs/`)
  re-applied to artifact files that are not in the F01 snapshot. Every
  parsed edge is resolved against its declared frozen base and hash-verified
  there (mismatch/missing fails the gate; several verifying roots are
  preserved unresolved as `ambiguous`).

Recognised declared-input containers that no recognised base key pins (the
ZSB-F01 registry/freshness `meta.input_files` themselves) are preserved
verbatim as unresolved declarations (`status=declared_unresolved`) — a base
is never guessed. Containers outside the allow-list (e.g. `inputs` /
`meta.inputs` shapes) are not parsed: those files are recorded honestly as
`none`/`base_only`; intent is never derived. Receipts have no mechanical
declared-input parse rule (F01's row scope is artifacts) — `none`.

`reverse_consumers.json` inverts the resolved edges (input repo path ->
consuming artifacts); the build asserts forward edge count == reverse edge
count and lists every unresolved declaration explicitly. Each resolved edge
also records the input path's presence (blob sha1) at the mailbox commit.

## Provenance gate (all before a single output byte is written)

1. the passed mailbox commit exists, is an ancestor of `HEAD`, and no path
   under the scan prefixes changed between it and `HEAD` except this task's
   own outputs; the working tree is clean outside this task's own paths;
   every scanned path's `HEAD` blob equals its mailbox-commit blob;
2. both declared frozen inputs are present at the mailbox commit, parse as
   JSON and hash exactly to the frozen sha256 values;
3. the two F01 inputs agree mechanically (meta equality, row/comparison
   counts, identical declared-input ledger, `main_head_compared` == the
   frozen source base) and F01's snapshot re-verifies at F01's declared
   mailbox base;
4. delta classification is one-to-one and forward/reverse edge counts agree.

On any failure: exit 1, **no output** (payloads are validated in memory and
written only at the end). `selftest.sh` proves each rejection class (unit
fixtures for the input-consistency checks; repo-level cases via a throwaway
clone: wrong mailbox commit, tampered frozen input at HEAD, missing frozen
input at HEAD, dirty worktree) plus two-run byte-identity.

## Outputs (deterministic: sorted keys, stable explicit sorts, no timestamps/host paths/env)

* `artifacts/ZSB-G06/accepted_delta.json` — snapshot/mailbox summaries, one
  record per path in the union (added/removed/unchanged/changed,
  `batch_f_addition`), counts, additions by producer.
* `artifacts/ZSB-G06/lineage.json` — producer index + one record per mailbox
  path with producer, hashes, snapshot presence, lineage status, declared
  inputs (resolved + unresolved, each labelled with its edge source).
* `artifacts/ZSB-G06/reverse_consumers.json` — resolved input repo path ->
  consumers; unresolved declarations preserved verbatim.
* `artifacts/ZSB-G06/summary.json` — the same meta block (task id, frozen
  commits, every input path + sha256 + verification status), full counts and
  the gate-check table.
