# ZSB-A02 receipt — Bidirectional call-edge indexes

- **Issue:** <https://github.com/wcyws/xui/issues/275> · **Task:** `ZSB-A02` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-A02-call-edges`

## Input (frozen source base)
- `docs/catalog/active_call_edges.csv` SHA-256 `3859b6c6063a9465e66b282b682640d8992fc79e7cfdc3eed9231621dfb26aaf`
- `docs/catalog/active_function_ownership.csv` SHA-256 `f8625ff43e34d3159b628c74368b00b3eb58bd49fc84cf8c1759fd748bfc0b2d` (dangling-ID check only)

## Tool
`zcode_docs/tools/ZSB-A02/build.py` (cwd-independent; reads via `git show <source-base>`):
```
python3 build.py --repo <git-repo> --source-base eb893340322bcb089e250127e8ab1869efc83336 --out zcode_docs/artifacts/ZSB-A02
```

## Artifacts
| file | sha-256 |
|---|---|
| caller_to_callee.json | `bff9c4f47224b73285e95aebf41418d4fc8396872f2e7c6ed87564de4bb20e47` |
| callee_to_caller.json | `9193ef8fac93c6e4e41dec73027826594d8cff566890ea9830376c18e101c9e7` |
| cross_pm_edges.json | `1c715cefe422166b545a892232b144f3578e967355d0f47a87efb29bbf91adab` |
| unique_pairs.tsv | `321d785f120c22de9168104b7153a1cd97d94c075f1cf6d8fc41827e4cdb2ffc` |
| summary.json | `b4eec58d1596b89f75a534d5fc65bcc788df98e480a522228b36053aeed8130e` |

## Minimum proof
- Two runs byte-identical (`diff -r` clean).
- **648 unique pairs / 277 cross-PM edges / zero dangling IDs** — matches frozen target.
- No edge changed or judged; mechanical sorted views only.

```
ZCODE_STATUS state=codex-review issue=275 branch=zcode/ZSB-A02-call-edges pr=<pending> head=<pending> blocked_by=none
```
