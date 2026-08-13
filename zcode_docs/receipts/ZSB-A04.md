# ZSB-A04 receipt — Immutable-source vs active-catalog delta

- **Issue:** <https://github.com/wcyws/xui/issues/277> · **Task:** `ZSB-A04` · **Batch:** #272
- **Read-only source base:** `eb893340322bcb089e250127e8ab1869efc83336`
- **Mailbox base / PR target:** `40728969c4d274e71e6dc9d476c44ee0ae5f341e` → `zcode/docs-mirror`

## Key rules
- functions: keyed by `function_id`; common-named columns compared (`points` as int).
- edges: keyed by `(caller_function, callee_function)`.
- modules: keyed by module id; immutable = `module_edges.csv` source/destination union; active = `active_module_map.yaml` `function_ids_by_module` keys.

## Input hashes (frozen source base)
- `docs/source/planning_v2.0/function_catalog.csv` `652ee7fe01fde480655c77e26163fabf7994014660a9bc53f2b6c03384ab8966`
- `docs/catalog/active_function_ownership.csv` `f8625ff43e34d3159b628c74368b00b3eb58bd49fc84cf8c1759fd748bfc0b2d`
- `docs/source/planning_v2.0/call_edges.csv` `ebacf836dedee91b74cdb1fc19a4a4a0e1e08d1aa34046ccecbfeb7437464f09`
- `docs/catalog/active_call_edges.csv` `3859b6c6063a9465e66b282b682640d8992fc79e7cfdc3eed9231621dfb26aaf`
- `docs/source/planning_v2.0/module_edges.csv` `f8ea8f6d17d3b460593200e95945f84fd3a55166dde20c2b25ce94d83ae42b0c`
- `docs/catalog/active_module_map.yaml` `edab0213f536424da7c9210307804c4e1b01aa47bfe2d0fc56dbe87f7dfb904d`

## Counts
- functions: immutable 541 / active 541; +0 added, -0 removed, 541 with field differences.
- edges: immutable 641 / active 648; +14 added, -7 removed.
- modules: immutable 41 / active 43; +2 added, -0 removed.

## Artifacts
| function_delta.json | `a4b1198789f369d0c95cf1f2551ec332bec1024c95bc2909d7d9e3644fa3d7a8` |
| edge_delta.json | `2fa06fe1e23394d362cad8a80ffe02140b75e3d5ef135d26865542b9860c8e82` |
| module_delta.json | `c052ad5397d055758bda748343baac7910ea9c932c127b69d2249817a0592483` |
| summary.json | `f47541886c2f99b3d6cdb85ee15e3ba46322739b8a5e16c51cc94e061259e85f` |

## Minimum proof
- Two runs byte-identical.
- Mechanical delta only; no PASS/RED labels; source/catalog files unchanged.

```
ZCODE_STATUS state=codex-review issue=277 branch=zcode/ZSB-A04-source-catalog-delta pr=<pending> head=<pending> blocked_by=none
```
