# ZSB-A01 receipt — Function inventory indexes

- **Issue:** <https://github.com/wcyws/xui/issues/274>
- **Task ID:** `ZSB-A01` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`
- **Branch:** `zcode/ZSB-A01-function-inventory`

## Input

- `docs/catalog/active_function_ownership.csv` at the source base.
- Input SHA-256: `f8625ff43e34d3159b628c74368b00b3eb58bd49fc84cf8c1759fd748bfc0b2d`.

## Tool

`zcode_docs/tools/ZSB-A01/build.py` — reads the catalog via `git show <source-base>`
(cwd-independent) and writes three views sorted deterministically:

```
python3 build.py --repo <git-repo> --source-base eb893340322bcb089e250127e8ab1869efc83336 --out zcode_docs/artifacts/ZSB-A01
```

## Artifacts

| file | sha-256 |
|---|---|
| `artifacts/ZSB-A01/function_inventory.json` | `f86bb3be8cf427d6887fee537a50264a0b6a62866adffb33e6df8d93c0d05c10` |
| `artifacts/ZSB-A01/function_inventory.tsv` | `c2a0bf48ff61b1b388206f9dc47ddf952783cefcdba222525c27e3817ab4230d` |
| `artifacts/ZSB-A01/summary.json` | `6f34d14043156f45e29f9818ae77716d820e48aaf70ef76b9469062db0f71c33` |

## Minimum proof

- Two consecutive runs into separate dirs were byte-identical (`diff -r` clean).
- **541 rows / 541 unique function IDs / 18 PMs / 1598 points** — matches the
  Issue's frozen proof target.
- Source commit and input SHA-256 recorded above.
- No edge, ownership, or judgment changed; only mechanical, sorted views emitted.

```
ZCODE_STATUS state=codex-review issue=274 branch=zcode/ZSB-A01-function-inventory pr=<pending> head=<pending> blocked_by=none
```
