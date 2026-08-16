# ZSB-I06 receipt — offline docs and Function evidence browser (issue #557)

- Task ID: `ZSB-I06`
- Branch: `zcode/ZSB-I06-offline-browser` (single commit, worktree `/work/xui-zsb-i06`)
- Mailbox/input base: `4c1132bbde7e53c1d1a878986e899f23442e7c33`
- Read-only source base (context only, not modified): `64499dfa7abd49c73d9ecd6303c161071d4614cb`
- Output contract: static directory opening directly by `file://`, all data/JS/CSS local and deterministic; search/browse by exact path, Function ID, heading/anchor, reference token, and unresolved preserved facts; frozen provenance and counts shown without asserting quality or currentness.

## Inputs (verified by SHA-256 before any generation)

| input | sha256 | status |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-G08/docs_navigation.json` | `f154bf0dfe872c2a35f95383398bdca7ff131f2df65dea1e4761e99141987635` | verified, parsed |
| `zcode_docs/artifacts/ZSB-G08/unresolved.json` | `b003e8b88737c603d23c32f2ae693491df89adf7d6fb4972722f8d4975330204` | verified, parsed |
| `zcode_docs/artifacts/ZSB-G08/summary.json` | `83614b54f62b871d76d999ac3bd217068b32c2d180a5f5cd34fa5a81801a73e3` | verified, parsed |

Reconciliation performed by the generator before emitting any byte (all passed; failure exits 1 with no output):

- lengths vs `nav.counts` vs `summary.index_counts`: paths 182, functions 541, reference tokens 113, docs paths 145, source-comment paths 37, functions with PM worker docs 89, distinct PM worker docs 52;
- record totals recomputed from per-path records equal both frozen `record_totals` (headings 2409, function mentions 17852, links out 275, references 252, tables 808, fenced blocks 197, inline spans 12710);
- links_out statuses recomputed equal `summary.link_statuses` (ok 63, missing 1, external 211);
- unresolved lengths vs `unresolved.counts` vs `summary.unresolved_counts` (f02 171, missing links 1, others 0) and `functions_without_doc_mentions.count == len(items) == 0`;
- referential integrity: every function `mention_lines`/`pm_worker_docs` path and every reference-token `mention_lines` path exists in the 182-path index (exact joins only, no fuzzy joins);
- all 19 `summary.reconciliation` entries are `equal: true`; all 17 `summary.inputs_verified` are `verified: true`;
- `meta` (source/mailbox base commits, generator, task id, determinism note) identical across `docs_navigation.json` and `unresolved.json`.

Drift stop-condition exercised: appending one byte to a copy of `summary.json` and running the generator exits 1 and writes no output directory.

## Deliverables

Tools (committed, deterministic, stdlib/local only):

- `zcode_docs/tools/ZSB-I06/generate.py` — digest verification, parse, reconciliation, deterministic emit;
- `zcode_docs/tools/ZSB-I06/static_checks.py` — static gates S1–S7 over the generated directory;
- `zcode_docs/tools/ZSB-I06/browser_file_proof.js` — real headless-browser `file://` proof;
- `zcode_docs/tools/ZSB-I06/site/{index.html,app.js,style.css}` — the static site sources copied verbatim into the artifact directory.

Generated static site (committed artifacts, opened directly by `file://`):

| file | bytes | sha256 |
| --- | --- | --- |
| `zcode_docs/artifacts/ZSB-I06/index.html` | 2340 | `0e474cb106a5bbd98a829bb61effd3c0c6f264e8059881d4427f214484f9119f` |
| `zcode_docs/artifacts/ZSB-I06/style.css` | 4492 | `b74327e46b804ba44125dfb4d88dab1ff212b130936ab0e162025729ea6d61bc` |
| `zcode_docs/artifacts/ZSB-I06/app.js` | 11423 | `04e0755224d82a549cc402f945747cc8e8c4dd067c20859998949fe7170b041b` |
| `zcode_docs/artifacts/ZSB-I06/data.js` | 3324790 | `382b100ac0fd8ea029e8d8c9159f01bf7079142c7ccef42c00092072db9c7bfa` |

Data encoding note: `data.js` is ASCII JSON assigned to `window.ZSB_DATA` with `/` encoded as `\/` and `<` as `\u003c` inside strings — a lossless JSON encoding chosen so no literal `http://`/`https://`/`</script` byte sequence appears in any generated file; static gate S5 re-parses the payload and proves deep equality with a rebuild from the digest-verified frozen inputs (records embedded verbatim). The 211 external link targets recorded in the frozen index are preserved as record values and rendered as text only (never as navigable or loaded resources).

## Verification evidence (from the exact committed head)

