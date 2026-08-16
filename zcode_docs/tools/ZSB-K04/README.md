# ZSB-K04 tool — Go callable → repository-path history navigation (issue #581)

One navigation join per accepted production callable: the ZSB-J01
callable's declaration file (`canonical.position.file`, a
repository-relative path) is joined to a ZSB-J05 repository-relative path
key **only when the two path strings are byte-equal**. The joined record
carries the J01 callable evidence verbatim and the J05 path
history/accepted-lineage record verbatim. Navigation only — no ownership,
churn, risk or freshness judgment anywhere; no basename, prefix,
case-fold, similarity or nearest-node join exists.

## Frozen inputs (sha256-pinned in `build.py`; any mismatch → exit 1, no output)

| task | artifact | sha256 |
|---|---|---|
| ZSB-J01 | `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | `8d079394…133` |
| ZSB-J05 | `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743…a4a` |

Join keys learned from the inputs themselves: J01 keys are
`package_path\|receiver\|name\|kind\|file:line:column` (rebuilt from each
record's `canonical` fields; the declaration file is
`canonical.position.file`), and J05 keys are the exact repository-relative
paths of its `paths` mapping (585 = G09 348 ∪ I04 236 ∪ I05-input 336).

## Bases

- mailbox/input base `eb03d87ab816e15115adffad8e271519542c1aab`
  (worktree HEAD; `verify.py` re-reads both inputs from this commit's git
  blobs);
- read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb`
  (context only, never modified; used by `source-check.sh`).

## Build-time gates (all hard stops: exit 1, nothing written)

1. presence + pinned sha256 of both inputs (byte-exact, before parsing);
2. parse with duplicate-object-key detection (duplicate key = stop);
3. ZSB-J01 key-universe rebuild: every one of the 422 spine keys rebuilt
   byte-exactly from its `canonical` fields; record count equal to the
   input's own `counts.neighborhoods_keyed`; `by_kind` recomputed; the
   embedded `i01_dossier.canonical`, `test_references` declaration
   position/identity, `signature_facts` zsb_g01 record key and
   `runtime_facets` identity/declaration must agree with the canonical;
   `call_neighborhood` site-count sums recomputed;
4. ZSB-J05 path-universe rebuild: `len(paths)` equal to the input's own
   `counts.union_paths`; per-producer present flags recomputed and equal to
   the input's own `counts.union_by_producer_view`; path-key format sanity;
   ZSB-G09 present records must carry `b01_tree`/`b07_last_touch`/
   `b08_commit_join`;
5. exact byte-equal path join only; a mechanical near-miss scan HARD-STOPS
   when an unjoined declaration file and an unmatched J05 path differ only
   by a trailing slash, letter case, a leading `./` or a doubled `/`
   (never a silent non-join);
6. cross-producer identity agreement (mechanical, no judgment): every
   callable's J01 `g09_file_join` provenance must agree with the J05
   ZSB-G09 presence on the joined path, and `file_last_touch` must equal
   the J05 `b07_last_touch` byte-for-byte (this also catches a
   self-consistently dropped path);
7. full accounting: joined callables + unmatched == 422 J01 callables;
   matched paths + unmatched == 585 J05 paths; every callable attached
   exactly once across both output views; no silent drop, no duplicate
   attach.

`--unsafe-skip-hash-pins` exists ONLY so `gate-test.sh` can drive tampered
copies past gate 1 to exercise the deeper gates; every real run pins.

## Outputs (`zcode_docs/artifacts/ZSB-K04/`)

- `callable_path_history.json` — 422 records keyed by the J01 spine key:
  canonical identity, attached inputs, call-neighborhood counts and
  file provenance carried verbatim from J01, plus the joined J05 path
  record (G09 tree/last-touch/commit-join, I04 dossier facts, I05 consumer
  edges) verbatim;
- `path_callables.json` — 68 records keyed by the matched repository
  path: the J05 path record verbatim plus the callables declared in that
  file (J01 evidence verbatim, sorted by spine key);
- `unmatched.json` — declaration files/callables with no exact J05 path
  (0 here) and the 517 J05 paths carrying no J01 callable declaration,
  each with an explicit reason and producer-presence facts;
- `summary.json` — counts (callables joined/unjoined, paths
  matched/unmatched, declaration files), input hashes, check ledger.

Determinism: sorted keys, identity-sorted arrays, indent 2, trailing
newline; two fresh runs are byte-identical.

## Scripts

- `run.sh [repo]` — clean build into `artifacts/ZSB-K04/`, JSON
  well-formedness, then `verify.py` (which itself proves determinism via
  two fresh isolated builds);
- `verify.py --repo <root> --mailbox <commit> --artifacts <dir>` —
  independent re-verification: input sha256 from git blobs, canonical-JSON
  round trip of the committed bytes, independent join/accounting rebuild,
  verbatim-record preservation, determinism;
- `source-check.sh [repo]` — exhaustive frozen-source checks at
  `64499dfa`: all 68 declaration-file blobs exist and all 422 declaration
  identifiers sit byte-exactly at their canonical line:column with
  identifier boundaries;
- `gate-test.sh` — negative gates (11 cases; every one must exit 1 with
  no output written), including trailing-slash and letter-case near-miss
  refusals and a self-consistent silent-drop catch.

Python 3 stdlib only; no network; no writes outside `--out`.
