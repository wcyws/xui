# ZSB-H12 — Accepted mailbox lineage refresh (exact H-base rescan vs the ZSB-G06 baseline)

Pure data processing. No product code, no dependencies, one runtime
(`python3`, stdlib only). Everything is read from the git object store via
read-only plumbing (`ls-tree` / `cat-file` / `rev-parse` / `merge-base` /
`diff` / `status`); the working tree is never a source of truth, no ref is
ever modified, and nothing is ever checked out into the real repo.

```
zcode_docs/tools/ZSB-H12/run.sh [out-dir]       # default out: zcode_docs/artifacts/ZSB-H12
zcode_docs/tools/ZSB-H12/gate-test.sh           # negative proofs + two-run byte-identity
zcode_docs/tools/ZSB-H12/source-check.sh        # re-verify every resolved edge at its frozen base
zcode_docs/tools/ZSB-H12/refresh.py             # implementation
```

`run.sh` passes the frozen mailbox commit `bb32a11bc4c29a29c67a3d7b8e388519db60f804`
(the accepted H base / PR target tree) and the frozen read-only source base
`64499dfa7abd49c73d9ecd6303c161071d4614cb` to `refresh.py`, whose gate
re-verifies everything — so the build stays re-runnable (byte-identically)
after this task's own commit lands on top of the mailbox commit. Works from
a plain clone or a worktree; `gate-test.sh` uses a throwaway
`git clone --shared --no-checkout` (read-only for the source).

## Scope

* **Accepted tree** — every git-tracked path under `zcode_docs/artifacts/**`
  and `zcode_docs/receipts/**` at the frozen mailbox commit (`git ls-tree -r`,
  content from the object store): 396 tracked paths.
* **Baseline** — the accepted ZSB-G06 lineage bundle, frozen at the mailbox
  commit and never rewritten: `zcode_docs/artifacts/ZSB-G06/lineage.json`
  (sha256 `fec3800…2381c30`) and
  `zcode_docs/artifacts/ZSB-G06/reverse_consumers.json` (sha256
  `a81d4b2…d8dd38`). Both must parse, hash exactly, agree mechanically
  (equal meta/counts; record/edge/unresolved reconciliation; the baseline's
  own forward/reverse inversion re-proves), and the baseline must rescan
  exactly at its own declared mailbox base `ca797b8` (every record path
  exists there with the recorded blob sha1 + sha256).
* **Cross-base fact** — the earlier Batch F source base
  `147231777d3e84e2519df8f27f4166bd506cc8be` is re-verified to be an
  ancestor of the frozen source base `64499df` with a diff touching no
  production Go file (`*.go` outside `zcode_docs/`) and no frozen Web input
  (`web/**`) before any cross-base join.

## Delta model (mechanical, no judgment)

Per path (union of the two sets): `added` / `removed` / `unchanged` /
`changed` by set membership + sha256 equality against the ZSB-G06 baseline
records. "Changed" is a byte/hash comparison only. `batch_fg_addition` is
true only for added paths whose producer task ID — parsed from the path by
`zcode_docs/artifacts/(ZSB-Xnn)/…` or `zcode_docs/receipts/(ZSB-Xnn).md` —
matches `ZSB-Fnn` or `ZSB-Gnn`; that is how accepted Batch F/G merges are
mechanically distinguishable from the baseline. The added/removed/changed
sets are independently re-derived by a second route —
`git diff --name-status` between the baseline commit and the mailbox
commit — and must agree exactly or nothing is written. Current frozen
facts: 62 added, 0 changed, 0 removed, 334 unchanged.

## Lineage model (refresh of the G06 model; prior lineage retained verbatim)

One record per tracked path at the mailbox commit: kind (artifact/receipt),
producer task ID, blob sha1 / sha256 / size, G06-baseline presence, delta
status, and declared inputs. Declared-input edges come from exactly two
labelled sources:

* `zsb-g06-baseline-row` — the accepted ZSB-G06 lineage record's declared
  inputs, taken verbatim (only for identical blobs — `unchanged` paths);
  the original ZSB-G06 edge source (`zsb-f01-registry-row` or
  `zsb-g06-mailbox-parse`) is preserved per edge as `g06_lineage_source`,
  and input presence is refreshed against this mailbox commit;