1. Input hash/parse/reconcile — `python3 zcode_docs/tools/ZSB-I06/generate.py`: all checks `[verify] ok`, exit 0.
2. Determinism — two runs into clean directories `/tmp/zsb-i06-build1` and `/tmp/zsb-i06-build2` plus the in-repo artifact directory: `diff -r` empty between build1/build2 and between build1/`zcode_docs/artifacts/ZSB-I06` (byte-identical); after commit, re-running the generator leaves `git status --porcelain` empty (committed artifacts equal regeneration).
3. Static gates — `python3 zcode_docs/tools/ZSB-I06/static_checks.py --site zcode_docs/artifacts/ZSB-I06`: S1 file set, S2 zero `http://`/`https://` literals in all generated files, S3 zero network/runtime-server API tokens (fetch/XHR/WebSocket/EventSource/sendBeacon/serviceWorker/import/srcdoc/javascript:/data:text/html), S4 all `src`/`href` references relative and present, S5 data.js payload deep-equals frozen-input rebuild, S6 LF-only/no BOM/trailing newline/ASCII data.js, S7 no quality/currentness/completeness claim words in authored UI copy — ALL GATES PASS, exit 0.
4. Real headless browser file-mode proof — `node zcode_docs/tools/ZSB-I06/browser_file_proof.js /work/xui-zsb-i06/zcode_docs/artifacts/ZSB-I06`: playwright-core 1.62.1 resolved from the local npx cache, cached Chromium (revision 1234) launched headless, page opened via `file://…/zcode_docs/artifacts/ZSB-I06/index.html`; 41/41 checks PASS, exit 0, zero console errors, zero page errors, zero non-file:// requests. Captured output:

```text
[info] playwright-core from /root/.npm/_npx/e41f203b7505f1fb/node_modules/playwright-core
[info] launched cached chromium
[PASS] file:// page load with all five result groups rendered
[PASS] window.ZSB_DATA loaded from local data.js
[PASS] embedded data total paths == 182 (frozen summary)
[PASS] embedded data total functions == 541 (frozen summary)
[PASS] embedded data total headings == 2409 (frozen summary)
[PASS] embedded data total reference_tokens == 113 (frozen summary)
[PASS] embedded data total unresolved == 172 (frozen summary)
[PASS] browse mode group paths shows 182 matches
[PASS] browse mode group functions shows 541 matches
[PASS] browse mode group headings shows 2409 matches
[PASS] browse mode group reference_tokens shows 113 matches
[PASS] browse mode group unresolved shows 172 matches
[PASS] provenance panel shows frozen value f154bf0dfe87...
[PASS] provenance panel shows frozen value b003e8b88737...
[PASS] provenance panel shows frozen value 83614b54f62b...
[PASS] provenance panel shows frozen value 64499dfa7bd...
[PASS] exact path search: non-empty results
[PASS] exact path search: expected result row present
[PASS] exact path search: exact-match badge shown
[PASS] Function ID search: non-empty results
[PASS] Function ID search: expected result row present
[PASS] Function ID search: exact-match badge shown
[PASS] heading text search: non-empty results
[PASS] heading text search: expected result row present
[PASS] heading anchor search: non-empty results
[PASS] heading anchor search: expected result row present
[PASS] reference token search: non-empty results
[PASS] reference token search: expected result row present
[PASS] reference token search: exact-match badge shown
[PASS] unresolved f02 records search (reason): match count == 171
[PASS] unresolved f02 records search (reason): expected result row present
[PASS] unresolved ZSB-B33 subset search (artifact): match count == 94
[PASS] unresolved missing-link record search (raw target): match count == 1
[PASS] unresolved missing-link record search (raw target): expected result row present
[PASS] detail view renders the full frozen record for the selected path
[PASS] detail view renders the full frozen unresolved record
[PASS] group filter tab restricts results to the selected axis
[PASS] DOM audit: only relative asset references and file:// resources
[PASS] network audit: zero non-file:// requests issued by the page
[PASS] zero console errors
[PASS] zero uncaught page errors

[browser-file-proof] ALL CHECKS PASS
```

Search axes demonstrated through the real UI (queries are frozen-input facts): exact path `docs/README.md` (exact badge), Function ID `C00-F01` (exact badge), heading text `文档分层` and anchor `文档入口` (both resolve to the `docs/README.md` heading records), reference token `wcyws/xui:issue:104` (exact badge), unresolved reason `no_function_id_key` (171 records), unresolved artifact `ZSB-B33` (94 records), unresolved missing-link raw target `../../core/REVIEW_2026-08-11_PM02_C01_F61_SQLITE_RESTRICT.md` (1 record).

5. Allowlist and hygiene — `git diff --name-only 4c1132b..HEAD` contains only `zcode_docs/tools/ZSB-I06/**`, `zcode_docs/artifacts/ZSB-I06/**`, `zcode_docs/receipts/ZSB-I06.md`; `git diff --check 4c1132b..HEAD` clean; worktree clean after the single commit; nothing pushed; no browser binaries or caches committed.

## Scope notes

- No network access, no package installation, no server, no external asset, no `web/**` change, no product code touched; the site carries no product branding and renders the frozen inputs' own text only.
- The UI displays frozen provenance (three input digests, base commits, upstream generator, join rules, determinism note) and frozen counts, and states that no claim is made about the state, coverage, or freshness of the indexed material. This receipt likewise draws no quality or completeness conclusion.
- Remains: none.
