# ZSB-K04 receipt — Go callable → repository-path history navigation (issue #581)

- Task ID: `ZSB-K04`
- Branch: `zcode/ZSB-K04-callable-path-history` (worktree `/work/zcode-wt/K04`)
- Mailbox/input base (exact head at build time): `eb03d87ab816e15115adffad8e271519542c1aab`
  (verified = worktree HEAD; both inputs re-read from this commit's git
  blobs by `verify.py`)
- Read-only source base (context only, never modified): `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- Output contract: deterministic `callable_path_history.json`,
  `path_callables.json`, `unmatched.json`, `summary.json`; a ZSB-J01
  callable's declaration file (`canonical.position.file`) joins a ZSB-J05
  repository-relative path key ONLY by exact byte-equal path string; J01
  callable evidence and J05 path history/accepted-lineage records carried
  verbatim; declaration files with no exact J05 path and J05 paths carrying
  no J01 callable declaration appear in `unmatched.json` with explicit
  reasons; NO ownership, churn, risk or freshness judgment anywhere.

## Inputs (sha256 verified against issue #581 / batch #577 before any use)

| input | sha256 | status |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-J01/callable_neighborhoods.json` | `8d0793948eca015e9473d17272cb013009ef4faaf8bf2e0ff1db810aea84d133` | verified, pinned in build.py |
| `zcode_docs/artifacts/ZSB-J05/path_history_lineage.json` | `be2cd743d5d196c97c0ceb7209a437b0b415fcd5ab8a8a0d08a6b704e067da4a` | verified, pinned in build.py |

Join keys learned from the inputs' actual JSON structure before any join:
ZSB-J01 spine keys `package_path|receiver|name|kind|file:line:column`
(422 callables, 68 distinct declaration files, declaration file =
`canonical.position.file`); ZSB-J05 keys = the exact repository-relative
paths of its `paths` mapping (585 = G09 348 ∪ I04 236 ∪ I05-input 336).

## Join result

- callables: 422 joined + 0 unjoined = 422 (all 68 declaration files have
  an exact byte-equal J05 path);
- paths: 68 matched + 517 unmatched = 585 (517 J05 paths — templates,
  docs, artifacts, non-Go and Go files without an accepted callable
  declaration — listed with explicit reason + producer-presence facts);
- cross-producer identity agreement (mechanical byte-equality, no
  judgment): 410 callables `g09_file_join=exact_path_match` with J05
  ZSB-G09 `b07_last_touch` byte-equal to the J01 `file_last_touch`; 12
  callables (2 files: `internal/controller/store/nodes/delete.go`,
  `internal/xraymodel/transport/validation.go`, held in J05 by ZSB-I04
  only) `g09_file_join=no_g09_file_record` with no ZSB-G09 record on the
  J05 side either; 0 disagreements.

## Gates run (every one passed; any failure exits 1 with no output)

Build-time (`zcode_docs/tools/ZSB-K04/build.py`):

1. pinned sha256 of both inputs + parse-time duplicate-object-key
   detection;
2. ZSB-J01 key-universe rebuild: all 422 spine keys rebuilt byte-exactly
   from `canonical` fields; count == input's own
   `counts.neighborhoods_keyed` (422); `by_kind` (func 305 / method 117)
   recomputed; embedded `i01_dossier.canonical`, `test_references`
   declaration position/identity, `signature_facts` zsb_g01 record key,
   `runtime_facets` identity/declaration, and `call_neighborhood` site
   sums all agree;
3. ZSB-J05 path-universe rebuild: `len(paths)` == input's own
   `counts.union_paths` (585); per-producer present flags recomputed ==
   input's own `counts.union_by_producer_view` (G09 348 / I04 236 / I05
   336); path-key format sanity; G09 present records carry
   `b01_tree`/`b07_last_touch`/`b08_commit_join`;
4. exact byte-equal path join only; near-miss scan hard-stops on
   trailing-slash / letter-case / leading-`./` / doubled-`/` variants
   (never a silent non-join);
