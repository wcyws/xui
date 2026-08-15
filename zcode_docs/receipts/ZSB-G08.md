# ZSB-G08 receipt — Documentation and Function evidence navigation

- **Issue:** wcyws/xui #511 (ZSB-G08) — Documentation and Function evidence
  navigation
- **Task ID:** `ZSB-G08`
- **Role:** Zcode sidecar Task Worker (one issue only; no labels touched, no
  PR opened/merged, no push, no `gh` mutations)
- **Branch:** `zcode/ZSB-G08-docs-function-navigation`
- **Worktree:** `/work/zcode-wt/ZSB-G08`
- **Mailbox base (worktree start / PR target `zcode/docs-mirror`):**
  `ca797b86661a501ec52a2206d69280186d3ec42c`
- **Read-only source base (frozen contract):**
  `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- **blocked_by:** the seventeen accepted artifacts below (all present and
  hash-frozen at the mailbox base; nothing else consumed)

## Value

One offline navigation index keyed by exact repo-relative path
(`docs/<p>` for documentation facts, the bare repo path for
`origin=source-comment` Function-ID mentions), joining the accepted
documentation-structure producers (A06 links, B29 headings/anchors, B31
fenced+inline code, B32 tables, B33 GitHub references, B35 assets) with the
Function-evidence producers (A07 mention reverse index, B34 worker-document
manifest, F02 canonical Function dossiers). Navigation entries link only
exact repo-relative path, line/anchor, normalized reference token
(`<repository|->:<kind>:<id>`) and Function ID; missing/ambiguous/failure
facts are preserved verbatim. Pure mechanical join of frozen producer facts
(python3 stdlib only, no network) — no documentation quality,
completeness, readiness or currentness conclusion is drawn.

## Frozen inputs (all 17 gate-verified on disk AND as mailbox-commit blobs)

| producer | artifact | sha256 (frozen pin, verified) |
|---|---|---|
| ZSB-A06 | `zcode_docs/artifacts/ZSB-A06/links.json` | `2d12d9e43b996e7f5d06cb6faefaa5b03286b22fa4ff8ab397ba870d2f8104b3` |
| ZSB-A06 | `zcode_docs/artifacts/ZSB-A06/missing.json` | `24c0edb6322b6481ee8613d52bd7ad4f675320f71c13e14491069cd70b99418d` |
| ZSB-A06 | `zcode_docs/artifacts/ZSB-A06/ambiguous.json` | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| ZSB-A07 | `zcode_docs/artifacts/ZSB-A07/reverse_index.json` | `95389475b7c5cf39a36cbad7f446d138020cd26111da64a9c88397d1a73d4069` |
| ZSB-B29 | `zcode_docs/artifacts/ZSB-B29/headings.json` | `bc84e43427c2e524e1383deddfadca907d546aa6e394d931f1725381d4fb23b5` |
| ZSB-B31 | `zcode_docs/artifacts/ZSB-B31/fenced.json` | `3af2d4c5b11a360ee4aed50b1e55112f55a0092c95a6d11e93005a0f522c0917` |
| ZSB-B31 | `zcode_docs/artifacts/ZSB-B31/inline.json` | `0752e81b417249db24f95ea553991f117e92163580fdbb00b9696b734f2ada90` |
| ZSB-B32 | `zcode_docs/artifacts/ZSB-B32/tables.json` | `9c9cc42471812a9b22b7d138a1c15b003ee776d6d384c1c72fb92b12ddafa28e` |
| ZSB-B32 | `zcode_docs/artifacts/ZSB-B32/failures.json` | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| ZSB-B33 | `zcode_docs/artifacts/ZSB-B33/refs.json` | `511ddbf5aa71e37a89db1f6f9a3b3b8c78ac7a1b08ca13ab472e7d18125c7d2b` |
| ZSB-B33 | `zcode_docs/artifacts/ZSB-B33/reverse_index.json` | `8820e410a18ea59b8ce8c4daa4e2f492c5e5bccfd5cbaacc6a7255410003b60e` |
| ZSB-B34 | `zcode_docs/artifacts/ZSB-B34/by_function.json` | `23856231115dfc5838368e13a9ea7f6c807d80dea16873c0b9abf42596cf4839` |
| ZSB-B34 | `zcode_docs/artifacts/ZSB-B34/manifest.json` | `33ab9c62824fdb9cf1f331c08170f2e4f6f57a2938fa1aea5be9fcc082b5778f` |
| ZSB-B35 | `zcode_docs/artifacts/ZSB-B35/assets.json` | `814cf620fc5d068470c642101f6090747a4242e04809b9a2b1439f86d21dc4f8` |
| ZSB-B35 | `zcode_docs/artifacts/ZSB-B35/images.json` | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| ZSB-B35 | `zcode_docs/artifacts/ZSB-B35/missing.json` | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| ZSB-F02 | `zcode_docs/artifacts/ZSB-F02/functions.json` | `32087d8b98782357705f76a8ba91a8939a30f33f47a7f301a7e39bf09d87567a` |

Several empty-record artifacts legitimately share one sha256 (the empty
JSON list); they are gated as-is. The documentation-structure producers
ran at their own pinned source bases recorded inside their artifacts
(ZSB-A06/A07 at `eb893340…`, ZSB-B29/B31/B32/B33/B34/B35 at
`f6f51dc…`); ZSB-G08 consumes their frozen mailbox blobs and uses
`64499df…` only for path-existence checks and source-checks.

## Fixed rules (mechanical; no name-only joins)

- Path identity: documentation facts keyed under `docs/<producer path>`;
  A07 `origin=source-comment` mentions keyed under the bare repo path.
  No path rewritten, normalized away or guessed.
- Function identity: F02 canonical `function_id`
  (`^[A-Z][0-9]{2}-F[0-9]{2}$`, 541 unique); A07 keys and B34 IDs must
  equal that set exactly (unknown ID = hard stop).
- Reference identity: B33 normalized token `<repository|->:<kind>:<id>`,
  rebuilt and checked for all 113 reverse-index records.
- Cross-producer equalities verified exactly before any output byte:
  F02 mentions == A07 mentions per Function (17852); B34 by_function ==
  regroup(B34 manifest) (89 IDs / 52 docs); B33 reverse-index mentions ==
  B33 refs records (multiset, 252); A06 missing.json ==
  links[status=missing] (1) and ambiguous.json == links[status=ambiguous]
  (0).
- Source-base existence: every referenced documentation path (146),
  source-comment path (37) and repo asset (1) exists at `64499df…`; the
  ONLY absent path is `docs/pm/core/REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md`,
  exactly the A06 `status=missing` link target (the preserved missing
  fact itself).
- Determinism: sorted JSON keys, explicit stable array sorts, indent 2,
  UTF-8, trailing newline; no timestamps, host paths, environment data or
  runtime versions.

## Outputs

- Tool: `zcode_docs/tools/ZSB-G08/{join.py, run.sh, gate-test.sh,
  source-check.sh, README.md}` (python3 stdlib only; no product
  dependencies)
- Artifacts:
  - `zcode_docs/artifacts/ZSB-G08/docs_navigation.json`
    sha256 `f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635`
  - `zcode_docs/artifacts/ZSB-G08/unresolved.json`
    sha256 `b003e8b88737c603d23c32f2ae693491df89adf7d6fb4972722f8d4975330204`
  - `zcode_docs/artifacts/ZSB-G08/summary.json`
    sha256 `83614b54f62b871d76d999ac3bd217068b32c2d180a5f5cd34fa5a81801a73e3`

## Result facts (joined from the frozen inputs)

- 182 repo-relative paths indexed: 145 documentation paths + 37
  source-comment paths (`internal/**` 36, `cmd/**` 1).
- Record totals (each equals its producer total exactly): 2409 headings,
  197 fenced code blocks, 12710 inline code spans, 808 tables, 275 links
  (63 ok / 1 missing / 211 external), 252 references in 113 normalized
  tokens, 17852 Function-ID mentions, 1 repo asset (`web/public/favicon.svg`).
- 541 Function entries (F02 == A07 == index keys; every per-Function
  reverse count equals its A07 count; 0 Functions without `origin=docs`
  evidence); 89 Functions carry 52 `docs/pm/**/workers/*.md` documents
  (B34).
- unresolved.json preserves verbatim: 1 missing link, 0 ambiguous links,
  0 table parse failures, 0 doc image references, 0 missing doc assets,
  171 F02 unresolved records (77 `ZSB-B08/commit_pr_map.json` +
  94 `ZSB-B33/refs.json`, all `no_function_id_key`), 0 Functions without
  doc mentions.
- summary.json records 19 reconciliation checks, all `equal: true`.

## Source-check (every indexed record vs `64499df…` git blobs)

```
  asset              checked=1      verified=1      line-drift=0
  fenced_code        checked=197    verified=192    line-drift=5
  function_mention   checked=17852  verified=17470  line-drift=382
  heading            checked=2409   verified=2389    line-drift=20
  inline_code        checked=12710  verified=11794   line-drift=916
  link               checked=275    verified=219     line-drift=56
  reference          checked=252    verified=212     line-drift=40
  table              checked=808    verified=807     line-drift=1
  TOTAL              checked=34504  verified=33084   line-drift=1420
```

Representative verified records (first per category, stable order):

```
  asset              web/public/favicon.svg sha=cd0d3fd6608b... bytes=320 format=svg
  fenced_code        docs/README.md:50-52 lang=text sha=82635d22d0aa...
  function_mention   cmd/xnode/version.go:8 N00-F05 (source-comment)
  heading            docs/README.md:1 # XUI 文档入口 -> anchor xui-文档入口
  inline_code        docs/core/ARCHITECTURE.md:89:0 ticklen=1   (col is 0-based)
  link               docs/README.md:9 routes/SUPERVISOR.md -> docs/routes/SUPERVISOR.md (ok)
  reference          docs/core/REVIEW_2026-08-09_WAVE2_STAGE_C01_F06.md:5 wcyws/xui:issue:128 -> issue
  table              docs/README.md:7-11 header=["角色", "下一份文档", "主要职责"]
```

LINE-DRIFT is a preserved mechanical fact, not a failure: 1420 records in
14 documentation files whose bytes changed between the producers' own
pinned source bases and `64499df…` (13 of the 14 files differ between
`f6f51dc…` and `64499df…`; `docs/pm/PM03/README.md` records come from the
older ZSB-A06/A07 base `eb893340…`). Every record was still checked; none
was dropped or rewritten.

## Determinism / byte-identical proof

| run | `docs_navigation.json` / `unresolved.json` / `summary.json` sha-256 |
|---|---|
| fresh isolated run A (`mktemp -d`) | `f154bf0d…987635` / `b003e8b8…204` / `83614b54…1a73e3` |
| fresh isolated run B (`mktemp -d`, after run A) | identical (`cmp` PASS ×3) |
| committed artifacts | identical (`cmp` vs run A PASS ×3) |

`python3 -m json.tool` parses all three artifacts.

## Gate negative proofs (`gate-test.sh`)

| case | result |
|---|---|
| 1 tampered input on disk (uncommitted) | exit 1, no output — PASS |
| 2 tampered input committed, mailbox arg = tampered head | exit 1, no output — PASS |
| 3 input file removed from a mailbox checkout | exit 1, no output — PASS |
| 4 unknown mailbox commit | exit 1, no output — PASS |

## Stop condition honored

All 17 frozen inputs were present, parsed, and hash-identical to the pins
on disk and as `ca797b8…` blobs; every cross-producer equality held
exactly (F02/A07 541 IDs and 17852 mentions, B34 regroup, B33 multiset,
A06 missing/ambiguous subsets); every referenced path existed at
`64499df…` except the single declared missing-link target — so no blocker
was hit and every artifact was written. Had any gate failed, `join.py`
exits 1 and writes nothing (proven by the four negative cases above).

## Changed paths (allowlist only)

```
zcode_docs/tools/ZSB-G08/README.md
zcode_docs/tools/ZSB-G08/gate-test.sh
zcode_docs/tools/ZSB-G08/join.py
zcode_docs/tools/ZSB-G08/run.sh
zcode_docs/tools/ZSB-G08/source-check.sh
zcode_docs/artifacts/ZSB-G08/docs_navigation.json
zcode_docs/artifacts/ZSB-G08/unresolved.json
zcode_docs/artifacts/ZSB-G08/summary.json
zcode_docs/receipts/ZSB-G08.md
```

`git diff --name-only ca797b8…HEAD` ⊆ allowlist; `git diff --check`
clean. No `main`, `docs/**`, product code (`cmd/**`, `internal/**`,
`migrations/**`, `web/**`, repo-root `go.mod`/`go.sum`), `.github/**`,
another task directory, or Codex HOME touched. No product dependencies
added.

## Verification commands (re-runnable from a plain checkout)

```
python3 -m json.tool zcode_docs/artifacts/ZSB-G08/docs_navigation.json > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-G08/unresolved.json      > /dev/null
python3 -m json.tool zcode_docs/artifacts/ZSB-G08/summary.json         > /dev/null
sha256sum zcode_docs/artifacts/ZSB-G08/*.json
git diff --check
git diff --name-only ca797b86661a501ec52a2206d69280186d3ec42c..HEAD
zcode_docs/tools/ZSB-G08/run.sh            # regenerates committed artifacts (same sha256s)
zcode_docs/tools/ZSB-G08/gate-test.sh      # 4 negative provenance cases, all PASS
zcode_docs/tools/ZSB-G08/source-check.sh   # 34504 records checked at 64499df
```

## Permanent exclusions honored

No modification of `main`, product code, dependencies, workflows,
Codex/PM/Dependabot branches, another task directory, or Codex
HOME/config/auth. No architecture, ownership, schema, migration,
contract, provider/consumer readiness, product-completion, security,
compliance, legal, coverage, dead-code, quality, priority or currentness
conclusion — the index states navigation facts only. No labels changed,
no PR opened/merged, nothing pushed.

```
ZCODE_STATUS state=worker-committed issue=511 branch=zcode/ZSB-G08-docs-function-navigation pr=<pending> head=<this-commit> blocked_by=none
```
