# ZSB-F01 — Accepted artifact registry and freshness ledger

Pure data processing. No product code, no dependencies, one runtime
(`python3`, stdlib only). Everything is read from the git object store via
plumbing (`ls-tree` / `cat-file` / `rev-parse`); the working tree is never a
source of truth.

```
zcode_docs/tools/ZSB-F01/run.sh [out-dir]     # default out: zcode_docs/artifacts/ZSB-F01
zcode_docs/tools/ZSB-F01/selftest.sh          # fixtures + gate proof + byte-identity
zcode_docs/tools/ZSB-F01/registry.py          # implementation (importable for tests)
```

`run.sh` asserts `origin/main` == recorded main head
`64499dfa7abd49c73d9ecd6303c161071d4614cb` (the run aborts if main drifts;
the compared head is always the recorded constant) and then invokes
`registry.py`, whose gate re-verifies the mailbox lineage — so the build stays
re-runnable (byte-identically) after this task's own commit lands on top of
the mailbox base `3ec596f13d83687e4157691b767dabb9d5fd3dee`.

## Scope

* **Accepted input set** — every git-tracked blob under `zcode_docs/artifacts/**`
  and `zcode_docs/receipts/**` at the mailbox base (228 artifact files +
  69 receipt files = 297; each recorded with sha256 in `meta.input_files`).
  No unaccepted PR/branch input can enter: the set is `git ls-tree` at the
  frozen commit and nothing else.
* **Rows** — one per accepted artifact file (228). Producer ID is parsed from
  the path (`zcode_docs/artifacts/(ZSB-XXnn)/…`); a non-matching path would be
  recorded as `unknown` (none occur).

## Provenance parsing (fixed allow-list, never inferred)

Embedded source base, per artifact file, from:

* JSON: string values under keys `source_base`, `source_base_commit`,
  `source_commit`, `base_commit`, `commit` in the containers `<root>`,
  `meta`, `provenance`, `meta.provenance`. Several distinct values in one
  file ⇒ `ambiguous` (recorded, not resolved).
* Text/TSV: a `# source_base=<40-hex>` comment line within the first 10 lines.

Declared per-file inputs, per artifact file, only from recognised containers:

* `meta.input_files` / `input_files` — entries with one path key
  (`path` repo-relative or `webRel` web-relative) and one hash key
  (`sha256` / `sha` / `blob_sha1`);
* `meta.source_files` / `source_files` — same shape (ZSB-B17 uses `blob_sha1`);
* `entries` in a file literally named `provenance.json` (ZSB-A12 input
  manifest shape; each entry pins its own `source_base`).

Anything else — aggregate-only hashes (`prod_go_files_sha256`, `input_sha256`,
…), body data tables, free text — is **not** an input declaration; the file is
recorded honestly (`base_only` or `none`) and its freshness status is
`unknown`. Intent is never derived.

**Path resolution** — a declared path is resolved against its frozen base by
trying root candidates `""`, `web/`, `zcode_docs/` (only `web/` for `webRel`)
in that fixed order and keeping the unique candidate whose blob hash equals
the declared hash:

* no candidate exists ⇒ gate failure (missing declared input);
* a candidate exists but no hash matches ⇒ gate failure (hash mismatch);
* several candidates verify ⇒ mechanically ambiguous ⇒ `unknown`.

## Freshness model (statuses only, no judgements)

Per declared input: the exact referenced blob at the declared source base vs
the same path at the recorded current main HEAD.

| status | meaning |
|---|---|
| `unchanged` | same blob (same git OID) at base and main head |
| `changed` | present at both, different blob |
| `missing` | path absent at main head |
| `unknown` | provenance not mechanically parseable / ambiguous |

File-level status: the single status when all of a file's comparable declared
inputs agree, else `mixed`; files with no comparable declared inputs are
`unknown`. `freshness.json` additionally reports the fact
`main_head_zcode_docs_tracked_files` (0 at the compared head), which explains
the `missing` class mechanically.

## Provenance gate (all before a single output byte is written)

1. declared mailbox base is an ancestor of `HEAD`, and no path under the scan
   prefixes changed between the mailbox base and `HEAD` except this task's own
   outputs;
2. working tree clean outside this task's own output paths;
3. every scanned path's `HEAD`/index blob equals its pinned mailbox-base blob;
4. recorded main HEAD commit exists in the object store;
5. every declared input resolves and hash-verifies at its exact frozen base
   (mismatch / missing / malformed artifact JSON / malformed container all
   fail);
6. row set reconciles exactly with `git ls-tree` at the mailbox base.

On any failure: exit 1, **no output** (outputs are validated in memory and
written only at the end). `selftest.sh` proves each rejection class plus the
four status classes through `classify_declared_input`, the same function the
production path uses, against scratch repos under `/tmp` (never committed).

## Outputs (deterministic: sorted everywhere, no timestamps/host paths/env)

* `artifacts/ZSB-F01/registry.json` — `meta` (task id, bases, input manifest
  with sha256 + `inputs_sha256`, counts, parse rules) + one row per artifact
  file with producer/path/size/sha256, embedded source base, declared inputs.
* `artifacts/ZSB-F01/registry.tsv` — 12 fixed columns, one row per artifact
  file; fields can never contain tab/newline and rows never end in a tab.
* `artifacts/ZSB-F01/freshness.json` — per-declared-input comparison ledger
  (declared + resolved path, hashes, base/main blob OIDs, status), status
  counts, and the explicit `unknown_provenance_files` list.
