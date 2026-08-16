# ZSB-K05 tool — Go type → repository-path history navigation (exact-path join)

One navigation record per accepted ZSB-J02 named-type declaration (issue
#582), joined to the accepted ZSB-J05 repository path history by BYTE-EQUAL
repository-relative path equality only: the J02 record's
`canonical.position.file` must equal a `paths` key of the J05 lineage
verbatim. Navigation only — no layering, ownership, risk or change-impact
inference; no basename, case, prefix, similarity or normalized join ever
happens, and a near-miss (paths that differ only after normalization) is a
hard stop, never a silent join and never a silent non-join.

## Frozen inputs (sha256-pinned in `build.py`; any mismatch → exit 1, no output)

| task | artifact | sha256 |
|---|---|---|
| ZSB-J02 | `zcode_docs/artifacts/ZSB-J02/type_neighborhoods.json` | `7ff1c774…847` |
| ZSB-J05 | `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743…4aa` |

## Bases

- mailbox/input base `eb03d87ab816e15115adffad8e271519542c1aab`
  (this task's worktree HEAD; the pinned inputs are the committed bytes);
- read-only source base `64499dfa7abd49c73d9ecd6303c161071d4614cb`
  (declared by both producers; used by `source-check.sh`).

## Build-time gates (all hard stops: exit 1, nothing written)

1. presence + pinned sha256 of both inputs (byte-exact, before parsing),
   parse with duplicate-object-key detection;
2. J02 key universe rebuilt from each record's own canonical block
   (`package_path|receiver|name|kind|file:line:column`), the func/method
   named-type dichotomy recomputed from the records and cross-checked
   against the input's own `counts` block (spine 836; attached 162;
   function-signature 422; no-e02 252; non-XUI sum 1110); attached
   records' role/site lists shape-checked (`site_count == len(sites)`,
   e02_join site totals recomputed);
3. J05 path universe rebuilt from its own records and required to agree
   with its own `counts` block: union 585, per-producer presence views and
   combinations, G09 file records / distinct last-touch commits / in-B08
   split, I04 dossiers / by-producer presence, I05 input paths /
   consumer edges (count == list length, consumer records unique,
   declared path related to the key, earlier-producer-base edges,
   source-base set);
4. exact byte-equal path joins only, with duplicate-attach prevention and
   a normalized-path collision scan (case folding, `./` stripping, `//`
   collapsing, trailing slash) proving no near-miss exists on either
   side; declaration paths must be plain repository-relative strings;
5. full accounting on both sides: 414 named-type records joined/unjoined
   + 422 function-signature records excluded == 836 spine records;
   70 + 5 + 510 == 585 J05 paths; non-XUI counts 365 + 745 == 1110 ==
   the input's own total; excluded function-signature records accounted
   per path (390 matched + 32 fs-only + 0 without a J05 path == 422).

`--unsafe-skip-hash-pins` exists ONLY so `gate-test.sh` can drive tampered
copies past gate 1 to exercise the deeper gates; every real run pins.

## Join rules

- type universe = the 414 ZSB-J02 records whose kind is not func/method
  (alias 2, basic 10, const 219, interface 27, signature 7, struct 117,
  var 32), keyed by the canonical declaration key; their dependency
  roles/sites, `e02_join` status, dossier pointer and non-XUI count are
  carried verbatim, and a joined record embeds the J05 `paths[<file>]`
  producer record verbatim as `path_history`;
- path universe = the 585 J05 repository-relative path keys;
- function-signature records (kind func/method, 422) NEVER join and are
  listed exactly once each in `unmatched.json` with declaration path,
  kind, status and non-XUI count; `path_types.json` counts them per path;
- the non-XUI facts present in the input (per-record counts, total 1110)
  are carried verbatim on exactly the records that have one and
  reconciled by total; the itemized facts live in the frozen ZSB-J02
  `non_xui_references.json`, which is not a K05 input and is never
  guessed here;
- unjoined declarations (0) and unmatched paths (515 = 5 function-
  signature-only + 510 without any J02 declaration record) are explicit
  with reasons — nothing is silently dropped.

## Scripts

- `run.sh [<repo> [<out-dir>]]` — rebuild the four artifacts + JSON
  well-formedness + sha256;
- `source-check.sh [<repo>]` — exhaustive frozen-source checks at
  `64499dfa` via `git cat-file`: 75 distinct declaration files present,
  all 414 joined declarations line-resolved with the declared name token
  on the frozen line, 5 additional excluded-record files present;
- `gate-test.sh` — negative gates (11 cases; every one must exit 1 with
  no output written): missing input, hash drift, duplicate canonical key
  in raw bytes, key drift, dropped record, status-count drift, non-XUI
  count drift, dropped J05 path, duplicated I05 consumer record,
  near-miss case-folded path must NOT join, malformed `./`-prefixed path;
- `verify.py --repo <root>` — independent re-check of the COMMITTED
  artifacts (separate code path): input pins, key-universe rebuild,
  independent join rebuild, verbatim retention of path history and
  role/site lists, one-to-one accounting, summary reconciliation and
  byte-level re-serialization determinism.

## Outputs (`zcode_docs/artifacts/ZSB-K05/`)

- `type_path_history.json` — 414 type records keyed by the canonical
  declaration key, each with the verbatim canonical block, dependency
  roles/sites, non-XUI count, `path_join` status and (joined) the
  verbatim J05 path history;
- `path_types.json` — 70 path entries keyed by repository-relative path,
  each with the joined declaration keys, kind/status/non-XUI counts and
  the excluded function-signature record count;
- `unmatched.json` — 422 excluded function-signature records, 515
  unmatched J05 paths (categorized with reasons), unjoined declarations
  (0) and the separately-accounted non-XUI block;
- `summary.json` — join reconciliation, accounting identities, input
  pins and meta.

Determinism: sorted keys, identity-sorted arrays, indent 2, trailing
newline; two fresh runs are byte-identical.
