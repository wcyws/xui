# ZSB-F04 receipt — offline code-symbol explorer

- **Issue:** <https://github.com/wcyws/xui/issues/477> · **Task:** `ZSB-F04`
- **Branch:** `zcode/ZSB-F04-offline-symbol-explorer`
- **Frozen source base:** `147231777d3e84e2519df8f27f4166bd506cc8be`
- **Mailbox base (worktree HEAD):** `3ec596f13d83687e4157691b767dabb9d5fd3dee`

## Value

A self-contained static explorer over the three accepted batch-C artifacts,
openable directly via `file://` with **no server, no network, no analytics,
no external fonts, no product branding** — one hand-written HTML page, one
hand-written CSS file, one hand-written JS logic file and one generated
`data.js` (plain classic scripts; no build step, no framework, no bundler,
no ES modules, so `file://` works without CORS issues). Three query classes,
all **factual lookups** over the generated data — no inference, no
cross-artifact key guessing:

| tab | fact class | input | lookup |
| --- | --- | --- | --- |
| Go declarations & references | declaration/reference | ZSB-C01 | package+receiver+name+kind → declaration + every reference site |
| TS exports & consumers | export/consumer | ZSB-C03 | module+name+kind → export + every consumer site |
| Interface satisfaction | satisfaction | ZSB-C02 | interface package+name → every (interface, type, form) record |

Every rendered record is a verbatim pass-through of one record from the
frozen inputs (explicit sort keys, unknown facts stay as-is).

## Tool

- `zcode_docs/tools/ZSB-F04/build_data.py` — provenance-gated generator.
- `zcode_docs/tools/ZSB-F04/run.sh` — mailbox-ancestor check, two gated
  builds, byte-identity proof, install, offline assertions, headless
  exercise, parse checks, sha256 printout.
- `zcode_docs/tools/ZSB-F04/verify.mjs` — headless exercise (see proof).
- `zcode_docs/tools/ZSB-F04/gate-mismatch-test.sh` — rejection proof.
- `zcode_docs/tools/ZSB-F04/README.md`.

## Frozen inputs

| path | sha256 |
| --- | --- |
| `zcode_docs/artifacts/ZSB-C01/references.json` | `58d3b3f554c32440e2a9de8857d08ff2c05e26450a2e43c9be0f076f616b7162` |
| `zcode_docs/artifacts/ZSB-C01/references.tsv` | `863e0600da9828e7db1bd2c70c7120a882639fe36837eacd2989e425d9adf154` |
| `zcode_docs/artifacts/ZSB-C02/interface_satisfaction.json` | `d2173f5dc1db147347cf9c9264bbc3487de7d3a5e12e9cc613b7d0874bf20337` |
| `zcode_docs/artifacts/ZSB-C03/consumers.json` | `5ed52a7d5024695534df1952e9ff1634f0d141c92ef1c59d644f8146a8d675cc` |

All four hashes are recorded in `data.js`/`summary.json` → `meta.inputs`
and re-verified by the gate on every build.

## Provenance gate

`build_data.py` verifies, before any output: (1) inside a git work tree;
(2) declared source commit exists; (3) every input above exists **in HEAD**
(accepted, reviewed artifact) with sha256 equal to the frozen expectation;
(4) the working-tree copy hashes identically (no tampering); (5) all three
JSON inputs agree on their own `meta.source_base_commit` (`7eb22808…`) and
the product tree at the source base `14723177…` is byte-identical to that
upstream base **outside `zcode_docs/` and `docs/`** (verified: zero differing
paths), binding the frozen source base to the artifacts' derivation chain;
(6) JSON parses with expected `meta.task_id`; (7) C01
`sum(reference_count)` == `sum(len(reference_sites))` == TSV data rows.
Failure → exit 1, **no output** (outputs staged via temp files + atomic
rename). Note: the input artifacts entered git history via their own
acceptance merges (ancestors of HEAD but later than the source base), which
is why step (3) pins them at HEAD by content hash.

## Minimum proof (run fresh on the final tree)

1. **Two gated builds, byte-identical** (`run.sh`):
   - `data.js` run1/run2 sha256 `a9cc31050d8fcf131340324e689d3f39f8f15083430f0ebaac1b13499db81dcd` — **MATCH**
   - `summary.json` run1/run2 sha256 `3fac08b5ff7f9e383b78bf0061bb3097252d4074b5d9775c81045a76dfcdbbb9` — **MATCH**