* `zsb-h12-mailbox-parse` — the **same fixed ZSB-F01 allow-list provenance
  rules** (base keys, containers `input_files`/`source_files`/`entries` in
  `provenance.json`, path keys `path`/`webRel`, hash keys
  `sha256`/`sha`/`blob_sha1`, root candidates `''`/`web/`/`zcode_docs/`)
  re-applied to artifact files whose blob is not in the baseline (added or
  changed). Every parsed edge is resolved against its declared frozen base
  and hash-verified there (mismatch/missing fails the gate; several
  verifying roots are preserved unresolved as `ambiguous`). A changed path
  additionally retains the prior G06 lineage block verbatim under
  `g06_baseline_lineage_retained` (none occur at this base).

Recognised declared-input containers that no recognised base key pins are
preserved verbatim as unresolved declarations (`status=declared_unresolved`)
— a base is never guessed. Containers outside the allow-list are not
parsed: those files are recorded honestly as `none`/`base_only`; intent is
never derived. Receipts have no mechanical declared-input parse rule —
`none`.

`reverse_consumers.json` inverts the resolved edges (input repo path ->
consuming artifacts); the build asserts forward edge count == reverse edge
count and lists every unresolved declaration explicitly. Each resolved edge
also records the input path's presence (blob sha1) at the mailbox commit.

## Provenance gate (all before a single output byte is written)

1. the passed mailbox commit exists, is an ancestor of `HEAD`, and no path
   under the scan prefixes changed between it and `HEAD` except this task's
   own outputs; the working tree is clean outside this task's own paths;
   every scanned path's `HEAD` blob equals its mailbox-commit blob;
2. both declared frozen inputs (ZSB-G06 lineage.json +
   reverse_consumers.json) are present at the mailbox commit, parse as JSON
   and hash exactly to the frozen sha256 values;
3. the two ZSB-G06 inputs agree mechanically and the baseline rescans
   exactly at its declared mailbox base (blob hashes re-verified from the
   object store; the baseline's own forward/reverse edge equality re-proven);
4. the cross-base fact holds (F base ancestor of the source base; no
   production Go / web file in their diff);
5. delta classification is one-to-one, confirmed by the independent
   tree-diff route, and forward/reverse edge counts agree.

On any failure: exit 1, **no output** (payloads are validated in memory and
written only at the end). `gate-test.sh` proves each rejection class
(unknown mailbox commit; tampered frozen input; missing frozen input; dirty
worktree; accepted-input drift mailbox->HEAD) plus two-run byte-identity.

## Outputs (deterministic: sorted keys, stable explicit sorts, no timestamps/host paths/env)

* `artifacts/ZSB-H12/accepted_lineage_refresh.json` — baseline/mailbox
  summaries, one delta record per path in the union
  (added/removed/unchanged/changed, `batch_fg_addition`), producer index,
  and one lineage record per mailbox path with producer, hashes, baseline
  presence, lineage status, declared inputs (resolved + unresolved, each
  labelled with its edge source).
* `artifacts/ZSB-H12/reverse_consumers.json` — resolved input repo path ->
  consumers; unresolved declarations preserved verbatim.
* `artifacts/ZSB-H12/summary.json` — the same meta block (task id, frozen
  commits, every input path + sha256 + verification status), full counts and
  the gate-check table.

Every artifact's meta records task ID `ZSB-H12`, source base
`64499df…`, mailbox commit `bb32a11…`, both frozen input paths + sha256,
the re-verified G06 baseline facts and the cross-base check result.

## Quick start

```sh
cd zcode_docs/tools/ZSB-H12
./run.sh                                   # regenerate committed artifacts
./gate-test.sh                             # 5 negative cases + determinism
./source-check.sh                          # every resolved edge re-verified
# determinism: two fresh isolated runs must be byte-identical
A=$(mktemp -d) ; B=$(mktemp -d)
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$A" >/dev/null
./run.sh "$PWD/../../.." bb32a11bc4c29a29c67a3d7b8e388519db60f804 "$B" >/dev/null
cmp "$A/accepted_lineage_refresh.json" "$B/accepted_lineage_refresh.json"
cmp "$A/reverse_consumers.json" "$B/reverse_consumers.json"
cmp "$A/summary.json" "$B/summary.json"
rm -rf "$A" "$B"
```
