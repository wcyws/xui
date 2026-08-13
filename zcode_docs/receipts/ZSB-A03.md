# ZSB-A03 receipt — PM/module/path projections

- **Issue:** <https://github.com/wcyws/xui/issues/276> · **Task:** `ZSB-A03` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Input (frozen source base)
- `docs/catalog/active_module_map.yaml` SHA-256 `edab0213f536424da7c9210307804c4e1b01aa47bfe2d0fc56dbe87f7dfb904d`
- `docs/catalog/active_function_ownership.csv` SHA-256 `f8625ff43e34d3159b628c74368b00b3eb58bd49fc84cf8c1759fd748bfc0b2d`

## Tool
`zcode_docs/tools/ZSB-A03/build.py` (cwd-independent; reads via `git show <source-base>`).

## Artifacts
| pm_to_modules.json | `d45681598c6675c4fc3b973edee2c04f7e6b601c8413688491b5247390f4dd1a` |
| module_to_pm.json | `8e93ee8615b40a80ea880eebc5f8fae79f00a8f3256eb28dcf1724931ef543cc` |
| pm_to_owned_paths.json | `cf54af06da70210d180ac20f5a93a8acd1c1b6120485a5031e92e92ab05f7674` |
| path_to_pm.json | `07cb5fd26d9599e7d90c564dea36ecbac33dce3591ee57c592d413b9d2d49d6a` |
| path_overlaps.json | `37517e5f3dc66819f61f5a7bb8ace1921282415f10551d2defa5c3eb0985b570` |
| summary.json | `764af876aac0783cdfd0075b702895cc9886a1a6b2d6903c16b00d4d0c8c46b2` |

## Minimum proof
- Two runs byte-identical.
- All **18 PMs** represented; 43 modules,
  116 owned paths, 0 paths with
  multi-PM overlap (displayed without judgment).
- PM->module traces to `active_module_map.yaml`; PM->owned-path traces to the
  ownership CSV `active_owned_paths`.

```
ZCODE_STATUS state=codex-review issue=276 branch=zcode/ZSB-A03-pm-projections pr=<pending> head=<pending> blocked_by=none
```