2. **Page exercised headlessly.** No browser binary exists in this
   environment (Playwright Chromium unavailable, none installed — no
   network). The page is therefore built so its logic is plain loadable JS,
   and `node zcode_docs/tools/ZSB-F04/verify.mjs` (node v22.23.0) runs:
   (a) the shipped `data.js` via indirect eval in global scope — the same
   IIFE assignment the browser performs; (b) the shipped `explorer.js`
   `require`d, exercising its exported pure query/render functions; (c) a
   minimal DOM shim under which `explorer.js` is re-required so the page's
   own `initPage()` wiring runs and its registered tab/filter handlers are
   fired as real events. 31/31 checks PASS, including one query per class:
   - **C1 (Go):** `goLookup(github.com/wcyws/xui/internal/contracts/errors,
     "", "New", "func")` → `errors.New`, `goReferenceCount` **71** ==
     raw C01 `reference_count` 71; rendered reference-site rows **71** ==
     raw `reference_sites` length; dataset totals 835 declarations /
     2522 sites == raw JSON == TSV data rows.
   - **C3 (TS):** `tsLookup("src/api/types.ts", "Task", "interface")` →
     consumer count **8** == raw C03 `consumers.length` 8; rendered
     consumer-site rows **8**; dataset totals 114 exports / 137 consumer
     sites == raw.
   - **C2 (satisfaction):** `ifaceLookup(store/credentials, "TxRunner")` →
     **13** pairs == raw C02 filtered record count 13; rendered record rows
     **13**; rendered required-method rows 13 == raw `sum(required)`;
     dataset total 126 records == raw.
   - Page wiring: initial Go tab renders 300-row cap of 835, count-line
     "835 declarations", provenance footer shows the source base commit and
     frozen C01 hash; TS tab + filter "Task" renders 29 rows ==
     `tsSearch`; iface tab + "store/credentials TxRunner" renders 14 ==
     `ifaceSearch` (the extra record over 13 is the record where TxRunner
     is the implementing *type* — correct substring behaviour); Go kind
     filter `method` renders 117 == raw C01 method count.
3. **No-network assertion** (grep over all five generated assets):
   zero matches for `http://`, `https://`, `fetch(`, `XMLHttpRequest`,
   `WebSocket`, `importmap`, `integrity=` — 7/7 PASS (inputs also contain
   zero such tokens).
4. **Provenance mismatch rejection** (`gate-mismatch-test.sh`, 3/3 PASS):
   nonexistent source commit → exit 1, no output; real commit with
   differing product tree (repo root `8d25ad1`) → exit 1, no output;
   tampered working-tree input (byte appended, in a throwaway detached
   worktree at HEAD) → exit 1, no output.
5. **Allowlist / cleanliness.** `git status --porcelain` shows only
   `zcode_docs/{tools,artifacts}/ZSB-F04/**` (+ this receipt); `main`,
   `docs/**`, `cmd/**`, `internal/**`, `migrations/**`, `web/**`, `go.mod`,
   `go.sum`, `.github/**`, other task dirs untouched. `git diff --check`
   clean. `summary.json` parses (`python3 -m json.tool`); `data.js`
   evaluates in node.

## Artifact

| path | sha256 |
| --- | --- |
| `zcode_docs/artifacts/ZSB-F04/index.html` | `37962881ad2968c9e741fb5be63e42f30cda670c62606a451dfdd1fdba8d40a1` |
| `zcode_docs/artifacts/ZSB-F04/explorer.css` | `e72eae9ff4a93a47bb07f2824083846e73f357edb6628b062413179d6b9af450` |
| `zcode_docs/artifacts/ZSB-F04/explorer.js` | `d994728cd9854f079878bd628560f82b685d8dbc94c77a6a4016e714561c6a9a` |
| `zcode_docs/artifacts/ZSB-F04/data.js` | `a9cc31050d8fcf131340324e689d3f39f8f15083430f0ebaac1b13499db81dcd` |
| `zcode_docs/artifacts/ZSB-F04/summary.json` | `3fac08b5ff7f9e383b78bf0061bb3097252d4074b5d9775c81045a76dfcdbbb9` |

Summary counts (`summary.json` → `counts`): Go 835 declarations / 2522
reference sites (func 305, const 219, type 162, method 117, var 32); TS 114
exports / 137 consumer sites; 126 interface satisfaction records (pointer
87, value 39) over 27 distinct interface package+name pairs.

## Changed paths (allowlist only)

- `zcode_docs/tools/ZSB-F04/build_data.py`
- `zcode_docs/tools/ZSB-F04/run.sh`
- `zcode_docs/tools/ZSB-F04/verify.mjs`
- `zcode_docs/tools/ZSB-F04/gate-mismatch-test.sh`
- `zcode_docs/tools/ZSB-F04/README.md`
- `zcode_docs/artifacts/ZSB-F04/index.html`
- `zcode_docs/artifacts/ZSB-F04/explorer.css`
- `zcode_docs/artifacts/ZSB-F04/explorer.js`
- `zcode_docs/artifacts/ZSB-F04/data.js`
- `zcode_docs/artifacts/ZSB-F04/summary.json`
- `zcode_docs/receipts/ZSB-F04.md`

## Stop condition

Task complete: vanilla static assets only, no browser build service, no
product dependencies, no inferred relationships. Single commit, no push, no
`gh`. Delivery head / PR recorded by the Batch Controller in the Issue
`state=check-pending` line (no `pr=<pending> head=<pending>` block here).

```
ZCODE_STATUS state=check-pending issue=477 branch=zcode/ZSB-F04-offline-symbol-explorer blocked_by=none
```
