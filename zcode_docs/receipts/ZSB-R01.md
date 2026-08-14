# ZSB-R01 receipt — Offline catalog browser

- **Issue:** wcyws/xui#286 — [Zcode Sidecar][ZSB-R01] deterministic offline catalog browser
- **Task ID:** `ZSB-R01`
- **Role:** Zcode/GLM sidecar Task Worker (one issue only; no PR opened, no labels touched)
- **Branch:** `zcode/ZSB-R01-offline-catalog-browser` (new branch at the frozen base; no rebase)
- **Worktree:** `/work/zcode-batch/ZSB-R01`
- **Frozen mailbox input / PR base:** `8a6fb3575231df07d2950e98530421fdea3feac6` on `zcode/docs-mirror`
  (`git rev-parse origin/zcode/docs-mirror` = same SHA; worktree HEAD = same SHA)
- **blocked_by:** none

## Frozen input verification

- `git cat-file -t 8a6fb3575231df07d2950e98530421fdea3feac6` → `commit`
- Accepted inputs read straight from that commit via git plumbing
  (`git show 8a6fb35…:zcode_docs/artifacts/<task>/<file>`); no working-tree
  checkout was trusted or stamped. Directory inputs never receive the frozen SHA.

Accepted artifact files consumed (frozen commit, sha-256 of the blob content):

| dataset | file | sha-256 |
|---|---|---|
| ZSB-A01 | `function_inventory.json` | `f86bb3be8cf427d6887fee537a50264a0b6a62866adffb33e6df8d93c0d05c10` |
| ZSB-A02 | `caller_to_callee.json` | `bff9c4f47224b73285e95aebf41418d4fc8396872f2e7c6ed87564de4bb20e47` |
| ZSB-A02 | `cross_pm_edges.json` | `1c715cefe422166b545a892232b144f3578e967355d0f47a87efb29bbf91adab` |
| ZSB-A03 | `pm_to_modules.json` | `d45681598c6675c4fc3b973edee2c04f7e6b601c8413688491b5247390f4dd1a` |
| ZSB-A03 | `module_to_pm.json` | `8e93ee8615b40a80ea880eebc5f8fae79f00a8f3256eb28dcf1724931ef543cc` |
| ZSB-A03 | `path_to_pm.json` | `07cb5fd26d9599e7d90c564dea36ecbac33dce3591ee57c592d413b9d2d49d6a` |
| ZSB-A03 | `pm_to_owned_paths.json` | `cf54af06da70210d180ac20f5a93a8acd1c1b6120485a5031e92e92ab05f7674` |
| ZSB-A03 | `path_overlaps.json` | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| ZSB-A04 | `edge_delta.json` | `2fa06fe1e23394d362cad8a80ffe02140b75e3d5ef135d26865542b9860c8e82` |
| ZSB-A04 | `function_delta.json` | `a4b1198789f369d0c95cf1f2551ec332bec1024c95bc2909d7d9e3644fa3d7a8` |
| ZSB-A04 | `module_delta.json` | `c052ad5397d055758bda748343baac7910ea9c932c127b69d2249817a0592483` |

Per-dataset `summary.json` files are embedded verbatim as provenance
(source_base `eb893340322bcb089e250127e8ab1869efc83336`, input sha-256 values,
mechanical counts). No schema was invented; only mechanically visible fields
are rendered.

## Deliverable

`zcode_docs/tools/ZSB-R01/build.py` (generator, stdlib only) plus verbatim
templates `index.html`, `style.css`, `app.js` in the same directory. Output
site: `zcode_docs/artifacts/ZSB-R01/site/{index.html,style.css,app.js,data.js}` —
plain HTML/CSS/JS, data embedded in `data.js` (no fetch/XHR, so `file://`
works), deterministic sorting (function ids, keys, lists), no frameworks, no
build toolchain, no product branding, no `web/**` change.

Build command:

```
python3 zcode_docs/tools/ZSB-R01/build.py \
  --repo /work/zcode-batch/ZSB-R01 \
  --mailbox-base 8a6fb3575231df07d2950e98530421fdea3feac6 \
  --out zcode_docs/artifacts/ZSB-R01/site
```