5. cross-producer provenance agreement gate (J01 `g09_file_join` +
   `file_last_touch` vs J05 ZSB-G09 presence + `b07_last_touch`), which
   also catches self-consistently dropped paths;
6. full accounting: 422 joined + 0 unjoined == 422; 68 matched + 517
   unmatched == 585; every callable attached exactly once across both
   output views.

Negative gates (`gate-test.sh`, all exit 1 with no output written): missing
input; hash drift; J01 key drift; dropped J01 record (declared-count
drift); duplicated J05 path key (raw JSON bytes); dropped J05 path
(declared-count drift); self-consistent silent drop (J05 path removed AND
declared counts fixed up — caught by the cross-producer gate);
near-miss trailing slash (must NOT join); near-miss letter case (must NOT
join); J05 producer-view drift; cross-producer `file_last_touch`
disagreement — 11 PASS, 0 FAIL.

## Verification commands + results

- `sh zcode_docs/tools/ZSB-K04/run.sh /work/zcode-wt/K04` — clean build
  into `zcode_docs/artifacts/ZSB-K04/` + JSON well-formedness +
  `verify.py`: run.sh OK.
- `python3 zcode_docs/tools/ZSB-K04/verify.py --repo /work/zcode-wt/K04
  --mailbox eb03d87ab816e15115adffad8e271519542c1aab --artifacts
  zcode_docs/artifacts/ZSB-K04` — 27 independent checks PASS (input
  sha256 from git blobs, canonical-JSON round trip of the committed
  bytes, independent join/accounting rebuild, verbatim-record
  preservation, summary/unmatched counts), plus two fresh isolated
  builds byte-identical and byte-equal to the committed artifacts —
  VERIFY OK.
- `sh zcode_docs/tools/ZSB-K04/gate-test.sh` — 11 PASS, 0 FAIL.
- `sh zcode_docs/tools/ZSB-K04/source-check.sh /work/zcode-wt/K04` — at
  `64499dfa`: 68 declaration-file blobs present, 422 declaration
  identifiers byte-exact at canonical line:column with identifier
  boundaries, 0 failures.
- Determinism: two isolated builds (`/tmp/zsb-k04-iso1`,
  `/tmp/zsb-k04-iso2`) byte-identical (`cmp`) and byte-equal to the
  committed artifacts (`cmp` per file).
- `git diff --check` clean; `git status --porcelain` shows only
  `zcode_docs/tools/ZSB-K04/**`, `zcode_docs/artifacts/ZSB-K04/**`,
  `zcode_docs/receipts/ZSB-K04.md`.

## Committed artifacts

| file | bytes | sha256 |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-K04/callable_path_history.json` | 1561689 | `82041d4e7578b996f699b97dd81c965f68fcf77a711160139db8a6182f492af2` |
| `zcode_docs/artifacts/ZSB-K04/path_callables.json` | 879754 | `c2f219d5d4463d8d27508b7fe3843377c4c91c2ec1aa3c8d74ba2aea705f4f82` |
| `zcode_docs/artifacts/ZSB-K04/unmatched.json` | 135894 | `879a3da2cefb49c9e077a524925b4736942090637a162778851140333d70a900` |
| `zcode_docs/artifacts/ZSB-K04/summary.json` | 2872 | `273522580ecec0cf3e3dd4f727ad14187854de7286849cbe53c228234a71167b` |

Tools: `zcode_docs/tools/ZSB-K04/{build.py,run.sh,verify.py,source-check.sh,gate-test.sh,README.md}`
(Python 3 stdlib only; no timestamps, host paths or environment data).

## Stop conditions / remains

None triggered: no base/hash mismatch, no duplicate key, no key/count
drift, no near-miss ambiguity, no cross-producer disagreement, no
unaccounted record. All 422 callables joined and all 68 declaration files
matched exactly; the 517 unmatched J05 paths are explicit absences with
reasons, not losses. Navigation only — no ownership, churn, risk or
freshness judgment is made by this task.
