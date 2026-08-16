# ZSB-I05 — Current accepted mailbox lineage refresh (exact post-H/G08 rescan vs the ZSB-H12 baseline)

Pure data processing. No product code, no dependencies, one runtime
(`python3`, stdlib only). Everything is read from the git object store via
read-only plumbing (`ls-tree` / `cat-file` / `rev-parse` / `merge-base` /
`diff` / `status`); the working tree is never a source of truth, no ref is
ever modified, and nothing is ever checked out into the real repo.

```
zcode_docs/tools/ZSB-I05/run.sh [out-dir]       # default out: zcode_docs/artifacts/ZSB-I05
zcode_docs/tools/ZSB-I05/gate-test.sh           # negative proofs + two-run byte-identity
zcode_docs/tools/ZSB-I05/source-check.sh        # re-verify every resolved edge at its frozen base
zcode_docs/tools/ZSB-I05/refresh.py             # implementation
```

`run.sh` passes the frozen mailbox commit `4c1132bbde7e53c1d1a878986e899f23442e7c33`
(the accepted post-H/G08 mailbox head / PR target tree) and the frozen
read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb` to
`refresh.py`, whose gate re-verifies everything — so the build stays
re-runnable (byte-identically) after this task's own commit lands on top of
the mailbox commit. Works from a plain clone or a worktree; `gate-test.sh`
uses a throwaway `git clone --shared --no-checkout` (read-only for the
source).

## Scope

* **Accepted tree** — every git-tracked path under `zcode_docs/artifacts/**`
  and `zcode_docs/receipts/**` at the frozen mailbox commit (`git ls-tree -r`,
  content from the object store): 451 tracked paths.
* **Baseline** — the accepted ZSB-H12 lineage bundle, frozen at the mailbox
  commit and never rewritten:
  `zcode_docs/artifacts/ZSB-H12/accepted_lineage_refresh.json`
  (sha256 `4a3d1630…42dcde6`) and
  `zcode_docs/artifacts/ZSB-H12/reverse_consumers.json`
  (sha256 `930dfe4c…1a4e1a83`). Both must parse, hash exactly, agree
  mechanically (equal meta/counts; record/edge/unresolved reconciliation;
  the baseline's own forward/reverse inversion re-proves), and the baseline
  must rescan exactly at its own declared mailbox base `bb32a11` (every
  record path exists there with the recorded blob sha1 + sha256).
* **Cross-base fact** — inherited verbatim from the H12 baseline and
  re-verified before any cross-base join: the earlier Batch F source base
  `147231777d3e84e2519df8f27f4166bd506cc8be` is an ancestor of the frozen
  source base `64499df` with a diff touching no production Go file (`*.go`
  outside `zcode_docs/`) and no frozen Web input (`web/**`).

## Delta model (mechanical, no judgment)

Per path (union of the two sets): `added` / `removed` / `unchanged` /
`changed` by set membership + sha256 equality against the ZSB-H12 baseline
records. "Changed" is a byte/hash comparison only. `batch_hg_addition` is
true only for added paths whose producer task ID — parsed from the path by
`zcode_docs/artifacts/(ZSB-Xnn)/…` or `zcode_docs/receipts/(ZSB-Xnn).md` —
matches `ZSB-Hnn` or `ZSB-Gnn`; that is how the accepted post-H12 H01–H12
and G08 merges are mechanically distinguishable from the baseline. The
added/removed/changed sets are independently re-derived by a second route —
`git diff --name-status` between the baseline commit and the mailbox
commit — and must agree exactly or nothing is written. Current frozen
facts: 55 added, 0 changed, 0 removed, 396 unchanged.

## Lineage model (refresh of the H12 model; prior lineage retained verbatim)

One record per tracked path at the mailbox commit: kind
(artifact/receipt), producer task ID, blob sha1, sha256, size, H12 baseline
presence/hashes, delta status, and declared-input lineage. For identical
blobs the accepted ZSB-H12 lineage is retained **verbatim** — every
declared/resolution edge field — with the ZSB-H12 edge source preserved as
`h12_lineage_source` (and H12's own `g06_lineage_source` chain carried
through); only input presence is refreshed against this mailbox commit.
Artifacts whose blob is not in the H12 baseline (added or changed) get the
same fixed ZSB-F01 allow-list provenance parse re-applied; receipts have no
parse rule (`none`); a base is never guessed; unresolved/ambiguous
declarations are preserved explicitly.