| output file | bytes | sha-256 |
|---|---|---|
| `site/index.html` | 3506 | `471a5165d45700e54d96fe9f65a45504b6c1bdd4f07d32a530f34c5db6e55200` |
| `site/style.css` | 3139 | `6a6c5bb71e37c68b23679ebc1e7268a4d28836f103f09a3411a28d9792b1a06c` |
| `site/app.js` | 19293 | `3d427c2464835aa65c8c1198a77d897176f42d88371fd729f302e0fb4c6c2100` |
| `site/data.js` | 442597 | `e59a3613347cd4e6338306da0b26c6c44c14c754f3a36e454caf45b610d876e9` |

| tool file | sha-256 |
|---|---|
| `tools/ZSB-R01/build.py` | `9bc5a2767fa68a5ec2f332dc175331d65b9f1f1de1bff458394e9c5ed88b3086` |
| `tools/ZSB-R01/index.html` | `471a5165d45700e54d96fe9f65a45504b6c1bdd4f07d32a530f34c5db6e55200` |
| `tools/ZSB-R01/style.css` | `6a6c5bb71e37c68b23679ebc1e7268a4d28836f103f09a3411a28d9792b1a06c` |
| `tools/ZSB-R01/app.js` | `3d427c2464835aa65c8c1198a77d897176f42d88371fd729f302e0fb4c6c2100` |

## Minimum proof

### Determinism (clean frozen input, generate twice)

Two consecutive runs into separate scratch dirs, then the repo output:

```
python3 zcode_docs/tools/ZSB-R01/build.py --repo … --mailbox-base 8a6fb35… --out /tmp/zsb-r01-run1   # a01..a04 available
python3 zcode_docs/tools/ZSB-R01/build.py --repo … --mailbox-base 8a6fb35… --out /tmp/zsb-r01-run2   # a01..a04 available
diff -r /tmp/zsb-r01-run1 /tmp/zsb-r01-run2            # no output
diff -r /tmp/zsb-r01-run1 zcode_docs/artifacts/ZSB-R01/site   # no output
```

`RESULT=all_content_files_byte_identical` (all four files, both comparisons).

### Known-record lookups (embedded payload, verified in `data.js`)

- **A01 Function ID:** `C00-F01` — `LoadControllerConfig(path, env)`, kind
  `service`, points `3`, module `C00`, PM `PM00`. Found by page search
  (count went `541 / 541` → `1 / 541`).
- **A02 edge:** `C00-F02 → C01-F05` (caller_to_callee). Page lookup shows
  callees of `C00-F02` = `C01-F05`; callers of `C00-F02` = `none recorded`
  (faithful to the delivered `callee_to_caller.json`, which has no such entry).
  Cross-PM example rendered: `C00-F05 → C22-F01` (PM00 → PM09).
- **A03 projection:** `PM00 → C00, C01, C02, C06` (pm_to_modules); also
  `module_to_pm["C01"] = "PM17"`, `path_to_pm["cmd/xnode"] = ["PM01"]`.
- **A04 deltas:** edge `added_in_active` contains `C04-F01 → C04-F05`
  (`removed_from_active` contains `C02-F73 → C02-F02`); function delta for
  `C00-F01` shows column `paths` (`cmd/controller; internal/controller/app` →
  `cmd/xpanel-controller; internal/controller/app`) and `worker_package`
  (`WP-PM00-001` → `C00-F01`); module delta `added_in_active = [C29, N00]`.

### Absence fixture (A01 only, built under /tmp, never inside the repo)

```
/tmp/zsb-r01-fixture/artifacts/ZSB-A01/{function_inventory.json,function_inventory.tsv,summary.json}
python3 zcode_docs/tools/ZSB-R01/build.py --artifacts-dir /tmp/zsb-r01-fixture/artifacts --out /tmp/zsb-r01-fixture/site
```

Result: `dataset a01: available` (541 rows);
`a02/a03/a04: unavailable: missing file …` with per-file reasons embedded;
`provenance.mailbox_base = null` (directory input — frozen SHA deliberately
NOT stamped).

Headless browser run over `file:///tmp/zsb-r01-fixture/site/index.html`
(cached `playwright-core` 1.62.1 + cached chromium headless shell; harness at
`/tmp/zsb-r01-verify.mjs`, outside the repo):

- page loads with 0 page errors and 0 console errors; the only network-layer
  requests are the four local `file://` site files;
- status chips: `A01 functions: 541 functions` / `A02 edges: unavailable` /
  `A03 projections: unavailable` / `A04 deltas: unavailable`;
- search `C00-F01` → `1 / 541 functions`, row shows
  `LoadControllerConfig(path, env)`; search by name works; no-match shows a
  message; A01 browse still works after visiting the unavailable tabs;
- edges/projections/deltas panels render `… unavailable. Reason: missing file
  … A01 browse/search remains available.` and their tabs are labelled
  `— unavailable`;
- Provenance tab shows `input mode: directory`, `frozen mailbox base: none
  (directory input…)`, and does NOT contain `8a6fb35`.

The full frozen-input site was verified in the same run over
`file:///…/zcode_docs/artifacts/ZSB-R01/site/index.html`: 0 errors, only the
four local `file://` files requested, and every lookup listed above was found
through the page UI. `RESULT=BROWSER_VERIFICATION=ALL_PASS` (34/34 checks).

### No external URL / runtime-server dependency

Over `zcode_docs/artifacts/ZSB-R01/site/**` and `zcode_docs/tools/ZSB-R01/**`:

- `grep -rInE 'https?://' …` → 0 matches;
- `fetch(`, `XMLHttpRequest`, `EventSource`, `navigator.sendBeacon`,
  `WebSocket` (as API), `eval(`, `new Function`, `import(`, `require(`,
  `ajax`, `axios`, `cdn.`, `@import`, `url(`, `src="//`, `integrity=`,
  `<iframe`, `<img` → 0 matches. Two benign substring hits were reviewed:
  `WebSocket` occurs only inside the catalog function name
  `RenderWebSocketSettings(config)` (A01 data), and `data:` only in
  `def sha256(data: bytes)` in `build.py` (Python type annotation);
- the only resource references in `index.html` are the local
  `<link rel="stylesheet" href="style.css">`, `<script src="data.js">`,
  `<script src="app.js">`;
- live confirmation: headless page-load request log contains nothing outside
  the site directory (no http/https request was ever issued).

### Static/JSON checks, git hygiene, allowlist

- `data.js` payload extracted and `json.loads` → valid; datasets
  `{a01,a02,a03,a04}` all `available`; `unavailable` empty.
- `node --check` on `site/app.js`, `site/data.js`, `tools/ZSB-R01/app.js` → ok.
- `git diff --check 8a6fb35…HEAD` → clean (no whitespace errors).
- `git diff --name-only 8a6fb35…HEAD` → only:
  `zcode_docs/artifacts/ZSB-R01/site/{app.js,data.js,index.html,style.css}` and
  `zcode_docs/tools/ZSB-R01/{app.js,build.py,index.html,style.css}` plus this
  receipt — all inside the task allowlist. No `main`, `docs/**`, `.github/**`,
  `web/**` or other task directory touched; no PR opened; no labels changed;
  no credentials involved.

## Changed paths

- `zcode_docs/tools/ZSB-R01/build.py` (new)
- `zcode_docs/tools/ZSB-R01/index.html` (new)
- `zcode_docs/tools/ZSB-R01/style.css` (new)
- `zcode_docs/tools/ZSB-R01/app.js` (new)
- `zcode_docs/artifacts/ZSB-R01/site/index.html` (new)
- `zcode_docs/artifacts/ZSB-R01/site/style.css` (new)
- `zcode_docs/artifacts/ZSB-R01/site/app.js` (new)
- `zcode_docs/artifacts/ZSB-R01/site/data.js` (new)
- `zcode_docs/receipts/ZSB-R01.md` (this receipt)

## Commit / push

- Commit: `docs(zcode): ZSB-R01 offline catalog browser` (single commit)
- Site-delivery head (after push): `70c557175b01ff0c23006084168ad4bb14e565f9`
- `git push origin HEAD:zcode/ZSB-R01-offline-catalog-browser` (normal push, no force)

```
ZCODE_STATUS state=worker-done issue=286 task=ZSB-R01 branch=zcode/ZSB-R01-offline-catalog-browser pr=none head=70c557175b01ff0c23006084168ad4bb14e565f9 blocked_by=none
```
